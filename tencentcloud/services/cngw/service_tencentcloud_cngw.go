package cngw

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewCngwService returns the Cloud Native API Gateway service wrapper.
func NewCngwService(client *connectivity.TencentCloudClient) CngwService {
	return CngwService{client: client}
}

// CngwService wraps the versioned Cloud Native API Gateway SDK client:
// every API call lives here, with retry and logging.
type CngwService struct {
	client *connectivity.TencentCloudClient
}

// CreateCloudNativeAPIGatewayLLMModelAPI creates a model API and returns its id.
func (me *CngwService) CreateCloudNativeAPIGatewayLLMModelAPI(ctx context.Context, request *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIRequest) (modelAPIId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().CreateCloudNativeAPIGatewayLLMModelAPI(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create cngw llm model api failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create cngw llm model api failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ModelAPIId == nil || *response.Response.ModelAPIId == "" {
		err = fmt.Errorf("api %s returns empty model api id", request.GetAction())
		return
	}

	modelAPIId = *response.Response.ModelAPIId

	return
}

// DescribeCloudNativeAPIGatewayLLMModelAPI queries one model API by gateway
// id and model API id. A missing model API yields fwHelper.ErrNotFound.
func (me *CngwService) DescribeCloudNativeAPIGatewayLLMModelAPI(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (modelAPI *cngwv20230418.CloudNativeAPIGatewayLLMModelAPI, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayLLMModelAPI(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe cngw llm model api failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe cngw llm model api failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil {
		return nil, fwHelper.ErrNotFound
	}

	modelAPI = response.Response.Result

	return
}

// ModifyCloudNativeAPIGatewayLLMModelAPI modifies a model API.
func (me *CngwService) ModifyCloudNativeAPIGatewayLLMModelAPI(ctx context.Context, request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().ModifyCloudNativeAPIGatewayLLMModelAPI(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify cngw llm model api failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify cngw llm model api failed, reason:%+v", logId, err)
	}

	return
}

// DeleteCloudNativeAPIGatewayLLMModelAPI deletes a model API.
func (me *CngwService) DeleteCloudNativeAPIGatewayLLMModelAPI(ctx context.Context, request *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DeleteCloudNativeAPIGatewayLLMModelAPI(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete cngw llm model api failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete cngw llm model api failed, reason:%+v", logId, err)
	}

	return
}
