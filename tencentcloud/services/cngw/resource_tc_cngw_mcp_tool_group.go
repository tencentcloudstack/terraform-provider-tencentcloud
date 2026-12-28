package cngw

import (
	"context"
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
// the resource imports by its composite id (gateway id + group id).
var (
	_ resource.ResourceWithConfigure   = &CngwMcpToolGroupResource{}
	_ resource.ResourceWithImportState = &CngwMcpToolGroupResource{}
)

// NewCngwMcpToolGroupResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwMcpToolGroupResource() resource.Resource {
	return &CngwMcpToolGroupResource{}
}

// CngwMcpToolGroupResource implements resource.Resource for
// tencentcloud_cngw_mcp_tool_group.
type CngwMcpToolGroupResource struct {
	fw.ResourceWithConfigure
}

// CngwMcpToolGroupResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CngwMcpToolGroupResourceModel struct {
	Id               types.String `tfsdk:"id"`
	GroupId          types.String `tfsdk:"group_id"`
	GatewayId        types.String `tfsdk:"gateway_id"`
	Name             types.String `tfsdk:"name"`
	DisplayName      types.String `tfsdk:"display_name"`
	ConflictStrategy types.String `tfsdk:"conflict_strategy"`
	Description      types.String `tfsdk:"description"`
	ToolCountLimit   types.Int64  `tfsdk:"tool_count_limit"`
}

func (r *CngwMcpToolGroupResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_mcp_tool_group"
}

func (r *CngwMcpToolGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW MCP tool group.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + group id),
			// both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<GroupId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"group_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the MCP Tool group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The gateway id addresses every API (create / describe / modify /
			// delete) and none of the update APIs accepts a new gateway, so a
			// change forces recreation.
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The group name is only accepted by the create API, so a change
			// forces recreation.
			"name": schema.StringAttribute{
				Required:    true,
				Description: "MCP tool group name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the MCP tool group.",
			},
			"conflict_strategy": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tool name conflict handling strategy. Valid values: `AutoPrefix`: automatically add the MCP name as a prefix when a tool with the same name already exists in the group; `Reject`: tools with duplicate names are not allowed.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description of the MCP tool group.",
			},
			"tool_count_limit": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum number of tools allowed in the MCP tool group. Value range: [1, 100].",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CngwMcpToolGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwMcpToolGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewCreateCloudNativeAPIGatewayMCPToolGroupRequest()
	createCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	createCloudNativeAPIGatewayMCPToolGroupRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewayMCPToolGroupRequest.DisplayName = fwHelper.StringPointerFromValue(plan.DisplayName)
	createCloudNativeAPIGatewayMCPToolGroupRequest.ConflictStrategy = fwHelper.StringPointerFromValue(plan.ConflictStrategy)
	createCloudNativeAPIGatewayMCPToolGroupRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewayMCPToolGroupRequest.ToolCountLimit = fwHelper.Uint64PointerFromValue(plan.ToolCountLimit)

	service := NewCngwService(r.Client())

	groupId, err := service.CreateCloudNativeAPIGatewayMCPToolGroup(ctx, createCloudNativeAPIGatewayMCPToolGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW MCP tool group",
			fmt.Sprintf("CreateCloudNativeAPIGatewayMCPToolGroup failed: %v", err),
		)

		return
	}

	if groupId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW MCP tool group",
			"CreateCloudNativeAPIGatewayMCPToolGroup returned an empty group id.",
		)

		return
	}

	// Every addressing API needs both the gateway id and the group id, so the
	// composite id carries both: <GatewayId>#<GroupId>. The gateway id is a
	// Required attribute, so the plan always holds a known value here.
	plan.Id = types.StringValue(cngwMcpToolGroupIdFormat(plan.GatewayId.ValueString(), groupId))
	plan.GroupId = types.StringValue(groupId)

	planned := plan
	normalizeCngwMcpToolGroupComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPToolGroupRequest()
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GroupId = fwHelper.String(groupId)

	item, err := service.DescribeCloudNativeAPIGatewayMCPToolGroup(ctx, describeCloudNativeAPIGatewayMCPToolGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP tool group after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW MCP tool group not readable after create",
			fmt.Sprintf("MCP tool group %s was created but cannot be read back", groupId),
		)

		return
	}

	applyCngwMcpToolGroupReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwMcpToolGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwMcpToolGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, groupId, err := cngwMcpToolGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP tool group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<GroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPToolGroupRequest()
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GroupId = fwHelper.String(groupId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGatewayMCPToolGroup(ctx, describeCloudNativeAPIGatewayMCPToolGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP tool group", err.Error())
		return
	}

	// DescribeCloudNativeAPIGatewayMCPToolGroup is an exact lookup: a nil
	// Result means the MCP tool group no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW MCP tool group %s not found, removing from state.", groupId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.GroupId = types.StringValue(groupId)
	resp.Diagnostics.Append(refreshCngwMcpToolGroupModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwMcpToolGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwMcpToolGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwMcpToolGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, groupId, err := cngwMcpToolGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP tool group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<GroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	if cngwMcpToolGroupChanged(plan, state) {
		modifyCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayMCPToolGroupRequest()
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.GroupId = fwHelper.String(groupId)
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.DisplayName = fwHelper.StringPointerFromValue(plan.DisplayName)
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.ConflictStrategy = fwHelper.StringPointerFromValue(plan.ConflictStrategy)
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		modifyCloudNativeAPIGatewayMCPToolGroupRequest.ToolCountLimit = fwHelper.Uint64PointerFromValue(plan.ToolCountLimit)

		if err := service.ModifyCloudNativeAPIGatewayMCPToolGroup(ctx, modifyCloudNativeAPIGatewayMCPToolGroupRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW MCP tool group",
				fmt.Sprintf("ModifyCloudNativeAPIGatewayMCPToolGroup failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPToolGroupRequest()
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPToolGroupRequest.GroupId = fwHelper.String(groupId)

	item, err := service.DescribeCloudNativeAPIGatewayMCPToolGroup(ctx, describeCloudNativeAPIGatewayMCPToolGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP tool group after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW MCP tool group not readable after update",
			fmt.Sprintf("MCP tool group %s was updated but cannot be read back", groupId),
		)

		return
	}

	plan.Id = state.Id
	plan.GroupId = state.GroupId
	applyCngwMcpToolGroupReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwMcpToolGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwMcpToolGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, groupId, err := cngwMcpToolGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP tool group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<GroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteCloudNativeAPIGatewayMCPToolGroupRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewayMCPToolGroupRequest()
	deleteCloudNativeAPIGatewayMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
	deleteCloudNativeAPIGatewayMCPToolGroupRequest.GroupId = fwHelper.String(groupId)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGatewayMCPToolGroup(ctx, deleteCloudNativeAPIGatewayMCPToolGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW MCP tool group",
			fmt.Sprintf("DeleteCloudNativeAPIGatewayMCPToolGroup failed: %v", err),
		)

		return
	}
}

// cngwMcpToolGroupIdFormat joins the two values every addressing API
// (describe / modify / delete) requires into the composite resource id. The
// order is <GatewayId>#<GroupId>: the gateway is the parent of the group.
func cngwMcpToolGroupIdFormat(gatewayId, groupId string) string {
	return fwHelper.IdFormat(gatewayId, groupId)
}

// cngwMcpToolGroupIdParse splits the composite resource id back into the two
// values the addressing APIs require.
func cngwMcpToolGroupIdParse(id string) (gatewayId string, groupId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	groupId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#group_id`, setting both segments.
func (r *CngwMcpToolGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, groupId, err := cngwMcpToolGroupIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP tool group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<GroupId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), groupId)...)
}

