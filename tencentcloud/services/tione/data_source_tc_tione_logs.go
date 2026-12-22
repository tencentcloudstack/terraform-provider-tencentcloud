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

var _ datasource.DataSourceWithConfigure = &TioneLogsDataSource{}

// NewTioneLogsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneLogsDataSource() datasource.DataSource {
	return &TioneLogsDataSource{}
}

// TioneLogsDataSource implements datasource.DataSource for
// tencentcloud_tione_logs.
type TioneLogsDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneLogsDataSourceModel maps the schema attributes.
type TioneLogsDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	Service     types.String `tfsdk:"service"`
	TiProjectId types.String `tfsdk:"ti_project_id"`
	StartTime   types.String `tfsdk:"start_time"`
	EndTime     types.String `tfsdk:"end_time"`
	ServiceId   types.String `tfsdk:"service_id"`
	PodName     types.String `tfsdk:"pod_name"`
	Order       types.String `tfsdk:"order"`
	OrderField  types.String `tfsdk:"order_field"`
	LogStream   types.String `tfsdk:"log_stream"`
	Offset      types.Int64  `tfsdk:"offset"`
	Limit       types.Int64  `tfsdk:"limit"`
	Filters     types.List   `tfsdk:"filters"`
	Content     types.List   `tfsdk:"content"`
}

// TioneLogsFilterModel is the element type of filters.
type TioneLogsFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneLogsItemModel is the element type of content.
type TioneLogsItemModel struct {
	Id        types.String `tfsdk:"id"`
	Message   types.String `tfsdk:"message"`
	PodName   types.String `tfsdk:"pod_name"`
	Timestamp types.String `tfsdk:"timestamp"`
	PkgId     types.String `tfsdk:"pkg_id"`
	PkgLogId  types.String `tfsdk:"pkg_log_id"`
}

// TioneLogsFilterAttrTypes is the object type of the filters elements.
var TioneLogsFilterAttrTypes = map[string]attr.Type{
	"name":     types.StringType,
	"values":   types.ListType{ElemType: types.StringType},
	"negative": types.BoolType,
	"fuzzy":    types.BoolType,
}

// TioneLogsItemAttrTypes is the object type of the content elements.
var TioneLogsItemAttrTypes = map[string]attr.Type{
	"id":         types.StringType,
	"message":    types.StringType,
	"pod_name":   types.StringType,
	"timestamp":  types.StringType,
	"pkg_id":     types.StringType,
	"pkg_log_id": types.StringType,
}

func (d *TioneLogsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_logs"
}

func (d *TioneLogsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TI-ONE logs.",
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
				Description: "Service type. TRAIN: task-based modeling; NOTEBOOK: Notebook; INFER: online service; BATCH: batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.",
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Start time of the log query (time string in RFC3339 format). Default value: one hour before the current time.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "End time of the log query (time string in RFC3339 format). Default value: current time.",
			},
			"service_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service ID, which corresponds to the Service parameter. The way to obtain the service ID differs by Service type, as follows: Service type TRAIN: call the [DescribeTrainingTask](https://cloud.tencent.com/document/product/851/75089) API to query training task details; ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the API return value. Service type NOTEBOOK: call the [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) API to query Notebook details; ServiceId is Response.NotebookDetail.PodName in the API return value. Service type INFER: call the [DescribeModelServiceGroup](https://cloud.tencent.com/document/product/851/82285) API to query service group details; ServiceId is Response.ServiceGroup.Services.ServiceId in the API return value. Service type BATCH: call the [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) API to query batch task details; ServiceId is Response.BatchTaskDetail.LatestInstanceId in the API return value.",
			},
			"pod_name": schema.StringAttribute{
				Optional:    true,
				Description: "Pod name, that is, the Pod of the service to query; it corresponds to the Service parameter, and the way to obtain PodName differs by Service type, as follows: Service type TRAIN: call the [DescribeTrainingTaskPods](https://cloud.tencent.com/document/product/851/75088) API to query the training task pod list; PodName is Response.PodNames in the API return value. Service type NOTEBOOK: call the [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) API to query Notebook details; PodName is Response.NotebookDetail.PodName in the API return value. Service type INFER: call the [DescribeModelService](https://cloud.tencent.com/document/product/851/82287) API to query single service details; PodName is Response.Service.ServiceInfo.PodInfos in the API return value. Service type BATCH: call the [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) API to query batch task details; PodName is Response.BatchTaskDetail. PodList in the API return value. Note: The ending wildcard * is supported.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort direction (optional values: ASC, DESC). Default value: DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "Field to sort by (optional value: Timestamp). Default value: Timestamp.",
			},
			"log_stream": schema.StringAttribute{
				Optional:    true,
				Description: "Log category. Valid values: `stdout`: stdout; `stderr`: stderr. Default value: \"\".",
			},
			"offset": schema.Int64Attribute{
				Optional:    true,
				Description: "Data offset specified when using OFFSET paging query. Default value: 0.",
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "Number of logs to query. Default value: 100, maximum value: 1000.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. Note: Filter.Name: currently only Key is supported (that is, filtering logs by keyword). Filter.Values: keywords for filtering logs; when Values has multiple entries, all of them must be matched. Filter.Negative and Filter.Fuzzy are not used.",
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
				Computed:    true,
				Description: "Log array. Note: This field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of a single log. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"message": schema.StringAttribute{
							Computed:    true,
							Description: "Content of a single log. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"pod_name": schema.StringAttribute{
							Computed:    true,
							Description: "Pod name corresponding to this log. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"timestamp": schema.StringAttribute{
							Computed:    true,
							Description: "Timestamp of the log (time string in RFC3339 format). Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"pkg_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the log reporting request packet.",
						},
						"pkg_log_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the log within the request packet.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneLogsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneLogsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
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
	describeLogsRequest.Offset = fwHelper.Uint64PointerFromValue(config.Offset)
	describeLogsRequest.Limit = fwHelper.Uint64PointerFromValue(config.Limit)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneLogsFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		filters := make([]*tionev20211111.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &tionev20211111.Filter{
				Name:     fwHelper.StringPointerFromValue(fm.Name),
				Negative: fwHelper.BoolPointerFromValue(fm.Negative),
				Fuzzy:    fwHelper.BoolPointerFromValue(fm.Fuzzy),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			filters = append(filters, filter)
		}
		describeLogsRequest.Filters = filters
	}

	service := NewTioneService(d.Client())

	// When limit is configured the service method sends a single request with
	// the configured offset/limit; otherwise it pages internally and returns
	// the full list.
	content, err := service.DescribeLogs(ctx, describeLogsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE logs",
			fmt.Sprintf("DescribeLogs failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneLogsItemModel, 0, len(content))
	for _, logItem := range content {
		if logItem == nil {
			continue
		}

		items = append(items, TioneLogsItemModel{
			Id:        fwHelper.StringPointerValueOrNull(logItem.Id),
			Message:   fwHelper.StringPointerValueOrNull(logItem.Message),
			PodName:   fwHelper.StringPointerValueOrNull(logItem.PodName),
			Timestamp: fwHelper.StringPointerValueOrNull(logItem.Timestamp),
			PkgId:     fwHelper.StringPointerValueOrNull(logItem.PkgId),
			PkgLogId:  fwHelper.StringPointerValueOrNull(logItem.PkgLogId),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneLogsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Content = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
