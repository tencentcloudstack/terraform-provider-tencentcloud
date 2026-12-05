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

var _ datasource.DataSourceWithConfigure = &CsipRiskDetailListDataSource{}

// NewCsipRiskDetailListDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipRiskDetailListDataSource() datasource.DataSource {
	return &CsipRiskDetailListDataSource{}
}

// CsipRiskDetailListDataSource implements datasource.DataSource for
// tencentcloud_csip_risk_detail_list.
type CsipRiskDetailListDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipRiskDetailListDataSourceModel maps the schema attributes.
type CsipRiskDetailListDataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	RiskRuleId          types.String `tfsdk:"risk_rule_id"`
	MemberId            types.List   `tfsdk:"member_id"`
	Filters             types.List   `tfsdk:"filters"`
	Order               types.String `tfsdk:"order"`
	By                  types.String `tfsdk:"by"`
	InstanceId          types.String `tfsdk:"instance_id"`
	AssetRiskDetailList types.List   `tfsdk:"asset_risk_detail_list"`
}

// CsipRiskDetailListFilterModel is the element type of filters.
type CsipRiskDetailListFilterModel struct {
	Name       types.String `tfsdk:"name"`
	Values     types.List   `tfsdk:"values"`
	ExactMatch types.String `tfsdk:"exact_match"`
}

// CsipRiskDetailListItemModel is the element type of asset_risk_detail_list.
type CsipRiskDetailListItemModel struct {
	CreateTime       types.String `tfsdk:"create_time"`
	UpdateTime       types.String `tfsdk:"update_time"`
	RiskStatus       types.Int64  `tfsdk:"risk_status"`
	RiskContent      types.String `tfsdk:"risk_content"`
	Provider         types.String `tfsdk:"provider"`
	ProviderName     types.String `tfsdk:"provider_name"`
	CloudAccountId   types.String `tfsdk:"cloud_account_id"`
	CloudAccountName types.String `tfsdk:"cloud_account_name"`
	InstanceId       types.String `tfsdk:"instance_id"`
	InstanceName     types.String `tfsdk:"instance_name"`
	RiskId           types.Int64  `tfsdk:"risk_id"`
	RiskRuleId       types.String `tfsdk:"risk_rule_id"`
	CheckStatus      types.String `tfsdk:"check_status"`
	AppId            types.Int64  `tfsdk:"app_id"`
	AssetType        types.String `tfsdk:"asset_type"`
	Reason           types.String `tfsdk:"reason"`
}

// CsipRiskDetailListItemAttrTypes is the object type of the
// asset_risk_detail_list elements.
var CsipRiskDetailListItemAttrTypes = map[string]attr.Type{
	"create_time":        types.StringType,
	"update_time":        types.StringType,
	"risk_status":        types.Int64Type,
	"risk_content":       types.StringType,
	"provider":           types.StringType,
	"provider_name":      types.StringType,
	"cloud_account_id":   types.StringType,
	"cloud_account_name": types.StringType,
	"instance_id":        types.StringType,
	"instance_name":      types.StringType,
	"risk_id":            types.Int64Type,
	"risk_rule_id":       types.StringType,
	"check_status":       types.StringType,
	"app_id":             types.Int64Type,
	"asset_type":         types.StringType,
	"reason":             types.StringType,
}

func (d *CsipRiskDetailListDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_risk_detail_list"
}

