package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

func csipKafkaRoutersStr(s string) *string { return &s }
func csipKafkaRoutersInt64(v int64) *int64 { return &v }

// csipKafkaRoutersSchema returns the framework data source schema used to
// build the raw config/state value.
func csipKafkaRoutersSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipKafkaRoutersVipType builds the tftypes.Object type for a vip_list
// element.
func csipKafkaRoutersVipType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"vip":        tftypes.String,
			"has_pwd":    tftypes.Number,
			"enable_ssl": tftypes.Number,
		},
	}
}

// csipKafkaRoutersItemType builds the tftypes.Object type for a data element.
func csipKafkaRoutersItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"access_method": tftypes.Number,
			"vip_list":      tftypes.List{ElementType: csipKafkaRoutersVipType()},
		},
	}
}

// csipKafkaRoutersRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func csipKafkaRoutersRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":         tftypes.String,
			"region_id":  tftypes.String,
			"instance":   tftypes.String,
			"ckafka_uin": tftypes.String,
			"member_id":  tftypes.List{ElementType: tftypes.String},
			"data":       tftypes.List{ElementType: csipKafkaRoutersItemType()},
			"request_id": tftypes.String,
		},
	}
}

// buildCsipKafkaRoutersRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildCsipKafkaRoutersRawValue(regionId, instance, ckafkaUin string, memberIds []string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":         tftypes.NewValue(tftypes.String, nil),
		"region_id":  tftypes.NewValue(tftypes.String, regionId),
		"instance":   tftypes.NewValue(tftypes.String, instance),
		"ckafka_uin": tftypes.NewValue(tftypes.String, ckafkaUin),
		"member_id":  tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"data":       tftypes.NewValue(tftypes.List{ElementType: csipKafkaRoutersItemType()}, nil),
		"request_id": tftypes.NewValue(tftypes.String, nil),
	}

	if len(memberIds) > 0 {
		memberIdVals := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			memberIdVals = append(memberIdVals, tftypes.NewValue(tftypes.String, id))
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	return tftypes.NewValue(csipKafkaRoutersRootType(), attrs)
}

// setCsipKafkaRoutersClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCsipKafkaRoutersClient(d *svcsip.CsipLogAnalysisKafkaRoutersDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipKafkaRoutersReadRequest builds a ReadRequest with the given config
// value and schema.
func newCsipKafkaRoutersReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipKafkaRoutersReadResponse builds a ReadResponse whose State carries
// the schema, so resp.State.Set can reflect the model into a raw value.
func newCsipKafkaRoutersReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCsipLogAnalysisKafkaRouters_MetadataAndSchema validates metadata and
// schema definition.
func TestCsipLogAnalysisKafkaRouters_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_log_analysis_kafka_routers", metaResp.TypeName)

	sch := csipKafkaRoutersSchema(t)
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
	assert.True(t, attrs["request_id"].(schema.StringAttribute).Computed)

	// Nested item attributes
	itemNested := attrs["data"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["access_method"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["vip_list"].(schema.ListNestedAttribute).Computed)

	// Nested vip item attributes
	vipNested := itemNested["vip_list"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, vipNested["vip"].(schema.StringAttribute).Computed)
	assert.True(t, vipNested["has_pwd"].(schema.Int64Attribute).Computed)
	assert.True(t, vipNested["enable_ssl"].(schema.Int64Attribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipLogAnalysisKafkaRouters_ReadBasic tests a successful read and
// asserts every input is forwarded and every output is read back.
func TestCsipLogAnalysisKafkaRouters_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaRouters", func(request *csipv20221121.DescribeLogAnalysisKafkaRoutersRequest) (*csipv20221121.DescribeLogAnalysisKafkaRoutersResponse, error) {
		if request.RegionId == nil || *request.RegionId != "ap-guangzhou" {
			t.Errorf("expected region_id to be passed to the API request")
		}
		if request.Instance == nil || *request.Instance != "ckafka-7ghz3q2m" {
			t.Errorf("expected instance to be passed to the API request")
		}
		if request.CkafkaUin == nil || *request.CkafkaUin != "100000000001" {
			t.Errorf("expected ckafka_uin to be passed to the API request")
		}
		if len(request.MemberId) != 1 || *request.MemberId[0] != "mem-6wfo0fzks3" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}

		return &csipv20221121.DescribeLogAnalysisKafkaRoutersResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaRoutersResponseParams{
			Data: []*csipv20221121.RouterConfigItem{
				{
					AccessMethod: csipKafkaRoutersInt64(1),
					VipList: []*csipv20221121.VipConfigItem{
						{
							Vip:       csipKafkaRoutersStr("kafka.example.com:9092"),
							HasPwd:    csipKafkaRoutersInt64(1),
							EnableSSL: csipKafkaRoutersInt64(0),
						},
					},
				},
				{
					AccessMethod: csipKafkaRoutersInt64(4),
					VipList: []*csipv20221121.VipConfigItem{
						{
							Vip:       csipKafkaRoutersStr("10.0.0.1:9092"),
							HasPwd:    csipKafkaRoutersInt64(0),
							EnableSSL: csipKafkaRoutersInt64(1),
						},
					},
				},
			},
			RequestId: csipKafkaRoutersStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource().(*svcsip.CsipLogAnalysisKafkaRoutersDataSource)
	setCsipKafkaRoutersClient(ds, client)

	sch := csipKafkaRoutersSchema(t)
	raw := buildCsipKafkaRoutersRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", []string{"mem-6wfo0fzks3"})
	req := newCsipKafkaRoutersReadRequest(sch, raw)
	resp := newCsipKafkaRoutersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaRoutersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "fake-request-id", result.RequestId.ValueString())

	assert.False(t, result.Data.IsNull())
	var routerItems []svcsip.CsipLogAnalysisKafkaRouterItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &routerItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, routerItems, 2)

	assert.Equal(t, int64(1), routerItems[0].AccessMethod.ValueInt64())
	var vips []svcsip.CsipLogAnalysisKafkaRouterVipItemModel
	resp.Diagnostics.Append(routerItems[0].VipList.ElementsAs(context.Background(), &vips, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, vips, 1)
	assert.Equal(t, "kafka.example.com:9092", vips[0].Vip.ValueString())
	assert.Equal(t, int64(1), vips[0].HasPwd.ValueInt64())
	assert.Equal(t, int64(0), vips[0].EnableSsl.ValueInt64())

	assert.Equal(t, int64(4), routerItems[1].AccessMethod.ValueInt64())
	vips = nil
	resp.Diagnostics.Append(routerItems[1].VipList.ElementsAs(context.Background(), &vips, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, vips, 1)
	assert.Equal(t, "10.0.0.1:9092", vips[0].Vip.ValueString())
	assert.Equal(t, int64(0), vips[0].HasPwd.ValueInt64())
	assert.Equal(t, int64(1), vips[0].EnableSsl.ValueInt64())
}

// TestCsipLogAnalysisKafkaRouters_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestCsipLogAnalysisKafkaRouters_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaRouters", func(request *csipv20221121.DescribeLogAnalysisKafkaRoutersRequest) (*csipv20221121.DescribeLogAnalysisKafkaRoutersResponse, error) {
		return &csipv20221121.DescribeLogAnalysisKafkaRoutersResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaRoutersResponseParams{
			Data:      []*csipv20221121.RouterConfigItem{},
			RequestId: csipKafkaRoutersStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource().(*svcsip.CsipLogAnalysisKafkaRoutersDataSource)
	setCsipKafkaRoutersClient(ds, client)

	sch := csipKafkaRoutersSchema(t)
	raw := buildCsipKafkaRoutersRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", nil)
	req := newCsipKafkaRoutersReadRequest(sch, raw)
	resp := newCsipKafkaRoutersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaRoutersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Data.IsNull())
	assert.Equal(t, 0, len(result.Data.Elements()))
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestCsipLogAnalysisKafkaRouters_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestCsipLogAnalysisKafkaRouters_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaRouters", func(request *csipv20221121.DescribeLogAnalysisKafkaRoutersRequest) (*csipv20221121.DescribeLogAnalysisKafkaRoutersResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource().(*svcsip.CsipLogAnalysisKafkaRoutersDataSource)
	setCsipKafkaRoutersClient(ds, client)

	sch := csipKafkaRoutersSchema(t)
	raw := buildCsipKafkaRoutersRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", nil)
	req := newCsipKafkaRoutersReadRequest(sch, raw)
	resp := newCsipKafkaRoutersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCsipLogAnalysisKafkaRouters_ReadVipMissing verifies that a nil/empty
// vip_list on an item is normalized to a typed null list without diagnostics.
func TestCsipLogAnalysisKafkaRouters_ReadVipMissing(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaRouters", func(request *csipv20221121.DescribeLogAnalysisKafkaRoutersRequest) (*csipv20221121.DescribeLogAnalysisKafkaRoutersResponse, error) {
		return &csipv20221121.DescribeLogAnalysisKafkaRoutersResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaRoutersResponseParams{
			Data: []*csipv20221121.RouterConfigItem{
				{AccessMethod: csipKafkaRoutersInt64(2)},
			},
			RequestId: csipKafkaRoutersStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisKafkaRoutersDataSource().(*svcsip.CsipLogAnalysisKafkaRoutersDataSource)
	setCsipKafkaRoutersClient(ds, client)

	sch := csipKafkaRoutersSchema(t)
	raw := buildCsipKafkaRoutersRawValue("ap-guangzhou", "ckafka-7ghz3q2m", "100000000001", nil)
	req := newCsipKafkaRoutersReadRequest(sch, raw)
	resp := newCsipKafkaRoutersReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisKafkaRoutersDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var routerItems []svcsip.CsipLogAnalysisKafkaRouterItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &routerItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, routerItems, 1)
	assert.Equal(t, int64(2), routerItems[0].AccessMethod.ValueInt64())
	assert.True(t, routerItems[0].VipList.IsNull())
	assert.Equal(t, types.ListNull(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaRouterVipItemAttrTypes}), routerItems[0].VipList)
}
