package alb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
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

	// albListenerJobStatus* are the async job statuses documented by
	// DescribeAsyncJobs.
	albListenerJobStatusSucceeded = "Succeeded"
	albListenerJobStatusFailed    = "Failed"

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

// DescribeSystemSecurityPolicies returns every ALB system security policy.
// The system security policies are a fixed catalog: the request carries no
// filter and no paging knob, so a single call returns the complete list.
func (me *AlbService) DescribeSystemSecurityPolicies(ctx context.Context, request *albv20251030.DescribeSystemSecurityPoliciesRequest) (policies []*albv20251030.SecurityPolicyInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeSystemSecurityPoliciesResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeSystemSecurityPoliciesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeSystemSecurityPolicies returned an empty response"))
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

	policies = response.Response.SecurityPolicies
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

// isAlbCertificateNotBoundError reports whether the SDK error means "the
// certificate is not bound to the listener". The disassociate API reports
// an already-absent binding as UnsupportedOperation.CertificateNotBound
// (instead of a ResourceNotFound family code), so the idempotent detach
// path has to recognize it explicitly.
func isAlbCertificateNotBoundError(err error) bool {
	if err == nil {
		return false
	}

	var sdkErr *sdkErrors.TencentCloudSDKError
	if !errors.As(err, &sdkErr) {
		return false
	}

	return sdkErr.GetCode() == "UnsupportedOperation.CertificateNotBound"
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

const (
	albTargetGroupJobStatusSucceeded = "Succeeded"
	albTargetGroupJobStatusFailed    = "Failed"
)

// CreateTargetGroup creates a target group and returns the id assigned by
// the cloud side together with the RequestId that addresses the asynchronous
// job in DescribeAsyncJobs.
func (me *AlbService) CreateTargetGroup(ctx context.Context, request *albv20251030.CreateTargetGroupRequest) (targetGroupId string, requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateTargetGroupResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateTargetGroupWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("CreateTargetGroup returned an empty response"))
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

	if response.Response.TargetGroupId == nil || *response.Response.TargetGroupId == "" {
		errRet = fmt.Errorf("CreateTargetGroup returned an empty target group id")
		return
	}

	targetGroupId = *response.Response.TargetGroupId

	// The create API is asynchronous: the returned RequestId addresses the
	// job that DescribeAsyncJobs reports on, so the caller can wait for it.
	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("CreateTargetGroup returned an empty request id for the async job")
		return
	}

	requestId = *response.Response.RequestId

	return
}

