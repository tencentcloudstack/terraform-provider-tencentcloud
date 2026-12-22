package alb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// Load balancer status values documented by DescribeLoadBalancerDetail.
const (
	albLoadBalancerStatusProvisioning = "Provisioning"
	albLoadBalancerStatusActive       = "Active"
	albLoadBalancerStatusConfiguring  = "Configuring"
	albLoadBalancerStatusDeleting     = "Deleting"

	// albLoadBalancerPollMinTimeout is the smallest interval between two
	// status polls. The first poll runs immediately (no Delay) so a write that
	// already settled is reported without waiting a full interval.
	albLoadBalancerPollMinTimeout = 5 * time.Second
)

// albWriteRequest is the surface shared by every ALB write request: the
// action name feeds the rate limiter and the logs, the JSON body only the
// logs.
type albWriteRequest interface {
	GetAction() string
	ToJsonString() string
}

// NewAlbService returns a service backed by the shared TencentCloud client.
func NewAlbService(client *connectivity.TencentCloudClient) AlbService {
	return AlbService{client: client}
}

type AlbService struct {
	client *connectivity.TencentCloudClient
}

// CreateLoadBalancer creates an application load balancer and returns the id
// assigned by the cloud side. The create API is asynchronous and returns no
// task id: the completion is awaited by polling the instance status (see
// WaitLoadBalancerActive).
func (me *AlbService) CreateLoadBalancer(ctx context.Context, request *albv20251030.CreateLoadBalancerRequest) (loadBalancerId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateLoadBalancerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateLoadBalancerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("CreateLoadBalancer returned an empty response"))
		}

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response.LoadBalancerId == nil || *response.Response.LoadBalancerId == "" {
		errRet = fmt.Errorf("CreateLoadBalancer returned an empty load balancer id")
		return
	}

	loadBalancerId = *response.Response.LoadBalancerId
	return
}

// DescribeLoadBalancerDetail queries a single load balancer. The describe API
// is an exact lookup keyed by the instance id, so the detail object is used
// as-is; an answer without a detail object is reported as the shared
// ErrNotFound sentinel, which lets the caller distinguish "confirmed absent"
// from a failed request.
func (me *AlbService) DescribeLoadBalancerDetail(ctx context.Context, request *albv20251030.DescribeLoadBalancerDetailRequest) (detail *albv20251030.LoadBalancerDetail, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeLoadBalancerDetailResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeLoadBalancerDetailWithContext(ctx, request)
		if e != nil {
			// "The load balancer does not exist" is reported by the cloud as an
			// API error (ResourceNotFound / ResourceNotFound.LoadBalancer), not
			// as an empty detail object. It is translated into the shared
			// ErrNotFound sentinel so Read can drop the resource from state and
			// the destroy wait can treat it as the terminal state; every other
			// error keeps its normal retry classification.
			if isAlbResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeLoadBalancerDetail returned an empty response"))
		}

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response.LoadBalancerDetail == nil {
		errRet = fwHelper.ErrNotFound
		return
	}

	detail = response.Response.LoadBalancerDetail
	return
}

// isAlbResourceNotFoundError reports whether the SDK error means "the
// addressed resource does not exist". The ALB API documents the generic
// `ResourceNotFound` code together with its resource-specific sub-codes
// (`ResourceNotFound.LoadBalancer` and friends), so the whole family is
// matched by prefix.
func isAlbResourceNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	var sdkErr *sdkErrors.TencentCloudSDKError
	if !errors.As(err, &sdkErr) {
		return false
	}

	return sdkErr.GetCode() == albv20251030.RESOURCENOTFOUND ||
		strings.HasPrefix(sdkErr.GetCode(), albv20251030.RESOURCENOTFOUND+".")
}

// ModifyLoadBalancerAttributes updates the instance name and the deletion
// protection configuration. The API is asynchronous and returns no task id.
func (me *AlbService) ModifyLoadBalancerAttributes(ctx context.Context, request *albv20251030.ModifyLoadBalancerAttributesRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().ModifyLoadBalancerAttributesWithContext(ctx, request)
		return e
	})
}

// ModifyLoadBalancerAddressType switches the network address type of the
// instance. The API is asynchronous and returns no task id.
func (me *AlbService) ModifyLoadBalancerAddressType(ctx context.Context, request *albv20251030.ModifyLoadBalancerAddressTypeRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().ModifyLoadBalancerAddressTypeWithContext(ctx, request)
		return e
	})
}

