package cngw

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewCngwService returns a CngwService bound to the given client.
func NewCngwService(client *connectivity.TencentCloudClient) CngwService {
	return CngwService{client: client}
}

// CngwService wraps the versioned SDK client of the cngw product: every API
// call lives here, with retry and logging.
type CngwService struct {
	client *connectivity.TencentCloudClient
}

// CreateCloudNativeAPIGatewayLLMModelService creates an LLM model service and
// returns its model service id. The API is synchronous.
func (me *CngwService) CreateCloudNativeAPIGatewayLLMModelService(ctx context.Context, request *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceRequest) (modelServiceId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().CreateCloudNativeAPIGatewayLLMModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create llm model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create llm model service failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ModelServiceId == nil || *response.Response.ModelServiceId == "" {
		err = fmt.Errorf("api %s returns empty model service id", request.GetAction())
		return
	}

	modelServiceId = *response.Response.ModelServiceId

	return
}

// DescribeCloudNativeAPIGatewayLLMModelService reads one LLM model service by
// its exact identity. A null Result means the model service does not exist.
func (me *CngwService) DescribeCloudNativeAPIGatewayLLMModelService(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (item *cngwv20230418.CloudNativeAPIGatewayLLMModelService, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayLLMModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe llm model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe llm model service failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil {
		return nil, nil
	}

	item = response.Response.Result

	return
}

// ModifyCloudNativeAPIGatewayLLMModelService modifies an LLM model service.
func (me *CngwService) ModifyCloudNativeAPIGatewayLLMModelService(ctx context.Context, request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().ModifyCloudNativeAPIGatewayLLMModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify llm model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify llm model service failed, reason:%+v", logId, err)
	}

	return
}

// DeleteCloudNativeAPIGatewayLLMModelService deletes an LLM model service.
func (me *CngwService) DeleteCloudNativeAPIGatewayLLMModelService(ctx context.Context, request *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DeleteCloudNativeAPIGatewayLLMModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete llm model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete llm model service failed, reason:%+v", logId, err)
	}

	return
}

// CreateCloudNativeAPIGateway creates a cloud native API gateway instance and
// returns its gateway id. The API is synchronous.
func (me *CngwService) CreateCloudNativeAPIGateway(ctx context.Context, request *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (gatewayId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.CreateCloudNativeAPIGatewayResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().CreateCloudNativeAPIGateway(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create cloud native api gateway failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create cloud native api gateway failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil || response.Response.Result.GatewayId == nil || *response.Response.Result.GatewayId == "" {
		err = fmt.Errorf("api %s returns empty gateway id", request.GetAction())
		return
	}

	gatewayId = *response.Response.Result.GatewayId

	return
}

// DescribeCloudNativeAPIGateway reads one cloud native API gateway by its exact
// identity. A null Result means the gateway does not exist.
func (me *CngwService) DescribeCloudNativeAPIGateway(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (item *cngwv20230418.DescribeCloudNativeAPIGatewayResult, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGateway(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe cloud native api gateway failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe cloud native api gateway failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil {
		return nil, nil
	}

	item = response.Response.Result

	return
}

// ModifyCloudNativeAPIGateway modifies the basic information of a cloud native
// API gateway.
func (me *CngwService) ModifyCloudNativeAPIGateway(ctx context.Context, request *cngwv20230418.ModifyCloudNativeAPIGatewayRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().ModifyCloudNativeAPIGateway(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify cloud native api gateway failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify cloud native api gateway failed, reason:%+v", logId, err)
	}

	return
}

// DeleteCloudNativeAPIGateway deletes a cloud native API gateway instance.
func (me *CngwService) DeleteCloudNativeAPIGateway(ctx context.Context, request *cngwv20230418.DeleteCloudNativeAPIGatewayRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DeleteCloudNativeAPIGateway(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete cloud native api gateway failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete cloud native api gateway failed, reason:%+v", logId, err)
	}

	return
}

// WaitCloudNativeAPIGatewayCreated polls DescribeCloudNativeAPIGateway until
// the gateway reaches the Running state. The create API is asynchronous and
// returns no task id, so the gateway status itself is the completion signal.
func (me *CngwService) WaitCloudNativeAPIGatewayCreated(ctx context.Context, gatewayId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = cngwv20230418.NewDescribeCloudNativeAPIGatewayRequest()
	)

	request.GatewayId = &gatewayId
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGateway(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe cloud native api gateway failed, Response is nil."))
		}

		if response.Response.Result == nil {
			return resource.NonRetryableError(fmt.Errorf("cloud native api gateway %s not found while waiting for creation", gatewayId))
		}

		status := ""
		if response.Response.Result.Status != nil {
			status = *response.Response.Result.Status
		}

		switch status {
		case "Running":
			return nil
		case "Failed", "CreateFailed":
			return resource.NonRetryableError(fmt.Errorf("cloud native api gateway %s creation failed with status %s", gatewayId, status))
		default:
			return resource.RetryableError(fmt.Errorf("cloud native api gateway %s status is %s, waiting for Running", gatewayId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, gateway[%s], reason[%s]\n", logId, request.GetAction(), gatewayId, err.Error())
	}

	return
}
