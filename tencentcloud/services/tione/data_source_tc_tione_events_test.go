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

func tioneEventsStr(s string) *string    { return &s }
func tioneEventsUint64(v uint64) *uint64 { return &v }

// tioneEventsSchema returns the framework data source schema used to build
// the raw config/state value.
func tioneEventsSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneEventsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneEventsFilterType builds the tftypes.Object type for a filters element.
func tioneEventsFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneEventsItemType builds the tftypes.Object type for an events element.
func tioneEventsItemType() tftypes.Object {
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

// tioneEventsRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func tioneEventsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"service":       tftypes.String,
			"ti_project_id": tftypes.String,
			"service_id":    tftypes.String,
			"start_time":    tftypes.String,
			"end_time":      tftypes.String,
			"order":         tftypes.String,
			"order_field":   tftypes.String,
			"filters":       tftypes.List{ElementType: tioneEventsFilterType()},
			"events":        tftypes.List{ElementType: tioneEventsItemType()},
		},
	}
}

// buildTioneEventsRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTioneEventsRawValue(withFilters bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilters {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneEventsFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneEventsFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "Type"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "Warning")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneEventsFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"service":       tftypes.NewValue(tftypes.String, "NOTEBOOK"),
		"ti_project_id": tftypes.NewValue(tftypes.String, "0"),
		"service_id":    tftypes.NewValue(tftypes.String, "nb-pod-12345"),
		"start_time":    tftypes.NewValue(tftypes.String, "2024-11-14T00:00:00+08:00"),
		"end_time":      tftypes.NewValue(tftypes.String, "2024-11-15T00:00:00+08:00"),
		"order":         tftypes.NewValue(tftypes.String, "DESC"),
		"order_field":   tftypes.NewValue(tftypes.String, "LastTimestamp"),
		"filters":       filtersVal,
		"events":        tftypes.NewValue(tftypes.List{ElementType: tioneEventsItemType()}, nil),
	}

	return tftypes.NewValue(tioneEventsRootType(), attrs)
}

// setTioneEventsClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTioneEventsClient(d *svtione.TioneEventsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneEventsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneEventsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneEvents_MetadataAndSchema validates metadata and schema definition.
func TestTioneEvents_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneEventsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_events", metaResp.TypeName)

	sch := tioneEventsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["service"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["service_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["start_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["end_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["events"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	itemNested := attrs["events"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["message"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["first_timestamp"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["last_timestamp"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["count"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["type"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["resource_kind"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["resource_name"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneEvents_ReadBasic tests a successful read with query inputs and
// asserts every leaf field is read back.
func TestTioneEvents_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		if request.Service == nil || *request.Service != "NOTEBOOK" {
			t.Errorf("expected service NOTEBOOK to be passed to the API request, got %v", request.Service)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0, got %v", request.TiProjectId)
		}
		if request.ServiceId == nil || *request.ServiceId != "nb-pod-12345" {
			t.Errorf("expected service_id nb-pod-12345, got %v", request.ServiceId)
		}
		if request.StartTime == nil || *request.StartTime != "2024-11-14T00:00:00+08:00" {
			t.Errorf("expected start_time to be passed, got %v", request.StartTime)
		}
		if request.EndTime == nil || *request.EndTime != "2024-11-15T00:00:00+08:00" {
			t.Errorf("expected end_time to be passed, got %v", request.EndTime)
		}
		if request.Order == nil || *request.Order != "DESC" {
			t.Errorf("expected order DESC, got %v", request.Order)
		}
		if request.OrderField == nil || *request.OrderField != "LastTimestamp" {
			t.Errorf("expected order_field LastTimestamp, got %v", request.OrderField)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Type" {
			t.Errorf("expected filter name Type, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "Warning" {
			t.Errorf("expected filter values [Warning], got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Negative == nil || *request.Filters[0].Negative != false {
			t.Errorf("expected filter negative false, got %v", request.Filters[0].Negative)
		}
		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy true, got %v", request.Filters[0].Fuzzy)
		}

		return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
			TotalCount: tioneEventsUint64(1),
			Events: []*tionev20211111.Event{
				{
					Id:             tioneEventsStr("event-12345"),
					Message:        tioneEventsStr("event message"),
					FirstTimestamp: tioneEventsStr("2024-11-14T10:00:00+08:00"),
					LastTimestamp:  tioneEventsStr("2024-11-14T11:00:00+08:00"),
					Count:          tioneEventsUint64(3),
					Type:           tioneEventsStr("Warning"),
					ResourceKind:   tioneEventsStr("Pod"),
					ResourceName:   tioneEventsStr("nb-pod-12345"),
				},
			},
			RequestId: tioneEventsStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneEventsDataSource().(*svtione.TioneEventsDataSource)
	setTioneEventsClient(ds, client)

	sch := tioneEventsSchema(t)
	raw := buildTioneEventsRawValue(true)
	req := newTioneEventsReadRequest(sch, raw)
	resp := newTioneEventsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneEventsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Events.IsNull())

	var items []svtione.TioneEventsItemModel
	resp.Diagnostics.Append(result.Events.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "event-12345", items[0].Id.ValueString())
	assert.Equal(t, "event message", items[0].Message.ValueString())
	assert.Equal(t, "2024-11-14T10:00:00+08:00", items[0].FirstTimestamp.ValueString())
	assert.Equal(t, "2024-11-14T11:00:00+08:00", items[0].LastTimestamp.ValueString())
	assert.Equal(t, int64(3), items[0].Count.ValueInt64())
	assert.Equal(t, "Warning", items[0].Type.ValueString())
	assert.Equal(t, "Pod", items[0].ResourceKind.ValueString())
	assert.Equal(t, "nb-pod-12345", items[0].ResourceName.ValueString())
}

// TestTioneEvents_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestTioneEvents_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{}}, nil
	})

	ds := svtione.NewTioneEventsDataSource().(*svtione.TioneEventsDataSource)
	setTioneEventsClient(ds, client)

	sch := tioneEventsSchema(t)
	raw := buildTioneEventsRawValue(false)
	req := newTioneEventsReadRequest(sch, raw)
	resp := newTioneEventsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneEventsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Events.IsNull())

	var items []svtione.TioneEventsItemModel
	resp.Diagnostics.Append(result.Events.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneEvents_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTioneEvents_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneEventsDataSource().(*svtione.TioneEventsDataSource)
	setTioneEventsClient(ds, client)

	sch := tioneEventsSchema(t)
	raw := buildTioneEventsRawValue(false)
	req := newTioneEventsReadRequest(sch, raw)
	resp := newTioneEventsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneEventsService_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set.
func TestTioneEventsService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeEvents", func(request *tionev20211111.DescribeEventsRequest) (*tionev20211111.DescribeEventsResponse, error) {
		callCount++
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
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			events := make([]*tionev20211111.Event, 0, 100)
			for i := 0; i < 100; i++ {
				events = append(events, &tionev20211111.Event{
					Id:   tioneEventsStr(fmt.Sprintf("event-page1-%d", i)),
					Type: tioneEventsStr("Normal"),
				})
			}

			return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
				TotalCount: tioneEventsUint64(101),
				Events:     events,
				RequestId:  tioneEventsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeEventsResponse{Response: &tionev20211111.DescribeEventsResponseParams{
				TotalCount: tioneEventsUint64(101),
				Events: []*tionev20211111.Event{
					{Id: tioneEventsStr("event-page2-0"), Type: tioneEventsStr("Warning")},
				},
				RequestId: tioneEventsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeEventsResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeEventsRequest := tionev20211111.NewDescribeEventsRequest()
	describeEventsRequest.Service = tioneEventsStr("NOTEBOOK")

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
