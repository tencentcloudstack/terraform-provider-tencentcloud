package config

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	configv20220802 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/config/v20220802"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &ConfigAggregateConfigRulesDataSource{}

// NewConfigAggregateConfigRulesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewConfigAggregateConfigRulesDataSource() datasource.DataSource {
	return &ConfigAggregateConfigRulesDataSource{}
}

// ConfigAggregateConfigRulesDataSource implements datasource.DataSource for
// tencentcloud_config_aggregate_config_rules.
type ConfigAggregateConfigRulesDataSource struct {
	fw.DataSourceWithConfigure
}

// ConfigAggregateConfigRulesDataSourceModel maps the schema attributes.
type ConfigAggregateConfigRulesDataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	AccountGroupId   types.String `tfsdk:"account_group_id"`
	OrderType        types.String `tfsdk:"order_type"`
	RiskLevel        types.List   `tfsdk:"risk_level"`
	State            types.String `tfsdk:"state"`
	ComplianceResult types.List   `tfsdk:"compliance_result"`
	RuleName         types.String `tfsdk:"rule_name"`
	RuleOwnerId      types.Int64  `tfsdk:"rule_owner_id"`
	Items            types.List   `tfsdk:"items"`
}

// ConfigAggregateConfigRulesItemModel is the element type of items.
type ConfigAggregateConfigRulesItemModel struct {
	Identifier              types.String `tfsdk:"identifier"`
	RuleName                types.String `tfsdk:"rule_name"`
	InputParameter          types.List   `tfsdk:"input_parameter"`
	SourceCondition         types.List   `tfsdk:"source_condition"`
	ResourceType            types.List   `tfsdk:"resource_type"`
	Labels                  types.List   `tfsdk:"labels"`
	RiskLevel               types.Int64  `tfsdk:"risk_level"`
	ServiceFunction         types.String `tfsdk:"service_function"`
	CreateTime              types.String `tfsdk:"create_time"`
	Description             types.String `tfsdk:"description"`
	Status                  types.String `tfsdk:"status"`
	ComplianceResult        types.String `tfsdk:"compliance_result"`
	Annotation              types.Object `tfsdk:"annotation"`
	ConfigRuleInvokedTime   types.String `tfsdk:"config_rule_invoked_time"`
	ConfigRuleId            types.String `tfsdk:"config_rule_id"`
	IdentifierType          types.String `tfsdk:"identifier_type"`
	CompliancePackId        types.String `tfsdk:"compliance_pack_id"`
	TriggerType             types.List   `tfsdk:"trigger_type"`
	ManageInputParameter    types.List   `tfsdk:"manage_input_parameter"`
	CompliancePackName      types.String `tfsdk:"compliance_pack_name"`
	RegionsScope            types.List   `tfsdk:"regions_scope"`
	TagsScope               types.List   `tfsdk:"tags_scope"`
	ExcludeResourceIdsScope types.List   `tfsdk:"exclude_resource_ids_scope"`
	AccountGroupId          types.String `tfsdk:"account_group_id"`
	AccountGroupName        types.String `tfsdk:"account_group_name"`
	RuleOwnerId             types.Int64  `tfsdk:"rule_owner_id"`
	ManageTriggerType       types.List   `tfsdk:"manage_trigger_type"`
}

// ConfigAggregateConfigRulesInputParameterModel is the element type of
// input_parameter.
type ConfigAggregateConfigRulesInputParameterModel struct {
	ParameterKey types.String `tfsdk:"parameter_key"`
	Type         types.String `tfsdk:"type"`
	Value        types.String `tfsdk:"value"`
}

// ConfigAggregateConfigRulesSourceConditionModel is the element type of
// source_condition.
type ConfigAggregateConfigRulesSourceConditionModel struct {
	EmptyAs      types.String `tfsdk:"empty_as"`
	SelectPath   types.String `tfsdk:"select_path"`
	Operator     types.String `tfsdk:"operator"`
	Required     types.Bool   `tfsdk:"required"`
	DesiredValue types.String `tfsdk:"desired_value"`
}

