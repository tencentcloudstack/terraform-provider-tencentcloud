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

func monitorPrometheusTargetsTmpStr(s string) *string { return &s }
func monitorPrometheusTargetsTmpUint64(v uint64) *uint64 {
	return &v
}

// monitorPrometheusTargetsTmpSchema returns the framework data source schema
// used to build the raw config/state value.
func monitorPrometheusTargetsTmpSchema(t *testing.T) schema.Schema {
	t.Helper()

	d := svmonitor.NewMonitorPrometheusTargetsTmpDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

func monitorPrometheusTargetsTmpTargetType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"url":   tftypes.String,
			"state": tftypes.String,
		},
	}
}

func monitorPrometheusTargetsTmpJobType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"targets":  tftypes.List{ElementType: monitorPrometheusTargetsTmpTargetType()},
			"job_name": tftypes.String,
			"total":    tftypes.Number,
			"up":       tftypes.Number,
		},
	}
}

// monitorPrometheusTargetsTmpRootType mirrors every schema attribute.
func monitorPrometheusTargetsTmpRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":           tftypes.String,
			"instance_id":  tftypes.String,
			"cluster_id":   tftypes.String,
			"cluster_type": tftypes.String,
			"filters": tftypes.List{ElementType: tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"type":   tftypes.String,
					"key":    tftypes.String,
					"value":  tftypes.String,
					"name":   tftypes.String,
					"values": tftypes.List{ElementType: tftypes.String},
				},
			}},
			"jobs": tftypes.List{ElementType: monitorPrometheusTargetsTmpJobType()},
		},
	}
}

// buildMonitorPrometheusTargetsTmpRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildMonitorPrometheusTargetsTmpRawValue(instanceId, clusterId, clusterType string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, nil),
		"instance_id":  tftypes.NewValue(tftypes.String, instanceId),
		"cluster_id":   tftypes.NewValue(tftypes.String, clusterId),
		"cluster_type": tftypes.NewValue(tftypes.String, clusterType),
		"filters": tftypes.NewValue(tftypes.List{ElementType: tftypes.Object{
			AttributeTypes: map[string]tftypes.Type{
				"type":   tftypes.String,
				"key":    tftypes.String,
				"value":  tftypes.String,
				"name":   tftypes.String,
				"values": tftypes.List{ElementType: tftypes.String},
			},
		}}, nil),
		"jobs": tftypes.NewValue(tftypes.List{ElementType: monitorPrometheusTargetsTmpJobType()}, nil),
	}

	return tftypes.NewValue(monitorPrometheusTargetsTmpRootType(), attrs)
}

// setMonitorPrometheusTargetsTmpClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setMonitorPrometheusTargetsTmpClient(d *svmonitor.MonitorPrometheusTargetsTmpDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newMonitorPrometheusTargetsTmpReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newMonitorPrometheusTargetsTmpReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestMonitorPrometheusTargetsTmp_MetadataAndSchema validates metadata and
// schema definition.
func TestMonitorPrometheusTargetsTmp_MetadataAndSchema(t *testing.T) {
	d := svmonitor.NewMonitorPrometheusTargetsTmpDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_monitor_prometheus_targets_tmp", metaResp.TypeName)

	sch := monitorPrometheusTargetsTmpSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["instance_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["cluster_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["cluster_type"].(schema.StringAttribute).Optional)
	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Optional)
	jobs := attrs["jobs"].(schema.ListNestedAttribute)
	assert.True(t, jobs.Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestMonitorPrometheusTargetsTmp_ReadBasic tests a successful read with one
// job and asserts every leaf field is read back.
func TestMonitorPrometheusTargetsTmp_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribePrometheusTargetsTMP", func(request *monitorv20180724.DescribePrometheusTargetsTMPRequest) (*monitorv20180724.DescribePrometheusTargetsTMPResponse, error) {
		if request.InstanceId == nil || *request.InstanceId != "prom-12345" {
			t.Errorf("expected instance id to be passed to the API request")
		}
		if request.ClusterId == nil || *request.ClusterId != "cls-12345" {
			t.Errorf("expected cluster id to be passed to the API request")
		}
		if request.ClusterType == nil || *request.ClusterType != "tke" {
			t.Errorf("expected cluster type to be passed to the API request")
		}

		return &monitorv20180724.DescribePrometheusTargetsTMPResponse{Response: &monitorv20180724.DescribePrometheusTargetsTMPResponseParams{
			Jobs: []*monitorv20180724.PrometheusJobTargets{
				{
					JobName: monitorPrometheusTargetsTmpStr("tf-job"),
					Total:   monitorPrometheusTargetsTmpUint64(2),
					Up:      monitorPrometheusTargetsTmpUint64(1),
					Targets: []*monitorv20180724.PrometheusTarget{
						{
							Url:   monitorPrometheusTargetsTmpStr("http://1.1.1.1:9000"),
							State: monitorPrometheusTargetsTmpStr("up"),
						},
						{
							Url:   monitorPrometheusTargetsTmpStr("http://1.1.1.2:9000"),
							State: monitorPrometheusTargetsTmpStr("down"),
						},
					},
				},
			},
			RequestId: monitorPrometheusTargetsTmpStr("fake-request-id"),
		}}, nil
	})

	ds := svmonitor.NewMonitorPrometheusTargetsTmpDataSource().(*svmonitor.MonitorPrometheusTargetsTmpDataSource)
	setMonitorPrometheusTargetsTmpClient(ds, client)

	sch := monitorPrometheusTargetsTmpSchema(t)
	raw := buildMonitorPrometheusTargetsTmpRawValue("prom-12345", "cls-12345", "tke")
	req := newMonitorPrometheusTargetsTmpReadRequest(sch, raw)
	resp := newMonitorPrometheusTargetsTmpReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svmonitor.MonitorPrometheusTargetsTmpDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Jobs.IsNull())

	var jobs []svmonitor.MonitorPrometheusTargetsTmpJobModel
	resp.Diagnostics.Append(result.Jobs.ElementsAs(context.Background(), &jobs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, jobs, 1)

	assert.Equal(t, "tf-job", jobs[0].JobName.ValueString())
	assert.Equal(t, int64(2), jobs[0].Total.ValueInt64())
	assert.Equal(t, int64(1), jobs[0].Up.ValueInt64())

	var targets []svmonitor.MonitorPrometheusTargetsTmpTargetModel
	resp.Diagnostics.Append(jobs[0].Targets.ElementsAs(context.Background(), &targets, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, targets, 2)

	assert.Equal(t, "http://1.1.1.1:9000", targets[0].Url.ValueString())
	assert.Equal(t, "up", targets[0].State.ValueString())
	assert.Equal(t, "http://1.1.1.2:9000", targets[1].Url.ValueString())
	assert.Equal(t, "down", targets[1].State.ValueString())
}

// TestMonitorPrometheusTargetsTmp_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestMonitorPrometheusTargetsTmp_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribePrometheusTargetsTMP", func(request *monitorv20180724.DescribePrometheusTargetsTMPRequest) (*monitorv20180724.DescribePrometheusTargetsTMPResponse, error) {
		return &monitorv20180724.DescribePrometheusTargetsTMPResponse{Response: &monitorv20180724.DescribePrometheusTargetsTMPResponseParams{}}, nil
	})

	ds := svmonitor.NewMonitorPrometheusTargetsTmpDataSource().(*svmonitor.MonitorPrometheusTargetsTmpDataSource)
	setMonitorPrometheusTargetsTmpClient(ds, client)

	sch := monitorPrometheusTargetsTmpSchema(t)
	raw := buildMonitorPrometheusTargetsTmpRawValue("prom-12345", "cls-12345", "tke")
	req := newMonitorPrometheusTargetsTmpReadRequest(sch, raw)
	resp := newMonitorPrometheusTargetsTmpReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svmonitor.MonitorPrometheusTargetsTmpDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Jobs.IsNull())

	var jobs []svmonitor.MonitorPrometheusTargetsTmpJobModel
	resp.Diagnostics.Append(result.Jobs.ElementsAs(context.Background(), &jobs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, jobs, 0)
}

