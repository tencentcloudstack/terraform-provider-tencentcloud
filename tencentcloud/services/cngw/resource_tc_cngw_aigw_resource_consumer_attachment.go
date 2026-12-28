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

// Compile-time interface assertions. Only assert the extension interfaces; the
// base resource.Resource interface is checked implicitly by the factory return
// value. ResourceWithImportState is kept: attachments import by their composite
// id.
var (
	_ resource.ResourceWithConfigure   = &CngwAigwResourceConsumerAttachmentResource{}
	_ resource.ResourceWithImportState = &CngwAigwResourceConsumerAttachmentResource{}
)

// NewCngwAigwResourceConsumerAttachmentResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwAigwResourceConsumerAttachmentResource() resource.Resource {
	return &CngwAigwResourceConsumerAttachmentResource{}
}

// CngwAigwResourceConsumerAttachmentResource implements resource.Resource for
// tencentcloud_cngw_aigw_resource_consumer_attachment.
type CngwAigwResourceConsumerAttachmentResource struct {
	fw.ResourceWithConfigure
}

// CngwAigwResourceConsumerAttachmentResourceModel maps the schema attributes.
type CngwAigwResourceConsumerAttachmentResourceModel struct {
	Id           types.String `tfsdk:"id"`
	GatewayId    types.String `tfsdk:"gateway_id"`
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceId   types.String `tfsdk:"resource_id"`
	ConsumerId   types.String `tfsdk:"consumer_id"`
	ModelScopes  types.List   `tfsdk:"model_scopes"`
}

// CngwAigwResourceConsumerAttachmentModelScopeModel maps one ModelScopes
// element.
type CngwAigwResourceConsumerAttachmentModelScopeModel struct {
	ScopeType        types.String `tfsdk:"scope_type"`
	AllowList        types.List   `tfsdk:"allow_list"`
	MagRefs          types.List   `tfsdk:"mag_refs"`
	AllowedModels    types.List   `tfsdk:"allowed_models"`
	TimeWindow       types.Object `tfsdk:"time_window"`
	ModelTimeWindows types.List   `tfsdk:"model_time_windows"`
}

// CngwAigwResourceConsumerAttachmentAllowedModelModel maps one AllowedModels
// element.
type CngwAigwResourceConsumerAttachmentAllowedModelModel struct {
	Model    types.String `tfsdk:"model"`
	Provider types.String `tfsdk:"provider"`
}

// CngwAigwResourceConsumerAttachmentTimeWindowModel maps the TimeWindow
// object.
type CngwAigwResourceConsumerAttachmentTimeWindowModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
	Rules   types.List `tfsdk:"rules"`
}

// CngwAigwResourceConsumerAttachmentTimeWindowRuleModel maps one Rules
// element.
type CngwAigwResourceConsumerAttachmentTimeWindowRuleModel struct {
	Name       types.String `tfsdk:"name"`
	Priority   types.Int64  `tfsdk:"priority"`
	Weekdays   types.List   `tfsdk:"weekdays"`
	StartTime  types.String `tfsdk:"start_time"`
	EndTime    types.String `tfsdk:"end_time"`
	CurrentHit types.Bool   `tfsdk:"current_hit"`
}

// CngwAigwResourceConsumerAttachmentModelTimeWindowModel maps one
// ModelTimeWindows element.
type CngwAigwResourceConsumerAttachmentModelTimeWindowModel struct {
	Model    types.String `tfsdk:"model"`
	Provider types.String `tfsdk:"provider"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Rules    types.List   `tfsdk:"rules"`
}

func (r *CngwAigwResourceConsumerAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_aigw_resource_consumer_attachment"
}

func (r *CngwAigwResourceConsumerAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the authorization of an AI gateway resource consumer.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `gateway_id#resource_type#resource_id#consumer_id`.",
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
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "Resource type. Enumeration values: ModelAPI: model API; MCPServer: MCP service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Required:    true,
				Description: "Resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"consumer_id": schema.StringAttribute{
				Required:    true,
				Description: "Consumer ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_scopes": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Available model scope of the AI gateway.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: cngwAigwResourceConsumerAttachmentModelScopeAttributes,
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// cngwAigwResourceConsumerAttachmentModelScopeAttributes declares the schema
// of one ModelScopes element.
var cngwAigwResourceConsumerAttachmentModelScopeAttributes = map[string]schema.Attribute{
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
			Attributes: cngwAigwResourceConsumerAttachmentAllowedModelAttributes,
		},
	},
	"time_window": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Unified time window for the ALL or MAG scope. This parameter is mutually exclusive with ModelTimeWindows.",
		Attributes:  cngwAigwResourceConsumerAttachmentTimeWindowAttributes,
	},
	"model_time_windows": schema.ListNestedAttribute{
		Optional:    true,
		Description: "Time window for each model and provider combination within the ALLOWLIST scope.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwAigwResourceConsumerAttachmentModelTimeWindowAttributes,
		},
	},
}

