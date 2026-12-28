package cngw

import (
	"context"
	"fmt"
	"log"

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

// CreateCloudNativeAPIGatewayMCPServer creates an MCP server and returns its
// server id. The API is synchronous. Request and response bodies are not
// logged because the MCP server configuration may carry a Redis password.
func (me *CngwService) CreateCloudNativeAPIGatewayMCPServer(ctx context.Context, request *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerRequest) (serverId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().CreateCloudNativeAPIGatewayMCPServer(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success\n", logId, request.GetAction())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create mcp server failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create mcp server failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil || response.Response.Result.ID == nil || *response.Response.Result.ID == "" {
		err = fmt.Errorf("api %s returns empty mcp server id", request.GetAction())
		return
	}

	serverId = *response.Response.Result.ID

	return
}

// DescribeCloudNativeAPIGatewayMCPServer reads one MCP server by gateway id
// and server id. A null Result means the MCP server does not exist.
func (me *CngwService) DescribeCloudNativeAPIGatewayMCPServer(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (item *cngwv20230418.AIGWMCPServer, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayMCPServer(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success\n", logId, request.GetAction())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe mcp server failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe mcp server failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Result == nil {
		return nil, nil
	}

	item = response.Response.Result

	return
}

// ModifyCloudNativeAPIGatewayMCPServer modifies an MCP server. Request and
// response bodies are not logged because the configuration may carry a Redis
// password.
func (me *CngwService) ModifyCloudNativeAPIGatewayMCPServer(ctx context.Context, request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().ModifyCloudNativeAPIGatewayMCPServer(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success\n", logId, request.GetAction())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify mcp server failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify mcp server failed, reason:%+v", logId, err)
	}

	return
}

// DeleteCloudNativeAPIGatewayMCPServer deletes an MCP server.
func (me *CngwService) DeleteCloudNativeAPIGatewayMCPServer(ctx context.Context, request *cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().DeleteCloudNativeAPIGatewayMCPServer(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success\n", logId, request.GetAction())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete mcp server failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete mcp server failed, reason:%+v", logId, err)
	}

	return
}
