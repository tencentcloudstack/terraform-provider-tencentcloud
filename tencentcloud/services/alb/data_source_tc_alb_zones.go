// Data source tencentcloud_alb_zones: queries the availability zones
// available to application load balancers via DescribeZones. The response
// list is exposed as the computed `zones` output named after the response key.
package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbZonesDataSource{}

// NewAlbZonesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbZonesDataSource() datasource.DataSource {
	return &AlbZonesDataSource{}
}

// AlbZonesDataSource implements datasource.DataSource for
// tencentcloud_alb_zones.
type AlbZonesDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbZonesDataSourceModel maps the schema attributes.
type AlbZonesDataSourceModel struct {
	Id    types.String `tfsdk:"id"`
	Zones types.List   `tfsdk:"zones"`
}

// AlbZonesZoneItemModel is the element type of zones.
type AlbZonesZoneItemModel struct {
	LocalName  types.String `tfsdk:"local_name"`
	ZoneId     types.String `tfsdk:"zone_id"`
	ZoneStatus types.String `tfsdk:"zone_status"`
}

// AlbZonesZoneItemAttrTypes is the object type of the zones elements.
var AlbZonesZoneItemAttrTypes = map[string]attr.Type{
	"local_name":  types.StringType,
	"zone_id":     types.StringType,
	"zone_status": types.StringType,
}

func (d *AlbZonesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_zones"
}

func (d *AlbZonesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of ALB availability zones.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query outputs: Computed ----
			"zones": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Availability Zone List.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"local_name": schema.StringAttribute{
							Computed:    true,
							Description: "AZ name.",
						},
						"zone_id": schema.StringAttribute{
							Computed:    true,
							Description: "AZ ID.",
						},
						"zone_status": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone status.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *AlbZonesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbZonesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeZonesRequest := albv20251030.NewDescribeZonesRequest()

	service := NewAlbService(d.Client())

	zones, err := service.DescribeZones(ctx, describeZonesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB availability zones",
			fmt.Sprintf("DescribeZones failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbZonesZoneItemModel, 0, len(zones))
	for _, item := range zones {
		if item == nil {
			continue
		}

		items = append(items, AlbZonesZoneItemModel{
			LocalName:  fwHelper.StringPointerValueOrNull(item.LocalName),
			ZoneId:     fwHelper.StringPointerValueOrNull(item.ZoneId),
			ZoneStatus: fwHelper.StringPointerValueOrNull(item.ZoneStatus),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbZonesZoneItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Zones = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
