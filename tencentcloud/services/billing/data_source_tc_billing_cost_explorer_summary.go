package billing

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	billingv20180709 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/billing/v20180709"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &BillingCostExplorerSummaryDataSource{}

// NewBillingCostExplorerSummaryDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewBillingCostExplorerSummaryDataSource() datasource.DataSource {
	return &BillingCostExplorerSummaryDataSource{}
}

// BillingCostExplorerSummaryDataSource implements datasource.DataSource for
// tencentcloud_billing_cost_explorer_summary.
type BillingCostExplorerSummaryDataSource struct {
	fw.DataSourceWithConfigure
}

// BillingCostExplorerSummaryDataSourceModel maps the schema attributes.
type BillingCostExplorerSummaryDataSourceModel struct {
	Id                 types.String `tfsdk:"id"`
	BeginTime          types.String `tfsdk:"begin_time"`
	EndTime            types.String `tfsdk:"end_time"`
	BillType           types.String `tfsdk:"bill_type"`
	PeriodType         types.String `tfsdk:"period_type"`
	Dimensions         types.String `tfsdk:"dimensions"`
	FeeType            types.String `tfsdk:"fee_type"`
	TagKeyStr          types.String `tfsdk:"tag_key_str"`
	NeedConditionValue types.String `tfsdk:"need_condition_value"`
	Conditions         types.Object `tfsdk:"conditions"`
	Header             types.Object `tfsdk:"header"`
	Detail             types.List   `tfsdk:"detail"`
	TotalDetail        types.Object `tfsdk:"total_detail"`
	ConditionValue     types.Object `tfsdk:"condition_value"`
}

// BillingCostExplorerSummaryConditionsModel maps the conditions object.
type BillingCostExplorerSummaryConditionsModel struct {
	BusinessCodes    types.String `tfsdk:"business_codes"`
	ProductCodes     types.String `tfsdk:"product_codes"`
	ComponentCode    types.String `tfsdk:"component_code"`
	ZoneIds          types.String `tfsdk:"zone_ids"`
	RegionIds        types.String `tfsdk:"region_ids"`
	ProjectIds       types.String `tfsdk:"project_ids"`
	PayModes         types.String `tfsdk:"pay_modes"`
	ActionTypes      types.String `tfsdk:"action_types"`
	Tags             types.String `tfsdk:"tags"`
	FeeType          types.String `tfsdk:"fee_type"`
	PayerUins        types.String `tfsdk:"payer_uins"`
	OwnerUins        types.String `tfsdk:"owner_uins"`
	ConsumptionTypes types.String `tfsdk:"consumption_types"`
}

// BillingCostExplorerSummaryHeaderModel maps the header object.
type BillingCostExplorerSummaryHeaderModel struct {
	HeadDetail types.List   `tfsdk:"head_detail"`
	Name       types.String `tfsdk:"name"`
	Total      types.String `tfsdk:"total"`
}

// BillingCostExplorerSummaryHeadDetailItemModel is the element type of
// head_detail.
type BillingCostExplorerSummaryHeadDetailItemModel struct {
	Name types.String `tfsdk:"name"`
}

// BillingCostExplorerSummaryDetailItemModel is the element type of detail.
type BillingCostExplorerSummaryDetailItemModel struct {
	Name       types.String `tfsdk:"name"`
	Total      types.String `tfsdk:"total"`
	TimeDetail types.List   `tfsdk:"time_detail"`
}

// BillingCostExplorerSummaryTimeDetailItemModel is the element type of
// time_detail.
type BillingCostExplorerSummaryTimeDetailItemModel struct {
	Time  types.String `tfsdk:"time"`
	Money types.String `tfsdk:"money"`
}

// BillingCostExplorerSummaryConditionValueModel maps the condition_value
// object.
type BillingCostExplorerSummaryConditionValueModel struct {
	Business   types.List `tfsdk:"business"`
	Project    types.List `tfsdk:"project"`
	Region     types.List `tfsdk:"region"`
	PayMode    types.List `tfsdk:"pay_mode"`
	ActionType types.List `tfsdk:"action_type"`
	Zone       types.List `tfsdk:"zone"`
	OwnerUin   types.List `tfsdk:"owner_uin"`
	Amount     types.List `tfsdk:"amount"`
}

