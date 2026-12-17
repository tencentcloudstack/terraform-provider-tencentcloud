package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneLogEventStr(s string) *string    { return &s }
func tioneLogEventUint64(v uint64) *uint64 { return &v }

// tioneLogEventSchema returns the framework data source schema used to build
// the raw config/state value.
func tioneLogEventSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneLogEventDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneLogEventFilterType builds the tftypes.Object type of a filters element.
func tioneLogEventFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneLogEventContentItemType builds the tftypes.Object type of a content
// element.
func tioneLogEventContentItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"message":    tftypes.String,
			"pod_name":   tftypes.String,
			"timestamp":  tftypes.String,
			"pkg_id":     tftypes.String,
			"pkg_log_id": tftypes.String,
		},
	}
}

// tioneLogEventEventType builds the tftypes.Object type of an events element.
func tioneLogEventEventType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"message":         tftypes.String,
			"first_timestamp": tftypes.String,
			"last_timestamp":  tftypes.String,
			"count":           tftypes.Number,
			"type":            tftypes.String,
			"resource_kind":   tftypes.String,
			"resource_name":   tftypes.String,
		},
	}
}

// tioneLogEventRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func tioneLogEventRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"service":       tftypes.String,
			"ti_project_id": tftypes.String,
			"service_id":    tftypes.String,
			"start_time":    tftypes.String,
			"end_time":      tftypes.String,
			"pod_name":      tftypes.String,
			"log_stream":    tftypes.String,
			"order":         tftypes.String,
			"order_field":   tftypes.String,
			"filters":       tftypes.List{ElementType: tioneLogEventFilterType()},
			"content":       tftypes.List{ElementType: tioneLogEventContentItemType()},
			"events":        tftypes.List{ElementType: tioneLogEventEventType()},
		},
	}
}

// buildTioneLogEventRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTioneLogEventRawValue(service, tiProjectId, serviceId, podName string, withFilter bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilter {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneLogEventFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneLogEventFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "Key"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "error")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, false),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneLogEventFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"service":       tftypes.NewValue(tftypes.String, service),
		"ti_project_id": tftypes.NewValue(tftypes.String, tiProjectId),
		"service_id":    tftypes.NewValue(tftypes.String, serviceId),
		"start_time":    tftypes.NewValue(tftypes.String, nil),
		"end_time":      tftypes.NewValue(tftypes.String, nil),
		"pod_name":      tftypes.NewValue(tftypes.String, podName),
		"log_stream":    tftypes.NewValue(tftypes.String, nil),
		"order":         tftypes.NewValue(tftypes.String, nil),
		"order_field":   tftypes.NewValue(tftypes.String, nil),
		"filters":       filtersVal,
		"content":       tftypes.NewValue(tftypes.List{ElementType: tioneLogEventContentItemType()}, nil),
		"events":        tftypes.NewValue(tftypes.List{ElementType: tioneLogEventEventType()}, nil),
	}

	return tftypes.NewValue(tioneLogEventRootType(), attrs)
}

// setTioneLogEventClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTioneLogEventClient(d *svtione.TioneLogEventDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneLogEventReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneLogEventReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneLogEvent_MetadataAndSchema validates metadata and schema definition.
func TestTioneLogEvent_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneLogEventDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_log_event", metaResp.TypeName)

	sch := tioneLogEventSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["service"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["service_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["start_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["end_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["pod_name"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["log_stream"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["content"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["events"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneLogEvent_ReadBasic tests a successful read of both logs and events
// and asserts the query inputs reach both API requests and every leaf field
// is read back.
func TestTioneLogEvent_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		if request.Service == nil || *request.Service != "INFER" {
			t.Errorf("expected service INFER to be passed to the DescribeLogs request, got %v", request.Service)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0 to be passed to the DescribeLogs request, got %v", request.TiProjectId)
		}
		if request.ServiceId == nil || *request.ServiceId != "tf-test-service" {
			t.Errorf("expected service_id to be passed to the DescribeLogs request, got %v", request.ServiceId)
		}
		if request.PodName == nil || *request.PodName != "tf-test-pod*" {
			t.Errorf("expected pod_name to be passed to the DescribeLogs request, got %v", request.PodName)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter on the DescribeLogs request, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Key" {
			t.Errorf("expected filter name Key, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "error" {
			t.Errorf("expected filter values [error], got %v", request.Filters[0].Values)
		}

		return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
			Context: tioneLogEventStr("fake-cursor"),
			Content: []*tionev20211111.LogIdentity{
				{
					Id:        tioneLogEventStr("log-12345"),
					Message:   tioneLogEventStr("tf test log line"),
					PodName:   tioneLogEventStr("tf-test-pod-0"),
					Timestamp: tioneLogEventStr("2024-01-01T00:00:00Z"),
					PkgId:     tioneLogEventStr("pkg-123"),
					PkgLogId:  tioneLogEventStr("pkglog-456"),
				},
			},
			RequestId: tioneLogEventStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		if request.Service == nil || *request.Service != "INFER" {
			t.Errorf("expected service INFER to be passed to the DescribeEvents request, got %v", request.Service)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0 to be passed to the DescribeEvents request, got %v", request.TiProjectId)
		}
		if request.ServiceId == nil || *request.ServiceId != "tf-test-service" {
			t.Errorf("expected service_id to be passed to the DescribeEvents request, got %v", request.ServiceId)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter on the DescribeEvents request, got %d", len(request.Filters))
		}

		return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
			Events: []*tionev20211111.Event{
				{
					Id:             tioneLogEventStr("event-12345"),
					Message:        tioneLogEventStr("tf test event message"),
					FirstTimestamp: tioneLogEventStr("2024-01-01T00:00:00Z"),
					LastTimestamp:  tioneLogEventStr("2024-01-01T01:00:00Z"),
					Count:          tioneLogEventUint64(3),
					Type:           tioneLogEventStr("Warning"),
					ResourceKind:   tioneLogEventStr("Pod"),
					ResourceName:   tioneLogEventStr("tf-test-pod-0"),
				},
			},
			TotalCount: tioneLogEventUint64(1),
			RequestId:  tioneLogEventStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneLogEventDataSource().(*svtione.TioneLogEventDataSource)
	setTioneLogEventClient(ds, client)

	sch := tioneLogEventSchema(t)
	raw := buildTioneLogEventRawValue("INFER", "0", "tf-test-service", "tf-test-pod*", true)
	req := newTioneLogEventReadRequest(sch, raw)
	resp := newTioneLogEventReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneLogEventDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Content.IsNull())
	var logItems []svtione.LogIdentityItemModel
	resp.Diagnostics.Append(result.Content.ElementsAs(context.Background(), &logItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, logItems, 1)

	assert.Equal(t, "log-12345", logItems[0].Id.ValueString())
	assert.Equal(t, "tf test log line", logItems[0].Message.ValueString())
	assert.Equal(t, "tf-test-pod-0", logItems[0].PodName.ValueString())
	assert.Equal(t, "2024-01-01T00:00:00Z", logItems[0].Timestamp.ValueString())
	assert.Equal(t, "pkg-123", logItems[0].PkgId.ValueString())
	assert.Equal(t, "pkglog-456", logItems[0].PkgLogId.ValueString())

	assert.False(t, result.Events.IsNull())
	var eventItems []svtione.EventItemModel
	resp.Diagnostics.Append(result.Events.ElementsAs(context.Background(), &eventItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, eventItems, 1)

	assert.Equal(t, "event-12345", eventItems[0].Id.ValueString())
	assert.Equal(t, "tf test event message", eventItems[0].Message.ValueString())
	assert.Equal(t, "2024-01-01T00:00:00Z", eventItems[0].FirstTimestamp.ValueString())
	assert.Equal(t, "2024-01-01T01:00:00Z", eventItems[0].LastTimestamp.ValueString())
	assert.Equal(t, int64(3), eventItems[0].Count.ValueInt64())
	assert.Equal(t, "Warning", eventItems[0].Type.ValueString())
	assert.Equal(t, "Pod", eventItems[0].ResourceKind.ValueString())
	assert.Equal(t, "tf-test-pod-0", eventItems[0].ResourceName.ValueString())
}

// TestTioneLogEvent_ReadEmpty covers an empty result from both APIs: a
// legitimate answer, not a failure — the data source must succeed with empty
// lists.
func TestTioneLogEvent_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{}}, nil
	})

	ds := svtione.NewTioneLogEventDataSource().(*svtione.TioneLogEventDataSource)
	setTioneLogEventClient(ds, client)

	sch := tioneLogEventSchema(t)
	raw := buildTioneLogEventRawValue("TRAIN", "", "", "", false)
	req := newTioneLogEventReadRequest(sch, raw)
	resp := newTioneLogEventReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneLogEventDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Content.IsNull())

	var logItems []svtione.LogIdentityItemModel
	resp.Diagnostics.Append(result.Content.ElementsAs(context.Background(), &logItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, logItems, 0)

	assert.False(t, result.Events.IsNull())

	var eventItems []svtione.EventItemModel
	resp.Diagnostics.Append(result.Events.ElementsAs(context.Background(), &eventItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, eventItems, 0)
}

// TestTioneLogEvent_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTioneLogEvent_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		t.Errorf("DescribeEvents must not be called when DescribeLogs failed")

		return &tionev20211111.DescribeEventsResponse{}, nil
	})

	ds := svtione.NewTioneLogEventDataSource().(*svtione.TioneLogEventDataSource)
	setTioneLogEventClient(ds, client)

	sch := tioneLogEventSchema(t)
	raw := buildTioneLogEventRawValue("TRAIN", "", "", "", false)
	req := newTioneLogEventReadRequest(sch, raw)
	resp := newTioneLogEventReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneLogEventService_DescribeLogsAllPages verifies that the service
