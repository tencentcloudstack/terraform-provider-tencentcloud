package cetcd_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

func cetcdRpcMethodListStr(s string) *string { return &s }

// cetcdRpcMethodListSchema returns the framework data source schema used to
// build the raw config/state value.
func cetcdRpcMethodListSchema(t *testing.T) schema.Schema {
	d := svcetcd.NewCetcdRpcMethodListDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// cetcdRpcMethodListRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func cetcdRpcMethodListRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"instance_id": tftypes.String,
			"pod_name":    tftypes.String,
			"method_list": tftypes.List{ElementType: cetcdRpcMethodListItemType()},
		},
	}
}

// cetcdRpcMethodListItemType builds the tftypes.Object type for a method_list
// element.
func cetcdRpcMethodListItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name": tftypes.String,
		},
	}
}

// buildCetcdRpcMethodListRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildCetcdRpcMethodListRawValue(instanceId, podName string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"instance_id": tftypes.NewValue(tftypes.String, instanceId),
		"pod_name":    tftypes.NewValue(tftypes.String, podName),
		"method_list": tftypes.NewValue(tftypes.List{ElementType: cetcdRpcMethodListItemType()}, nil),
	}

	return tftypes.NewValue(cetcdRpcMethodListRootType(), attrs)
}

// setCetcdRpcMethodListClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCetcdRpcMethodListClient(d *svcetcd.CetcdRpcMethodListDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newCetcdRpcMethodListReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newCetcdRpcMethodListReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCetcdRpcMethodList_MetadataAndSchema validates metadata and schema
// definition.
func TestCetcdRpcMethodList_MetadataAndSchema(t *testing.T) {
	d := svcetcd.NewCetcdRpcMethodListDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_cetcd_rpc_method_list", metaResp.TypeName)

	sch := cetcdRpcMethodListSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["instance_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["pod_name"].(schema.StringAttribute).Required)
	assert.True(t, attrs["method_list"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCetcdRpcMethodList_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestCetcdRpcMethodList_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeRPCMethodList", func(request *cetcdv20220325.DescribeRPCMethodListRequest) (*cetcdv20220325.DescribeRPCMethodListResponse, error) {
		if request.InstanceId == nil || *request.InstanceId != "etcd-12345" {
			t.Errorf("expected instance id to be passed to the API request")
		}
		if request.PodName == nil || *request.PodName != "etcd-12345-etcd-0" {
			t.Errorf("expected pod name to be passed to the API request")
		}

		return &cetcdv20220325.DescribeRPCMethodListResponse{Response: &cetcdv20220325.DescribeRPCMethodListResponseParams{
			MethodList: []*cetcdv20220325.RPCMethod{
				{
					Name: cetcdRpcMethodListStr("Alarm"),
				},
			},
			RequestId: cetcdRpcMethodListStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdRpcMethodListDataSource().(*svcetcd.CetcdRpcMethodListDataSource)
	setCetcdRpcMethodListClient(ds, client)

	sch := cetcdRpcMethodListSchema(t)
	raw := buildCetcdRpcMethodListRawValue("etcd-12345", "etcd-12345-etcd-0")
	req := newCetcdRpcMethodListReadRequest(sch, raw)
	resp := newCetcdRpcMethodListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdRpcMethodListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.Equal(t, "etcd-12345", result.InstanceId.ValueString())
	assert.Equal(t, "etcd-12345-etcd-0", result.PodName.ValueString())

	assert.False(t, result.MethodList.IsNull())

	var items []svcetcd.CetcdRpcMethodListItemModel
	resp.Diagnostics.Append(result.MethodList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "Alarm", items[0].Name.ValueString())
}

// TestCetcdRpcMethodList_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestCetcdRpcMethodList_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeRPCMethodList", func(request *cetcdv20220325.DescribeRPCMethodListRequest) (*cetcdv20220325.DescribeRPCMethodListResponse, error) {
		return &cetcdv20220325.DescribeRPCMethodListResponse{Response: &cetcdv20220325.DescribeRPCMethodListResponseParams{
			RequestId: cetcdRpcMethodListStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdRpcMethodListDataSource().(*svcetcd.CetcdRpcMethodListDataSource)
	setCetcdRpcMethodListClient(ds, client)

	sch := cetcdRpcMethodListSchema(t)
	raw := buildCetcdRpcMethodListRawValue("etcd-empty", "etcd-empty-etcd-0")
	req := newCetcdRpcMethodListReadRequest(sch, raw)
	resp := newCetcdRpcMethodListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdRpcMethodListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.MethodList.IsNull())

	var items []svcetcd.CetcdRpcMethodListItemModel
	resp.Diagnostics.Append(result.MethodList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCetcdRpcMethodList_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestCetcdRpcMethodList_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeRPCMethodList", func(request *cetcdv20220325.DescribeRPCMethodListRequest) (*cetcdv20220325.DescribeRPCMethodListResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcetcd.NewCetcdRpcMethodListDataSource().(*svcetcd.CetcdRpcMethodListDataSource)
	setCetcdRpcMethodListClient(ds, client)

	sch := cetcdRpcMethodListSchema(t)
	raw := buildCetcdRpcMethodListRawValue("etcd-12345", "etcd-12345-etcd-0")
	req := newCetcdRpcMethodListReadRequest(sch, raw)
	resp := newCetcdRpcMethodListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCetcdRpcMethodListService_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestCetcdRpcMethodListService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	callCount := 0
	patches.ApplyMethodFunc(cetcdClient, "DescribeRPCMethodList", func(request *cetcdv20220325.DescribeRPCMethodListRequest) (*cetcdv20220325.DescribeRPCMethodListResponse, error) {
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
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			methods := make([]*cetcdv20220325.RPCMethod, 0, 100)
			for i := 0; i < 100; i++ {
				methods = append(methods, &cetcdv20220325.RPCMethod{
					Name: cetcdRpcMethodListStr(fmt.Sprintf("MethodPage1-%d", i)),
				})
			}

			return &cetcdv20220325.DescribeRPCMethodListResponse{Response: &cetcdv20220325.DescribeRPCMethodListResponseParams{
				MethodList: methods,
				RequestId:  cetcdRpcMethodListStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &cetcdv20220325.DescribeRPCMethodListResponse{Response: &cetcdv20220325.DescribeRPCMethodListResponseParams{
				MethodList: []*cetcdv20220325.RPCMethod{
					{Name: cetcdRpcMethodListStr("MethodPage2-0")},
				},
				RequestId: cetcdRpcMethodListStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &cetcdv20220325.DescribeRPCMethodListResponse{}, nil
		}
	})

	service := svcetcd.NewCetcdService(client)
	describeRPCMethodListRequest := cetcdv20220325.NewDescribeRPCMethodListRequest()
	describeRPCMethodListRequest.InstanceId = cetcdRpcMethodListStr("etcd-12345")
	describeRPCMethodListRequest.PodName = cetcdRpcMethodListStr("etcd-12345-etcd-0")

	methods, err := service.DescribeRPCMethodList(context.Background(), describeRPCMethodListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(methods) != 101 {
		t.Fatalf("expected 101 methods across pages, got %d", len(methods))
	}
	if methods[0].Name == nil || *methods[0].Name != "MethodPage1-0" {
		t.Errorf("unexpected first method name: %v", methods[0].Name)
	}
	if methods[100].Name == nil || *methods[100].Name != "MethodPage2-0" {
		t.Errorf("unexpected last method name: %v", methods[100].Name)
	}
}
