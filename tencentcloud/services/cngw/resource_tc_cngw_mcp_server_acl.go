package cngw

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + MCP server id).
var (
	_ resource.ResourceWithConfigure   = &CngwMcpServerAclResource{}
	_ resource.ResourceWithImportState = &CngwMcpServerAclResource{}
)

// NewCngwMcpServerAclResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwMcpServerAclResource() resource.Resource {
	return &CngwMcpServerAclResource{}
}

// CngwMcpServerAclResource implements resource.Resource for
// tencentcloud_cngw_mcp_server_acl.
type CngwMcpServerAclResource struct {
	fw.ResourceWithConfigure
}

// CngwMcpServerAclResourceModel maps every top-level schema attribute; each
// one appears here exactly once.
type CngwMcpServerAclResourceModel struct {
	Id                  types.String `tfsdk:"id"`
	GatewayId           types.String `tfsdk:"gateway_id"`
	ServerId            types.String `tfsdk:"server_id"`
	AclType             types.String `tfsdk:"acl_type"`
	AclConsumerIds      types.Set    `tfsdk:"acl_consumer_ids"`
	AclConsumerGroupIds types.Set    `tfsdk:"acl_consumer_group_ids"`
}

// Metadata reports the Terraform type name.
func (r *CngwMcpServerAclResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_mcp_server_acl"
}

// Schema declares the CNGW MCP server ACL configuration.
func (r *CngwMcpServerAclResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the MCP server ACL configuration on a CNGW gateway. " +
			"Create and update both call the ModifyCloudNativeAPIGatewayMCPServerACL API, read calls DescribeCloudNativeAPIGatewayMCPServerACL. " +
			"Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + MCP server id), both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<ServerId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The gateway id addresses every API (describe / modify) and no API
			// accepts a new gateway, so a change forces recreation.
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The MCP server id addresses every API and cannot be changed, so a
			// change forces recreation.
			"server_id": schema.StringAttribute{
				Required:    true,
				Description: "MCP service ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"acl_type": schema.StringAttribute{
				Required:    true,
				Description: "ACL type. Enumeration values: None: Disable; Allow: Allowlist; Deny: Blocklist Default value: None.",
			},
			"acl_consumer_ids": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of consumer IDs to associate.",
			},
			"acl_consumer_group_ids": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of consumer group IDs to associate.",
			},
		},
	}
}