// DescribeTargetGroups queries target groups. The method pages through the
// whole result set with NextToken: a unique-id filter terminates after the
// first round, a broader filter keeps paging until the full set is fetched.
func (me *AlbService) DescribeTargetGroups(ctx context.Context, request *albv20251030.DescribeTargetGroupsRequest) (targetGroups []*albv20251030.TargetGroupOutput, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var (
		response   *albv20251030.DescribeTargetGroupsResponse
		maxResults = int64(100)
	)

	targetGroups = make([]*albv20251030.TargetGroupOutput, 0)

	for {
		request.MaxResults = &maxResults
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeTargetGroupsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeTargetGroups returned an empty response"))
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

		if len(response.Response.TargetGroups) < 1 {
			break
		}

		targetGroups = append(targetGroups, response.Response.TargetGroups...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return
}

// ModifyTargetGroupAttributes updates the mutable attributes of a target
// group and returns the RequestId that addresses the asynchronous job in
// DescribeAsyncJobs.
func (me *AlbService) ModifyTargetGroupAttributes(ctx context.Context, request *albv20251030.ModifyTargetGroupAttributesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.ModifyTargetGroupAttributesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyTargetGroupAttributesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyTargetGroupAttributes returned an empty response"))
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

	// The modify API is asynchronous: the returned RequestId addresses the
	// job that DescribeAsyncJobs reports on, so the caller can wait for it.
	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("ModifyTargetGroupAttributes returned an empty request id for the async job")
		return
	}

	requestId = *response.Response.RequestId

	return
}

// DeleteTargetGroups deletes the given target groups and returns the
// RequestId that addresses the asynchronous job in DescribeAsyncJobs.
func (me *AlbService) DeleteTargetGroups(ctx context.Context, request *albv20251030.DeleteTargetGroupsRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DeleteTargetGroupsResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteTargetGroupsWithContext(ctx, request)
		if e != nil {
			// Deleting an already-absent target group (ResourceNotFound or
			// ResourceNotFound.TargetGroup*) translates to the shared sentinel
			// so Delete succeeds idempotently, like DeleteRules.
			if isAlbResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DeleteTargetGroups returned an empty response"))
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

	// The delete API is asynchronous: the returned RequestId addresses the
	// job that DescribeAsyncJobs reports on, so the caller can wait for it.
	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("DeleteTargetGroups returned an empty request id for the async job")
		return
	}

	requestId = *response.Response.RequestId

	return
}

// WaitTargetGroupJobResult polls DescribeAsyncJobs until the asynchronous
// job started by a target group write API reaches a terminal state. The
// task id is the RequestId of the write call, which is the only input the
// polling API needs.
//
// A Failed job is not taken at face value: the cloud job state machine
// frequently reports Failed for a change that actually took effect (the
// same unreliability WaitAlbAsyncJobResult documents for target writes).
// When the caller passes a `check`, the expected effect is verified against
// DescribeTargetGroups and an applied change is treated as success despite
// the Failed job status.
func (me *AlbService) WaitTargetGroupJobResult(ctx context.Context, requestId string, timeout time.Duration, checks ...*albTargetGroupWriteCheck) (errRet error) {
	var check *albTargetGroupWriteCheck
	if len(checks) > 0 {
		check = checks[0]
	}

	logId := tccommon.GetLogId(ctx)
	request := albv20251030.NewDescribeAsyncJobsRequest()
	request.RequestIds = []*string{fwHelper.String(requestId)}

	err := resource.Retry(timeout, func() *resource.RetryError {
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

		if job == nil {
			return resource.RetryableError(fmt.Errorf("async job for request %s is not visible yet", requestId))
		}

		if job.Status == nil {
			return resource.RetryableError(fmt.Errorf("async job for request %s reports no status", requestId))
		}

		switch *job.Status {
		case albTargetGroupJobStatusSucceeded:
			return nil
		case albTargetGroupJobStatusFailed:
			if check != nil {
				applied, verifyErr := me.checkAlbTargetGroupWriteApplied(ctx, check)
				if verifyErr != nil {
					log.Printf("[WARN]%s api[%s] job %s failed, describe-side verification failed: %s\n", logId, request.GetAction(), requestId, verifyErr.Error())
				} else if applied {
					log.Printf("[WARN]%s api[%s] job %s reported Failed but the target group change is already applied on the cloud side, treating as success\n", logId, request.GetAction(), requestId)

					return nil
				}
			}

			return resource.NonRetryableError(fmt.Errorf("async job for request %s failed", requestId))
		default:
			return resource.RetryableError(fmt.Errorf("async job for request %s status is %s", requestId, *job.Status))
		}
	})

	if err != nil {
		errRet = err
		log.Printf("[CRITAL]%s api[%s] fail, request[%s], reason[%s]\n", logId, request.GetAction(), requestId, err.Error())
	}

	return
}

// DescribeSecurityPolicyCapabilities queries the TLS versions and cipher
// suites supported by ALB security policies in the current region. The API
// takes no request parameter and returns the full capability list in one
// answer, so no paging loop is needed.
func (me *AlbService) DescribeSecurityPolicyCapabilities(ctx context.Context, request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (capabilities []*albv20251030.SecurityPolicyCapability, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeSecurityPolicyCapabilitiesResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeSecurityPolicyCapabilitiesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeSecurityPolicyCapabilities returned an empty response"))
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

	capabilities = response.Response.SecurityPolicyCapabilities
	return
}

// CreateListener creates a listener and returns the id assigned by the
// cloud side together with the request id that keys the asynchronous job
// (the create API is asynchronous and returns no task id; the completion is
// awaited by polling DescribeAsyncJobs with the request id).
func (me *AlbService) CreateListener(ctx context.Context, request *albv20251030.CreateListenerRequest) (listenerId string, requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateListenerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateListenerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("CreateListener returned an empty response"))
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

	if response.Response.ListenerId == nil || *response.Response.ListenerId == "" {
		errRet = fmt.Errorf("CreateListener returned an empty listener id")
		return
	}

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("CreateListener returned an empty request id, the asynchronous job cannot be tracked")
		return
	}

	listenerId = *response.Response.ListenerId
	requestId = *response.Response.RequestId
	return
}

