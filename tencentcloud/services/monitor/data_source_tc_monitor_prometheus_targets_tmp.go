package monitor

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	monitorv20180724 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/monitor/v20180724"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &MonitorPrometheusTargetsTmpDataSource{}

// NewMonitorPrometheusTargetsTmpDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewMonitorPrometheusTargetsTmpDataSource() datasource.DataSource {
	return &MonitorPrometheusTargetsTmpDataSource{}
}

// MonitorPrometheusTargetsTmpDataSource implements datasource.DataSource for
// the tencentcloud_monitor_prometheus_targets_tmp data source.
type MonitorPrometheusTargetsTmpDataSource struct {
	fw.DataSourceWithConfigure
}

// MonitorPrometheusTargetsTmpDataSourceModel maps the schema attributes.
type MonitorPrometheusTargetsTmpDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	InstanceId  types.String `tfsdk:"instance_id"`
	ClusterId   types.String `tfsdk:"cluster_id"`
	ClusterType types.String `tfsdk:"cluster_type"`
	Filters     types.List   `tfsdk:"filters"`
	Jobs        types.List   `tfsdk:"jobs"`
}

// MonitorPrometheusTargetsTmpFilterModel is the element type of filters.
type MonitorPrometheusTargetsTmpFilterModel struct {
	Type   types.String `tfsdk:"type"`
	Key    types.String `tfsdk:"key"`
	Value  types.String `tfsdk:"value"`
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// MonitorPrometheusTargetsTmpJobModel is the element type of jobs.
type MonitorPrometheusTargetsTmpJobModel struct {
	Targets types.List   `tfsdk:"targets"`
	JobName types.String `tfsdk:"job_name"`
	Total   types.Int64  `tfsdk:"total"`
	Up      types.Int64  `tfsdk:"up"`
}

// MonitorPrometheusTargetsTmpTargetModel is the element type of the targets
// list of a job.
type MonitorPrometheusTargetsTmpTargetModel struct {
	Url   types.String `tfsdk:"url"`
	State types.String `tfsdk:"state"`
}

// MonitorPrometheusTargetsTmpTargetAttrTypes is the object type of the
// targets elements.
var MonitorPrometheusTargetsTmpTargetAttrTypes = map[string]attr.Type{
	"url":   types.StringType,
	"state": types.StringType,
}

// MonitorPrometheusTargetsTmpJobAttrTypes is the object type of the jobs
// elements.
var MonitorPrometheusTargetsTmpJobAttrTypes = map[string]attr.Type{
	"targets":  types.ListType{ElemType: types.ObjectType{AttrTypes: MonitorPrometheusTargetsTmpTargetAttrTypes}},
	"job_name": types.StringType,
	"total":    types.Int64Type,
	"up":       types.Int64Type,
}

func (d *MonitorPrometheusTargetsTmpDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_monitor_prometheus_targets_tmp"
}

func (d *MonitorPrometheusTargetsTmpDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the targets information of a TMP (TencentCloud Managed Service for Prometheus) instance.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random
			// token generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Instance ID.",
			},
			"cluster_id": schema.StringAttribute{
				Required:    true,
				Description: "Cluster ID.",
			},
			"cluster_type": schema.StringAttribute{
				Optional:    true,
				Description: "Cluster type.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filters. You can filter by `RawJob`, `Job`, `ServiceMonitor`, `PodMonitor`, or `Health`. `Health` contains three values: `up`, `down`, `unknown`.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Optional:    true,
							Description: "Filter method. Valid values: `=`, `!=`, `in`.",
						},
						"key": schema.StringAttribute{
							Optional:    true,
							Description: "Filter dimension name.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "Filter value. For the `in` filter method, separate multiple values by comma.",
						},
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Filter name.",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Filter value range.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"jobs": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Targets information of all jobs.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"targets": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of targets of the job.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"url": schema.StringAttribute{
										Computed:    true,
										Description: "URL of the scrape target.",
									},
									"state": schema.StringAttribute{
										Computed:    true,
										Description: "Current status of the target. Supported values: up (healthy), down (unhealthy), unknown (unknown).",
									},
								},
							},
						},
						"job_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the job.",
						},
						"total": schema.Int64Attribute{
							Computed:    true,
							Description: "Total number of targets.",
						},
						"up": schema.Int64Attribute{
							Computed:    true,
							Description: "Total number of healthy targets.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *MonitorPrometheusTargetsTmpDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config MonitorPrometheusTargetsTmpDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describePrometheusTargetsTMPRequest := monitorv20180724.NewDescribePrometheusTargetsTMPRequest()
	describePrometheusTargetsTMPRequest.InstanceId = fwHelper.StringPointerFromValue(config.InstanceId)
	describePrometheusTargetsTMPRequest.ClusterId = fwHelper.StringPointerFromValue(config.ClusterId)
	describePrometheusTargetsTMPRequest.ClusterType = fwHelper.StringPointerFromValue(config.ClusterType)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []MonitorPrometheusTargetsTmpFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*monitorv20180724.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &monitorv20180724.Filter{
				Type:  fwHelper.StringPointerFromValue(fm.Type),
				Key:   fwHelper.StringPointerFromValue(fm.Key),
				Value: fwHelper.StringPointerFromValue(fm.Value),
				Name:  fwHelper.StringPointerFromValue(fm.Name),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, filter)
		}

		describePrometheusTargetsTMPRequest.Filters = filters
	}

	service := NewMonitorService(d.Client())
	jobs, err := service.DescribePrometheusTargetsTMP(ctx, describePrometheusTargetsTMPRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Monitor Prometheus targets",
			fmt.Sprintf("DescribePrometheusTargetsTMP failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]MonitorPrometheusTargetsTmpJobModel, 0, len(jobs))
	for _, job := range jobs {
		if job == nil {
			continue
		}

		targets := make([]MonitorPrometheusTargetsTmpTargetModel, 0, len(job.Targets))
		for _, target := range job.Targets {
			if target == nil {
				continue
			}

			targets = append(targets, MonitorPrometheusTargetsTmpTargetModel{
				Url:   types.StringPointerValue(target.Url),
				State: types.StringPointerValue(target.State),
			})
		}

		targetList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: MonitorPrometheusTargetsTmpTargetAttrTypes}, targets)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, MonitorPrometheusTargetsTmpJobModel{
			Targets: targetList,
			JobName: types.StringPointerValue(job.JobName),
			Total:   fwHelper.Int64ValueFromUint(job.Total),
			Up:      fwHelper.Int64ValueFromUint(job.Up),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: MonitorPrometheusTargetsTmpJobAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Jobs = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