// BillingCostExplorerSummaryBusinessItemModel is the element type of business.
type BillingCostExplorerSummaryBusinessItemModel struct {
	BusinessCode     types.String `tfsdk:"business_code"`
	BusinessCodeName types.String `tfsdk:"business_code_name"`
}

// BillingCostExplorerSummaryProjectItemModel is the element type of project.
type BillingCostExplorerSummaryProjectItemModel struct {
	ProjectId   types.String `tfsdk:"project_id"`
	ProjectName types.String `tfsdk:"project_name"`
}

// BillingCostExplorerSummaryRegionItemModel is the element type of region.
type BillingCostExplorerSummaryRegionItemModel struct {
	RegionId   types.String `tfsdk:"region_id"`
	RegionName types.String `tfsdk:"region_name"`
}

// BillingCostExplorerSummaryPayModeItemModel is the element type of pay_mode.
type BillingCostExplorerSummaryPayModeItemModel struct {
	PayMode     types.String `tfsdk:"pay_mode"`
	PayModeName types.String `tfsdk:"pay_mode_name"`
}

// BillingCostExplorerSummaryActionTypeItemModel is the element type of
// action_type.
type BillingCostExplorerSummaryActionTypeItemModel struct {
	ActionType     types.String `tfsdk:"action_type"`
	ActionTypeName types.String `tfsdk:"action_type_name"`
}

// BillingCostExplorerSummaryZoneItemModel is the element type of zone.
type BillingCostExplorerSummaryZoneItemModel struct {
	ZoneId   types.String `tfsdk:"zone_id"`
	ZoneName types.String `tfsdk:"zone_name"`
}

// BillingCostExplorerSummaryOwnerUinItemModel is the element type of owner_uin.
type BillingCostExplorerSummaryOwnerUinItemModel struct {
	OwnerUin types.String `tfsdk:"owner_uin"`
}

// BillingCostExplorerSummaryAmountItemModel is the element type of amount.
type BillingCostExplorerSummaryAmountItemModel struct {
	Key     types.String `tfsdk:"key"`
	Display types.Int64  `tfsdk:"display"`
}

// BillingCostExplorerSummaryConditionsAttrTypes is the object type of the
// conditions object.
var BillingCostExplorerSummaryConditionsAttrTypes = map[string]attr.Type{
	"business_codes":    types.StringType,
	"product_codes":     types.StringType,
	"component_code":    types.StringType,
	"zone_ids":          types.StringType,
	"region_ids":        types.StringType,
	"project_ids":       types.StringType,
	"pay_modes":         types.StringType,
	"action_types":      types.StringType,
	"tags":              types.StringType,
	"fee_type":          types.StringType,
	"payer_uins":        types.StringType,
	"owner_uins":        types.StringType,
	"consumption_types": types.StringType,
}

// BillingCostExplorerSummaryHeadDetailItemAttrTypes is the object type of the
// head_detail elements.
var BillingCostExplorerSummaryHeadDetailItemAttrTypes = map[string]attr.Type{
	"name": types.StringType,
}

// BillingCostExplorerSummaryHeaderAttrTypes is the object type of the header
// object.
var BillingCostExplorerSummaryHeaderAttrTypes = map[string]attr.Type{
	"head_detail": types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryHeadDetailItemAttrTypes}},
	"name":        types.StringType,
	"total":       types.StringType,
}

// BillingCostExplorerSummaryTimeDetailItemAttrTypes is the object type of the
// time_detail elements.
var BillingCostExplorerSummaryTimeDetailItemAttrTypes = map[string]attr.Type{
	"time":  types.StringType,
	"money": types.StringType,
}

// BillingCostExplorerSummaryDetailItemAttrTypes is the object type of the
// detail elements.
var BillingCostExplorerSummaryDetailItemAttrTypes = map[string]attr.Type{
	"name":        types.StringType,
	"total":       types.StringType,
	"time_detail": types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryTimeDetailItemAttrTypes}},
}

