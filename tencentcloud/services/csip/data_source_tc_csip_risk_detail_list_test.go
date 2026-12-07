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

func csipRiskDetailListStr(s string) *string    { return &s }
func csipRiskDetailListInt64(v int64) *int64    { return &v }
func csipRiskDetailListUint64(v uint64) *uint64 { return &v }

// csipRiskDetailListSchema returns the framework data source schema used to
// build the raw config/state value.
func csipRiskDetailListSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipRiskDetailListDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipRiskDetailListFilterType builds the tftypes.Object type for a filters
// element.
func csipRiskDetailListFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"values":      tftypes.List{ElementType: tftypes.String},
			"exact_match": tftypes.String,
		},
	}
}

// csipRiskDetailListItemType builds the tftypes.Object type for an
// asset_risk_detail_list element.
func csipRiskDetailListItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"create_time":        tftypes.String,
			"update_time":        tftypes.String,
			"risk_status":        tftypes.Number,
			"risk_content":       tftypes.String,
			"provider":           tftypes.String,
			"provider_name":      tftypes.String,
			"cloud_account_id":   tftypes.String,
			"cloud_account_name": tftypes.String,
			"instance_id":        tftypes.String,
			"instance_name":      tftypes.String,
			"risk_id":            tftypes.Number,
			"risk_rule_id":       tftypes.String,
			"check_status":       tftypes.String,
			"app_id":             tftypes.Number,
			"asset_type":         tftypes.String,
			"reason":             tftypes.String,
		},
	}
}

// csipRiskDetailListRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func csipRiskDetailListRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                     tftypes.String,
			"risk_rule_id":           tftypes.String,
			"member_id":              tftypes.List{ElementType: tftypes.String},
			"filters":                tftypes.List{ElementType: csipRiskDetailListFilterType()},
			"order":                  tftypes.String,
			"by":                     tftypes.String,
			"instance_id":            tftypes.String,
			"asset_risk_detail_list": tftypes.List{ElementType: csipRiskDetailListItemType()},
		},
	}
}

// buildCsipRiskDetailListRawValue builds the raw config value with the given
// query inputs; every other attribute is unset (nil).
func buildCsipRiskDetailListRawValue(riskRuleId string, withFilter bool, withMemberIds bool) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                     tftypes.NewValue(tftypes.String, nil),
		"risk_rule_id":           tftypes.NewValue(tftypes.String, riskRuleId),
		"member_id":              tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"filters":                tftypes.NewValue(tftypes.List{ElementType: csipRiskDetailListFilterType()}, nil),
		"order":                  tftypes.NewValue(tftypes.String, nil),
		"by":                     tftypes.NewValue(tftypes.String, nil),
		"instance_id":            tftypes.NewValue(tftypes.String, nil),
		"asset_risk_detail_list": tftypes.NewValue(tftypes.List{ElementType: csipRiskDetailListItemType()}, nil),
	}

	if withMemberIds {
		memberIdVals := []tftypes.Value{
			tftypes.NewValue(tftypes.String, "mem-6wfo0fzks3"),
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	if withFilter {
		filter := tftypes.NewValue(csipRiskDetailListFilterType(), map[string]tftypes.Value{
			"name":        tftypes.NewValue(tftypes.String, "Status"),
			"values":      tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "CHECKING")}),
			"exact_match": tftypes.NewValue(tftypes.String, "1"),
		})
		attrs["filters"] = tftypes.NewValue(tftypes.List{ElementType: csipRiskDetailListFilterType()}, []tftypes.Value{filter})
	}

	return tftypes.NewValue(csipRiskDetailListRootType(), attrs)
}

// setCsipRiskDetailListClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setCsipRiskDetailListClient(d *svcsip.CsipRiskDetailListDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipRiskDetailListReadRequest builds a ReadRequest with the given config
// value and schema.
func newCsipRiskDetailListReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipRiskDetailListReadResponse builds a ReadResponse whose State carries
// the schema, so resp.State.Set can reflect the model into a raw value.
func newCsipRiskDetailListReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/csip/ -run "TestCsipRiskDetailList" -v -count=1 -gcflags="all=-l"

