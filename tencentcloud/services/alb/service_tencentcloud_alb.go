package alb

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewAlbService creates the service that wraps every Application Load Balancer
// API call with retry, rate limiting and logging.
func NewAlbService(client *connectivity.TencentCloudClient) AlbService {
	return AlbService{client: client}
}

// AlbService wraps the Application Load Balancer SDK client.
type AlbService struct {
	client *connectivity.TencentCloudClient
}

// CreateLoadBalancer creates a load balancer and returns its id. The API is
// synchronous, so no asynchronous task id is returned.
func (me *AlbService) CreateLoadBalancer(ctx context.Context, request *albv20251030.CreateLoadBalancerRequest) (loadBalancerId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var response *albv20251030.CreateLoadBalancerResponse

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateLoadBalancer(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create load balancer failed, Response is nil"))
		}

		response = result
		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s create load balancer failed, reason:%+v", logId, errRet)
		return
	}

	if response.Response.LoadBalancerId == nil {
		errRet = fmt.Errorf("api %s returns empty load balancer id", request.GetAction())
		return
	}

	loadBalancerId = *response.Response.LoadBalancerId
	return
}

// DescribeLoadBalancerDetail reads one load balancer by id. DescribeLoadBalancerDetail
// is an exact-lookup API: a response without the detail object is reported with
// the shared fwHelper.ErrNotFound sentinel (structural not-found judgment).
func (me *AlbService) DescribeLoadBalancerDetail(ctx context.Context, request *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.LoadBalancerDetail, error) {
	logId := tccommon.GetLogId(ctx)

	var response *albv20251030.DescribeLoadBalancerDetailResponse

	errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeLoadBalancerDetail(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe load balancer detail failed, Response is nil"))
		}

		response = result
		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s describe load balancer detail failed, reason:%+v", logId, errRet)
		return nil, errRet
	}

	if response.Response.LoadBalancerDetail == nil || response.Response.LoadBalancerDetail.LoadBalancerId == nil {
		return nil, fwHelper.ErrNotFound
	}

	return response.Response.LoadBalancerDetail, nil
}

// ModifyLoadBalancerAttributes updates the attributes of a load balancer. The
// API is synchronous, so no asynchronous task id is returned.
func (me *AlbService) ModifyLoadBalancerAttributes(ctx context.Context, request *albv20251030.ModifyLoadBalancerAttributesRequest) error {
	logId := tccommon.GetLogId(ctx)

	errRet := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyLoadBalancerAttributes(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify load balancer attributes failed, Response is nil"))
		}

		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s modify load balancer attributes failed, reason:%+v", logId, errRet)
	}

	return errRet
}

// DeleteLoadBalancers deletes a load balancer by id. The API takes a list of
// ids; this resource always passes exactly one id. It is synchronous.
func (me *AlbService) DeleteLoadBalancers(ctx context.Context, request *albv20251030.DeleteLoadBalancersRequest) error {
	logId := tccommon.GetLogId(ctx)

	errRet := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteLoadBalancers(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete load balancers failed, Response is nil"))
		}

		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s delete load balancers failed, reason:%+v", logId, errRet)
	}

	return errRet
}