// BillingCostExplorerSummaryBusinessItemAttrTypes is the object type of the
// business elements.
var BillingCostExplorerSummaryBusinessItemAttrTypes = map[string]attr.Type{
	"business_code":      types.StringType,
	"business_code_name": types.StringType,
}

// BillingCostExplorerSummaryProjectItemAttrTypes is the object type of the
// project elements.
var BillingCostExplorerSummaryProjectItemAttrTypes = map[string]attr.Type{
	"project_id":   types.StringType,
	"project_name": types.StringType,
}

// BillingCostExplorerSummaryRegionItemAttrTypes is the object type of the
// region elements.
var BillingCostExplorerSummaryRegionItemAttrTypes = map[string]attr.Type{
	"region_id":   types.StringType,
	"region_name": types.StringType,
}

// BillingCostExplorerSummaryPayModeItemAttrTypes is the object type of the
// pay_mode elements.
var BillingCostExplorerSummaryPayModeItemAttrTypes = map[string]attr.Type{
	"pay_mode":      types.StringType,
	"pay_mode_name": types.StringType,
}

// BillingCostExplorerSummaryActionTypeItemAttrTypes is the object type of the
// action_type elements.
var BillingCostExplorerSummaryActionTypeItemAttrTypes = map[string]attr.Type{
	"action_type":      types.StringType,
	"action_type_name": types.StringType,
}

// BillingCostExplorerSummaryZoneItemAttrTypes is the object type of the zone
// elements.
var BillingCostExplorerSummaryZoneItemAttrTypes = map[string]attr.Type{
	"zone_id":   types.StringType,
	"zone_name": types.StringType,
}

// BillingCostExplorerSummaryOwnerUinItemAttrTypes is the object type of the
// owner_uin elements.
var BillingCostExplorerSummaryOwnerUinItemAttrTypes = map[string]attr.Type{
	"owner_uin": types.StringType,
}

// BillingCostExplorerSummaryAmountItemAttrTypes is the object type of the
// amount elements.
var BillingCostExplorerSummaryAmountItemAttrTypes = map[string]attr.Type{
	"key":     types.StringType,
	"display": types.Int64Type,
}

// BillingCostExplorerSummaryConditionValueAttrTypes is the object type of the
// condition_value object.
var BillingCostExplorerSummaryConditionValueAttrTypes = map[string]attr.Type{
	"business":    types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryBusinessItemAttrTypes}},
	"project":     types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryProjectItemAttrTypes}},
	"region":      types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryRegionItemAttrTypes}},
	"pay_mode":    types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryPayModeItemAttrTypes}},
	"action_type": types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryActionTypeItemAttrTypes}},
	"zone":        types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryZoneItemAttrTypes}},
	"owner_uin":   types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryOwnerUinItemAttrTypes}},
	"amount":      types.ListType{ElemType: types.ObjectType{AttrTypes: BillingCostExplorerSummaryAmountItemAttrTypes}},
}

// billingCostExplorerSummaryConditionsAttributes declares the schema of the
// conditions nested object.
var billingCostExplorerSummaryConditionsAttributes = map[string]schema.Attribute{
	"business_codes": schema.StringAttribute{
		Optional:    true,
		Description: "Product name code.",
	},
	"product_codes": schema.StringAttribute{
		Optional:    true,
		Description: "Subproduct name code.",
	},
	"component_code": schema.StringAttribute{
		Optional:    true,
		Description: "Component type code.",
	},
	"zone_ids": schema.StringAttribute{
		Optional:    true,
		Description: "Availability zone ID: The availability zone ID where the resource is located.",
	},
	"region_ids": schema.StringAttribute{
		Optional:    true,
		Description: "Region ID: Resource region ID.",
	},
	"project_ids": schema.StringAttribute{
		Optional:    true,
		Description: "Project ID: Project ID of the resource.",
	},
	"pay_modes": schema.StringAttribute{
		Optional:    true,
		Description: "Billing mode prePay (yearly/monthly subscription)/postPay (pay-as-you-go billing).",
	},
	"action_types": schema.StringAttribute{
		Optional:    true,
		Description: "Transaction type. Query transaction type (please use transaction type code as input parameter).",
	},
	"tags": schema.StringAttribute{
		Optional:    true,
		Description: "Cost allocation tag key and value.",
	},
	"fee_type": schema.StringAttribute{
		Optional:    true,
		Description: "Fee type. Query fee type (please use fee type code input parameter). The input parameter enumeration is as follows: cashPayAmount: Cash incentivePayAmount: Bonus voucherPayAmount: Coupon tax: tax amountBeforeTax: pre-tax price.",
	},
	"payer_uins": schema.StringAttribute{
		Optional:    true,
		Description: "User UIN for querying cost analysis data.",
	},
	"owner_uins": schema.StringAttribute{
		Optional:    true,
		Description: "User UIN for using resources.",
	},
	"consumption_types": schema.StringAttribute{
		Optional:    true,
		Description: "Consumption type. Query consumption type (please use consumption type code input parameter).",
	},
}

