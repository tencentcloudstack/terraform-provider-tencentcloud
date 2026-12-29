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

// organizationListPageSize is the maximum page size documented by the
// ListTargetsForPolicy API.
const organizationListPageSize = uint64(200)

// NewOrganizationService returns an OrganizationService backed by the shared
// provider client. It is used by the terraform-plugin-framework resources of
// the organization product.
func NewOrganizationService(client *connectivity.TencentCloudClient) OrganizationService {
	return OrganizationService{client: client}
}

// OrganizationService wraps the versioned organization SDK client: every API
// call lives here, with retry and logging.
type OrganizationService struct {
	client *connectivity.TencentCloudClient
}

// AttachPolicy attaches a policy to a target (member account or department).
// The API is synchronous: it answers with the request id only, so no task id
// is returned and no async wait is involved.
func (me *OrganizationService) AttachPolicy(ctx context.Context, request *organizationv20210331.AttachPolicyRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().AttachPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("attach policy failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// DetachPolicy detaches a policy from a target (member account or department).
// The API is synchronous: it answers with the request id only, so no task id
// is returned and no async wait is involved.
func (me *OrganizationService) DetachPolicy(ctx context.Context, request *organizationv20210331.DetachPolicyRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().DetachPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("detach policy failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if err != nil {
		errRet = err
	}

	return
}

// ListTargetsForPolicy returns the full list of targets associated with the
// given policy. The API is page-based (Page/Rp), so this method loops until
// the last page is reached.
func (me *OrganizationService) ListTargetsForPolicy(ctx context.Context, request *organizationv20210331.ListTargetsForPolicyRequest) (targets []*organizationv20210331.ListTargetsForPolicyNode, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *organizationv20210331.ListTargetsForPolicyResponse
		rp       = organizationListPageSize
		page     = uint64(1)
	)

	targets = make([]*organizationv20210331.ListTargetsForPolicyNode, 0)

	for {
		request.Rp = &rp
		request.Page = &page

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseOrganizationV20210331Client().ListTargetsForPolicy(request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list targets for policy failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			response = result
			return nil
		})
		if errRet != nil {
			log.Printf("[CRITAL]%s list targets for policy failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		items := response.Response.List
		if len(items) < 1 {
			break
		}

		targets = append(targets, items...)

		if len(items) < int(rp) {
			break
		}

		page += 1
	}

	return
}