// DescribeListenerDetail queries a single listener. The describe API is an
// exact lookup keyed by the listener id and the load balancer id, so the
// answer is used as-is; the shared ErrNotFound sentinel lets the caller
// distinguish "confirmed absent" from a failed request.
func (me *AlbService) DescribeListenerDetail(ctx context.Context, request *albv20251030.DescribeListenerDetailRequest) (detail *albv20251030.DescribeListenerDetailResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeListenerDetailResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeListenerDetailWithContext(ctx, request)
		if e != nil {
			// "The listener does not exist" is reported by the cloud as an API
			// error (ResourceNotFound / ResourceNotFound.Listener), exactly like
			// the load balancer describe API of the same product. It is translated
			// into the shared ErrNotFound sentinel so Read can drop the resource
			// from state; every other error keeps its normal retry classification.
			if isAlbResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeListenerDetail returned an empty response"))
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

	detail = response.Response
	return
}

// ModifyListenerAttributes updates the mutable listener attributes. The API
// is asynchronous and returns no task id, so the request id that keys the
// asynchronous job is returned for the caller to poll.
func (me *AlbService) ModifyListenerAttributes(ctx context.Context, request *albv20251030.ModifyListenerAttributesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.ModifyListenerAttributesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyListenerAttributesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyListenerAttributes returned an empty response"))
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
		errRet = fmt.Errorf("ModifyListenerAttributes returned an empty request id, the asynchronous job cannot be tracked")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// DeleteListener deletes the given listeners. The API is asynchronous and
// returns no task id, so the request id that keys the asynchronous job is
// returned for the caller to poll.
func (me *AlbService) DeleteListener(ctx context.Context, request *albv20251030.DeleteListenerRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DeleteListenerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteListenerWithContext(ctx, request)
		if e != nil {
			// Deleting an already-absent listener (ResourceNotFound or
			// ResourceNotFound.Listener) translates to the shared sentinel
			// so Delete succeeds idempotently, like DeleteRules.
			if isAlbResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DeleteListener returned an empty response"))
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
		errRet = fmt.Errorf("DeleteListener returned an empty request id, the asynchronous job cannot be tracked")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// WaitListenerAsyncResult polls DescribeAsyncJobs with the request id of an
// asynchronous listener write until the job reports a terminal status
// (Succeeded / Failed). A job that is not visible yet is treated as pending:
// the cloud registers the job shortly after the write answer.
func (me *AlbService) WaitListenerAsyncResult(ctx context.Context, requestId string, timeout time.Duration) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := albv20251030.NewDescribeAsyncJobsRequest()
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
			return resource.RetryableError(fmt.Errorf("the async job of request %s is not visible yet", requestId))
		}

		switch *job.Status {
		case albListenerJobStatusSucceeded:
			return nil
		case albListenerJobStatusFailed:
			return resource.NonRetryableError(fmt.Errorf("the async job of request %s failed", requestId))
		default:
			return resource.RetryableError(fmt.Errorf("the async job of request %s status is %s", requestId, *job.Status))
		}
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request[%s], reason[%s]\n", logId, request.GetAction(), requestId, errRet.Error())
	}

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
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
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
				// "The rule does not exist" is reported by the cloud as an API
				// error (ResourceNotFound / ResourceNotFound.Rule), like the
				// listener and load balancer describe APIs of the same product.
				// It is translated into the shared ErrNotFound sentinel so Read
				// can drop the resource from state.
				if isAlbResourceNotFoundError(e) {
					return resource.NonRetryableError(fwHelper.ErrNotFound)
				}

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
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DeleteRulesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteRulesWithContext(ctx, request)
		if e != nil {
			// Deleting an already-absent rule (ResourceNotFound or
			// ResourceNotFound.Rule) translates to the shared sentinel so
			// Delete succeeds idempotently.
			if isAlbResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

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

// Async job statuses documented by DescribeAsyncJobs.
const (
	albAsyncJobStatusProcessing = "Processing"
	albAsyncJobStatusSucceeded  = "Succeeded"
	albAsyncJobStatusFailed     = "Failed"

	// albTargetGroupTargetsMaxResults is the page size of the
	// DescribeTargetGroupTargets pagination loop (the documented maximum).
	albTargetGroupTargetsMaxResults = uint64(100)
)

// AddTargetsToTargetGroup binds one backend service to a target group. The
// API is asynchronous and answers with its RequestId only: that id is returned
// here so the caller can poll the job through WaitAlbAsyncJobResult.
func (me *AlbService) AddTargetsToTargetGroup(ctx context.Context, request *albv20251030.AddTargetsToTargetGroupRequest) (requestId string, errRet error) {
	return me.doTargetGroupTargetWriteAction(ctx, request, func() (string, error) {
		result, e := me.client.UseAlbV20251030Client().AddTargetsToTargetGroupWithContext(ctx, request)
		if e != nil {
			return "", e
		}

		if result == nil || result.Response == nil || result.Response.RequestId == nil || *result.Response.RequestId == "" {
			return "", fmt.Errorf("AddTargetsToTargetGroup returned an empty request id")
		}

		return *result.Response.RequestId, nil
	})
}

// ModifyTargetsInTargetGroup updates the weight of a bound backend service.
// The API is asynchronous and answers with its RequestId only: that id is
// returned here so the caller can poll the job through WaitAlbAsyncJobResult.
func (me *AlbService) ModifyTargetsInTargetGroup(ctx context.Context, request *albv20251030.ModifyTargetsInTargetGroupRequest) (requestId string, errRet error) {
	return me.doTargetGroupTargetWriteAction(ctx, request, func() (string, error) {
		result, e := me.client.UseAlbV20251030Client().ModifyTargetsInTargetGroupWithContext(ctx, request)
		if e != nil {
			return "", e
		}

		if result == nil || result.Response == nil || result.Response.RequestId == nil || *result.Response.RequestId == "" {
			return "", fmt.Errorf("ModifyTargetsInTargetGroup returned an empty request id")
		}

		return *result.Response.RequestId, nil
	})
}

// RemoveTargetsFromTargetGroup unbinds a backend service from a target group.
// The API is asynchronous and answers with its RequestId only: that id is
// returned here so the caller can poll the job through WaitAlbAsyncJobResult.
func (me *AlbService) RemoveTargetsFromTargetGroup(ctx context.Context, request *albv20251030.RemoveTargetsFromTargetGroupRequest) (requestId string, errRet error) {
	return me.doTargetGroupTargetWriteAction(ctx, request, func() (string, error) {
		result, e := me.client.UseAlbV20251030Client().RemoveTargetsFromTargetGroupWithContext(ctx, request)
		if e != nil {
			return "", e
		}

		if result == nil || result.Response == nil || result.Response.RequestId == nil || *result.Response.RequestId == "" {
			return "", fmt.Errorf("RemoveTargetsFromTargetGroup returned an empty request id")
		}

		return *result.Response.RequestId, nil
	})
}

// doTargetGroupTargetWriteAction runs one retried target group target write
// call and returns the RequestId the asynchronous job is polled with. Every
// target write API answers with an empty response body (only a RequestId), so
// the retry closure is reduced to "perform the call and report the id".
func (me *AlbService) doTargetGroupTargetWriteAction(ctx context.Context, request albWriteRequest, call func() (string, error)) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		id, e := call()
		if e != nil {
			return tccommon.RetryError(e)
		}

		if id == "" {
			return resource.NonRetryableError(fmt.Errorf("api %s returned an empty request id, the asynchronous task cannot be tracked", request.GetAction()))
		}

		requestId = id

		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], async request id[%s]\n", logId, request.GetAction(), request.ToJsonString(), requestId)

	return
}

// DescribeTargetGroupTargets lists the backend services bound to a target
// group. The describe API pages with MaxResults/NextToken, so the loop is
// built into this method: a single-group lookup terminates after the first
// page that no longer answers a NextToken.
func (me *AlbService) DescribeTargetGroupTargets(ctx context.Context, request *albv20251030.DescribeTargetGroupTargetsRequest) (targets []*albv20251030.TargetOutput, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *albv20251030.DescribeTargetGroupTargetsResponse
	)

	targets = make([]*albv20251030.TargetOutput, 0)

	for {
		request.MaxResults = fwHelper.Uint64(albTargetGroupTargetsMaxResults)

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeTargetGroupTargetsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeTargetGroupTargets returned an empty response"))
			}

			response = result

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
				logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			return nil
		})
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
			return nil, errRet
		}

		if len(response.Response.Targets) < 1 {
			break
		}

		targets = append(targets, response.Response.Targets...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return
}

