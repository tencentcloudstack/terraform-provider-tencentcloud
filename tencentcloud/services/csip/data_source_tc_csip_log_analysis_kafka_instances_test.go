package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

func csipKafkaInstancesStr(s string) *string { return &s }

// csipKafkaInstancesSchema returns the framework data source schema used to
// build the raw config/state value.
func csipKafkaInstancesSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipLogAnalysisKafkaInstancesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipKafkaInstancesItemType builds the tftypes.Object type for a data
// element.
func csipKafkaInstancesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance":      tftypes.String,
			"instance_name": tftypes.String,
			"region_id":     tftypes.String,
		},
	}
}

// csipKafkaInstancesRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func csipKafkaInstancesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"ckafka_uin": tftypes.String,
			"member_id":  tftypes.List{ElementType: tftypes.String},
			"data":       tftypes.List{ElementType: csipKafkaInstancesItemType()},
		},
	}
}

// buildCsipKafkaInstancesRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildCsipKafkaInstancesRawValue(ckafkaUin string, memberIds []string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"ckafka_uin": tftypes.NewValue(tftypes.String, ckafkaUin),
		"member_id":  tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"data":       tftypes.NewValue(tftypes.List{ElementType: csipKafkaInstancesItemType()}, nil),
	}

	if len(memberIds) > 0 {
		memberIdVals := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			memberIdVals = append(memberIdVals, tftypes.NewValue(tftypes.String, id))
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	return tftypes.NewValue(csipKafkaInstancesRootType(), attrs)
}

// setCsipKafkaInstancesClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setCsipKafkaInstancesClient(d *svcsip.CsipLogAnalysisKafkaInstancesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipKafkaInstancesReadRequest builds a ReadRequest with the given config
// value and schema.
func newCsipKafkaInstancesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipKafkaInstancesReadResponse builds a ReadResponse whose State carries
// the schema, so resp.State.Set can reflect the model into a raw value.
func newCsipKafkaInstancesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCsipLogAnalysisKafkaInstances_MetadataAndSchema validates metadata and
// schema definition.
func TestCsipLogAnalysisKafkaInstances_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipLogAnalysisKafkaInstancesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_log_analysis_kafka_instances", metaResp.TypeName)

	sch := csipKafkaInstancesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["ckafka_uin"].(schema.StringAttribute).Required)
	assert.False(t, attrs["ckafka_uin"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["data"].(schema.ListNestedAttribute).Computed)

	dataAttrs := attrs["data"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, dataAttrs["instance"].(schema.StringAttribute).Computed)
	assert.True(t, dataAttrs["instance_name"].(schema.StringAttribute).Computed)
	assert.True(t, dataAttrs["region_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipLogAnalysisKafkaInstances_ReadBasic tests a successful read with
// one record and asserts every leaf field is read back.
func TestCsipLogAnalysisKafkaInstances_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaInstances", func(request *csipv20221121.DescribeLogAnalysisKafkaInstancesRequest) (*csipv20221121.DescribeLogAnalysisKafkaInstancesResponse, error) {
		if request.CkafkaUin == nil || *request.CkafkaUin != "100012345678" {
			t.Errorf("expected ckafka_uin to be passed to the API request, got %v", request.CkafkaUin)
		}
		if len(request.MemberId) != 1 || *request.MemberId[0] != "mem-example-1a" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}

		return &csipv20221121.DescribeLogAnalysisKafkaInstancesResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaInstancesResponseParams{
			Data: []*csipv20221121.KafkaInstanceItem{
				{
					Instance:     csipKafkaInstancesStr("ckafka-12345"),
					InstanceName: csipKafkaInstancesStr("tf-test-kafka"),
					RegionId:     csipKafkaInstancesStr("ap-guangzhou"),
				},
			},
			RequestId: csipKafkaInstancesStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaInstancesDataSource().(*svcsip.CsipLogAnalysisKafkaInstancesDataSource)
	setCsipKafkaInstancesClient(ds, client)

	sch := csipKafkaInstancesSchema(t)
	raw := buildCsipKafkaInstancesRawValue("100012345678", []string{"mem-example-1a"})
	req := newCsipKafkaInstancesReadRequest(sch, raw)
	resp := newCsipKafkaInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "100012345678", result.CkafkaUin.ValueString())

	assert.False(t, result.Data.IsNull())

	var items []svcsip.CsipLogAnalysisKafkaInstanceItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ckafka-12345", items[0].Instance.ValueString())
	assert.Equal(t, "tf-test-kafka", items[0].InstanceName.ValueString())
	assert.Equal(t, "ap-guangzhou", items[0].RegionId.ValueString())
}

// TestCsipLogAnalysisKafkaInstances_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestCsipLogAnalysisKafkaInstances_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaInstances", func(request *csipv20221121.DescribeLogAnalysisKafkaInstancesRequest) (*csipv20221121.DescribeLogAnalysisKafkaInstancesResponse, error) {
		if len(request.MemberId) != 0 {
			t.Errorf("expected no member_id to be passed to the API request, got %v", request.MemberId)
		}

		return &csipv20221121.DescribeLogAnalysisKafkaInstancesResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaInstancesResponseParams{
			Data:      []*csipv20221121.KafkaInstanceItem{},
			RequestId: csipKafkaInstancesStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaInstancesDataSource().(*svcsip.CsipLogAnalysisKafkaInstancesDataSource)
	setCsipKafkaInstancesClient(ds, client)

	sch := csipKafkaInstancesSchema(t)
	raw := buildCsipKafkaInstancesRawValue("100012345678", nil)
	req := newCsipKafkaInstancesReadRequest(sch, raw)
	resp := newCsipKafkaInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaInstancesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Data.IsNull())
	assert.Equal(t, 0, len(result.Data.Elements()))
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestCsipLogAnalysisKafkaInstances_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestCsipLogAnalysisKafkaInstances_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaInstances", func(request *csipv20221121.DescribeLogAnalysisKafkaInstancesRequest) (*csipv20221121.DescribeLogAnalysisKafkaInstancesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipLogAnalysisKafkaInstancesDataSource().(*svcsip.CsipLogAnalysisKafkaInstancesDataSource)
	setCsipKafkaInstancesClient(ds, client)

	sch := csipKafkaInstancesSchema(t)
	raw := buildCsipKafkaInstancesRawValue("100012345678", nil)
	req := newCsipKafkaInstancesReadRequest(sch, raw)
	resp := newCsipKafkaInstancesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