// cngwMcpToolGroupChanged reports whether any attribute the modify API covers
// differs between the plan and the state. An unknown planned value is not a
// change: the framework marks a config-omitted Optional+Computed attribute
// unknown whenever the plan changes.
func cngwMcpToolGroupChanged(plan, state CngwMcpToolGroupResourceModel) bool {
	if !plan.DisplayName.Equal(state.DisplayName) {
		return true
	}

	return cngwMcpToolGroupStringChanged(plan.ConflictStrategy, state.ConflictStrategy) ||
		cngwMcpToolGroupStringChanged(plan.Description, state.Description) ||
		cngwMcpToolGroupInt64Changed(plan.ToolCountLimit, state.ToolCountLimit)
}

// cngwMcpToolGroupStringChanged reports whether a string attribute has a KNOWN
// plan value that differs from the state.
func cngwMcpToolGroupStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwMcpToolGroupInt64Changed is cngwMcpToolGroupStringChanged for int64.
func cngwMcpToolGroupInt64Changed(plan, state types.Int64) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// refreshCngwMcpToolGroupModel copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is never called from the apply path.
func refreshCngwMcpToolGroupModel(ctx context.Context, m *CngwMcpToolGroupResourceModel, item *cngwv20230418.AIGWToolGroup) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.DisplayName = fwHelper.StringValueOrPrev(item.DisplayName, m.DisplayName)
	m.ConflictStrategy = fwHelper.StringValueOrPrev(item.ConflictStrategy, m.ConflictStrategy)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.ToolCountLimit = fwHelper.Int64ValueFromUintOrPrev(item.ToolCountLimit, m.ToolCountLimit)

	return diags
}

// applyCngwMcpToolGroupReadBack merges the post-write read-back into the
// PLANNED model for Create and Update: a KNOWN planned value stays verbatim,
// and an UNKNOWN planned value adopts the cloud value.
func applyCngwMcpToolGroupReadBack(ctx context.Context, m *CngwMcpToolGroupResourceModel, item *cngwv20230418.AIGWToolGroup, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.ConflictStrategy.IsUnknown() {
		m.ConflictStrategy = fwHelper.StringPointerValueOrNull(item.ConflictStrategy)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.ToolCountLimit.IsUnknown() {
		m.ToolCountLimit = fwHelper.Int64ValueFromUint(item.ToolCountLimit)
	}
}

// normalizeCngwMcpToolGroupComputedUnknowns rewrites unknown attributes to
// typed nulls so the model can be persisted into state before the read-back
// fills them with the cloud-side values.
func normalizeCngwMcpToolGroupComputedUnknowns(m *CngwMcpToolGroupResourceModel) {
	if m.ConflictStrategy.IsUnknown() {
		m.ConflictStrategy = types.StringNull()
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.ToolCountLimit.IsUnknown() {
		m.ToolCountLimit = types.Int64Null()
	}
}
