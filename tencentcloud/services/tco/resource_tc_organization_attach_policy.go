package tco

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
// return value. ResourceWithImportState is kept: attachments import by their
// composite id. The resource is fully synchronous, so no timeouts block and
// no ResourceWithModifyPlan assertion are needed.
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
// tencentcloud_organization_attach_policy.
type OrganizationAttachPolicyResource struct {
	fw.ResourceWithConfigure
}

// OrganizationAttachPolicyResourceModel maps the schema attributes.
// policy_id, target_type, target_id and type are the composite id segments;
// every configurable attribute carries RequiresReplace because the attachment
// has no in-place update API.
type OrganizationAttachPolicyResourceModel struct {
	Id         types.String `tfsdk:"id"`
	PolicyId   types.Int64  `tfsdk:"policy_id"`
	TargetType types.String `tfsdk:"target_type"`
	TargetId   types.Int64  `tfsdk:"target_id"`
	Type       types.String `tfsdk:"type"`
}

func (r *OrganizationAttachPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_attach_policy"
}

func (r *OrganizationAttachPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to attach a policy to a target of the Tencent Cloud Organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `policy_id#policy_type#target_id#target_type`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"policy_id": schema.Int64Attribute{
				Required:    true,
				Description: "Policy Id. you can call the ListPolicies api to obtain it.",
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
			"target_id": schema.Int64Attribute{
				Required:    true,
				Description: "Bind policy target ID. member Uin or department ID.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "POLICY type. default value: SERVICE_CONTROL_POLICY. valid values: SERVICE_CONTROL_POLICY (SERVICE CONTROL POLICY) and TAG_POLICY (TAG POLICY).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create attaches the policy to the target (the api.create bind API).
func (r *OrganizationAttachPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.PolicyId.IsNull() || plan.PolicyId.IsUnknown() || plan.TargetId.IsNull() || plan.TargetId.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"Both policy_id and target_id are required.",
		)

		return
	}

	policyId := plan.PolicyId.ValueInt64()
	targetType := plan.TargetType.ValueString()
	targetId := plan.TargetId.ValueInt64()
	if targetType == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"target_type is required.",
		)

		return
	}

	if plan.Type.IsNull() || plan.Type.IsUnknown() || plan.Type.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"type is required.",
		)

		return
	}

	policyType := organizationAttachPolicyNormalizeType(plan.Type)

	attachPolicyRequest := organizationv20210331.NewAttachPolicyRequest()
	attachPolicyRequest.PolicyId = fwHelper.Uint64PointerFromValue(plan.PolicyId)
	attachPolicyRequest.TargetType = fwHelper.StringPointerFromValue(plan.TargetType)
	attachPolicyRequest.TargetId = fwHelper.Uint64PointerFromValue(plan.TargetId)
	attachPolicyRequest.Type = fwHelper.StringPointerFromValue(plan.Type)

	service := NewOrganizationService(r.Client())

	if err := service.AttachPolicy(ctx, attachPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error attaching organization policy",
			fmt.Sprintf("AttachPolicy failed: %v", err),
		)

		return
	}

	// Composite id: policy_id#policy_type#target_id#target_type.
	// The policy type is part of the identity because both the target list
	// filter and the detach request address it.
	plan.Id = types.StringValue(fwHelper.IdFormat(
		strconv.FormatInt(policyId, 10),
		policyType,
		strconv.FormatInt(targetId, 10),
		targetType,
	))

	// The defensive persist below stores a normalized COPY (unknown -> null);
	// `planned` keeps its unknowns because the final merge must know which
	// attributes were unknown in the plan.
	planned := plan
	normalizeOrganizationAttachPolicyComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read-back through the parent-level list API: the binding must be
	// present after the attach.
	listTargetsForPolicyRequest := organizationv20210331.NewListTargetsForPolicyRequest()
	listTargetsForPolicyRequest.PolicyId = fwHelper.Uint64(uint64(policyId))
	listTargetsForPolicyRequest.PolicyType = fwHelper.String(policyType)
	if describeTargetType := organizationAttachPolicyDescribeTargetType(targetType); describeTargetType != "" {
		listTargetsForPolicyRequest.TargetType = fwHelper.String(describeTargetType)
	}

	targets, err := service.ListTargetsForPolicy(ctx, listTargetsForPolicyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading organization policy attachment after create", err.Error())
		return
	}

	item := findOrganizationAttachPolicyTarget(targets, targetType, uint64(targetId))
	if item == nil {
		resp.Diagnostics.AddError(
			"Organization policy attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyOrganizationAttachPolicyReadBack(&planned, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read refreshes the binding from the policy target list API.
func (r *OrganizationAttachPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policyId, targetType, targetId, policyType, err := parseOrganizationAttachPolicyId(state.Id.ValueString(), state.Type)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	listTargetsForPolicyRequest := organizationv20210331.NewListTargetsForPolicyRequest()
	listTargetsForPolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	listTargetsForPolicyRequest.PolicyType = fwHelper.String(policyType)
	if describeTargetType := organizationAttachPolicyDescribeTargetType(targetType); describeTargetType != "" {
		listTargetsForPolicyRequest.TargetType = fwHelper.String(describeTargetType)
	}

	service := NewOrganizationService(r.Client())

	targets, err := service.ListTargetsForPolicy(ctx, listTargetsForPolicyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading organization policy attachment", err.Error())
		return
	}

	item := findOrganizationAttachPolicyTarget(targets, targetType, targetId)

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Organization policy attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	refreshOrganizationAttachPolicyModel(&state, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; if it is ever reached, it persists a
// null-normalized copy of the plan (a state can never hold an unknown value).
func (r *OrganizationAttachPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	normalizeOrganizationAttachPolicyComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete detaches the policy from the target (the api.delete unbind API).
func (r *OrganizationAttachPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state OrganizationAttachPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policyId, targetType, targetId, policyType, err := parseOrganizationAttachPolicyId(state.Id.ValueString(), state.Type)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	detachPolicyRequest := organizationv20210331.NewDetachPolicyRequest()
	detachPolicyRequest.PolicyId = fwHelper.Uint64(policyId)
	detachPolicyRequest.TargetType = fwHelper.String(targetType)
	detachPolicyRequest.TargetId = fwHelper.Uint64(targetId)
	detachPolicyRequest.Type = fwHelper.String(policyType)

	service := NewOrganizationService(r.Client())

	if err := service.DetachPolicy(ctx, detachPolicyRequest); err != nil {
		// Error codes get zero second-guessing in generated code: retry
		// classification is handled by tccommon.RetryError, everything else
		// surfaces as-is.
		resp.Diagnostics.AddError(
			"Error detaching organization policy",
			fmt.Sprintf("DetachPolicy failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `policy_id#policy_type#target_id#target_type`, setting each segment attribute.
func (r *OrganizationAttachPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 4)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid organization policy attachment id",
			fmt.Sprintf("expected policy_id#policy_type#target_id#target_type: %v", err),
		)

		return
	}

	policyId, convErr := strconv.ParseInt(parts[0], 10, 64)
	if convErr != nil {
		resp.Diagnostics.AddError(
			"Invalid organization policy attachment id",
			fmt.Sprintf("the policy_id segment %q is not a valid integer: %v", parts[0], convErr),
		)

		return
	}

	targetId, convErr := strconv.ParseInt(parts[2], 10, 64)
	if convErr != nil {
		resp.Diagnostics.AddError(
			"Invalid organization policy attachment id",
			fmt.Sprintf("the target_id segment %q is not a valid integer: %v", parts[2], convErr),
		)

		return
	}

	policyType := organizationAttachPolicyNormalizeType(types.StringValue(parts[1]))

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("policy_id"), policyId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_type"), parts[3])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_id"), targetId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("type"), policyType)...)
}

// organizationAttachPolicyDefaultType is the policy type the cloud API applies
// when the request does not carry one.
const organizationAttachPolicyDefaultType = "SERVICE_CONTROL_POLICY"

// organizationAttachPolicyNormalizeType returns the effective policy type: the
// configured one when set, otherwise the API default.
func organizationAttachPolicyNormalizeType(v types.String) string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return organizationAttachPolicyDefaultType
	}

	return v.ValueString()
}

// parseOrganizationAttachPolicyId splits a composite id
// (policy_id#policy_type#target_id#target_type) into its addressing segments.
// A legacy three-segment id (policy_id#target_type#target_id) falls back to
// the state attribute for the policy type and finally to the API default, so
// imported TAG_POLICY bindings stay readable and deletable.
func parseOrganizationAttachPolicyId(id string, stateType types.String) (policyId uint64, targetType string, targetId uint64, policyType string, err error) {
	parts, err := fwHelper.IdParseErr(id, 4)
	if err == nil {
		policyType = organizationAttachPolicyNormalizeType(types.StringValue(parts[1]))
		targetId, err = strconv.ParseUint(parts[2], 10, 64)
		if err != nil {
			return 0, "", 0, "", fmt.Errorf("target_id segment %q is not a valid integer: %v", parts[2], err)
		}

		targetType = parts[3]
	} else {
		parts, err = fwHelper.IdParseErr(id, 3)
		if err != nil {
			return 0, "", 0, "", err
		}

		policyType = organizationAttachPolicyNormalizeType(stateType)
		targetType = parts[1]
		targetId, err = strconv.ParseUint(parts[2], 10, 64)
		if err != nil {
			return 0, "", 0, "", fmt.Errorf("target_id segment %q is not a valid integer: %v", parts[2], err)
		}
	}

	policyId, err = strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, "", 0, "", fmt.Errorf("policy_id segment %q is not a valid integer: %v", parts[0], err)
	}

	return policyId, targetType, targetId, policyType, nil
}

