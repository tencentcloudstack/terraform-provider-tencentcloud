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

func csipCustomRiskRulesStr(s string) *string    { return &s }
func csipCustomRiskRulesUint64(v uint64) *uint64 { return &v }
func csipCustomRiskRulesInt64(v int64) *int64    { return &v }

// csipCustomRiskRulesSchema returns the framework data source schema used to
// build the raw config/state value.
func csipCustomRiskRulesSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipCustomRiskRulesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipCustomRiskRulesFilterType builds the tftypes.Object type for a filters
// element.
func csipCustomRiskRulesFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"values":      tftypes.List{ElementType: tftypes.String},
			"exact_match": tftypes.String,
		},
	}
}

// csipCustomRiskRulesStandardTermType builds the tftypes.Object type for a
// standard_terms element.
func csipCustomRiskRulesStandardTermType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag":   tftypes.String,
			"terms": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// csipCustomRiskRuleItemType builds the tftypes.Object type for a
// risk_rule_list element.
func csipCustomRiskRuleItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"rule_id":             tftypes.String,
			"provider":            tftypes.String,
			"risk_title":          tftypes.String,
			"classify":            tftypes.String,
			"severity":            tftypes.String,
			"status":              tftypes.String,
			"related_uin_count":   tftypes.Number,
			"policy_enable_count": tftypes.Number,
			"asset_type":          tftypes.String,
			"is_free":             tftypes.Number,
			"check_type":          tftypes.String,
			"standard_terms":      tftypes.List{ElementType: csipCustomRiskRulesStandardTermType()},
			"asset_type_icon_url": tftypes.String,
			"enable_default":      tftypes.Number,
		},
	}
}

// csipCustomRiskRulesAttributeOptionItemType builds the tftypes.Object type
// for a provider_list / asset_type_list element.
func csipCustomRiskRulesAttributeOptionItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"text":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// csipCustomRiskRulesStandardNameItemType builds the tftypes.Object type for a
// standard_name_list element.
func csipCustomRiskRulesStandardNameItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":   tftypes.Number,
			"name": tftypes.String,
		},
	}
}

// csipCustomRiskRulesStatisticsItemType builds the tftypes.Object type for a
// rule_severity_list / check_type_list / classify_list / standard_list
// element.
func csipCustomRiskRulesStatisticsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"text":  tftypes.String,
			"value": tftypes.String,
			"count": tftypes.String,
		},
	}
}

// csipCustomRiskRulesRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func csipCustomRiskRulesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                 tftypes.String,
			"member_id":          tftypes.List{ElementType: tftypes.String},
			"filters":            tftypes.List{ElementType: csipCustomRiskRulesFilterType()},
			"order":              tftypes.String,
			"by":                 tftypes.String,
			"risk_rule_list":     tftypes.List{ElementType: csipCustomRiskRuleItemType()},
			"provider_list":      tftypes.List{ElementType: csipCustomRiskRulesAttributeOptionItemType()},
			"asset_type_list":    tftypes.List{ElementType: csipCustomRiskRulesAttributeOptionItemType()},
			"standard_name_list": tftypes.List{ElementType: csipCustomRiskRulesStandardNameItemType()},
			"rule_severity_list": tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()},
			"check_type_list":    tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()},
			"classify_list":      tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()},
			"standard_list":      tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()},
		},
	}
}

// buildCsipCustomRiskRulesRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildCsipCustomRiskRulesRawValue(order, by string, memberIds []string, withFilter bool) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, nil),
		"order":              tftypes.NewValue(tftypes.String, order),
		"by":                 tftypes.NewValue(tftypes.String, by),
		"member_id":          tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"filters":            tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesFilterType()}, nil),
		"risk_rule_list":     tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRuleItemType()}, nil),
		"provider_list":      tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesAttributeOptionItemType()}, nil),
		"asset_type_list":    tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesAttributeOptionItemType()}, nil),
		"standard_name_list": tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesStandardNameItemType()}, nil),
		"rule_severity_list": tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()}, nil),
		"check_type_list":    tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()}, nil),
		"classify_list":      tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()}, nil),
		"standard_list":      tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesStatisticsItemType()}, nil),
	}

	if len(memberIds) > 0 {
		memberIdVals := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			memberIdVals = append(memberIdVals, tftypes.NewValue(tftypes.String, id))
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	if withFilter {
		filter := tftypes.NewValue(csipCustomRiskRulesFilterType(), map[string]tftypes.Value{
			"name":        tftypes.NewValue(tftypes.String, "Status"),
			"values":      tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "CHECKING")}),
			"exact_match": tftypes.NewValue(tftypes.String, "1"),
		})
		attrs["filters"] = tftypes.NewValue(tftypes.List{ElementType: csipCustomRiskRulesFilterType()}, []tftypes.Value{filter})
	}

	return tftypes.NewValue(csipCustomRiskRulesRootType(), attrs)
}

// setCsipCustomRiskRulesClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setCsipCustomRiskRulesClient(d *svcsip.CsipCustomRiskRulesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipCustomRiskRulesReadRequest builds a ReadRequest with the given config
// value and schema.
func newCsipCustomRiskRulesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipCustomRiskRulesReadResponse builds a ReadResponse whose State carries
// the schema, so resp.State.Set can reflect the model into a raw value.
func newCsipCustomRiskRulesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/csip/ -run "TestCsipCustomRiskRules" -v -count=1 -gcflags="all=-l"

// TestCsipCustomRiskRules_MetadataAndSchema validates metadata and schema
// definition.
func TestCsipCustomRiskRules_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipCustomRiskRulesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_custom_risk_rules", metaResp.TypeName)

	sch := csipCustomRiskRulesSchema(t)
	attrs := sch.Attributes

	// Optional inputs
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["by"].(schema.StringAttribute).Optional)

	// Computed outputs
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["risk_rule_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["provider_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["asset_type_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["standard_name_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["rule_severity_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["check_type_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["classify_list"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["standard_list"].(schema.ListNestedAttribute).Computed)

	// Nested filter attributes
	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Required)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Required)
	assert.True(t, filterNested["exact_match"].(schema.StringAttribute).Optional)

	// Nested risk rule item attributes
	ruleNested := attrs["risk_rule_list"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"rule_id", "provider", "risk_title", "classify", "severity", "status", "asset_type", "check_type", "asset_type_icon_url"} {
		nestedAttr, ok := ruleNested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	for _, leaf := range []string{"related_uin_count", "policy_enable_count", "is_free", "enable_default"} {
		nestedAttr, ok := ruleNested[leaf].(schema.Int64Attribute)
		assert.True(t, ok, "nested attribute %s should be Int64Attribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	assert.True(t, ruleNested["standard_terms"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipCustomRiskRules_ReadBasic tests a successful read with one record
// and asserts every leaf field is read back.
func TestCsipCustomRiskRules_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeCustomRiskRules", func(request *csipv20221121.DescribeCustomRiskRulesRequest) (*csipv20221121.DescribeCustomRiskRulesResponse, error) {
		if request.Order == nil || *request.Order != "desc" {
			t.Errorf("expected order to be passed to the API request")
		}
		if request.By == nil || *request.By != "update_time" {
			t.Errorf("expected by to be passed to the API request")
		}
		if len(request.MemberId) != 1 || *request.MemberId[0] != "mem-6wfo0fzks3" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter to be passed to the API request, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Status" {
			t.Errorf("expected filter name to be passed to the API request")
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "CHECKING" {
			t.Errorf("expected filter values to be passed to the API request")
		}
		if request.Filters[0].ExactMatch == nil || *request.Filters[0].ExactMatch != "1" {
			t.Errorf("expected filter exact_match to be passed to the API request")
		}

		return &csipv20221121.DescribeCustomRiskRulesResponse{Response: &csipv20221121.DescribeCustomRiskRulesResponseParams{
			RiskRuleList: []*csipv20221121.CustomRiskRuleItem{
				{
					RuleID:            csipCustomRiskRulesStr("rule-001"),
					Provider:          csipCustomRiskRulesStr("tencent"),
					RiskTitle:         csipCustomRiskRulesStr("tf-test-risk-title"),
					Classify:          csipCustomRiskRulesStr("expose"),
					Severity:          csipCustomRiskRulesStr("high"),
					Status:            csipCustomRiskRulesStr("Enabled"),
					RelatedUinCount:   csipCustomRiskRulesUint64(3),
					PolicyEnableCount: csipCustomRiskRulesUint64(2),
					AssetType:         csipCustomRiskRulesStr("cvm"),
					IsFree:            csipCustomRiskRulesUint64(1),
					CheckType:         csipCustomRiskRulesStr("网络安全"),
					StandardTerms: []*csipv20221121.StandardTerm{
						{
							Tag:   csipCustomRiskRulesStr("等保三级"),
							Terms: []*string{csipCustomRiskRulesStr("term-a"), csipCustomRiskRulesStr("term-b")},
						},
					},
					AssetTypeIconURL: csipCustomRiskRulesStr("https://example.com/icon.png"),
					EnableDefault:    csipCustomRiskRulesUint64(1),
				},
			},
			ProviderList: []*csipv20221121.AttributeOptionSet{
				{
					Text:  csipCustomRiskRulesStr("tencent_cloud"),
					Value: csipCustomRiskRulesStr("Tencent Cloud"),
				},
			},
			AssetTypeList: []*csipv20221121.AttributeOptionSet{
				{
					Text:  csipCustomRiskRulesStr("cvm_instance"),
					Value: csipCustomRiskRulesStr("CVM"),
				},
			},
			StandardNameList: []*csipv20221121.StandardItem{
				{
					ID:   csipCustomRiskRulesUint64(1),
					Name: csipCustomRiskRulesStr("等保三级"),
				},
			},
			RuleSeverityList: []*csipv20221121.RuleStatisticsItem{
				{
					Text:  csipCustomRiskRulesStr("high"),
					Value: csipCustomRiskRulesStr("3"),
					Count: csipCustomRiskRulesStr("10"),
				},
			},
			CheckTypeList: []*csipv20221121.RuleStatisticsItem{
				{
					Text:  csipCustomRiskRulesStr("网络安全"),
					Value: csipCustomRiskRulesStr("network_security"),
					Count: csipCustomRiskRulesStr("5"),
				},
			},
			ClassifyList: []*csipv20221121.RuleStatisticsItem{
				{
					Text:  csipCustomRiskRulesStr("expose"),
					Value: csipCustomRiskRulesStr("exposure"),
					Count: csipCustomRiskRulesStr("2"),
				},
			},
			StandardList: []*csipv20221121.RuleStatisticsItem{
				{
					Text:  csipCustomRiskRulesStr("等保三级"),
					Value: csipCustomRiskRulesStr("dbps3"),
					Count: csipCustomRiskRulesStr("7"),
				},
			},
			RequestId: csipCustomRiskRulesStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipCustomRiskRulesDataSource().(*svcsip.CsipCustomRiskRulesDataSource)
	setCsipCustomRiskRulesClient(ds, client)

	sch := csipCustomRiskRulesSchema(t)
	raw := buildCsipCustomRiskRulesRawValue("desc", "update_time", []string{"mem-6wfo0fzks3"}, true)
	req := newCsipCustomRiskRulesReadRequest(sch, raw)
	resp := newCsipCustomRiskRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipCustomRiskRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	// risk_rule_list
	assert.False(t, result.RiskRuleList.IsNull())
	var riskRuleItems []svcsip.CsipCustomRiskRuleItemModel
	resp.Diagnostics.Append(result.RiskRuleList.ElementsAs(context.Background(), &riskRuleItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, riskRuleItems, 1)

	assert.Equal(t, "rule-001", riskRuleItems[0].RuleId.ValueString())
	assert.Equal(t, "tencent", riskRuleItems[0].Provider.ValueString())
	assert.Equal(t, "tf-test-risk-title", riskRuleItems[0].RiskTitle.ValueString())
	assert.Equal(t, "expose", riskRuleItems[0].Classify.ValueString())
	assert.Equal(t, "high", riskRuleItems[0].Severity.ValueString())
	assert.Equal(t, "Enabled", riskRuleItems[0].Status.ValueString())
	assert.Equal(t, int64(3), riskRuleItems[0].RelatedUinCount.ValueInt64())
	assert.Equal(t, int64(2), riskRuleItems[0].PolicyEnableCount.ValueInt64())
	assert.Equal(t, "cvm", riskRuleItems[0].AssetType.ValueString())
	assert.Equal(t, int64(1), riskRuleItems[0].IsFree.ValueInt64())
	assert.Equal(t, "网络安全", riskRuleItems[0].CheckType.ValueString())
	assert.Equal(t, "https://example.com/icon.png", riskRuleItems[0].AssetTypeIconUrl.ValueString())
	assert.Equal(t, int64(1), riskRuleItems[0].EnableDefault.ValueInt64())

	// standard_terms nested list
	assert.False(t, riskRuleItems[0].StandardTerms.IsNull())
	var standardTerms []svcsip.CsipCustomRiskRuleStandardTermModel
	resp.Diagnostics.Append(riskRuleItems[0].StandardTerms.ElementsAs(context.Background(), &standardTerms, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, standardTerms, 1)
	assert.Equal(t, "等保三级", standardTerms[0].Tag.ValueString())
	assert.False(t, standardTerms[0].Terms.IsNull())
	var terms []types.String
	resp.Diagnostics.Append(standardTerms[0].Terms.ElementsAs(context.Background(), &terms, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, terms, 2)
	assert.Equal(t, "term-a", terms[0].ValueString())
	assert.Equal(t, "term-b", terms[1].ValueString())

	// provider_list
	assert.False(t, result.ProviderList.IsNull())
	var providerItems []svcsip.CsipCustomRiskRuleAttributeOptionItemModel
	resp.Diagnostics.Append(result.ProviderList.ElementsAs(context.Background(), &providerItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, providerItems, 1)
	assert.Equal(t, "tencent_cloud", providerItems[0].Text.ValueString())
	assert.Equal(t, "Tencent Cloud", providerItems[0].Value.ValueString())

	// asset_type_list
	assert.False(t, result.AssetTypeList.IsNull())
	var assetTypeItems []svcsip.CsipCustomRiskRuleAttributeOptionItemModel
	resp.Diagnostics.Append(result.AssetTypeList.ElementsAs(context.Background(), &assetTypeItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, assetTypeItems, 1)
	assert.Equal(t, "cvm_instance", assetTypeItems[0].Text.ValueString())
	assert.Equal(t, "CVM", assetTypeItems[0].Value.ValueString())

	// standard_name_list
	assert.False(t, result.StandardNameList.IsNull())
	var standardNameItems []svcsip.CsipCustomRiskRuleStandardNameItemModel
	resp.Diagnostics.Append(result.StandardNameList.ElementsAs(context.Background(), &standardNameItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, standardNameItems, 1)
	assert.Equal(t, int64(1), standardNameItems[0].Id.ValueInt64())
	assert.Equal(t, "等保三级", standardNameItems[0].Name.ValueString())

	// rule_severity_list
	assert.False(t, result.RuleSeverityList.IsNull())
	var ruleSeverityItems []svcsip.CsipCustomRiskRuleStatisticsItemModel
	resp.Diagnostics.Append(result.RuleSeverityList.ElementsAs(context.Background(), &ruleSeverityItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, ruleSeverityItems, 1)
	assert.Equal(t, "high", ruleSeverityItems[0].Text.ValueString())
	assert.Equal(t, "3", ruleSeverityItems[0].Value.ValueString())
	assert.Equal(t, "10", ruleSeverityItems[0].Count.ValueString())

	// check_type_list
	assert.False(t, result.CheckTypeList.IsNull())
	var checkTypeItems []svcsip.CsipCustomRiskRuleStatisticsItemModel
	resp.Diagnostics.Append(result.CheckTypeList.ElementsAs(context.Background(), &checkTypeItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, checkTypeItems, 1)
	assert.Equal(t, "网络安全", checkTypeItems[0].Text.ValueString())
	assert.Equal(t, "network_security", checkTypeItems[0].Value.ValueString())
	assert.Equal(t, "5", checkTypeItems[0].Count.ValueString())

	// classify_list
	assert.False(t, result.ClassifyList.IsNull())
	var classifyItems []svcsip.CsipCustomRiskRuleStatisticsItemModel
	resp.Diagnostics.Append(result.ClassifyList.ElementsAs(context.Background(), &classifyItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, classifyItems, 1)
	assert.Equal(t, "expose", classifyItems[0].Text.ValueString())
	assert.Equal(t, "exposure", classifyItems[0].Value.ValueString())
	assert.Equal(t, "2", classifyItems[0].Count.ValueString())

	// standard_list
	assert.False(t, result.StandardList.IsNull())
	var standardItems []svcsip.CsipCustomRiskRuleStatisticsItemModel
	resp.Diagnostics.Append(result.StandardList.ElementsAs(context.Background(), &standardItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, standardItems, 1)
	assert.Equal(t, "等保三级", standardItems[0].Text.ValueString())
	assert.Equal(t, "dbps3", standardItems[0].Value.ValueString())
	assert.Equal(t, "7", standardItems[0].Count.ValueString())
}

// TestCsipCustomRiskRules_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with empty lists.
func TestCsipCustomRiskRules_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeCustomRiskRules", func(request *csipv20221121.DescribeCustomRiskRulesRequest) (*csipv20221121.DescribeCustomRiskRulesResponse, error) {
		return &csipv20221121.DescribeCustomRiskRulesResponse{Response: &csipv20221121.DescribeCustomRiskRulesResponseParams{
			RiskRuleList: []*csipv20221121.CustomRiskRuleItem{},
			RequestId:    csipCustomRiskRulesStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipCustomRiskRulesDataSource().(*svcsip.CsipCustomRiskRulesDataSource)
	setCsipCustomRiskRulesClient(ds, client)

	sch := csipCustomRiskRulesSchema(t)
	raw := buildCsipCustomRiskRulesRawValue("desc", "update_time", nil, false)
	req := newCsipCustomRiskRulesReadRequest(sch, raw)
	resp := newCsipCustomRiskRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipCustomRiskRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.RiskRuleList.IsNull())
	assert.Equal(t, 0, len(result.RiskRuleList.Elements()))
	assert.False(t, result.ProviderList.IsNull())
	assert.Equal(t, 0, len(result.ProviderList.Elements()))
	assert.False(t, result.AssetTypeList.IsNull())
	assert.Equal(t, 0, len(result.AssetTypeList.Elements()))
	assert.False(t, result.StandardNameList.IsNull())
	assert.Equal(t, 0, len(result.StandardNameList.Elements()))
	assert.False(t, result.RuleSeverityList.IsNull())
	assert.Equal(t, 0, len(result.RuleSeverityList.Elements()))
	assert.False(t, result.CheckTypeList.IsNull())
	assert.Equal(t, 0, len(result.CheckTypeList.Elements()))
	assert.False(t, result.ClassifyList.IsNull())
	assert.Equal(t, 0, len(result.ClassifyList.Elements()))
	assert.False(t, result.StandardList.IsNull())
	assert.Equal(t, 0, len(result.StandardList.Elements()))
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestCsipCustomRiskRules_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty
// state.
func TestCsipCustomRiskRules_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeCustomRiskRules", func(request *csipv20221121.DescribeCustomRiskRulesRequest) (*csipv20221121.DescribeCustomRiskRulesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipCustomRiskRulesDataSource().(*svcsip.CsipCustomRiskRulesDataSource)
	setCsipCustomRiskRulesClient(ds, client)

	sch := csipCustomRiskRulesSchema(t)
	raw := buildCsipCustomRiskRulesRawValue("desc", "update_time", nil, false)
	req := newCsipCustomRiskRulesReadRequest(sch, raw)
	resp := newCsipCustomRiskRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCsipCustomRiskRulesService_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestCsipCustomRiskRulesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	callCount := 0
	patches.ApplyMethodFunc(csipClient, "DescribeCustomRiskRules", func(request *csipv20221121.DescribeCustomRiskRulesRequest) (*csipv20221121.DescribeCustomRiskRulesResponse, error) {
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
			riskList := make([]*csipv20221121.CustomRiskRuleItem, 0, 100)
			for i := 0; i < 100; i++ {
				riskList = append(riskList, &csipv20221121.CustomRiskRuleItem{
					RuleID:   csipCustomRiskRulesStr(fmt.Sprintf("rule-page1-%d", i)),
					Severity: csipCustomRiskRulesStr("high"),
				})
			}

			return &csipv20221121.DescribeCustomRiskRulesResponse{Response: &csipv20221121.DescribeCustomRiskRulesResponseParams{
				TotalCount:   csipCustomRiskRulesInt64(101),
				RiskRuleList: riskList,
				ProviderList: []*csipv20221121.AttributeOptionSet{
					{Text: csipCustomRiskRulesStr("Tencent Cloud"), Value: csipCustomRiskRulesStr("tencent")},
				},
				AssetTypeList: []*csipv20221121.AttributeOptionSet{
					{Text: csipCustomRiskRulesStr("CVM"), Value: csipCustomRiskRulesStr("cvm_instance")},
				},
				StandardNameList: []*csipv20221121.StandardItem{
					{ID: csipCustomRiskRulesUint64(1), Name: csipCustomRiskRulesStr("等保三级")},
				},
				RuleSeverityList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("high"), Value: csipCustomRiskRulesStr("high"), Count: csipCustomRiskRulesStr("80")},
				},
				CheckTypeList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("Network Security"), Value: csipCustomRiskRulesStr("network_security"), Count: csipCustomRiskRulesStr("30")},
				},
				ClassifyList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("Emergency Risk Governance"), Value: csipCustomRiskRulesStr("emergency"), Count: csipCustomRiskRulesStr("5")},
				},
				StandardList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("等保三级"), Value: csipCustomRiskRulesStr("dbps3"), Count: csipCustomRiskRulesStr("12")},
				},
				RequestId: csipCustomRiskRulesStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			// The real API returns the enumeration and statistics lists in
			// full on every page; only RiskRuleList is paginated. Mirror that
			// here to lock in first-page-only capture.
			return &csipv20221121.DescribeCustomRiskRulesResponse{Response: &csipv20221121.DescribeCustomRiskRulesResponseParams{
				TotalCount: csipCustomRiskRulesInt64(101),
				RiskRuleList: []*csipv20221121.CustomRiskRuleItem{
					{RuleID: csipCustomRiskRulesStr("rule-page2-0"), Severity: csipCustomRiskRulesStr("low")},
				},
				ProviderList: []*csipv20221121.AttributeOptionSet{
					{Text: csipCustomRiskRulesStr("Tencent Cloud"), Value: csipCustomRiskRulesStr("tencent")},
				},
				AssetTypeList: []*csipv20221121.AttributeOptionSet{
					{Text: csipCustomRiskRulesStr("CVM"), Value: csipCustomRiskRulesStr("cvm_instance")},
				},
				RuleSeverityList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("high"), Value: csipCustomRiskRulesStr("high"), Count: csipCustomRiskRulesStr("80")},
				},
				CheckTypeList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("Network Security"), Value: csipCustomRiskRulesStr("network_security"), Count: csipCustomRiskRulesStr("30")},
				},
				ClassifyList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("Emergency Risk Governance"), Value: csipCustomRiskRulesStr("emergency"), Count: csipCustomRiskRulesStr("5")},
				},
				StandardList: []*csipv20221121.RuleStatisticsItem{
					{Text: csipCustomRiskRulesStr("等保三级"), Value: csipCustomRiskRulesStr("dbps3"), Count: csipCustomRiskRulesStr("12")},
				},
				RequestId: csipCustomRiskRulesStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &csipv20221121.DescribeCustomRiskRulesResponse{}, nil
		}
	})

	service := svcsip.NewCsipService(client)
	describeCustomRiskRulesRequest := csipv20221121.NewDescribeCustomRiskRulesRequest()
	describeCustomRiskRulesRequest.Order = csipCustomRiskRulesStr("desc")

	riskRuleList, providerList, assetTypeList, standardNameList, ruleSeverityList, checkTypeList, classifyList, standardList, err := service.DescribeCustomRiskRules(context.Background(), describeCustomRiskRulesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(riskRuleList) != 101 {
		t.Fatalf("expected 101 risk rules across pages, got %d", len(riskRuleList))
	}
	if riskRuleList[0].RuleID == nil || *riskRuleList[0].RuleID != "rule-page1-0" {
		t.Errorf("unexpected first risk rule id: %v", riskRuleList[0].RuleID)
	}
	if riskRuleList[100].RuleID == nil || *riskRuleList[100].RuleID != "rule-page2-0" {
		t.Errorf("unexpected last risk rule id: %v", riskRuleList[100].RuleID)
	}
	if len(standardNameList) != 1 {
		t.Errorf("expected 1 standard name, got %d", len(standardNameList))
	}
	// Enumeration and statistics lists must come from the first page only,
	// even though the API repeats them on every page.
	if len(providerList) != 1 || len(assetTypeList) != 1 {
		t.Errorf("expected 1 provider / asset type entry (first page only), got %d / %d", len(providerList), len(assetTypeList))
	}
	if len(ruleSeverityList) != 1 || len(checkTypeList) != 1 || len(classifyList) != 1 || len(standardList) != 1 {
		t.Errorf("expected 1 entry per statistics list (first page only), got %d / %d / %d / %d", len(ruleSeverityList), len(checkTypeList), len(classifyList), len(standardList))
	}
}
