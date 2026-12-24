package waf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	wafv20180125 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/waf/v20180125"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svwaf "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/waf"
)

func wafCustomPageRuleStr(s string) *string { return &s }

// wafCustomPageRuleSchema returns the framework data source schema used to
// build the raw config/state value.
func wafCustomPageRuleSchema(t *testing.T) schema.Schema {
	d := svwaf.NewWafCustomPageRuleDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// wafCustomPageRuleFilterType builds the tftypes.Object type for a filters
// element.
func wafCustomPageRuleFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"values":      tftypes.List{ElementType: tftypes.String},
			"exact_match": tftypes.Bool,
		},
	}
}

// wafCustomPageRuleItemType builds the tftypes.Object type for a rule_list
// element.
func wafCustomPageRuleItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"domain":   tftypes.String,
			"type":     tftypes.String,
			"rule_id":  tftypes.String,
			"scene_id": tftypes.String,
		},
	}
}

// wafCustomPageRuleRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func wafCustomPageRuleRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":        tftypes.String,
			"page_id":   tftypes.String,
			"filters":   tftypes.List{ElementType: wafCustomPageRuleFilterType()},
			"rule_list": tftypes.List{ElementType: wafCustomPageRuleItemType()},
		},
	}
}

// buildWafCustomPageRuleRawValue builds the raw config value with the given
// page id; the other attributes are unset (nil).
func buildWafCustomPageRuleRawValue(pageId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":        tftypes.NewValue(tftypes.String, nil),
		"page_id":   tftypes.NewValue(tftypes.String, pageId),
		"filters":   tftypes.NewValue(tftypes.List{ElementType: wafCustomPageRuleFilterType()}, nil),
		"rule_list": tftypes.NewValue(tftypes.List{ElementType: wafCustomPageRuleItemType()}, nil),
	}

	return tftypes.NewValue(wafCustomPageRuleRootType(), attrs)
}

// setWafCustomPageRuleClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setWafCustomPageRuleClient(d *svwaf.WafCustomPageRuleDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newWafCustomPageRuleReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newWafCustomPageRuleReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestWafCustomPageRule_MetadataAndSchema validates metadata and schema
// definition.
func TestWafCustomPageRule_MetadataAndSchema(t *testing.T) {
	d := svwaf.NewWafCustomPageRuleDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_waf_custom_page_rule", metaResp.TypeName)

	sch := wafCustomPageRuleSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["page_id"].(schema.StringAttribute).Required)

	filtersAttr := attrs["filters"].(schema.ListNestedAttribute)
	assert.True(t, filtersAttr.Optional)
	assert.True(t, filtersAttr.NestedObject.Attributes["name"].(schema.StringAttribute).Required)
	assert.True(t, filtersAttr.NestedObject.Attributes["values"].(schema.ListAttribute).Required)
	assert.True(t, filtersAttr.NestedObject.Attributes["exact_match"].(schema.BoolAttribute).Required)

	ruleListAttr := attrs["rule_list"].(schema.ListNestedAttribute)
	assert.True(t, ruleListAttr.Computed)
	assert.True(t, ruleListAttr.NestedObject.Attributes["domain"].(schema.StringAttribute).Computed)
	assert.True(t, ruleListAttr.NestedObject.Attributes["type"].(schema.StringAttribute).Computed)
	assert.True(t, ruleListAttr.NestedObject.Attributes["rule_id"].(schema.StringAttribute).Computed)
	assert.True(t, ruleListAttr.NestedObject.Attributes["scene_id"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestWafCustomPageRule_ReadBasic tests a successful read with one record and
// asserts every leaf field is read back.
func TestWafCustomPageRule_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPageRule", func(request *wafv20180125.DescribeCustomPageRuleRequest) (*wafv20180125.DescribeCustomPageRuleResponse, error) {
		if request.PageId == nil || *request.PageId != "page-12345" {
			t.Errorf("expected page id to be passed to the API request")
		}

		return &wafv20180125.DescribeCustomPageRuleResponse{Response: &wafv20180125.DescribeCustomPageRuleResponseParams{
			RuleList: []*wafv20180125.CustomPageRuleItem{
				{
					Domain:  wafCustomPageRuleStr("example.com"),
					Type:    wafCustomPageRuleStr("bot"),
					RuleID:  wafCustomPageRuleStr("330000001"),
					SceneID: wafCustomPageRuleStr("300000001"),
				},
			},
			RequestId: wafCustomPageRuleStr("fake-request-id"),
		}}, nil
	})

	ds := svwaf.NewWafCustomPageRuleDataSource().(*svwaf.WafCustomPageRuleDataSource)
	setWafCustomPageRuleClient(ds, client)

	sch := wafCustomPageRuleSchema(t)
	raw := buildWafCustomPageRuleRawValue("page-12345")
	req := newWafCustomPageRuleReadRequest(sch, raw)
	resp := newWafCustomPageRuleReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svwaf.WafCustomPageRuleDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "page-12345", result.PageId.ValueString())
	assert.False(t, result.RuleList.IsNull())

	var items []svwaf.WafCustomPageRuleItemModel
	resp.Diagnostics.Append(result.RuleList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)
	assert.Equal(t, "example.com", items[0].Domain.ValueString())
	assert.Equal(t, "bot", items[0].Type.ValueString())
	assert.Equal(t, "330000001", items[0].RuleId.ValueString())
	assert.Equal(t, "300000001", items[0].SceneId.ValueString())
}

