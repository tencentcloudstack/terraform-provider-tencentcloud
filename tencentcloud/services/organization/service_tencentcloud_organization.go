package organization

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// organizationListPoliciesForTargetPageSize is the page size used when the
// service loops through ListPoliciesForTarget pages. The cloud API documents
// 200 as the maximum value of Rp.
const organizationListPoliciesForTargetPageSize uint64 = 200

// NewOrganizationService returns an OrganizationService bound to the given
// client.
func NewOrganizationService(client *connectivity.TencentCloudClient) OrganizationService {
	return OrganizationService{client: client}
}

// OrganizationService wraps the versioned SDK client of the organization
// product: every API call lives here, with retry and logging.
type OrganizationService struct {
	client *connectivity.TencentCloudClient
}

// DescribeListPoliciesForTarget returns the full list of policies associated
// with the target. The request carries Page/Rp, so the pagination loop is
// built into this method: the caller always gets the complete result set and
// the response total count stays an internal paging detail.
func (me *OrganizationService) DescribeListPoliciesForTarget(ctx context.Context, request *organizationv20210331.ListPoliciesForTargetRequest) (policies []*organizationv20210331.ListPoliciesForTarget, err error) {
	var (
		logId = tccommon.GetLogId(ctx)
		page  = uint64(1)
		limit = organizationListPoliciesForTargetPageSize
	)

	policies = make([]*organizationv20210331.ListPoliciesForTarget, 0)

	for {
		request.Page = &page
		request.Rp = &limit

		var (
			response *organizationv20210331.ListPoliciesForTargetResponse
		)

		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseOrganizationV20210331Client().ListPoliciesForTarget(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				if result == nil || result.Response == nil {
					return resource.NonRetryableError(fmt.Errorf("list policies for target failed, Response is nil."))
				}

				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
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

		if uint64(len(response.Response.List)) < limit {
			break
		}

		page += 1
	}

	return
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

// CreatePolicy creates an organization policy and returns the id of the
// created policy. The API is synchronous.
func (me *OrganizationService) CreatePolicy(ctx context.Context, request *organizationv20210331.CreatePolicyRequest) (policyId uint64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *organizationv20210331.CreatePolicyResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().CreatePolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create policy failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create organization policy failed, reason:%+v", logId, err)
		return
	}

	if response.Response.PolicyId == nil {
		err = fmt.Errorf("api %s returns empty policy id", request.GetAction())
		return
	}

	policyId = *response.Response.PolicyId

	return
}

// DescribePolicy queries one organization policy by its id. DescribePolicy is
// an exact lookup (a single object is returned), so no paging is involved.
func (me *OrganizationService) DescribePolicy(ctx context.Context, request *organizationv20210331.DescribePolicyRequest) (policy *organizationv20210331.DescribePolicyResponseParams, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *organizationv20210331.DescribePolicyResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().DescribePolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe policy failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe organization policy failed, reason:%+v", logId, err)
		return
	}

	// DescribePolicy is an exact lookup: an answer without a policy object means
	// the addressed policy does not exist (structural judgement, no error-code
	// special case).
	if response.Response.PolicyId == nil {
		return nil, fwHelper.ErrNotFound
	}

	policy = response.Response

	return
}

// UpdatePolicy updates an organization policy in place. The API is
// synchronous.
func (me *OrganizationService) UpdatePolicy(ctx context.Context, request *organizationv20210331.UpdatePolicyRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().UpdatePolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("update policy failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s update organization policy failed, reason:%+v", logId, err)
	}

	return
}

// DeletePolicy deletes an organization policy. The API is synchronous.
func (me *OrganizationService) DeletePolicy(ctx context.Context, request *organizationv20210331.DeletePolicyRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseOrganizationV20210331Client().DeletePolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete policy failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete organization policy failed, reason:%+v", logId, err)
	}

	return
}

// organizationListPageSize is the maximum page size documented by the
// ListTargetsForPolicy API.
const organizationListPageSize = uint64(200)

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