// billingCostExplorerSummaryHeaderAttributes declares the schema of the header
// nested object.
var billingCostExplorerSummaryHeaderAttributes = map[string]schema.Attribute{
	"head_detail": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Header date.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Computed:    true,
					Description: "Date.",
				},
			},
		},
	},
	"name": schema.StringAttribute{
		Computed:    true,
		Description: "Time.",
	},
	"total": schema.StringAttribute{
		Computed:    true,
		Description: "total.",
	},
}

// billingCostExplorerSummaryDetailAttributes declares the schema of the detail
// list elements.
var billingCostExplorerSummaryDetailAttributes = map[string]schema.Attribute{
	"name": schema.StringAttribute{
		Computed:    true,
		Description: "Time.",
	},
	"total": schema.StringAttribute{
		Computed:    true,
		Description: "Amount.",
	},
	"time_detail": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Date Detail Amount.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"time": schema.StringAttribute{
					Computed:    true,
					Description: "Date.",
				},
				"money": schema.StringAttribute{
					Computed:    true,
					Description: "Amount.",
				},
			},
		},
	},
}

// billingCostExplorerSummaryConditionValueAttributes declares the schema of
// the condition_value nested object.
var billingCostExplorerSummaryConditionValueAttributes = map[string]schema.Attribute{
	"business": schema.ListNestedAttribute{
		Computed:    true,
		Description: "product.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"business_code": schema.StringAttribute{
					Computed:    true,
					Description: "Product code.",
				},
				"business_code_name": schema.StringAttribute{
					Computed:    true,
					Description: "Product name.",
				},
			},
		},
	},
	"project": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Project.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"project_id": schema.StringAttribute{
					Computed:    true,
					Description: "Project ID.",
				},
				"project_name": schema.StringAttribute{
					Computed:    true,
					Description: "default project.",
				},
			},
		},
	},
	"region": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Region.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"region_id": schema.StringAttribute{
					Computed:    true,
					Description: "Region ID.",
				},
				"region_name": schema.StringAttribute{
					Computed:    true,
					Description: "Region name.",
				},
			},
		},
	},
	"pay_mode": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Billing mode.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"pay_mode": schema.StringAttribute{
					Computed:    true,
					Description: "Billing mode code.",
				},
				"pay_mode_name": schema.StringAttribute{
					Computed:    true,
					Description: "Billing mode Name.",
				},
			},
		},
	},
	"action_type": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Transaction type.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"action_type": schema.StringAttribute{
					Computed:    true,
					Description: "Transaction type code.",
				},
				"action_type_name": schema.StringAttribute{
					Computed:    true,
					Description: "Transaction type Name.",
				},
			},
		},
	},
	"zone": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Availability zone.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"zone_id": schema.StringAttribute{
					Computed:    true,
					Description: "AZ ID.",
				},
				"zone_name": schema.StringAttribute{
					Computed:    true,
					Description: "Available zone Name.",
				},
			},
		},
	},
	"owner_uin": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Resource owner Uin.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"owner_uin": schema.StringAttribute{
					Computed:    true,
					Description: "User uin.",
				},
			},
		},
	},
	"amount": schema.ListNestedAttribute{
		Computed:    true,
		Description: "Fee type.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"key": schema.StringAttribute{
					Computed:    true,
					Description: "Fee type.",
				},
				"display": schema.Int64Attribute{
					Computed:    true,
					Description: "Indicates whether to display.",
				},
			},
		},
	},
}

func (d *BillingCostExplorerSummaryDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_billing_cost_explorer_summary"
}

func (d *BillingCostExplorerSummaryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the cost explorer summary.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"begin_time": schema.StringAttribute{
				Required:    true,
				Description: "The start time of the period in the format of yyyy-mm-dd hh:ii:ss.",
			},
			"end_time": schema.StringAttribute{
				Required:    true,
				Description: "The end time of the period in the format of yyyy-mm-dd hh:ii:ss.",
			},
			"bill_type": schema.StringAttribute{
				Required:    true,
				Description: "Bill type: 1-cost bill, 2-consumption bill.",
			},
			"period_type": schema.StringAttribute{
				Required:    true,
				Description: "Statistical period: day-day, month-month.",
			},
			"dimensions": schema.StringAttribute{
				Required:    true,
				Description: "Classification dimension (data aggregation dimension). Query classification dimension. (Use classification dimension code input parameter.) Input parameter enumeration value:default = Total only feeType = Fee typebillType = Bill typebusiness = Product product = Sub-productregion=Region zone = Availability zoneactionType = Transaction typepayMode = Billing modetags = Tagproject = ProjectpayerUin = Payer accountownerUin = User account.",
			},
			"fee_type": schema.StringAttribute{
				Required:    true,
				Description: "Fee type: cost-discounted total cost, totalCost-original price cost.",
			},
			"tag_key_str": schema.StringAttribute{
				Optional:    true,
				Description: "Cost allocation tag key.",
			},
			"need_condition_value": schema.StringAttribute{
				Optional:    true,
				Description: "Whether the filter box is needed: 1- indicates it is needed, 0- indicates it is not needed. If it is not specified, it is not required by default.",
			},
			"conditions": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Filter parameters.",
				Attributes:  billingCostExplorerSummaryConditionsAttributes,
			},
			// ---- Query outputs: Computed ----
			// Outputs carry the resource data only — never a total_count
			// aggregate, never paging knobs.
			"header": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Header information.",
				Attributes:  billingCostExplorerSummaryHeaderAttributes,
			},
			"detail": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Data details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: billingCostExplorerSummaryDetailAttributes,
				},
			},
			"total_detail": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "data total.",
				Attributes:  billingCostExplorerSummaryDetailAttributes,
			},
			"condition_value": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "filtering box.",
				Attributes:  billingCostExplorerSummaryConditionValueAttributes,
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *BillingCostExplorerSummaryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config BillingCostExplorerSummaryDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCostExplorerSummaryRequest := billingv20180709.NewDescribeCostExplorerSummaryRequest()
	describeCostExplorerSummaryRequest.BeginTime = fwHelper.StringPointerFromValue(config.BeginTime)
	describeCostExplorerSummaryRequest.EndTime = fwHelper.StringPointerFromValue(config.EndTime)
	describeCostExplorerSummaryRequest.BillType = fwHelper.StringPointerFromValue(config.BillType)
	describeCostExplorerSummaryRequest.PeriodType = fwHelper.StringPointerFromValue(config.PeriodType)
	describeCostExplorerSummaryRequest.Dimensions = fwHelper.StringPointerFromValue(config.Dimensions)
	describeCostExplorerSummaryRequest.FeeType = fwHelper.StringPointerFromValue(config.FeeType)
	describeCostExplorerSummaryRequest.TagKeyStr = fwHelper.StringPointerFromValue(config.TagKeyStr)
	describeCostExplorerSummaryRequest.NeedConditionValue = fwHelper.StringPointerFromValue(config.NeedConditionValue)

	if !config.Conditions.IsNull() && !config.Conditions.IsUnknown() {
		var conditionsModel BillingCostExplorerSummaryConditionsModel
		resp.Diagnostics.Append(config.Conditions.As(ctx, &conditionsModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		describeCostExplorerSummaryRequest.Conditions = &billingv20180709.AnalyseConditions{
			BusinessCodes:    fwHelper.StringPointerFromValue(conditionsModel.BusinessCodes),
			ProductCodes:     fwHelper.StringPointerFromValue(conditionsModel.ProductCodes),
			ComponentCode:    fwHelper.StringPointerFromValue(conditionsModel.ComponentCode),
			ZoneIds:          fwHelper.StringPointerFromValue(conditionsModel.ZoneIds),
			RegionIds:        fwHelper.StringPointerFromValue(conditionsModel.RegionIds),
			ProjectIds:       fwHelper.StringPointerFromValue(conditionsModel.ProjectIds),
			PayModes:         fwHelper.StringPointerFromValue(conditionsModel.PayModes),
			ActionTypes:      fwHelper.StringPointerFromValue(conditionsModel.ActionTypes),
			Tags:             fwHelper.StringPointerFromValue(conditionsModel.Tags),
			FeeType:          fwHelper.StringPointerFromValue(conditionsModel.FeeType),
			PayerUins:        fwHelper.StringPointerFromValue(conditionsModel.PayerUins),
			OwnerUins:        fwHelper.StringPointerFromValue(conditionsModel.OwnerUins),
			ConsumptionTypes: fwHelper.StringPointerFromValue(conditionsModel.ConsumptionTypes),
		}
	}

	service := NewBillingService(d.Client())

	// The service method pages internally and returns every detail together
	// with the summary-level header, total detail and condition value.
	summary, err := service.DescribeCostExplorerSummary(ctx, describeCostExplorerSummaryRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying billing cost explorer summary",
			fmt.Sprintf("DescribeCostExplorerSummary failed: %v", err),
		)

		return
	}

	header, diags := flattenBillingCostExplorerSummaryHeader(ctx, summary.Header)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	detail, diags := flattenBillingCostExplorerSummaryDetails(ctx, summary.Detail)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	totalDetail, diags := flattenBillingCostExplorerSummaryDetailObject(ctx, summary.TotalDetail)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	conditionValue, diags := flattenBillingCostExplorerSummaryConditionValue(ctx, summary.ConditionValue)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Header = header
	config.Detail = detail
	config.TotalDetail = totalDetail
	config.ConditionValue = conditionValue

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenBillingCostExplorerSummaryHeader converts the SDK header object into
// a framework object; an absent object is recorded as null.
func flattenBillingCostExplorerSummaryHeader(ctx context.Context, header *billingv20180709.AnalyseHeaderDetail) (types.Object, diag.Diagnostics) {
	if header == nil {
		return types.ObjectNull(BillingCostExplorerSummaryHeaderAttrTypes), nil
	}

	headDetails := make([]BillingCostExplorerSummaryHeadDetailItemModel, 0, len(header.HeadDetail))
	for _, item := range header.HeadDetail {
		if item == nil {
			continue
		}

		headDetails = append(headDetails, BillingCostExplorerSummaryHeadDetailItemModel{
			Name: fwHelper.StringPointerValueOrNull(item.Name),
		})
	}

	headDetailList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryHeadDetailItemAttrTypes}, headDetails)
	if diags.HasError() {
		return types.ObjectNull(BillingCostExplorerSummaryHeaderAttrTypes), diags
	}

	model := BillingCostExplorerSummaryHeaderModel{
		HeadDetail: headDetailList,
		Name:       fwHelper.StringPointerValueOrNull(header.Name),
		Total:      fwHelper.StringPointerValueOrNull(header.Total),
	}

	object, objectDiags := types.ObjectValueFrom(ctx, BillingCostExplorerSummaryHeaderAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenBillingCostExplorerSummaryTimeDetails converts the SDK time detail
// slice into a framework list; an empty result is an empty list.
func flattenBillingCostExplorerSummaryTimeDetails(ctx context.Context, timeDetails []*billingv20180709.AnalyseTimeDetail) (types.List, diag.Diagnostics) {
	items := make([]BillingCostExplorerSummaryTimeDetailItemModel, 0, len(timeDetails))
	for _, item := range timeDetails {
		if item == nil {
			continue
		}

		items = append(items, BillingCostExplorerSummaryTimeDetailItemModel{
			Time:  fwHelper.StringPointerValueOrNull(item.Time),
			Money: fwHelper.StringPointerValueOrNull(item.Money),
		})
	}

	return types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryTimeDetailItemAttrTypes}, items)
}

