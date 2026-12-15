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

func NewCetcdService(client *connectivity.TencentCloudClient) CetcdService {
	return CetcdService{client: client}
}

// CetcdService wraps the versioned SDK client of the cetcd product: every API
// call lives here, with retry and logging.
type CetcdService struct {
	client *connectivity.TencentCloudClient
}

// DescribeEtcdRegions returns the full list of regions supported by etcd.
// The request has no pagination fields, so a single retried call is enough.
func (me *CetcdService) DescribeEtcdRegions(ctx context.Context, request *cetcdv20220325.DescribeEtcdRegionsRequest) (regions []*cetcdv20220325.RegionInstance, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdRegionsResponse
	)

	regions = make([]*cetcdv20220325.RegionInstance, 0)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdRegions(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd regions failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe etcd regions failed, reason:%+v", logId, err)
		return nil, err
	}

	if len(response.Response.Regions) > 0 {
		regions = append(regions, response.Response.Regions...)
	}

	return
}
