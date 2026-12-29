package organization

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &OrganizationAttachPolicyResource{}
	_ resource.ResourceWithImportState = &OrganizationAttachPolicyResource{}
)

// NewOrganizationAttachPolicyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewOrganizationAttachPolicyResource() resource.Resource {
	return &OrganizationAttachPolicyResource{}
}

// OrganizationAttachPolicyResource implements resource.Resource for
// tencentcloud_organization_attach_policy: the binding of an organization
// policy to a target (a member account UIN or a department node).
type OrganizationAttachPolicyResource struct {
	fw.ResourceWithConfigure
}

// OrganizationAttachPolicyResourceModel maps the schema attributes; each
// attribute appears exactly once.
type OrganizationAttachPolicyResourceModel struct {
	Id         types.String `tfsdk:"id"`
	TargetId   types.Int64  `tfsdk:"target_id"`
	TargetType types.String `tfsdk:"target_type"`
	PolicyId   types.Int64  `tfsdk:"policy_id"`
	Type       types.String `tfsdk:"type"`
}

func (r *OrganizationAttachPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_attach_policy"
}

func (r *OrganizationAttachPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to attach a policy to an organization target.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `target_id#target_type#policy_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"target_id": schema.Int64Attribute{
				Required:    true,
				Description: "Bind policy target ID. member Uin or department ID.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"target_type": schema.StringAttribute{
				Required:    true,
				Description: "Target type. valid values: NODE-department, MEMBER-MEMBER.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"policy_id": schema.Int64Attribute{
				Required:    true,
				Description: "Policy Id. you can call the ListPolicies api to obtain it.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "POLICY type. default value: SERVICE_CONTROL_POLICY. valid values: SERVICE_CONTROL_POLICY (SERVICE CONTROL POLICY) and TAG_POLICY (TAG POLICY).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create binds the policy to the target (AttachPolicy).
func (r *OrganizationAttachPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attachPolicyRequest := organizationv20210331.NewAttachPolicyRequest()
	attachPolicyRequest.TargetId = fwHelper.Uint64PointerFromValue(plan.TargetId)
	attachPolicyRequest.TargetType = fwHelper.StringPointerFromValue(plan.TargetType)
	attachPolicyRequest.PolicyId = fwHelper.Uint64PointerFromValue(plan.PolicyId)
	attachPolicyRequest.Type = fwHelper.StringPointerFromValue(plan.Type)

	if attachPolicyRequest.TargetId == nil || attachPolicyRequest.TargetType == nil || attachPolicyRequest.PolicyId == nil {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"target_id, target_type and policy_id are all required.",
		)

		return
	}

	service := NewOrganizationService(r.Client())

	if err := service.AttachPolicy(ctx, attachPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error attaching organization policy",
			fmt.Sprintf("AttachPolicy failed: %v", err),
		)

		return
	}

	// Composite id joined parent-first: target_id#target_type#policy_id.
	plan.Id = types.StringValue(fwHelper.IdFormat(
		strconv.FormatUint(*attachPolicyRequest.TargetId, 10),
		*attachPolicyRequest.TargetType,
		strconv.FormatUint(*attachPolicyRequest.PolicyId, 10),
	))

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listPoliciesForTargetRequest := organizationv20210331.NewListPoliciesForTargetRequest()
	listPoliciesForTargetRequest.TargetId = attachPolicyRequest.TargetId
	listPoliciesForTargetRequest.PolicyType = attachPolicyRequest.Type
	policies, err := service.ListPoliciesForTarget(ctx, listPoliciesForTargetRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading organization policy attachment after create", err.Error())
		return
	}

	item := findOrganizationAttachPolicyBinding(policies, *attachPolicyRequest.TargetId, *attachPolicyRequest.TargetType, *attachPolicyRequest.PolicyId)
	if item == nil {
		resp.Diagnostics.AddError(
			"Organization policy attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	// Every planned attribute is known (the only Computed attribute, id, was
	// set above), so the planned values stay verbatim.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the attachment from ListPoliciesForTarget.
func (r *OrganizationAttachPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	targetId, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the target_id segment %q is not a valid integer: %v", parts[0], err))
		return
	}

	targetType := parts[1]

	policyId, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the policy_id segment %q is not a valid integer: %v", parts[2], err))
		return
	}

	listPoliciesForTargetRequest := organizationv20210331.NewListPoliciesForTargetRequest()
	listPoliciesForTargetRequest.TargetId = fwHelper.Uint64(targetId)
	listPoliciesForTargetRequest.PolicyType = fwHelper.StringPointerFromValue(state.Type)

	service := NewOrganizationService(r.Client())

	policies, err := service.ListPoliciesForTarget(ctx, listPoliciesForTargetRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading organization policy attachment", err.Error())
		return
	}

	item := findOrganizationAttachPolicyBinding(policies, targetId, targetType, policyId)

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("organization policy attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	refreshOrganizationAttachPolicyModel(&state, item, targetId, targetType, policyId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; it only persists the plan unchanged.
func (r *OrganizationAttachPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete unbinds the policy from the target (DetachPolicy).
func (r *OrganizationAttachPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	targetId, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the target_id segment %q is not a valid integer: %v", parts[0], err))
		return
	}

	targetType := parts[1]

	policyId, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the policy_id segment %q is not a valid integer: %v", parts[2], err))
		return
	}

	detachPolicyRequest := organizationv20210331.NewDetachPolicyRequest()
	detachPolicyRequest.TargetId = fwHelper.Uint64(targetId)
	detachPolicyRequest.TargetType = fwHelper.String(targetType)
	detachPolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	detachPolicyRequest.Type = fwHelper.StringPointerFromValue(state.Type)

	service := NewOrganizationService(r.Client())

	if err := service.DetachPolicy(ctx, detachPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error detaching organization policy",
			fmt.Sprintf("DetachPolicy failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `target_id#target_type#policy_id`, setting each segment attribute.
func (r *OrganizationAttachPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	targetId, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the target_id segment %q is not a valid integer: %v", parts[0], err))
		return
	}

	policyId, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", fmt.Sprintf("the policy_id segment %q is not a valid integer: %v", parts[2], err))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_id"), targetId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_type"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("policy_id"), policyId)...)
}

