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

var _ datasource.DataSourceWithConfigure = &ConfigAggregateConfigRuleEvaluationResultsDataSource{}

// NewConfigAggregateConfigRuleEvaluationResultsDataSource is the factory
// referenced by tencentcloud/framework/registry.go to register this data source.
func NewConfigAggregateConfigRuleEvaluationResultsDataSource() datasource.DataSource {
	return &ConfigAggregateConfigRuleEvaluationResultsDataSource{}
}

// ConfigAggregateConfigRuleEvaluationResultsDataSource implements
// datasource.DataSource for the
// tencentcloud_config_aggregate_config_rule_evaluation_results data source.
type ConfigAggregateConfigRuleEvaluationResultsDataSource struct {
	fw.DataSourceWithConfigure
}

// ConfigAggregateConfigRuleEvaluationResultsDataSourceModel maps the schema
// attributes.
type ConfigAggregateConfigRuleEvaluationResultsDataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	AccountGroupId   types.String `tfsdk:"account_group_id"`
	ConfigRuleId     types.String `tfsdk:"config_rule_id"`
	ResourceType     types.List   `tfsdk:"resource_type"`
	ComplianceType   types.List   `tfsdk:"compliance_type"`
	ResourceOwnerId  types.Int64  `tfsdk:"resource_owner_id"`
	ResourceOwnerIds types.List   `tfsdk:"resource_owner_ids"`
	Items            types.List   `tfsdk:"items"`
}

// ConfigAggregateEvaluationResultItemModel is the element type of items.
type ConfigAggregateEvaluationResultItemModel struct {
	ResourceId               types.String `tfsdk:"resource_id"`
	ResourceType             types.String `tfsdk:"resource_type"`
	ResourceRegion           types.String `tfsdk:"resource_region"`
	ResourceName             types.String `tfsdk:"resource_name"`
	ConfigRuleId             types.String `tfsdk:"config_rule_id"`
	ConfigRuleName           types.String `tfsdk:"config_rule_name"`
	CompliancePackId         types.String `tfsdk:"compliance_pack_id"`
	RiskLevel                types.Int64  `tfsdk:"risk_level"`
	Annotation               types.Object `tfsdk:"annotation"`
	ComplianceType           types.String `tfsdk:"compliance_type"`
	InvokingEventMessageType types.String `tfsdk:"invoking_event_message_type"`
	ConfigRuleInvokedTime    types.String `tfsdk:"config_rule_invoked_time"`
	ResultRecordedTime       types.String `tfsdk:"result_recorded_time"`
	ResourceOwnerId          types.Int64  `tfsdk:"resource_owner_id"`
	ResourceOwnerName        types.String `tfsdk:"resource_owner_name"`
}

// ConfigAggregateEvaluationResultAnnotationModel is the element type of
// annotation.
type ConfigAggregateEvaluationResultAnnotationModel struct {
	Configuration types.String `tfsdk:"configuration"`
	DesiredValue  types.String `tfsdk:"desired_value"`
	Operator      types.String `tfsdk:"operator"`
	Property      types.String `tfsdk:"property"`
}

// ConfigAggregateEvaluationResultItemAttrTypes is the object type of the items
// elements.
var ConfigAggregateEvaluationResultItemAttrTypes = map[string]attr.Type{
	"resource_id":                 types.StringType,
	"resource_type":               types.StringType,
	"resource_region":             types.StringType,
	"resource_name":               types.StringType,
	"config_rule_id":              types.StringType,
	"config_rule_name":            types.StringType,
	"compliance_pack_id":          types.StringType,
	"risk_level":                  types.Int64Type,
	"annotation":                  types.ObjectType{AttrTypes: configAggregateEvaluationResultAnnotationAttrTypes},
	"compliance_type":             types.StringType,
	"invoking_event_message_type": types.StringType,
	"config_rule_invoked_time":    types.StringType,
	"result_recorded_time":        types.StringType,
	"resource_owner_id":           types.Int64Type,
	"resource_owner_name":         types.StringType,
}

