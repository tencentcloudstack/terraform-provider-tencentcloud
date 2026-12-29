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

var _ datasource.DataSourceWithConfigure = &CetcdRegionsDataSource{}

// NewCetcdRegionsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCetcdRegionsDataSource() datasource.DataSource {
	return &CetcdRegionsDataSource{}
}

// CetcdRegionsDataSource implements datasource.DataSource for
// tencentcloud_cetcd_regions.
type CetcdRegionsDataSource struct {
	fw.DataSourceWithConfigure
}

// CetcdRegionsDataSourceModel maps the schema attributes.
type CetcdRegionsDataSourceModel struct {
	Id      types.String `tfsdk:"id"`
	Regions types.List   `tfsdk:"regions"`
}

// CetcdRegionsItemModel is the element type of regions.
type CetcdRegionsItemModel struct {
	RegionName   types.String `tfsdk:"region_name"`
	RegionId     types.Int64  `tfsdk:"region_id"`
	Status       types.String `tfsdk:"status"`
	FeatureGates types.String `tfsdk:"feature_gates"`
	Alias        types.String `tfsdk:"alias"`
	Remark       types.String `tfsdk:"remark"`
}

// CetcdRegionsItemAttrTypes is the object type of the regions elements.
var CetcdRegionsItemAttrTypes = map[string]attr.Type{
	"region_name":   types.StringType,
	"region_id":     types.Int64Type,
	"status":        types.StringType,
	"feature_gates": types.StringType,
	"alias":         types.StringType,
	"remark":        types.StringType,
}

func (d *CetcdRegionsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_regions"
}

func (d *CetcdRegionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of regions supported by etcd.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query outputs: Computed ----
			"regions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of supported regions. Note: this field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"region_name": schema.StringAttribute{
							Computed:    true,
							Description: "Region name. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"region_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Region ID. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Region status. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"feature_gates": schema.StringAttribute{
							Computed:    true,
							Description: "Region feature gates (all attributes are returned in JSON format). Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"alias": schema.StringAttribute{
							Computed:    true,
							Description: "Region alias. Note: this field may return null, indicating that no valid values can be obtained.",
						},
						"remark": schema.StringAttribute{
							Computed:    true,
							Description: "Region allowlist. Note: this field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CetcdRegionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CetcdRegionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEtcdRegionsRequest := cetcdv20220325.NewDescribeEtcdRegionsRequest()

	service := NewCetcdService(d.Client())

	regions, err := service.DescribeEtcdRegions(ctx, describeEtcdRegionsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying etcd regions",
			fmt.Sprintf("DescribeEtcdRegions failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CetcdRegionsItemModel, 0, len(regions))
	for _, item := range regions {
		if item == nil {
			continue
		}

		items = append(items, CetcdRegionsItemModel{
			RegionName:   fwHelper.StringPointerValueOrNull(item.RegionName),
			RegionId:     fwHelper.Int64ValueOrNull(item.RegionId),
			Status:       fwHelper.StringPointerValueOrNull(item.Status),
			FeatureGates: fwHelper.StringPointerValueOrNull(item.FeatureGates),
			Alias:        fwHelper.StringPointerValueOrNull(item.Alias),
			Remark:       fwHelper.StringPointerValueOrNull(item.Remark),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CetcdRegionsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Regions = list

	// The state id is a random token.
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
