package waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	wafv20180125 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/waf/v20180125"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &WafCustomPageRuleDataSource{}

// NewWafCustomPageRuleDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewWafCustomPageRuleDataSource() datasource.DataSource {
	return &WafCustomPageRuleDataSource{}
}

// WafCustomPageRuleDataSource implements datasource.DataSource for
// tencentcloud_waf_custom_page_rule.
type WafCustomPageRuleDataSource struct {
	fw.DataSourceWithConfigure
}

// WafCustomPageRuleDataSourceModel maps the schema attributes.
type WafCustomPageRuleDataSourceModel struct {
	Id       types.String `tfsdk:"id"`
	PageId   types.String `tfsdk:"page_id"`
	Filters  types.List   `tfsdk:"filters"`
	RuleList types.List   `tfsdk:"rule_list"`
}

// WafCustomPageRuleFilterModel is the element type of filters.
type WafCustomPageRuleFilterModel struct {
	Name       types.String `tfsdk:"name"`
	Values     types.List   `tfsdk:"values"`
	ExactMatch types.Bool   `tfsdk:"exact_match"`
}

// WafCustomPageRuleItemModel is the element type of rule_list.
type WafCustomPageRuleItemModel struct {
	Domain  types.String `tfsdk:"domain"`
	Type    types.String `tfsdk:"type"`
	RuleId  types.String `tfsdk:"rule_id"`
	SceneId types.String `tfsdk:"scene_id"`
}

// WafCustomPageRuleItemAttrTypes is the object type of the rule_list elements.
var WafCustomPageRuleItemAttrTypes = map[string]attr.Type{
	"domain":   types.StringType,
	"type":     types.StringType,
	"rule_id":  types.StringType,
	"scene_id": types.StringType,
}

func (d *WafCustomPageRuleDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_waf_custom_page_rule"
}

func (d *WafCustomPageRuleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the rules that reference a WAF custom page.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"page_id": schema.StringAttribute{
				Required:    true,
				Description: "Custom page ID.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Supports filtering by Domain and RuleID.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Field name; Filter Filter the sub-order number (value) by DealName.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Values after filtering.",
						},
						"exact_match": schema.BoolAttribute{
							Required:    true,
							Description: "Exact search or not.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"rule_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of rules referenced by the page.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"domain": schema.StringAttribute{
							Computed:    true,
							Description: "Domain.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Module that the rule belongs to. Valid values: domain, bot, api_limit, applet, acl, cc.",
						},
						"rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Rule ID. If it is empty, the rule applies to the entire domain.",
						},
						"scene_id": schema.StringAttribute{
							Computed:    true,
							Description: "Scene ID. For a bot custom rule, the scene ID is returned for redirected query.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *WafCustomPageRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config WafCustomPageRuleDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomPageRuleRequest := wafv20180125.NewDescribeCustomPageRuleRequest()
	describeCustomPageRuleRequest.PageId = fwHelper.StringPointerFromValue(config.PageId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []WafCustomPageRuleFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*wafv20180125.FiltersItemNew, 0, len(filterModels))
		for _, filterModel := range filterModels {
			values := fwHelper.PointersFromList[string](ctx, filterModel.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, &wafv20180125.FiltersItemNew{
				Name:       fwHelper.StringPointerFromValue(filterModel.Name),
				Values:     values,
				ExactMatch: fwHelper.BoolPointerFromValue(filterModel.ExactMatch),
			})
		}
		describeCustomPageRuleRequest.Filters = filters
	}

	service := NewWafService(d.Client())

	// The service method pages internally and returns the full rule list; the
	// total count stays an implementation detail of the paging loop.
	ruleList, err := service.DescribeWafCustomPageRule(ctx, describeCustomPageRuleRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying WAF custom page rules",
			fmt.Sprintf("DescribeCustomPageRule failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]WafCustomPageRuleItemModel, 0, len(ruleList))
	for _, item := range ruleList {
		if item == nil {
			continue
		}

		items = append(items, WafCustomPageRuleItemModel{
			Domain:  fwHelper.StringPointerValueOrNull(item.Domain),
			Type:    fwHelper.StringPointerValueOrNull(item.Type),
			RuleId:  fwHelper.StringPointerValueOrNull(item.RuleID),
			SceneId: fwHelper.StringPointerValueOrNull(item.SceneID),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: WafCustomPageRuleItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.RuleList = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
