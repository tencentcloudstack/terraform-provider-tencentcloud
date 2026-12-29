package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TioneEventsDataSource{}

// NewTioneEventsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneEventsDataSource() datasource.DataSource {
	return &TioneEventsDataSource{}
}

// TioneEventsDataSource implements datasource.DataSource for
// tencentcloud_tione_events.
type TioneEventsDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneEventsDataSourceModel maps the schema attributes.
type TioneEventsDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	Service     types.String `tfsdk:"service"`
	TiProjectId types.String `tfsdk:"ti_project_id"`
	ServiceId   types.String `tfsdk:"service_id"`
	StartTime   types.String `tfsdk:"start_time"`
	EndTime     types.String `tfsdk:"end_time"`
	Order       types.String `tfsdk:"order"`
	OrderField  types.String `tfsdk:"order_field"`
	Filters     types.List   `tfsdk:"filters"`
	Events      types.List   `tfsdk:"events"`
}

// TioneEventsFilterModel is the element type of filters.
type TioneEventsFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneEventsItemModel is the element type of events.
type TioneEventsItemModel struct {
	Id             types.String `tfsdk:"id"`
	Message        types.String `tfsdk:"message"`
	FirstTimestamp types.String `tfsdk:"first_timestamp"`
	LastTimestamp  types.String `tfsdk:"last_timestamp"`
	Count          types.Int64  `tfsdk:"count"`
	Type           types.String `tfsdk:"type"`
	ResourceKind   types.String `tfsdk:"resource_kind"`
	ResourceName   types.String `tfsdk:"resource_name"`
}

// TioneEventsItemAttrTypes is the object type of the events elements.
var TioneEventsItemAttrTypes = map[string]attr.Type{
	"id":              types.StringType,
	"message":         types.StringType,
	"first_timestamp": types.StringType,
	"last_timestamp":  types.StringType,
	"count":           types.Int64Type,
	"type":            types.StringType,
	"resource_kind":   types.StringType,
	"resource_name":   types.StringType,
}

func (d *TioneEventsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_events"
}

func (d *TioneEventsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TI-ONE events.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"service": schema.StringAttribute{
				Required:    true,
				Description: "Service type. TRAIN for task-based modeling, NOTEBOOK for Notebook, INFER for online serving, BATCH for batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.",
			},
			"service_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service ID, which corresponds to the Service parameter. Service IDs are obtained differently for different services: for Service type TRAIN, call the DescribeTrainingTask API (https://cloud.tencent.com/document/product/851/75089) to query training task details and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for Service type NOTEBOOK, call the DescribeNotebook API (https://cloud.tencent.com/document/product/851/95662) to query notebook details and ServiceId is Response.NotebookDetail.PodName in the response; for Service type INFER, call the DescribeModelServiceGroup API (https://cloud.tencent.com/document/product/851/82285) to query service group details and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for Service type BATCH, call the DescribeBatchTask API (https://cloud.tencent.com/document/product/851/80180) to query batch task details and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.",
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Earliest time of events to query (in RFC3339 format). Default value: one day before the current time.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Latest time of events to query (in RFC3339 format). Default value: current time.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order (valid values: ASC, DESC). Default value: DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "Field to sort by (valid values: FirstTimestamp, LastTimestamp). Default value: LastTimestamp.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. Filter.Name currently supports ResourceKind (filter by the resource type associated with the event) and Type (filter by event type). Filter.Values: for Name set to ResourceKind, valid values include K8S resource types such as Deployment, Replicaset, and Pod; for Name set to Type, the only valid values are Normal and Warning; multiple values mean all conditions must be met. Filter.Negative and Filter.Fuzzy are not used.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Filter field name.",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Filter field values.",
						},
						"negative": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable reverse query.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy matching.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"events": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of events. Note: This field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the event. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"message": schema.StringAttribute{
							Computed:    true,
							Description: "Specific information of the event. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"first_timestamp": schema.StringAttribute{
							Computed:    true,
							Description: "Time when the event first occurred. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"last_timestamp": schema.StringAttribute{
							Computed:    true,
							Description: "Time when the event last occurred. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of times the event occurred. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Type of the event. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"resource_kind": schema.StringAttribute{
							Computed:    true,
							Description: "Type of the resource associated with the event. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"resource_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the resource associated with the event. Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneEventsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneEventsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEventsRequest := tionev20211111.NewDescribeEventsRequest()
	describeEventsRequest.Service = fwHelper.StringPointerFromValue(config.Service)
	describeEventsRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeEventsRequest.ServiceId = fwHelper.StringPointerFromValue(config.ServiceId)
	describeEventsRequest.StartTime = fwHelper.StringPointerFromValue(config.StartTime)
	describeEventsRequest.EndTime = fwHelper.StringPointerFromValue(config.EndTime)
	describeEventsRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeEventsRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneEventsFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*tionev20211111.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &tionev20211111.Filter{
				Name:     fwHelper.StringPointerFromValue(fm.Name),
				Negative: fm.Negative.ValueBoolPointer(),
				Fuzzy:    fm.Fuzzy.ValueBoolPointer(),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			filters = append(filters, filter)
		}
		describeEventsRequest.Filters = filters
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	events, err := service.DescribeEvents(ctx, describeEventsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE events",
			fmt.Sprintf("DescribeEvents failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneEventsItemModel, 0, len(events))
	for _, event := range events {
		if event == nil {
			continue
		}

		items = append(items, TioneEventsItemModel{
			Id:             types.StringPointerValue(event.Id),
			Message:        types.StringPointerValue(event.Message),
			FirstTimestamp: types.StringPointerValue(event.FirstTimestamp),
			LastTimestamp:  types.StringPointerValue(event.LastTimestamp),
			Count:          fwHelper.Int64ValueFromUint(event.Count),
			Type:           types.StringPointerValue(event.Type),
			ResourceKind:   types.StringPointerValue(event.ResourceKind),
			ResourceName:   types.StringPointerValue(event.ResourceName),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneEventsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Events = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