// ModifyLoadBalancerModificationProtection turns the modification protection
// on or off. The API is asynchronous and returns no task id.
func (me *AlbService) ModifyLoadBalancerModificationProtection(ctx context.Context, request *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().ModifyLoadBalancerModificationProtectionWithContext(ctx, request)
		return e
	})
}

// SetLoadBalancerSecurityGroups replaces the security groups bound to the
// instance. The API is asynchronous and returns no task id.
func (me *AlbService) SetLoadBalancerSecurityGroups(ctx context.Context, request *albv20251030.SetLoadBalancerSecurityGroupsRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().SetLoadBalancerSecurityGroupsWithContext(ctx, request)
		return e
	})
}

// DeleteLoadBalancers deletes the given load balancer instances. The API is
// asynchronous and returns no task id.
func (me *AlbService) DeleteLoadBalancers(ctx context.Context, request *albv20251030.DeleteLoadBalancersRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().DeleteLoadBalancersWithContext(ctx, request)
		return e
	})
}

// doLoadBalancerWriteAction runs one retried load balancer write call. Every
// ALB write API answers with an empty response body (only a RequestId), so
// the retry closure is reduced to "perform the call and report the error";
// retry classification stays entirely with tccommon.RetryError.
func (me *AlbService) doLoadBalancerWriteAction(ctx context.Context, request albWriteRequest, call func() error) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		if e := call(); e != nil {
			return tccommon.RetryError(e)
		}

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s]\n", logId, request.GetAction(), request.ToJsonString())
	return
}

// CreateRules creates forwarding rules under a listener. The create API is
// asynchronous and returns no dedicated task id: the async job is keyed by
// the RequestId of the write call (DescribeAsyncJobs takes RequestIds), so
// the request id is returned as the wait handle. The resource manages ONE
// rule per instance, so the FIRST created rule id is returned.
func (me *AlbService) CreateRules(ctx context.Context, request *albv20251030.CreateRulesRequest) (ruleId string, requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateRulesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateRulesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("CreateRules returned an empty response"))
		}

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if len(response.Response.RuleIds) < 1 || response.Response.RuleIds[0] == nil || *response.Response.RuleIds[0] == "" {
		errRet = fmt.Errorf("api %s returns empty rule id", request.GetAction())
		return
	}

	ruleId = *response.Response.RuleIds[0]

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("api %s returns empty request id", request.GetAction())
		return
	}

	requestId = *response.Response.RequestId

	return
}

// DescribeRules returns the full rule list of a listener. The API pages with
// NextToken/MaxResults, so the paging loop is built in: a query narrowed by a
// rule id terminates after the first round, a wide query keeps paging until
// the full set is fetched. The API's TotalCount is an internal paging detail
// and never part of the return value.
func (me *AlbService) DescribeRules(ctx context.Context, request *albv20251030.DescribeRulesRequest) (rules []*albv20251030.RuleOutput, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var (
		response   *albv20251030.DescribeRulesResponse
		maxResults = int64(100)
	)

	rules = make([]*albv20251030.RuleOutput, 0)
	request.MaxResults = &maxResults

	for {
		errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeRulesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeRules returned an empty response"))
			}

			response = result

			return nil
		})
		if errRet != nil {
			return nil, errRet
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if len(response.Response.Rules) < 1 {
			break
		}

		rules = append(rules, response.Response.Rules...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return rules, nil
}

// ModifyRulesAttributes updates the attributes of existing forwarding rules.
// The API is asynchronous and returns no dedicated task id: the RequestId of
// the write call is the handle the async job poll consumes.
func (me *AlbService) ModifyRulesAttributes(ctx context.Context, request *albv20251030.ModifyRulesAttributesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.ModifyRulesAttributesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyRulesAttributesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyRulesAttributes returned an empty response"))
		}

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("api %s returns empty request id", request.GetAction())
		return
	}

	requestId = *response.Response.RequestId

	return
}

// DeleteRules deletes forwarding rules from a listener. The API is
// asynchronous and returns no dedicated task id: the RequestId of the write
// call is the handle the async job poll consumes.
func (me *AlbService) DeleteRules(ctx context.Context, request *albv20251030.DeleteRulesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DeleteRulesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteRulesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DeleteRules returned an empty response"))
		}

		response = result

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("api %s returns empty request id", request.GetAction())
		return
	}

	requestId = *response.Response.RequestId

	return
}

