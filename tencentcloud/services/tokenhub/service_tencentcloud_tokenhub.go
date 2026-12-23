package tokenhub

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
	sdkjson "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
	tokenhubv20260322 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tokenhub/v20260322"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

const (
	// tokenhubServiceName is the SDK service (module) name of the product, the
	// value the common-request path needs to build the endpoint.
	tokenhubServiceName = "tokenhub"

	// tokenhubApiKeyParamIpWhitelist / tokenhubApiKeyParamQuotasDesired are the
	// request field names [ModifyApiKeyInfo] takes as lists. They are needed by
	// the explicit-empty-list path below, which addresses the fields by name.
	tokenhubApiKeyParamIpWhitelist   = "IpWhitelist"
	tokenhubApiKeyParamQuotasDesired = "QuotasDesired"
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

// DescribeApiKey describes one API key. DescribeApiKey is an exact lookup (a
// single object is returned), so no paging is involved.
//
// A key that no longer exists is NOT reported as an empty object by this API:
// the cloud answers with a `ResourceNotFound` (or `ResourceNotFound.*`) SDK
// error. That error is translated into the shared fwHelper.ErrNotFound sentinel
// so Read can drop the resource from state and the post-write read-backs can
// tell "gone" from a transport failure. Every other error keeps its normal
// retry classification.
func (me *TokenhubService) DescribeApiKey(ctx context.Context, request *tokenhubv20260322.DescribeApiKeyRequest) (ret *tokenhubv20260322.DescribeApiKeyResponseParams, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tokenhubv20260322.DescribeApiKeyResponse
	)

	defer func() {
		if errRet != nil && !errors.Is(errRet, fwHelper.ErrNotFound) {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTokenhubV20260322Client().DescribeApiKey(request)
		if e != nil {
			if isTokenhubResourceNotFoundError(e) {
				return resource.NonRetryableError(fwHelper.ErrNotFound)
			}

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

// isTokenhubResourceNotFoundError reports whether the SDK error means "the
// addressed resource does not exist". The TokenHub API documents the generic
// `ResourceNotFound` code together with its resource-specific sub-codes, so the
// whole family is matched by prefix.
func isTokenhubResourceNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	var sdkErr *sdkErrors.TencentCloudSDKError
	if !errors.As(err, &sdkErr) {
		return false
	}

	return sdkErr.GetCode() == tokenhubv20260322.RESOURCENOTFOUND ||
		strings.HasPrefix(sdkErr.GetCode(), tokenhubv20260322.RESOURCENOTFOUND+".")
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

// ModifyApiKeyInfoWithEmptyLists sends ModifyApiKeyInfo with the given list
// fields encoded as EXPLICIT EMPTY JSON arrays.
//
// The typed SDK request cannot express that: every model field is tagged
// `omitnil,omitempty` and the provider switches the SDK encoder to
// `OmitEmpty`, so a known-empty slice is dropped from the JSON body and the
// cloud keeps the previous value. The API does accept an empty array as
// "clear this list" (see the IpWhitelist and QuotasDesired documentation), so
// the call goes through the common-request path that encodes the body from an
// explicit map (same approach as the ccn
// ReplaceCcnRouteTableInputPolicys call).
func (me *TokenhubService) ModifyApiKeyInfoWithEmptyLists(ctx context.Context, request *tokenhubv20260322.ModifyApiKeyInfoRequest, emptyLists ...string) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	action := "ModifyApiKeyInfo"

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, action, errRet.Error())
		}
	}()

	body := make(map[string]interface{}, len(emptyLists)+6)
	raw, e := sdkjson.Marshal(request)
	if e != nil {
		errRet = fmt.Errorf("build %s request body failed: %v", action, e)
		return
	}

	if e = sdkjson.Unmarshal(raw, &body); e != nil {
		errRet = fmt.Errorf("build %s request body failed: %v", action, e)
		return
	}

	for _, field := range emptyLists {
		body[field] = []interface{}{}
	}

	raw, e = sdkjson.Marshal(body)
	if e != nil {
		errRet = fmt.Errorf("build %s request body failed: %v", action, e)
		return
	}

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(action)

		commonRequest := tchttp.NewCommonRequest(tokenhubServiceName, tokenhubv20260322.APIVersion, action)
		if e := commonRequest.SetActionParameters(body); e != nil {
			return resource.NonRetryableError(fmt.Errorf("build %s request failed: %v", action, e))
		}

		response := tchttp.NewCommonResponse()
		if e := me.client.UseOmitNilClient(tokenhubServiceName).Send(commonRequest, response); e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, action, string(raw), response.GetBody())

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
