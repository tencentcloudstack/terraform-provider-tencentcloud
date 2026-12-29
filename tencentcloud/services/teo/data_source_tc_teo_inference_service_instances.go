package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TeoInferenceServiceInstancesDataSource{}

// NewTeoInferenceServiceInstancesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTeoInferenceServiceInstancesDataSource() datasource.DataSource {
	return &TeoInferenceServiceInstancesDataSource{}
}

// TeoInferenceServiceInstancesDataSource implements datasource.DataSource for
// tencentcloud_teo_inference_service_instances.
type TeoInferenceServiceInstancesDataSource struct {
	fw.DataSourceWithConfigure
}

// TeoInferenceServiceInstancesDataSourceModel maps the schema attributes.
type TeoInferenceServiceInstancesDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	ZoneId    types.String `tfsdk:"zone_id"`
	ServiceId types.String `tfsdk:"service_id"`
	Filters   types.List   `tfsdk:"filters"`
	SortBy    types.String `tfsdk:"sort_by"`
	SortOrder types.String `tfsdk:"sort_order"`
	Instances types.List   `tfsdk:"instances"`
}

// TeoInferenceServiceInstancesFilterModel is the element type of filters.
type TeoInferenceServiceInstancesFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// TeoInferenceServiceInstancesItemModel is the element type of instances.
type TeoInferenceServiceInstancesItemModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	Status     types.String `tfsdk:"status"`
	CreateTime types.String `tfsdk:"create_time"`
}

// TeoInferenceServiceInstancesFilterAttrTypes is the object type of the
// filters elements.
var TeoInferenceServiceInstancesFilterAttrTypes = map[string]attr.Type{
	"name":   types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

// TeoInferenceServiceInstancesItemAttrTypes is the object type of the
// instances elements.
var TeoInferenceServiceInstancesItemAttrTypes = map[string]attr.Type{
	"instance_id": types.StringType,
	"status":      types.StringType,
	"create_time": types.StringType,
}

func (d *TeoInferenceServiceInstancesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_inference_service_instances"
}

func (d *TeoInferenceServiceInstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TEO inference service instances.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning: it is a random token generated at
			// read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "Site ID.",
			},
			"service_id": schema.StringAttribute{
				Required:    true,
				Description: "Inference service ID.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. Multiple conditions are in AND relationship, and the maximum number of Filters.Values is 20. If this parameter is not specified, all instances under the current inference service that meet other query conditions are returned. Input restrictions: Filter.Name: filter condition name. Currently, the following values are supported: Status: filter by status.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Name of the field to filter.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Filter values of the field.",
						},
					},
				},
			},
			"sort_by": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field. Enumeration values: CreateTime: instance creation time. Default value: CreateTime.",
			},
			"sort_order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order. Enumeration values: Asc: ascending order; Desc: descending order. Default value: Desc.",
			},
			// ---- Query outputs: Computed ----
			"instances": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Inference service instance list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Instance ID.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Instance status. Enumeration values: Pending: waiting; Running: running; Succeeded: successfully ended; Failed: failed; Unknown: unknown status.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TeoInferenceServiceInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TeoInferenceServiceInstancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeInferenceServiceInstancesRequest := teov20220901.NewDescribeInferenceServiceInstancesRequest()
	describeInferenceServiceInstancesRequest.ZoneId = fwHelper.StringPointerFromValue(config.ZoneId)
	describeInferenceServiceInstancesRequest.ServiceId = fwHelper.StringPointerFromValue(config.ServiceId)
	describeInferenceServiceInstancesRequest.SortBy = fwHelper.StringPointerFromValue(config.SortBy)
	describeInferenceServiceInstancesRequest.SortOrder = fwHelper.StringPointerFromValue(config.SortOrder)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TeoInferenceServiceInstancesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*teov20220901.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &teov20220901.Filter{
				Name: fwHelper.StringPointerFromValue(fm.Name),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, filter)
		}

		describeInferenceServiceInstancesRequest.Filters = filters
	}

	service := NewTeoService(d.Client())

	// The service method pages internally (Offset/Limit) and returns the full
	// list; paging knobs and the total count are never exposed as attributes.
	instances, err := service.DescribeInferenceServiceInstances(ctx, describeInferenceServiceInstancesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TEO inference service instances",
			fmt.Sprintf("DescribeInferenceServiceInstances failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TeoInferenceServiceInstancesItemModel, 0, len(instances))
	for _, instance := range instances {
		if instance == nil {
			continue
		}

		items = append(items, TeoInferenceServiceInstancesItemModel{
			InstanceId: fwHelper.StringPointerValueOrNull(instance.InstanceId),
			Status:     fwHelper.StringPointerValueOrNull(instance.Status),
			CreateTime: fwHelper.StringPointerValueOrNull(instance.CreateTime),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TeoInferenceServiceInstancesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Instances = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
