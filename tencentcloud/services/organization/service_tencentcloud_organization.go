package organization

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewOrganizationService returns an OrganizationService backed by the shared
// provider client. Every organization API call lives in this service.
func NewOrganizationService(client *connectivity.TencentCloudClient) OrganizationService {
	return OrganizationService{client: client}
}

// OrganizationService wraps the versioned organization SDK client and holds
// every API call with retry and logging.
type OrganizationService struct {
	client *connectivity.TencentCloudClient
}

// AttachPolicy binds a policy to an organization target (a member account or
// a department node). The API is synchronous.
func (me *OrganizationService) AttachPolicy(ctx context.Context, request *organizationv20210331.AttachPolicyRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().AttachPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("attach policy failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s attach policy failed, reason:%+v", logId, err)
	}

	return
}

// DetachPolicy unbinds a policy from an organization target (a member account
// or a department node). The API is synchronous.
func (me *OrganizationService) DetachPolicy(ctx context.Context, request *organizationv20210331.DetachPolicyRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().DetachPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("detach policy failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s detach policy failed, reason:%+v", logId, err)
	}

	return
}

// ListPoliciesForTarget returns the full list of policies associated with an
// organization target. The API paginates with Page/Rp, so the paging loop is
// built into this method and every request is wrapped in retry.
func (me *OrganizationService) ListPoliciesForTarget(ctx context.Context, request *organizationv20210331.ListPoliciesForTargetRequest) (policies []*organizationv20210331.ListPoliciesForTarget, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *organizationv20210331.ListPoliciesForTargetResponse
		page     = uint64(1)
		limit    = uint64(200)
	)

	policies = make([]*organizationv20210331.ListPoliciesForTarget, 0)

	for {
		request.Page = &page
		request.Rp = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseOrganizationV20210331Client().ListPoliciesForTarget(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list policies for target failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s list policies for target failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.List) < 1 {
			break
		}

		policies = append(policies, response.Response.List...)

		if len(response.Response.List) < int(limit) {
			break
		}

		page++
	}

	return
}
