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

func tioneLogsStr(s string) *string { return &s }

// tioneLogsSchema returns the framework data source schema used to build the
// raw config/state value.
func tioneLogsSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneLogsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneLogsFilterType builds the tftypes.Object type for a filters element.
func tioneLogsFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneLogsItemType builds the tftypes.Object type for a content element.
func tioneLogsItemType() tftypes.Object {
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

// tioneLogsRootType builds the tftypes.Object type for the data source root,
// mirroring every schema attribute.
func tioneLogsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"service":       tftypes.String,
			"ti_project_id": tftypes.String,
			"start_time":    tftypes.String,
			"end_time":      tftypes.String,
			"service_id":    tftypes.String,
			"pod_name":      tftypes.String,
			"order":         tftypes.String,
			"order_field":   tftypes.String,
			"log_stream":    tftypes.String,
			"offset":        tftypes.Number,
			"limit":         tftypes.Number,
			"filters":       tftypes.List{ElementType: tioneLogsFilterType()},
			"content":       tftypes.List{ElementType: tioneLogsItemType()},
		},
	}
}

// buildTioneLogsRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTioneLogsRawValue(withFilters bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilters {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneLogsFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneLogsFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "Key"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "error")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, false),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneLogsFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"service":       tftypes.NewValue(tftypes.String, "NOTEBOOK"),
		"ti_project_id": tftypes.NewValue(tftypes.String, "0"),
		"start_time":    tftypes.NewValue(tftypes.String, "2024-11-14T16:00:00+08:00"),
		"end_time":      tftypes.NewValue(tftypes.String, "2024-11-14T17:00:00+08:00"),
		"service_id":    tftypes.NewValue(tftypes.String, "nb-123456789"),
		"pod_name":      tftypes.NewValue(tftypes.String, "nb-pod-0"),
		"order":         tftypes.NewValue(tftypes.String, "DESC"),
		"order_field":   tftypes.NewValue(tftypes.String, "Timestamp"),
		"log_stream":    tftypes.NewValue(tftypes.String, "stdout"),
		"offset":        tftypes.NewValue(tftypes.Number, 10),
		"limit":         tftypes.NewValue(tftypes.Number, 50),
		"filters":       filtersVal,
		"content":       tftypes.NewValue(tftypes.List{ElementType: tioneLogsItemType()}, nil),
	}

	return tftypes.NewValue(tioneLogsRootType(), attrs)
}

