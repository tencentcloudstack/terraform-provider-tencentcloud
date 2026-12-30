package monitor_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	monitorv20180724 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/monitor/v20180724"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svmonitor "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/monitor"
)

func monitorExporterIntegrationsStr(s string) *string { return &s }
func monitorExporterIntegrationsInt64(v int64) *int64 { return &v }

// monitorExporterIntegrationsSchema returns the framework data source schema
// used to build the raw config/state value.
func monitorExporterIntegrationsSchema(t *testing.T) schema.Schema {
	d := svmonitor.NewMonitorExporterIntegrationsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// monitorExporterIntegrationsItemType builds the tftypes.Object type for an
// integration_set element.
func monitorExporterIntegrationsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":                  tftypes.String,
			"kind":                  tftypes.String,
			"content":               tftypes.String,
			"status":                tftypes.Number,
			"category":              tftypes.String,
			"instance_desc":         tftypes.String,
			"grafana_dashboard_url": tftypes.String,
			"monitor_name":          tftypes.String,
			"monitor_type":          tftypes.String,
		},
	}
}

// monitorExporterIntegrationsRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func monitorExporterIntegrationsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"instance_id":     tftypes.String,
			"kube_type":       tftypes.Number,
			"cluster_id":      tftypes.String,
			"kind":            tftypes.String,
			"name":            tftypes.String,
			"integration_set": tftypes.List{ElementType: monitorExporterIntegrationsItemType()},
		},
	}
}

// buildMonitorExporterIntegrationsRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildMonitorExporterIntegrationsRawValue(instanceId, clusterId, kind, name string, kubeType int64) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, nil),
		"instance_id":     tftypes.NewValue(tftypes.String, instanceId),
		"kube_type":       tftypes.NewValue(tftypes.Number, kubeType),
		"cluster_id":      tftypes.NewValue(tftypes.String, clusterId),
		"kind":            tftypes.NewValue(tftypes.String, kind),
		"name":            tftypes.NewValue(tftypes.String, name),
		"integration_set": tftypes.NewValue(tftypes.List{ElementType: monitorExporterIntegrationsItemType()}, nil),
	}

	return tftypes.NewValue(monitorExporterIntegrationsRootType(), attrs)
}

// setMonitorExporterIntegrationsClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setMonitorExporterIntegrationsClient(d *svmonitor.MonitorExporterIntegrationsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newMonitorExporterIntegrationsReadRequest builds a ReadRequest with the given
// config value and schema.
func newMonitorExporterIntegrationsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newMonitorExporterIntegrationsReadResponse builds a ReadResponse whose State
// carries the schema, so resp.State.Set can reflect the model into a raw value.
func newMonitorExporterIntegrationsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestMonitorExporterIntegrations_MetadataAndSchema validates metadata and
// schema definition.
func TestMonitorExporterIntegrations_MetadataAndSchema(t *testing.T) {
	d := svmonitor.NewMonitorExporterIntegrationsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_monitor_exporter_integrations", metaResp.TypeName)

	sch := monitorExporterIntegrationsSchema(t)
	attrs := sch.Attributes

	instanceId, ok := attrs["instance_id"].(schema.StringAttribute)
	assert.True(t, ok, "attribute instance_id should be StringAttribute")
	assert.True(t, instanceId.Required)
	assert.False(t, instanceId.Optional)
	assert.False(t, instanceId.Computed)

	kubeType, ok := attrs["kube_type"].(schema.Int64Attribute)
	assert.True(t, ok, "attribute kube_type should be Int64Attribute")
	assert.True(t, kubeType.Optional)

	assert.True(t, attrs["cluster_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["kind"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["name"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	integrationSet, ok := attrs["integration_set"].(schema.ListNestedAttribute)
	assert.True(t, ok, "attribute integration_set should be ListNestedAttribute")
	assert.True(t, integrationSet.Computed)
	assert.False(t, integrationSet.Optional)
	assert.False(t, integrationSet.Required)

	nested := integrationSet.NestedObject.Attributes
	assert.True(t, nested["name"].(schema.StringAttribute).Computed)
	assert.True(t, nested["kind"].(schema.StringAttribute).Computed)
	assert.True(t, nested["content"].(schema.StringAttribute).Computed)
	assert.True(t, nested["status"].(schema.Int64Attribute).Computed)
	assert.True(t, nested["category"].(schema.StringAttribute).Computed)
	assert.True(t, nested["instance_desc"].(schema.StringAttribute).Computed)
	assert.True(t, nested["grafana_dashboard_url"].(schema.StringAttribute).Computed)
	assert.True(t, nested["monitor_name"].(schema.StringAttribute).Computed)
	assert.True(t, nested["monitor_type"].(schema.StringAttribute).Computed)

	assert.Len(t, nested, 9)
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestMonitorExporterIntegrations_ReadBasic tests a successful read with one
// record, asserting every query input reaches the API request and every leaf
// field is read back.
func TestMonitorExporterIntegrations_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribeExporterIntegrations", func(request *monitorv20180724.DescribeExporterIntegrationsRequest) (*monitorv20180724.DescribeExporterIntegrationsResponse, error) {
		if request.InstanceId == nil || *request.InstanceId != "prom-12345" {
			t.Errorf("expected instance_id to be passed to the API request, got %v", request.InstanceId)
		}
		if request.KubeType == nil || *request.KubeType != 1 {
			t.Errorf("expected kube_type to be passed to the API request, got %v", request.KubeType)
		}
		if request.ClusterId == nil || *request.ClusterId != "cls-12345" {
			t.Errorf("expected cluster_id to be passed to the API request, got %v", request.ClusterId)
		}
		if request.Kind == nil || *request.Kind != "mysql-exporter" {
			t.Errorf("expected kind to be passed to the API request, got %v", request.Kind)
		}
		if request.Name == nil || *request.Name != "tf-test" {
			t.Errorf("expected name to be passed to the API request, got %v", request.Name)
		}

		return &monitorv20180724.DescribeExporterIntegrationsResponse{Response: &monitorv20180724.DescribeExporterIntegrationsResponseParams{
			IntegrationSet: []*monitorv20180724.IntegrationConfiguration{
				{
					Name:                monitorExporterIntegrationsStr("tf-test"),
					Kind:                monitorExporterIntegrationsStr("mysql-exporter"),
					Content:             monitorExporterIntegrationsStr("content-yaml"),
					Status:              monitorExporterIntegrationsInt64(2),
					Category:            monitorExporterIntegrationsStr("tke"),
					InstanceDesc:        monitorExporterIntegrationsStr("instance-desc"),
					GrafanaDashboardURL: monitorExporterIntegrationsStr("https://grafana.example.com/d/abc"),
					MonitorName:         monitorExporterIntegrationsStr("pod-monitor"),
					MonitorType:         monitorExporterIntegrationsStr("PodMonitor"),
				},
			},
			RequestId: monitorExporterIntegrationsStr("fake-request-id"),
		}}, nil
	})

	ds := svmonitor.NewMonitorExporterIntegrationsDataSource().(*svmonitor.MonitorExporterIntegrationsDataSource)
	setMonitorExporterIntegrationsClient(ds, client)

	sch := monitorExporterIntegrationsSchema(t)
	raw := buildMonitorExporterIntegrationsRawValue("prom-12345", "cls-12345", "mysql-exporter", "tf-test", 1)
	req := newMonitorExporterIntegrationsReadRequest(sch, raw)
	resp := newMonitorExporterIntegrationsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svmonitor.MonitorExporterIntegrationsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// the state id is a random token
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.IntegrationSet.IsNull())

	var items []svmonitor.MonitorExporterIntegrationItemModel
	resp.Diagnostics.Append(result.IntegrationSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "tf-test", items[0].Name.ValueString())
	assert.Equal(t, "mysql-exporter", items[0].Kind.ValueString())
	assert.Equal(t, "content-yaml", items[0].Content.ValueString())
	assert.Equal(t, int64(2), items[0].Status.ValueInt64())
	assert.Equal(t, "tke", items[0].Category.ValueString())
	assert.Equal(t, "instance-desc", items[0].InstanceDesc.ValueString())
	assert.Equal(t, "https://grafana.example.com/d/abc", items[0].GrafanaDashboardURL.ValueString())
	assert.Equal(t, "pod-monitor", items[0].MonitorName.ValueString())
	assert.Equal(t, "PodMonitor", items[0].MonitorType.ValueString())
}

// TestMonitorExporterIntegrations_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestMonitorExporterIntegrations_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribeExporterIntegrations", func(request *monitorv20180724.DescribeExporterIntegrationsRequest) (*monitorv20180724.DescribeExporterIntegrationsResponse, error) {
		return &monitorv20180724.DescribeExporterIntegrationsResponse{Response: &monitorv20180724.DescribeExporterIntegrationsResponseParams{}}, nil
	})

	ds := svmonitor.NewMonitorExporterIntegrationsDataSource().(*svmonitor.MonitorExporterIntegrationsDataSource)
	setMonitorExporterIntegrationsClient(ds, client)

	sch := monitorExporterIntegrationsSchema(t)
	raw := buildMonitorExporterIntegrationsRawValue("prom-12345", "cls-12345", "mysql-exporter", "tf-test", 1)
	req := newMonitorExporterIntegrationsReadRequest(sch, raw)
	resp := newMonitorExporterIntegrationsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svmonitor.MonitorExporterIntegrationsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.IntegrationSet.IsNull())

	var items []svmonitor.MonitorExporterIntegrationItemModel
	resp.Diagnostics.Append(result.IntegrationSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestMonitorExporterIntegrations_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestMonitorExporterIntegrations_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribeExporterIntegrations", func(request *monitorv20180724.DescribeExporterIntegrationsRequest) (*monitorv20180724.DescribeExporterIntegrationsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svmonitor.NewMonitorExporterIntegrationsDataSource().(*svmonitor.MonitorExporterIntegrationsDataSource)
	setMonitorExporterIntegrationsClient(ds, client)

	sch := monitorExporterIntegrationsSchema(t)
	raw := buildMonitorExporterIntegrationsRawValue("prom-12345", "cls-12345", "mysql-exporter", "tf-test", 1)
	req := newMonitorExporterIntegrationsReadRequest(sch, raw)
	resp := newMonitorExporterIntegrationsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
