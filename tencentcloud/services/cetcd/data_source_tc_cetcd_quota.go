package cetcd

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CetcdQuotaDataSource{}

// NewCetcdQuotaDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCetcdQuotaDataSource() datasource.DataSource {
	return &CetcdQuotaDataSource{}
}

// CetcdQuotaDataSource implements datasource.DataSource for
// tencentcloud_cetcd_quota.
type CetcdQuotaDataSource struct {
	fw.DataSourceWithConfigure
}

// CetcdQuotaDataSourceModel maps the schema attributes.
type CetcdQuotaDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	QuotaLimit types.Int64  `tfsdk:"quota_limit"`
}

func (d *CetcdQuotaDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_quota"
}

func (d *CetcdQuotaDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the etcd cluster quota.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query outputs: Computed ----
			"quota_limit": schema.Int64Attribute{
				Computed:    true,
				Description: "Current quota limit.",
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CetcdQuotaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CetcdQuotaDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEtcdQuotaRequest := cetcdv20220325.NewDescribeEtcdQuotaRequest()

	service := NewCetcdService(d.Client())
	quotaLimit, err := service.DescribeEtcdQuota(ctx, describeEtcdQuotaRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying cetcd quota",
			fmt.Sprintf("DescribeEtcdQuota failed: %v", err),
		)
		return
	}

	config.QuotaLimit = types.Int64Value(int64(quotaLimit))

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
