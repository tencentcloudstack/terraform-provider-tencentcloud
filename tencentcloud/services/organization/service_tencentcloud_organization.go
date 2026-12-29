package organization

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewOrganizationService builds the organization service wrapper around the
// versioned organization SDK client.
func NewOrganizationService(client *connectivity.TencentCloudClient) OrganizationService {
	return OrganizationService{client: client}
}

// OrganizationService wraps the versioned SDK client of the organization
// product: every API call lives here, with retry and logging.
type OrganizationService struct {
	client *connectivity.TencentCloudClient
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
