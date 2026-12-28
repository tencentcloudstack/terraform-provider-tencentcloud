package cngw

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &CngwLlmParamRewritesV2ConfigResource{}
	_ resource.ResourceWithImportState = &CngwLlmParamRewritesV2ConfigResource{}
)

// NewCngwLlmParamRewritesV2ConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwLlmParamRewritesV2ConfigResource() resource.Resource {
	return &CngwLlmParamRewritesV2ConfigResource{}
}

// CngwLlmParamRewritesV2ConfigResource implements resource.Resource for
// tencentcloud_cngw_llm_param_rewrites_v2_config.
type CngwLlmParamRewritesV2ConfigResource struct {
	fw.ResourceWithConfigure
}

// CngwLlmParamRewritesV2ConfigResourceModel maps every top-level schema
// attribute; each attribute appears here exactly once.
type CngwLlmParamRewritesV2ConfigResourceModel struct {
	Id           types.String `tfsdk:"id"`
	GatewayId    types.String `tfsdk:"gateway_id"`
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceId   types.String `tfsdk:"resource_id"`
	Config       types.Object `tfsdk:"config"`
}

// CngwLlmParamRewritesV2ConfigConfigModel maps the config nested attribute.
type CngwLlmParamRewritesV2ConfigConfigModel struct {
	Schema        types.String `tfsdk:"schema"`
	Enabled       types.Bool   `tfsdk:"enabled"`
	Legacy        types.Bool   `tfsdk:"legacy"`
	RequestRules  types.List   `tfsdk:"request_rules"`
	ResponseRules types.List   `tfsdk:"response_rules"`
}

// CngwLlmParamRewritesV2ConfigRuleModel maps one rule element.
type CngwLlmParamRewritesV2ConfigRuleModel struct {
	Id         types.String `tfsdk:"id"`
	Location   types.String `tfsdk:"location"`
	Conditions types.List   `tfsdk:"conditions"`
	Actions    types.List   `tfsdk:"actions"`
}

// CngwLlmParamRewritesV2ConfigConditionModel maps one condition element.
type CngwLlmParamRewritesV2ConfigConditionModel struct {
	Location  types.String `tfsdk:"location"`
	Key       types.String `tfsdk:"key"`
	Operator  types.String `tfsdk:"operator"`
	ValueType types.String `tfsdk:"value_type"`
	Value     types.String `tfsdk:"value"`
}

// CngwLlmParamRewritesV2ConfigActionModel maps one action element.
type CngwLlmParamRewritesV2ConfigActionModel struct {
	Operate types.String `tfsdk:"operate"`
	Key     types.String `tfsdk:"key"`
	Type    types.String `tfsdk:"type"`
	Value   types.String `tfsdk:"value"`
	NewKey  types.String `tfsdk:"new_key"`
	Legacy  types.Bool   `tfsdk:"legacy"`
}

// CngwLlmParamRewritesV2ConfigConditionAttrTypes returns the attribute types
// of the condition object.
func CngwLlmParamRewritesV2ConfigConditionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"location":   types.StringType,
		"key":        types.StringType,
		"operator":   types.StringType,
		"value_type": types.StringType,
		"value":      types.StringType,
	}
}

// CngwLlmParamRewritesV2ConfigActionAttrTypes returns the attribute types of
// the action object.
func CngwLlmParamRewritesV2ConfigActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"operate": types.StringType,
		"key":     types.StringType,
		"type":    types.StringType,
		"value":   types.StringType,
		"new_key": types.StringType,
		"legacy":  types.BoolType,
	}
}

// CngwLlmParamRewritesV2ConfigRuleAttrTypes returns the attribute types of
// the rule object.
func CngwLlmParamRewritesV2ConfigRuleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":       types.StringType,
		"location": types.StringType,
		"conditions": types.ListType{ElemType: types.ObjectType{
			AttrTypes: CngwLlmParamRewritesV2ConfigConditionAttrTypes(),
		}},
		"actions": types.ListType{ElemType: types.ObjectType{
			AttrTypes: CngwLlmParamRewritesV2ConfigActionAttrTypes(),
		}},
	}
}

// CngwLlmParamRewritesV2ConfigAttrTypes returns the attribute types of the
// config object.
func CngwLlmParamRewritesV2ConfigAttrTypes() map[string]attr.Type {
	ruleType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigRuleAttrTypes()}

	return map[string]attr.Type{
		"schema":         types.StringType,
		"enabled":        types.BoolType,
		"legacy":         types.BoolType,
		"request_rules":  types.ListType{ElemType: ruleType},
		"response_rules": types.ListType{ElemType: ruleType},
	}
}

