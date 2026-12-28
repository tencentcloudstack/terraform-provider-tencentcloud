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

// AddCloudNativeAPIGatewayConsumerGroupAuth grants a consumer group access to
// a gateway resource. The API is synchronous.
func (me *CngwService) AddCloudNativeAPIGatewayConsumerGroupAuth(ctx context.Context, request *cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().AddCloudNativeAPIGatewayConsumerGroupAuth(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("add consumer group auth failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s add consumer group auth failed, reason:%+v", logId, err)
	}

	return
}

// RemoveCloudNativeAPIGatewayConsumerGroupAuth revokes a consumer group's
// access to a gateway resource. The API is synchronous.
func (me *CngwService) RemoveCloudNativeAPIGatewayConsumerGroupAuth(ctx context.Context, request *cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCngwV20230418Client().RemoveCloudNativeAPIGatewayConsumerGroupAuth(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("remove consumer group auth failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s remove consumer group auth failed, reason:%+v", logId, err)
	}

	return
}

// DescribeCloudNativeAPIGatewayConsumerGroupList returns every consumer group
// of a gateway, paging through the API internally.
func (me *CngwService) DescribeCloudNativeAPIGatewayConsumerGroupList(ctx context.Context, request *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListRequest) (consumerGroups []*cngwv20230418.CNAPIGwConsumerGroup, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse
		offset   uint64 = 0
		limit    uint64 = 100
	)

	defer func() {
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), err.Error())
		}
	}()

	for {
		request.Offset = &offset
		request.Limit = &limit

		err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCngwV20230418Client().DescribeCloudNativeAPIGatewayConsumerGroupList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe consumer group list failed, Response is nil."))
			}

			response = result
			return nil
		})
		if err != nil {
			return nil, err
		}

		if response.Response.Result == nil || len(response.Response.Result.ConsumerGroups) < 1 {
			break
		}

		consumerGroups = append(consumerGroups, response.Response.Result.ConsumerGroups...)
		if len(response.Response.Result.ConsumerGroups) < int(limit) {
			break
		}

		offset += limit
	}

	return consumerGroups, nil
}