// TestCsipRiskDetailList_MetadataAndSchema validates metadata and schema
// definition.
func TestCsipRiskDetailList_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipRiskDetailListDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_risk_detail_list", metaResp.TypeName)

	sch := csipRiskDetailListSchema(t)
	attrs := sch.Attributes

	// Optional / Required inputs
	assert.True(t, attrs["risk_rule_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["by"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["instance_id"].(schema.StringAttribute).Optional)

	// Computed outputs
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["asset_risk_detail_list"].(schema.ListNestedAttribute).Computed)

	// Nested filter attributes
	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Required)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Required)
	assert.True(t, filterNested["exact_match"].(schema.StringAttribute).Optional)

	// Nested risk detail item attributes
	riskNested := attrs["asset_risk_detail_list"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"create_time", "update_time", "risk_content", "provider", "provider_name", "cloud_account_id", "cloud_account_name", "instance_id", "instance_name", "risk_rule_id", "check_status", "asset_type", "reason"} {
		nestedAttr, ok := riskNested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	for _, leaf := range []string{"risk_status", "risk_id", "app_id"} {
		nestedAttr, ok := riskNested[leaf].(schema.Int64Attribute)
		assert.True(t, ok, "nested attribute %s should be Int64Attribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipRiskDetailList_ReadBasic tests a successful read with one record
// and asserts every leaf field is read back.
func TestCsipRiskDetailList_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeRiskDetailList", func(request *csipv20221121.DescribeRiskDetailListRequest) (*csipv20221121.DescribeRiskDetailListResponse, error) {
		if request.RiskRuleId == nil || *request.RiskRuleId != "tf-test-risk-rule-id" {
			t.Errorf("expected risk_rule_id to be passed to the API request, got %v", request.RiskRuleId)
		}
		if len(request.MemberId) != 1 || request.MemberId[0] == nil || *request.MemberId[0] != "mem-6wfo0fzks3" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}
		if len(request.Filters) != 1 || request.Filters[0] == nil || request.Filters[0].Name == nil || *request.Filters[0].Name != "Status" {
			t.Errorf("expected filters to be passed to the API request, got %v", request.Filters)
		}

		return &csipv20221121.DescribeRiskDetailListResponse{Response: &csipv20221121.DescribeRiskDetailListResponseParams{
			TotalCount: csipRiskDetailListInt64(1),
			AssetRiskDetailList: []*csipv20221121.RiskDetailItem{
				{
					CreateTime:       csipRiskDetailListStr("2024-01-01 00:00:00"),
					UpdateTime:       csipRiskDetailListStr("2024-01-02 00:00:00"),
					RiskStatus:       csipRiskDetailListInt64(1),
					RiskContent:      csipRiskDetailListStr("tf-test-risk-content"),
					Provider:         csipRiskDetailListStr("tencentcloud"),
					ProviderName:     csipRiskDetailListStr("Tencent Cloud"),
					CloudAccountId:   csipRiskDetailListStr("100012345678"),
					CloudAccountName: csipRiskDetailListStr("tf-test-account-name"),
					InstanceId:       csipRiskDetailListStr("ins-12345"),
					InstanceName:     csipRiskDetailListStr("tf-test-instance"),
					RiskId:           csipRiskDetailListUint64(67890),
					RiskRuleId:       csipRiskDetailListStr("tf-test-risk-rule-id"),
					CheckStatus:      csipRiskDetailListStr("CHECKING"),
					AppID:            csipRiskDetailListUint64(1252002000),
					AssetType:        csipRiskDetailListStr("CVM"),
					Reason:           csipRiskDetailListStr("tf-test-reason"),
				},
			},
			RequestId: csipRiskDetailListStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipRiskDetailListDataSource().(*svcsip.CsipRiskDetailListDataSource)
	setCsipRiskDetailListClient(ds, client)

	sch := csipRiskDetailListSchema(t)
	raw := buildCsipRiskDetailListRawValue("tf-test-risk-rule-id", true, true)
	req := newCsipRiskDetailListReadRequest(sch, raw)
	resp := newCsipRiskDetailListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipRiskDetailListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.AssetRiskDetailList.IsNull())

	var items []svcsip.CsipRiskDetailListItemModel
	resp.Diagnostics.Append(result.AssetRiskDetailList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	// Every leaf field.
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].UpdateTime.ValueString())
	assert.Equal(t, int64(1), items[0].RiskStatus.ValueInt64())
	assert.Equal(t, "tf-test-risk-content", items[0].RiskContent.ValueString())
	assert.Equal(t, "tencentcloud", items[0].Provider.ValueString())
	assert.Equal(t, "Tencent Cloud", items[0].ProviderName.ValueString())
	assert.Equal(t, "100012345678", items[0].CloudAccountId.ValueString())
	assert.Equal(t, "tf-test-account-name", items[0].CloudAccountName.ValueString())
	assert.Equal(t, "ins-12345", items[0].InstanceId.ValueString())
	assert.Equal(t, "tf-test-instance", items[0].InstanceName.ValueString())
	assert.Equal(t, int64(67890), items[0].RiskId.ValueInt64())
	assert.Equal(t, "tf-test-risk-rule-id", items[0].RiskRuleId.ValueString())
	assert.Equal(t, "CHECKING", items[0].CheckStatus.ValueString())
	assert.Equal(t, int64(1252002000), items[0].AppId.ValueInt64())
	assert.Equal(t, "CVM", items[0].AssetType.ValueString())
	assert.Equal(t, "tf-test-reason", items[0].Reason.ValueString())
}

// TestCsipRiskDetailList_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestCsipRiskDetailList_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeRiskDetailList", func(request *csipv20221121.DescribeRiskDetailListRequest) (*csipv20221121.DescribeRiskDetailListResponse, error) {
		return &csipv20221121.DescribeRiskDetailListResponse{Response: &csipv20221121.DescribeRiskDetailListResponseParams{}}, nil
	})

	ds := svcsip.NewCsipRiskDetailListDataSource().(*svcsip.CsipRiskDetailListDataSource)
	setCsipRiskDetailListClient(ds, client)

	sch := csipRiskDetailListSchema(t)
	raw := buildCsipRiskDetailListRawValue("tf-test-risk-rule-id", false, false)
	req := newCsipRiskDetailListReadRequest(sch, raw)
	resp := newCsipRiskDetailListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipRiskDetailListDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.AssetRiskDetailList.IsNull())

	var items []svcsip.CsipRiskDetailListItemModel
	resp.Diagnostics.Append(result.AssetRiskDetailList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCsipRiskDetailList_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty
// state.
func TestCsipRiskDetailList_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeRiskDetailList", func(request *csipv20221121.DescribeRiskDetailListRequest) (*csipv20221121.DescribeRiskDetailListResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipRiskDetailListDataSource().(*svcsip.CsipRiskDetailListDataSource)
	setCsipRiskDetailListClient(ds, client)

	sch := csipRiskDetailListSchema(t)
	raw := buildCsipRiskDetailListRawValue("tf-test-risk-rule-id", false, false)
	req := newCsipRiskDetailListReadRequest(sch, raw)
	resp := newCsipRiskDetailListReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCsipRiskDetailListService_ReadAllPages verifies that the service layer
// loops through every page with the fixed page size and returns the complete
// set (the total count stays internal).
func TestCsipRiskDetailListService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	callCount := 0
	patches.ApplyMethodFunc(csipClient, "DescribeRiskDetailList", func(request *csipv20221121.DescribeRiskDetailListRequest) (*csipv20221121.DescribeRiskDetailListResponse, error) {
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
			details := make([]*csipv20221121.RiskDetailItem, 0, 100)
			for i := 0; i < 100; i++ {
				details = append(details, &csipv20221121.RiskDetailItem{
					RiskId:     csipRiskDetailListUint64(uint64(i)),
					RiskRuleId: csipRiskDetailListStr(fmt.Sprintf("tf-test-risk-rule-id-%d", i)),
				})
			}

			return &csipv20221121.DescribeRiskDetailListResponse{Response: &csipv20221121.DescribeRiskDetailListResponseParams{
				TotalCount:          csipRiskDetailListInt64(101),
				AssetRiskDetailList: details,
				RequestId:           csipRiskDetailListStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &csipv20221121.DescribeRiskDetailListResponse{Response: &csipv20221121.DescribeRiskDetailListResponseParams{
				TotalCount: csipRiskDetailListInt64(101),
				AssetRiskDetailList: []*csipv20221121.RiskDetailItem{
					{RiskId: csipRiskDetailListUint64(100), RiskRuleId: csipRiskDetailListStr("tf-test-risk-rule-id-100")},
				},
				RequestId: csipRiskDetailListStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &csipv20221121.DescribeRiskDetailListResponse{}, nil
		}
	})

	service := svcsip.NewCsipService(client)
	describeRiskDetailListRequest := csipv20221121.NewDescribeRiskDetailListRequest()
	describeRiskDetailListRequest.RiskRuleId = csipRiskDetailListStr("tf-test-risk-rule-id")

	details, err := service.DescribeRiskDetailList(context.Background(), describeRiskDetailListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(details) != 101 {
		t.Fatalf("expected 101 risk details across pages, got %d", len(details))
	}
	if details[0].RiskId == nil || *details[0].RiskId != 0 {
		t.Errorf("unexpected first risk id: %v", details[0].RiskId)
	}
	if details[100].RiskId == nil || *details[100].RiskId != 100 {
		t.Errorf("unexpected last risk id: %v", details[100].RiskId)
	}
}