// cngwLlmParamRewritesV2ConfigConditionAttributes declares the schema of the
// condition object.
var cngwLlmParamRewritesV2ConfigConditionAttributes = map[string]schema.Attribute{
	"location": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.",
	},
	"key": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.",
	},
	"operator": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Comparison method. Valid values: eq: equal; ne: not equal; exists: field exists; absent: field does not exist. Equal and not equal require Value. Do not pass Value for exists and absent.",
	},
	"value_type": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Condition value type. Valid values: string, number, boolean, json. When not specified for equal and not equal, it is treated as string.",
	},
	"value": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.",
	},
}

// cngwLlmParamRewritesV2ConfigActionAttributes declares the schema of the
// action object.
var cngwLlmParamRewritesV2ConfigActionAttributes = map[string]schema.Attribute{
	"operate": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Action. Valid values: add: write only when the target does not exist; set: overwrite the existing value, or create it if it does not exist; remove: delete; rename: rename. Same as the legacy API. In the legacy structure, rename is only supported for the response body, and the new path is written in Value. For ordered rules, rename writes the new path in NewKey; do not pass Type or Value.",
	},
	"key": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.",
	},
	"type": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter type. Valid values: string: string; number: number; boolean: boolean; json: object or array; unset: used only for compatible actions where Legacy is true. Required for add and set. Do not pass for remove and rename. Query parameters only allow string.",
	},
	"value": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.",
	},
	"new_key": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Parameter path after renaming. Up to 128 characters. Required only when the action is rename; it cannot be the same as the original path, and the two paths cannot be parent and child of each other. Do not pass for other actions.",
	},
	"legacy": schema.BoolAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Whether it comes from the legacy structure. true means the configuration or action is converted from the legacy structure, with type unset, and can be written back in the legacy structure. It does not change how add and set are executed. false means the caller submits ordered rules directly.",
	},
}

// cngwLlmParamRewritesV2ConfigRuleAttributes declares the schema of the rule
// object.
var cngwLlmParamRewritesV2ConfigRuleAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Rule ID.",
	},
	"location": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.",
	},
	"conditions": schema.ListNestedAttribute{
		Optional: true,
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwLlmParamRewritesV2ConfigConditionAttributes,
		},
		Description: "Match condition list. Up to 5 conditions, and all must be satisfied to execute. Conditions are evaluated on the original content before rewriting.",
	},
	"actions": schema.ListNestedAttribute{
		Optional: true,
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwLlmParamRewritesV2ConfigActionAttributes,
		},
		Description: "Action list. Executed in array order, and a later action can see the writes of an earlier action.",
	},
}

// cngwLlmParamRewritesV2ConfigAttributes declares the schema of the config
// object.
var cngwLlmParamRewritesV2ConfigAttributes = map[string]schema.Attribute{
	"schema": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Rule format. Valid value: v2.",
	},
	"enabled": schema.BoolAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Whether to enable parameter rewriting. true means enabled, false means disabled. Saved rules do not take effect after it is disabled.",
	},
	"legacy": schema.BoolAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Whether it comes from the legacy structure. true means the configuration or action is converted from the legacy structure, with type unset, and can be written back in the legacy structure. It does not change how add and set are executed. false means the caller submits ordered rules directly.",
	},
	"request_rules": schema.ListNestedAttribute{
		Optional: true,
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwLlmParamRewritesV2ConfigRuleAttributes,
		},
		Description: "Request-stage rule list. Up to 32 rules. Rule locations only allow req-body or req-query.",
	},
	"response_rules": schema.ListNestedAttribute{
		Optional: true,
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwLlmParamRewritesV2ConfigRuleAttributes,
		},
		Description: "Response-stage rule list. Up to 32 rules. Rule locations only allow resp-body. A non-empty array is rewritten element by element, an empty array stays empty, and an empty object can have sub-fields written.",
	},
}

// Metadata reports the Terraform type name.
func (r *CngwLlmParamRewritesV2ConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_llm_param_rewrites_v2_config"
}

// Schema declares the CNGW LLM parameter rewrites V2 configuration.
func (r *CngwLlmParamRewritesV2ConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the CNGW LLM parameter rewrites V2 configuration of a gateway resource. " +
			"Create and update both call the ModifyCloudNativeAPIGatewayLLMParamRewritesV2 API, read calls DescribeCloudNativeAPIGatewayLLMParamRewritesV2. " +
			"Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its parent resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the CNGW LLM parameter rewrites V2 configuration, in the format of gateway_id#resource_type#resource_id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "Resource type. Valid values: ModelAPI: model API.",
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
			"config": schema.SingleNestedAttribute{
				Required:    true,
				Attributes:  cngwLlmParamRewritesV2ConfigAttributes,
				Description: "Parameter rewrite configuration.",
			},
		},
	}
}