// TestMonitorPrometheusTargetsTmp_ReadApiError covers an API-level failure.
func TestMonitorPrometheusTargetsTmp_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)
	patches.ApplyMethodFunc(monitorClient, "DescribePrometheusTargetsTMP", func(request *monitorv20180724.DescribePrometheusTargetsTMPRequest) (*monitorv20180724.DescribePrometheusTargetsTMPResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svmonitor.NewMonitorPrometheusTargetsTmpDataSource().(*svmonitor.MonitorPrometheusTargetsTmpDataSource)
	setMonitorPrometheusTargetsTmpClient(ds, client)

	sch := monitorPrometheusTargetsTmpSchema(t)
	raw := buildMonitorPrometheusTargetsTmpRawValue("prom-12345", "cls-12345", "tke")
	req := newMonitorPrometheusTargetsTmpReadRequest(sch, raw)
	resp := newMonitorPrometheusTargetsTmpReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestMonitorPrometheusTargetsTmpService_ReadAllPages verifies that the
// service layer loops through every page with the documented page size 200
// and returns the complete set.
func TestMonitorPrometheusTargetsTmpService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	monitorClient := &monitorv20180724.Client{}
	patches.ApplyMethodReturn(client, "UseMonitorV20180724Client", monitorClient)

	callCount := 0
	patches.ApplyMethodFunc(monitorClient, "DescribePrometheusTargetsTMP", func(request *monitorv20180724.DescribePrometheusTargetsTMPRequest) (*monitorv20180724.DescribePrometheusTargetsTMPResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 200 {
			t.Errorf("expected Limit 200 on call %d, got %v", callCount, request.Limit)
		}

		var offset uint64
		if request.Offset != nil {
			offset = *request.Offset
		}

		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}

			jobs := make([]*monitorv20180724.PrometheusJobTargets, 0, 200)
			for i := 0; i < 200; i++ {
				jobs = append(jobs, &monitorv20180724.PrometheusJobTargets{
					JobName: monitorPrometheusTargetsTmpStr(fmt.Sprintf("job-page1-%d", i)),
					Total:   monitorPrometheusTargetsTmpUint64(1),
					Up:      monitorPrometheusTargetsTmpUint64(1),
				})
			}

			return &monitorv20180724.DescribePrometheusTargetsTMPResponse{Response: &monitorv20180724.DescribePrometheusTargetsTMPResponseParams{
				Jobs:      jobs,
				RequestId: monitorPrometheusTargetsTmpStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 200 {
				t.Errorf("expected offset 200 on second call, got %d", offset)
			}

			return &monitorv20180724.DescribePrometheusTargetsTMPResponse{Response: &monitorv20180724.DescribePrometheusTargetsTMPResponseParams{
				Jobs: []*monitorv20180724.PrometheusJobTargets{
					{
						JobName: monitorPrometheusTargetsTmpStr("job-page2-0"),
						Total:   monitorPrometheusTargetsTmpUint64(1),
						Up:      monitorPrometheusTargetsTmpUint64(0),
					},
				},
				RequestId: monitorPrometheusTargetsTmpStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &monitorv20180724.DescribePrometheusTargetsTMPResponse{}, nil
		}
	})

	service := svmonitor.NewMonitorService(client)
	describePrometheusTargetsTMPRequest := monitorv20180724.NewDescribePrometheusTargetsTMPRequest()
	describePrometheusTargetsTMPRequest.InstanceId = monitorPrometheusTargetsTmpStr("prom-12345")
	describePrometheusTargetsTMPRequest.ClusterId = monitorPrometheusTargetsTmpStr("cls-12345")

	jobs, err := service.DescribePrometheusTargetsTMP(context.Background(), describePrometheusTargetsTMPRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(jobs) != 201 {
		t.Fatalf("expected 201 jobs across pages, got %d", len(jobs))
	}
	if jobs[0].JobName == nil || *jobs[0].JobName != "job-page1-0" {
		t.Errorf("unexpected first job name: %v", jobs[0].JobName)
	}
	if jobs[200].JobName == nil || *jobs[200].JobName != "job-page2-0" {
		t.Errorf("unexpected last job name: %v", jobs[200].JobName)
	}
}