// ConfigAggregateConfigRulesAnnotationModel maps the annotation object.
type ConfigAggregateConfigRulesAnnotationModel struct {
	Configuration types.String `tfsdk:"configuration"`
	DesiredValue  types.String `tfsdk:"desired_value"`
	Operator      types.String `tfsdk:"operator"`
	Property      types.String `tfsdk:"property"`
}

// ConfigAggregateConfigRulesTriggerTypeModel is the element type of
// trigger_type.
type ConfigAggregateConfigRulesTriggerTypeModel struct {
	MessageType               types.String `tfsdk:"message_type"`
	MaximumExecutionFrequency types.String `tfsdk:"maximum_execution_frequency"`
}

// ConfigAggregateConfigRulesManageInputParameterModel is the element type of
// manage_input_parameter.
type ConfigAggregateConfigRulesManageInputParameterModel struct {
	ValueType    types.String `tfsdk:"value_type"`
	ParameterKey types.String `tfsdk:"parameter_key"`
	Type         types.String `tfsdk:"type"`
	DefaultValue types.String `tfsdk:"default_value"`
	Description  types.String `tfsdk:"description"`
}

// ConfigAggregateConfigRulesTagsScopeModel is the element type of tags_scope.
type ConfigAggregateConfigRulesTagsScopeModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// ConfigAggregateConfigRulesItemAttrTypes is the object type of the items
// elements.
var ConfigAggregateConfigRulesItemAttrTypes = map[string]attr.Type{
	"identifier":                 types.StringType,
	"rule_name":                  types.StringType,
	"input_parameter":            types.ListType{ElemType: types.ObjectType{AttrTypes: configAggregateConfigRulesInputParameterAttrTypes}},
	"source_condition":           types.ListType{ElemType: types.ObjectType{AttrTypes: configAggregateConfigRulesSourceConditionAttrTypes}},
	"resource_type":              types.ListType{ElemType: types.StringType},
	"labels":                     types.ListType{ElemType: types.StringType},
	"risk_level":                 types.Int64Type,
	"service_function":           types.StringType,
	"create_time":                types.StringType,
	"description":                types.StringType,
	"status":                     types.StringType,
	"compliance_result":          types.StringType,
	"annotation":                 types.ObjectType{AttrTypes: configAggregateConfigRulesAnnotationAttrTypes},
	"config_rule_invoked_time":   types.StringType,
	"config_rule_id":             types.StringType,
	"identifier_type":            types.StringType,
	"compliance_pack_id":         types.StringType,
	"trigger_type":               types.ListType{ElemType: types.ObjectType{AttrTypes: configAggregateConfigRulesTriggerTypeAttrTypes}},
	"manage_input_parameter":     types.ListType{ElemType: types.ObjectType{AttrTypes: configAggregateConfigRulesManageInputParameterAttrTypes}},
	"compliance_pack_name":       types.StringType,
	"regions_scope":              types.ListType{ElemType: types.StringType},
	"tags_scope":                 types.ListType{ElemType: types.ObjectType{AttrTypes: configAggregateConfigRulesTagsScopeAttrTypes}},
	"exclude_resource_ids_scope": types.ListType{ElemType: types.StringType},
	"account_group_id":           types.StringType,
	"account_group_name":         types.StringType,
	"rule_owner_id":              types.Int64Type,
	"manage_trigger_type":        types.ListType{ElemType: types.StringType},
}

var configAggregateConfigRulesInputParameterAttrTypes = map[string]attr.Type{
	"parameter_key": types.StringType,
	"type":          types.StringType,
	"value":         types.StringType,
}

var configAggregateConfigRulesSourceConditionAttrTypes = map[string]attr.Type{
	"empty_as":      types.StringType,
	"select_path":   types.StringType,
	"operator":      types.StringType,
	"required":      types.BoolType,
	"desired_value": types.StringType,
}

var configAggregateConfigRulesAnnotationAttrTypes = map[string]attr.Type{
	"configuration": types.StringType,
	"desired_value": types.StringType,
	"operator":      types.StringType,
	"property":      types.StringType,
}

