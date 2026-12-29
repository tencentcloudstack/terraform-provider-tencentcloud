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

var _ datasource.DataSourceWithConfigure = &ConfigAggregateConfigRuleResourceEvaluationResultsDataSource{}

// NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource is the
// factory referenced by tencentcloud/framework/registry.go to register this
// data source.
func NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource() datasource.DataSource {
	return &ConfigAggregateConfigRuleResourceEvaluationResultsDataSource{}
}

// ConfigAggregateConfigRuleResourceEvaluationResultsDataSource implements
// datasource.DataSource for the
// tencentcloud_config_aggregate_config_rule_resource_evaluation_results data
// source.
type ConfigAggregateConfigRuleResourceEvaluationResultsDataSource struct {
	fw.DataSourceWithConfigure
}

// ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel maps the
// schema attributes.
type ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	AccountGroupId types.String `tfsdk:"account_group_id"`
	Items          types.List   `tfsdk:"items"`
}

// ConfigAggregateConfigRuleResourceEvaluationResultsItemModel is the element
// type of items.
type ConfigAggregateConfigRuleResourceEvaluationResultsItemModel struct {
	RuleId          types.String `tfsdk:"rule_id"`
	RuleName        types.String `tfsdk:"rule_name"`
	RuleIdentifier  types.String `tfsdk:"rule_identifier"`
	RuleDescription types.String `tfsdk:"rule_description"`
	RuleOwnerId     types.Int64  `tfsdk:"rule_owner_id"`
	RuleRiskLevel   types.Int64  `tfsdk:"rule_risk_level"`
	ResourceId      types.String `tfsdk:"resource_id"`
	ResourceType    types.String `tfsdk:"resource_type"`
	ResourceName    types.String `tfsdk:"resource_name"`
	ResourceRegion  types.String `tfsdk:"resource_region"`
	ResourceTags    types.List   `tfsdk:"resource_tags"`
	Annotation      types.Object `tfsdk:"annotation"`
}

// ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel is the
// element type of resource_tags.
type ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationModel is the
// element type of annotation.
type ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationModel struct {
	Configuration types.String `tfsdk:"configuration"`
	DesiredValue  types.String `tfsdk:"desired_value"`
	Operator      types.String `tfsdk:"operator"`
	Property      types.String `tfsdk:"property"`
}

// ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagAttrTypes is
// the object type of the resource_tags elements.
var ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationAttrTypes is
// the object type of annotation.
var ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationAttrTypes = map[string]attr.Type{
	"configuration": types.StringType,
	"desired_value": types.StringType,
	"operator":      types.StringType,
	"property":      types.StringType,
}

// ConfigAggregateConfigRuleResourceEvaluationResultsItemAttrTypes is the
// object type of the items elements.
var ConfigAggregateConfigRuleResourceEvaluationResultsItemAttrTypes = map[string]attr.Type{
	"rule_id":          types.StringType,
	"rule_name":        types.StringType,
	"rule_identifier":  types.StringType,
	"rule_description": types.StringType,
	"rule_owner_id":    types.Int64Type,
	"rule_risk_level":  types.Int64Type,
	"resource_id":      types.StringType,
	"resource_type":    types.StringType,
	"resource_name":    types.StringType,
	"resource_region":  types.StringType,
	"resource_tags": types.ListType{
		ElemType: types.ObjectType{
			AttrTypes: ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagAttrTypes,
		},
	},
	"annotation": types.ObjectType{
		AttrTypes: ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationAttrTypes,
	},
}

// configAggregateConfigRuleResourceEvaluationResultsResourceTagAttributes is
// the schema of the resource_tags elements.
var configAggregateConfigRuleResourceEvaluationResultsResourceTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Computed:    true,
		Description: "Tag key.",
	},
	"tag_value": schema.StringAttribute{
		Computed:    true,
		Description: "Tag value.",
	},
}

