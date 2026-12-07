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

func csipOrganizationUserInfoStr(s string) *string    { return &s }
func csipOrganizationUserInfoInt64(v int64) *int64    { return &v }
func csipOrganizationUserInfoUint64(v uint64) *uint64 { return &v }
func csipOrganizationUserInfoBool(v bool) *bool       { return &v }

// csipOrganizationUserInfoSchema returns the framework data source schema used
// to build the raw config/state value.
func csipOrganizationUserInfoSchema(t *testing.T) schema.Schema {
	d := svcsip.NewCsipOrganizationUserInfoDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// csipOrganizationUserInfoFilterType builds the tftypes.Object for a filters
// element.
func csipOrganizationUserInfoFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":          tftypes.String,
			"values":        tftypes.List{ElementType: tftypes.String},
			"operator_type": tftypes.Number,
		},
	}
}

// csipOrganizationUserInfoItemType builds the tftypes.Object for a data
// element.
func csipOrganizationUserInfoItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"uin":             tftypes.String,
			"nick_name":       tftypes.String,
			"node_name":       tftypes.String,
			"asset_count":     tftypes.Number,
			"risk_count":      tftypes.Number,
			"attack_count":    tftypes.Number,
			"role":            tftypes.String,
			"member_id":       tftypes.String,
			"app_id":          tftypes.String,
			"join_type":       tftypes.String,
			"cfw_protect":     tftypes.String,
			"waf_protect":     tftypes.String,
			"cwp_protect":     tftypes.String,
			"enable":          tftypes.Number,
			"csip_protect":    tftypes.String,
			"quota_consumer":  tftypes.Number,
			"cloud_type":      tftypes.Number,
			"sync_frequency":  tftypes.Number,
			"is_expired":      tftypes.Bool,
			"permission_list": tftypes.List{ElementType: tftypes.String},
			"auth_type":       tftypes.Number,
			"tc_member_type":  tftypes.Number,
			"sub_user_count":  tftypes.Number,
			"join_type_info":  tftypes.String,
			"shared_modules":  tftypes.List{ElementType: tftypes.String},
			"security_score":  tftypes.Number,
		},
	}
}

// csipOrganizationUserInfoEnumType builds the tftypes.Object for a
// join_type_lst / cloud_type_lst element.
func csipOrganizationUserInfoEnumType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"text":  tftypes.String,
			"value": tftypes.String,
		},
	}
}

// csipOrganizationUserInfoRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func csipOrganizationUserInfoRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"member_id":         tftypes.List{ElementType: tftypes.String},
			"not_support_cloud": tftypes.Bool,
			"order":             tftypes.String,
			"by":                tftypes.String,
			"filters":           tftypes.List{ElementType: csipOrganizationUserInfoFilterType()},
			"start_time":        tftypes.String,
			"end_time":          tftypes.String,
			"data":              tftypes.List{ElementType: csipOrganizationUserInfoItemType()},
			"join_type_lst":     tftypes.List{ElementType: csipOrganizationUserInfoEnumType()},
			"cloud_type_lst":    tftypes.List{ElementType: csipOrganizationUserInfoEnumType()},
		},
	}
}

// buildCsipOrganizationUserInfoRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildCsipOrganizationUserInfoRawValue(memberIds []string, withFilter bool) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"member_id":         tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"not_support_cloud": tftypes.NewValue(tftypes.Bool, nil),
		"order":             tftypes.NewValue(tftypes.String, nil),
		"by":                tftypes.NewValue(tftypes.String, nil),
		"filters":           tftypes.NewValue(tftypes.List{ElementType: csipOrganizationUserInfoFilterType()}, nil),
		"start_time":        tftypes.NewValue(tftypes.String, nil),
		"end_time":          tftypes.NewValue(tftypes.String, nil),
		"data":              tftypes.NewValue(tftypes.List{ElementType: csipOrganizationUserInfoItemType()}, nil),
		"join_type_lst":     tftypes.NewValue(tftypes.List{ElementType: csipOrganizationUserInfoEnumType()}, nil),
		"cloud_type_lst":    tftypes.NewValue(tftypes.List{ElementType: csipOrganizationUserInfoEnumType()}, nil),
	}

	if len(memberIds) > 0 {
		memberIdVals := make([]tftypes.Value, 0, len(memberIds))
		for _, id := range memberIds {
			memberIdVals = append(memberIdVals, tftypes.NewValue(tftypes.String, id))
		}
		attrs["member_id"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, memberIdVals)
	}

	if withFilter {
		attrs["not_support_cloud"] = tftypes.NewValue(tftypes.Bool, true)
		attrs["order"] = tftypes.NewValue(tftypes.String, "desc")
		attrs["by"] = tftypes.NewValue(tftypes.String, "insert_time")
		attrs["start_time"] = tftypes.NewValue(tftypes.String, "2022-05-23 16:42:22")
		attrs["end_time"] = tftypes.NewValue(tftypes.String, "2024-05-23 16:42:22")
		filter := tftypes.NewValue(csipOrganizationUserInfoFilterType(), map[string]tftypes.Value{
			"name":          tftypes.NewValue(tftypes.String, "Appid"),
			"values":        tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "1300448058")}),
			"operator_type": tftypes.NewValue(tftypes.Number, int64(7)),
		})
		attrs["filters"] = tftypes.NewValue(tftypes.List{ElementType: csipOrganizationUserInfoFilterType()}, []tftypes.Value{filter})
	}

	return tftypes.NewValue(csipOrganizationUserInfoRootType(), attrs)
}

// setCsipOrganizationUserInfoClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setCsipOrganizationUserInfoClient(d *svcsip.CsipOrganizationUserInfoDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCsipOrganizationUserInfoReadRequest builds a ReadRequest with the given
// config value and schema.
func newCsipOrganizationUserInfoReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCsipOrganizationUserInfoReadResponse builds a ReadResponse whose State
// carries the schema, so resp.State.Set can reflect the model into a raw
// value.
func newCsipOrganizationUserInfoReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCsipOrganizationUserInfo_MetadataAndSchema validates metadata and
// schema definition.
func TestCsipOrganizationUserInfo_MetadataAndSchema(t *testing.T) {
	d := svcsip.NewCsipOrganizationUserInfoDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_organization_user_info", metaResp.TypeName)

	sch := csipOrganizationUserInfoSchema(t)
	attrs := sch.Attributes

	// Query inputs.
	assert.True(t, attrs["member_id"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["not_support_cloud"].(schema.BoolAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["by"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["start_time"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["end_time"].(schema.StringAttribute).Optional)

	// Query outputs.
	assert.True(t, attrs["data"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["join_type_lst"].(schema.ListNestedAttribute).Computed)
	assert.True(t, attrs["cloud_type_lst"].(schema.ListNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCsipOrganizationUserInfo_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestCsipOrganizationUserInfo_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationUserInfo", func(request *csipv20221121.DescribeOrganizationUserInfoRequest) (*csipv20221121.DescribeOrganizationUserInfoResponse, error) {
		if len(request.MemberId) != 1 || *request.MemberId[0] != "mem-6wfo0fzks3" {
			t.Errorf("expected member_id to be passed to the API request, got %v", request.MemberId)
		}
		if request.NotSupportCloud == nil || !*request.NotSupportCloud {
			t.Errorf("expected not_support_cloud to be true, got %v", request.NotSupportCloud)
		}
		if request.Filter == nil {
			t.Fatalf("expected filter to be set on the API request")
		}
		if request.Filter.Order == nil || *request.Filter.Order != "desc" {
			t.Errorf("expected order desc, got %v", request.Filter.Order)
		}
		if request.Filter.By == nil || *request.Filter.By != "insert_time" {
			t.Errorf("expected by insert_time, got %v", request.Filter.By)
		}
		if request.Filter.StartTime == nil || *request.Filter.StartTime != "2022-05-23 16:42:22" {
			t.Errorf("expected start_time to be passed, got %v", request.Filter.StartTime)
		}
		if request.Filter.EndTime == nil || *request.Filter.EndTime != "2024-05-23 16:42:22" {
			t.Errorf("expected end_time to be passed, got %v", request.Filter.EndTime)
		}
		if len(request.Filter.Filters) != 1 {
			t.Fatalf("expected one filter item, got %d", len(request.Filter.Filters))
		}
		if *request.Filter.Filters[0].Name != "Appid" {
			t.Errorf("expected filter name Appid, got %v", request.Filter.Filters[0].Name)
		}
		if len(request.Filter.Filters[0].Values) != 1 || *request.Filter.Filters[0].Values[0] != "1300448058" {
			t.Errorf("expected filter values [1300448058], got %v", request.Filter.Filters[0].Values)
		}
		if request.Filter.Filters[0].OperatorType == nil || *request.Filter.Filters[0].OperatorType != 7 {
			t.Errorf("expected operator_type 7, got %v", request.Filter.Filters[0].OperatorType)
		}

		return &csipv20221121.DescribeOrganizationUserInfoResponse{Response: &csipv20221121.DescribeOrganizationUserInfoResponseParams{
			TotalCount: csipOrganizationUserInfoUint64(1),
			Data: []*csipv20221121.OrganizationUserInfo{
				{
					Uin:            csipOrganizationUserInfoStr("100014592178"),
					NickName:       csipOrganizationUserInfoStr("tf-example-user"),
					NodeName:       csipOrganizationUserInfoStr("Root"),
					AssetCount:     csipOrganizationUserInfoInt64(1235),
					RiskCount:      csipOrganizationUserInfoInt64(1599),
					AttackCount:    csipOrganizationUserInfoInt64(1839),
					Role:           csipOrganizationUserInfoStr("admin"),
					MemberId:       csipOrganizationUserInfoStr("mem-68b8087a65268000"),
					AppId:          csipOrganizationUserInfoStr("1302396000"),
					JoinType:       csipOrganizationUserInfoStr("create"),
					CFWProtect:     csipOrganizationUserInfoStr("Ultimate"),
					WAFProtect:     csipOrganizationUserInfoStr("Advanced"),
					CWPProtect:     csipOrganizationUserInfoStr("Ultimate"),
					Enable:         csipOrganizationUserInfoInt64(1),
					CSIPProtect:    csipOrganizationUserInfoStr("Ultimate"),
					QuotaConsumer:  csipOrganizationUserInfoInt64(1),
					CloudType:      csipOrganizationUserInfoInt64(0),
					SyncFrequency:  csipOrganizationUserInfoInt64(0),
					IsExpired:      csipOrganizationUserInfoBool(false),
					PermissionList: []*string{csipOrganizationUserInfoStr("readhost")},
					AuthType:       csipOrganizationUserInfoInt64(1),
					TcMemberType:   csipOrganizationUserInfoInt64(0),
					SubUserCount:   csipOrganizationUserInfoInt64(11),
					JoinTypeInfo:   csipOrganizationUserInfoStr("sub account"),
					SharedModules:  []*string{csipOrganizationUserInfoStr("AKSK")},
					SecurityScore:  csipOrganizationUserInfoInt64(99),
				},
			},
			JoinTypeLst: []*csipv20221121.FilterDataObject{
				{
					Text:  csipOrganizationUserInfoStr("集团账号"),
					Value: csipOrganizationUserInfoStr("0"),
				},
			},
			CloudTypeLst: []*csipv20221121.FilterDataObject{
				{
					Text:  csipOrganizationUserInfoStr("腾讯云"),
					Value: csipOrganizationUserInfoStr("0"),
				},
			},
			RequestId: csipOrganizationUserInfoStr("fake-request-id"),
		}}, nil
	})

	ds := svcsip.NewCsipOrganizationUserInfoDataSource().(*svcsip.CsipOrganizationUserInfoDataSource)
	setCsipOrganizationUserInfoClient(ds, client)

	sch := csipOrganizationUserInfoSchema(t)
	raw := buildCsipOrganizationUserInfoRawValue([]string{"mem-6wfo0fzks3"}, true)
	req := newCsipOrganizationUserInfoReadRequest(sch, raw)
	resp := newCsipOrganizationUserInfoReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipOrganizationUserInfoDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Data.IsNull())

	var items []svcsip.CsipOrganizationUserInfoItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "100014592178", item.Uin.ValueString())
	assert.Equal(t, "tf-example-user", item.NickName.ValueString())
	assert.Equal(t, "Root", item.NodeName.ValueString())
	assert.EqualValues(t, 1235, item.AssetCount.ValueInt64())
	assert.EqualValues(t, 1599, item.RiskCount.ValueInt64())
	assert.EqualValues(t, 1839, item.AttackCount.ValueInt64())
	assert.Equal(t, "admin", item.Role.ValueString())
	assert.Equal(t, "mem-68b8087a65268000", item.MemberId.ValueString())
	assert.Equal(t, "1302396000", item.AppId.ValueString())
	assert.Equal(t, "create", item.JoinType.ValueString())
	assert.Equal(t, "Ultimate", item.CfwProtect.ValueString())
	assert.Equal(t, "Advanced", item.WafProtect.ValueString())
	assert.Equal(t, "Ultimate", item.CwpProtect.ValueString())
	assert.EqualValues(t, 1, item.Enable.ValueInt64())
	assert.Equal(t, "Ultimate", item.CsipProtect.ValueString())
	assert.EqualValues(t, 1, item.QuotaConsumer.ValueInt64())
	assert.EqualValues(t, 0, item.CloudType.ValueInt64())
	assert.EqualValues(t, 0, item.SyncFrequency.ValueInt64())
	assert.False(t, item.IsExpired.ValueBool())

	var permissionList []types.String
	resp.Diagnostics.Append(item.PermissionList.ElementsAs(context.Background(), &permissionList, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, permissionList, 1)
	assert.Equal(t, "readhost", permissionList[0].ValueString())

	assert.EqualValues(t, 1, item.AuthType.ValueInt64())
	assert.EqualValues(t, 0, item.TcMemberType.ValueInt64())
	assert.EqualValues(t, 11, item.SubUserCount.ValueInt64())
	assert.Equal(t, "sub account", item.JoinTypeInfo.ValueString())

	var sharedModules []types.String
	resp.Diagnostics.Append(item.SharedModules.ElementsAs(context.Background(), &sharedModules, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, sharedModules, 1)
	assert.Equal(t, "AKSK", sharedModules[0].ValueString())

	assert.EqualValues(t, 99, item.SecurityScore.ValueInt64())

	// Enum lists.
	assert.False(t, result.JoinTypeLst.IsNull())
	var joinTypeItems []svcsip.CsipOrganizationUserInfoEnumItemModel
	resp.Diagnostics.Append(result.JoinTypeLst.ElementsAs(context.Background(), &joinTypeItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, joinTypeItems, 1)
	assert.Equal(t, "集团账号", joinTypeItems[0].Text.ValueString())
	assert.Equal(t, "0", joinTypeItems[0].Value.ValueString())

	assert.False(t, result.CloudTypeLst.IsNull())
	var cloudTypeItems []svcsip.CsipOrganizationUserInfoEnumItemModel
	resp.Diagnostics.Append(result.CloudTypeLst.ElementsAs(context.Background(), &cloudTypeItems, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, cloudTypeItems, 1)
	assert.Equal(t, "腾讯云", cloudTypeItems[0].Text.ValueString())
	assert.Equal(t, "0", cloudTypeItems[0].Value.ValueString())
}

// TestCsipOrganizationUserInfo_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestCsipOrganizationUserInfo_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationUserInfo", func(request *csipv20221121.DescribeOrganizationUserInfoRequest) (*csipv20221121.DescribeOrganizationUserInfoResponse, error) {
		return &csipv20221121.DescribeOrganizationUserInfoResponse{Response: &csipv20221121.DescribeOrganizationUserInfoResponseParams{}}, nil
	})

	ds := svcsip.NewCsipOrganizationUserInfoDataSource().(*svcsip.CsipOrganizationUserInfoDataSource)
	setCsipOrganizationUserInfoClient(ds, client)

	sch := csipOrganizationUserInfoSchema(t)
	raw := buildCsipOrganizationUserInfoRawValue(nil, false)
	req := newCsipOrganizationUserInfoReadRequest(sch, raw)
	resp := newCsipOrganizationUserInfoReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcsip.CsipOrganizationUserInfoDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Data.IsNull())
	var items []svcsip.CsipOrganizationUserInfoItemModel
	resp.Diagnostics.Append(result.Data.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)

	assert.False(t, result.JoinTypeLst.IsNull())
	assert.False(t, result.CloudTypeLst.IsNull())
}

// TestCsipOrganizationUserInfo_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting
// empty state.
func TestCsipOrganizationUserInfo_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationUserInfo", func(request *csipv20221121.DescribeOrganizationUserInfoRequest) (*csipv20221121.DescribeOrganizationUserInfoResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcsip.NewCsipOrganizationUserInfoDataSource().(*svcsip.CsipOrganizationUserInfoDataSource)
	setCsipOrganizationUserInfoClient(ds, client)

	sch := csipOrganizationUserInfoSchema(t)
	raw := buildCsipOrganizationUserInfoRawValue(nil, false)
	req := newCsipOrganizationUserInfoReadRequest(sch, raw)
	resp := newCsipOrganizationUserInfoReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestCsipOrganizationUserInfoService_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal and the enum lists are
// collected only once).
func TestCsipOrganizationUserInfoService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	callCount := 0
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationUserInfo", func(request *csipv20221121.DescribeOrganizationUserInfoRequest) (*csipv20221121.DescribeOrganizationUserInfoResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 100.
		if request.Filter == nil || request.Filter.Limit == nil || *request.Filter.Limit != 100 {
			t.Errorf("expected Filter.Limit 100 on call %d, got %v", callCount, request.Filter)
		}
		var offset int64
		if request.Filter != nil && request.Filter.Offset != nil {
			offset = *request.Filter.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			users := make([]*csipv20221121.OrganizationUserInfo, 0, 100)
			for i := 0; i < 100; i++ {
				users = append(users, &csipv20221121.OrganizationUserInfo{
					Uin: csipOrganizationUserInfoStr(fmt.Sprintf("1000145921%02d", i)),
				})
			}

			return &csipv20221121.DescribeOrganizationUserInfoResponse{Response: &csipv20221121.DescribeOrganizationUserInfoResponseParams{
				TotalCount: csipOrganizationUserInfoUint64(101),
				Data:       users,
				JoinTypeLst: []*csipv20221121.FilterDataObject{
					{Text: csipOrganizationUserInfoStr("集团账号"), Value: csipOrganizationUserInfoStr("0")},
				},
				CloudTypeLst: []*csipv20221121.FilterDataObject{
					{Text: csipOrganizationUserInfoStr("腾讯云"), Value: csipOrganizationUserInfoStr("0")},
				},
				RequestId: csipOrganizationUserInfoStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &csipv20221121.DescribeOrganizationUserInfoResponse{Response: &csipv20221121.DescribeOrganizationUserInfoResponseParams{
				TotalCount: csipOrganizationUserInfoUint64(101),
				Data: []*csipv20221121.OrganizationUserInfo{
					{Uin: csipOrganizationUserInfoStr("100014592199")},
				},
				// The enums repeat on every page; they must be collected once.
				JoinTypeLst: []*csipv20221121.FilterDataObject{
					{Text: csipOrganizationUserInfoStr("集团账号"), Value: csipOrganizationUserInfoStr("0")},
				},
				CloudTypeLst: []*csipv20221121.FilterDataObject{
					{Text: csipOrganizationUserInfoStr("腾讯云"), Value: csipOrganizationUserInfoStr("0")},
				},
				RequestId: csipOrganizationUserInfoStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &csipv20221121.DescribeOrganizationUserInfoResponse{}, nil
		}
	})

	service := svcsip.NewCsipService(client)
	describeOrganizationUserInfoRequest := csipv20221121.NewDescribeOrganizationUserInfoRequest()
	describeOrganizationUserInfoRequest.MemberId = []*string{csipOrganizationUserInfoStr("mem-6wfo0fzks3")}

	dataList, joinTypeList, cloudTypeList, err := service.DescribeOrganizationUserInfo(context.Background(), describeOrganizationUserInfoRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(dataList) != 101 {
		t.Fatalf("expected 101 users across pages, got %d", len(dataList))
	}
	if dataList[0].Uin == nil || *dataList[0].Uin != "100014592100" {
		t.Errorf("unexpected first user uin: %v", dataList[0].Uin)
	}
	if dataList[100].Uin == nil || *dataList[100].Uin != "100014592199" {
		t.Errorf("unexpected last user uin: %v", dataList[100].Uin)
	}
	if len(joinTypeList) != 1 {
		t.Errorf("expected 1 join type enum entry, got %d", len(joinTypeList))
	}
	if len(cloudTypeList) != 1 {
		t.Errorf("expected 1 cloud type enum entry, got %d", len(cloudTypeList))
	}
}