// Create writes the MCP server ACL configuration for the first time. It shares
// the write path with Update because the cloud API exposes a single write
// operation.
func (r *CngwMcpServerAclResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwMcpServerAclResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	serverId := plan.ServerId.ValueString()
	plan.Id = types.StringValue(cngwMcpServerAclIdFormat(gatewayId, serverId))

	service := NewCngwService(r.Client())

	// Warn instead of error when the cloud-side configuration already looks
	// configured outside of Terraform: two resource blocks with the same
	// locator would silently overwrite each other.
	describeCloudNativeAPIGatewayMCPServerACLRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerACLRequest()
	describeCloudNativeAPIGatewayMCPServerACLRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerACLRequest.ServerId = fwHelper.String(serverId)
	current, err := service.DescribeCloudNativeAPIGatewayMCPServerACL(ctx, describeCloudNativeAPIGatewayMCPServerACLRequest)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading CNGW MCP server ACL before create", err.Error())
		return
	}
	if err == nil && cngwMcpServerAclTouched(current) {
		resp.Diagnostics.AddWarning(
			"Existing CNGW MCP server ACL configuration detected",
			fmt.Sprintf("The MCP server ACL configuration on gateway %s server %s looks like it has already been configured (current ACL type %q). "+
				"Applying this configuration will overwrite it. Run `terraform import tencentcloud_cngw_mcp_server_acl.example %s#%s` "+
				"and inspect the plan first if the existing values should be kept.",
				gatewayId, serverId, fwHelper.StringOrEmpty(current.ACLType), gatewayId, serverId),
		)
	}

	r.applyMcpServerAcl(ctx, service, &plan, true, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the MCP server ACL configuration from the cloud.
func (r *CngwMcpServerAclResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwMcpServerAclResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, serverId, err := cngwMcpServerAclIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server ACL id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	describeCloudNativeAPIGatewayMCPServerACLRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerACLRequest()
	describeCloudNativeAPIGatewayMCPServerACLRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerACLRequest.ServerId = fwHelper.String(serverId)
	result, err := service.DescribeCloudNativeAPIGatewayMCPServerACL(ctx, describeCloudNativeAPIGatewayMCPServerACLRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("CNGW MCP server ACL %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading CNGW MCP server ACL", err.Error())
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ServerId = types.StringValue(serverId)
	// Read uses the refresh semantics: the cloud truth is recorded so drift
	// becomes visible in the next plan and an imported object is filled from
	// the cloud. Never call the apply-time flatten from here.
	state.AclType = fwHelper.StringValueOrPrev(result.ACLType, state.AclType)
	state.AclConsumerIds = refreshCngwMcpServerAclConsumers(ctx, result.ACLConsumers, state.AclConsumerIds, &resp.Diagnostics)
	state.AclConsumerGroupIds = refreshCngwMcpServerAclConsumers(ctx, result.ACLConsumerGroups, state.AclConsumerGroupIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned configuration. Shares the write path with Create.
func (r *CngwMcpServerAclResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwMcpServerAclResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwMcpServerAclResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locator is RequiresReplace, so the id can never change here.
	plan.Id = state.Id

	service := NewCngwService(r.Client())

	// The write API is called only when an attribute it covers changes; the
	// read-back always runs.
	write := cngwMcpServerAclChanged(plan, state)
	r.applyMcpServerAcl(ctx, service, &plan, write, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The configuration
// lives on its MCP server, so destroying the config resource only removes it
// from state — the cloud-side configuration lives and dies with the MCP server.
func (r *CngwMcpServerAclResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyMcpServerAcl writes the planned configuration through the write API
// (when write is true) and then reads the configuration back, so every
// Optional+Computed value is known when the state is saved. The final state
// MUST satisfy the plan-equality invariant: every KNOWN planned value is kept
// verbatim; only leaves that were UNKNOWN in the plan adopt the cloud-reported
// values.
func (r *CngwMcpServerAclResource) applyMcpServerAcl(ctx context.Context, service CngwService, plan *CngwMcpServerAclResourceModel, write bool, diags *diag.Diagnostics) {
	gatewayId := plan.GatewayId.ValueString()
	serverId := plan.ServerId.ValueString()

	if write {
		modifyCloudNativeAPIGatewayMCPServerACLRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayMCPServerACLRequest()
		modifyCloudNativeAPIGatewayMCPServerACLRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayMCPServerACLRequest.ServerId = fwHelper.String(serverId)
		modifyCloudNativeAPIGatewayMCPServerACLRequest.ACLType = fwHelper.StringPointerFromValue(plan.AclType)
		modifyCloudNativeAPIGatewayMCPServerACLRequest.ACLConsumerIds = fwHelper.PointersFromSet[string](ctx, plan.AclConsumerIds, diags)
		modifyCloudNativeAPIGatewayMCPServerACLRequest.ACLConsumerGroupIds = fwHelper.PointersFromSet[string](ctx, plan.AclConsumerGroupIds, diags)
		if diags.HasError() {
			return
		}

		if err := service.ModifyCloudNativeAPIGatewayMCPServerACL(ctx, modifyCloudNativeAPIGatewayMCPServerACLRequest); err != nil {
			diags.AddError("Error updating CNGW MCP server ACL", err.Error())
			return
		}
	}

	describeCloudNativeAPIGatewayMCPServerACLRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerACLRequest()
	describeCloudNativeAPIGatewayMCPServerACLRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerACLRequest.ServerId = fwHelper.String(serverId)
	result, err := service.DescribeCloudNativeAPIGatewayMCPServerACL(ctx, describeCloudNativeAPIGatewayMCPServerACLRequest)
	if err != nil {
		diags.AddError("Error reading CNGW MCP server ACL after update", err.Error())
		return
	}

	// The id is the locator input — set once in Create, carried through Update
	// from state; this apply helper never touches it. acl_type is Required
	// (always a known planned value), so it is kept verbatim.
	plan.AclConsumerIds = flattenCngwMcpServerAclConsumersApply(ctx, result.ACLConsumers, plan.AclConsumerIds, diags)
	plan.AclConsumerGroupIds = flattenCngwMcpServerAclConsumersApply(ctx, result.ACLConsumerGroups, plan.AclConsumerGroupIds, diags)
}

// cngwMcpServerAclTouched reports whether the cloud-side MCP server ACL
// configuration looks like it has already been configured (a real ACL type
// other than the default None).
func cngwMcpServerAclTouched(result *cngwv20230418.AIGWMCPServerACLResult) bool {
	if result == nil || result.ACLType == nil {
		return false
	}

	aclType := *result.ACLType

	return aclType != "" && aclType != "None"
}

// cngwMcpServerAclSubjectIds extracts the principal ids from the ACL subjects
// returned by the describe API. A nil input slice stays nil (omitted).
func cngwMcpServerAclSubjectIds(subjects []*cngwv20230418.AIGWACLSubject) []*string {
	if subjects == nil {
		return nil
	}

	ids := make([]*string, 0, len(subjects))
	for _, subject := range subjects {
		if subject == nil || subject.Id == nil {
			continue
		}

		ids = append(ids, subject.Id)
	}

	return ids
}

// flattenCngwMcpServerAclConsumersApply converts the cloud-side ACL subjects
// into the set for the APPLY path, encoding the plan-equality invariant:
//   - previous UNKNOWN -> adopt the cloud value (normalized to a known value);
//   - previous NULL -> keep NULL (adopting a cloud value would trip
//     "inconsistent result after apply");
//   - previous KNOWN -> keep the planned value verbatim.
func flattenCngwMcpServerAclConsumersApply(ctx context.Context, subjects []*cngwv20230418.AIGWACLSubject, prev types.Set, diags *diag.Diagnostics) types.Set {
	cloudIds := cngwMcpServerAclSubjectIds(subjects)

	switch {
	case prev.IsUnknown():
		return fwHelper.SetFromPointers[string](ctx, types.StringType, cloudIds, diags)
	case prev.IsNull():
		return types.SetNull(types.StringType)
	default:
		return prev
	}
}

// refreshCngwMcpServerAclConsumers converts the cloud-side ACL subjects into
// the set for READ (refresh and import): Read has NO plan-consistency
// constraint, so the cloud truth is recorded; a cloud-omitted field keeps the
// previous value (an unknown or absent previous value becomes null).
func refreshCngwMcpServerAclConsumers(ctx context.Context, subjects []*cngwv20230418.AIGWACLSubject, prev types.Set, diags *diag.Diagnostics) types.Set {
	cloudIds := cngwMcpServerAclSubjectIds(subjects)

	return fwHelper.SetFromPointersOrPrev[string](ctx, types.StringType, cloudIds, prev, diags)
}

// cngwMcpServerAclIdFormat joins the two values every addressing API
// (describe / modify) requires into the composite resource id. The order is
// <GatewayId>#<ServerId>: the gateway is the parent of the MCP server.
func cngwMcpServerAclIdFormat(gatewayId, serverId string) string {
	return fwHelper.IdFormat(gatewayId, serverId)
}

// cngwMcpServerAclIdParse splits the composite resource id back into the two
// values the addressing APIs require.
func cngwMcpServerAclIdParse(id string) (gatewayId string, serverId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	serverId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#server_id`, setting both segments.
func (r *CngwMcpServerAclResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, serverId, err := cngwMcpServerAclIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server ACL id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_id"), serverId)...)
}

// cngwMcpServerAclChanged reports whether any attribute the modify API covers
// differs between the plan and the state. An unknown planned value is not a
// change: the framework marks a config-omitted Optional+Computed attribute
// unknown whenever the plan changes.
func cngwMcpServerAclChanged(plan, state CngwMcpServerAclResourceModel) bool {
	if !plan.AclType.Equal(state.AclType) {
		return true
	}

	if cngwMcpServerAclSetChanged(plan.AclConsumerIds, state.AclConsumerIds) {
		return true
	}

	return cngwMcpServerAclSetChanged(plan.AclConsumerGroupIds, state.AclConsumerGroupIds)
}

// cngwMcpServerAclSetChanged compares one planned set with its prior state; an
// unknown planned set is not treated as a change.
func cngwMcpServerAclSetChanged(plan, state types.Set) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}