// layer drives the cursor-based paging of DescribeLogs itself and returns the
// complete set across pages.
func TestTioneLogEventService_DescribeLogsAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 1000.
		if request.Limit == nil || *request.Limit != 1000 {
			t.Errorf("expected Limit 1000 on call %d, got %v", callCount, request.Limit)
		}
		switch callCount {
		case 1:
			if request.Context != nil {
				t.Errorf("expected no cursor on the first call, got %v", *request.Context)
			}
			logs := make([]*tionev20211111.LogIdentity, 0, 1000)
			for i := 0; i < 1000; i++ {
				logs = append(logs, &tionev20211111.LogIdentity{
					Id:      tioneLogEventStr(fmt.Sprintf("log-page1-%d", i)),
					PodName: tioneLogEventStr("tf-test-pod-0"),
				})
			}

			return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
				Context:   tioneLogEventStr("cursor-1"),
				Content:   logs,
				RequestId: tioneLogEventStr("fake-request-id"),
			}}, nil
		case 2:
			if request.Context == nil || *request.Context != "cursor-1" {
				t.Errorf("expected cursor cursor-1 on the second call, got %v", request.Context)
			}

			return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
				Context: tioneLogEventStr(""),
				Content: []*tionev20211111.LogIdentity{
					{Id: tioneLogEventStr("log-page2-0"), PodName: tioneLogEventStr("tf-test-pod-0")},
				},
				RequestId: tioneLogEventStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeLogsResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeLogsRequest := tionev20211111.NewDescribeLogsRequest()
	describeLogsRequest.Service = tioneLogEventStr("TRAIN")

	logs, err := service.DescribeLogs(context.Background(), describeLogsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(logs) != 1001 {
		t.Fatalf("expected 1001 logs across pages, got %d", len(logs))
	}
	if logs[0].Id == nil || *logs[0].Id != "log-page1-0" {
		t.Errorf("unexpected first log id: %v", logs[0].Id)
	}
	if logs[1000].Id == nil || *logs[1000].Id != "log-page2-0" {
		t.Errorf("unexpected last log id: %v", logs[1000].Id)
	}
}

// TestTioneLogEventService_DescribeEventsAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal).
func TestTioneLogEventService_DescribeEventsAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 100.
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset uint64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on the first call, got %d", offset)
			}
			events := make([]*tionev20211111.Event, 0, 100)
			for i := 0; i < 100; i++ {
				events = append(events, &tionev20211111.Event{
					Id:           tioneLogEventStr(fmt.Sprintf("event-page1-%d", i)),
					Type:         tioneLogEventStr("Normal"),
					ResourceKind: tioneLogEventStr("Pod"),
				})
			}

			return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
				Events:    events,
				RequestId: tioneLogEventStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on the second call, got %d", offset)
			}

			return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
				Events: []*tionev20211111.Event{
					{Id: tioneLogEventStr("event-page2-0"), Type: tioneLogEventStr("Warning"), ResourceKind: tioneLogEventStr("Pod")},
				},
				RequestId: tioneLogEventStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeEventsResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeEventsRequest := tionev20211111.NewDescribeEventsRequest()
	describeEventsRequest.Service = tioneLogEventStr("TRAIN")

	events, err := service.DescribeEvents(context.Background(), describeEventsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(events) != 101 {
		t.Fatalf("expected 101 events across pages, got %d", len(events))
	}
	if events[0].Id == nil || *events[0].Id != "event-page1-0" {
		t.Errorf("unexpected first event id: %v", events[0].Id)
	}
	if events[100].Id == nil || *events[100].Id != "event-page2-0" {
		t.Errorf("unexpected last event id: %v", events[100].Id)
	}
}