// albTargetGroupWriteCheck describes the whole-resource effect a target
// group write call (create / modify attributes / delete) must have produced
// on the cloud side, verified through DescribeTargetGroups when the
// asynchronous job reports Failed.
type albTargetGroupWriteCheck struct {
	TargetGroupId string
	// ExpectExists is true for Create/Modify (the group must be present with
	// the given name) and false for Delete (the group must be gone).
	ExpectExists bool
	// ExpectName, when set, additionally requires the described group to
	// carry exactly this name (the effect of a Create or a rename Modify).
	ExpectName string
}

// checkAlbTargetGroupWriteApplied reads back the target group and reports
// whether the expected effect of the asynchronous write is visible.
func (me *AlbService) checkAlbTargetGroupWriteApplied(ctx context.Context, check *albTargetGroupWriteCheck) (bool, error) {
	request := albv20251030.NewDescribeTargetGroupsRequest()
	request.TargetGroupIds = []*string{fwHelper.String(check.TargetGroupId)}

	groups, err := me.DescribeTargetGroups(ctx, request)
	if err != nil {
		return false, err
	}

	found := false
	for _, g := range groups {
		if g != nil && g.TargetGroupId != nil && *g.TargetGroupId == check.TargetGroupId {
			found = true
			break
		}
	}

	if !check.ExpectExists {
		return !found, nil
	}

	if !found {
		return false, nil
	}

	if check.ExpectName == "" {
		return true, nil
	}

	for _, g := range groups {
		if g != nil && g.TargetGroupId != nil && *g.TargetGroupId == check.TargetGroupId {
			return g.TargetGroupName != nil && *g.TargetGroupName == check.ExpectName, nil
		}
	}

	return false, nil
}

