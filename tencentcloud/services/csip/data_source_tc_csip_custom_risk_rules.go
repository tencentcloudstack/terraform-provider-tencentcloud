package csip

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CsipCustomRiskRulesDataSource{}

// NewCsipCustomRiskRulesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipCustomRiskRulesDataSource() datasource.DataSource {
	return &CsipCustomRiskRulesDataSource{}
}

// CsipCustomRiskRulesDataSource implements datasource.DataSource for
// tencentcloud_csip_custom_risk_rules.
type CsipCustomRiskRulesDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipCustomRiskRulesDataSourceModel maps the schema attributes.
type CsipCustomRiskRulesDataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	MemberId         types.List   `tfsdk:"member_id"`
	Filters          types.List   `tfsdk:"filters"`
	Order            types.String `tfsdk:"order"`
	By               types.String `tfsdk:"by"`
	RiskRuleList     types.List   `tfsdk:"risk_rule_list"`
	ProviderList     types.List   `tfsdk:"provider_list"`
	AssetTypeList    types.List   `tfsdk:"asset_type_list"`
	StandardNameList types.List   `tfsdk:"standard_name_list"`
	RuleSeverityList types.List   `tfsdk:"rule_severity_list"`
	CheckTypeList    types.List   `tfsdk:"check_type_list"`
	ClassifyList     types.List   `tfsdk:"classify_list"`
	StandardList     types.List   `tfsdk:"standard_list"`
}

// CsipCustomRiskRulesFilterModel is the element type of filters.
type CsipCustomRiskRulesFilterModel struct {
	Name       types.String `tfsdk:"name"`
	Values     types.List   `tfsdk:"values"`
	ExactMatch types.String `tfsdk:"exact_match"`
}

// CsipCustomRiskRuleItemModel is the element type of risk_rule_list.
type CsipCustomRiskRuleItemModel struct {
	RuleId            types.String `tfsdk:"rule_id"`
	Provider          types.String `tfsdk:"provider"`
	RiskTitle         types.String `tfsdk:"risk_title"`
	Classify          types.String `tfsdk:"classify"`
	Severity          types.String `tfsdk:"severity"`
	Status            types.String `tfsdk:"status"`
	RelatedUinCount   types.Int64  `tfsdk:"related_uin_count"`
	PolicyEnableCount types.Int64  `tfsdk:"policy_enable_count"`
	AssetType         types.String `tfsdk:"asset_type"`
	IsFree            types.Int64  `tfsdk:"is_free"`
	CheckType         types.String `tfsdk:"check_type"`
	StandardTerms     types.List   `tfsdk:"standard_terms"`
	AssetTypeIconUrl  types.String `tfsdk:"asset_type_icon_url"`
	EnableDefault     types.Int64  `tfsdk:"enable_default"`
}

// CsipCustomRiskRuleItemAttrTypes is the object type of the risk_rule_list
// elements.
var CsipCustomRiskRuleItemAttrTypes = map[string]attr.Type{
	"rule_id":             types.StringType,
	"provider":            types.StringType,
	"risk_title":          types.StringType,
	"classify":            types.StringType,
	"severity":            types.StringType,
	"status":              types.StringType,
	"related_uin_count":   types.Int64Type,
	"policy_enable_count": types.Int64Type,
	"asset_type":          types.StringType,
	"is_free":             types.Int64Type,
	"check_type":          types.StringType,
	"standard_terms":      types.ListType{ElemType: types.ObjectType{AttrTypes: CsipCustomRiskRuleStandardTermAttrTypes}},
	"asset_type_icon_url": types.StringType,
	"enable_default":      types.Int64Type,
}

// CsipCustomRiskRuleStandardTermModel is the element type of standard_terms.
type CsipCustomRiskRuleStandardTermModel struct {
	Tag   types.String `tfsdk:"tag"`
	Terms types.List   `tfsdk:"terms"`
}

// CsipCustomRiskRuleStandardTermAttrTypes is the object type of the
// standard_terms elements.
var CsipCustomRiskRuleStandardTermAttrTypes = map[string]attr.Type{
	"tag":   types.StringType,
	"terms": types.ListType{ElemType: types.StringType},
}

