package organization

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewOrganizationService(client *connectivity.TencentCloudClient) OrganizationService {
	return OrganizationService{client: client}
}

// OrganizationService wraps the versioned SDK client of the organization
// product: every API call lives here, with retry and logging.
type OrganizationService struct {
	client *connectivity.TencentCloudClient
}

// DescribeListPolicies returns the full policy list matching the request
// filters. The API pages with Page/Rp, so the method loops until the last page
// and returns the aggregated list; the total count stays an internal detail.
func (me *OrganizationService) DescribeListPolicies(ctx context.Context, request *organizationv20210331.ListPoliciesRequest) (policies []*organizationv20210331.ListPolicyNode, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *organizationv20210331.ListPoliciesResponse
		page     = uint64(1)
		rp       = uint64(200)
	)

	policies = make([]*organizationv20210331.ListPolicyNode, 0)

	for {
		request.Page = &page
		request.Rp = &rp
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseOrganizationV20210331Client().ListPolicies(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list policies failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s list policies failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.List) < 1 {
			break
		}

		policies = append(policies, response.Response.List...)

		if len(response.Response.List) < int(rp) {
			break
		}

		page += 1
	}

	return
}