var configAggregateConfigRulesTriggerTypeAttrTypes = map[string]attr.Type{
	"message_type":                types.StringType,
	"maximum_execution_frequency": types.StringType,
}

var configAggregateConfigRulesManageInputParameterAttrTypes = map[string]attr.Type{
	"value_type":    types.StringType,
	"parameter_key": types.StringType,
	"type":          types.StringType,
	"default_value": types.StringType,
	"description":   types.StringType,
}

var configAggregateConfigRulesTagsScopeAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

var configAggregateConfigRulesInputParameterAttributes = map[string]schema.Attribute{
	"parameter_key": schema.StringAttribute{
		Computed:    true,
		Description: "Parameter name.",
	},
	"type": schema.StringAttribute{
		Computed:    true,
		Description: "Parameter type. Required type: Require, optional type: Optional.",
	},
	"value": schema.StringAttribute{
		Computed:    true,
		Description: "Parameter value.",
	},
}

var configAggregateConfigRulesSourceConditionAttributes = map[string]schema.Attribute{
	"empty_as": schema.StringAttribute{
		Computed:    true,
		Description: "Compliance status when the condition is empty. Valid values: COMPLIANT, NON_COMPLIANT, and NOT_APPLICABLE.",
	},
	"select_path": schema.StringAttribute{
		Computed:    true,
		Description: "Configuration path.",
	},
	"operator": schema.StringAttribute{
		Computed:    true,
		Description: "Operator.",
	},
	"required": schema.BoolAttribute{
		Computed:    true,
		Description: "Whether it is mandatory.",
	},
	"desired_value": schema.StringAttribute{
		Computed:    true,
		Description: "Expected value.",
	},
}

var configAggregateConfigRulesAnnotationAttributes = map[string]schema.Attribute{
	"configuration": schema.StringAttribute{
		Computed:    true,
		Description: "Current actual resource configuration. A length of 0 to 256 characters indicates non-compliant resource configuration.",
	},
	"desired_value": schema.StringAttribute{
		Computed:    true,
		Description: "Expected resource configuration. A length of 0 to 256 characters indicates compliant resource configuration.",
	},
	"operator": schema.StringAttribute{
		Computed:    true,
		Description: "Comparison operator between current and desired configuration of the resource. Length is 0-16 characters. This field may be empty when custom rule reporting evaluation result.",
	},
	"property": schema.StringAttribute{
		Computed:    true,
		Description: "JSON path of current configuration in resource attribute structure. Length is 0-256 characters. This field may be empty when custom rule reporting evaluation result.",
	},
}

var configAggregateConfigRulesTriggerTypeAttributes = map[string]schema.Attribute{
	"message_type": schema.StringAttribute{
		Computed:    true,
		Description: "Trigger Type.",
	},
	"maximum_execution_frequency": schema.StringAttribute{
		Computed:    true,
		Description: "Triggering time period.",
	},
}

var configAggregateConfigRulesManageInputParameterAttributes = map[string]schema.Attribute{
	"value_type": schema.StringAttribute{
		Computed:    true,
		Description: "Value type. Valid values: Integer and String.",
	},
	"parameter_key": schema.StringAttribute{
		Computed:    true,
		Description: "Parameter key.",
	},
	"type": schema.StringAttribute{
		Computed:    true,
		Description: "Parameter type. Valid values: Require (required) and Optional (optional).",
	},
	"default_value": schema.StringAttribute{
		Computed:    true,
		Description: "Default value.",
	},
	"description": schema.StringAttribute{
		Computed:    true,
		Description: "Description.",
	},
}

var configAggregateConfigRulesTagsScopeAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Computed:    true,
		Description: "Tag key.",
	},
	"tag_value": schema.StringAttribute{
		Computed:    true,
		Description: "Tag value.",
	},
}

func (d *ConfigAggregateConfigRulesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_config_aggregate_config_rules"
}