// albTargetGroupTargetJobCheck describes the effect a target group target
// write call must have produced on the cloud side. It is used when
// DescribeAsyncJobs reports the asynchronous job as Failed: the cloud job
// state machine is not reliable (a Failed job frequently follows a change that
// actually took effect), so the describe API is the source of truth.
type albTargetGroupTargetJobCheck struct {
	TargetGroupId string
	TargetKey     string
	Port          uint64
	// ExpectExists is true for Add/Modify (the target must be present) and
	// false for Remove (the target must be gone).
	ExpectExists bool
	// ExpectWeight, when set, requires the described target to carry exactly
	// this weight (the effect of a Modify call).
	ExpectWeight *uint64
}

// checkAlbTargetGroupTargetJobApplied reads back the target group targets and
// reports whether the expected effect of the asynchronous write is visible.
func (me *AlbService) checkAlbTargetGroupTargetJobApplied(ctx context.Context, check *albTargetGroupTargetJobCheck) (bool, error) {
	request := albv20251030.NewDescribeTargetGroupTargetsRequest()
	request.TargetGroupId = fwHelper.String(check.TargetGroupId)

	targets, err := me.DescribeTargetGroupTargets(ctx, request)
	if err != nil {
		return false, err
	}

	item := findAlbTargetGroupTarget(targets, check.TargetKey, strconv.FormatUint(check.Port, 10))

	if !check.ExpectExists {
		return item == nil, nil
	}

	if item == nil {
		return false, nil
	}

	if check.ExpectWeight != nil {
		if item.Weight == nil {
			return false, nil
		}

		return *item.Weight == *check.ExpectWeight, nil
	}

	return true, nil
}

