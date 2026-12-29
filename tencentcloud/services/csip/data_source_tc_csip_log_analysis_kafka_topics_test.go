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

func csipLogAnalysisKafkaTopicsStr(s string) *string { return &s }

// csipLogAnalysisKafkaTopicsSchema returns the framework data source schema
// used to build the raw config/state value.
func csipLogAnalysisKafkaTopicsSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipLogAnalysisKafkaTopicsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipLogAnalysisKafkaTopicsItemType builds the tftypes.Object type for a
// data element.
func csipLogAnalysisKafkaTopicsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"topic_id":   tftypes.String,
			"topic_name": tftypes.String,
		},
	}
}

// csipLogAnalysisKafkaTopicsRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func csipLogAnalysisKafkaTopicsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"region_id":  tftypes.String,
			"instance":   tftypes.String,
			"ckafka_uin": tftypes.String,
			"member_id":  tftypes.List{ElementType: tftypes.String},
			"data":       tftypes.List{ElementType: csipLogAnalysisKafkaTopicsItemType()},
		},
	}
}

// buildCsipLogAnalysisKafkaTopicsRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildCsipLogAnalysisKafkaTopicsRawValue(regionId, instance, ckafkaUin string, memberIds []string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"region_id":  tftypes.NewValue(tftypes.String, regionId),
		"instance":   tftypes.NewValue(tftypes.String, instance),
		"ckafka_uin": tftypes.NewValue(tftypes.String, ckafkaUin),
		"member_id":  tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"data":       tftypes.NewValue(tftypes.List{ElementType: csipLogAnalysisKafkaTopicsItemType()}, nil),
	}

	if len(memberIds) > 0 {
		memberIdVals := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			memberIdVals = append(memberIdVals, tftypes.NewValue(tftypes.String, id))
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	return tftypes.NewValue(csipLogAnalysisKafkaTopicsRootType(), attrs)
}

// setCsipLogAnalysisKafkaTopicsClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setCsipLogAnalysisKafkaTopicsClient(d *svcsip.CsipLogAnalysisKafkaTopicsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipLogAnalysisKafkaTopicsReadRequest builds a ReadRequest with the given
// config value and schema.
func newCsipLogAnalysisKafkaTopicsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipLogAnalysisKafkaTopicsReadResponse builds a ReadResponse whose State
// carries the schema, so resp.State.Set can reflect the model into a raw
// value.
func newCsipLogAnalysisKafkaTopicsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCsipLogAnalysisKafkaTopics_MetadataAndSchema validates metadata and
// schema definition.
func TestCsipLogAnalysisKafkaTopics_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipLogAnalysisKafkaTopicsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_log_analysis_kafka_topics", metaResp.TypeName)

	sch := csipLogAnalysisKafkaTopicsSchema(t)
	attrs := sch.Attributes

	// Required inputs
	assert.True(t, attrs["region_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["instance"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ckafka_uin"].(schema.StringAttribute).Required)

	// Optional inputs
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)

	// Computed outputs
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["data"].(schema.ListNestedAttribute).Computed)

	// Nested item attributes
	itemNested := attrs["data"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"topic_id", "topic_name"} {
		nestedAttr, ok := itemNested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipLogAnalysisKafkaTopics_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestCsipLogAnalysisKafkaTopics_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaTopics", func(request *csipv20221121.DescribeLogAnalysisKafkaTopicsRequest) (*csipv20221121.DescribeLogAnalysisKafkaTopicsResponse, error) {
		if request.RegionId == nil || *request.RegionId != "ap-guangzhou" {
			t.Errorf("expected region_id to be passed to the API request, got %v", request.RegionId)
		}
		if request.Instance == nil || *request.Instance != "ckafka-7ghz3q2m" {
			t.Errorf("expected instance to be passed to the API request, got %v", request.Instance)
		}
		if request.CkafkaUin == nil || *request.CkafkaUin != "100000000001" {
			t.Errorf("expected ckafka_uin to be passed to the API request, got %v", request.CkafkaUin)
		}
		if len(request.MemberId) != 1 || *request.MemberId[0] != "mem-6wfo0fzks3" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}

		return &csipv20221121.DescribeLogAnalysisKafkaTopicsResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaTopicsResponseParams{
			Data: []*csipv20221121.KafkaTopicItem{
				{
					TopicId:   csipLogAnalysisKafkaTopicsStr("topic-12345"),
					TopicName: csipLogAnalysisKafkaTopicsStr("tf-test-topic"),
				},
			},
			RequestId: csipLogAnalysisKafkaTopicsStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaTopicsDataSource().(*svcsip.CsipLogAnalysisKafkaTopicsDataSource)
	setCsipLogAnalysisKafkaTopicsClient(ds, client)

	sch := csipLogAnalysisKafkaTopicsSchema(t)
	raw := buildCsipLogAnalysisKafkaTopicsRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", []string{"mem-6wfo0fzks3"})
	req := newCsipLogAnalysisKafkaTopicsReadRequest(sch, raw)
	resp := newCsipLogAnalysisKafkaTopicsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaTopicsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Data.IsNull())

	var items []svcsip.CsipLogAnalysisKafkaTopicsItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)
	assert.Equal(t, "topic-12345", items[0].TopicId.ValueString())
	assert.Equal(t, "tf-test-topic", items[0].TopicName.ValueString())
}

// TestCsipLogAnalysisKafkaTopics_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestCsipLogAnalysisKafkaTopics_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaTopics", func(request *csipv20221121.DescribeLogAnalysisKafkaTopicsRequest) (*csipv20221121.DescribeLogAnalysisKafkaTopicsResponse, error) {
		return &csipv20221121.DescribeLogAnalysisKafkaTopicsResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaTopicsResponseParams{}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaTopicsDataSource().(*svcsip.CsipLogAnalysisKafkaTopicsDataSource)
	setCsipLogAnalysisKafkaTopicsClient(ds, client)

	sch := csipLogAnalysisKafkaTopicsSchema(t)
	raw := buildCsipLogAnalysisKafkaTopicsRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", nil)
	req := newCsipLogAnalysisKafkaTopicsReadRequest(sch, raw)
	resp := newCsipLogAnalysisKafkaTopicsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaTopicsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Data.IsNull())

	var items []svcsip.CsipLogAnalysisKafkaTopicsItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCsipLogAnalysisKafkaTopics_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestCsipLogAnalysisKafkaTopics_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaTopics", func(request *csipv20221121.DescribeLogAnalysisKafkaTopicsRequest) (*csipv20221121.DescribeLogAnalysisKafkaTopicsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipLogAnalysisKafkaTopicsDataSource().(*svcsip.CsipLogAnalysisKafkaTopicsDataSource)
	setCsipLogAnalysisKafkaTopicsClient(ds, client)

	sch := csipLogAnalysisKafkaTopicsSchema(t)
	raw := buildCsipLogAnalysisKafkaTopicsRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", nil)
	req := newCsipLogAnalysisKafkaTopicsReadRequest(sch, raw)
	resp := newCsipLogAnalysisKafkaTopicsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