// TestWafCustomPageRule_ReadEmpty covers an empty result: a legitimate answer,
// not a failure.
func TestWafCustomPageRule_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPageRule", func(request *wafv20180125.DescribeCustomPageRuleRequest) (*wafv20180125.DescribeCustomPageRuleResponse, error) {
		return &wafv20180125.DescribeCustomPageRuleResponse{Response: &wafv20180125.DescribeCustomPageRuleResponseParams{}}, nil
	})

	ds := svwaf.NewWafCustomPageRuleDataSource().(*svwaf.WafCustomPageRuleDataSource)
	setWafCustomPageRuleClient(ds, client)

	sch := wafCustomPageRuleSchema(t)
	raw := buildWafCustomPageRuleRawValue("page-empty")
	req := newWafCustomPageRuleReadRequest(sch, raw)
	resp := newWafCustomPageRuleReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svwaf.WafCustomPageRuleDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.RuleList.IsNull())

	var items []svwaf.WafCustomPageRuleItemModel
	resp.Diagnostics.Append(result.RuleList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestWafCustomPageRule_ReadApiError covers an API-level failure: the error
// must surface through diagnostics.
func TestWafCustomPageRule_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPageRule", func(request *wafv20180125.DescribeCustomPageRuleRequest) (*wafv20180125.DescribeCustomPageRuleResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svwaf.NewWafCustomPageRuleDataSource().(*svwaf.WafCustomPageRuleDataSource)
	setWafCustomPageRuleClient(ds, client)

	sch := wafCustomPageRuleSchema(t)
	raw := buildWafCustomPageRuleRawValue("page-12345")
	req := newWafCustomPageRuleReadRequest(sch, raw)
	resp := newWafCustomPageRuleReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestWafCustomPageRuleService_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestWafCustomPageRuleService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)

	callCount := 0
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPageRule", func(request *wafv20180125.DescribeCustomPageRuleRequest) (*wafv20180125.DescribeCustomPageRuleResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 20 {
			t.Errorf("expected Limit 20 on call %d, got %v", callCount, request.Limit)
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
			rules := make([]*wafv20180125.CustomPageRuleItem, 0, 20)
			for i := 0; i < 20; i++ {
				rules = append(rules, &wafv20180125.CustomPageRuleItem{
					Domain: wafCustomPageRuleStr(fmt.Sprintf("page1-%d.example.com", i)),
					Type:   wafCustomPageRuleStr("acl"),
				})
			}

			return &wafv20180125.DescribeCustomPageRuleResponse{Response: &wafv20180125.DescribeCustomPageRuleResponseParams{
				RuleList:  rules,
				RequestId: wafCustomPageRuleStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 20 {
				t.Errorf("expected offset 20 on second call, got %d", offset)
			}

			return &wafv20180125.DescribeCustomPageRuleResponse{Response: &wafv20180125.DescribeCustomPageRuleResponseParams{
				RuleList: []*wafv20180125.CustomPageRuleItem{
					{Domain: wafCustomPageRuleStr("page2-0.example.com"), Type: wafCustomPageRuleStr("cc")},
				},
				RequestId: wafCustomPageRuleStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &wafv20180125.DescribeCustomPageRuleResponse{}, nil
		}
	})

	service := svwaf.NewWafService(client)
	describeCustomPageRuleRequest := wafv20180125.NewDescribeCustomPageRuleRequest()
	describeCustomPageRuleRequest.PageId = wafCustomPageRuleStr("page-12345")

	ruleList, err := service.DescribeWafCustomPageRule(context.Background(), describeCustomPageRuleRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(ruleList) != 21 {
		t.Fatalf("expected 21 rules across pages, got %d", len(ruleList))
	}
	if ruleList[0].Domain == nil || *ruleList[0].Domain != "page1-0.example.com" {
		t.Errorf("unexpected first rule domain: %v", ruleList[0].Domain)
	}
	if ruleList[20].Domain == nil || *ruleList[20].Domain != "page2-0.example.com" {
		t.Errorf("unexpected last rule domain: %v", ruleList[20].Domain)
	}
}
