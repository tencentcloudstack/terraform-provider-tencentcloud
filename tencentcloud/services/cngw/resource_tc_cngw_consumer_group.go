package cngw

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + consumer group id).
var (
	_ resource.ResourceWithConfigure   = &CngwConsumerGroupResource{}
	_ resource.ResourceWithImportState = &CngwConsumerGroupResource{}
)

// NewCngwConsumerGroupResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwConsumerGroupResource() resource.Resource {
	return &CngwConsumerGroupResource{}
}

// CngwConsumerGroupResource implements resource.Resource for
// tencentcloud_cngw_consumer_group.
type CngwConsumerGroupResource struct {
	fw.ResourceWithConfigure
}

// CngwConsumerGroupResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CngwConsumerGroupResourceModel struct {
	Id                     types.String `tfsdk:"id"`
	ConsumerGroupId        types.String `tfsdk:"consumer_group_id"`
	GatewayId              types.String `tfsdk:"gateway_id"`
	Name                   types.String `tfsdk:"name"`
	Status                 types.String `tfsdk:"status"`
	Description            types.String `tfsdk:"description"`
	OperationSource        types.String `tfsdk:"operation_source"`
	ParentConsumerGroupIds types.List   `tfsdk:"parent_consumer_group_ids"`
	CreateTime             types.String `tfsdk:"create_time"`
	ModifyTime             types.String `tfsdk:"modify_time"`
	BindCount              types.Int64  `tfsdk:"bind_count"`
	SyncStatus             types.String `tfsdk:"sync_status"`
	SourceType             types.String `tfsdk:"source_type"`
	SyncedVersion          types.String `tfsdk:"synced_version"`
	ExternalId             types.String `tfsdk:"external_id"`
}

func (r *CngwConsumerGroupResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_consumer_group"
}

