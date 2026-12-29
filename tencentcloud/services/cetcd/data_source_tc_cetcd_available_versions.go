package cetcd

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CetcdAvailableVersionsDataSource{}

// NewCetcdAvailableVersionsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCetcdAvailableVersionsDataSource() datasource.DataSource {
	return &CetcdAvailableVersionsDataSource{}
}

// CetcdAvailableVersionsDataSource implements datasource.DataSource for
// tencentcloud_cetcd_available_versions.
type CetcdAvailableVersionsDataSource struct {
	fw.DataSourceWithConfigure
}

// CetcdAvailableVersionsDataSourceModel maps the schema attributes.
type CetcdAvailableVersionsDataSourceModel struct {
	Id       types.String `tfsdk:"id"`
	Versions types.List   `tfsdk:"versions"`
}

// CetcdAvailableVersionItemModel is the element type of versions.
type CetcdAvailableVersionItemModel struct {
	Name    types.String `tfsdk:"name"`
	Version types.String `tfsdk:"version"`
	Remark  types.String `tfsdk:"remark"`
}

// CetcdAvailableVersionItemAttrTypes is the object type of the versions elements.
var CetcdAvailableVersionItemAttrTypes = map[string]attr.Type{
	"name":    types.StringType,
	"version": types.StringType,
	"remark":  types.StringType,
}

func (d *CetcdAvailableVersionsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_available_versions"
}

func (d *CetcdAvailableVersionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of etcd available versions.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"versions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Supported version list. Note: this field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Version name. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"version": schema.StringAttribute{
							Computed:    true,
							Description: "Version information. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"remark": schema.StringAttribute{
							Computed:    true,
							Description: "Remark information. Note: this field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CetcdAvailableVersionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CetcdAvailableVersionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEtcdAvailableVersionsRequest := cetcdv20220325.NewDescribeEtcdAvailableVersionsRequest()

	service := NewCetcdService(d.Client())

	versions, err := service.DescribeEtcdAvailableVersions(ctx, describeEtcdAvailableVersionsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying etcd available versions",
			fmt.Sprintf("DescribeEtcdAvailableVersions failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CetcdAvailableVersionItemModel, 0, len(versions))
	for _, item := range versions {
		if item == nil {
			continue
		}

		items = append(items, CetcdAvailableVersionItemModel{
			Name:    fwHelper.StringPointerValueOrNull(item.Name),
			Version: fwHelper.StringPointerValueOrNull(item.Version),
			Remark:  fwHelper.StringPointerValueOrNull(item.Remark),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CetcdAvailableVersionItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Versions = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
