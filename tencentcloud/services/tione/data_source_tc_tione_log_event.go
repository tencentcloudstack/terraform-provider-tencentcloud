package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TioneLogEventDataSource{}

// NewTioneLogEventDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneLogEventDataSource() datasource.DataSource {
	return &TioneLogEventDataSource{}
}

// TioneLogEventDataSource implements datasource.DataSource for
// tencentcloud_tione_log_event.
type TioneLogEventDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneLogEventDataSourceModel maps the schema attributes.
type TioneLogEventDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	Service     types.String `tfsdk:"service"`
	TiProjectId types.String `tfsdk:"ti_project_id"`
	ServiceId   types.String `tfsdk:"service_id"`
	StartTime   types.String `tfsdk:"start_time"`
	EndTime     types.String `tfsdk:"end_time"`
	PodName     types.String `tfsdk:"pod_name"`
	LogStream   types.String `tfsdk:"log_stream"`
	Order       types.String `tfsdk:"order"`
	OrderField  types.String `tfsdk:"order_field"`
	Filters     types.List   `tfsdk:"filters"`
	Content     types.List   `tfsdk:"content"`
	Events      types.List   `tfsdk:"events"`
}

// TioneLogEventFilterModel is the element type of filters.
type TioneLogEventFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// LogIdentityItemModel is the element type of content.
type LogIdentityItemModel struct {
	Id        types.String `tfsdk:"id"`
	Message   types.String `tfsdk:"message"`
	PodName   types.String `tfsdk:"pod_name"`
	Timestamp types.String `tfsdk:"timestamp"`
	PkgId     types.String `tfsdk:"pkg_id"`
	PkgLogId  types.String `tfsdk:"pkg_log_id"`
}

// LogIdentityItemAttrTypes is the object type of the content elements.
var LogIdentityItemAttrTypes = map[string]attr.Type{
	"id":         types.StringType,
	"message":    types.StringType,
	"pod_name":   types.StringType,
	"timestamp":  types.StringType,
	"pkg_id":     types.StringType,
	"pkg_log_id": types.StringType,
}

// EventItemModel is the element type of events.
type EventItemModel struct {
	Id             types.String `tfsdk:"id"`
	Message        types.String `tfsdk:"message"`
	FirstTimestamp types.String `tfsdk:"first_timestamp"`
	LastTimestamp  types.String `tfsdk:"last_timestamp"`
	Count          types.Int64  `tfsdk:"count"`
	Type           types.String `tfsdk:"type"`
	ResourceKind   types.String `tfsdk:"resource_kind"`
	ResourceName   types.String `tfsdk:"resource_name"`
}

// EventItemAttrTypes is the object type of the events elements.
var EventItemAttrTypes = map[string]attr.Type{
	"id":              types.StringType,
	"message":         types.StringType,
	"first_timestamp": types.StringType,
	"last_timestamp":  types.StringType,
	"count":           types.Int64Type,
	"type":            types.StringType,
	"resource_kind":   types.StringType,
	"resource_name":   types.StringType,
}

func (d *TioneLogEventDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_log_event"
}