func (d *ConfigAggregateConfigRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of Config aggregate config rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"account_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Account group ID.",
			},
			"order_type": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting type. Valid values: desc (descending) and asc (ascending).",
			},
			"risk_level": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Risk level. Valid values: 1: high-risk 2: medium-risk 3: low risk.",
			},
			"state": schema.StringAttribute{
				Optional:    true,
				Description: "Rule status.",
			},
			"compliance_result": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Evaluation results.",
			},
			"rule_name": schema.StringAttribute{
				Optional:    true,
				Description: "Rule name.",
			},
			"rule_owner_id": schema.Int64Attribute{
				Optional:    true,
				Description: "ID of the account to which the rule belongs.",
			},
			// ---- Query outputs: Computed ----
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"identifier": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID.",
						},
						"rule_name": schema.StringAttribute{
							Computed:    true,
							Description: "Rule Name.",
						},
						"input_parameter": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Rule parameters.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRulesInputParameterAttributes,
							},
						},
						"source_condition": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Rule trigger condition.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRulesSourceConditionAttributes,
							},
						},
						"resource_type": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Resource types supported by the rule. The rule applies only to resources of the specified resource types.",
						},
						"labels": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Rule tags.",
						},
						"risk_level": schema.Int64Attribute{
							Computed:    true,
							Description: "Rule risk level. 1: Low risk 2: Medium-risk 3: High-risk.",
						},
						"service_function": schema.StringAttribute{
							Computed:    true,
							Description: "Function corresponding to the rule.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time. Format: YYYY-MM-DD h:i:s.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Rule description.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "ACTIVE: enable NO_ACTIVE: Disabled.",
						},
						"compliance_result": schema.StringAttribute{
							Computed:    true,
							Description: "Compliant: 'COMPLIANT' Non-compliance: 'NON_COMPLIANT' Unable to apply rule: 'NOT_APPLICABLE'.",
						},
						"annotation": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "[\"\",\"\"].",
							Attributes:  configAggregateConfigRulesAnnotationAttributes,
						},
						"config_rule_invoked_time": schema.StringAttribute{
							Computed:    true,
							Description: "Rule evaluation time Format: YYYY-MM-DD h:i:s.",
						},
						"config_rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID.",
						},
						"identifier_type": schema.StringAttribute{
							Computed:    true,
							Description: "CUSTOMIZE: custom rule SYSTEM: managed rule.",
						},
						"compliance_pack_id": schema.StringAttribute{
							Computed:    true,
							Description: "Compliance package ID.",
						},
						"trigger_type": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Trigger Type ScheduledNotification: periodic trigger. ConfigurationItemChangeNotification: Triggered by a change.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRulesTriggerTypeAttributes,
							},
						},
						"manage_input_parameter": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Parameter details.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRulesManageInputParameterAttributes,
							},
						},
						"compliance_pack_name": schema.StringAttribute{
							Computed:    true,
							Description: "Compliance package name.",
						},
						"regions_scope": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Associated regions.",
						},
						"tags_scope": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Associated tag.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRulesTagsScopeAttributes,
							},
						},
						"exclude_resource_ids_scope": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "The rule is invalid for the specified resource ID, meaning that evaluation will not be performed on this resource.",
						},
						"account_group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Account group ID.",
						},
						"account_group_name": schema.StringAttribute{
							Computed:    true,
							Description: "Account group name.",
						},
						"rule_owner_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Rule owner user ID.",
						},
						"manage_trigger_type": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Trigger methods supported by preset rules. ScheduledNotification: periodic trigger ConfigurationItemChangeNotification: Triggered by a change.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *ConfigAggregateConfigRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ConfigAggregateConfigRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listAggregateConfigRulesRequest := configv20220802.NewListAggregateConfigRulesRequest()
	listAggregateConfigRulesRequest.AccountGroupId = fwHelper.StringPointerFromValue(config.AccountGroupId)
	listAggregateConfigRulesRequest.OrderType = fwHelper.StringPointerFromValue(config.OrderType)
	listAggregateConfigRulesRequest.State = fwHelper.StringPointerFromValue(config.State)
	listAggregateConfigRulesRequest.RuleName = fwHelper.StringPointerFromValue(config.RuleName)
	listAggregateConfigRulesRequest.RuleOwnerId = fwHelper.Uint64PointerFromValue(config.RuleOwnerId)
	listAggregateConfigRulesRequest.RiskLevel = fwHelper.PointersFromList[uint64](ctx, config.RiskLevel, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	listAggregateConfigRulesRequest.ComplianceResult = fwHelper.PointersFromList[string](ctx, config.ComplianceResult, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewConfigService(d.Client())

	rules, err := service.DescribeAggregateConfigRules(ctx, listAggregateConfigRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Config aggregate config rules",
			fmt.Sprintf("ListAggregateConfigRules failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]ConfigAggregateConfigRulesItemModel, 0, len(rules))
	var diags diag.Diagnostics
	for _, rule := range rules {
		if rule == nil {
			continue
		}

		itemModel, itemDiags := flattenConfigAggregateConfigRulesItem(ctx, rule)
		diags.Append(itemDiags...)
		if diags.HasError() {
			break
		}

		items = append(items, itemModel)
	}
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: ConfigAggregateConfigRulesItemAttrTypes}, items)
	resp.Diagnostics.Append(listDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Items = list

	// The state id is a random token.
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenConfigAggregateConfigRulesItem converts one SDK aggregate config rule
// into its schema model.
func flattenConfigAggregateConfigRulesItem(ctx context.Context, rule *configv20220802.ConfigRule) (ConfigAggregateConfigRulesItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	inputParameters := make([]ConfigAggregateConfigRulesInputParameterModel, 0, len(rule.InputParameter))
	for _, p := range rule.InputParameter {
		if p == nil {
			continue
		}
		inputParameters = append(inputParameters, ConfigAggregateConfigRulesInputParameterModel{
			ParameterKey: types.StringPointerValue(p.ParameterKey),
			Type:         types.StringPointerValue(p.Type),
			Value:        types.StringPointerValue(p.Value),
		})
	}
	inputParameterList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: configAggregateConfigRulesInputParameterAttrTypes}, inputParameters)
	diags.Append(d...)

	sourceConditions := make([]ConfigAggregateConfigRulesSourceConditionModel, 0, len(rule.SourceCondition))
	for _, c := range rule.SourceCondition {
		if c == nil {
			continue
		}
		sourceConditions = append(sourceConditions, ConfigAggregateConfigRulesSourceConditionModel{
			EmptyAs:      types.StringPointerValue(c.EmptyAs),
			SelectPath:   types.StringPointerValue(c.SelectPath),
			Operator:     types.StringPointerValue(c.Operator),
			Required:     types.BoolPointerValue(c.Required),
			DesiredValue: types.StringPointerValue(c.DesiredValue),
		})
	}
	sourceConditionList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: configAggregateConfigRulesSourceConditionAttrTypes}, sourceConditions)
	diags.Append(d...)

	annotation := types.ObjectNull(configAggregateConfigRulesAnnotationAttrTypes)
	if rule.Annotation != nil {
		annotationModel := ConfigAggregateConfigRulesAnnotationModel{
			Configuration: types.StringPointerValue(rule.Annotation.Configuration),
			DesiredValue:  types.StringPointerValue(rule.Annotation.DesiredValue),
			Operator:      types.StringPointerValue(rule.Annotation.Operator),
			Property:      types.StringPointerValue(rule.Annotation.Property),
		}
		obj, od := types.ObjectValueFrom(ctx, configAggregateConfigRulesAnnotationAttrTypes, annotationModel)
		diags.Append(od...)
		annotation = obj
	}

	triggerTypes := make([]ConfigAggregateConfigRulesTriggerTypeModel, 0, len(rule.TriggerType))
	for _, t := range rule.TriggerType {
		if t == nil {
			continue
		}
		triggerTypes = append(triggerTypes, ConfigAggregateConfigRulesTriggerTypeModel{
			MessageType:               types.StringPointerValue(t.MessageType),
			MaximumExecutionFrequency: types.StringPointerValue(t.MaximumExecutionFrequency),
		})
	}
	triggerTypeList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: configAggregateConfigRulesTriggerTypeAttrTypes}, triggerTypes)
	diags.Append(d...)

	manageInputParameters := make([]ConfigAggregateConfigRulesManageInputParameterModel, 0, len(rule.ManageInputParameter))
	for _, p := range rule.ManageInputParameter {
		if p == nil {
			continue
		}
		manageInputParameters = append(manageInputParameters, ConfigAggregateConfigRulesManageInputParameterModel{
			ValueType:    types.StringPointerValue(p.ValueType),
			ParameterKey: types.StringPointerValue(p.ParameterKey),
			Type:         types.StringPointerValue(p.Type),
			DefaultValue: types.StringPointerValue(p.DefaultValue),
			Description:  types.StringPointerValue(p.Description),
		})
	}
	manageInputParameterList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: configAggregateConfigRulesManageInputParameterAttrTypes}, manageInputParameters)
	diags.Append(d...)

	tagsScopes := make([]ConfigAggregateConfigRulesTagsScopeModel, 0, len(rule.TagsScope))
	for _, t := range rule.TagsScope {
		if t == nil {
			continue
		}
		tagsScopes = append(tagsScopes, ConfigAggregateConfigRulesTagsScopeModel{
			TagKey:   types.StringPointerValue(t.TagKey),
			TagValue: types.StringPointerValue(t.TagValue),
		})
	}
	tagsScopeList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: configAggregateConfigRulesTagsScopeAttrTypes}, tagsScopes)
	diags.Append(d...)

	resourceTypeList := fwHelper.ListFromPointers[string](ctx, types.StringType, rule.ResourceType, &diags)
	labelsList := fwHelper.ListFromPointers[string](ctx, types.StringType, rule.Labels, &diags)
	regionsScopeList := fwHelper.ListFromPointers[string](ctx, types.StringType, rule.RegionsScope, &diags)
	excludeResourceIdsScopeList := fwHelper.ListFromPointers[string](ctx, types.StringType, rule.ExcludeResourceIdsScope, &diags)
	manageTriggerTypeList := fwHelper.ListFromPointers[string](ctx, types.StringType, rule.ManageTriggerType, &diags)

	model := ConfigAggregateConfigRulesItemModel{
		Identifier:              types.StringPointerValue(rule.Identifier),
		RuleName:                types.StringPointerValue(rule.RuleName),
		InputParameter:          inputParameterList,
		SourceCondition:         sourceConditionList,
		ResourceType:            resourceTypeList,
		Labels:                  labelsList,
		RiskLevel:               fwHelper.Int64ValueOrNull(rule.RiskLevel),
		ServiceFunction:         types.StringPointerValue(rule.ServiceFunction),
		CreateTime:              types.StringPointerValue(rule.CreateTime),
		Description:             types.StringPointerValue(rule.Description),
		Status:                  types.StringPointerValue(rule.Status),
		ComplianceResult:        types.StringPointerValue(rule.ComplianceResult),
		Annotation:              annotation,
		ConfigRuleInvokedTime:   types.StringPointerValue(rule.ConfigRuleInvokedTime),
		ConfigRuleId:            types.StringPointerValue(rule.ConfigRuleId),
		IdentifierType:          types.StringPointerValue(rule.IdentifierType),
		CompliancePackId:        types.StringPointerValue(rule.CompliancePackId),
		TriggerType:             triggerTypeList,
		ManageInputParameter:    manageInputParameterList,
		CompliancePackName:      types.StringPointerValue(rule.CompliancePackName),
		RegionsScope:            regionsScopeList,
		TagsScope:               tagsScopeList,
		ExcludeResourceIdsScope: excludeResourceIdsScopeList,
		AccountGroupId:          types.StringPointerValue(rule.AccountGroupId),
		AccountGroupName:        types.StringPointerValue(rule.AccountGroupName),
		RuleOwnerId:             fwHelper.Int64ValueFromUint(rule.RuleOwnerId),
		ManageTriggerType:       manageTriggerTypeList,
	}

	return model, diags
}
