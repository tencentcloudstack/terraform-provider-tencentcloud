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

var _ datasource.DataSourceWithConfigure = &CsipLogAnalysisKafkaInstancesDataSource{}

// NewCsipLogAnalysisKafkaInstancesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipLogAnalysisKafkaInstancesDataSource() datasource.DataSource {
	return &CsipLogAnalysisKafkaInstancesDataSource{}
}

// CsipLogAnalysisKafkaInstancesDataSource implements datasource.DataSource
// for tencentcloud_csip_log_analysis_kafka_instances.
type CsipLogAnalysisKafkaInstancesDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipLogAnalysisKafkaInstancesDataSourceModel maps the schema attributes.
type CsipLogAnalysisKafkaInstancesDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	CkafkaUin types.String `tfsdk:"ckafka_uin"`
	MemberId  types.List   `tfsdk:"member_id"`
	Data      types.List   `tfsdk:"data"`
}

// CsipLogAnalysisKafkaInstanceItemModel is the element type of data.
type CsipLogAnalysisKafkaInstanceItemModel struct {
	Instance     types.String `tfsdk:"instance"`
	InstanceName types.String `tfsdk:"instance_name"`
	RegionId     types.String `tfsdk:"region_id"`
}

// CsipLogAnalysisKafkaInstanceItemAttrTypes is the object type of the data
// elements.
var CsipLogAnalysisKafkaInstanceItemAttrTypes = map[string]attr.Type{
	"instance":      types.StringType,
	"instance_name": types.StringType,
	"region_id":     types.StringType,
}

func (d *CsipLogAnalysisKafkaInstancesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_log_analysis_kafka_instances"
}

func (d *CsipLogAnalysisKafkaInstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of running CKafka instances under log analysis.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"ckafka_uin": schema.StringAttribute{
				Required:    true,
				Description: "UIN of the account that owns the CKafka resource. When called by the current account, it must be consistent with the login account UIN.",
			},
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member ID of the organization account.",
			},
			// ---- Query outputs: Computed ----
			"data": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of running CKafka instances, returned in aggregate by region query results.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"instance": schema.StringAttribute{
							Computed:    true,
							Description: "CKafka instance ID.",
						},
						"instance_name": schema.StringAttribute{
							Computed:    true,
							Description: "CKafka instance name.",
						},
						"region_id": schema.StringAttribute{
							Computed:    true,
							Description: "Region ID of the CKafka instance, for example ap-guangzhou.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipLogAnalysisKafkaInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipLogAnalysisKafkaInstancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogAnalysisKafkaInstancesRequest := csipv20221121.NewDescribeLogAnalysisKafkaInstancesRequest()
	describeLogAnalysisKafkaInstancesRequest.CkafkaUin = fwHelper.StringPointerFromValue(config.CkafkaUin)
	describeLogAnalysisKafkaInstancesRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(d.Client())

	instances, err := service.DescribeLogAnalysisKafkaInstances(ctx, describeLogAnalysisKafkaInstancesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP log analysis Kafka instances",
			fmt.Sprintf("DescribeLogAnalysisKafkaInstances failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CsipLogAnalysisKafkaInstanceItemModel, 0, len(instances))
	for _, item := range instances {
		if item == nil {
			continue
		}

		items = append(items, CsipLogAnalysisKafkaInstanceItemModel{
			Instance:     types.StringPointerValue(item.Instance),
			InstanceName: types.StringPointerValue(item.InstanceName),
			RegionId:     types.StringPointerValue(item.RegionId),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisKafkaInstanceItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.Data = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