// CsipCustomRiskRuleStandardNameItemModel is the element type of
// standard_name_list.
type CsipCustomRiskRuleStandardNameItemModel struct {
	Id   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

// CsipCustomRiskRuleStandardNameItemAttrTypes is the object type of the
// standard_name_list elements.
var CsipCustomRiskRuleStandardNameItemAttrTypes = map[string]attr.Type{
	"id":   types.Int64Type,
	"name": types.StringType,
}

// CsipCustomRiskRuleAttributeOptionItemModel is the element type of
// provider_list and asset_type_list (the shared AttributeOptionSet shape).
type CsipCustomRiskRuleAttributeOptionItemModel struct {
	Text  types.String `tfsdk:"text"`
	Value types.String `tfsdk:"value"`
}

// CsipCustomRiskRuleAttributeOptionItemAttrTypes is the object type of the
// provider_list and asset_type_list elements.
var CsipCustomRiskRuleAttributeOptionItemAttrTypes = map[string]attr.Type{
	"text":  types.StringType,
	"value": types.StringType,
}

// CsipCustomRiskRuleStatisticsItemModel is the element type of
// rule_severity_list, check_type_list, classify_list and standard_list (the
// shared RuleStatisticsItem shape).
type CsipCustomRiskRuleStatisticsItemModel struct {
	Text  types.String `tfsdk:"text"`
	Value types.String `tfsdk:"value"`
	Count types.String `tfsdk:"count"`
}

// CsipCustomRiskRuleStatisticsItemAttrTypes is the object type of the
// rule_severity_list, check_type_list, classify_list and standard_list
// elements.
var CsipCustomRiskRuleStatisticsItemAttrTypes = map[string]attr.Type{
	"text":  types.StringType,
	"value": types.StringType,
	"count": types.StringType,
}

func (d *CsipCustomRiskRulesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_custom_risk_rules"
}

func (d *CsipCustomRiskRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the custom risk rule configurations.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member IDs of the organization account.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Filter name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "List of filter values.",
						},
						"exact_match": schema.StringAttribute{
							Optional:    true,
							Description: "Whether to match exactly: 1 means exact match; fuzzy match by default.",
						},
					},
				},
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort type.",
			},
			"by": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field.",
			},
			// ---- Query outputs: Computed ----
			"risk_rule_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of risk rules.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Risk rule ID.",
						},
						"provider": schema.StringAttribute{
							Computed:    true,
							Description: "Tencent Cloud.",
						},
						"risk_title": schema.StringAttribute{
							Computed:    true,
							Description: "Risk title.",
						},
						"classify": schema.StringAttribute{
							Computed:    true,
							Description: "Risk classification.",
						},
						"severity": schema.StringAttribute{
							Computed:    true,
							Description: "Risk level.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Risk rule enable status.",
						},
						"related_uin_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of associated accounts.",
						},
						"policy_enable_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of accounts with the policy enabled.",
						},
						"asset_type": schema.StringAttribute{
							Computed:    true,
							Description: "Asset type.",
						},
						"is_free": schema.Int64Attribute{
							Computed:    true,
							Description: "Whether the rule is free.",
						},
						"check_type": schema.StringAttribute{
							Computed:    true,
							Description: "Check type.",
						},
						"standard_terms": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Security standard terms.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag": schema.StringAttribute{
										Computed:    true,
										Description: "Tag.",
									},
									"terms": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Terms.",
									},
								},
							},
						},
						"asset_type_icon_url": schema.StringAttribute{
							Computed:    true,
							Description: "Asset type icon.",
						},
						"enable_default": schema.Int64Attribute{
							Computed:    true,
							Description: "Default enable status of the rule.",
						},
					},
				},
			},
			"provider_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Cloud provider options.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "CVM instance type.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "CVM instance name.",
						},
					},
				},
			},
			"asset_type_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Asset type options.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "CVM instance type.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "CVM instance name.",
						},
					},
				},
			},
			"standard_name_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Security standards.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Computed:    true,
							Description: "Standard ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Standard name.",
						},
					},
				},
			},
			"rule_severity_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Risk levels.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Name.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "Value.",
						},
						"count": schema.StringAttribute{
							Computed:    true,
							Description: "Statistics information.",
						},
					},
				},
			},
			"check_type_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Check types.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Name.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "Value.",
						},
						"count": schema.StringAttribute{
							Computed:    true,
							Description: "Statistics information.",
						},
					},
				},
			},
			"classify_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Security classifications.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Name.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "Value.",
						},
						"count": schema.StringAttribute{
							Computed:    true,
							Description: "Statistics information.",
						},
					},
				},
			},
			"standard_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Security standards.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Name.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "Value.",
						},
						"count": schema.StringAttribute{
							Computed:    true,
							Description: "Statistics information.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipCustomRiskRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipCustomRiskRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomRiskRulesRequest := csipv20221121.NewDescribeCustomRiskRulesRequest()

	if !config.MemberId.IsNull() && !config.MemberId.IsUnknown() {
		describeCustomRiskRulesRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []CsipCustomRiskRulesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*csipv20221121.Filters, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &csipv20221121.Filters{
				Name: fm.Name.ValueStringPointer(),
			}
			if !fm.Values.IsNull() && !fm.Values.IsUnknown() {
				filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
				if resp.Diagnostics.HasError() {
					return
				}
			}
			if !fm.ExactMatch.IsNull() && !fm.ExactMatch.IsUnknown() {
				filter.ExactMatch = fm.ExactMatch.ValueStringPointer()
			}
			filters = append(filters, filter)
		}
		describeCustomRiskRulesRequest.Filters = filters
	}

	if !config.Order.IsNull() && !config.Order.IsUnknown() {
		describeCustomRiskRulesRequest.Order = config.Order.ValueStringPointer()
	}
	if !config.By.IsNull() && !config.By.IsUnknown() {
		describeCustomRiskRulesRequest.By = config.By.ValueStringPointer()
	}

	service := NewCsipService(d.Client())

	// The service method pages internally (Offset/Limit); this file never
	// loops by itself and never surfaces the total count.
	riskRuleList, providerList, assetTypeList, standardNameList, ruleSeverityList, checkTypeList, classifyList, standardList, err := service.DescribeCustomRiskRules(ctx, describeCustomRiskRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP custom risk rules",
			fmt.Sprintf("DescribeCustomRiskRules failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	riskRuleItems := make([]CsipCustomRiskRuleItemModel, 0, len(riskRuleList))
	for _, item := range riskRuleList {
		if item == nil {
			continue
		}

		standardTerms := types.ListNull(types.ObjectType{AttrTypes: CsipCustomRiskRuleStandardTermAttrTypes})
		if item.StandardTerms != nil {
			terms := make([]CsipCustomRiskRuleStandardTermModel, 0, len(item.StandardTerms))
			for _, term := range item.StandardTerms {
				if term == nil {
					continue
				}

				termValues := types.ListNull(types.StringType)
				if term.Terms != nil {
					values := make([]attr.Value, 0, len(term.Terms))
					for _, v := range term.Terms {
						values = append(values, types.StringPointerValue(v))
					}
					list, diags := types.ListValue(types.StringType, values)
					resp.Diagnostics.Append(diags...)
					if resp.Diagnostics.HasError() {
						return
					}
					termValues = list
				}

				terms = append(terms, CsipCustomRiskRuleStandardTermModel{
					Tag:   types.StringPointerValue(term.Tag),
					Terms: termValues,
				})
			}
			list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStandardTermAttrTypes}, terms)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			standardTerms = list
		}

		riskRuleItems = append(riskRuleItems, CsipCustomRiskRuleItemModel{
			RuleId:            types.StringPointerValue(item.RuleID),
			Provider:          types.StringPointerValue(item.Provider),
			RiskTitle:         types.StringPointerValue(item.RiskTitle),
			Classify:          types.StringPointerValue(item.Classify),
			Severity:          types.StringPointerValue(item.Severity),
			Status:            types.StringPointerValue(item.Status),
			RelatedUinCount:   fwHelper.Int64ValueFromUint(item.RelatedUinCount),
			PolicyEnableCount: fwHelper.Int64ValueFromUint(item.PolicyEnableCount),
			AssetType:         types.StringPointerValue(item.AssetType),
			IsFree:            fwHelper.Int64ValueFromUint(item.IsFree),
			CheckType:         types.StringPointerValue(item.CheckType),
			StandardTerms:     standardTerms,
			AssetTypeIconUrl:  types.StringPointerValue(item.AssetTypeIconURL),
			EnableDefault:     fwHelper.Int64ValueFromUint(item.EnableDefault),
		})
	}

	riskRuleListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleItemAttrTypes}, riskRuleItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.RiskRuleList = riskRuleListValue

	providerItems := make([]CsipCustomRiskRuleAttributeOptionItemModel, 0, len(providerList))
	for _, item := range providerList {
		if item == nil {
			continue
		}

		providerItems = append(providerItems, CsipCustomRiskRuleAttributeOptionItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
		})
	}

	providerListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleAttributeOptionItemAttrTypes}, providerItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.ProviderList = providerListValue

	assetTypeItems := make([]CsipCustomRiskRuleAttributeOptionItemModel, 0, len(assetTypeList))
	for _, item := range assetTypeList {
		if item == nil {
			continue
		}

		assetTypeItems = append(assetTypeItems, CsipCustomRiskRuleAttributeOptionItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
		})
	}

	assetTypeListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleAttributeOptionItemAttrTypes}, assetTypeItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.AssetTypeList = assetTypeListValue

	standardNameItems := make([]CsipCustomRiskRuleStandardNameItemModel, 0, len(standardNameList))
	for _, item := range standardNameList {
		if item == nil {
			continue
		}

		standardNameItems = append(standardNameItems, CsipCustomRiskRuleStandardNameItemModel{
			Id:   fwHelper.Int64ValueFromUint(item.ID),
			Name: types.StringPointerValue(item.Name),
		})
	}

	standardNameListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStandardNameItemAttrTypes}, standardNameItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.StandardNameList = standardNameListValue

	ruleSeverityItems := make([]CsipCustomRiskRuleStatisticsItemModel, 0, len(ruleSeverityList))
	for _, item := range ruleSeverityList {
		if item == nil {
			continue
		}

		ruleSeverityItems = append(ruleSeverityItems, CsipCustomRiskRuleStatisticsItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
			Count: types.StringPointerValue(item.Count),
		})
	}

	ruleSeverityListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStatisticsItemAttrTypes}, ruleSeverityItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.RuleSeverityList = ruleSeverityListValue

	checkTypeItems := make([]CsipCustomRiskRuleStatisticsItemModel, 0, len(checkTypeList))
	for _, item := range checkTypeList {
		if item == nil {
			continue
		}

		checkTypeItems = append(checkTypeItems, CsipCustomRiskRuleStatisticsItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
			Count: types.StringPointerValue(item.Count),
		})
	}

	checkTypeListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStatisticsItemAttrTypes}, checkTypeItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.CheckTypeList = checkTypeListValue

	classifyItems := make([]CsipCustomRiskRuleStatisticsItemModel, 0, len(classifyList))
	for _, item := range classifyList {
		if item == nil {
			continue
		}

		classifyItems = append(classifyItems, CsipCustomRiskRuleStatisticsItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
			Count: types.StringPointerValue(item.Count),
		})
	}

	classifyListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStatisticsItemAttrTypes}, classifyItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.ClassifyList = classifyListValue

	standardItems := make([]CsipCustomRiskRuleStatisticsItemModel, 0, len(standardList))
	for _, item := range standardList {
		if item == nil {
			continue
		}

		standardItems = append(standardItems, CsipCustomRiskRuleStatisticsItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
			Count: types.StringPointerValue(item.Count),
		})
	}

	standardListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipCustomRiskRuleStatisticsItemAttrTypes}, standardItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.StandardList = standardListValue

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
