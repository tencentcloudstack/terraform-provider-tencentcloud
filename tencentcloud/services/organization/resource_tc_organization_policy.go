package organization

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions.
var (
	_ resource.ResourceWithConfigure   = &OrganizationPolicyResource{}
	_ resource.ResourceWithImportState = &OrganizationPolicyResource{}
)

// NewOrganizationPolicyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewOrganizationPolicyResource() resource.Resource {
	return &OrganizationPolicyResource{}
}

// OrganizationPolicyResource implements resource.Resource for
// tencentcloud_organization_policy.
type OrganizationPolicyResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// OrganizationPolicyResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the fields in the schema order.
type OrganizationPolicyResourceModel struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Content     types.String `tfsdk:"content"`
	Type        types.String `tfsdk:"type"`
	Description types.String `tfsdk:"description"`
}

func (r *OrganizationPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_policy"
}

func (r *OrganizationPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an Organization policy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the policy.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Policy name. The length ranges from 1 to 128 characters, and can contain chinese characters, english letters, digits, and underscores (_).",
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Policy content. See the CAM policy syntax.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Policy description.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *OrganizationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrganizationPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createPolicyRequest := organizationv20210331.NewCreatePolicyRequest()
	createPolicyRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createPolicyRequest.Content = fwHelper.StringPointerFromValue(plan.Content)
	createPolicyRequest.Type = fwHelper.StringPointerFromValue(plan.Type)
	createPolicyRequest.Description = fwHelper.StringPointerFromValue(plan.Description)

	service := NewOrganizationService(r.Client())

	policyId, err := service.CreatePolicy(ctx, createPolicyRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating Organization policy",
			fmt.Sprintf("CreatePolicy failed: %v", err),
		)

		return
	}

	if policyId == 0 {
		resp.Diagnostics.AddError(
			"Error creating Organization policy",
			"CreatePolicy returned an empty policy id.",
		)

		return
	}

	plan.Id = types.StringValue(strconv.FormatUint(policyId, 10))

	// Normalize unknown computed attributes before persisting the identity so
	// a partial failure still leaves a destroyable resource in state.
	planned := plan
	normalizeOrganizationPolicyComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := service.DescribePolicy(ctx, buildOrganizationPolicyDescribeRequest(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error reading Organization policy after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"Organization policy not readable after create",
			fmt.Sprintf("policy %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyOrganizationPolicyReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *OrganizationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrganizationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewOrganizationService(r.Client())

	policyId, err := strconv.ParseUint(state.Id.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Organization policy id",
			fmt.Sprintf("expected a numeric policy id: %v", err),
		)

		return
	}

	describePolicyRequest := organizationv20210331.NewDescribePolicyRequest()
	describePolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	describePolicyRequest.PolicyType = fwHelper.StringPointerFromValue(state.Type)

	item, err := service.DescribePolicy(ctx, describePolicyRequest)
	if err != nil {
		// Confirmed "not found" on the cloud side => drop it from state so
		// Terraform plans a recreation.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("Organization policy %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading Organization policy", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Organization policy %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshOrganizationPolicyModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. UpdatePolicy covers name, content,
// type and description, so the write API is called only when one of them
// changed.
func (r *OrganizationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrganizationPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state OrganizationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policyId, err := strconv.ParseUint(state.Id.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Organization policy id",
			fmt.Sprintf("expected a numeric policy id: %v", err),
		)

		return
	}

	service := NewOrganizationService(r.Client())

	if !plan.Name.Equal(state.Name) || !plan.Content.Equal(state.Content) || !plan.Type.Equal(state.Type) || (!plan.Description.IsUnknown() && !plan.Description.Equal(state.Description)) {
		updatePolicyRequest := organizationv20210331.NewUpdatePolicyRequest()
		updatePolicyRequest.PolicyId = fwHelper.Int64(int64(policyId))
		updatePolicyRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		updatePolicyRequest.Content = fwHelper.StringPointerFromValue(plan.Content)
		updatePolicyRequest.Type = fwHelper.StringPointerFromValue(plan.Type)
		updatePolicyRequest.Description = fwHelper.StringPointerFromValue(plan.Description)

		if err := service.UpdatePolicy(ctx, updatePolicyRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating Organization policy",
				fmt.Sprintf("UpdatePolicy failed: %v", err),
			)

			return
		}
	}

	item, err := service.DescribePolicy(ctx, buildOrganizationPolicyDescribeRequest(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error reading Organization policy after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"Organization policy not readable after update",
			fmt.Sprintf("policy %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	applyOrganizationPolicyReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *OrganizationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state OrganizationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policyId, err := strconv.ParseUint(state.Id.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Organization policy id",
			fmt.Sprintf("expected a numeric policy id: %v", err),
		)

		return
	}

	deletePolicyRequest := organizationv20210331.NewDeletePolicyRequest()
	deletePolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	deletePolicyRequest.Type = fwHelper.StringPointerFromValue(state.Type)

	service := NewOrganizationService(r.Client())

	if err := service.DeletePolicy(ctx, deletePolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting Organization policy",
			fmt.Sprintf("DeletePolicy failed: %v", err),
		)

		return
	}
}

// buildOrganizationPolicyDescribeRequest builds the DescribePolicy request
// from the tracked state id and the policy type attribute.
func buildOrganizationPolicyDescribeRequest(m *OrganizationPolicyResourceModel) *organizationv20210331.DescribePolicyRequest {
	describePolicyRequest := organizationv20210331.NewDescribePolicyRequest()
	if policyId, err := strconv.ParseUint(m.Id.ValueString(), 10, 64); err == nil {
		describePolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	}

	describePolicyRequest.PolicyType = fwHelper.StringPointerFromValue(m.Type)

	return describePolicyRequest
}

// refreshOrganizationPolicyModel copies the cloud-owned fields into the model
// for READ (refresh / import): the cloud truth is recorded, drift becomes
// visible. It is never called from the apply path.
func refreshOrganizationPolicyModel(ctx context.Context, m *OrganizationPolicyResourceModel, item *organizationv20210331.DescribePolicyResponseParams) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.PolicyName, m.Name)
	m.Content = fwHelper.StringValueOrPrev(item.PolicyDocument, m.Content)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)

	return diags
}

// applyOrganizationPolicyReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. Known planned values stay verbatim;
// unknown planned values adopt the cloud value.
func applyOrganizationPolicyReadBack(ctx context.Context, m *OrganizationPolicyResourceModel, item *organizationv20210331.DescribePolicyResponseParams, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	// name / content / type are Required and therefore always known in the
	// plan, so the planned values stay verbatim. `description` is
	// Optional+Computed: when omitted from the configuration its plan value
	// is unknown, so it adopts the cloud value here.
	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}
}

// normalizeOrganizationPolicyComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeOrganizationPolicyComputedUnknowns(m *OrganizationPolicyResourceModel) {
	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
}