// cngwAigwResourceConsumerAttachmentAllowedModelAttributes declares the schema
// of one AllowedModels element.
var cngwAigwResourceConsumerAttachmentAllowedModelAttributes = map[string]schema.Attribute{
	"model": schema.StringAttribute{
		Optional:    true,
		Description: "Model name.",
	},
	"provider": schema.StringAttribute{
		Optional:    true,
		Description: "Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.",
	},
}

// cngwAigwResourceConsumerAttachmentTimeWindowAttributes declares the schema
// of the TimeWindow object.
var cngwAigwResourceConsumerAttachmentTimeWindowAttributes = map[string]schema.Attribute{
	"enabled": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable the time window. false indicates that the time is not limited.",
	},
	"rules": schema.ListNestedAttribute{
		Optional:    true,
		Description: "Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwAigwResourceConsumerAttachmentTimeWindowRuleAttributes,
		},
	},
}

// cngwAigwResourceConsumerAttachmentModelTimeWindowAttributes declares the
// schema of one ModelTimeWindows element.
var cngwAigwResourceConsumerAttachmentModelTimeWindowAttributes = map[string]schema.Attribute{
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
			Attributes: cngwAigwResourceConsumerAttachmentTimeWindowRuleAttributes,
		},
	},
}

// cngwAigwResourceConsumerAttachmentTimeWindowRuleAttributes declares the
// schema of one Rules element.
var cngwAigwResourceConsumerAttachmentTimeWindowRuleAttributes = map[string]schema.Attribute{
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

// Create authorizes the consumer to access the AI gateway resource.
func (r *CngwAigwResourceConsumerAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwAigwResourceConsumerAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	resourceType := plan.ResourceType.ValueString()
	resourceId := plan.ResourceId.ValueString()
	consumerId := plan.ConsumerId.ValueString()
	if gatewayId == "" || resourceType == "" || resourceId == "" || consumerId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"gateway_id, resource_type, resource_id and consumer_id are all required.",
		)

		return
	}

	addAIGWConsumerAuthToResourceRequest := cngwv20230418.NewAddAIGWConsumerAuthToResourceRequest()
	addAIGWConsumerAuthToResourceRequest.GatewayId = fwHelper.String(gatewayId)
	addAIGWConsumerAuthToResourceRequest.ResourceType = fwHelper.String(resourceType)
	addAIGWConsumerAuthToResourceRequest.ResourceId = fwHelper.String(resourceId)
	addAIGWConsumerAuthToResourceRequest.ConsumerIds = []*string{fwHelper.String(consumerId)}
	addAIGWConsumerAuthToResourceRequest.ModelScopes = expandCngwAigwResourceConsumerAttachmentModelScopes(ctx, plan.ModelScopes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	if err := service.AddAIGWConsumerAuthToResource(ctx, addAIGWConsumerAuthToResourceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error adding CNGW AI gateway resource consumer auth",
			fmt.Sprintf("AddAIGWConsumerAuthToResource failed: %v", err),
		)

		return
	}

	// The composite id holds exactly the segments the bind/unbind APIs and the
	// parent-level consumer list address, joined parent-first:
	// GatewayId#ResourceType#ResourceId#ConsumerId.
	plan.Id = types.StringValue(fwHelper.IdFormat(gatewayId, resourceType, resourceId, consumerId))

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayConsumerListRequest := newCngwAigwResourceConsumerListRequest(gatewayId, resourceType, resourceId)
	consumers, err := service.DescribeCloudNativeAPIGatewayConsumerList(ctx, describeCloudNativeAPIGatewayConsumerListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW AI gateway resource consumer attachment after create", err.Error())
		return
	}

	item := findCngwAigwResourceConsumer(consumers, consumerId)
	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW AI gateway resource consumer attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the attachment from the parent-level consumer list API.
func (r *CngwAigwResourceConsumerAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwAigwResourceConsumerAttachmentResourceModel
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
	consumerId := parts[3]

	describeCloudNativeAPIGatewayConsumerListRequest := newCngwAigwResourceConsumerListRequest(gatewayId, resourceType, resourceId)

	service := NewCngwService(r.Client())

	consumers, err := service.DescribeCloudNativeAPIGatewayConsumerList(ctx, describeCloudNativeAPIGatewayConsumerListRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW AI gateway resource consumer attachment", err.Error())
		return
	}

	item := findCngwAigwResourceConsumer(consumers, consumerId)

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW AI gateway resource consumer attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = fwHelper.StringValueOrPrev(fwHelper.String(gatewayId), state.GatewayId)
	state.ResourceType = fwHelper.StringValueOrPrev(fwHelper.String(resourceType), state.ResourceType)
	state.ResourceId = fwHelper.StringValueOrPrev(fwHelper.String(resourceId), state.ResourceId)
	state.ConsumerId = fwHelper.StringValueOrPrev(fwHelper.String(consumerId), state.ConsumerId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; it only persists the plan unchanged.
func (r *CngwAigwResourceConsumerAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwAigwResourceConsumerAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes the consumer authorization from the AI gateway resource.
func (r *CngwAigwResourceConsumerAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwAigwResourceConsumerAttachmentResourceModel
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
	consumerId := parts[3]

	removeAIGWConsumerAuthFromResourceRequest := cngwv20230418.NewRemoveAIGWConsumerAuthFromResourceRequest()
	removeAIGWConsumerAuthFromResourceRequest.GatewayId = fwHelper.String(gatewayId)
	removeAIGWConsumerAuthFromResourceRequest.ResourceType = fwHelper.String(resourceType)
	removeAIGWConsumerAuthFromResourceRequest.ResourceId = fwHelper.String(resourceId)
	removeAIGWConsumerAuthFromResourceRequest.ConsumerIds = []*string{fwHelper.String(consumerId)}

	service := NewCngwService(r.Client())

	if err := service.RemoveAIGWConsumerAuthFromResource(ctx, removeAIGWConsumerAuthFromResourceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error removing CNGW AI gateway resource consumer auth",
			fmt.Sprintf("RemoveAIGWConsumerAuthFromResource failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#resource_type#resource_id#consumer_id`, setting each segment.
func (r *CngwAigwResourceConsumerAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 4)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_type"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_id"), parts[3])...)
}

// newCngwAigwResourceConsumerListRequest builds the parent-level describe
// request filtered by the gateway and the authorized resource. The service
// method drives the pagination (Limit/Offset).
func newCngwAigwResourceConsumerListRequest(gatewayId, resourceType, resourceId string) *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListRequest {
	describeCloudNativeAPIGatewayConsumerListRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayConsumerListRequest()
	describeCloudNativeAPIGatewayConsumerListRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayConsumerListRequest.ResourceType = fwHelper.String(resourceType)
	describeCloudNativeAPIGatewayConsumerListRequest.ResourceId = fwHelper.String(resourceId)

	return describeCloudNativeAPIGatewayConsumerListRequest
}

// findCngwAigwResourceConsumer picks the attachment's own binding from the
// parent-level consumer list by matching the consumer id segment.
func findCngwAigwResourceConsumer(consumers []*cngwv20230418.CNAPIGwConsumer, consumerId string) *cngwv20230418.CNAPIGwConsumer {
	for _, item := range consumers {
		if item == nil || item.ConsumerId == nil || *item.ConsumerId != consumerId {
			continue
		}

		return item
	}

	return nil
}

// expandCngwAigwResourceConsumerAttachmentModelScopes converts the configured
// model_scopes list into the SDK structure.
func expandCngwAigwResourceConsumerAttachmentModelScopes(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWModelScope {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwAigwResourceConsumerAttachmentModelScopeModel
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
			AllowedModels:    expandCngwAigwResourceConsumerAttachmentAllowedModels(ctx, item.AllowedModels, diags),
			TimeWindow:       expandCngwAigwResourceConsumerAttachmentTimeWindow(ctx, item.TimeWindow, diags),
			ModelTimeWindows: expandCngwAigwResourceConsumerAttachmentModelTimeWindows(ctx, item.ModelTimeWindows, diags),
		})
	}

	return scopes
}

// expandCngwAigwResourceConsumerAttachmentAllowedModels converts the
// configured allowed_models list into the SDK structure.
func expandCngwAigwResourceConsumerAttachmentAllowedModels(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWAllowedModel {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwAigwResourceConsumerAttachmentAllowedModelModel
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

// expandCngwAigwResourceConsumerAttachmentTimeWindow converts the configured
// time_window object into the SDK structure.
func expandCngwAigwResourceConsumerAttachmentTimeWindow(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWTimeWindowConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwAigwResourceConsumerAttachmentTimeWindowModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWTimeWindowConfig{
		Enabled: fwHelper.BoolPointerFromValue(model.Enabled),
		Rules:   expandCngwAigwResourceConsumerAttachmentTimeWindowRules(ctx, model.Rules, diags),
	}
}

// expandCngwAigwResourceConsumerAttachmentTimeWindowRules converts the
// configured rules list into the SDK structure.
func expandCngwAigwResourceConsumerAttachmentTimeWindowRules(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWTimeWindowRule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwAigwResourceConsumerAttachmentTimeWindowRuleModel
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

// expandCngwAigwResourceConsumerAttachmentModelTimeWindows converts the
// configured model_time_windows list into the SDK structure.
func expandCngwAigwResourceConsumerAttachmentModelTimeWindows(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWModelTimeWindow {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwAigwResourceConsumerAttachmentModelTimeWindowModel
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
			Rules:    expandCngwAigwResourceConsumerAttachmentTimeWindowRules(ctx, item.Rules, diags),
		})
	}

	return windows
}
