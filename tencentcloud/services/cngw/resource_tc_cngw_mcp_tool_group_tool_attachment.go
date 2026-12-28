package cngw

import (
	"context"
	"fmt"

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

// Compile-time interface assertions. Only assert the extension interfaces; the
// base resource.Resource interface is checked implicitly by the factory return
// value. ResourceWithImportState is kept: attachments import by their composite
// id.
var (
	_ resource.ResourceWithConfigure   = &CngwMcpToolGroupToolAttachmentResource{}
	_ resource.ResourceWithImportState = &CngwMcpToolGroupToolAttachmentResource{}
)

// NewCngwMcpToolGroupToolAttachmentResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwMcpToolGroupToolAttachmentResource() resource.Resource {
	return &CngwMcpToolGroupToolAttachmentResource{}
}

// CngwMcpToolGroupToolAttachmentResource implements resource.Resource for
// tencentcloud_cngw_mcp_tool_group_tool_attachment.
//
// The attachment binds one MCP Tool to an MCP Tool group. Bind and unbind are
// both synchronous; the binding is read back from the tool list of the group.
type CngwMcpToolGroupToolAttachmentResource struct {
	fw.ResourceWithConfigure
}

// CngwMcpToolGroupToolAttachmentResourceModel maps the schema attributes;
// each attribute appears exactly once.
type CngwMcpToolGroupToolAttachmentResourceModel struct {
	Id        types.String `tfsdk:"id"`
	GatewayId types.String `tfsdk:"gateway_id"`
	GroupId   types.String `tfsdk:"group_id"`
	ToolId    types.String `tfsdk:"tool_id"`
}

func (r *CngwMcpToolGroupToolAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_mcp_tool_group_tool_attachment"
}

func (r *CngwMcpToolGroupToolAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an MCP Tool group tool attachment of CNGW.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `gateway_id#group_id#tool_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"group_id": schema.StringAttribute{
				Required:    true,
				Description: "MCP Tool group ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tool_id": schema.StringAttribute{
				Required:    true,
				Description: "MCP Tool ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create binds the MCP Tool to the MCP Tool group.
func (r *CngwMcpToolGroupToolAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwMcpToolGroupToolAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	groupId := plan.GroupId.ValueString()
	toolId := plan.ToolId.ValueString()
	if gatewayId == "" || groupId == "" || toolId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"gateway_id, group_id and tool_id are all required.",
		)

		return
	}

	addCloudNativeAPIGatewayToolsToMCPToolGroupRequest := cngwv20230418.NewAddCloudNativeAPIGatewayToolsToMCPToolGroupRequest()
	addCloudNativeAPIGatewayToolsToMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
	addCloudNativeAPIGatewayToolsToMCPToolGroupRequest.GroupId = fwHelper.String(groupId)
	addCloudNativeAPIGatewayToolsToMCPToolGroupRequest.ToolIdList = []*string{fwHelper.String(toolId)}

	service := NewCngwService(r.Client())

	if err := service.AddCloudNativeAPIGatewayToolsToMCPToolGroup(ctx, addCloudNativeAPIGatewayToolsToMCPToolGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error attaching CNGW MCP Tool group tool",
			fmt.Sprintf("AddCloudNativeAPIGatewayToolsToMCPToolGroup failed: %v", err),
		)

		return
	}

	// The composite id holds exactly the segments the describe/unbind APIs
	// address, joined parent-first: gateway_id#group_id#tool_id.
	plan.Id = types.StringValue(fwHelper.IdFormat(gatewayId, groupId, toolId))

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest()
	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest.GroupId = fwHelper.String(groupId)

	tools, err := service.DescribeCloudNativeAPIGatewayMCPToolGroupToolList(ctx, describeCloudNativeAPIGatewayMCPToolGroupToolListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP Tool group tool attachment after create", err.Error())
		return
	}

	item := findCngwMcpToolGroupTool(tools, toolId)
	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW MCP Tool group tool attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the attachment from the tool list of the MCP Tool group.
func (r *CngwMcpToolGroupToolAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwMcpToolGroupToolAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	gatewayId := parts[0]
	groupId := parts[1]
	toolId := parts[2]

	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest()
	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPToolGroupToolListRequest.GroupId = fwHelper.String(groupId)

	service := NewCngwService(r.Client())

	tools, err := service.DescribeCloudNativeAPIGatewayMCPToolGroupToolList(ctx, describeCloudNativeAPIGatewayMCPToolGroupToolListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP Tool group tool attachment", err.Error())
		return
	}

	item := findCngwMcpToolGroupTool(tools, toolId)

	// "Tool absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW MCP Tool group tool attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = fwHelper.StringValueOrPrev(fwHelper.String(gatewayId), state.GatewayId)
	state.GroupId = fwHelper.StringValueOrPrev(fwHelper.String(groupId), state.GroupId)
	state.ToolId = fwHelper.StringValueOrPrev(fwHelper.String(toolId), state.ToolId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; it only persists the plan unchanged.
func (r *CngwMcpToolGroupToolAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwMcpToolGroupToolAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes the MCP Tool from the MCP Tool group.
func (r *CngwMcpToolGroupToolAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwMcpToolGroupToolAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	gatewayId := parts[0]
	groupId := parts[1]
	toolId := parts[2]

	removeCloudNativeAPIGatewayToolsFromMCPToolGroupRequest := cngwv20230418.NewRemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest()
	removeCloudNativeAPIGatewayToolsFromMCPToolGroupRequest.GatewayId = fwHelper.String(gatewayId)
	removeCloudNativeAPIGatewayToolsFromMCPToolGroupRequest.GroupId = fwHelper.String(groupId)
	removeCloudNativeAPIGatewayToolsFromMCPToolGroupRequest.ToolIdList = []*string{fwHelper.String(toolId)}

	service := NewCngwService(r.Client())

	if err := service.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup(ctx, removeCloudNativeAPIGatewayToolsFromMCPToolGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error detaching CNGW MCP Tool group tool",
			fmt.Sprintf("RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#group_id#tool_id`, setting each segment attribute.
func (r *CngwMcpToolGroupToolAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("tool_id"), parts[2])...)
}

// findCngwMcpToolGroupTool picks this attachment's own tool entry from the tool
// list of the MCP Tool group. The service layer only returns the raw list.
func findCngwMcpToolGroupTool(tools []*cngwv20230418.AIGWGroupToolItem, toolId string) *cngwv20230418.AIGWGroupToolItem {
	for _, item := range tools {
		if item == nil || item.ToolId == nil || *item.ToolId != toolId {
			continue
		}

		return item
	}

	return nil
}