// configAggregateConfigRuleResourceEvaluationResultsAnnotationAttributes is
// the schema of annotation.
var configAggregateConfigRuleResourceEvaluationResultsAnnotationAttributes = map[string]schema.Attribute{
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

func (d *ConfigAggregateConfigRuleResourceEvaluationResultsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_config_aggregate_config_rule_resource_evaluation_results"
}

func (d *ConfigAggregateConfigRuleResourceEvaluationResultsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of Config aggregate config rule resource evaluation results.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"account_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Account group ID.",
			},
			// ---- Query outputs: Computed ----
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Configuration rule resource assessment result list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID.",
						},
						"rule_name": schema.StringAttribute{
							Computed:    true,
							Description: "Rule name.",
						},
						"rule_identifier": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID.",
						},
						"rule_description": schema.StringAttribute{
							Computed:    true,
							Description: "Rule description.",
						},
						"rule_owner_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Account to which the rule belongs.",
						},
						"rule_risk_level": schema.Int64Attribute{
							Computed:    true,
							Description: "Rule risk level.",
						},
						"resource_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource ID.",
						},
						"resource_type": schema.StringAttribute{
							Computed:    true,
							Description: "Resource type.",
						},
						"resource_name": schema.StringAttribute{
							Computed:    true,
							Description: "Resource name.",
						},
						"resource_region": schema.StringAttribute{
							Computed:    true,
							Description: "Resource region.",
						},
						"resource_tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Resource tag.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: configAggregateConfigRuleResourceEvaluationResultsResourceTagAttributes,
							},
						},
						"annotation": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Compliance details.",
							Attributes:  configAggregateConfigRuleResourceEvaluationResultsAnnotationAttributes,
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *ConfigAggregateConfigRuleResourceEvaluationResultsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listAggregateConfigRuleResourceEvaluationResultsRequest := configv20220802.NewListAggregateConfigRuleResourceEvaluationResultsRequest()
	listAggregateConfigRuleResourceEvaluationResultsRequest.AccountGroupId = fwHelper.StringPointerFromValue(config.AccountGroupId)

	service := NewConfigService(d.Client())

	results, err := service.DescribeAggregateConfigRuleResourceEvaluationResults(ctx, listAggregateConfigRuleResourceEvaluationResultsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Config aggregate config rule resource evaluation results",
			fmt.Sprintf("ListAggregateConfigRuleResourceEvaluationResults failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]ConfigAggregateConfigRuleResourceEvaluationResultsItemModel, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}

		items = append(items, ConfigAggregateConfigRuleResourceEvaluationResultsItemModel{
			RuleId:          fwHelper.StringPointerValueOrNull(result.RuleId),
			RuleName:        fwHelper.StringPointerValueOrNull(result.RuleName),
			RuleIdentifier:  fwHelper.StringPointerValueOrNull(result.RuleIdentifier),
			RuleDescription: fwHelper.StringPointerValueOrNull(result.RuleDescription),
			RuleOwnerId:     fwHelper.Int64ValueOrNull(result.RuleOwnerId),
			RuleRiskLevel:   fwHelper.Int64ValueOrNull(result.RuleRiskLevel),
			ResourceId:      fwHelper.StringPointerValueOrNull(result.ResourceId),
			ResourceType:    fwHelper.StringPointerValueOrNull(result.ResourceType),
			ResourceName:    fwHelper.StringPointerValueOrNull(result.ResourceName),
			ResourceRegion:  fwHelper.StringPointerValueOrNull(result.ResourceRegion),
			ResourceTags:    flattenConfigAggregateConfigRuleResourceEvaluationResultsTags(ctx, result.ResourceTags, &resp.Diagnostics),
			Annotation:      flattenConfigAggregateConfigRuleResourceEvaluationResultsAnnotation(result.Annotation, &resp.Diagnostics),
		})
		if resp.Diagnostics.HasError() {
			return
		}
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: ConfigAggregateConfigRuleResourceEvaluationResultsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Items = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenConfigAggregateConfigRuleResourceEvaluationResultsTags converts the
// SDK resource tag list into a types.List of
// ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel
// (nil -> null list).
func flattenConfigAggregateConfigRuleResourceEvaluationResultsTags(ctx context.Context, tags []*configv20220802.Tag, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return types.ListNull(types.ObjectType{AttrTypes: ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagAttrTypes})
	}

	items := make([]ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		items = append(items, ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenConfigAggregateConfigRuleResourceEvaluationResultsAnnotation
// converts the SDK compliance detail object into a types.Object (nil -> null
// object).
func flattenConfigAggregateConfigRuleResourceEvaluationResultsAnnotation(annotation *configv20220802.Annotation, diags *diag.Diagnostics) types.Object {
	if annotation == nil {
		return types.ObjectNull(ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationAttrTypes)
	}

	object, d := types.ObjectValue(ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationAttrTypes, map[string]attr.Value{
		"configuration": fwHelper.StringPointerValueOrNull(annotation.Configuration),
		"desired_value": fwHelper.StringPointerValueOrNull(annotation.DesiredValue),
		"operator":      fwHelper.StringPointerValueOrNull(annotation.Operator),
		"property":      fwHelper.StringPointerValueOrNull(annotation.Property),
	})
	diags.Append(d...)

	return object
}
