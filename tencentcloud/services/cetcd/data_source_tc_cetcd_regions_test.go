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

func cetcdRegionsStr(s string) *string { return &s }
func cetcdRegionsInt64(v int64) *int64 { return &v }

// cetcdRegionsSchema returns the framework data source schema used to build
// the raw config/state value.
func cetcdRegionsSchema(t *testing.T) schema.Schema {
	t.Helper()

	d := svcetcd.NewCetcdRegionsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// cetcdRegionsRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func cetcdRegionsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":      tftypes.String,
			"regions": tftypes.List{ElementType: cetcdRegionsItemType()},
		},
	}
}

// cetcdRegionsItemType builds the tftypes.Object type for a regions element.
func cetcdRegionsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"region_name":   tftypes.String,
			"region_id":     tftypes.Number,
			"status":        tftypes.String,
			"feature_gates": tftypes.String,
			"alias":         tftypes.String,
			"remark":        tftypes.String,
		},
	}
}

// buildCetcdRegionsRawValue builds the raw config value; the data source has
// no query inputs, so every attribute is unset (nil).
func buildCetcdRegionsRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":      tftypes.NewValue(tftypes.String, nil),
		"regions": tftypes.NewValue(tftypes.List{ElementType: cetcdRegionsItemType()}, nil),
	}

	return tftypes.NewValue(cetcdRegionsRootType(), attrs)
}

// setCetcdRegionsClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCetcdRegionsClient(d *svcetcd.CetcdRegionsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newCetcdRegionsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newCetcdRegionsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCetcdRegions_MetadataAndSchema validates metadata and schema definition.
func TestCetcdRegions_MetadataAndSchema(t *testing.T) {
	d := svcetcd.NewCetcdRegionsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_cetcd_regions", metaResp.TypeName)

	sch := cetcdRegionsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	regions, ok := attrs["regions"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, regions.Computed)

	leafs := regions.NestedObject.Attributes
	assert.True(t, leafs["region_name"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["region_id"].(schema.Int64Attribute).Computed)
	assert.True(t, leafs["status"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["feature_gates"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["alias"].(schema.StringAttribute).Computed)
	assert.True(t, leafs["remark"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCetcdRegions_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestCetcdRegions_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdRegions", func(request *cetcdv20220325.DescribeEtcdRegionsRequest) (*cetcdv20220325.DescribeEtcdRegionsResponse, error) {
		return &cetcdv20220325.DescribeEtcdRegionsResponse{Response: &cetcdv20220325.DescribeEtcdRegionsResponseParams{
			Regions: []*cetcdv20220325.RegionInstance{
				{
					RegionName:   cetcdRegionsStr("ap-guangzhou"),
					RegionId:     cetcdRegionsInt64(1),
					Status:       cetcdRegionsStr("ALL"),
					FeatureGates: cetcdRegionsStr("tf-example-gates"),
					Alias:        cetcdRegionsStr("gz"),
					Remark:       cetcdRegionsStr("tf-example-remark"),
				},
			},
			RequestId: cetcdRegionsStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdRegionsDataSource().(*svcetcd.CetcdRegionsDataSource)
	setCetcdRegionsClient(ds, client)

	sch := cetcdRegionsSchema(t)
	req := newCetcdRegionsReadRequest(sch, buildCetcdRegionsRawValue())
	resp := newCetcdRegionsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdRegionsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Regions.IsNull())

	var items []svcetcd.CetcdRegionsItemModel
	resp.Diagnostics.Append(result.Regions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ap-guangzhou", items[0].RegionName.ValueString())
	assert.Equal(t, int64(1), items[0].RegionId.ValueInt64())
	assert.Equal(t, "ALL", items[0].Status.ValueString())
	assert.Equal(t, "tf-example-gates", items[0].FeatureGates.ValueString())
	assert.Equal(t, "gz", items[0].Alias.ValueString())
	assert.Equal(t, "tf-example-remark", items[0].Remark.ValueString())
}

// TestCetcdRegions_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestCetcdRegions_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdRegions", func(request *cetcdv20220325.DescribeEtcdRegionsRequest) (*cetcdv20220325.DescribeEtcdRegionsResponse, error) {
		return &cetcdv20220325.DescribeEtcdRegionsResponse{Response: &cetcdv20220325.DescribeEtcdRegionsResponseParams{}}, nil
	})

	ds := svcetcd.NewCetcdRegionsDataSource().(*svcetcd.CetcdRegionsDataSource)
	setCetcdRegionsClient(ds, client)

	sch := cetcdRegionsSchema(t)
	req := newCetcdRegionsReadRequest(sch, buildCetcdRegionsRawValue())
	resp := newCetcdRegionsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdRegionsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Regions.IsNull())

	var items []svcetcd.CetcdRegionsItemModel
	resp.Diagnostics.Append(result.Regions.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCetcdRegions_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestCetcdRegions_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdRegions", func(request *cetcdv20220325.DescribeEtcdRegionsRequest) (*cetcdv20220325.DescribeEtcdRegionsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcetcd.NewCetcdRegionsDataSource().(*svcetcd.CetcdRegionsDataSource)
	setCetcdRegionsClient(ds, client)

	sch := cetcdRegionsSchema(t)
	req := newCetcdRegionsReadRequest(sch, buildCetcdRegionsRawValue())
	resp := newCetcdRegionsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