// Create writes the configuration for the first time. It shares the write
// path with Update because the cloud API exposes a single write operation.
func (r *CngwLlmParamRewritesV2ConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwLlmParamRewritesV2ConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	resourceType := plan.ResourceType.ValueString()
	resourceId := plan.ResourceId.ValueString()
	plan.Id = types.StringValue(cngwLlmParamRewritesV2ConfigIdFormat(gatewayId, resourceType, resourceId))

	service := NewCngwService(r.Client())

	describeCloudNativeAPIGatewayLLMParamRewritesV2Request := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMParamRewritesV2Request()
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceType = fwHelper.String(resourceType)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceId = fwHelper.String(resourceId)
	current, err := service.DescribeCloudNativeAPIGatewayLLMParamRewritesV2(ctx, describeCloudNativeAPIGatewayLLMParamRewritesV2Request)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading CNGW LLM parameter rewrites V2 config before create", err.Error())

		return
	}

	if err == nil && current != nil {
		resp.Diagnostics.AddWarning(
			"Existing CNGW LLM parameter rewrites V2 config detected",
			fmt.Sprintf("The CNGW LLM parameter rewrites V2 configuration on resource %s of gateway %s already exists. "+
				"Applying this configuration will overwrite it. Run `terraform import tencentcloud_cngw_llm_param_rewrites_v2_config.example %s` "+
				"and inspect the plan first if the existing values should be kept.",
				resourceId, gatewayId, plan.Id.ValueString()),
		)
	}

	r.applyCngwLlmParamRewritesV2Config(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the configuration from the cloud.
func (r *CngwLlmParamRewritesV2ConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwLlmParamRewritesV2ConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, resourceType, resourceId, err := cngwLlmParamRewritesV2ConfigIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM parameter rewrites V2 config id",
			fmt.Sprintf("the id must be in the format gateway_id#resource_type#resource_id, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	describeCloudNativeAPIGatewayLLMParamRewritesV2Request := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMParamRewritesV2Request()
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceType = fwHelper.String(resourceType)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceId = fwHelper.String(resourceId)
	cloud, err := service.DescribeCloudNativeAPIGatewayLLMParamRewritesV2(ctx, describeCloudNativeAPIGatewayLLMParamRewritesV2Request)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("CNGW LLM parameter rewrites V2 config %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading CNGW LLM parameter rewrites V2 config", err.Error())

		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ResourceType = types.StringValue(resourceType)
	state.ResourceId = types.StringValue(resourceId)
	state.Config = refreshCngwLlmParamRewritesV2Config(ctx, cloud, state.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned configuration. Shares the write path with
// Create.
func (r *CngwLlmParamRewritesV2ConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwLlmParamRewritesV2ConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwLlmParamRewritesV2ConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locators are RequiresReplace, so the id can never change here.
	plan.Id = state.Id

	service := NewCngwService(r.Client())

	r.applyCngwLlmParamRewritesV2Config(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The configuration
// lives on its parent resource, so destroying the config resource only
// removes it from state.
func (r *CngwLlmParamRewritesV2ConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// cngwLlmParamRewritesV2ConfigIdFormat joins the three locator values every
// addressing API requires into the composite resource id.
func cngwLlmParamRewritesV2ConfigIdFormat(gatewayId, resourceType, resourceId string) string {
	return fwHelper.IdFormat(gatewayId, resourceType, resourceId)
}

// cngwLlmParamRewritesV2ConfigIdParse splits the composite resource id back
// into the three locator values.
func cngwLlmParamRewritesV2ConfigIdParse(id string) (gatewayId string, resourceType string, resourceId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 3)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	resourceType = parts[1]
	resourceId = parts[2]

	return
}

// ImportState supports `terraform import` with the composite id
// gateway_id#resource_type#resource_id, setting all three segments.
func (r *CngwLlmParamRewritesV2ConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, resourceType, resourceId, err := cngwLlmParamRewritesV2ConfigIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM parameter rewrites V2 config id",
			fmt.Sprintf("the id must be in the format gateway_id#resource_type#resource_id, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_type"), resourceType)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), resourceId)...)
}

// applyCngwLlmParamRewritesV2Config writes the planned configuration through
// the write API and reads it back, keeping known planned values verbatim so
// the post-apply state satisfies the plan-equality invariant.
func (r *CngwLlmParamRewritesV2ConfigResource) applyCngwLlmParamRewritesV2Config(ctx context.Context, service CngwService, plan *CngwLlmParamRewritesV2ConfigResourceModel, diags *diag.Diagnostics) {
	config := expandCngwLlmParamRewritesV2Config(ctx, plan.Config, diags)
	if diags.HasError() {
		return
	}

	modifyCloudNativeAPIGatewayLLMParamRewritesV2Request := cngwv20230418.NewModifyCloudNativeAPIGatewayLLMParamRewritesV2Request()
	modifyCloudNativeAPIGatewayLLMParamRewritesV2Request.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	modifyCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceType = fwHelper.StringPointerFromValue(plan.ResourceType)
	modifyCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceId = fwHelper.StringPointerFromValue(plan.ResourceId)
	modifyCloudNativeAPIGatewayLLMParamRewritesV2Request.Config = config
	if err := service.ModifyCloudNativeAPIGatewayLLMParamRewritesV2(ctx, modifyCloudNativeAPIGatewayLLMParamRewritesV2Request); err != nil {
		diags.AddError("Error updating CNGW LLM parameter rewrites V2 config", err.Error())
		return
	}

	describeCloudNativeAPIGatewayLLMParamRewritesV2Request := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMParamRewritesV2Request()
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceType = fwHelper.StringPointerFromValue(plan.ResourceType)
	describeCloudNativeAPIGatewayLLMParamRewritesV2Request.ResourceId = fwHelper.StringPointerFromValue(plan.ResourceId)
	cloud, err := service.DescribeCloudNativeAPIGatewayLLMParamRewritesV2(ctx, describeCloudNativeAPIGatewayLLMParamRewritesV2Request)
	if err != nil {
		diags.AddError("Error reading CNGW LLM parameter rewrites V2 config after update", err.Error())
		return
	}

	plan.Config = mergeCngwLlmParamRewritesV2Config(ctx, cloud, plan.Config, diags)
}

// expandCngwLlmParamRewritesV2Config converts the config object into the SDK
// request struct.
func expandCngwLlmParamRewritesV2Config(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWLLMParamRewriteConfigV2 {
	config := &cngwv20230418.AIGWLLMParamRewriteConfigV2{}
	if value.IsNull() || value.IsUnknown() {
		return config
	}

	var model CngwLlmParamRewritesV2ConfigConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	config.Schema = fwHelper.StringPointerFromValue(model.Schema)
	config.Enabled = fwHelper.BoolPointerFromValue(model.Enabled)
	config.Legacy = fwHelper.BoolPointerFromValue(model.Legacy)
	config.RequestRules = expandCngwLlmParamRewritesV2ConfigRules(ctx, model.RequestRules, diags)
	config.ResponseRules = expandCngwLlmParamRewritesV2ConfigRules(ctx, model.ResponseRules, diags)

	return config
}

// expandCngwLlmParamRewritesV2ConfigRules converts a list of rule objects
// into the SDK rule list.
func expandCngwLlmParamRewritesV2ConfigRules(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWLLMParamRewriteRuleV2 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwLlmParamRewritesV2ConfigRuleModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	rules := make([]*cngwv20230418.AIGWLLMParamRewriteRuleV2, 0, len(items))
	for _, item := range items {
		rules = append(rules, &cngwv20230418.AIGWLLMParamRewriteRuleV2{
			Id:         fwHelper.StringPointerFromValue(item.Id),
			Location:   fwHelper.StringPointerFromValue(item.Location),
			Conditions: expandCngwLlmParamRewritesV2ConfigConditions(ctx, item.Conditions, diags),
			Actions:    expandCngwLlmParamRewritesV2ConfigActions(ctx, item.Actions, diags),
		})
	}

	return rules
}

// expandCngwLlmParamRewritesV2ConfigConditions converts a list of condition
// objects into the SDK condition list.
func expandCngwLlmParamRewritesV2ConfigConditions(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWLLMParamRewriteCondition {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwLlmParamRewritesV2ConfigConditionModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	conditions := make([]*cngwv20230418.AIGWLLMParamRewriteCondition, 0, len(items))
	for _, item := range items {
		conditions = append(conditions, &cngwv20230418.AIGWLLMParamRewriteCondition{
			Location:  fwHelper.StringPointerFromValue(item.Location),
			Key:       fwHelper.StringPointerFromValue(item.Key),
			Operator:  fwHelper.StringPointerFromValue(item.Operator),
			ValueType: fwHelper.StringPointerFromValue(item.ValueType),
			Value:     fwHelper.StringPointerFromValue(item.Value),
		})
	}

	return conditions
}

// expandCngwLlmParamRewritesV2ConfigActions converts a list of action objects
// into the SDK action list.
func expandCngwLlmParamRewritesV2ConfigActions(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWLLMParamRewriteAction {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwLlmParamRewritesV2ConfigActionModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	actions := make([]*cngwv20230418.AIGWLLMParamRewriteAction, 0, len(items))
	for _, item := range items {
		actions = append(actions, &cngwv20230418.AIGWLLMParamRewriteAction{
			Operate: fwHelper.StringPointerFromValue(item.Operate),
			Key:     fwHelper.StringPointerFromValue(item.Key),
			Type:    fwHelper.StringPointerFromValue(item.Type),
			Value:   fwHelper.StringPointerFromValue(item.Value),
			NewKey:  fwHelper.StringPointerFromValue(item.NewKey),
			Legacy:  fwHelper.BoolPointerFromValue(item.Legacy),
		})
	}

	return actions
}

// mergeCngwLlmParamRewritesV2Config implements the apply-time plan-equality
// merge for the config object: unknown planned leaves adopt cloud values,
// null planned leaves stay null, and known planned leaves stay verbatim.
func mergeCngwLlmParamRewritesV2Config(ctx context.Context, cloud *cngwv20230418.AIGWLLMParamRewriteConfigV2, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwLlmParamRewritesV2ConfigAttrTypes()
	previous, ok := previousCngwLlmParamRewritesV2Config(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	if cloud == nil {
		cloud = &cngwv20230418.AIGWLLMParamRewriteConfigV2{}
	}

	merged := CngwLlmParamRewritesV2ConfigConfigModel{
		Schema:        mergeCngwLlmParamRewritesV2ConfigString(previous.Schema, cloud.Schema),
		Enabled:       mergeCngwLlmParamRewritesV2ConfigBool(previous.Enabled, cloud.Enabled),
		Legacy:        mergeCngwLlmParamRewritesV2ConfigBool(previous.Legacy, cloud.Legacy),
		RequestRules:  mergeCngwLlmParamRewritesV2ConfigRuleList(ctx, cloud.RequestRules, previous.RequestRules, diags),
		ResponseRules: mergeCngwLlmParamRewritesV2ConfigRuleList(ctx, cloud.ResponseRules, previous.ResponseRules, diags),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, merged)
	diags.Append(objectDiags...)

	return result
}

// refreshCngwLlmParamRewritesV2Config implements the Read-time refresh
// semantics: cloud truth wins, omitted values keep the previous value, and an
// imported null object is filled from the cloud.
func refreshCngwLlmParamRewritesV2Config(ctx context.Context, cloud *cngwv20230418.AIGWLLMParamRewriteConfigV2, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwLlmParamRewritesV2ConfigAttrTypes()
	previous, ok := previousCngwLlmParamRewritesV2Config(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	if cloud == nil {
		cloud = &cngwv20230418.AIGWLLMParamRewriteConfigV2{}
	}

	refreshed := CngwLlmParamRewritesV2ConfigConfigModel{
		Schema:        fwHelper.StringValueOrPrevEmptyAsNull(cloud.Schema, previous.Schema),
		Enabled:       fwHelper.BoolValueOrPrev(cloud.Enabled, previous.Enabled),
		Legacy:        fwHelper.BoolValueOrPrev(cloud.Legacy, previous.Legacy),
		RequestRules:  refreshCngwLlmParamRewritesV2ConfigRuleList(ctx, cloud.RequestRules, previous.RequestRules, diags),
		ResponseRules: refreshCngwLlmParamRewritesV2ConfigRuleList(ctx, cloud.ResponseRules, previous.ResponseRules, diags),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, refreshed)
	diags.Append(objectDiags...)

	return result
}

// previousCngwLlmParamRewritesV2Config decodes the previous config object. A
// null or unknown object yields all-null leaves.
func previousCngwLlmParamRewritesV2Config(ctx context.Context, prev types.Object, diags *diag.Diagnostics) (CngwLlmParamRewritesV2ConfigConfigModel, bool) {
	ruleType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigRuleAttrTypes()}

	if prev.IsNull() || prev.IsUnknown() {
		return CngwLlmParamRewritesV2ConfigConfigModel{
			Schema:        types.StringNull(),
			Enabled:       types.BoolNull(),
			Legacy:        types.BoolNull(),
			RequestRules:  types.ListNull(ruleType),
			ResponseRules: types.ListNull(ruleType),
		}, true
	}

	var previous CngwLlmParamRewritesV2ConfigConfigModel
	decodeDiags := prev.As(ctx, &previous, basetypes.ObjectAsOptions{})
	diags.Append(decodeDiags...)

	return previous, !decodeDiags.HasError()
}

// mergeCngwLlmParamRewritesV2ConfigString merges a nested optional string
// leaf for the apply path.
func mergeCngwLlmParamRewritesV2ConfigString(prev types.String, cloud *string) types.String {
	if prev.IsUnknown() {
		return fwHelper.StringValueOrPrevEmptyAsNull(cloud, types.StringNull())
	}
	if prev.IsNull() {
		return types.StringNull()
	}

	return prev
}

// mergeCngwLlmParamRewritesV2ConfigBool merges a nested optional bool leaf
// for the apply path.
func mergeCngwLlmParamRewritesV2ConfigBool(prev types.Bool, cloud *bool) types.Bool {
	if prev.IsUnknown() {
		return fwHelper.BoolValueOrNull(cloud)
	}
	if prev.IsNull() {
		return types.BoolNull()
	}

	return prev
}

// mergeCngwLlmParamRewritesV2ConfigRuleList merges a rule list for the apply
// path.
func mergeCngwLlmParamRewritesV2ConfigRuleList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteRuleV2, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigRuleAttrTypes()}

	if prev.IsUnknown() {
		return flattenCngwLlmParamRewritesV2ConfigRulesFromCloud(ctx, cloud, diags)
	}
	if prev.IsNull() {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigRuleModel
	diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
	if diags.HasError() {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(prevItems))
	for i, prevItem := range prevItems {
		var cloudItem *cngwv20230418.AIGWLLMParamRewriteRuleV2
		if i < len(cloud) {
			cloudItem = cloud[i]
		}
		values = append(values, mergeCngwLlmParamRewritesV2ConfigRule(ctx, cloudItem, prevItem, diags))
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// mergeCngwLlmParamRewritesV2ConfigRule merges one rule object for the apply
// path.
func mergeCngwLlmParamRewritesV2ConfigRule(ctx context.Context, cloud *cngwv20230418.AIGWLLMParamRewriteRuleV2, prev CngwLlmParamRewritesV2ConfigRuleModel, diags *diag.Diagnostics) attr.Value {
	if cloud == nil {
		cloud = &cngwv20230418.AIGWLLMParamRewriteRuleV2{}
	}

	merged := CngwLlmParamRewritesV2ConfigRuleModel{
		Id:         mergeCngwLlmParamRewritesV2ConfigString(prev.Id, cloud.Id),
		Location:   mergeCngwLlmParamRewritesV2ConfigString(prev.Location, cloud.Location),
		Conditions: mergeCngwLlmParamRewritesV2ConfigConditionList(ctx, cloud.Conditions, prev.Conditions, diags),
		Actions:    mergeCngwLlmParamRewritesV2ConfigActionList(ctx, cloud.Actions, prev.Actions, diags),
	}

	object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigRuleAttrTypes(), merged)
	diags.Append(objectDiags...)

	return object
}

// mergeCngwLlmParamRewritesV2ConfigConditionList merges a condition list for
// the apply path.
func mergeCngwLlmParamRewritesV2ConfigConditionList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteCondition, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigConditionAttrTypes()}

	if prev.IsUnknown() {
		return flattenCngwLlmParamRewritesV2ConfigConditionsFromCloud(ctx, cloud, diags)
	}
	if prev.IsNull() {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigConditionModel
	diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
	if diags.HasError() {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(prevItems))
	for i, prevItem := range prevItems {
		var cloudItem *cngwv20230418.AIGWLLMParamRewriteCondition
		if i < len(cloud) {
			cloudItem = cloud[i]
		}
		if cloudItem == nil {
			cloudItem = &cngwv20230418.AIGWLLMParamRewriteCondition{}
		}
		merged := CngwLlmParamRewritesV2ConfigConditionModel{
			Location:  mergeCngwLlmParamRewritesV2ConfigString(prevItem.Location, cloudItem.Location),
			Key:       mergeCngwLlmParamRewritesV2ConfigString(prevItem.Key, cloudItem.Key),
			Operator:  mergeCngwLlmParamRewritesV2ConfigString(prevItem.Operator, cloudItem.Operator),
			ValueType: mergeCngwLlmParamRewritesV2ConfigString(prevItem.ValueType, cloudItem.ValueType),
			Value:     mergeCngwLlmParamRewritesV2ConfigString(prevItem.Value, cloudItem.Value),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigConditionAttrTypes(), merged)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// mergeCngwLlmParamRewritesV2ConfigActionList merges an action list for the
// apply path.
func mergeCngwLlmParamRewritesV2ConfigActionList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteAction, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigActionAttrTypes()}

	if prev.IsUnknown() {
		return flattenCngwLlmParamRewritesV2ConfigActionsFromCloud(ctx, cloud, diags)
	}
	if prev.IsNull() {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigActionModel
	diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
	if diags.HasError() {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(prevItems))
	for i, prevItem := range prevItems {
		var cloudItem *cngwv20230418.AIGWLLMParamRewriteAction
		if i < len(cloud) {
			cloudItem = cloud[i]
		}
		if cloudItem == nil {
			cloudItem = &cngwv20230418.AIGWLLMParamRewriteAction{}
		}
		merged := CngwLlmParamRewritesV2ConfigActionModel{
			Operate: mergeCngwLlmParamRewritesV2ConfigString(prevItem.Operate, cloudItem.Operate),
			Key:     mergeCngwLlmParamRewritesV2ConfigString(prevItem.Key, cloudItem.Key),
			Type:    mergeCngwLlmParamRewritesV2ConfigString(prevItem.Type, cloudItem.Type),
			Value:   mergeCngwLlmParamRewritesV2ConfigString(prevItem.Value, cloudItem.Value),
			NewKey:  mergeCngwLlmParamRewritesV2ConfigString(prevItem.NewKey, cloudItem.NewKey),
			Legacy:  mergeCngwLlmParamRewritesV2ConfigBool(prevItem.Legacy, cloudItem.Legacy),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigActionAttrTypes(), merged)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// refreshCngwLlmParamRewritesV2ConfigRuleList refreshes a rule list from the
// cloud.
func refreshCngwLlmParamRewritesV2ConfigRuleList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteRuleV2, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigRuleAttrTypes()}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if cloud == nil {
		if prevUnset {
			return types.ListNull(elemType)
		}
		return prev
	}
	if len(cloud) == 0 && prevUnset {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigRuleModel
	if !prevUnset {
		diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
		if diags.HasError() {
			return types.ListNull(elemType)
		}
	}

	values := make([]attr.Value, 0, len(cloud))
	for i, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		prevItem := emptyCngwLlmParamRewritesV2ConfigRuleModel()
		if i < len(prevItems) {
			prevItem = prevItems[i]
		}
		values = append(values, refreshCngwLlmParamRewritesV2ConfigRule(ctx, cloudItem, prevItem, diags))
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// emptyCngwLlmParamRewritesV2ConfigRuleModel returns an all-null rule model.
func emptyCngwLlmParamRewritesV2ConfigRuleModel() CngwLlmParamRewritesV2ConfigRuleModel {
	return CngwLlmParamRewritesV2ConfigRuleModel{
		Id:       types.StringNull(),
		Location: types.StringNull(),
		Conditions: types.ListNull(types.ObjectType{
			AttrTypes: CngwLlmParamRewritesV2ConfigConditionAttrTypes(),
		}),
		Actions: types.ListNull(types.ObjectType{
			AttrTypes: CngwLlmParamRewritesV2ConfigActionAttrTypes(),
		}),
	}
}

// refreshCngwLlmParamRewritesV2ConfigRule refreshes one rule object from the
// cloud.
func refreshCngwLlmParamRewritesV2ConfigRule(ctx context.Context, cloud *cngwv20230418.AIGWLLMParamRewriteRuleV2, prev CngwLlmParamRewritesV2ConfigRuleModel, diags *diag.Diagnostics) attr.Value {
	if cloud == nil {
		cloud = &cngwv20230418.AIGWLLMParamRewriteRuleV2{}
	}

	refreshed := CngwLlmParamRewritesV2ConfigRuleModel{
		Id:         fwHelper.StringValueOrPrevEmptyAsNull(cloud.Id, prev.Id),
		Location:   fwHelper.StringValueOrPrevEmptyAsNull(cloud.Location, prev.Location),
		Conditions: refreshCngwLlmParamRewritesV2ConfigConditionList(ctx, cloud.Conditions, prev.Conditions, diags),
		Actions:    refreshCngwLlmParamRewritesV2ConfigActionList(ctx, cloud.Actions, prev.Actions, diags),
	}

	object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigRuleAttrTypes(), refreshed)
	diags.Append(objectDiags...)

	return object
}

// refreshCngwLlmParamRewritesV2ConfigConditionList refreshes a condition list
// from the cloud.
func refreshCngwLlmParamRewritesV2ConfigConditionList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteCondition, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigConditionAttrTypes()}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if cloud == nil {
		if prevUnset {
			return types.ListNull(elemType)
		}
		return prev
	}
	if len(cloud) == 0 && prevUnset {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigConditionModel
	if !prevUnset {
		diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
		if diags.HasError() {
			return types.ListNull(elemType)
		}
	}

	values := make([]attr.Value, 0, len(cloud))
	for i, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		prevItem := emptyCngwLlmParamRewritesV2ConfigConditionModel()
		if i < len(prevItems) {
			prevItem = prevItems[i]
		}
		refreshed := CngwLlmParamRewritesV2ConfigConditionModel{
			Location:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Location, prevItem.Location),
			Key:       fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Key, prevItem.Key),
			Operator:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Operator, prevItem.Operator),
			ValueType: fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.ValueType, prevItem.ValueType),
			Value:     fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Value, prevItem.Value),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigConditionAttrTypes(), refreshed)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// emptyCngwLlmParamRewritesV2ConfigConditionModel returns an all-null
// condition model.
func emptyCngwLlmParamRewritesV2ConfigConditionModel() CngwLlmParamRewritesV2ConfigConditionModel {
	return CngwLlmParamRewritesV2ConfigConditionModel{
		Location:  types.StringNull(),
		Key:       types.StringNull(),
		Operator:  types.StringNull(),
		ValueType: types.StringNull(),
		Value:     types.StringNull(),
	}
}

// refreshCngwLlmParamRewritesV2ConfigActionList refreshes an action list from
// the cloud.
func refreshCngwLlmParamRewritesV2ConfigActionList(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteAction, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigActionAttrTypes()}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if cloud == nil {
		if prevUnset {
			return types.ListNull(elemType)
		}
		return prev
	}
	if len(cloud) == 0 && prevUnset {
		return types.ListNull(elemType)
	}

	var prevItems []CngwLlmParamRewritesV2ConfigActionModel
	if !prevUnset {
		diags.Append(prev.ElementsAs(ctx, &prevItems, false)...)
		if diags.HasError() {
			return types.ListNull(elemType)
		}
	}

	values := make([]attr.Value, 0, len(cloud))
	for i, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		prevItem := CngwLlmParamRewritesV2ConfigActionModel{
			Operate: types.StringNull(),
			Key:     types.StringNull(),
			Type:    types.StringNull(),
			Value:   types.StringNull(),
			NewKey:  types.StringNull(),
			Legacy:  types.BoolNull(),
		}
		if i < len(prevItems) {
			prevItem = prevItems[i]
		}
		refreshed := CngwLlmParamRewritesV2ConfigActionModel{
			Operate: fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Operate, prevItem.Operate),
			Key:     fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Key, prevItem.Key),
			Type:    fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Type, prevItem.Type),
			Value:   fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Value, prevItem.Value),
			NewKey:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.NewKey, prevItem.NewKey),
			Legacy:  fwHelper.BoolValueOrPrev(cloudItem.Legacy, prevItem.Legacy),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigActionAttrTypes(), refreshed)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// flattenCngwLlmParamRewritesV2ConfigRulesFromCloud converts a rule list from