func (r *CngwConsumerGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW consumer group.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + consumer
			// group id), both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<ConsumerGroupId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"consumer_group_id": schema.StringAttribute{
				Computed:    true,
				Description: "Consumer group ID.",
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Consumer group name, up to 60 characters. It must be unique within the same gateway.",
			},
			"status": schema.StringAttribute{
				Required:    true,
				Description: "Enablement status. Enumeration values: Enable: Enable; Disable: Disable.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Consumer group description, up to 200 characters.",
			},
			"operation_source": schema.StringAttribute{
				Optional:    true,
				Description: "Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"parent_consumer_group_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Used only for CustomOrganization. 1-32 UUIDs of custom parent departments under the current gateway. Multiple parent relationships are fully retained. If omitted, the custom root is used. An empty array is invalid. Synced departments or unowned groups cannot be used. This field is not used for Legacy.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "Creation time.",
			},
			"modify_time": schema.StringAttribute{
				Computed:    true,
				Description: "Update time yyyy-MM-dd hh:mm:ss.",
			},
			"bind_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of bound consumers.",
			},
			"sync_status": schema.StringAttribute{
				Computed:    true,
				Description: "Synchronization status. Enumeration values: Fail: Failed; Succes: Succeeded.",
			},
			"source_type": schema.StringAttribute{
				Computed:    true,
				Description: "Resource type. Enumeration values: Public: Public; Private: Private; SourceDeleted: Source deleted.",
			},
			"synced_version": schema.StringAttribute{
				Computed:    true,
				Description: "Synchronization version.",
			},
			"external_id": schema.StringAttribute{
				Computed:    true,
				Description: "Read-only external identifier of the retained organization department. Returned only for SoftDeleted objects. Used for subsequent deletion checks and not displayed on the basic information page.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CngwConsumerGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwConsumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewCreateCloudNativeAPIGatewayConsumerGroupRequest()
	createCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	createCloudNativeAPIGatewayConsumerGroupRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewayConsumerGroupRequest.Status = fwHelper.StringPointerFromValue(plan.Status)
	createCloudNativeAPIGatewayConsumerGroupRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewayConsumerGroupRequest.OperationSource = fwHelper.StringPointerFromValue(plan.OperationSource)
	createCloudNativeAPIGatewayConsumerGroupRequest.ParentConsumerGroupIds = fwHelper.PointersFromList[string](ctx, plan.ParentConsumerGroupIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	consumerGroupId, err := service.CreateCloudNativeAPIGatewayConsumerGroup(ctx, createCloudNativeAPIGatewayConsumerGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW consumer group",
			fmt.Sprintf("CreateCloudNativeAPIGatewayConsumerGroup failed: %v", err),
		)

		return
	}

	if consumerGroupId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW consumer group",
			"CreateCloudNativeAPIGatewayConsumerGroup returned an empty consumer group id.",
		)

		return
	}

	// Every addressing API needs both the gateway id and the consumer group id,
	// so the composite id carries both: <GatewayId>#<ConsumerGroupId>. The
	// gateway id is a Required attribute, so the plan always holds a known
	// value here.
	plan.Id = types.StringValue(cngwConsumerGroupIdFormat(plan.GatewayId.ValueString(), consumerGroupId))
	plan.ConsumerGroupId = types.StringValue(consumerGroupId)

	planned := plan
	normalizeCngwConsumerGroupComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerGroupRequest()
	describeCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.String(plan.GatewayId.ValueString())
	describeCloudNativeAPIGatewayConsumerGroupRequest.ConsumerGroupId = fwHelper.String(consumerGroupId)

	item, err := service.DescribeCloudNativeAPIGatewayConsumerGroup(ctx, describeCloudNativeAPIGatewayConsumerGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW consumer group after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW consumer group not readable after create",
			fmt.Sprintf("consumer group %s was created but cannot be read back", consumerGroupId),
		)

		return
	}

	applyCngwConsumerGroupReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwConsumerGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwConsumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, consumerGroupId, err := cngwConsumerGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW consumer group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ConsumerGroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerGroupRequest()
	describeCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayConsumerGroupRequest.ConsumerGroupId = fwHelper.String(consumerGroupId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGatewayConsumerGroup(ctx, describeCloudNativeAPIGatewayConsumerGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW consumer group", err.Error())
		return
	}

	// DescribeCloudNativeAPIGatewayConsumerGroup is an exact lookup: a nil
	// Result means the consumer group no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW consumer group %s not found, removing from state.", consumerGroupId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ConsumerGroupId = types.StringValue(consumerGroupId)
	resp.Diagnostics.Append(refreshCngwConsumerGroupModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwConsumerGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwConsumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwConsumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, consumerGroupId, err := cngwConsumerGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW consumer group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ConsumerGroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	if cngwConsumerGroupChanged(plan, state) {
		modifyCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayConsumerGroupRequest()
		modifyCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayConsumerGroupRequest.ConsumerGroupId = fwHelper.String(consumerGroupId)
		modifyCloudNativeAPIGatewayConsumerGroupRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyCloudNativeAPIGatewayConsumerGroupRequest.Status = fwHelper.StringPointerFromValue(plan.Status)
		modifyCloudNativeAPIGatewayConsumerGroupRequest.Description = fwHelper.StringPointerFromValue(plan.Description)

		if err := service.ModifyCloudNativeAPIGatewayConsumerGroup(ctx, modifyCloudNativeAPIGatewayConsumerGroupRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW consumer group",
				fmt.Sprintf("ModifyCloudNativeAPIGatewayConsumerGroup failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerGroupRequest()
	describeCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayConsumerGroupRequest.ConsumerGroupId = fwHelper.String(consumerGroupId)

	item, err := service.DescribeCloudNativeAPIGatewayConsumerGroup(ctx, describeCloudNativeAPIGatewayConsumerGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW consumer group after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW consumer group not readable after update",
			fmt.Sprintf("consumer group %s was updated but cannot be read back", consumerGroupId),
		)

		return
	}

	plan.Id = state.Id
	plan.ConsumerGroupId = types.StringValue(consumerGroupId)
	applyCngwConsumerGroupReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwConsumerGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwConsumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, consumerGroupId, err := cngwConsumerGroupIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW consumer group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ConsumerGroupId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteCloudNativeAPIGatewayConsumerGroupRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewayConsumerGroupRequest()
	deleteCloudNativeAPIGatewayConsumerGroupRequest.GatewayId = fwHelper.String(gatewayId)
	deleteCloudNativeAPIGatewayConsumerGroupRequest.ConsumerGroupId = fwHelper.String(consumerGroupId)
	deleteCloudNativeAPIGatewayConsumerGroupRequest.OperationSource = fwHelper.StringPointerFromValue(state.OperationSource)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGatewayConsumerGroup(ctx, deleteCloudNativeAPIGatewayConsumerGroupRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW consumer group",
			fmt.Sprintf("DeleteCloudNativeAPIGatewayConsumerGroup failed: %v", err),
		)

		return
	}
}

// cngwConsumerGroupIdFormat joins the two values every addressing API
// (describe / modify / delete) requires into the composite resource id. The
// order is <GatewayId>#<ConsumerGroupId>: the gateway is the parent of the
// consumer group.
func cngwConsumerGroupIdFormat(gatewayId, consumerGroupId string) string {
	return fwHelper.IdFormat(gatewayId, consumerGroupId)
}

// cngwConsumerGroupIdParse splits the composite resource id back into the two
// values the addressing APIs require.
func cngwConsumerGroupIdParse(id string) (gatewayId string, consumerGroupId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	consumerGroupId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#consumer_group_id`, setting both segments.
func (r *CngwConsumerGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, consumerGroupId, err := cngwConsumerGroupIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW consumer group id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ConsumerGroupId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_group_id"), consumerGroupId)...)
}

// cngwConsumerGroupChanged reports whether any attribute the modify API covers
// differs between the plan and the state. An unknown planned value is not a
// change.
func cngwConsumerGroupChanged(plan, state CngwConsumerGroupResourceModel) bool {
	if !plan.Name.Equal(state.Name) || !plan.Status.Equal(state.Status) {
		return true
	}

	return cngwConsumerGroupStringChanged(plan.Description, state.Description)
}

// cngwConsumerGroupStringChanged reports whether a string attribute has a
// KNOWN plan value that differs from the state.
func cngwConsumerGroupStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// refreshCngwConsumerGroupModel copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is never called from the apply path.
func refreshCngwConsumerGroupModel(_ context.Context, m *CngwConsumerGroupResourceModel, item *cngwv20230418.CNAPIGwConsumerGroup) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Status = fwHelper.StringValueOrPrev(item.Status, m.Status)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.CreateTime = fwHelper.StringPointerValueOrNull(item.CreateTime)
	m.ModifyTime = fwHelper.StringPointerValueOrNull(item.ModifyTime)
	m.BindCount = fwHelper.Int64ValueFromUintOrPrev(item.BindCount, m.BindCount)
	m.SyncStatus = fwHelper.StringPointerValueOrNull(item.SyncStatus)
	m.SourceType = fwHelper.StringPointerValueOrNull(item.SourceType)
	m.SyncedVersion = fwHelper.StringPointerValueOrNull(item.SyncedVersion)
	m.ExternalId = fwHelper.StringPointerValueOrNull(item.ExternalId)
	// TODO(human): DescribeCloudNativeAPIGatewayConsumerGroup does not return
	// OperationSource or ParentConsumerGroupIds; both are create-only inputs
	// that carry a replace modifier, so they are kept from the previous state.
	return diags
}

// applyCngwConsumerGroupReadBack merges the post-write read-back into the
// PLANNED model for Create and Update: a KNOWN planned value stays verbatim,
// and an UNKNOWN planned value adopts the cloud value.
func applyCngwConsumerGroupReadBack(_ context.Context, m *CngwConsumerGroupResourceModel, item *cngwv20230418.CNAPIGwConsumerGroup, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.CreateTime.IsUnknown() {
		m.CreateTime = fwHelper.StringPointerValueOrNull(item.CreateTime)
	}

	if m.ModifyTime.IsUnknown() {
		m.ModifyTime = fwHelper.StringPointerValueOrNull(item.ModifyTime)
	}

	if m.BindCount.IsUnknown() {
		m.BindCount = fwHelper.Int64ValueFromUint(item.BindCount)
	}

	if m.SyncStatus.IsUnknown() {
		m.SyncStatus = fwHelper.StringPointerValueOrNull(item.SyncStatus)
	}

	if m.SourceType.IsUnknown() {
		m.SourceType = fwHelper.StringPointerValueOrNull(item.SourceType)
	}

	if m.SyncedVersion.IsUnknown() {
		m.SyncedVersion = fwHelper.StringPointerValueOrNull(item.SyncedVersion)
	}

	if m.ExternalId.IsUnknown() {
		m.ExternalId = fwHelper.StringPointerValueOrNull(item.ExternalId)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}
}

// normalizeCngwConsumerGroupComputedUnknowns rewrites unknown computed
// attributes to typed nulls so the model can be persisted into state before
// the read-back fills them with the cloud-side values.
func normalizeCngwConsumerGroupComputedUnknowns(m *CngwConsumerGroupResourceModel) {
	if m.CreateTime.IsUnknown() {
		m.CreateTime = types.StringNull()
	}

	if m.ModifyTime.IsUnknown() {
		m.ModifyTime = types.StringNull()
	}

	if m.BindCount.IsUnknown() {
		m.BindCount = types.Int64Null()
	}

	if m.SyncStatus.IsUnknown() {
		m.SyncStatus = types.StringNull()
	}

	if m.SourceType.IsUnknown() {
		m.SourceType = types.StringNull()
	}

	if m.SyncedVersion.IsUnknown() {
		m.SyncedVersion = types.StringNull()
	}

	if m.ExternalId.IsUnknown() {
		m.ExternalId = types.StringNull()
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
}
