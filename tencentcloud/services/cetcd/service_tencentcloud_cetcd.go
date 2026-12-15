package cetcd

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewCetcdService returns the CETCD (Cloud Native etcd) service wrapper used
// by the framework reference data sources of this product.
func NewCetcdService(client *connectivity.TencentCloudClient) CetcdService {
	return CetcdService{client: client}
}

// CetcdService wraps the versioned SDK client of the cetcd product: every API
// call lives here, with retry and logging.
type CetcdService struct {
	client *connectivity.TencentCloudClient
}

func (me *CetcdService) DescribeEtcdAvailableVersions(ctx context.Context, request *cetcdv20220325.DescribeEtcdAvailableVersionsRequest) (versions []*cetcdv20220325.VersionInstance, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdAvailableVersionsResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdAvailableVersions(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd available versions failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	versions = response.Response.Versions
	return
}

// DescribeRPCMethodList queries the gRPC method list of the given etcd
// instance pod. The API pages with Offset/Limit, so the full list is fetched
// by the built-in paging loop and TotalCount stays an internal detail.
func (me *CetcdService) DescribeRPCMethodList(ctx context.Context, request *cetcdv20220325.DescribeRPCMethodListRequest) (methodList []*cetcdv20220325.RPCMethod, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeRPCMethodListResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	methodList = make([]*cetcdv20220325.RPCMethod, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCetcdV20220325Client().DescribeRPCMethodList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe rpc method list failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe rpc method list failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.MethodList) < 1 {
			break
		}

		methodList = append(methodList, response.Response.MethodList...)

		if len(response.Response.MethodList) < int(limit) {
			break
		}

		offset += limit
	}

	return
}
