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

// DescribeCloudNativeAPIGatewayMCPServerAuth reads the MCP server
// authentication configuration of one MCP server. A nil Result means the
// configuration does not exist and is reported as fwHelper.ErrNotFound.
func (me *CngwService) DescribeCloudNativeAPIGatewayMCPServerAuth(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (item *cngwv20230418.AIGWMCPServerAuthResult, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayMCPServerAuth(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe mcp server auth failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe mcp server auth failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil {
		return nil, fwHelper.ErrNotFound
	}

	item = response.Response.Result

	return
}

// ModifyCloudNativeAPIGatewayMCPServerAuth modifies the MCP server
// authentication configuration.
func (me *CngwService) ModifyCloudNativeAPIGatewayMCPServerAuth(ctx context.Context, request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().ModifyCloudNativeAPIGatewayMCPServerAuth(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify mcp server auth failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify mcp server auth failed, reason:%+v", logId, err)
	}

	return
}
