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

var _ datasource.DataSourceWithConfigure = &CsipLogAnalysisKafkaRoutersDataSource{}

// NewCsipLogAnalysisKafkaRoutersDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipLogAnalysisKafkaRoutersDataSource() datasource.DataSource {
	return &CsipLogAnalysisKafkaRoutersDataSource{}
}

// CsipLogAnalysisKafkaRoutersDataSource implements datasource.DataSource for
// tencentcloud_csip_log_analysis_kafka_routers.
type CsipLogAnalysisKafkaRoutersDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipLogAnalysisKafkaRoutersDataSourceModel maps the schema attributes.
type CsipLogAnalysisKafkaRoutersDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	RegionId  types.String `tfsdk:"region_id"`
	Instance  types.String `tfsdk:"instance"`
	CkafkaUin types.String `tfsdk:"ckafka_uin"`
	MemberId  types.List   `tfsdk:"member_id"`
	Data      types.List   `tfsdk:"data"`
	RequestId types.String `tfsdk:"request_id"`
}

// CsipLogAnalysisKafkaRouterItemModel is the element type of data.
type CsipLogAnalysisKafkaRouterItemModel struct {
	AccessMethod types.Int64 `tfsdk:"access_method"`
	VipList      types.List  `tfsdk:"vip_list"`
}

// CsipLogAnalysisKafkaRouterItemAttrTypes is the object type of the data
// elements.
var CsipLogAnalysisKafkaRouterItemAttrTypes = map[string]attr.Type{
	"access_method": types.Int64Type,
	"vip_list":      types.ListType{ElemType: types.ObjectType{AttrTypes: CsipLogAnalysisKafkaRouterVipItemAttrTypes}},
}

// CsipLogAnalysisKafkaRouterVipItemModel is the element type of vip_list.
type CsipLogAnalysisKafkaRouterVipItemModel struct {
	Vip       types.String `tfsdk:"vip"`
	HasPwd    types.Int64  `tfsdk:"has_pwd"`
	EnableSsl types.Int64  `tfsdk:"enable_ssl"`
}

// CsipLogAnalysisKafkaRouterVipItemAttrTypes is the object type of the
// vip_list elements.
var CsipLogAnalysisKafkaRouterVipItemAttrTypes = map[string]attr.Type{
	"vip":        types.StringType,
	"has_pwd":    types.Int64Type,
	"enable_ssl": types.Int64Type,
}

func (d *CsipLogAnalysisKafkaRoutersDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_log_analysis_kafka_routers"
}

func (d *CsipLogAnalysisKafkaRoutersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the CKafka routers of a CSIP log analysis CKafka instance.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"region_id": schema.StringAttribute{
				Required:    true,
				Description: "Region ID of the CKafka instance, for example ap-guangzhou.",
			},
			"instance": schema.StringAttribute{
				Required:    true,
				Description: "ID of the CKafka instance whose routers are queried, for example ckafka-7ghz3q2m.",
			},
			"ckafka_uin": schema.StringAttribute{
				Required:    true,
				Description: "UIN of the account that owns the CKafka resource. When called by the current account it must match the login account UIN.",
			},
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member IDs of the organization account.",
			},
			// ---- Query outputs: Computed ----
			"data": schema.ListNestedAttribute{
				Computed:    true,
				Description: "CKafka router configurations returned for the three access methods: public domain, support environment and VPC internal route.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"access_method": schema.Int64Attribute{
							Computed:    true,
							Description: "CKafka access method. Valid values: 1: public domain access; 2: support environment access; 4: VPC internal route access.",
						},
						"vip_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of CKafka access addresses for this access method.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"vip": schema.StringAttribute{
										Computed:    true,
										Description: "CKafka access address, in the format of domain or IP plus port, for example kafka.example.com:9092.",
									},
									"has_pwd": schema.Int64Attribute{
										Computed:    true,
										Description: "Whether password authentication is required. Valid values: 0: no password required; 1: password required.",
									},
									"enable_ssl": schema.Int64Attribute{
										Computed:    true,
										Description: "Whether SSL is enabled. Valid values: 0: not enabled; 1: enabled.",
									},
								},
							},
						},
					},
				},
			},
			"request_id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique request ID, returned by the server on every request (if the request failed to reach the server for other reasons, no RequestId is returned for that request). This RequestId must be provided when locating the problem.",
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipLogAnalysisKafkaRoutersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipLogAnalysisKafkaRoutersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogAnalysisKafkaRoutersRequest := csipv20221121.NewDescribeLogAnalysisKafkaRoutersRequest()
	describeLogAnalysisKafkaRoutersRequest.RegionId = fwHelper.StringPointerFromValue(config.RegionId)
	describeLogAnalysisKafkaRoutersRequest.Instance = fwHelper.StringPointerFromValue(config.Instance)
	describeLogAnalysisKafkaRoutersRequest.CkafkaUin = fwHelper.StringPointerFromValue(config.CkafkaUin)
	describeLogAnalysisKafkaRoutersRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(d.Client())

	routers, requestId, err := service.DescribeLogAnalysisKafkaRouters(ctx, describeLogAnalysisKafkaRoutersRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP log analysis Kafka routers",
			fmt.Sprintf("DescribeLogAnalysisKafkaRouters failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CsipLogAnalysisKafkaRouterItemModel, 0, len(routers))
	for _, item := range routers {
		if item == nil {
			continue
		}

		vipList := types.ListNull(types.ObjectType{AttrTypes: CsipLogAnalysisKafkaRouterVipItemAttrTypes})
		if item.VipList != nil {
			vips := make([]CsipLogAnalysisKafkaRouterVipItemModel, 0, len(item.VipList))
			for _, vip := range item.VipList {
				if vip == nil {
					continue
				}

				vips = append(vips, CsipLogAnalysisKafkaRouterVipItemModel{
					Vip:       types.StringPointerValue(vip.Vip),
					HasPwd:    fwHelper.Int64ValueOrNull(vip.HasPwd),
					EnableSsl: fwHelper.Int64ValueOrNull(vip.EnableSSL),
				})
			}

			list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisKafkaRouterVipItemAttrTypes}, vips)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			vipList = list
		}

		items = append(items, CsipLogAnalysisKafkaRouterItemModel{
			AccessMethod: fwHelper.Int64ValueOrNull(item.AccessMethod),
			VipList:      vipList,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisKafkaRouterItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Data = list
	config.RequestId = types.StringPointerValue(requestId)

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
