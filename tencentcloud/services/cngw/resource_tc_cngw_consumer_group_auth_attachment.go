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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the attachment imports by its parent-first composite id.
var (
	_ resource.ResourceWithConfigure   = &CngwConsumerGroupAuthAttachmentResource{}
	_ resource.ResourceWithImportState = &CngwConsumerGroupAuthAttachmentResource{}
)

// NewCngwConsumerGroupAuthAttachmentResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwConsumerGroupAuthAttachmentResource() resource.Resource {
	return &CngwConsumerGroupAuthAttachmentResource{}
}

// CngwConsumerGroupAuthAttachmentResource implements resource.Resource for
// tencentcloud_cngw_consumer_group_auth_attachment.
type CngwConsumerGroupAuthAttachmentResource struct {
	fw.ResourceWithConfigure
}

// CngwConsumerGroupAuthAttachmentModelAllowedModel maps one element of
// AllowedModels.
type CngwConsumerGroupAuthAttachmentModelAllowedModel struct {
	Model    types.String `tfsdk:"model"`
	Provider types.String `tfsdk:"provider"`
}

// CngwConsumerGroupAuthAttachmentTimeWindowRuleModel maps one element of
// Rules.
type CngwConsumerGroupAuthAttachmentTimeWindowRuleModel struct {
	Name       types.String `tfsdk:"name"`
	Priority   types.Int64  `tfsdk:"priority"`
	Weekdays   types.List   `tfsdk:"weekdays"`
	StartTime  types.String `tfsdk:"start_time"`
	EndTime    types.String `tfsdk:"end_time"`
	CurrentHit types.Bool   `tfsdk:"current_hit"`
}

// CngwConsumerGroupAuthAttachmentTimeWindowModel maps the TimeWindow object.
type CngwConsumerGroupAuthAttachmentTimeWindowModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
	Rules   types.List `tfsdk:"rules"`
}