// organizationAttachPolicyDescribeTargetType maps the AttachPolicy TargetType
// values (NODE/MEMBER) to the filter values accepted by ListTargetsForPolicy
// (Node/User).
func organizationAttachPolicyDescribeTargetType(targetType string) string {
	switch targetType {
	case "NODE":
		return "Node"
	case "MEMBER":
		return "User"
	default:
		return ""
	}
}

// organizationAttachPolicyRelatedType maps a ListTargetsForPolicy RelatedType
// (1-node, 2-user) back to the AttachPolicy TargetType value.
func organizationAttachPolicyRelatedType(targetType string) uint64 {
	switch targetType {
	case "NODE":
		return 1
	case "MEMBER":
		return 2
	default:
		return 0
	}
}

// refreshOrganizationAttachPolicyModel copies cloud-reported fields back into
// the model. The plain Optional `type` attribute is NOT refreshed from the
// cloud: it carries RequiresReplace, so refreshing it would produce a
// perpetual `<cloud value> -> null` replacement when the config omits it.
func refreshOrganizationAttachPolicyModel(m *OrganizationAttachPolicyResourceModel, item *organizationv20210331.ListTargetsForPolicyNode) {
	m.TargetId = fwHelper.Int64ValueFromUintOrPrev(item.Uin, m.TargetId)

	if item.RelatedType != nil {
		switch *item.RelatedType {
		case 1:
			m.TargetType = fwHelper.StringValueOrPrev(fwHelper.String("NODE"), m.TargetType)
		case 2:
			m.TargetType = fwHelper.StringValueOrPrev(fwHelper.String("MEMBER"), m.TargetType)
		}
	}
}

