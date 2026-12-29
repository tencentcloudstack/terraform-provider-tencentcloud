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

var _ datasource.DataSourceWithConfigure = &CsipLogAnalysisKafkaTopicsDataSource{}

// NewCsipLogAnalysisKafkaTopicsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipLogAnalysisKafkaTopicsDataSource() datasource.DataSource {
	return &CsipLogAnalysisKafkaTopicsDataSource{}
}

// CsipLogAnalysisKafkaTopicsDataSource implements datasource.DataSource for
// tencentcloud_csip_log_analysis_kafka_topics.
type CsipLogAnalysisKafkaTopicsDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipLogAnalysisKafkaTopicsDataSourceModel maps the schema attributes.
type CsipLogAnalysisKafkaTopicsDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	RegionId  types.String `tfsdk:"region_id"`
	Instance  types.String `tfsdk:"instance"`
	CkafkaUin types.String `tfsdk:"ckafka_uin"`
	MemberId  types.List   `tfsdk:"member_id"`
	Data      types.List   `tfsdk:"data"`
}

// CsipLogAnalysisKafkaTopicsItemModel is the element type of data.
type CsipLogAnalysisKafkaTopicsItemModel struct {
	TopicId   types.String `tfsdk:"topic_id"`
	TopicName types.String `tfsdk:"topic_name"`
}

// CsipLogAnalysisKafkaTopicsItemAttrTypes is the object type of the data
// elements.
var CsipLogAnalysisKafkaTopicsItemAttrTypes = map[string]attr.Type{
	"topic_id":   types.StringType,
	"topic_name": types.StringType,
}

func (d *CsipLogAnalysisKafkaTopicsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_log_analysis_kafka_topics"
}

func (d *CsipLogAnalysisKafkaTopicsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of CKafka topics used for CSIP log analysis.",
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
				Description: "ID of the CKafka instance whose topics are queried, for example ckafka-7ghz3q2m.",
			},
			"ckafka_uin": schema.StringAttribute{
				Required:    true,
				Description: "UIN of the account that owns the CKafka resource. When called by the current account, it must be the same as the login account UIN.",
			},
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member ID of the organization account.",
			},
			// ---- Query outputs: Computed ----
			"data": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of CKafka topics. The API pages through all topics in the specified CKafka instance.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"topic_id": schema.StringAttribute{
							Computed:    true,
							Description: "Topic ID.",
						},
						"topic_name": schema.StringAttribute{
							Computed:    true,
							Description: "Topic name.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CsipLogAnalysisKafkaTopicsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipLogAnalysisKafkaTopicsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogAnalysisKafkaTopicsRequest := csipv20221121.NewDescribeLogAnalysisKafkaTopicsRequest()
	describeLogAnalysisKafkaTopicsRequest.RegionId = fwHelper.StringPointerFromValue(config.RegionId)
	describeLogAnalysisKafkaTopicsRequest.Instance = fwHelper.StringPointerFromValue(config.Instance)
	describeLogAnalysisKafkaTopicsRequest.CkafkaUin = fwHelper.StringPointerFromValue(config.CkafkaUin)
	describeLogAnalysisKafkaTopicsRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(d.Client())

	topics, err := service.DescribeLogAnalysisKafkaTopics(ctx, describeLogAnalysisKafkaTopicsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP log analysis CKafka topics",
			fmt.Sprintf("DescribeLogAnalysisKafkaTopics failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CsipLogAnalysisKafkaTopicsItemModel, 0, len(topics))
	for _, item := range topics {
		if item == nil {
			continue
		}

		items = append(items, CsipLogAnalysisKafkaTopicsItemModel{
			TopicId:   fwHelper.StringPointerValueOrNull(item.TopicId),
			TopicName: fwHelper.StringPointerValueOrNull(item.TopicName),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisKafkaTopicsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Data = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