// refreshOrganizationAttachPolicyModel copies cloud-owned fields into the
// model. The Required locators keep the previous value when the cloud omits
// them; the Optional `type` attribute is never refreshed from the cloud
// (it is RequiresReplace, and Read not filling it keeps plans stable).
func refreshOrganizationAttachPolicyModel(m *OrganizationAttachPolicyResourceModel, item *organizationv20210331.ListPoliciesForTarget, targetId uint64, targetType string, policyId uint64) {
	m.TargetId = fwHelper.Int64ValueFromUintOrPrev(item.Uin, types.Int64Value(int64(targetId)))
	m.TargetType = fwHelper.StringValueOrPrev(fwHelper.String(targetType), m.TargetType)
	m.PolicyId = fwHelper.Int64ValueFromUintOrPrev(item.StrategyId, types.Int64Value(int64(policyId)))
}

// findOrganizationAttachPolicyBinding picks this attachment's own binding
// entry from the ListPoliciesForTarget response: every segment of the
// composite id (target_id#target_type#policy_id) must match.
func findOrganizationAttachPolicyBinding(policies []*organizationv20210331.ListPoliciesForTarget, targetId uint64, targetType string, policyId uint64) *organizationv20210331.ListPoliciesForTarget {
	expectedType, hasType := organizationAttachPolicyTargetTypeCode(targetType)

	for _, item := range policies {
		if item == nil || item.StrategyId == nil || *item.StrategyId != policyId {
			continue
		}

		if item.Uin != nil && *item.Uin != targetId {
			continue
		}

		if hasType && item.Type != nil && *item.Type != expectedType {
			continue
		}

		return item
	}

	return nil
}

// organizationAttachPolicyTargetTypeCode maps the TargetType request enum
// (NODE-department, MEMBER-member) onto the association type code returned
// in each ListPoliciesForTarget entry (1-node, 2-user).
func organizationAttachPolicyTargetTypeCode(targetType string) (uint64, bool) {
	switch targetType {
	case "NODE":
		return 1, true
	case "MEMBER":
		return 2, true
	default:
		return 0, false
	}
}
