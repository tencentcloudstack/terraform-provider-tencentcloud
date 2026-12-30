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

var _ datasource.DataSourceWithConfigure = &MonitorExporterIntegrationsDataSource{}

// NewMonitorExporterIntegrationsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewMonitorExporterIntegrationsDataSource() datasource.DataSource {
	return &MonitorExporterIntegrationsDataSource{}
}

// MonitorExporterIntegrationsDataSource implements datasource.DataSource for
// the tencentcloud_monitor_exporter_integrations data source.
type MonitorExporterIntegrationsDataSource struct {
	fw.DataSourceWithConfigure
}

// MonitorExporterIntegrationsDataSourceModel maps the schema attributes.
type MonitorExporterIntegrationsDataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	InstanceId     types.String `tfsdk:"instance_id"`
	KubeType       types.Int64  `tfsdk:"kube_type"`
	ClusterId      types.String `tfsdk:"cluster_id"`
	Kind           types.String `tfsdk:"kind"`
	Name           types.String `tfsdk:"name"`
	IntegrationSet types.List   `tfsdk:"integration_set"`
}

// MonitorExporterIntegrationItemModel is the element type of integration_set.
type MonitorExporterIntegrationItemModel struct {
	Name                types.String `tfsdk:"name"`
	Kind                types.String `tfsdk:"kind"`
	Content             types.String `tfsdk:"content"`
	Status              types.Int64  `tfsdk:"status"`
	Category            types.String `tfsdk:"category"`
	InstanceDesc        types.String `tfsdk:"instance_desc"`
	GrafanaDashboardURL types.String `tfsdk:"grafana_dashboard_url"`
	MonitorName         types.String `tfsdk:"monitor_name"`
	MonitorType         types.String `tfsdk:"monitor_type"`
}

// MonitorExporterIntegrationItemAttrTypes is the object type of the
// integration_set elements.
var MonitorExporterIntegrationItemAttrTypes = map[string]attr.Type{
	"name":                  types.StringType,
	"kind":                  types.StringType,
	"content":               types.StringType,
	"status":                types.Int64Type,
	"category":              types.StringType,
	"instance_desc":         types.StringType,
	"grafana_dashboard_url": types.StringType,
	"monitor_name":          types.StringType,
	"monitor_type":          types.StringType,
}

func (d *MonitorExporterIntegrationsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_monitor_exporter_integrations"
}

func (d *MonitorExporterIntegrationsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of exporter integrations of a Cloud Monitor Prometheus instance.",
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
			"kube_type": schema.Int64Attribute{
				Optional:    true,
				Description: "Kubernetes cluster type. Valid values: 1 = TKE; 2 = EKS; 3 = MEKS.",
			},
			"cluster_id": schema.StringAttribute{
				Optional:    true,
				Description: "Cluster ID.",
			},
			"kind": schema.StringAttribute{
				Optional:    true,
				Description: "Type.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "Name.",
			},
			// ---- Query outputs: Computed ----
			"integration_set": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of integration configurations.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Name.",
						},
						"kind": schema.StringAttribute{
							Computed:    true,
							Description: "Type.",
						},
						"content": schema.StringAttribute{
							Computed:    true,
							Description: "Content.",
						},
						"status": schema.Int64Attribute{
							Computed:    true,
							Description: "Status.",
						},
						"category": schema.StringAttribute{
							Computed:    true,
							Description: "Instance type.",
						},
						"instance_desc": schema.StringAttribute{
							Computed:    true,
							Description: "Instance description.",
						},
						"grafana_dashboard_url": schema.StringAttribute{
							Computed:    true,
							Description: "Dashboard URL.",
						},
						"monitor_name": schema.StringAttribute{
							Computed:    true,
							Description: "Target name.",
						},
						"monitor_type": schema.StringAttribute{
							Computed:    true,
							Description: "Monitor type. Valid values: `PodMonitor`, `ServiceMonitor`, `Probe`, `RawJob`.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *MonitorExporterIntegrationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config MonitorExporterIntegrationsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeExporterIntegrationsRequest := monitorv20180724.NewDescribeExporterIntegrationsRequest()
	describeExporterIntegrationsRequest.InstanceId = fwHelper.StringPointerFromValue(config.InstanceId)
	describeExporterIntegrationsRequest.KubeType = fwHelper.Int64PointerFromValue(config.KubeType)
	describeExporterIntegrationsRequest.ClusterId = fwHelper.StringPointerFromValue(config.ClusterId)
	describeExporterIntegrationsRequest.Kind = fwHelper.StringPointerFromValue(config.Kind)
	describeExporterIntegrationsRequest.Name = fwHelper.StringPointerFromValue(config.Name)

	service := NewMonitorService(d.Client())

	integrations, err := service.DescribeExporterIntegrations(ctx, describeExporterIntegrationsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Monitor exporter integrations",
			fmt.Sprintf("DescribeExporterIntegrations failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]MonitorExporterIntegrationItemModel, 0, len(integrations))
	for _, item := range integrations {
		if item == nil {
			continue
		}

		items = append(items, MonitorExporterIntegrationItemModel{
			Name:                fwHelper.StringPointerValueOrNull(item.Name),
			Kind:                fwHelper.StringPointerValueOrNull(item.Kind),
			Content:             fwHelper.StringPointerValueOrNull(item.Content),
			Status:              fwHelper.Int64ValueOrNull(item.Status),
			Category:            fwHelper.StringPointerValueOrNull(item.Category),
			InstanceDesc:        fwHelper.StringPointerValueOrNull(item.InstanceDesc),
			GrafanaDashboardURL: fwHelper.StringPointerValueOrNull(item.GrafanaDashboardURL),
			MonitorName:         fwHelper.StringPointerValueOrNull(item.MonitorName),
			MonitorType:         fwHelper.StringPointerValueOrNull(item.MonitorType),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{
		AttrTypes: MonitorExporterIntegrationItemAttrTypes,
	}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.IntegrationSet = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