// configAggregateEvaluationResultAnnotationAttrTypes is the object type of the
// annotation nested object.
var configAggregateEvaluationResultAnnotationAttrTypes = map[string]attr.Type{
	"configuration": types.StringType,
	"desired_value": types.StringType,
	"operator":      types.StringType,
	"property":      types.StringType,
}

func (d *ConfigAggregateConfigRuleEvaluationResultsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_config_aggregate_config_rule_evaluation_results"
}

func (d *ConfigAggregateConfigRuleEvaluationResultsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of Config aggregate config rule evaluation results.",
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
			"config_rule_id": schema.StringAttribute{
				Required:    true,
				Description: "Rule ID.",
			},
			"resource_type": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Type.",
			},
			"compliance_type": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Evaluation result. Valid values: COMPLIANT and NON_COMPLIANT.",
			},
			"resource_owner_id": schema.Int64Attribute{
				Optional:    true,
				Description: "Resource owner ID.",
			},
			"resource_owner_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Filtered resource owner UIN collection.",
			},
			// ---- Query outputs: Computed ----
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"resource_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource ID.",
						},
						"resource_type": schema.StringAttribute{
							Computed:    true,
							Description: "Type.",
						},
						"resource_region": schema.StringAttribute{
							Computed:    true,
							Description: "Resource region.",
						},
						"resource_name": schema.StringAttribute{
							Computed:    true,
							Description: "Resource name.",
						},
						"config_rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID.",
						},
						"config_rule_name": schema.StringAttribute{
							Computed:    true,
							Description: "Rule name.",
						},
						"compliance_pack_id": schema.StringAttribute{
							Computed:    true,
							Description: "Compliance package ID.",
						},
						"risk_level": schema.Int64Attribute{
							Computed:    true,
							Description: "Risk level.",
						},
						"annotation": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Assessment result.",
							Attributes:  configAggregateEvaluationResultAnnotationAttributes,
						},
						"compliance_type": schema.StringAttribute{
							Computed:    true,
							Description: "Evaluation result. Valid values: COMPLIANT and NON_COMPLIANT.",
						},
						"invoking_event_message_type": schema.StringAttribute{
							Computed:    true,
							Description: "Rule initiation type.",
						},
						"config_rule_invoked_time": schema.StringAttribute{
							Computed:    true,
							Description: "Evaluation initiation time.",
						},
						"result_recorded_time": schema.StringAttribute{
							Computed:    true,
							Description: "Actual evaluation time.",
						},
						"resource_owner_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Resource owner ID.",
						},
						"resource_owner_name": schema.StringAttribute{
							Computed:    true,
							Description: "Resource owner user name.",
						},
					},
				},
			},
		},
	}
}