// WaitAlbAsyncJobResult polls DescribeAsyncJobs until the asynchronous job
// started by an ALB write call (keyed by the RequestId that call answered)
// reaches its terminal state. The polling request construction lives here
// because the request id comes from the previous write call, not the schema.
//
// A Failed job is not taken at face value: the cloud job state machine
// frequently reports Failed for a change that actually took effect, so the
// effect is verified against DescribeTargetGroupTargets through `check` (may
// be nil for callers that have no describe-side check to run). The job's
// ApiName is included in the error so a failure can be attributed to the
// Add/Modify/Remove API that produced it.
func (me *AlbService) WaitAlbAsyncJobResult(ctx context.Context, requestId string, timeout time.Duration, checks ...*albTargetGroupTargetJobCheck) (err error) {

	var check *albTargetGroupTargetJobCheck
	if len(checks) > 0 {
		check = checks[0]
	}
	var (
		logId   = tccommon.GetLogId(ctx)
		request = albv20251030.NewDescribeAsyncJobsRequest()
	)

	request.RequestIds = []*string{fwHelper.String(requestId)}
	request.MaxResults = fwHelper.Uint64(albTargetGroupTargetsMaxResults)

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseAlbV20251030Client().DescribeAsyncJobsWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeAsyncJobs returned an empty response"))
		}

		for _, job := range response.Response.Jobs {
			if job == nil || job.RequestId == nil || *job.RequestId != requestId || job.Status == nil {
				continue
			}

			switch *job.Status {
			case albAsyncJobStatusSucceeded:
				return nil
			case albAsyncJobStatusFailed:
				apiName := ""
				if job.ApiName != nil {
					apiName = *job.ApiName
				}

				if check != nil {
					applied, verifyErr := me.checkAlbTargetGroupTargetJobApplied(ctx, check)
					if verifyErr != nil {
						log.Printf("[WARN]%s api[%s] job %s failed, describe-side verification failed: %s\n", logId, request.GetAction(), requestId, verifyErr.Error())
					} else if applied {
						log.Printf("[WARN]%s api[%s] job %s (%s) reported Failed but the target change is already applied on the cloud side, treating as success\n", logId, request.GetAction(), requestId, apiName)

						return nil
					}
				}

				return resource.NonRetryableError(fmt.Errorf("asynchronous job %s (%s) failed", requestId, apiName))
			case albAsyncJobStatusProcessing:
				return resource.RetryableError(fmt.Errorf("asynchronous job %s is %s", requestId, albAsyncJobStatusProcessing))
			default:
				return resource.RetryableError(fmt.Errorf("asynchronous job %s status is %s", requestId, *job.Status))
			}
		}

		// The job registry is eventually consistent: a write that just settled
		// may not be listed on the first poll.
		return resource.RetryableError(fmt.Errorf("asynchronous job %s is not listed yet", requestId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request id[%s], reason[%s]\n", logId, request.GetAction(), requestId, err.Error())
	}

	return
}

// AssociateListenerAdditionalCertificates binds additional certificates to a
// listener. The API is asynchronous: DescribeAsyncJobs reports the task state
// keyed by the RequestId of this request, so the request id is returned for
// the wait helper.

