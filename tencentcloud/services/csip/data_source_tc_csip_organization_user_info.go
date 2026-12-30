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

var _ datasource.DataSourceWithConfigure = &CsipOrganizationUserInfoDataSource{}

// NewCsipOrganizationUserInfoDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipOrganizationUserInfoDataSource() datasource.DataSource {
	return &CsipOrganizationUserInfoDataSource{}
}

// CsipOrganizationUserInfoDataSource implements datasource.DataSource for
// tencentcloud_csip_organization_user_info.
type CsipOrganizationUserInfoDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipOrganizationUserInfoDataSourceModel maps the schema attributes.
type CsipOrganizationUserInfoDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	MemberId        types.List   `tfsdk:"member_id"`
	NotSupportCloud types.Bool   `tfsdk:"not_support_cloud"`
	Order           types.String `tfsdk:"order"`
	By              types.String `tfsdk:"by"`
	Filters         types.List   `tfsdk:"filters"`
	StartTime       types.String `tfsdk:"start_time"`
	EndTime         types.String `tfsdk:"end_time"`
	Data            types.List   `tfsdk:"data"`
	JoinTypeLst     types.List   `tfsdk:"join_type_lst"`
	CloudTypeLst    types.List   `tfsdk:"cloud_type_lst"`
}

// CsipOrganizationUserInfoFilterModel is the element type of filters.
type CsipOrganizationUserInfoFilterModel struct {
	Name         types.String `tfsdk:"name"`
	Values       types.List   `tfsdk:"values"`
	OperatorType types.Int64  `tfsdk:"operator_type"`
}

// CsipOrganizationUserInfoItemModel is the element type of data.
type CsipOrganizationUserInfoItemModel struct {
	Uin            types.String `tfsdk:"uin"`
	NickName       types.String `tfsdk:"nick_name"`
	NodeName       types.String `tfsdk:"node_name"`
	AssetCount     types.Int64  `tfsdk:"asset_count"`
	RiskCount      types.Int64  `tfsdk:"risk_count"`
	AttackCount    types.Int64  `tfsdk:"attack_count"`
	Role           types.String `tfsdk:"role"`
	MemberId       types.String `tfsdk:"member_id"`
	AppId          types.String `tfsdk:"app_id"`
	JoinType       types.String `tfsdk:"join_type"`
	CfwProtect     types.String `tfsdk:"cfw_protect"`
	WafProtect     types.String `tfsdk:"waf_protect"`
	CwpProtect     types.String `tfsdk:"cwp_protect"`
	Enable         types.Int64  `tfsdk:"enable"`
	CsipProtect    types.String `tfsdk:"csip_protect"`
	QuotaConsumer  types.Int64  `tfsdk:"quota_consumer"`
	CloudType      types.Int64  `tfsdk:"cloud_type"`
	SyncFrequency  types.Int64  `tfsdk:"sync_frequency"`
	IsExpired      types.Bool   `tfsdk:"is_expired"`
	PermissionList types.List   `tfsdk:"permission_list"`
	AuthType       types.Int64  `tfsdk:"auth_type"`
	TcMemberType   types.Int64  `tfsdk:"tc_member_type"`
	SubUserCount   types.Int64  `tfsdk:"sub_user_count"`
	JoinTypeInfo   types.String `tfsdk:"join_type_info"`
	SharedModules  types.List   `tfsdk:"shared_modules"`
	SecurityScore  types.Int64  `tfsdk:"security_score"`
}