// configAggregateEvaluationResultAnnotationAttributes declares the schema of
// the annotation nested object.
var configAggregateEvaluationResultAnnotationAttributes = map[string]schema.Attribute{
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

// Read queries the cloud API and writes the result into resp.State.
func (d *ConfigAggregateConfigRuleEvaluationResultsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ConfigAggregateConfigRuleEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listAggregateConfigRuleEvaluationResultsRequest := configv20220802.NewListAggregateConfigRuleEvaluationResultsRequest()
	listAggregateConfigRuleEvaluationResultsRequest.AccountGroupId = fwHelper.StringPointerFromValue(config.AccountGroupId)
	listAggregateConfigRuleEvaluationResultsRequest.ConfigRuleId = fwHelper.StringPointerFromValue(config.ConfigRuleId)
	listAggregateConfigRuleEvaluationResultsRequest.ResourceType = fwHelper.PointersFromList[string](ctx, config.ResourceType, &resp.Diagnostics)
	listAggregateConfigRuleEvaluationResultsRequest.ComplianceType = fwHelper.PointersFromList[string](ctx, config.ComplianceType, &resp.Diagnostics)
	listAggregateConfigRuleEvaluationResultsRequest.ResourceOwnerId = fwHelper.Uint64PointerFromValue(config.ResourceOwnerId)
	listAggregateConfigRuleEvaluationResultsRequest.ResourceOwnerIds = fwHelper.PointersFromList[uint64](ctx, config.ResourceOwnerIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewConfigService(d.Client())

	results, err := service.DescribeAggregateConfigRuleEvaluationResults(ctx, listAggregateConfigRuleEvaluationResultsRequest)
	if err != nil {
		// A missing rule is reported as ResourceNotFound.RuleIsNotExist; treat it
		// as an empty result instead of failing the query.
		if fwHelper.IsSDKErrorCode(err, "ResourceNotFound.RuleIsNotExist") {
			results = make([]*configv20220802.AggregateEvaluationResult, 0)
		} else {
			resp.Diagnostics.AddError(
				"Error querying Config aggregate config rule evaluation results",
				fmt.Sprintf("ListAggregateConfigRuleEvaluationResults failed: %v", err),
			)

			return
		}
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]ConfigAggregateEvaluationResultItemModel, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}

		annotation, diags := flattenConfigAggregateEvaluationResultAnnotation(ctx, result.Annotation)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, ConfigAggregateEvaluationResultItemModel{
			ResourceId:               fwHelper.StringPointerValueOrNull(result.ResourceId),
			ResourceType:             fwHelper.StringPointerValueOrNull(result.ResourceType),
			ResourceRegion:           fwHelper.StringPointerValueOrNull(result.ResourceRegion),
			ResourceName:             fwHelper.StringPointerValueOrNull(result.ResourceName),
			ConfigRuleId:             fwHelper.StringPointerValueOrNull(result.ConfigRuleId),
			ConfigRuleName:           fwHelper.StringPointerValueOrNull(result.ConfigRuleName),
			CompliancePackId:         fwHelper.StringPointerValueOrNull(result.CompliancePackId),
			RiskLevel:                fwHelper.Int64ValueOrNull(result.RiskLevel),
			Annotation:               annotation,
			ComplianceType:           fwHelper.StringPointerValueOrNull(result.ComplianceType),
			InvokingEventMessageType: fwHelper.StringPointerValueOrNull(result.InvokingEventMessageType),
			ConfigRuleInvokedTime:    fwHelper.StringPointerValueOrNull(result.ConfigRuleInvokedTime),
			ResultRecordedTime:       fwHelper.StringPointerValueOrNull(result.ResultRecordedTime),
			ResourceOwnerId:          fwHelper.Int64ValueFromUint(result.ResourceOwnerId),
			ResourceOwnerName:        fwHelper.StringPointerValueOrNull(result.ResourceOwnerName),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: ConfigAggregateEvaluationResultItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Items = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenConfigAggregateEvaluationResultAnnotation converts the SDK annotation
// object into a framework object; an absent object is recorded as null.
func flattenConfigAggregateEvaluationResultAnnotation(ctx context.Context, annotation *configv20220802.Annotation) (types.Object, diag.Diagnostics) {
	if annotation == nil {
		return types.ObjectNull(configAggregateEvaluationResultAnnotationAttrTypes), nil
	}

	model := ConfigAggregateEvaluationResultAnnotationModel{
		Configuration: fwHelper.StringPointerValueOrNull(annotation.Configuration),
		DesiredValue:  fwHelper.StringPointerValueOrNull(annotation.DesiredValue),
		Operator:      fwHelper.StringPointerValueOrNull(annotation.Operator),
		Property:      fwHelper.StringPointerValueOrNull(annotation.Property),
	}

	object, diags := types.ObjectValueFrom(ctx, configAggregateEvaluationResultAnnotationAttrTypes, model)

	return object, diags
}