func (me *AlbService) AssociateListenerAdditionalCertificates(ctx context.Context, request *albv20251030.AssociateListenerAdditionalCertificatesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.AssociateListenerAdditionalCertificatesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().AssociateListenerAdditionalCertificatesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("AssociateListenerAdditionalCertificates returned an empty response"))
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
		errRet = fmt.Errorf("AssociateListenerAdditionalCertificates returned an empty request id")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// DisassociateListenerAdditionalCertificates unbinds additional certificates
// from a listener. The API is asynchronous: DescribeAsyncJobs reports the task
// state keyed by the RequestId of this request, so the request id is returned
// for the wait helper.

func (me *AlbService) DisassociateListenerAdditionalCertificates(ctx context.Context, request *albv20251030.DisassociateListenerAdditionalCertificatesRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DisassociateListenerAdditionalCertificatesResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DisassociateListenerAdditionalCertificatesWithContext(ctx, request)
		if e != nil {
			// Detaching an already-absent binding is reported by the cloud either
			// as ResourceNotFound or as UnsupportedOperation.CertificateNotBound
			// (verified on the real cloud: re-detaching says the certificate is
			// not bound to the listener). Both mean the binding is gone; translate
			// both to the shared sentinel so Delete succeeds idempotently.
			if isAlbResourceNotFoundError(e) || isAlbCertificateNotBoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DisassociateListenerAdditionalCertificates returned an empty response"))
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
		errRet = fmt.Errorf("DisassociateListenerAdditionalCertificates returned an empty request id")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// DescribeListenerCertificates returns every certificate bound to a listener.
// The API pages with NextToken, so the method loops until the full set is
// fetched; the TotalCount field is an internal paging detail and is not
// returned. An empty list is a normal answer, the caller decides not-found.

func (me *AlbService) DescribeListenerCertificates(ctx context.Context, request *albv20251030.DescribeListenerCertificatesRequest) (certificates []*albv20251030.CertificateInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	certificates = make([]*albv20251030.CertificateInfo, 0)

	for {
		var response *albv20251030.DescribeListenerCertificatesResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeListenerCertificatesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeListenerCertificates returned an empty response"))
			}

			response = result

			return nil
		})
		if err != nil {
			errRet = err
			return nil, err
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if len(response.Response.Certificates) < 1 {
			break
		}

		certificates = append(certificates, response.Response.Certificates...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return certificates, nil
}

// DescribeAsyncJobs returns the asynchronous task entries matching the given
// request ids. The API pages with NextToken, so the method loops until the
// full set is fetched.

func (me *AlbService) DescribeAsyncJobs(ctx context.Context, request *albv20251030.DescribeAsyncJobsRequest) (jobs []*albv20251030.Job, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	jobs = make([]*albv20251030.Job, 0)

	for {
		var response *albv20251030.DescribeAsyncJobsResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeAsyncJobsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeAsyncJobs returned an empty response"))
			}

			response = result

			return nil
		})
		if err != nil {
			errRet = err
			return nil, err
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if len(response.Response.Jobs) < 1 {
			break
		}

		jobs = append(jobs, response.Response.Jobs...)

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return jobs, nil
}

// DescribeZones queries the availability zones available to application load
// balancers. The describe API takes no request parameters and returns the
// full list in a single call (no pagination fields), so the retry closure
// above is not wrapped in a loop.
func (me *AlbService) DescribeZones(ctx context.Context, request *albv20251030.DescribeZonesRequest) (zones []*albv20251030.Zone, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeZonesResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeZones(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeZones returned an empty response"))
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

	zones = response.Response.Zones
	return
}

// AssociateBandwidthPackageWithLoadBalancer binds a bandwidth package to a
// load balancer. The API is asynchronous and answers with an empty response
// body: the job is tracked by the request id of this call, so the request id
// is returned for the async wait.
func (me *AlbService) AssociateBandwidthPackageWithLoadBalancer(ctx context.Context, request *albv20251030.AssociateBandwidthPackageWithLoadBalancerRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().AssociateBandwidthPackageWithLoadBalancerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("AssociateBandwidthPackageWithLoadBalancer returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("AssociateBandwidthPackageWithLoadBalancer returned an empty request id")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// DisassociateBandwidthPackageFromLoadBalancer unbinds a bandwidth package
// from a load balancer. The API is asynchronous and answers with an empty
// response body: the job is tracked by the request id of this call, so the
// request id is returned for the async wait.
func (me *AlbService) DisassociateBandwidthPackageFromLoadBalancer(ctx context.Context, request *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (requestId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DisassociateBandwidthPackageFromLoadBalancerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DisassociateBandwidthPackageFromLoadBalancer returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if response.Response.RequestId == nil || *response.Response.RequestId == "" {
		errRet = fmt.Errorf("DisassociateBandwidthPackageFromLoadBalancer returned an empty request id")
		return
	}

	requestId = *response.Response.RequestId
	return
}

// CreateHealthCheckTemplate creates a health check template and returns the
// id assigned by the cloud side. The create API is synchronous.
func (me *AlbService) CreateHealthCheckTemplate(ctx context.Context, request *albv20251030.CreateHealthCheckTemplateRequest) (healthCheckTemplateId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateHealthCheckTemplateResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateHealthCheckTemplateWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("CreateHealthCheckTemplate returned an empty response"))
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

	if response.Response.HealthCheckTemplateId == nil || *response.Response.HealthCheckTemplateId == "" {
		errRet = fmt.Errorf("CreateHealthCheckTemplate returned an empty health check template id")
		return
	}

	healthCheckTemplateId = *response.Response.HealthCheckTemplateId
	return
}

// albHealthCheckTemplatePageSize is the page size used by the built-in
// pagination of DescribeHealthCheckTemplates (the documented maximum of
// MaxResults is 100).
const albHealthCheckTemplatePageSize = 100

// DescribeHealthCheckTemplates queries health check templates. The describe
// API pages with NextToken/MaxResults, so the paging loop is built into this
// method: a unique-id filter naturally terminates after the first round, a
// full query keeps following the NextToken until the last page.
func (me *AlbService) DescribeHealthCheckTemplates(ctx context.Context, request *albv20251030.DescribeHealthCheckTemplatesRequest) (healthCheckTemplates []*albv20251030.HealthCheckTemplate, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.DescribeHealthCheckTemplatesResponse
	maxResults := fmt.Sprintf("%d", albHealthCheckTemplatePageSize)

	healthCheckTemplates = make([]*albv20251030.HealthCheckTemplate, 0)

	for {
		request.MaxResults = &maxResults

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseAlbV20251030Client().DescribeHealthCheckTemplatesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeHealthCheckTemplates returned an empty response"))
			}

			response = result

			return nil
		})
		if err != nil {
			errRet = err
			return
		}

		if len(response.Response.HealthCheckTemplates) < 1 {
			break
		}

		healthCheckTemplates = append(healthCheckTemplates, response.Response.HealthCheckTemplates...)

		if len(response.Response.HealthCheckTemplates) < albHealthCheckTemplatePageSize {
			break
		}

		if response.Response.NextToken == nil || *response.Response.NextToken == "" {
			break
		}

		request.NextToken = response.Response.NextToken
	}

	return
}

// ModifyHealthCheckTemplate updates the health check template configuration.
// The modify API is synchronous.
func (me *AlbService) ModifyHealthCheckTemplate(ctx context.Context, request *albv20251030.ModifyHealthCheckTemplateRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().ModifyHealthCheckTemplateWithContext(ctx, request)
		return e
	})
}

// DeleteHealthCheckTemplates deletes the given health check templates. The
// delete API is synchronous.
func (me *AlbService) DeleteHealthCheckTemplates(ctx context.Context, request *albv20251030.DeleteHealthCheckTemplatesRequest) (errRet error) {
	return me.doLoadBalancerWriteAction(ctx, request, func() error {
		_, e := me.client.UseAlbV20251030Client().DeleteHealthCheckTemplatesWithContext(ctx, request)
		return e
	})
}
