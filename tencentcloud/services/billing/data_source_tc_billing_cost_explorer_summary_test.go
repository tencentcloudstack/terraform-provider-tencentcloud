package billing_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	billingv20180709 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/billing/v20180709"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svbilling "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/billing"
)

func billingCostExplorerSummaryStr(s string) *string    { return &s }
func billingCostExplorerSummaryUint64(v uint64) *uint64 { return &v }
func billingCostExplorerSummaryInt64(v int64) *int64    { return &v }

func billingCostExplorerSummarySchema(t *testing.T) schema.Schema {
	d := svbilling.NewBillingCostExplorerSummaryDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

func billingCostExplorerSummaryConditionsType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"business_codes":    tftypes.String,
			"product_codes":     tftypes.String,
			"component_code":    tftypes.String,
			"zone_ids":          tftypes.String,
			"region_ids":        tftypes.String,
			"project_ids":       tftypes.String,
			"pay_modes":         tftypes.String,
			"action_types":      tftypes.String,
			"tags":              tftypes.String,
			"fee_type":          tftypes.String,
			"payer_uins":        tftypes.String,
			"owner_uins":        tftypes.String,
			"consumption_types": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryHeadDetailItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryHeaderType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"head_detail": tftypes.List{ElementType: billingCostExplorerSummaryHeadDetailItemType()},
			"name":        tftypes.String,
			"total":       tftypes.String,
		},
	}
}

func billingCostExplorerSummaryTimeDetailItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"time":  tftypes.String,
			"money": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryDetailItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"total":       tftypes.String,
			"time_detail": tftypes.List{ElementType: billingCostExplorerSummaryTimeDetailItemType()},
		},
	}
}

func billingCostExplorerSummaryBusinessItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"business_code":      tftypes.String,
			"business_code_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryProjectItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"project_id":   tftypes.String,
			"project_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryRegionItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"region_id":   tftypes.String,
			"region_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryPayModeItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"pay_mode":      tftypes.String,
			"pay_mode_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryActionTypeItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"action_type":      tftypes.String,
			"action_type_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryZoneItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone_id":   tftypes.String,
			"zone_name": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryOwnerUinItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"owner_uin": tftypes.String,
		},
	}
}

func billingCostExplorerSummaryAmountItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key":     tftypes.String,
			"display": tftypes.Number,
		},
	}
}

func billingCostExplorerSummaryConditionValueType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"business":    tftypes.List{ElementType: billingCostExplorerSummaryBusinessItemType()},
			"project":     tftypes.List{ElementType: billingCostExplorerSummaryProjectItemType()},
			"region":      tftypes.List{ElementType: billingCostExplorerSummaryRegionItemType()},
			"pay_mode":    tftypes.List{ElementType: billingCostExplorerSummaryPayModeItemType()},
			"action_type": tftypes.List{ElementType: billingCostExplorerSummaryActionTypeItemType()},
			"zone":        tftypes.List{ElementType: billingCostExplorerSummaryZoneItemType()},
			"owner_uin":   tftypes.List{ElementType: billingCostExplorerSummaryOwnerUinItemType()},
			"amount":      tftypes.List{ElementType: billingCostExplorerSummaryAmountItemType()},
		},
	}
}

func billingCostExplorerSummaryRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                   tftypes.String,
			"begin_time":           tftypes.String,
			"end_time":             tftypes.String,
			"bill_type":            tftypes.String,
			"period_type":          tftypes.String,
			"dimensions":           tftypes.String,
			"fee_type":             tftypes.String,
			"tag_key_str":          tftypes.String,
			"need_condition_value": tftypes.String,
			"conditions":           billingCostExplorerSummaryConditionsType(),
			"header":               billingCostExplorerSummaryHeaderType(),
			"detail":               tftypes.List{ElementType: billingCostExplorerSummaryDetailItemType()},
			"total_detail":         billingCostExplorerSummaryDetailItemType(),
			"condition_value":      billingCostExplorerSummaryConditionValueType(),
		},
	}
}

// buildBillingCostExplorerSummaryRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildBillingCostExplorerSummaryRawValue(withConditions bool) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"begin_time":           tftypes.NewValue(tftypes.String, "2024-01-01 00:00:00"),
		"end_time":             tftypes.NewValue(tftypes.String, "2024-01-31 23:59:59"),
		"bill_type":            tftypes.NewValue(tftypes.String, "1"),
		"period_type":          tftypes.NewValue(tftypes.String, "month"),
		"dimensions":           tftypes.NewValue(tftypes.String, "business"),
		"fee_type":             tftypes.NewValue(tftypes.String, "cost"),
		"tag_key_str":          tftypes.NewValue(tftypes.String, "tf-tag-key"),
		"need_condition_value": tftypes.NewValue(tftypes.String, "1"),
		"conditions":           tftypes.NewValue(billingCostExplorerSummaryConditionsType(), nil),
		"header":               tftypes.NewValue(billingCostExplorerSummaryHeaderType(), nil),
		"detail":               tftypes.NewValue(tftypes.List{ElementType: billingCostExplorerSummaryDetailItemType()}, nil),
		"total_detail":         tftypes.NewValue(billingCostExplorerSummaryDetailItemType(), nil),
		"condition_value":      tftypes.NewValue(billingCostExplorerSummaryConditionValueType(), nil),
	}

	if withConditions {
		attrs["conditions"] = tftypes.NewValue(billingCostExplorerSummaryConditionsType(), map[string]tftypes.Value{
			"business_codes":    tftypes.NewValue(tftypes.String, "cvm"),
			"product_codes":     tftypes.NewValue(tftypes.String, "cvm_prepaid"),
			"component_code":    tftypes.NewValue(tftypes.String, "component-12345"),
			"zone_ids":          tftypes.NewValue(tftypes.String, "ap-guangzhou-3"),
			"region_ids":        tftypes.NewValue(tftypes.String, "ap-guangzhou"),
			"project_ids":       tftypes.NewValue(tftypes.String, "0"),
			"pay_modes":         tftypes.NewValue(tftypes.String, "postPay"),
			"action_types":      tftypes.NewValue(tftypes.String, "prepay_purchase"),
			"tags":              tftypes.NewValue(tftypes.String, "env=tf-test"),
			"fee_type":          tftypes.NewValue(tftypes.String, "cashPayAmount"),
			"payer_uins":        tftypes.NewValue(tftypes.String, "100000000001"),
			"owner_uins":        tftypes.NewValue(tftypes.String, "100000000001"),
			"consumption_types": tftypes.NewValue(tftypes.String, "consumption-12345"),
		})
	}

	return tftypes.NewValue(billingCostExplorerSummaryRootType(), attrs)
}

