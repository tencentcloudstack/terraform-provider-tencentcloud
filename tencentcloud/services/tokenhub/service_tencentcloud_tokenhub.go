package tokenhub

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tokenhubv20260322 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tokenhub/v20260322"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewTokenhubService returns the TokenHub (tokenhub) service wrapper used by
// the framework reference resources of this product.
func NewTokenhubService(client *connectivity.TencentCloudClient) TokenhubService {
	return TokenhubService{client: client}
}

// TokenhubService groups every TokenHub API call. Each method wraps one SDK
// call with retry, rate limiting and logging; lifecycle code never talks to
// the SDK client directly.
type TokenhubService struct {
	client *connectivity.TencentCloudClient
}

// CreateApiKey creates an API key and returns its id. The create API is
// synchronous: it answers with the new ApiKeyId only, so no task id is
// returned and no async wait is involved.
func (me *TokenhubService) CreateApiKey(ctx context.Context, request *tokenhubv20260322.CreateApiKeyRequest) (apiKeyId string, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tokenhubv20260322.CreateApiKeyResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().CreateApiKey(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create api key failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if response.Response.ApiKeyId == nil || *response.Response.ApiKeyId == "" {
		errRet = fmt.Errorf("api %s returns an empty api key id", request.GetAction())
		return
	}

	apiKeyId = *response.Response.ApiKeyId
	return
}

// DescribeApiKey describes one API key. DescribeApiKey is an exact lookup
// (a single object is returned), so no paging is involved; a response without
// the addressed object is returned as an empty struct and the caller decides
// "not found".
func (me *TokenhubService) DescribeApiKey(ctx context.Context, request *tokenhubv20260322.DescribeApiKeyRequest) (ret *tokenhubv20260322.DescribeApiKeyResponseParams, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tokenhubv20260322.DescribeApiKeyResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().DescribeApiKey(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe api key failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

// ModifyApiKeyInfo updates the name, the remark, the IP whitelist and the
// token quota of one API key.
func (me *TokenhubService) ModifyApiKeyInfo(ctx context.Context, request *tokenhubv20260322.ModifyApiKeyInfoRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().ModifyApiKeyInfo(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify api key info failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// ModifyApiKeyStatus enables or disables one API key.
func (me *TokenhubService) ModifyApiKeyStatus(ctx context.Context, request *tokenhubv20260322.ModifyApiKeyStatusRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().ModifyApiKeyStatus(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify api key status failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// ModifyApiKeyBindings replaces the model / endpoint bindings of one API key.
func (me *TokenhubService) ModifyApiKeyBindings(ctx context.Context, request *tokenhubv20260322.ModifyApiKeyBindingsRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().ModifyApiKeyBindings(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify api key bindings failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// DeleteApiKey deletes one API key. The delete API is synchronous and answers
// with the request id only.
func (me *TokenhubService) DeleteApiKey(ctx context.Context, request *tokenhubv20260322.DeleteApiKeyRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().DeleteApiKey(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete api key failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}
