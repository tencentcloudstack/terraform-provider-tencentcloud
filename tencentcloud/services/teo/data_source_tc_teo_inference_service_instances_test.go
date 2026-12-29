package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoInferenceServiceInstancesTestZoneId    = "zone-3qcox8or8ccl"
	teoInferenceServiceInstancesTestServiceId = "svc-12345"
	teoInferenceServiceInstancesTestId        = "ins-12345"
	teoInferenceServiceInstancesTestStatus    = "Running"
	teoInferenceServiceInstancesTestTime      = "2025-01-01 00:00:00"
)

// teoInferenceServiceInstancesStr returns a pointer to the given string.
func teoInferenceServiceInstancesStr(v string) *string { return &v }

// teoInferenceServiceInstancesInt64Ptr returns a pointer to the given int64.
func teoInferenceServiceInstancesInt64Ptr(v int64) *int64 { return &v }

// teoInferenceServiceInstancesSchema returns the framework data source schema
// used to build the raw config/state value.
func teoInferenceServiceInstancesSchema(t *testing.T) schema.Schema {
	d := svteo.NewTeoInferenceServiceInstancesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// teoInferenceServiceInstancesFilterType builds the tftypes.Object type for a
// filters element.
func teoInferenceServiceInstancesFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// teoInferenceServiceInstancesItemType builds the tftypes.Object type for an
// instances element.
func teoInferenceServiceInstancesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id": tftypes.String,
			"status":      tftypes.String,
			"create_time": tftypes.String,
		},
	}
}

// teoInferenceServiceInstancesRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func teoInferenceServiceInstancesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"zone_id":    tftypes.String,
			"service_id": tftypes.String,
			"filters":    tftypes.List{ElementType: teoInferenceServiceInstancesFilterType()},
			"sort_by":    tftypes.String,
			"sort_order": tftypes.String,
			"instances":  tftypes.List{ElementType: teoInferenceServiceInstancesItemType()},
		},
	}
}

// buildTeoInferenceServiceInstancesRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTeoInferenceServiceInstancesRawValue(zoneId, serviceId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"zone_id":    tftypes.NewValue(tftypes.String, zoneId),
		"service_id": tftypes.NewValue(tftypes.String, serviceId),
		"filters":    tftypes.NewValue(tftypes.List{ElementType: teoInferenceServiceInstancesFilterType()}, nil),
		"sort_by":    tftypes.NewValue(tftypes.String, nil),
		"sort_order": tftypes.NewValue(tftypes.String, nil),
		"instances":  tftypes.NewValue(tftypes.List{ElementType: teoInferenceServiceInstancesItemType()}, nil),
	}

	return tftypes.NewValue(teoInferenceServiceInstancesRootType(), attrs)
}

// setTeoInferenceServiceInstancesClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setTeoInferenceServiceInstancesClient(d *svteo.TeoInferenceServiceInstancesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTeoInferenceServiceInstancesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTeoInferenceServiceInstancesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTeoInferenceServiceInstances_MetadataAndSchema validates metadata and
// schema definition.
func TestTeoInferenceServiceInstances_MetadataAndSchema(t *testing.T) {
	d := svteo.NewTeoInferenceServiceInstancesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_teo_inference_service_instances", metaResp.TypeName)

	sch := teoInferenceServiceInstancesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["zone_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["service_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["sort_by"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["sort_order"].(schema.StringAttribute).Optional)

	filters := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filters.Optional)
	assert.True(t, filters.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filters.NestedObject.Attributes["values"].(schema.ListAttribute).Required)

	instances := attrs["instances"].(schema.ListNestedAttribute)
	assert.True(t, instances.Computed)
	assert.True(t, instances.NestedObject.Attributes["instance_id"].(schema.StringAttribute).Computed)
	assert.True(t, instances.NestedObject.Attributes["status"].(schema.StringAttribute).Computed)
	assert.True(t, instances.NestedObject.Attributes["create_time"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTeoInferenceServiceInstances_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestTeoInferenceServiceInstances_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceServiceInstances", func(request *teov20220901.DescribeInferenceServiceInstancesRequest) (*teov20220901.DescribeInferenceServiceInstancesResponse, error) {
		if request.ZoneId == nil || *request.ZoneId != teoInferenceServiceInstancesTestZoneId {
			t.Errorf("expected zone id to be passed to the API request")
		}
		if request.ServiceId == nil || *request.ServiceId != teoInferenceServiceInstancesTestServiceId {
			t.Errorf("expected service id to be passed to the API request")
		}

		return &teov20220901.DescribeInferenceServiceInstancesResponse{Response: &teov20220901.DescribeInferenceServiceInstancesResponseParams{
			TotalCount: teoInferenceServiceInstancesInt64Ptr(1),
			Instances: []*teov20220901.InferenceServiceInstance{
				{
					InstanceId: teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestId),
					Status:     teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestStatus),
					CreateTime: teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestTime),
				},
			},
			RequestId: teoInferenceServiceInstancesStr("fake-request-id"),
		}}, nil
	})

	ds := svteo.NewTeoInferenceServiceInstancesDataSource().(*svteo.TeoInferenceServiceInstancesDataSource)
	setTeoInferenceServiceInstancesClient(ds, client)

	sch := teoInferenceServiceInstancesSchema(t)
	raw := buildTeoInferenceServiceInstancesRawValue(teoInferenceServiceInstancesTestZoneId, teoInferenceServiceInstancesTestServiceId)
	req := newTeoInferenceServiceInstancesReadRequest(sch, raw)
	resp := newTeoInferenceServiceInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoInferenceServiceInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, teoInferenceServiceInstancesTestZoneId, result.ZoneId.ValueString())
	assert.Equal(t, teoInferenceServiceInstancesTestServiceId, result.ServiceId.ValueString())

	assert.False(t, result.Instances.IsNull())

	var items []svteo.TeoInferenceServiceInstancesItemModel
	resp.Diagnostics.Append(result.Instances.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, teoInferenceServiceInstancesTestId, items[0].InstanceId.ValueString())
	assert.Equal(t, teoInferenceServiceInstancesTestStatus, items[0].Status.ValueString())
	assert.Equal(t, teoInferenceServiceInstancesTestTime, items[0].CreateTime.ValueString())
}