func setBillingCostExplorerSummaryClient(d *svbilling.BillingCostExplorerSummaryDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newBillingCostExplorerSummaryReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newBillingCostExplorerSummaryReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestBillingCostExplorerSummary_MetadataAndSchema validates metadata and
// schema definition.
func TestBillingCostExplorerSummary_MetadataAndSchema(t *testing.T) {
	d := svbilling.NewBillingCostExplorerSummaryDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_billing_cost_explorer_summary", metaResp.TypeName)

	sch := billingCostExplorerSummarySchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	for _, req := range []string{"begin_time", "end_time", "bill_type", "period_type", "dimensions", "fee_type"} {
		attr, ok := attrs[req].(schema.StringAttribute)
		assert.True(t, ok, "attribute %s should be StringAttribute", req)
		assert.True(t, attr.Required, "attribute %s should be Required", req)
	}

	for _, opt := range []string{"tag_key_str", "need_condition_value"} {
		attr, ok := attrs[opt].(schema.StringAttribute)
		assert.True(t, ok, "attribute %s should be StringAttribute", opt)
		assert.True(t, attr.Optional, "attribute %s should be Optional", opt)
	}

	conditionsAttr, ok := attrs["conditions"].(schema.SingleNestedAttribute)
	assert.True(t, ok, "conditions should be SingleNestedAttribute")
	assert.True(t, conditionsAttr.Optional)
	for _, leaf := range []string{"business_codes", "product_codes", "component_code", "zone_ids", "region_ids", "project_ids", "pay_modes", "action_types", "tags", "fee_type", "payer_uins", "owner_uins", "consumption_types"} {
		leafAttr, ok := conditionsAttr.Attributes[leaf].(schema.StringAttribute)
		assert.True(t, ok, "conditions attribute %s should be StringAttribute", leaf)
		assert.True(t, leafAttr.Optional, "conditions attribute %s should be Optional", leaf)
	}

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "page_no")
	assert.NotContains(t, attrs, "page_size")
	assert.NotContains(t, attrs, "total")
	assert.NotContains(t, attrs, "total_count")

	headerAttr, ok := attrs["header"].(schema.SingleNestedAttribute)
	assert.True(t, ok, "header should be SingleNestedAttribute")
	assert.True(t, headerAttr.Computed)
	assert.True(t, headerAttr.Attributes["name"].(schema.StringAttribute).Computed)
	assert.True(t, headerAttr.Attributes["total"].(schema.StringAttribute).Computed)
	headDetailAttr, ok := headerAttr.Attributes["head_detail"].(schema.ListNestedAttribute)
	assert.True(t, ok, "head_detail should be ListNestedAttribute")
	assert.True(t, headDetailAttr.Computed)
	assert.True(t, headDetailAttr.NestedObject.Attributes["name"].(schema.StringAttribute).Computed)

	detailAttr, ok := attrs["detail"].(schema.ListNestedAttribute)
	assert.True(t, ok, "detail should be ListNestedAttribute")
	assert.True(t, detailAttr.Computed)
	detailNested := detailAttr.NestedObject.Attributes
	assert.True(t, detailNested["name"].(schema.StringAttribute).Computed)
	assert.True(t, detailNested["total"].(schema.StringAttribute).Computed)
	timeDetailAttr, ok := detailNested["time_detail"].(schema.ListNestedAttribute)
	assert.True(t, ok, "time_detail should be ListNestedAttribute")
	assert.True(t, timeDetailAttr.Computed)
	assert.True(t, timeDetailAttr.NestedObject.Attributes["time"].(schema.StringAttribute).Computed)
	assert.True(t, timeDetailAttr.NestedObject.Attributes["money"].(schema.StringAttribute).Computed)

	totalDetailAttr, ok := attrs["total_detail"].(schema.SingleNestedAttribute)
	assert.True(t, ok, "total_detail should be SingleNestedAttribute")
	assert.True(t, totalDetailAttr.Computed)

	conditionValueAttr, ok := attrs["condition_value"].(schema.SingleNestedAttribute)
	assert.True(t, ok, "condition_value should be SingleNestedAttribute")
	assert.True(t, conditionValueAttr.Computed)
	for _, leaf := range []string{"business", "project", "region", "pay_mode", "action_type", "zone", "owner_uin", "amount"} {
		leafAttr, ok := conditionValueAttr.Attributes[leaf].(schema.ListNestedAttribute)
		assert.True(t, ok, "condition_value attribute %s should be ListNestedAttribute", leaf)
		assert.True(t, leafAttr.Computed, "condition_value attribute %s should be Computed", leaf)
	}
	amountNested := conditionValueAttr.Attributes["amount"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, amountNested["key"].(schema.StringAttribute).Computed)
	assert.True(t, amountNested["display"].(schema.Int64Attribute).Computed)
}

