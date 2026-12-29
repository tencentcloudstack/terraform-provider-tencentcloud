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

func cetcdQuotaStr(s string) *string { return &s }
func cetcdQuotaUint64(v uint64) *uint64 {
	return &v
}

// cetcdQuotaSchema returns the framework data source schema used to build
// the raw config/state value.
func cetcdQuotaSchema(t *testing.T) schema.Schema {
	d := svcetcd.NewCetcdQuotaDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// cetcdQuotaRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func cetcdQuotaRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"quota_limit": tftypes.Number,
		},
	}
}

// buildCetcdQuotaRawValue builds the raw config value; every attribute is
// unset because this data source takes no inputs.
func buildCetcdQuotaRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"quota_limit": tftypes.NewValue(tftypes.Number, nil),
	}

	return tftypes.NewValue(cetcdQuotaRootType(), attrs)
}

// setCetcdQuotaClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCetcdQuotaClient(d *svcetcd.CetcdQuotaDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newCetcdQuotaReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newCetcdQuotaReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCetcdQuota_MetadataAndSchema validates metadata and schema definition.
func TestCetcdQuota_MetadataAndSchema(t *testing.T) {
	d := svcetcd.NewCetcdQuotaDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_cetcd_quota", metaResp.TypeName)

	sch := cetcdQuotaSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["quota_limit"].(schema.Int64Attribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCetcdQuota_ReadBasic tests a successful read and asserts the quota
// limit is read back.
func TestCetcdQuota_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdQuota", func(request *cetcdv20220325.DescribeEtcdQuotaRequest) (*cetcdv20220325.DescribeEtcdQuotaResponse, error) {
		return &cetcdv20220325.DescribeEtcdQuotaResponse{Response: &cetcdv20220325.DescribeEtcdQuotaResponseParams{
			QuotaLimit: cetcdQuotaUint64(5),
			RequestId:  cetcdQuotaStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdQuotaDataSource().(*svcetcd.CetcdQuotaDataSource)
	setCetcdQuotaClient(ds, client)

	sch := cetcdQuotaSchema(t)
	raw := buildCetcdQuotaRawValue()
	req := newCetcdQuotaReadRequest(sch, raw)
	resp := newCetcdQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcetcd.CetcdQuotaDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, int64(5), result.QuotaLimit.ValueInt64())
}

// TestCetcdQuota_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestCetcdQuota_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdQuota", func(request *cetcdv20220325.DescribeEtcdQuotaRequest) (*cetcdv20220325.DescribeEtcdQuotaResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcetcd.NewCetcdQuotaDataSource().(*svcetcd.CetcdQuotaDataSource)
	setCetcdQuotaClient(ds, client)

	sch := cetcdQuotaSchema(t)
	raw := buildCetcdQuotaRawValue()
	req := newCetcdQuotaReadRequest(sch, raw)
	resp := newCetcdQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCetcdQuota_ReadEmptyQuotaLimit covers a response without QuotaLimit:
// it must surface as an error diagnostic rather than writing null state.
func TestCetcdQuota_ReadEmptyQuotaLimit(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdQuota", func(request *cetcdv20220325.DescribeEtcdQuotaRequest) (*cetcdv20220325.DescribeEtcdQuotaResponse, error) {
		return &cetcdv20220325.DescribeEtcdQuotaResponse{Response: &cetcdv20220325.DescribeEtcdQuotaResponseParams{
			RequestId: cetcdQuotaStr("fake-request-id"),
		}}, nil
	})

	ds := svcetcd.NewCetcdQuotaDataSource().(*svcetcd.CetcdQuotaDataSource)
	setCetcdQuotaClient(ds, client)

	sch := cetcdQuotaSchema(t)
	raw := buildCetcdQuotaRawValue()
	req := newCetcdQuotaReadRequest(sch, raw)
	resp := newCetcdQuotaReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for empty quota limit")
}