// the cloud into a fully-known list (used when the planned leaf is unknown).
func flattenCngwLlmParamRewritesV2ConfigRulesFromCloud(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteRuleV2, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigRuleAttrTypes()}
	if len(cloud) == 0 {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(cloud))
	for _, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		rule := CngwLlmParamRewritesV2ConfigRuleModel{
			Id:         fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Id, types.StringNull()),
			Location:   fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Location, types.StringNull()),
			Conditions: flattenCngwLlmParamRewritesV2ConfigConditionsFromCloud(ctx, cloudItem.Conditions, diags),
			Actions:    flattenCngwLlmParamRewritesV2ConfigActionsFromCloud(ctx, cloudItem.Actions, diags),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigRuleAttrTypes(), rule)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// flattenCngwLlmParamRewritesV2ConfigConditionsFromCloud converts a condition
// list from the cloud into a fully-known list.
func flattenCngwLlmParamRewritesV2ConfigConditionsFromCloud(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteCondition, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigConditionAttrTypes()}
	if len(cloud) == 0 {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(cloud))
	for _, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		condition := CngwLlmParamRewritesV2ConfigConditionModel{
			Location:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Location, types.StringNull()),
			Key:       fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Key, types.StringNull()),
			Operator:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Operator, types.StringNull()),
			ValueType: fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.ValueType, types.StringNull()),
			Value:     fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Value, types.StringNull()),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigConditionAttrTypes(), condition)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}

