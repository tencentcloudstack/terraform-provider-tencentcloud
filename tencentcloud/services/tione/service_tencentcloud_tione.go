package tione

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewTioneService constructs the tione product service.
func NewTioneService(client *connectivity.TencentCloudClient) TioneService {
	return TioneService{client: client}
}

// TioneService wraps the versioned SDK client of the tione product: every API
// call lives here, with retry and logging.
type TioneService struct {
	client *connectivity.TencentCloudClient
}

// CreateModelService creates a model service and returns the created service
// id (the ServiceId field of the create response). The API is synchronous, so
// no task id is returned.
func (me *TioneService) CreateModelService(ctx context.Context, request *tionev20211111.CreateModelServiceRequest) (serviceId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.CreateModelServiceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().CreateModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create model service failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Service == nil || response.Response.Service.ServiceId == nil {
		err = fmt.Errorf("api %s returns empty service id", request.GetAction())
		return
	}

	serviceId = *response.Response.Service.ServiceId

	return
}

// DescribeModelService describes a single model service by its exact id. A
// nil item is the confirmed not-found signal (the describe API is an exact
// query, not a list).
func (me *TioneService) DescribeModelService(ctx context.Context, request *tionev20211111.DescribeModelServiceRequest) (service *tionev20211111.Service, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeModelServiceResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe model service failed, reason:%+v", logId, err)
		return nil, err
	}

	if response.Response.Service == nil {
		return nil, nil
	}

	service = response.Response.Service

	return
}

// ModifyModelService updates a model service. The API is synchronous, so only
// the error is returned.
func (me *TioneService) ModifyModelService(ctx context.Context, request *tionev20211111.ModifyModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().ModifyModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify model service failed, reason:%+v", logId, err)
	}

	return
}

// DeleteModelService deletes a model service. The API is synchronous, so only
// the error is returned.
func (me *TioneService) DeleteModelService(ctx context.Context, request *tionev20211111.DeleteModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DeleteModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete model service failed, reason:%+v", logId, err)
	}

	return
}
