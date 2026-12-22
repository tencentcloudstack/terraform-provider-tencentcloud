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

// albAsyncJobStatusSucceeded and albAsyncJobStatusFailed are the terminal
// states of a Job reported by DescribeAsyncJobs.
const (
	albAsyncJobStatusSucceeded = "Succeeded"
	albAsyncJobStatusFailed    = "Failed"
)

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

// DescribeAsyncJobs queries the asynchronous jobs identified by the given
// request ids and returns the full job list.
func (me *AlbService) DescribeAsyncJobs(ctx context.Context, request *albv20251030.DescribeAsyncJobsRequest) (jobs []*albv20251030.Job, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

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

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	jobs = response.Response.Jobs
	return
}

// WaitAlbAsyncJobResult polls DescribeAsyncJobs with the request id of an
// asynchronous write until the job reaches a terminal state. The ALB async
// write APIs answer with an empty response body (only a RequestId), so the
// request id of the write call is the job identifier.
func (me *AlbService) WaitAlbAsyncJobResult(ctx context.Context, requestId string, timeout time.Duration) (errRet error) {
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

		for _, job := range response.Response.Jobs {
			if job == nil || job.Status == nil {
				continue
			}

			switch *job.Status {
			case albAsyncJobStatusSucceeded:
				return nil
			case albAsyncJobStatusFailed:
				return resource.NonRetryableError(fmt.Errorf("async job %s failed", requestId))
			}
		}

		return resource.RetryableError(fmt.Errorf("async job %s is still processing", requestId))
	})
	if err != nil {
		errRet = err
		log.Printf("[CRITAL]%s api[%s] fail, requestId[%s], reason[%s]\n", logId, request.GetAction(), requestId, err.Error())
	}

	return
}