// TestTeoInferenceServiceInstances_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestTeoInferenceServiceInstances_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceServiceInstances", func(request *teov20220901.DescribeInferenceServiceInstancesRequest) (*teov20220901.DescribeInferenceServiceInstancesResponse, error) {
		return &teov20220901.DescribeInferenceServiceInstancesResponse{Response: &teov20220901.DescribeInferenceServiceInstancesResponseParams{}}, nil
	})

	ds := svteo.NewTeoInferenceServiceInstancesDataSource().(*svteo.TeoInferenceServiceInstancesDataSource)
	setTeoInferenceServiceInstancesClient(ds, client)

	sch := teoInferenceServiceInstancesSchema(t)
	raw := buildTeoInferenceServiceInstancesRawValue(teoInferenceServiceInstancesTestZoneId, teoInferenceServiceInstancesTestServiceId)
	req := newTeoInferenceServiceInstancesReadRequest(sch, raw)
	resp := newTeoInferenceServiceInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svteo.TeoInferenceServiceInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Instances.IsNull())

	var items []svteo.TeoInferenceServiceInstancesItemModel
	resp.Diagnostics.Append(result.Instances.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTeoInferenceServiceInstances_ReadApiError covers an API-level failure.
func TestTeoInferenceServiceInstances_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceServiceInstances", func(request *teov20220901.DescribeInferenceServiceInstancesRequest) (*teov20220901.DescribeInferenceServiceInstancesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svteo.NewTeoInferenceServiceInstancesDataSource().(*svteo.TeoInferenceServiceInstancesDataSource)
	setTeoInferenceServiceInstancesClient(ds, client)

	sch := teoInferenceServiceInstancesSchema(t)
	raw := buildTeoInferenceServiceInstancesRawValue(teoInferenceServiceInstancesTestZoneId, teoInferenceServiceInstancesTestServiceId)
	req := newTeoInferenceServiceInstancesReadRequest(sch, raw)
	resp := newTeoInferenceServiceInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTeoInferenceServiceInstancesService_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size and returns
// the complete set (the total count stays internal).
func TestTeoInferenceServiceInstancesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	callCount := 0
	patches.ApplyMethodFunc(teoClient, "DescribeInferenceServiceInstances", func(request *teov20220901.DescribeInferenceServiceInstancesRequest) (*teov20220901.DescribeInferenceServiceInstancesResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset int64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			instances := make([]*teov20220901.InferenceServiceInstance, 0, 100)
			for i := 0; i < 100; i++ {
				instances = append(instances, &teov20220901.InferenceServiceInstance{
					InstanceId: teoInferenceServiceInstancesStr(fmt.Sprintf("ins-page1-%d", i)),
					Status:     teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestStatus),
				})
			}

			return &teov20220901.DescribeInferenceServiceInstancesResponse{Response: &teov20220901.DescribeInferenceServiceInstancesResponseParams{
				TotalCount: teoInferenceServiceInstancesInt64Ptr(101),
				Instances:  instances,
				RequestId:  teoInferenceServiceInstancesStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &teov20220901.DescribeInferenceServiceInstancesResponse{Response: &teov20220901.DescribeInferenceServiceInstancesResponseParams{
				TotalCount: teoInferenceServiceInstancesInt64Ptr(101),
				Instances: []*teov20220901.InferenceServiceInstance{
					{
						InstanceId: teoInferenceServiceInstancesStr("ins-page2-0"),
						Status:     teoInferenceServiceInstancesStr("Failed"),
					},
				},
				RequestId: teoInferenceServiceInstancesStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &teov20220901.DescribeInferenceServiceInstancesResponse{}, nil
		}
	})

	service := svteo.NewTeoService(client)
	describeInferenceServiceInstancesRequest := teov20220901.NewDescribeInferenceServiceInstancesRequest()
	describeInferenceServiceInstancesRequest.ZoneId = teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestZoneId)
	describeInferenceServiceInstancesRequest.ServiceId = teoInferenceServiceInstancesStr(teoInferenceServiceInstancesTestServiceId)

	instances, err := service.DescribeInferenceServiceInstances(context.Background(), describeInferenceServiceInstancesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(instances) != 101 {
		t.Fatalf("expected 101 instances across pages, got %d", len(instances))
	}
	if instances[0].InstanceId == nil || *instances[0].InstanceId != "ins-page1-0" {
		t.Errorf("unexpected first instance id: %v", instances[0].InstanceId)
	}
	if instances[100].InstanceId == nil || *instances[100].InstanceId != "ins-page2-0" {
		t.Errorf("unexpected last instance id: %v", instances[100].InstanceId)
	}
}