// TestBillingCostExplorerSummary_ReadBasic tests a successful read with one
// detail record and asserts the request inputs and every leaf field read back.
func TestBillingCostExplorerSummary_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	billingClient := &billingv20180709.Client{}
	patches.ApplyMethodReturn(client, "UseBillingV20180709Client", billingClient)

	var gotRequest *billingv20180709.DescribeCostExplorerSummaryRequest
	patches.ApplyMethodFunc(billingClient, "DescribeCostExplorerSummary", func(request *billingv20180709.DescribeCostExplorerSummaryRequest) (*billingv20180709.DescribeCostExplorerSummaryResponse, error) {
		gotRequest = request
		return &billingv20180709.DescribeCostExplorerSummaryResponse{Response: &billingv20180709.DescribeCostExplorerSummaryResponseParams{
			Total: billingCostExplorerSummaryUint64(1),
			Header: &billingv20180709.AnalyseHeaderDetail{
				HeadDetail: []*billingv20180709.AnalyseHeaderTimeDetail{
					{Name: billingCostExplorerSummaryStr("2024-01-01")},
				},
				Name:  billingCostExplorerSummaryStr("Time"),
				Total: billingCostExplorerSummaryStr("100.00"),
			},
			Detail: []*billingv20180709.AnalyseDetail{
				{
					Name:  billingCostExplorerSummaryStr("cvm"),
					Total: billingCostExplorerSummaryStr("100.00"),
					TimeDetail: []*billingv20180709.AnalyseTimeDetail{
						{
							Time:  billingCostExplorerSummaryStr("2024-01-01"),
							Money: billingCostExplorerSummaryStr("100.00"),
						},
					},
				},
			},
			TotalDetail: &billingv20180709.AnalyseDetail{
				Name:  billingCostExplorerSummaryStr("Total"),
				Total: billingCostExplorerSummaryStr("100.00"),
				TimeDetail: []*billingv20180709.AnalyseTimeDetail{
					{
						Time:  billingCostExplorerSummaryStr("2024-01-01"),
						Money: billingCostExplorerSummaryStr("100.00"),
					},
				},
			},
			ConditionValue: &billingv20180709.AnalyseConditionDetail{
				Business: []*billingv20180709.AnalyseBusinessDetail{
					{BusinessCode: billingCostExplorerSummaryStr("cvm"), BusinessCodeName: billingCostExplorerSummaryStr("CVM")},
				},
				Project: []*billingv20180709.AnalyseProjectDetail{
					{ProjectId: billingCostExplorerSummaryStr("0"), ProjectName: billingCostExplorerSummaryStr("default project")},
				},
				Region: []*billingv20180709.AnalyseRegionDetail{
					{RegionId: billingCostExplorerSummaryStr("ap-guangzhou"), RegionName: billingCostExplorerSummaryStr("Guangzhou")},
				},
				PayMode: []*billingv20180709.AnalysePayModeDetail{
					{PayMode: billingCostExplorerSummaryStr("postPay"), PayModeName: billingCostExplorerSummaryStr("Pay-as-you-go")},
				},
				ActionType: []*billingv20180709.AnalyseActionTypeDetail{
					{ActionType: billingCostExplorerSummaryStr("prepay_purchase"), ActionTypeName: billingCostExplorerSummaryStr("Monthly subscription purchase")},
				},
				Zone: []*billingv20180709.AnalyseZoneDetail{
					{ZoneId: billingCostExplorerSummaryStr("ap-guangzhou-3"), ZoneName: billingCostExplorerSummaryStr("Guangzhou Zone 3")},
				},
				OwnerUin: []*billingv20180709.AnalyseOwnerUinDetail{
					{OwnerUin: billingCostExplorerSummaryStr("100000000001")},
				},
				Amount: []*billingv20180709.AnalyseAmountDetail{
					{Key: billingCostExplorerSummaryStr("cashPayAmount"), Display: billingCostExplorerSummaryInt64(1)},
				},
			},
			RequestId: billingCostExplorerSummaryStr("fake-request-id"),
		}}, nil
	})

	ds := svbilling.NewBillingCostExplorerSummaryDataSource().(*svbilling.BillingCostExplorerSummaryDataSource)
	setBillingCostExplorerSummaryClient(ds, client)

	sch := billingCostExplorerSummarySchema(t)
	raw := buildBillingCostExplorerSummaryRawValue(true)
	req := newBillingCostExplorerSummaryReadRequest(sch, raw)
	resp := newBillingCostExplorerSummaryReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	assert.NotNil(t, gotRequest)
	assert.Equal(t, "2024-01-01 00:00:00", *gotRequest.BeginTime)
	assert.Equal(t, "2024-01-31 23:59:59", *gotRequest.EndTime)
	assert.Equal(t, "1", *gotRequest.BillType)
	assert.Equal(t, "month", *gotRequest.PeriodType)
	assert.Equal(t, "business", *gotRequest.Dimensions)
	assert.Equal(t, "cost", *gotRequest.FeeType)
	assert.Equal(t, "tf-tag-key", *gotRequest.TagKeyStr)
	assert.Equal(t, "1", *gotRequest.NeedConditionValue)
	assert.Equal(t, uint64(1), *gotRequest.PageNo)
	assert.Equal(t, uint64(100), *gotRequest.PageSize)
	assert.NotNil(t, gotRequest.Conditions)
	assert.Equal(t, "cvm", *gotRequest.Conditions.BusinessCodes)
	assert.Equal(t, "cvm_prepaid", *gotRequest.Conditions.ProductCodes)
	assert.Equal(t, "component-12345", *gotRequest.Conditions.ComponentCode)
	assert.Equal(t, "ap-guangzhou-3", *gotRequest.Conditions.ZoneIds)
	assert.Equal(t, "ap-guangzhou", *gotRequest.Conditions.RegionIds)
	assert.Equal(t, "0", *gotRequest.Conditions.ProjectIds)
	assert.Equal(t, "postPay", *gotRequest.Conditions.PayModes)
	assert.Equal(t, "prepay_purchase", *gotRequest.Conditions.ActionTypes)
	assert.Equal(t, "env=tf-test", *gotRequest.Conditions.Tags)
	assert.Equal(t, "cashPayAmount", *gotRequest.Conditions.FeeType)
	assert.Equal(t, "100000000001", *gotRequest.Conditions.PayerUins)
	assert.Equal(t, "100000000001", *gotRequest.Conditions.OwnerUins)
	assert.Equal(t, "consumption-12345", *gotRequest.Conditions.ConsumptionTypes)

	var result svbilling.BillingCostExplorerSummaryDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Header.IsNull())
	var header svbilling.BillingCostExplorerSummaryHeaderModel
	resp.Diagnostics.Append(result.Header.As(context.Background(), &header, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "Time", header.Name.ValueString())
	assert.Equal(t, "100.00", header.Total.ValueString())
	var headDetails []svbilling.BillingCostExplorerSummaryHeadDetailItemModel
	resp.Diagnostics.Append(header.HeadDetail.ElementsAs(context.Background(), &headDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, headDetails, 1)
	assert.Equal(t, "2024-01-01", headDetails[0].Name.ValueString())

	assert.False(t, result.Detail.IsNull())
	var details []svbilling.BillingCostExplorerSummaryDetailItemModel
	resp.Diagnostics.Append(result.Detail.ElementsAs(context.Background(), &details, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, details, 1)
	assert.Equal(t, "cvm", details[0].Name.ValueString())
	assert.Equal(t, "100.00", details[0].Total.ValueString())
	var timeDetails []svbilling.BillingCostExplorerSummaryTimeDetailItemModel
	resp.Diagnostics.Append(details[0].TimeDetail.ElementsAs(context.Background(), &timeDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, timeDetails, 1)
	assert.Equal(t, "2024-01-01", timeDetails[0].Time.ValueString())
	assert.Equal(t, "100.00", timeDetails[0].Money.ValueString())

	assert.False(t, result.TotalDetail.IsNull())
	var totalDetail svbilling.BillingCostExplorerSummaryDetailItemModel
	resp.Diagnostics.Append(result.TotalDetail.As(context.Background(), &totalDetail, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "Total", totalDetail.Name.ValueString())
	assert.Equal(t, "100.00", totalDetail.Total.ValueString())

	assert.False(t, result.ConditionValue.IsNull())
	var conditionValue svbilling.BillingCostExplorerSummaryConditionValueModel
	resp.Diagnostics.Append(result.ConditionValue.As(context.Background(), &conditionValue, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())

	var business []svbilling.BillingCostExplorerSummaryBusinessItemModel
	resp.Diagnostics.Append(conditionValue.Business.ElementsAs(context.Background(), &business, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, business, 1)
	assert.Equal(t, "cvm", business[0].BusinessCode.ValueString())
	assert.Equal(t, "CVM", business[0].BusinessCodeName.ValueString())

	var project []svbilling.BillingCostExplorerSummaryProjectItemModel
	resp.Diagnostics.Append(conditionValue.Project.ElementsAs(context.Background(), &project, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, project, 1)
	assert.Equal(t, "0", project[0].ProjectId.ValueString())
	assert.Equal(t, "default project", project[0].ProjectName.ValueString())

	var region []svbilling.BillingCostExplorerSummaryRegionItemModel
	resp.Diagnostics.Append(conditionValue.Region.ElementsAs(context.Background(), &region, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, region, 1)
	assert.Equal(t, "ap-guangzhou", region[0].RegionId.ValueString())
	assert.Equal(t, "Guangzhou", region[0].RegionName.ValueString())

	var payMode []svbilling.BillingCostExplorerSummaryPayModeItemModel
	resp.Diagnostics.Append(conditionValue.PayMode.ElementsAs(context.Background(), &payMode, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, payMode, 1)
	assert.Equal(t, "postPay", payMode[0].PayMode.ValueString())
	assert.Equal(t, "Pay-as-you-go", payMode[0].PayModeName.ValueString())

	var actionType []svbilling.BillingCostExplorerSummaryActionTypeItemModel
	resp.Diagnostics.Append(conditionValue.ActionType.ElementsAs(context.Background(), &actionType, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, actionType, 1)
	assert.Equal(t, "prepay_purchase", actionType[0].ActionType.ValueString())
	assert.Equal(t, "Monthly subscription purchase", actionType[0].ActionTypeName.ValueString())

	var zone []svbilling.BillingCostExplorerSummaryZoneItemModel
	resp.Diagnostics.Append(conditionValue.Zone.ElementsAs(context.Background(), &zone, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, zone, 1)
	assert.Equal(t, "ap-guangzhou-3", zone[0].ZoneId.ValueString())
	assert.Equal(t, "Guangzhou Zone 3", zone[0].ZoneName.ValueString())

	var ownerUin []svbilling.BillingCostExplorerSummaryOwnerUinItemModel
	resp.Diagnostics.Append(conditionValue.OwnerUin.ElementsAs(context.Background(), &ownerUin, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, ownerUin, 1)
	assert.Equal(t, "100000000001", ownerUin[0].OwnerUin.ValueString())

	var amount []svbilling.BillingCostExplorerSummaryAmountItemModel
	resp.Diagnostics.Append(conditionValue.Amount.ElementsAs(context.Background(), &amount, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, amount, 1)
	assert.Equal(t, "cashPayAmount", amount[0].Key.ValueString())
	assert.Equal(t, int64(1), amount[0].Display.ValueInt64())
}

// TestBillingCostExplorerSummary_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty detail list.
func TestBillingCostExplorerSummary_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	billingClient := &billingv20180709.Client{}
	patches.ApplyMethodReturn(client, "UseBillingV20180709Client", billingClient)
	patches.ApplyMethodFunc(billingClient, "DescribeCostExplorerSummary", func(request *billingv20180709.DescribeCostExplorerSummaryRequest) (*billingv20180709.DescribeCostExplorerSummaryResponse, error) {
		return &billingv20180709.DescribeCostExplorerSummaryResponse{Response: &billingv20180709.DescribeCostExplorerSummaryResponseParams{
			Total: billingCostExplorerSummaryUint64(0),
		}}, nil
	})

	ds := svbilling.NewBillingCostExplorerSummaryDataSource().(*svbilling.BillingCostExplorerSummaryDataSource)
	setBillingCostExplorerSummaryClient(ds, client)

	sch := billingCostExplorerSummarySchema(t)
	raw := buildBillingCostExplorerSummaryRawValue(false)
	req := newBillingCostExplorerSummaryReadRequest(sch, raw)
	resp := newBillingCostExplorerSummaryReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svbilling.BillingCostExplorerSummaryDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Detail.IsNull())

	var details []svbilling.BillingCostExplorerSummaryDetailItemModel
	resp.Diagnostics.Append(result.Detail.ElementsAs(context.Background(), &details, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, details, 0)
}

// TestBillingCostExplorerSummary_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestBillingCostExplorerSummary_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	billingClient := &billingv20180709.Client{}
	patches.ApplyMethodReturn(client, "UseBillingV20180709Client", billingClient)
	patches.ApplyMethodFunc(billingClient, "DescribeCostExplorerSummary", func(request *billingv20180709.DescribeCostExplorerSummaryRequest) (*billingv20180709.DescribeCostExplorerSummaryResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svbilling.NewBillingCostExplorerSummaryDataSource().(*svbilling.BillingCostExplorerSummaryDataSource)
	setBillingCostExplorerSummaryClient(ds, client)

	sch := billingCostExplorerSummarySchema(t)
	raw := buildBillingCostExplorerSummaryRawValue(false)
	req := newBillingCostExplorerSummaryReadRequest(sch, raw)
	resp := newBillingCostExplorerSummaryReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestBillingCostExplorerSummaryService_ReadAllPages verifies that the service
// layer drives PageNo/PageSize through every page and aggregates Detail, while
// keeping the summary-level sections from the first page.
func TestBillingCostExplorerSummaryService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	billingClient := &billingv20180709.Client{}
	patches.ApplyMethodReturn(client, "UseBillingV20180709Client", billingClient)

	callCount := 0
	patches.ApplyMethodFunc(billingClient, "DescribeCostExplorerSummary", func(request *billingv20180709.DescribeCostExplorerSummaryRequest) (*billingv20180709.DescribeCostExplorerSummaryResponse, error) {
		callCount++
		if request.PageSize == nil || *request.PageSize != 100 {
			t.Errorf("expected PageSize 100 on call %d, got %v", callCount, request.PageSize)
		}
		var pageNo uint64
		if request.PageNo != nil {
			pageNo = *request.PageNo
		}
		switch callCount {
		case 1:
			if pageNo != 1 {
				t.Errorf("expected PageNo 1 on first call, got %d", pageNo)
			}
			details := make([]*billingv20180709.AnalyseDetail, 0, 100)
			for i := 0; i < 100; i++ {
				details = append(details, &billingv20180709.AnalyseDetail{
					Name:  billingCostExplorerSummaryStr(fmt.Sprintf("page1-%d", i)),
					Total: billingCostExplorerSummaryStr("1.00"),
				})
			}

			return &billingv20180709.DescribeCostExplorerSummaryResponse{Response: &billingv20180709.DescribeCostExplorerSummaryResponseParams{
				Total:          billingCostExplorerSummaryUint64(101),
				Header:         &billingv20180709.AnalyseHeaderDetail{Name: billingCostExplorerSummaryStr("Time"), Total: billingCostExplorerSummaryStr("101.00")},
				Detail:         details,
				TotalDetail:    &billingv20180709.AnalyseDetail{Name: billingCostExplorerSummaryStr("Total"), Total: billingCostExplorerSummaryStr("101.00")},
				ConditionValue: &billingv20180709.AnalyseConditionDetail{},
				RequestId:      billingCostExplorerSummaryStr("fake-request-id"),
			}}, nil
		case 2:
			if pageNo != 2 {
				t.Errorf("expected PageNo 2 on second call, got %d", pageNo)
			}

			return &billingv20180709.DescribeCostExplorerSummaryResponse{Response: &billingv20180709.DescribeCostExplorerSummaryResponseParams{
				Total: billingCostExplorerSummaryUint64(101),
				Header: &billingv20180709.AnalyseHeaderDetail{
					Name:  billingCostExplorerSummaryStr("Other"),
					Total: billingCostExplorerSummaryStr("999.00"),
				},
				Detail: []*billingv20180709.AnalyseDetail{
					{Name: billingCostExplorerSummaryStr("page2-0"), Total: billingCostExplorerSummaryStr("1.00")},
				},
				RequestId: billingCostExplorerSummaryStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &billingv20180709.DescribeCostExplorerSummaryResponse{}, nil
		}
	})

	service := svbilling.NewBillingService(client)
	describeCostExplorerSummaryRequest := billingv20180709.NewDescribeCostExplorerSummaryRequest()
	describeCostExplorerSummaryRequest.BeginTime = billingCostExplorerSummaryStr("2024-01-01 00:00:00")

	summary, err := service.DescribeCostExplorerSummary(context.Background(), describeCostExplorerSummaryRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if summary == nil {
		t.Fatalf("expected non-nil summary")
	}
	if len(summary.Detail) != 101 {
		t.Fatalf("expected 101 detail items across pages, got %d", len(summary.Detail))
	}
	if summary.Detail[0].Name == nil || *summary.Detail[0].Name != "page1-0" {
		t.Errorf("unexpected first detail name: %v", summary.Detail[0].Name)
	}
	if summary.Detail[100].Name == nil || *summary.Detail[100].Name != "page2-0" {
		t.Errorf("unexpected last detail name: %v", summary.Detail[100].Name)
	}
	if summary.Header == nil || summary.Header.Name == nil || *summary.Header.Name != "Time" {
		t.Errorf("expected the header of the first page to be kept")
	}
	if summary.Total != nil {
		t.Errorf("expected Total to be cleared from the returned params, got %v", *summary.Total)
	}
}