// setTioneLogsClient injects a mock connectivity client into the data source
// instance via the Configure method.
func setTioneLogsClient(d *svtione.TioneLogsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneLogsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneLogsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneLogs_MetadataAndSchema validates metadata and schema definition.
func TestTioneLogs_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneLogsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_logs", metaResp.TypeName)

	sch := tioneLogsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["service"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["start_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["end_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["service_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["pod_name"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["log_stream"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["offset"].(schema.Int64Attribute).Optional)
	assert.True(t, attrs["limit"].(schema.Int64Attribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["content"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	itemNested := attrs["content"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["message"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["pod_name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["timestamp"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["pkg_id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["pkg_log_id"].(schema.StringAttribute).Computed)

	// Total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneLogs_ReadBasic tests a successful read with query inputs and
// asserts every leaf field is read back.
func TestTioneLogs_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		if request.Service == nil || *request.Service != "NOTEBOOK" {
			t.Errorf("expected service NOTEBOOK, got %v", request.Service)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0, got %v", request.TiProjectId)
		}
		if request.StartTime == nil || *request.StartTime != "2024-11-14T16:00:00+08:00" {
			t.Errorf("expected start_time to be passed, got %v", request.StartTime)
		}
		if request.EndTime == nil || *request.EndTime != "2024-11-14T17:00:00+08:00" {
			t.Errorf("expected end_time to be passed, got %v", request.EndTime)
		}
		if request.ServiceId == nil || *request.ServiceId != "nb-123456789" {
			t.Errorf("expected service_id nb-123456789, got %v", request.ServiceId)
		}
		if request.PodName == nil || *request.PodName != "nb-pod-0" {
			t.Errorf("expected pod_name nb-pod-0, got %v", request.PodName)
		}
		if request.Order == nil || *request.Order != "DESC" {
			t.Errorf("expected order DESC, got %v", request.Order)
		}
		if request.OrderField == nil || *request.OrderField != "Timestamp" {
			t.Errorf("expected order_field Timestamp, got %v", request.OrderField)
		}
		if request.LogStream == nil || *request.LogStream != "stdout" {
			t.Errorf("expected log_stream stdout, got %v", request.LogStream)
		}
		if request.Offset == nil || *request.Offset != 10 {
			t.Errorf("expected offset 10, got %v", request.Offset)
		}
		if request.Limit == nil || *request.Limit != 50 {
			t.Errorf("expected limit 50, got %v", request.Limit)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Key" {
			t.Errorf("expected filter name Key, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "error" {
			t.Errorf("expected filter values [error], got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Negative == nil || *request.Filters[0].Negative != false {
			t.Errorf("expected filter negative false, got %v", request.Filters[0].Negative)
		}
		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != false {
			t.Errorf("expected filter fuzzy false, got %v", request.Filters[0].Fuzzy)
		}

		return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
			Context: tioneLogsStr("next-cursor"),
			Content: []*tionev20211111.LogIdentity{
				{
					Id:        tioneLogsStr("log-12345"),
					Message:   tioneLogsStr("tf-test log message"),
					PodName:   tioneLogsStr("nb-pod-0"),
					Timestamp: tioneLogsStr("2024-11-14T16:30:00+08:00"),
					PkgId:     tioneLogsStr("pkg-12345"),
					PkgLogId:  tioneLogsStr("pkg-log-12345"),
				},
			},
			RequestId: tioneLogsStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneLogsDataSource().(*svtione.TioneLogsDataSource)
	setTioneLogsClient(ds, client)

	sch := tioneLogsSchema(t)
	raw := buildTioneLogsRawValue(true)
	req := newTioneLogsReadRequest(sch, raw)
	resp := newTioneLogsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneLogsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Content.IsNull())

	var items []svtione.TioneLogsItemModel
	resp.Diagnostics.Append(result.Content.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "log-12345", items[0].Id.ValueString())
	assert.Equal(t, "tf-test log message", items[0].Message.ValueString())
	assert.Equal(t, "nb-pod-0", items[0].PodName.ValueString())
	assert.Equal(t, "2024-11-14T16:30:00+08:00", items[0].Timestamp.ValueString())
	assert.Equal(t, "pkg-12345", items[0].PkgId.ValueString())
	assert.Equal(t, "pkg-log-12345", items[0].PkgLogId.ValueString())
}

// TestTioneLogs_ReadEmpty covers an empty result: a legitimate answer, not a
// failure — the data source must succeed with an empty list.
func TestTioneLogs_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{}}, nil
	})

	ds := svtione.NewTioneLogsDataSource().(*svtione.TioneLogsDataSource)
	setTioneLogsClient(ds, client)

	sch := tioneLogsSchema(t)
	raw := buildTioneLogsRawValue(false)
	req := newTioneLogsReadRequest(sch, raw)
	resp := newTioneLogsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneLogsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Content.IsNull())

	var items []svtione.TioneLogsItemModel
	resp.Diagnostics.Append(result.Content.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneLogs_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTioneLogs_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneLogsDataSource().(*svtione.TioneLogsDataSource)
	setTioneLogsClient(ds, client)

	sch := tioneLogsSchema(t)
	raw := buildTioneLogsRawValue(false)
	req := newTioneLogsReadRequest(sch, raw)
	resp := newTioneLogsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneLogsService_ExplicitOffsetLimit verifies that a caller-provided
// Limit switches the service to user-driven paging: one request is sent with
// the provided Offset/Limit and only that page is returned.
func TestTioneLogsService_ExplicitOffsetLimit(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
		callCount++
		if request.Offset == nil || *request.Offset != 200 {
			t.Errorf("expected offset 200, got %v", request.Offset)
		}
		if request.Limit == nil || *request.Limit != 50 {
			t.Errorf("expected limit 50, got %v", request.Limit)
		}
		if callCount > 1 {
			t.Errorf("expected a single request with an explicit limit, got call %d", callCount)
		}

		return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
			Content: []*tionev20211111.LogIdentity{
				{Id: tioneLogsStr("log-explicit-0"), Message: tioneLogsStr("explicit page message")},
			},
			RequestId: tioneLogsStr("fake-request-id"),
		}}, nil
	})

	service := svtione.NewTioneService(client)
	describeLogsRequest := tionev20211111.NewDescribeLogsRequest()
	describeLogsRequest.Service = tioneLogsStr("NOTEBOOK")
	offset := uint64(200)
	limit := uint64(50)
	describeLogsRequest.Offset = &offset
	describeLogsRequest.Limit = &limit

	content, err := service.DescribeLogs(context.Background(), describeLogsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if callCount != 1 {
		t.Errorf("expected 1 API call, got %d", callCount)
	}
	if len(content) != 1 {
		t.Fatalf("expected 1 log, got %d", len(content))
	}
	if content[0].Id == nil || *content[0].Id != "log-explicit-0" {
		t.Errorf("unexpected log id: %v", content[0].Id)
	}
}

// TestTioneLogsService_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set.
func TestTioneLogsService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeLogs", func(request *tionev20211111.DescribeLogsRequest) (*tionev20211111.DescribeLogsResponse, error) {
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
			items := make([]*tionev20211111.LogIdentity, 0, 100)
			for i := 0; i < 100; i++ {
				items = append(items, &tionev20211111.LogIdentity{
					Id:      tioneLogsStr(fmt.Sprintf("log-page1-%d", i)),
					Message: tioneLogsStr("page 1 message"),
				})
			}

			return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
				Content:   items,
				RequestId: tioneLogsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{
				Content: []*tionev20211111.LogIdentity{
					{Id: tioneLogsStr("log-page2-0"), Message: tioneLogsStr("page 2 message")},
				},
				RequestId: tioneLogsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeLogsResponse{Response: &tionev20211111.DescribeLogsResponseParams{}}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeLogsRequest := tionev20211111.NewDescribeLogsRequest()
	describeLogsRequest.Service = tioneLogsStr("NOTEBOOK")

	content, err := service.DescribeLogs(context.Background(), describeLogsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(content) != 101 {
		t.Fatalf("expected 101 logs across pages, got %d", len(content))
	}
	if content[0].Id == nil || *content[0].Id != "log-page1-0" {
		t.Errorf("unexpected first log id: %v", content[0].Id)
	}
	if content[100].Id == nil || *content[100].Id != "log-page2-0" {
		t.Errorf("unexpected last log id: %v", content[100].Id)
	}
}
