package alb

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
)

// NewAlbService returns the ALB service backed by the given client.
func NewAlbService(client *connectivity.TencentCloudClient) AlbService {
	return AlbService{client: client}
}

// AlbService wraps the ALB SDK calls used by the framework managed
// resources of the product.
type AlbService struct {
	client *connectivity.TencentCloudClient
}

// CreateListener creates a listener and returns the listener id from the
// create response. The create API is synchronous and returns no task id.
func (me *AlbService) CreateListener(ctx context.Context, request *albv20251030.CreateListenerRequest) (listenerId string, errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *albv20251030.CreateListenerResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().CreateListenerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	if response == nil || response.Response == nil {
		errRet = fmt.Errorf("CreateListener returned an empty response")
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response.ListenerId != nil {
		listenerId = *response.Response.ListenerId
	}

	return
}

// DescribeListenerDetail reads a single listener by its load balancer and
// listener id. Returning nil (without error) means the listener is confirmed
// absent on the cloud side (not-found): an empty answer (no object / nil
// listener id) is the structural not-found signal.
func (me *AlbService) DescribeListenerDetail(ctx context.Context, loadBalancerId, listenerId string) (listener *albv20251030.DescribeListenerDetailResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "DescribeListenerDetail", loadBalancerId+"/"+listenerId, errRet.Error())
		}
	}()

	request := albv20251030.NewDescribeListenerDetailRequest()
	request.LoadBalancerId = fwHelper.String(loadBalancerId)
	request.ListenerId = fwHelper.String(listenerId)

	var response *albv20251030.DescribeListenerDetailResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DescribeListenerDetailWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	if response == nil || response.Response == nil {
		errRet = fmt.Errorf("DescribeListenerDetail returned an empty response")
		return
	}

	// Empty answer = the listener no longer exists = confirmed not-found
	// (structural judgement, never an error-code special case).
	if response.Response.ListenerId == nil {
		return nil, nil
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	listener = response.Response
	return
}

// ModifyListenerAttributes modifies the mutable attributes of a listener.
// The API is synchronous and returns no task id.
func (me *AlbService) ModifyListenerAttributes(ctx context.Context, request *albv20251030.ModifyListenerAttributesRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().ModifyListenerAttributesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyListenerAttributes returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// DeleteListener deletes listeners of a load balancer. The API is
// synchronous and returns no task id.
func (me *AlbService) DeleteListener(ctx context.Context, request *albv20251030.DeleteListenerRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseAlbV20251030Client().DeleteListenerWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DeleteListener returned an empty response"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}