// flattenBillingCostExplorerSummaryDetails converts the SDK detail slice into
// a framework list; an empty result is a genuinely empty list.
func flattenBillingCostExplorerSummaryDetails(ctx context.Context, details []*billingv20180709.AnalyseDetail) (types.List, diag.Diagnostics) {
	items := make([]BillingCostExplorerSummaryDetailItemModel, 0, len(details))
	var diags diag.Diagnostics
	for _, item := range details {
		if item == nil {
			continue
		}

		timeDetailList, timeDetailDiags := flattenBillingCostExplorerSummaryTimeDetails(ctx, item.TimeDetail)
		diags.Append(timeDetailDiags...)
		if diags.HasError() {
			break
		}

		items = append(items, BillingCostExplorerSummaryDetailItemModel{
			Name:       fwHelper.StringPointerValueOrNull(item.Name),
			Total:      fwHelper.StringPointerValueOrNull(item.Total),
			TimeDetail: timeDetailList,
		})
	}

	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: BillingCostExplorerSummaryDetailItemAttrTypes}), diags
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryDetailItemAttrTypes}, items)
	diags.Append(listDiags...)

	return list, diags
}

// flattenBillingCostExplorerSummaryDetailObject converts a single SDK detail
// object into a framework object; an absent object is recorded as null.
func flattenBillingCostExplorerSummaryDetailObject(ctx context.Context, detail *billingv20180709.AnalyseDetail) (types.Object, diag.Diagnostics) {
	if detail == nil {
		return types.ObjectNull(BillingCostExplorerSummaryDetailItemAttrTypes), nil
	}

	timeDetailList, diags := flattenBillingCostExplorerSummaryTimeDetails(ctx, detail.TimeDetail)
	if diags.HasError() {
		return types.ObjectNull(BillingCostExplorerSummaryDetailItemAttrTypes), diags
	}

	model := BillingCostExplorerSummaryDetailItemModel{
		Name:       fwHelper.StringPointerValueOrNull(detail.Name),
		Total:      fwHelper.StringPointerValueOrNull(detail.Total),
		TimeDetail: timeDetailList,
	}

	object, objectDiags := types.ObjectValueFrom(ctx, BillingCostExplorerSummaryDetailItemAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenBillingCostExplorerSummaryConditionValue converts the SDK condition
// value object into a framework object; an absent object is recorded as null.
func flattenBillingCostExplorerSummaryConditionValue(ctx context.Context, conditionValue *billingv20180709.AnalyseConditionDetail) (types.Object, diag.Diagnostics) {
	if conditionValue == nil {
		return types.ObjectNull(BillingCostExplorerSummaryConditionValueAttrTypes), nil
	}

	var diags diag.Diagnostics

	business := make([]BillingCostExplorerSummaryBusinessItemModel, 0, len(conditionValue.Business))
	for _, item := range conditionValue.Business {
		if item == nil {
			continue
		}

		business = append(business, BillingCostExplorerSummaryBusinessItemModel{
			BusinessCode:     fwHelper.StringPointerValueOrNull(item.BusinessCode),
			BusinessCodeName: fwHelper.StringPointerValueOrNull(item.BusinessCodeName),
		})
	}
	businessList, businessDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryBusinessItemAttrTypes}, business)
	diags.Append(businessDiags...)

	project := make([]BillingCostExplorerSummaryProjectItemModel, 0, len(conditionValue.Project))
	for _, item := range conditionValue.Project {
		if item == nil {
			continue
		}

		project = append(project, BillingCostExplorerSummaryProjectItemModel{
			ProjectId:   fwHelper.StringPointerValueOrNull(item.ProjectId),
			ProjectName: fwHelper.StringPointerValueOrNull(item.ProjectName),
		})
	}
	projectList, projectDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryProjectItemAttrTypes}, project)
	diags.Append(projectDiags...)

	region := make([]BillingCostExplorerSummaryRegionItemModel, 0, len(conditionValue.Region))
	for _, item := range conditionValue.Region {
		if item == nil {
			continue
		}

		region = append(region, BillingCostExplorerSummaryRegionItemModel{
			RegionId:   fwHelper.StringPointerValueOrNull(item.RegionId),
			RegionName: fwHelper.StringPointerValueOrNull(item.RegionName),
		})
	}
	regionList, regionDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryRegionItemAttrTypes}, region)
	diags.Append(regionDiags...)

	payMode := make([]BillingCostExplorerSummaryPayModeItemModel, 0, len(conditionValue.PayMode))
	for _, item := range conditionValue.PayMode {
		if item == nil {
			continue
		}

		payMode = append(payMode, BillingCostExplorerSummaryPayModeItemModel{
			PayMode:     fwHelper.StringPointerValueOrNull(item.PayMode),
			PayModeName: fwHelper.StringPointerValueOrNull(item.PayModeName),
		})
	}
	payModeList, payModeDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryPayModeItemAttrTypes}, payMode)
	diags.Append(payModeDiags...)

	actionType := make([]BillingCostExplorerSummaryActionTypeItemModel, 0, len(conditionValue.ActionType))
	for _, item := range conditionValue.ActionType {
		if item == nil {
			continue
		}

		actionType = append(actionType, BillingCostExplorerSummaryActionTypeItemModel{
			ActionType:     fwHelper.StringPointerValueOrNull(item.ActionType),
			ActionTypeName: fwHelper.StringPointerValueOrNull(item.ActionTypeName),
		})
	}
	actionTypeList, actionTypeDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryActionTypeItemAttrTypes}, actionType)
	diags.Append(actionTypeDiags...)

	zone := make([]BillingCostExplorerSummaryZoneItemModel, 0, len(conditionValue.Zone))
	for _, item := range conditionValue.Zone {
		if item == nil {
			continue
		}

		zone = append(zone, BillingCostExplorerSummaryZoneItemModel{
			ZoneId:   fwHelper.StringPointerValueOrNull(item.ZoneId),
			ZoneName: fwHelper.StringPointerValueOrNull(item.ZoneName),
		})
	}
	zoneList, zoneDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryZoneItemAttrTypes}, zone)
	diags.Append(zoneDiags...)

	ownerUin := make([]BillingCostExplorerSummaryOwnerUinItemModel, 0, len(conditionValue.OwnerUin))
	for _, item := range conditionValue.OwnerUin {
		if item == nil {
			continue
		}

		ownerUin = append(ownerUin, BillingCostExplorerSummaryOwnerUinItemModel{
			OwnerUin: fwHelper.StringPointerValueOrNull(item.OwnerUin),
		})
	}
	ownerUinList, ownerUinDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryOwnerUinItemAttrTypes}, ownerUin)
	diags.Append(ownerUinDiags...)

	amount := make([]BillingCostExplorerSummaryAmountItemModel, 0, len(conditionValue.Amount))
	for _, item := range conditionValue.Amount {
		if item == nil {
			continue
		}

		amount = append(amount, BillingCostExplorerSummaryAmountItemModel{
			Key:     fwHelper.StringPointerValueOrNull(item.Key),
			Display: fwHelper.Int64ValueOrNull(item.Display),
		})
	}
	amountList, amountDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: BillingCostExplorerSummaryAmountItemAttrTypes}, amount)
	diags.Append(amountDiags...)

	if diags.HasError() {
		return types.ObjectNull(BillingCostExplorerSummaryConditionValueAttrTypes), diags
	}

	model := BillingCostExplorerSummaryConditionValueModel{
		Business:   businessList,
		Project:    projectList,
		Region:     regionList,
		PayMode:    payModeList,
		ActionType: actionTypeList,
		Zone:       zoneList,
		OwnerUin:   ownerUinList,
		Amount:     amountList,
	}

	object, objectDiags := types.ObjectValueFrom(ctx, BillingCostExplorerSummaryConditionValueAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}