// CsipOrganizationUserInfoItemAttrTypes is the object type of the data
// elements.
var CsipOrganizationUserInfoItemAttrTypes = map[string]attr.Type{
	"uin":             types.StringType,
	"nick_name":       types.StringType,
	"node_name":       types.StringType,
	"asset_count":     types.Int64Type,
	"risk_count":      types.Int64Type,
	"attack_count":    types.Int64Type,
	"role":            types.StringType,
	"member_id":       types.StringType,
	"app_id":          types.StringType,
	"join_type":       types.StringType,
	"cfw_protect":     types.StringType,
	"waf_protect":     types.StringType,
	"cwp_protect":     types.StringType,
	"enable":          types.Int64Type,
	"csip_protect":    types.StringType,
	"quota_consumer":  types.Int64Type,
	"cloud_type":      types.Int64Type,
	"sync_frequency":  types.Int64Type,
	"is_expired":      types.BoolType,
	"permission_list": types.ListType{ElemType: types.StringType},
	"auth_type":       types.Int64Type,
	"tc_member_type":  types.Int64Type,
	"sub_user_count":  types.Int64Type,
	"join_type_info":  types.StringType,
	"shared_modules":  types.ListType{ElemType: types.StringType},
	"security_score":  types.Int64Type,
}

// CsipOrganizationUserInfoEnumItemModel is the element type of join_type_lst
// and cloud_type_lst (the shared FilterDataObject shape).
type CsipOrganizationUserInfoEnumItemModel struct {
	Text  types.String `tfsdk:"text"`
	Value types.String `tfsdk:"value"`
}

// CsipOrganizationUserInfoEnumItemAttrTypes is the object type of the
// join_type_lst and cloud_type_lst elements.
var CsipOrganizationUserInfoEnumItemAttrTypes = map[string]attr.Type{
	"text":  types.StringType,
	"value": types.StringType,
}

func (d *CsipOrganizationUserInfoDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_organization_user_info"
}

func (d *CsipOrganizationUserInfoDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of organization account users.",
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
			"not_support_cloud": schema.BoolAttribute{
				Optional:    true,
				Description: "Do not support multi-cloud.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort in ascending or descending order, asc for ascending and desc for descending.",
			},
			"by": schema.StringAttribute{
				Optional:    true,
				Description: "Field to sort by.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Columns and contents to filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Item to filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Values to filter.",
						},
						"operator_type": schema.Int64Attribute{
							Optional: true,
							Description: "Middle-platform definition: 1 equal to, 2 greater than, 3 less than, 4 greater than or equal to, 5 less than or equal to, 6 not equal to, " +
								"9 fuzzy match, 13 non-fuzzy match, 14 bitwise AND. Fill in 7 for exact match and 9 for fuzzy match.",
						},
					},
				},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Can be left empty; the query time used by logs.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Can be left empty; the query time used by logs.",
			},
			// ---- Query outputs: Computed ----
			"data": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of organization users.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uin": schema.StringAttribute{
							Computed:    true,
							Description: "Member account Uin.",
						},
						"nick_name": schema.StringAttribute{
							Computed:    true,
							Description: "Member account name.",
						},
						"node_name": schema.StringAttribute{
							Computed:    true,
							Description: "Department node name, the department the account belongs to.",
						},
						"asset_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of assets.",
						},
						"risk_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of risks.",
						},
						"attack_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of attacks.",
						},
						"role": schema.StringAttribute{
							Computed:    true,
							Description: "Member/Admin/; member or administrator.",
						},
						"member_id": schema.StringAttribute{
							Computed:    true,
							Description: "Member account ID.",
						},
						"app_id": schema.StringAttribute{
							Computed:    true,
							Description: "Member account AppId.",
						},
						"join_type": schema.StringAttribute{
							Computed:    true,
							Description: "How the account joined, create/invite.",
						},
						"cfw_protect": schema.StringAttribute{
							Computed:    true,
							Description: "Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.",
						},
						"waf_protect": schema.StringAttribute{
							Computed:    true,
							Description: "Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.",
						},
						"cwp_protect": schema.StringAttribute{
							Computed:    true,
							Description: "Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.",
						},
						"enable": schema.Int64Attribute{
							Computed:    true,
							Description: "1 enabled, 0 not enabled.",
						},
						"csip_protect": schema.StringAttribute{
							Computed: true,
							Description: "\"Free\" // free edition, \"Advanced\" // advanced edition, \"Enterprise\" // enterprise edition, " +
								"\"Ultimate\" // flagship edition.",
						},
						"quota_consumer": schema.Int64Attribute{
							Computed:    true,
							Description: "1 means quota consumer.",
						},
						"cloud_type": schema.Int64Attribute{
							Computed:    true,
							Description: "Account type, 0 for Tencent Cloud account, 1 for AWS account.",
						},
						"sync_frequency": schema.Int64Attribute{
							Computed:    true,
							Description: "0 is the default value, 1 is 10 minutes, 2 is 1 hour, 3 is 24 hours.",
						},
						"is_expired": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the multi-cloud account has expired.",
						},
						"permission_list": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Permission list of the multi-cloud account.",
						},
						"auth_type": schema.Int64Attribute{
							Computed: true,
							Description: "Account permission type. Enumerated values: 1: authentication type - root account AKSK; 2: authentication type - sub-account AKSK; " +
								"3: authentication type - role.",
						},
						"tc_member_type": schema.Int64Attribute{
							Computed:    true,
							Description: "0 Tencent Cloud organization account, 1 Tencent Cloud connected account, 2 non-Tencent Cloud.",
						},
						"sub_user_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of sub-accounts.",
						},
						"join_type_info": schema.StringAttribute{
							Computed:    true,
							Description: "Detailed join information.",
						},
						"shared_modules": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of shared modules.",
						},
						"security_score": schema.Int64Attribute{
							Computed:    true,
							Description: "Security score.",
						},
					},
				},
			},
			"join_type_lst": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Join type enum.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Chinese translation.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "English translation.",
						},
					},
				},
			},
			"cloud_type_lst": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Cloud vendor enum.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"text": schema.StringAttribute{
							Computed:    true,
							Description: "Chinese translation.",
						},
						"value": schema.StringAttribute{
							Computed:    true,
							Description: "English translation.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipOrganizationUserInfoDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipOrganizationUserInfoDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeOrganizationUserInfoRequest := csipv20221121.NewDescribeOrganizationUserInfoRequest()

	if !config.MemberId.IsNull() && !config.MemberId.IsUnknown() {
		describeOrganizationUserInfoRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !config.NotSupportCloud.IsNull() && !config.NotSupportCloud.IsUnknown() {
		describeOrganizationUserInfoRequest.NotSupportCloud = fwHelper.BoolPointerFromValue(config.NotSupportCloud)
	}

	filter := &csipv20221121.Filter{}
	hasFilter := false
	if !config.Order.IsNull() && !config.Order.IsUnknown() {
		filter.Order = config.Order.ValueStringPointer()
		hasFilter = true
	}
	if !config.By.IsNull() && !config.By.IsUnknown() {
		filter.By = config.By.ValueStringPointer()
		hasFilter = true
	}
	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []CsipOrganizationUserInfoFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*csipv20221121.WhereFilter, 0, len(filterModels))
		for _, fm := range filterModels {
			filterItem := &csipv20221121.WhereFilter{
				Name: fm.Name.ValueStringPointer(),
			}
			if !fm.Values.IsNull() && !fm.Values.IsUnknown() {
				filterItem.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
				if resp.Diagnostics.HasError() {
					return
				}
			}
			if !fm.OperatorType.IsNull() && !fm.OperatorType.IsUnknown() {
				filterItem.OperatorType = fwHelper.Int64PointerFromValue(fm.OperatorType)
			}
			filters = append(filters, filterItem)
		}
		filter.Filters = filters
		hasFilter = true
	}
	if !config.StartTime.IsNull() && !config.StartTime.IsUnknown() {
		filter.StartTime = config.StartTime.ValueStringPointer()
		hasFilter = true
	}
	if !config.EndTime.IsNull() && !config.EndTime.IsUnknown() {
		filter.EndTime = config.EndTime.ValueStringPointer()
		hasFilter = true
	}
	if hasFilter {
		describeOrganizationUserInfoRequest.Filter = filter
	}

	service := NewCsipService(d.Client())

	// The service method pages internally (Filter.Offset/Filter.Limit); this
	// file never loops by itself and never surfaces the total count.
	dataList, joinTypeList, cloudTypeList, err := service.DescribeOrganizationUserInfo(ctx, describeOrganizationUserInfoRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP organization user info",
			fmt.Sprintf("DescribeOrganizationUserInfo failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	dataItems := make([]CsipOrganizationUserInfoItemModel, 0, len(dataList))
	for _, item := range dataList {
		if item == nil {
			continue
		}

		dataItems = append(dataItems, CsipOrganizationUserInfoItemModel{
			Uin:            types.StringPointerValue(item.Uin),
			NickName:       types.StringPointerValue(item.NickName),
			NodeName:       types.StringPointerValue(item.NodeName),
			AssetCount:     fwHelper.Int64ValueOrNull(item.AssetCount),
			RiskCount:      fwHelper.Int64ValueOrNull(item.RiskCount),
			AttackCount:    fwHelper.Int64ValueOrNull(item.AttackCount),
			Role:           types.StringPointerValue(item.Role),
			MemberId:       types.StringPointerValue(item.MemberId),
			AppId:          types.StringPointerValue(item.AppId),
			JoinType:       types.StringPointerValue(item.JoinType),
			CfwProtect:     types.StringPointerValue(item.CFWProtect),
			WafProtect:     types.StringPointerValue(item.WAFProtect),
			CwpProtect:     types.StringPointerValue(item.CWPProtect),
			Enable:         fwHelper.Int64ValueOrNull(item.Enable),
			CsipProtect:    types.StringPointerValue(item.CSIPProtect),
			QuotaConsumer:  fwHelper.Int64ValueOrNull(item.QuotaConsumer),
			CloudType:      fwHelper.Int64ValueOrNull(item.CloudType),
			SyncFrequency:  fwHelper.Int64ValueOrNull(item.SyncFrequency),
			IsExpired:      fwHelper.BoolValueOrNull(item.IsExpired),
			PermissionList: fwHelper.ListFromPointers(ctx, types.StringType, item.PermissionList, &resp.Diagnostics),
			AuthType:       fwHelper.Int64ValueOrNull(item.AuthType),
			TcMemberType:   fwHelper.Int64ValueOrNull(item.TcMemberType),
			SubUserCount:   fwHelper.Int64ValueOrNull(item.SubUserCount),
			JoinTypeInfo:   types.StringPointerValue(item.JoinTypeInfo),
			SharedModules:  fwHelper.ListFromPointers(ctx, types.StringType, item.SharedModules, &resp.Diagnostics),
			SecurityScore:  fwHelper.Int64ValueOrNull(item.SecurityScore),
		})
		if resp.Diagnostics.HasError() {
			return
		}
	}

	dataListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipOrganizationUserInfoItemAttrTypes}, dataItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.Data = dataListValue

	joinTypeItems := make([]CsipOrganizationUserInfoEnumItemModel, 0, len(joinTypeList))
	for _, item := range joinTypeList {
		if item == nil {
			continue
		}

		joinTypeItems = append(joinTypeItems, CsipOrganizationUserInfoEnumItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
		})
	}

	joinTypeListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipOrganizationUserInfoEnumItemAttrTypes}, joinTypeItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.JoinTypeLst = joinTypeListValue

	cloudTypeItems := make([]CsipOrganizationUserInfoEnumItemModel, 0, len(cloudTypeList))
	for _, item := range cloudTypeList {
		if item == nil {
			continue
		}

		cloudTypeItems = append(cloudTypeItems, CsipOrganizationUserInfoEnumItemModel{
			Text:  types.StringPointerValue(item.Text),
			Value: types.StringPointerValue(item.Value),
		})
	}

	cloudTypeListValue, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipOrganizationUserInfoEnumItemAttrTypes}, cloudTypeItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.CloudTypeLst = cloudTypeListValue

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
