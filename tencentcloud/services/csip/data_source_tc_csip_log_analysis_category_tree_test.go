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

func csipLogAnalysisCategoryTreeStr(s string) *string { return &s }

// csipLogAnalysisCategoryTreeSchema returns the framework data source schema
// used to build the raw config/state value.
func csipLogAnalysisCategoryTreeSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipLogAnalysisCategoryTreeDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipLogAnalysisCategoryTreeSubCategoryType builds the tftypes.Object type
// for a log_sub_category element.
func csipLogAnalysisCategoryTreeSubCategoryType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key":   tftypes.String,
			"value": tftypes.String,
		},
	}
}

// csipLogAnalysisCategoryTreeCategoryType builds the tftypes.Object type for
// a category_list element.
func csipLogAnalysisCategoryTreeCategoryType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"product":           tftypes.String,
			"product_name":      tftypes.String,
			"log_category":      tftypes.String,
			"log_category_name": tftypes.String,
			"log_sub_category":  tftypes.List{ElementType: csipLogAnalysisCategoryTreeSubCategoryType()},
		},
	}
}

// csipLogAnalysisCategoryTreeRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func csipLogAnalysisCategoryTreeRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"member_id":     tftypes.List{ElementType: tftypes.String},
			"category_list": tftypes.List{ElementType: csipLogAnalysisCategoryTreeCategoryType()},
		},
	}
}

// buildCsipLogAnalysisCategoryTreeRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildCsipLogAnalysisCategoryTreeRawValue(memberIds []string) tftypes.Value {
	memberIdValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if memberIds != nil {
		values := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			values = append(values, tftypes.NewValue(tftypes.String, id))
		}
		memberIdValue = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"member_id":     memberIdValue,
		"category_list": tftypes.NewValue(tftypes.List{ElementType: csipLogAnalysisCategoryTreeCategoryType()}, nil),
	}

	return tftypes.NewValue(csipLogAnalysisCategoryTreeRootType(), attrs)
}

// setCsipLogAnalysisCategoryTreeClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setCsipLogAnalysisCategoryTreeClient(d *svcsip.CsipLogAnalysisCategoryTreeDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newCsipLogAnalysisCategoryTreeReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newCsipLogAnalysisCategoryTreeReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCsipLogAnalysisCategoryTree_MetadataAndSchema validates metadata and
// schema definition.
func TestCsipLogAnalysisCategoryTree_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipLogAnalysisCategoryTreeDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_log_analysis_category_tree", metaResp.TypeName)

	sch := csipLogAnalysisCategoryTreeSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["category_list"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipLogAnalysisCategoryTree_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestCsipLogAnalysisCategoryTree_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCategoryTree", func(request *csipv20221121.DescribeLogAnalysisCategoryTreeRequest) (*csipv20221121.DescribeLogAnalysisCategoryTreeResponse, error) {
		if len(request.MemberId) != 1 || *request.MemberId[0] != "member-12345" {
			t.Errorf("expected member id to be passed to the API request, got %v", request.MemberId)
		}

		return &csipv20221121.DescribeLogAnalysisCategoryTreeResponse{Response: &csipv20221121.DescribeLogAnalysisCategoryTreeResponseParams{
			CategoryList: []*csipv20221121.LogAnalysisProductCategory{
				{
					Product:         csipLogAnalysisCategoryTreeStr("cvm"),
					ProductName:     csipLogAnalysisCategoryTreeStr("Cloud Virtual Machine"),
					LogCategory:     csipLogAnalysisCategoryTreeStr("operation"),
					LogCategoryName: csipLogAnalysisCategoryTreeStr("Operation Log"),
					LogSubCategory: []*csipv20221121.KeyValue{
						{
							Key:   csipLogAnalysisCategoryTreeStr("action"),
							Value: csipLogAnalysisCategoryTreeStr("Action"),
						},
					},
				},
			},
			RequestId: csipLogAnalysisCategoryTreeStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisCategoryTreeDataSource().(*svcsip.CsipLogAnalysisCategoryTreeDataSource)
	setCsipLogAnalysisCategoryTreeClient(ds, client)

	sch := csipLogAnalysisCategoryTreeSchema(t)
	raw := buildCsipLogAnalysisCategoryTreeRawValue([]string{"member-12345"})
	req := newCsipLogAnalysisCategoryTreeReadRequest(sch, raw)
	resp := newCsipLogAnalysisCategoryTreeReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisCategoryTreeDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.CategoryList.IsNull())

	var items []svcsip.CsipLogAnalysisCategoryTreeCategoryItemModel
	resp.Diagnostics.Append(result.CategoryList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "cvm", items[0].Product.ValueString())
	assert.Equal(t, "Cloud Virtual Machine", items[0].ProductName.ValueString())
	assert.Equal(t, "operation", items[0].LogCategory.ValueString())
	assert.Equal(t, "Operation Log", items[0].LogCategoryName.ValueString())

	var subItems []svcsip.CsipLogAnalysisCategoryTreeSubCategoryItemModel
	resp.Diagnostics.Append(items[0].LogSubCategory.ElementsAs(context.Background(), &subItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, subItems, 1)
	assert.Equal(t, "action", subItems[0].Key.ValueString())
	assert.Equal(t, "Action", subItems[0].Value.ValueString())
}

// TestCsipLogAnalysisCategoryTree_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestCsipLogAnalysisCategoryTree_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCategoryTree", func(request *csipv20221121.DescribeLogAnalysisCategoryTreeRequest) (*csipv20221121.DescribeLogAnalysisCategoryTreeResponse, error) {
		return &csipv20221121.DescribeLogAnalysisCategoryTreeResponse{Response: &csipv20221121.DescribeLogAnalysisCategoryTreeResponseParams{}}, nil
	})

	ds := svcsip.NewCsipLogAnalysisCategoryTreeDataSource().(*svcsip.CsipLogAnalysisCategoryTreeDataSource)
	setCsipLogAnalysisCategoryTreeClient(ds, client)

	sch := csipLogAnalysisCategoryTreeSchema(t)
	raw := buildCsipLogAnalysisCategoryTreeRawValue(nil)
	req := newCsipLogAnalysisCategoryTreeReadRequest(sch, raw)
	resp := newCsipLogAnalysisCategoryTreeReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipLogAnalysisCategoryTreeDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.CategoryList.IsNull())

	var items []svcsip.CsipLogAnalysisCategoryTreeCategoryItemModel
	resp.Diagnostics.Append(result.CategoryList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCsipLogAnalysisCategoryTree_ReadApiError covers an API-level failure:
// the error must surface through diagnostics.
func TestCsipLogAnalysisCategoryTree_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCategoryTree", func(request *csipv20221121.DescribeLogAnalysisCategoryTreeRequest) (*csipv20221121.DescribeLogAnalysisCategoryTreeResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipLogAnalysisCategoryTreeDataSource().(*svcsip.CsipLogAnalysisCategoryTreeDataSource)
	setCsipLogAnalysisCategoryTreeClient(ds, client)

	sch := csipLogAnalysisCategoryTreeSchema(t)
	raw := buildCsipLogAnalysisCategoryTreeRawValue([]string{"member-12345"})
	req := newCsipLogAnalysisCategoryTreeReadRequest(sch, raw)
	resp := newCsipLogAnalysisCategoryTreeReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