// applyOrganizationAttachPolicyReadBack merges the post-attach read-back into
// the PLANNED model. The only Computed attribute is `id`, which Create already
// set to the composite value, so no unknown Computed value remains to adopt
// here; known planned values stay verbatim.
func applyOrganizationAttachPolicyReadBack(m *OrganizationAttachPolicyResourceModel, _ *organizationv20210331.ListTargetsForPolicyNode) {
	if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
}

// normalizeOrganizationAttachPolicyComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state.
func normalizeOrganizationAttachPolicyComputedUnknowns(m *OrganizationAttachPolicyResourceModel) {
	if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
}

// findOrganizationAttachPolicyTarget picks this attachment's own binding entry
// from the policy target list: target_id matches Uin, and target_type must be
// consistent with RelatedType (1-node, 2-user) when known.
func findOrganizationAttachPolicyTarget(targets []*organizationv20210331.ListTargetsForPolicyNode, targetType string, targetId uint64) *organizationv20210331.ListTargetsForPolicyNode {
	expectedRelatedType := organizationAttachPolicyRelatedType(targetType)

	for _, t := range targets {
		if t == nil || t.Uin == nil || *t.Uin != targetId {
			continue
		}

		if expectedRelatedType != 0 && t.RelatedType != nil && *t.RelatedType != expectedRelatedType {
			continue
		}

		return t
	}

	return nil
}