// CngwConsumerGroupAuthAttachmentModelTimeWindowModel maps one element of
// ModelTimeWindows.
type CngwConsumerGroupAuthAttachmentModelTimeWindowModel struct {
	Model    types.String `tfsdk:"model"`
	Provider types.String `tfsdk:"provider"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Rules    types.List   `tfsdk:"rules"`
}

// CngwConsumerGroupAuthAttachmentModelScopeModel maps one element of
// ModelScopes.
type CngwConsumerGroupAuthAttachmentModelScopeModel struct {
	ScopeType        types.String `tfsdk:"scope_type"`
	AllowList        types.List   `tfsdk:"allow_list"`
	MagRefs          types.List   `tfsdk:"mag_refs"`
	AllowedModels    types.List   `tfsdk:"allowed_models"`
	TimeWindow       types.Object `tfsdk:"time_window"`
	ModelTimeWindows types.List   `tfsdk:"model_time_windows"`
}

// CngwConsumerGroupAuthAttachmentResourceModel maps the schema attributes;
// each attribute appears exactly once.
type CngwConsumerGroupAuthAttachmentResourceModel struct {
	Id              types.String `tfsdk:"id"`
	GatewayId       types.String `tfsdk:"gateway_id"`
	ResourceType    types.String `tfsdk:"resource_type"`
	ResourceId      types.String `tfsdk:"resource_id"`
	ConsumerGroupId types.String `tfsdk:"consumer_group_id"`
	ModelScopes     types.List   `tfsdk:"model_scopes"`
}

func (r *CngwConsumerGroupAuthAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_consumer_group_auth_attachment"
}

func (r *CngwConsumerGroupAuthAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to attach a CNGW consumer group authorization to a gateway resource.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id, resource
			// type, resource id and consumer group id), all of them are
			// required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, in the format of `<GatewayId>#<ResourceType>#<ResourceId>#<ConsumerGroupId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "Resource type. Enumeration values: ModelAPI: model API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the corresponding resource.; When ResourceType=ModelAPI, it is the model API ID.; When ResourceType=MCPServer, it is the MCP Server ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"consumer_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Group id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_scopes": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Available scope of the AI gateway model.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"scope_type": schema.StringAttribute{
							Optional:    true,
							Description: "Scope type. Enumeration values: ALL: Allow all access; ALLOWLIST: List of models allowed to access; MAG: Model access group.",
						},
						"allow_list": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "List of models allowed to access. Set this parameter when ScopeType=ALLOWLIST.",
						},
						"mag_refs": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Model access group. Set this parameter when ScopeType=MAG.",
						},
						"allowed_models": schema.ListNestedAttribute{
							Optional:    true,
							Description: "List of models and providers allowed to access. If set, this list is used as the model scope.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"model": schema.StringAttribute{
										Optional:    true,
										Description: "Model name.",
									},
									"provider": schema.StringAttribute{
										Optional:    true,
										Description: "Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.",
									},
								},
							},
						},
						"time_window": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Unified time window for the ALL or MAG scope. This parameter is mutually exclusive with ModelTimeWindows.",
							Attributes: map[string]schema.Attribute{
								"enabled": schema.BoolAttribute{
									Optional:    true,
									Description: "Whether to enable the time window. false indicates that the time is not limited.",
								},
								"rules": schema.ListNestedAttribute{
									Optional:    true,
									Description: "Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: cngwConsumerGroupAuthAttachmentTimeWindowRuleAttributes,
									},
								},
							},
						},
						"model_time_windows": schema.ListNestedAttribute{
							Optional:    true,
							Description: "Time window for each model and provider combination within the ALLOWLIST scope.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"model": schema.StringAttribute{
										Optional:    true,
										Description: "Model name.",
									},
									"provider": schema.StringAttribute{
										Optional:    true,
										Description: "Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.",
									},
									"enabled": schema.BoolAttribute{
										Optional:    true,
										Description: "Whether to enable the time window. false indicates that the time is not limited.",
									},
									"rules": schema.ListNestedAttribute{
										Optional:    true,
										Description: "Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: cngwConsumerGroupAuthAttachmentTimeWindowRuleAttributes,
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// cngwConsumerGroupAuthAttachmentTimeWindowRuleAttributes declares the schema
// of one time window rule.
var cngwConsumerGroupAuthAttachmentTimeWindowRuleAttributes = map[string]schema.Attribute{
	"name": schema.StringAttribute{
		Optional:    true,
		Description: "Time window rule name.",
	},
	"priority": schema.Int64Attribute{
		Optional:    true,
		Description: "Time window rule priority. If not specified, the default value 100 is used.",
	},
	"weekdays": schema.ListAttribute{
		Optional:    true,
		ElementType: types.Int64Type,
		Description: "List of days when the rule takes effect. 1 indicates Monday and 7 indicates Sunday.",
	},
	"start_time": schema.StringAttribute{
		Optional:    true,
		Description: "Rule start time, in the format of HH:mm.",
	},
	"end_time": schema.StringAttribute{
		Optional:    true,
		Description: "Rule end time, in the format of HH:mm.",
	},
	"current_hit": schema.BoolAttribute{
		Optional:    true,
		Description: "Read-only. Indicates whether the current time in the gateway time zone matches the rule. This field is ignored when passed in a request.",
	},
}

// Create binds the consumer group authorization.
func (r *CngwConsumerGroupAuthAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwConsumerGroupAuthAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	resourceType := plan.ResourceType.ValueString()
	resourceId := plan.ResourceId.ValueString()
	consumerGroupId := plan.ConsumerGroupId.ValueString()
	if gatewayId == "" || resourceType == "" || resourceId == "" || consumerGroupId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"gateway_id, resource_type, resource_id and consumer_group_id are all required.",
		)

		return
	}

	addCloudNativeAPIGatewayConsumerGroupAuthRequest := cngwv20230418.NewAddCloudNativeAPIGatewayConsumerGroupAuthRequest()
	addCloudNativeAPIGatewayConsumerGroupAuthRequest.GatewayId = fwHelper.String(gatewayId)
	addCloudNativeAPIGatewayConsumerGroupAuthRequest.ResourceType = fwHelper.String(resourceType)
	addCloudNativeAPIGatewayConsumerGroupAuthRequest.ResourceId = fwHelper.String(resourceId)
	addCloudNativeAPIGatewayConsumerGroupAuthRequest.ConsumerGroupIds = []*string{fwHelper.String(consumerGroupId)}
	addCloudNativeAPIGatewayConsumerGroupAuthRequest.ModelScopes = expandCngwConsumerGroupAuthAttachmentModelScopes(ctx, plan.ModelScopes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	if err := service.AddCloudNativeAPIGatewayConsumerGroupAuth(ctx, addCloudNativeAPIGatewayConsumerGroupAuthRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error attaching CNGW consumer group auth",
			fmt.Sprintf("AddCloudNativeAPIGatewayConsumerGroupAuth failed: %v", err),
		)

		return
	}

	plan.Id = types.StringValue(fwHelper.IdFormat(gatewayId, resourceType, resourceId, consumerGroupId))

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayConsumerGroupListRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerGroupListRequest()
	describeCloudNativeAPIGatewayConsumerGroupListRequest.GatewayId = fwHelper.String(gatewayId)

	consumerGroups, err := service.DescribeCloudNativeAPIGatewayConsumerGroupList(ctx, describeCloudNativeAPIGatewayConsumerGroupListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW consumer group auth attachment after create", err.Error())
		return
	}

	item := findCngwConsumerGroupAuthConsumerGroup(consumerGroups, consumerGroupId)
	if item == nil {
		// TODO(human): DescribeCloudNativeAPIGatewayConsumerGroupList only
		// returns consumer groups without the per-resource authorization
		// list, so a freshly created binding cannot be confirmed from the
		// read-back; decide whether to verify through another API or accept
		// the consumer group presence as the binding signal.
		resp.Diagnostics.AddError(
			"CNGW consumer group auth attachment not readable after create",
			fmt.Sprintf("attachment %s was created but consumer group %s is not present in the gateway", plan.Id.ValueString(), consumerGroupId),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the binding from the parent-level consumer group list API.
func (r *CngwConsumerGroupAuthAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwConsumerGroupAuthAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 4)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	gatewayId := parts[0]
	consumerGroupId := parts[3]

	describeCloudNativeAPIGatewayConsumerGroupListRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerGroupListRequest()
	describeCloudNativeAPIGatewayConsumerGroupListRequest.GatewayId = fwHelper.String(gatewayId)

	service := NewCngwService(r.Client())

	consumerGroups, err := service.DescribeCloudNativeAPIGatewayConsumerGroupList(ctx, describeCloudNativeAPIGatewayConsumerGroupListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW consumer group auth attachment", err.Error())
		return
	}

	item := findCngwConsumerGroupAuthConsumerGroup(consumerGroups, consumerGroupId)
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW consumer group auth attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	// TODO(human): DescribeCloudNativeAPIGatewayConsumerGroupList does not
	// return the authorization list, so only the consumer group presence is
	// verifiable here and no attribute is refreshed from the cloud; confirm
	// whether another describe API should be queried instead.
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is a no-op: every configurable attribute carries RequiresReplace,
// so Terraform destroys and recreates the attachment instead of calling this.
func (r *CngwConsumerGroupAuthAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwConsumerGroupAuthAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete unbinds the consumer group authorization.
func (r *CngwConsumerGroupAuthAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwConsumerGroupAuthAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 4)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	gatewayId := parts[0]
	resourceType := parts[1]
	resourceId := parts[2]
	consumerGroupId := parts[3]

	removeCloudNativeAPIGatewayConsumerGroupAuthRequest := cngwv20230418.NewRemoveCloudNativeAPIGatewayConsumerGroupAuthRequest()
	removeCloudNativeAPIGatewayConsumerGroupAuthRequest.GatewayId = fwHelper.String(gatewayId)
	removeCloudNativeAPIGatewayConsumerGroupAuthRequest.ResourceType = fwHelper.String(resourceType)
	removeCloudNativeAPIGatewayConsumerGroupAuthRequest.ResourceId = fwHelper.String(resourceId)
	removeCloudNativeAPIGatewayConsumerGroupAuthRequest.ConsumerGroupIds = []*string{fwHelper.String(consumerGroupId)}

	service := NewCngwService(r.Client())

	if err := service.RemoveCloudNativeAPIGatewayConsumerGroupAuth(ctx, removeCloudNativeAPIGatewayConsumerGroupAuthRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error detaching CNGW consumer group auth",
			fmt.Sprintf("RemoveCloudNativeAPIGatewayConsumerGroupAuth failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#resource_type#resource_id#consumer_group_id`, setting each
// segment attribute.
func (r *CngwConsumerGroupAuthAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 4)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_type"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_group_id"), parts[3])...)
}

// findCngwConsumerGroupAuthConsumerGroup picks the consumer group the
// authorization addresses out of the parent-level consumer group list.
func findCngwConsumerGroupAuthConsumerGroup(consumerGroups []*cngwv20230418.CNAPIGwConsumerGroup, consumerGroupId string) *cngwv20230418.CNAPIGwConsumerGroup {
	for _, item := range consumerGroups {
		if item != nil && item.ConsumerGroupId != nil && *item.ConsumerGroupId == consumerGroupId {
			return item
		}
	}

	return nil
}

// expandCngwConsumerGroupAuthAttachmentModelScopes converts model_scopes into
// the SDK structure.
func expandCngwConsumerGroupAuthAttachmentModelScopes(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWModelScope {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwConsumerGroupAuthAttachmentModelScopeModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	scopes := make([]*cngwv20230418.AIGWModelScope, 0, len(items))
	for _, item := range items {
		scopes = append(scopes, &cngwv20230418.AIGWModelScope{
			ScopeType:        fwHelper.StringPointerFromValue(item.ScopeType),
			AllowList:        fwHelper.PointersFromList[string](ctx, item.AllowList, diags),
			MagRefs:          fwHelper.PointersFromList[string](ctx, item.MagRefs, diags),
			AllowedModels:    expandCngwConsumerGroupAuthAttachmentAllowedModels(ctx, item.AllowedModels, diags),
			TimeWindow:       expandCngwConsumerGroupAuthAttachmentTimeWindow(ctx, item.TimeWindow, diags),
			ModelTimeWindows: expandCngwConsumerGroupAuthAttachmentModelTimeWindows(ctx, item.ModelTimeWindows, diags),
		})
	}

	return scopes
}

// expandCngwConsumerGroupAuthAttachmentAllowedModels converts allowed_models
// into the SDK structure.
func expandCngwConsumerGroupAuthAttachmentAllowedModels(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWAllowedModel {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwConsumerGroupAuthAttachmentModelAllowedModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	models := make([]*cngwv20230418.AIGWAllowedModel, 0, len(items))
	for _, item := range items {
		models = append(models, &cngwv20230418.AIGWAllowedModel{
			Model:    fwHelper.StringPointerFromValue(item.Model),
			Provider: fwHelper.StringPointerFromValue(item.Provider),
		})
	}

	return models
}

// expandCngwConsumerGroupAuthAttachmentTimeWindow converts time_window into
// the SDK structure.
func expandCngwConsumerGroupAuthAttachmentTimeWindow(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWTimeWindowConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwConsumerGroupAuthAttachmentTimeWindowModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWTimeWindowConfig{
		Enabled: fwHelper.BoolPointerFromValue(model.Enabled),
		Rules:   expandCngwConsumerGroupAuthAttachmentTimeWindowRules(ctx, model.Rules, diags),
	}
}

// expandCngwConsumerGroupAuthAttachmentTimeWindowRules converts time window
// rules into the SDK structure.
func expandCngwConsumerGroupAuthAttachmentTimeWindowRules(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWTimeWindowRule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwConsumerGroupAuthAttachmentTimeWindowRuleModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	rules := make([]*cngwv20230418.AIGWTimeWindowRule, 0, len(items))
	for _, item := range items {
		rules = append(rules, &cngwv20230418.AIGWTimeWindowRule{
			Name:       fwHelper.StringPointerFromValue(item.Name),
			Priority:   fwHelper.Int64PointerFromValue(item.Priority),
			Weekdays:   fwHelper.PointersFromList[int64](ctx, item.Weekdays, diags),
			StartTime:  fwHelper.StringPointerFromValue(item.StartTime),
			EndTime:    fwHelper.StringPointerFromValue(item.EndTime),
			CurrentHit: fwHelper.BoolPointerFromValue(item.CurrentHit),
		})
	}

	return rules
}

// expandCngwConsumerGroupAuthAttachmentModelTimeWindows converts
// model_time_windows into the SDK structure.
func expandCngwConsumerGroupAuthAttachmentModelTimeWindows(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWModelTimeWindow {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwConsumerGroupAuthAttachmentModelTimeWindowModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	windows := make([]*cngwv20230418.AIGWModelTimeWindow, 0, len(items))
	for _, item := range items {
		windows = append(windows, &cngwv20230418.AIGWModelTimeWindow{
			Model:    fwHelper.StringPointerFromValue(item.Model),
			Provider: fwHelper.StringPointerFromValue(item.Provider),
			Enabled:  fwHelper.BoolPointerFromValue(item.Enabled),
			Rules:    expandCngwConsumerGroupAuthAttachmentTimeWindowRules(ctx, item.Rules, diags),
		})
	}

	return windows
}