func (d *TioneLogEventDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the logs and events of TencentCloud TI-ONE services.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"service": schema.StringAttribute{
				Required: true,
				Description: "Service type. TRAIN: training task modeling; NOTEBOOK: notebook; INFER: online service; " +
					"BATCH: batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional: true,
				Description: "TI workspace ID. It must be specified when using a non-default workspace, " +
					"and can be left empty when using the default workspace.",
			},
			"service_id": schema.StringAttribute{
				Optional: true,
				Description: "Service ID, corresponding to the Service parameter. The way to obtain the service ID differs by Service: " +
					"for TRAIN, call the DescribeTrainingTask API (https://www.tencentcloud.com/document/product/851/75089) " +
					"to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; " +
					"for NOTEBOOK, call the DescribeNotebook API (https://www.tencentcloud.com/document/product/851/95662) " +
					"to query the notebook details, and ServiceId is Response.NotebookDetail.PodName in the response; " +
					"for INFER, call the DescribeModelServiceGroup API (https://www.tencentcloud.com/document/product/851/82285) " +
					"to query the service group details, and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; " +
					"for BATCH, call the DescribeBatchTask API (https://www.tencentcloud.com/document/product/851/80180) " +
					"to query the batch task details, and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.",
			},
			"start_time": schema.StringAttribute{
				Optional: true,
				Description: "Start time of the query, in RFC3339 format. Defaults to one hour before the current time " +
					"for logs, and one day before the current time for events.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "End time of the query, in RFC3339 format. Defaults to the current time.",
			},
			"pod_name": schema.StringAttribute{
				Optional: true,
				Description: "Pod name, i.e. the Pod of the service to query, corresponding to the Service parameter. " +
					"The way to obtain PodName differs by Service: for TRAIN, call the DescribeTrainingTaskPods API " +
					"(https://www.tencentcloud.com/document/product/851/75088) to query the training task Pod list, " +
					"and PodName is Response.PodNames in the response; for NOTEBOOK, call the DescribeNotebook API " +
					"(https://www.tencentcloud.com/document/product/851/95662) to query the notebook details, " +
					"and PodName is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelService API " +
					"(https://www.tencentcloud.com/document/product/851/82287) to query a single service detail, " +
					"and PodName is Response.Service.ServiceInfo.PodInfos in the response; for BATCH, " +
					"call the DescribeBatchTask API (https://www.tencentcloud.com/document/product/851/80180) " +
					"to query the batch task details, and PodName is Response.BatchTaskDetail.PodList in the response. " +
					"Note: a trailing wildcard * is supported.",
			},
			"log_stream": schema.StringAttribute{
				Optional:    true,
				Description: "Log category. Valid values: stdout, stderr. Default: empty string.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order. Valid values: ASC, DESC. Defaults to DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional: true,
				Description: "Field to sort by. Valid values: Timestamp for logs, and FirstTimestamp or LastTimestamp " +
					"for events. Defaults to Timestamp for logs and LastTimestamp for events.",
			},
			"filters": schema.ListNestedAttribute{
				Optional: true,
				Description: "Filter conditions. For logs, Filter.Name only supports Key (filtering logs by keyword), " +
					"and Filter.Values are the keywords to filter logs; multiple values mean all conditions must be met. " +
					"For events, Filter.Name supports ResourceKind (filtering by the resource type associated with the event) " +
					"and Type (filtering by the event type); for ResourceKind, Values can be K8S resource types such as " +
					"Deployment, Replicaset, and Pod; for Type, Values can only be Normal or Warning; multiple values " +
					"mean all conditions must be met. Filter.Negative and Filter.Fuzzy are not used.",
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
			"content": schema.ListNestedAttribute{
				Computed: true,
				Description: "Log list. Note: this field may return null, indicating that no valid values can be " +
					"obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
							Description: "ID of a single log. Note: this field may return null, indicating that no " +
								"valid values can be obtained.",
						},
						"message": schema.StringAttribute{
							Computed: true,
							Description: "Content of a single log. Note: this field may return null, indicating that " +
								"no valid values can be obtained.",
						},
						"pod_name": schema.StringAttribute{
							Computed: true,
							Description: "Pod name corresponding to the log. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"timestamp": schema.StringAttribute{
							Computed: true,
							Description: "Timestamp of the log, in RFC3339 format. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"pkg_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the log reporting request package.",
						},
						"pkg_log_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the log within the request package.",
						},
					},
				},
			},
			"events": schema.ListNestedAttribute{
				Computed: true,
				Description: "Event list. Note: this field may return null, indicating that no valid values can be " +
					"obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
							Description: "ID of the event. Note: this field may return null, indicating that no valid " +
								"values can be obtained.",
						},
						"message": schema.StringAttribute{
							Computed: true,
							Description: "Detailed information of the event. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"first_timestamp": schema.StringAttribute{
							Computed: true,
							Description: "Time when the event first occurred. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"last_timestamp": schema.StringAttribute{
							Computed: true,
							Description: "Time when the event last occurred. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"count": schema.Int64Attribute{
							Computed: true,
							Description: "Number of times the event occurred. Note: this field may return null, " +
								"indicating that no valid values can be obtained.",
						},
						"type": schema.StringAttribute{
							Computed: true,
							Description: "Type of the event. Note: this field may return null, indicating that no " +
								"valid values can be obtained.",
						},
						"resource_kind": schema.StringAttribute{
							Computed: true,
							Description: "Type of the resource associated with the event. Note: this field may return " +
								"null, indicating that no valid values can be obtained.",
						},
						"resource_name": schema.StringAttribute{
							Computed: true,
							Description: "Name of the resource associated with the event. Note: this field may return " +
								"null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud APIs and writes the results into resp.State.
func (d *TioneLogEventDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneLogEventDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Both read APIs share the same Filter shape, so the filter list is built
	// once and passed to both requests.
	filters := flattenTioneLogEventFilters(ctx, config.Filters, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogsRequest := tionev20211111.NewDescribeLogsRequest()
	describeLogsRequest.Service = fwHelper.StringPointerFromValue(config.Service)
	describeLogsRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeLogsRequest.StartTime = fwHelper.StringPointerFromValue(config.StartTime)
	describeLogsRequest.EndTime = fwHelper.StringPointerFromValue(config.EndTime)
	describeLogsRequest.ServiceId = fwHelper.StringPointerFromValue(config.ServiceId)
	describeLogsRequest.PodName = fwHelper.StringPointerFromValue(config.PodName)
	describeLogsRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeLogsRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)
	describeLogsRequest.LogStream = fwHelper.StringPointerFromValue(config.LogStream)
	describeLogsRequest.Filters = filters

	service := NewTioneService(d.Client())

	// The service methods page internally (DescribeLogs via the Context
	// cursor, DescribeEvents via Offset/Limit) and return the full lists.
	logs, err := service.DescribeLogs(ctx, describeLogsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE logs",
			fmt.Sprintf("DescribeLogs failed: %v", err),
		)

		return
	}

	describeEventsRequest := tionev20211111.NewDescribeEventsRequest()
	describeEventsRequest.Service = fwHelper.StringPointerFromValue(config.Service)
	describeEventsRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeEventsRequest.StartTime = fwHelper.StringPointerFromValue(config.StartTime)
	describeEventsRequest.EndTime = fwHelper.StringPointerFromValue(config.EndTime)
	describeEventsRequest.ServiceId = fwHelper.StringPointerFromValue(config.ServiceId)
	describeEventsRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeEventsRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)
	describeEventsRequest.Filters = filters

	events, err := service.DescribeEvents(ctx, describeEventsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE events",
			fmt.Sprintf("DescribeEvents failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	logItems := make([]LogIdentityItemModel, 0, len(logs))
	for _, log := range logs {
		if log == nil {
			continue
		}

		logItems = append(logItems, LogIdentityItemModel{
			Id:        types.StringPointerValue(log.Id),
			Message:   types.StringPointerValue(log.Message),
			PodName:   types.StringPointerValue(log.PodName),
			Timestamp: types.StringPointerValue(log.Timestamp),
			PkgId:     types.StringPointerValue(log.PkgId),
			PkgLogId:  types.StringPointerValue(log.PkgLogId),
		})
	}

	contentList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: LogIdentityItemAttrTypes}, logItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Content = contentList

	eventItems := make([]EventItemModel, 0, len(events))
	for _, event := range events {
		if event == nil {
			continue
		}

		eventItems = append(eventItems, EventItemModel{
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

	eventList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: EventItemAttrTypes}, eventItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Events = eventList

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneLogEventFilters converts the schema filter list into the SDK
// []*Filter shared by DescribeLogs and DescribeEvents (null -> nil, i.e. no
// filter).
func flattenTioneLogEventFilters(ctx context.Context, filterList types.List, diags *diag.Diagnostics) []*tionev20211111.Filter {
	if filterList.IsNull() || filterList.IsUnknown() {
		return nil
	}

	var filterModels []TioneLogEventFilterModel
	diags.Append(filterList.ElementsAs(ctx, &filterModels, false)...)
	if diags.HasError() {
		return nil
	}

	filters := make([]*tionev20211111.Filter, 0, len(filterModels))
	for _, fm := range filterModels {
		filter := &tionev20211111.Filter{
			Name:     fm.Name.ValueStringPointer(),
			Negative: fm.Negative.ValueBoolPointer(),
			Fuzzy:    fm.Fuzzy.ValueBoolPointer(),
		}
		filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, diags)
		if diags.HasError() {
			return nil
		}
		filters = append(filters, filter)
	}

	return filters
}