func (d *CsipRiskDetailListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the cloud configuration risk detail list.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"risk_rule_id": schema.StringAttribute{
				Required:    true,
				Description: "Risk rule ID.",
			},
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
			"instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "Instance ID.",
			},
			// ---- Query outputs: Computed ----
			"asset_risk_detail_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of risk details under the asset view.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "First discovery time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Update time.",
						},
						"risk_status": schema.Int64Attribute{
							Computed:    true,
							Description: "Risk status.",
						},
						"risk_content": schema.StringAttribute{
							Computed:    true,
							Description: "Risk content.",
						},
						"provider": schema.StringAttribute{
							Computed:    true,
							Description: "Cloud provider.",
						},
						"provider_name": schema.StringAttribute{
							Computed:    true,
							Description: "Cloud provider name.",
						},
						"cloud_account_id": schema.StringAttribute{
							Computed:    true,
							Description: "Cloud account ID.",
						},
						"cloud_account_name": schema.StringAttribute{
							Computed:    true,
							Description: "Cloud account name.",
						},
						"instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Instance ID.",
						},
						"instance_name": schema.StringAttribute{
							Computed:    true,
							Description: "Instance name.",
						},
						"risk_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Risk ID.",
						},
						"risk_rule_id": schema.StringAttribute{
							Computed:    true,
							Description: "Risk rule ID.",
						},
						"check_status": schema.StringAttribute{
							Computed:    true,
							Description: "Risk verification status.",
						},
						"app_id": schema.Int64Attribute{
							Computed:    true,
							Description: "User AppID.",
						},
						"asset_type": schema.StringAttribute{
							Computed:    true,
							Description: "Asset type.",
						},
						"reason": schema.StringAttribute{
							Computed:    true,
							Description: "Reason for ignoring the risk.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipRiskDetailListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipRiskDetailListDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRiskDetailListRequest := csipv20221121.NewDescribeRiskDetailListRequest()
	if !config.RiskRuleId.IsNull() && !config.RiskRuleId.IsUnknown() {
		describeRiskDetailListRequest.RiskRuleId = config.RiskRuleId.ValueStringPointer()
	}

	if !config.MemberId.IsNull() && !config.MemberId.IsUnknown() {
		describeRiskDetailListRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []CsipRiskDetailListFilterModel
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
		describeRiskDetailListRequest.Filters = filters
	}

	if !config.Order.IsNull() && !config.Order.IsUnknown() {
		describeRiskDetailListRequest.Order = config.Order.ValueStringPointer()
	}
	if !config.By.IsNull() && !config.By.IsUnknown() {
		describeRiskDetailListRequest.By = config.By.ValueStringPointer()
	}
	if !config.InstanceId.IsNull() && !config.InstanceId.IsUnknown() {
		describeRiskDetailListRequest.InstanceId = config.InstanceId.ValueStringPointer()
	}

	service := NewCsipService(d.Client())

	// The service method pages internally (Offset/Limit); this file never
	// loops by itself and never surfaces the total count.
	riskDetailList, err := service.DescribeRiskDetailList(ctx, describeRiskDetailListRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP risk detail list",
			fmt.Sprintf("DescribeRiskDetailList failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	riskDetailItems := make([]CsipRiskDetailListItemModel, 0, len(riskDetailList))
	for _, item := range riskDetailList {
		if item == nil {
			continue
		}

		riskDetailItems = append(riskDetailItems, CsipRiskDetailListItemModel{
			CreateTime:       types.StringPointerValue(item.CreateTime),
			UpdateTime:       types.StringPointerValue(item.UpdateTime),
			RiskStatus:       fwHelper.Int64ValueOrNull(item.RiskStatus),
			RiskContent:      types.StringPointerValue(item.RiskContent),
			Provider:         types.StringPointerValue(item.Provider),
			ProviderName:     types.StringPointerValue(item.ProviderName),
			CloudAccountId:   types.StringPointerValue(item.CloudAccountId),
			CloudAccountName: types.StringPointerValue(item.CloudAccountName),
			InstanceId:       types.StringPointerValue(item.InstanceId),
			InstanceName:     types.StringPointerValue(item.InstanceName),
			RiskId:           fwHelper.Int64ValueFromUint(item.RiskId),
			RiskRuleId:       types.StringPointerValue(item.RiskRuleId),
			CheckStatus:      types.StringPointerValue(item.CheckStatus),
			AppId:            fwHelper.Int64ValueFromUint(item.AppID),
			AssetType:        types.StringPointerValue(item.AssetType),
			Reason:           types.StringPointerValue(item.Reason),
		})
	}

	riskDetailListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipRiskDetailListItemAttrTypes}, riskDetailItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.AssetRiskDetailList = riskDetailListValue

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