// WaitAlbRuleAsyncJobResult polls DescribeAsyncJobs until the async job of
// the given write-request id reaches a terminal state. The job may not be
// visible immediately after the write, so a missing job entry keeps polling;
// Succeeded is the success terminal state, Failed the failure one, and any
// other status (Processing) keeps polling until the timeout.
func (me *AlbService) WaitAlbRuleAsyncJobResult(ctx context.Context, requestId string, timeout time.Duration) (errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = albv20251030.NewDescribeAsyncJobsRequest()
	)

	request.RequestIds = []*string{&requestId}

	errRet = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseAlbV20251030Client().DescribeAsyncJobsWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeAsyncJobs returned an empty response"))
		}

		var job *albv20251030.Job
		for _, item := range response.Response.Jobs {
			if item != nil && item.RequestId != nil && *item.RequestId == requestId {
				job = item
				break
			}
		}

		if job == nil || job.Status == nil {
			return resource.RetryableError(fmt.Errorf("async job of request %s is not visible yet", requestId))
		}

		switch *job.Status {
		case "Succeeded":
			return nil
		case "Failed":
			return resource.NonRetryableError(fmt.Errorf("async job of request %s failed", requestId))
		default:
			return resource.RetryableError(fmt.Errorf("async job of request %s status is %s", requestId, *job.Status))
		}
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request[%s], reason[%s]\n", logId, request.GetAction(), requestId, errRet.Error())
	}

	return
}

// WaitLoadBalancerActive polls DescribeLoadBalancerDetail until the instance
// reports the Active status. A confirmed missing instance is an error here:
// the instance must exist right after a create or update write.
func (me *AlbService) WaitLoadBalancerActive(ctx context.Context, loadBalancerId string, timeout time.Duration) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	stateConf := &resource.StateChangeConf{
		Pending: []string{
			albLoadBalancerStatusProvisioning,
			albLoadBalancerStatusConfiguring,
		},
		Target:     []string{albLoadBalancerStatusActive},
		Timeout:    timeout,
		MinTimeout: albLoadBalancerPollMinTimeout,
		Refresh: func() (interface{}, string, error) {
			request := albv20251030.NewDescribeLoadBalancerDetailRequest()
			request.LoadBalancerId = &loadBalancerId

			detail, e := me.DescribeLoadBalancerDetail(ctx, request)
			if e != nil {
				return nil, "", e
			}

			status := ""
			if detail.LoadBalancerStatus != nil {
				status = *detail.LoadBalancerStatus
			}

			return detail, status, nil
		},
	}

	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		errRet = err
		log.Printf("[CRITAL]%s wait load balancer %s active failed, reason[%s]\n", logId, loadBalancerId, err.Error())
	}

	return
}

// WaitLoadBalancerDeleted polls DescribeLoadBalancerDetail until the instance
// is gone. The polling API is keyed by the instance id, so the shared
// ErrNotFound sentinel from the describe service method IS the "destroy
// completed" terminal state.
func (me *AlbService) WaitLoadBalancerDeleted(ctx context.Context, loadBalancerId string, timeout time.Duration) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	stateConf := &resource.StateChangeConf{
		Pending:    []string{albLoadBalancerStatusDeleting, albLoadBalancerStatusActive, albLoadBalancerStatusConfiguring},
		Target:     []string{"Deleted"},
		Timeout:    timeout,
		MinTimeout: albLoadBalancerPollMinTimeout,
		Refresh: func() (interface{}, string, error) {
			request := albv20251030.NewDescribeLoadBalancerDetailRequest()
			request.LoadBalancerId = &loadBalancerId

			detail, e := me.DescribeLoadBalancerDetail(ctx, request)
			if e != nil {
				if errors.Is(e, fwHelper.ErrNotFound) {
					return loadBalancerId, "Deleted", nil
				}

				return nil, "", e
			}

			status := albLoadBalancerStatusDeleting
			if detail.LoadBalancerStatus != nil && *detail.LoadBalancerStatus != "" {
				status = *detail.LoadBalancerStatus
			}

			return detail, status, nil
		},
	}

	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		errRet = err
		log.Printf("[CRITAL]%s wait load balancer %s deleted failed, reason[%s]\n", logId, loadBalancerId, err.Error())
	}

	return
}