// flattenCngwLlmParamRewritesV2ConfigActionsFromCloud converts an action list
// from the cloud into a fully-known list.
func flattenCngwLlmParamRewritesV2ConfigActionsFromCloud(ctx context.Context, cloud []*cngwv20230418.AIGWLLMParamRewriteAction, diags *diag.Diagnostics) types.List {
	elemType := types.ObjectType{AttrTypes: CngwLlmParamRewritesV2ConfigActionAttrTypes()}
	if len(cloud) == 0 {
		return types.ListNull(elemType)
	}

	values := make([]attr.Value, 0, len(cloud))
	for _, cloudItem := range cloud {
		if cloudItem == nil {
			continue
		}
		action := CngwLlmParamRewritesV2ConfigActionModel{
			Operate: fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Operate, types.StringNull()),
			Key:     fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Key, types.StringNull()),
			Type:    fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Type, types.StringNull()),
			Value:   fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.Value, types.StringNull()),
			NewKey:  fwHelper.StringValueOrPrevEmptyAsNull(cloudItem.NewKey, types.StringNull()),
			Legacy:  fwHelper.BoolValueOrNull(cloudItem.Legacy),
		}
		object, objectDiags := types.ObjectValueFrom(ctx, CngwLlmParamRewritesV2ConfigActionAttrTypes(), action)
		diags.Append(objectDiags...)
		values = append(values, object)
	}

	list, listDiags := types.ListValue(elemType, values)
	diags.Append(listDiags...)

	return list
}
