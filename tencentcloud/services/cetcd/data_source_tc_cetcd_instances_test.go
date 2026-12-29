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

func cetcdInstancesStr(s string) *string { return &s }
func cetcdInstancesBool(v bool) *bool    { return &v }
func cetcdInstancesUint64(v uint64) *uint64 {
	return &v
}

// cetcdInstancesSchema returns the framework data source schema used to
// build the raw config/state value.
func cetcdInstancesSchema(t *testing.T) schema.Schema {
	t.Helper()

	d := svcetcd.NewCetcdInstancesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// cetcdInstancesMemberType builds the tftypes.Object type for a members element.
func cetcdInstancesMemberType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":    tftypes.String,
			"version": tftypes.String,
			"zone":    tftypes.String,
			"status":  tftypes.String,
		},
	}
}

// cetcdInstancesItemType builds the tftypes.Object type for an etcds element.
func cetcdInstancesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id":         tftypes.String,
			"name":                tftypes.String,
			"description":         tftypes.String,
			"vpc_id":              tftypes.String,
			"version":             tftypes.String,
			"status":              tftypes.String,
			"members":             tftypes.List{ElementType: cetcdInstancesMemberType()},
			"endpoint":            tftypes.String,
			"deletion_protection": tftypes.Bool,
		},
	}
}

// cetcdInstancesRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func cetcdInstancesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":           tftypes.String,
			"instance_ids": tftypes.List{ElementType: tftypes.String},
			"filters": tftypes.List{ElementType: tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"name":   tftypes.String,
					"values": tftypes.List{ElementType: tftypes.String},
				},
			}},
			"etcds": tftypes.List{ElementType: cetcdInstancesItemType()},
		},
	}
}

// buildCetcdInstancesRawValue builds the raw config value with the query
// inputs unset.
func buildCetcdInstancesRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, nil),
		"instance_ids": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"filters": tftypes.NewValue(tftypes.List{ElementType: tftypes.Object{
			AttributeTypes: map[string]tftypes.Type{
				"name":   tftypes.String,
				"values": tftypes.List{ElementType: tftypes.String},
			},
		}}, nil),
		"etcds": tftypes.NewValue(tftypes.List{ElementType: cetcdInstancesItemType()}, nil),
	}

	return tftypes.NewValue(cetcdInstancesRootType(), attrs)
}

// buildCetcdInstancesRawValueWithInputs builds the raw config value carrying
// the instance_ids and filters query inputs.
func buildCetcdInstancesRawValueWithInputs() tftypes.Value {
	filterType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}

	filters := tftypes.NewValue(tftypes.List{ElementType: filterType}, []tftypes.Value{
		tftypes.NewValue(filterType, map[string]tftypes.Value{
			"name": tftypes.NewValue(tftypes.String, "vpc-id"),
			"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "vpc-12345"),
			}),
		}),
	})

	attrs := map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, nil),
		"instance_ids": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "etcd-12345"),
		}),
		"filters": filters,
		"etcds":   tftypes.NewValue(tftypes.List{ElementType: cetcdInstancesItemType()}, nil),
	}

	return tftypes.NewValue(cetcdInstancesRootType(), attrs)
}

// setCetcdInstancesClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCetcdInstancesClient(d *svcetcd.CetcdInstancesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newCetcdInstancesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newCetcdInstancesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCetcdInstances_MetadataAndSchema validates metadata and schema definition.
func TestCetcdInstances_MetadataAndSchema(t *testing.T) {
	d := svcetcd.NewCetcdInstancesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_cetcd_instances", metaResp.TypeName)

	sch := cetcdInstancesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	instanceIds, ok := attrs["instance_ids"].(schema.ListAttribute)
	assert.True(t, ok)
	assert.True(t, instanceIds.Optional)

	filters, ok := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, filters.Optional)

	filterLeafs := filters.NestedObject.Attributes
	assert.True(t, filterLeafs["name"].(schema.StringAttribute).Required)
	assert.True(t, filterLeafs["values"].(schema.ListAttribute).Required)

	etcds, ok := attrs["etcds"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, etcds.Computed)

	leafs := etcds.NestedObject.Attributes
	assert.True(t, leafs["instance_id"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["name"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["description"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["vpc_id"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["version"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["status"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["endpoint"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["deletion_protection"].(schema.BoolAttribute).Computed)

	members, ok := leafs["members"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, members.Computed)

	memberLeafs := members.NestedObject.Attributes
	assert.True(t, memberLeafs["name"].(schema.StringAttribute).Computed)
	assert.True(t, memberLeafs["version"].(schema.StringAttribute).Computed)
	assert.True(t, memberLeafs["zone"].(schema.StringAttribute).Computed)
	assert.True(t, memberLeafs["status"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCetcdInstances_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestCetcdInstances_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(request *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
			Etcds: []*cetcdv20220325.Etcd{
				{
					InstanceId:  cetcdInstancesStr("etcd-12345"),
					Name:        cetcdInstancesStr("tf-example-instance"),
					Description: cetcdInstancesStr("tf-example-description"),
					VpcId:       cetcdInstancesStr("vpc-12345"),
					Version:     cetcdInstancesStr("v3.5.0"),
					Status:      cetcdInstancesStr("Running"),
					Members: []*cetcdv20220325.EtcdMember{
						{
							Name:    cetcdInstancesStr("tf-example-member"),
							Version: cetcdInstancesStr("v3.5.0"),
							Zone:    cetcdInstancesStr("ap-guangzhou-3"),
							Status:  cetcdInstancesStr("Running"),
						},
					},
					Endpoint:           cetcdInstancesStr("etcd-12345.clb.example.com"),
					DeletionProtection: cetcdInstancesBool(true),
				},
			},
			TotalCount: cetcdInstancesUint64(1),
			RequestId:  cetcdInstancesStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdInstancesDataSource().(*svcetcd.CetcdInstancesDataSource)
	setCetcdInstancesClient(ds, client)

	sch := cetcdInstancesSchema(t)
	req := newCetcdInstancesReadRequest(sch, buildCetcdInstancesRawValue())
	resp := newCetcdInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Etcds.IsNull())

	var items []svcetcd.CetcdInstancesItemModel
	resp.Diagnostics.Append(result.Etcds.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "etcd-12345", items[0].InstanceId.ValueString())
	assert.Equal(t, "tf-example-instance", items[0].Name.ValueString())
	assert.Equal(t, "tf-example-description", items[0].Description.ValueString())
	assert.Equal(t, "vpc-12345", items[0].VpcId.ValueString())
	assert.Equal(t, "v3.5.0", items[0].Version.ValueString())
	assert.Equal(t, "Running", items[0].Status.ValueString())
	assert.Equal(t, "etcd-12345.clb.example.com", items[0].Endpoint.ValueString())
	assert.True(t, items[0].DeletionProtection.ValueBool())

	var members []svcetcd.CetcdInstancesMemberItemModel
	resp.Diagnostics.Append(items[0].Members.ElementsAs(context.Background(), &members, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, members, 1)
	assert.Equal(t, "tf-example-member", members[0].Name.ValueString())
	assert.Equal(t, "v3.5.0", members[0].Version.ValueString())
	assert.Equal(t, "ap-guangzhou-3", members[0].Zone.ValueString())
	assert.Equal(t, "Running", members[0].Status.ValueString())
}

// TestCetcdInstances_ReadWithInputs asserts the query inputs are passed
// through to the SDK request.
func TestCetcdInstances_ReadWithInputs(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var capturedRequest *cetcdv20220325.DescribeEtcdInstancesRequest

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(request *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		capturedRequest = request

		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{}}, nil
	})

	ds := svcetcd.NewCetcdInstancesDataSource().(*svcetcd.CetcdInstancesDataSource)
	setCetcdInstancesClient(ds, client)

	sch := cetcdInstancesSchema(t)
	req := newCetcdInstancesReadRequest(sch, buildCetcdInstancesRawValueWithInputs())
	resp := newCetcdInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)
	assert.NotNil(t, capturedRequest)

	assert.Len(t, capturedRequest.InstanceIds, 1)
	assert.Equal(t, "etcd-12345", *capturedRequest.InstanceIds[0])

	assert.Len(t, capturedRequest.Filters, 1)
	assert.Equal(t, "vpc-id", *capturedRequest.Filters[0].Name)
	assert.Len(t, capturedRequest.Filters[0].Values, 1)
	assert.Equal(t, "vpc-12345", *capturedRequest.Filters[0].Values[0])
}

// TestCetcdInstances_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestCetcdInstances_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(request *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{}}, nil
	})

	ds := svcetcd.NewCetcdInstancesDataSource().(*svcetcd.CetcdInstancesDataSource)
	setCetcdInstancesClient(ds, client)

	sch := cetcdInstancesSchema(t)
	req := newCetcdInstancesReadRequest(sch, buildCetcdInstancesRawValue())
	resp := newCetcdInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Etcds.IsNull())

	var items []svcetcd.CetcdInstancesItemModel
	resp.Diagnostics.Append(result.Etcds.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCetcdInstances_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestCetcdInstances_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(request *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcetcd.NewCetcdInstancesDataSource().(*svcetcd.CetcdInstancesDataSource)
	setCetcdInstancesClient(ds, client)

	sch := cetcdInstancesSchema(t)
	req := newCetcdInstancesReadRequest(sch, buildCetcdInstancesRawValue())
	resp := newCetcdInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCetcdInstances_ReadPagination asserts the service loop drives Limit and
// Offset and aggregates every page.
func TestCetcdInstances_ReadPagination(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	callCount := 0
	offsets := make([]uint64, 0)
	limits := make([]uint64, 0)

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(request *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		callCount++
		offsets = append(offsets, *request.Offset)
		limits = append(limits, *request.Limit)

		if callCount == 1 {
			etcds := make([]*cetcdv20220325.Etcd, 0, int(*request.Limit))
			for i := 0; i < int(*request.Limit); i++ {
				etcds = append(etcds, &cetcdv20220325.Etcd{
					InstanceId: cetcdInstancesStr(fmt.Sprintf("etcd-%05d", i)),
				})
			}

			return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
				Etcds: etcds,
			}}, nil
		}

		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
			Etcds: []*cetcdv20220325.Etcd{
				{
					InstanceId: cetcdInstancesStr("etcd-99999"),
				},
			},
		}}, nil
	})

	ds := svcetcd.NewCetcdInstancesDataSource().(*svcetcd.CetcdInstancesDataSource)
	setCetcdInstancesClient(ds, client)

	sch := cetcdInstancesSchema(t)
	req := newCetcdInstancesReadRequest(sch, buildCetcdInstancesRawValue())
	resp := newCetcdInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)
	assert.Equal(t, 2, callCount)
	assert.Equal(t, []uint64{0, 50}, offsets)
	assert.Equal(t, []uint64{50, 50}, limits)

	var result svcetcd.CetcdInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svcetcd.CetcdInstancesItemModel
	resp.Diagnostics.Append(result.Etcds.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 51)
	assert.Equal(t, "etcd-00000", items[0].InstanceId.ValueString())
	assert.Equal(t, "etcd-99999", items[50].InstanceId.ValueString())
}
