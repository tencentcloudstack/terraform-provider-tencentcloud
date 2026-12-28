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

// AddCloudNativeAPIGatewayToolsToMCPToolGroup adds MCP Tools to an MCP Tool
// group. The API is synchronous.
func (me *CngwService) AddCloudNativeAPIGatewayToolsToMCPToolGroup(ctx context.Context, request *cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().AddCloudNativeAPIGatewayToolsToMCPToolGroup(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("add mcp tool group tools failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s add mcp tool group tools failed, reason:%+v", logId, err)
	}

	return
}

// RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup removes MCP Tools from an
// MCP Tool group. The API is synchronous.
func (me *CngwService) RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup(ctx context.Context, request *cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("remove mcp tool group tools failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s remove mcp tool group tools failed, reason:%+v", logId, err)
	}

	return
}

// DescribeCloudNativeAPIGatewayMCPToolGroupToolList lists the MCP Tools bound
// to an MCP Tool group. The API is paginated, so the method loops until the
// last page is read and returns the full list.
func (me *CngwService) DescribeCloudNativeAPIGatewayMCPToolGroupToolList(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) (items []*cngwv20230418.AIGWGroupToolItem, err error) {
	var (
		logId           = tccommon.GetLogId(ctx)
		offset   uint64 = 0
		limit    uint64 = 100
		response *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse
	)

	for {
		request.Offset = &offset
		request.Limit = &limit

		err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayMCPToolGroupToolList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe mcp tool group tools failed, Response is nil."))
			}

			response = result
			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s describe mcp tool group tools failed, reason:%+v", logId, err)
			return nil, err
		}

		if response.Response.Result == nil || len(response.Response.Result.DataList) < 1 {
			break
		}

		items = append(items, response.Response.Result.DataList...)
		if len(response.Response.Result.DataList) < int(limit) {
			break
		}

		offset += limit
	}

	return
}
