package organization_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svorganization "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/organization"
)

func organizationListPoliciesForTargetStr(s string) *string { return &s }
func organizationListPoliciesForTargetUint64(v uint64) *uint64 {
	return &v
}

// organizationListPoliciesForTargetSchema returns the framework data source
// schema used to build the raw config/state value.
func organizationListPoliciesForTargetSchema(t *testing.T) schema.Schema {
	d := svorganization.NewOrganizationListPoliciesForTargetDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// organizationListPoliciesForTargetRootType builds the tftypes.Object type for
// the data source root, mirroring every schema attribute.
func organizationListPoliciesForTargetRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"target_id":   tftypes.Number,
			"policy_type": tftypes.String,
			"keyword":     tftypes.String,
			"list":        tftypes.List{ElementType: organizationListPoliciesForTargetItemType()},
		},
	}
}

// organizationListPoliciesForTargetItemType builds the tftypes.Object type for
// a list element.
func organizationListPoliciesForTargetItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"strategy_id":   tftypes.Number,
			"strategy_name": tftypes.String,
			"remark":        tftypes.String,
			"uin":           tftypes.Number,
			"type":          tftypes.Number,
			"add_time":      tftypes.String,
			"update_time":   tftypes.String,
			"name":          tftypes.String,
			"attach_time":   tftypes.String,
		},
	}
}

// buildOrganizationListPoliciesForTargetRawValue builds the raw config value
// with the given query inputs; every other attribute is unset (nil).
func buildOrganizationListPoliciesForTargetRawValue(targetId int64, policyType, keyword string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"target_id":   tftypes.NewValue(tftypes.Number, targetId),
		"policy_type": tftypes.NewValue(tftypes.String, policyType),
		"keyword":     tftypes.NewValue(tftypes.String, keyword),
		"list":        tftypes.NewValue(tftypes.List{ElementType: organizationListPoliciesForTargetItemType()}, nil),
	}

	return tftypes.NewValue(organizationListPoliciesForTargetRootType(), attrs)
}

// setOrganizationListPoliciesForTargetClient injects a mock connectivity client
// into the data source instance via the Configure method.
func setOrganizationListPoliciesForTargetClient(d *svorganization.OrganizationListPoliciesForTargetDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newOrganizationListPoliciesForTargetReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newOrganizationListPoliciesForTargetReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestOrganizationListPoliciesForTarget_MetadataAndSchema validates metadata
// and schema definition.
func TestOrganizationListPoliciesForTarget_MetadataAndSchema(t *testing.T) {
	d := svorganization.NewOrganizationListPoliciesForTargetDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_organization_list_policies_for_target", metaResp.TypeName)

	sch := organizationListPoliciesForTargetSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["target_id"].(schema.Int64Attribute).Required)
	assert.True(t, attrs["policy_type"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["keyword"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["list"].(schema.ListNestedAttribute).Computed)

	itemNested := attrs["list"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["strategy_id"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["strategy_name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["remark"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["uin"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["type"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["add_time"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["update_time"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["attach_time"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
	assert.NotContains(t, attrs, "rp")
	assert.NotContains(t, attrs, "page")
	assert.NotContains(t, attrs, "total_num")
}

// TestOrganizationListPoliciesForTarget_ReadBasic tests a successful read with
// query inputs and asserts every leaf field is read back.
func TestOrganizationListPoliciesForTarget_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		if request.TargetId == nil || *request.TargetId != 10083 {
			t.Errorf("expected target id 10083 to be passed to the API request")
		}
		if request.PolicyType == nil || *request.PolicyType != "SERVICE_CONTROL_POLICY" {
			t.Errorf("expected policy type to be passed to the API request")
		}
		if request.Keyword == nil || *request.Keyword != "tf-example" {
			t.Errorf("expected keyword to be passed to the API request")
		}

		return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
			TotalNum: organizationListPoliciesForTargetUint64(1),
			List: []*organizationv20210331.ListPoliciesForTarget{
				{
					StrategyId:   organizationListPoliciesForTargetUint64(10001),
					StrategyName: organizationListPoliciesForTargetStr("FullQcloudAccess"),
					Remark:       organizationListPoliciesForTargetStr("tf-example-remark"),
					Uin:          organizationListPoliciesForTargetUint64(15440611),
					Type:         organizationListPoliciesForTargetUint64(2),
					AddTime:      organizationListPoliciesForTargetStr("2022-08-07 20:20:09"),
					UpdateTime:   organizationListPoliciesForTargetStr("2022-08-07 20:20:09"),
					Name:         organizationListPoliciesForTargetStr("tf-example-dept"),
					AttachTime:   organizationListPoliciesForTargetStr("2022-08-08 14:49:59"),
				},
			},
			RequestId: organizationListPoliciesForTargetStr("fake-request-id"),
		}}, nil
	})

	ds := svorganization.NewOrganizationListPoliciesForTargetDataSource().(*svorganization.OrganizationListPoliciesForTargetDataSource)
	setOrganizationListPoliciesForTargetClient(ds, client)

	sch := organizationListPoliciesForTargetSchema(t)
	raw := buildOrganizationListPoliciesForTargetRawValue(10083, "SERVICE_CONTROL_POLICY", "tf-example")
	req := newOrganizationListPoliciesForTargetReadRequest(sch, raw)
	resp := newOrganizationListPoliciesForTargetReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svorganization.OrganizationListPoliciesForTargetDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, int64(10083), result.TargetId.ValueInt64())
	assert.Equal(t, "SERVICE_CONTROL_POLICY", result.PolicyType.ValueString())
	assert.Equal(t, "tf-example", result.Keyword.ValueString())

	assert.False(t, result.List.IsNull())

	var items []svorganization.OrganizationListPoliciesForTargetItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, int64(10001), items[0].StrategyId.ValueInt64())
	assert.Equal(t, "FullQcloudAccess", items[0].StrategyName.ValueString())
	assert.Equal(t, "tf-example-remark", items[0].Remark.ValueString())
	assert.Equal(t, int64(15440611), items[0].Uin.ValueInt64())
	assert.Equal(t, int64(2), items[0].Type.ValueInt64())
	assert.Equal(t, "2022-08-07 20:20:09", items[0].AddTime.ValueString())
	assert.Equal(t, "2022-08-07 20:20:09", items[0].UpdateTime.ValueString())
	assert.Equal(t, "tf-example-dept", items[0].Name.ValueString())
	assert.Equal(t, "2022-08-08 14:49:59", items[0].AttachTime.ValueString())
}

// TestOrganizationListPoliciesForTarget_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestOrganizationListPoliciesForTarget_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
			RequestId: organizationListPoliciesForTargetStr("fake-request-id"),
		}}, nil
	})

	ds := svorganization.NewOrganizationListPoliciesForTargetDataSource().(*svorganization.OrganizationListPoliciesForTargetDataSource)
	setOrganizationListPoliciesForTargetClient(ds, client)

	sch := organizationListPoliciesForTargetSchema(t)
	raw := buildOrganizationListPoliciesForTargetRawValue(10083, "TAG_POLICY", "")
	req := newOrganizationListPoliciesForTargetReadRequest(sch, raw)
	resp := newOrganizationListPoliciesForTargetReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svorganization.OrganizationListPoliciesForTargetDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.List.IsNull())

	var items []svorganization.OrganizationListPoliciesForTargetItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestOrganizationListPoliciesForTarget_ReadApiError covers an API-level
// failure: the error must surface through diagnostics instead of silently
// persisting empty state.
func TestOrganizationListPoliciesForTarget_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svorganization.NewOrganizationListPoliciesForTargetDataSource().(*svorganization.OrganizationListPoliciesForTargetDataSource)
	setOrganizationListPoliciesForTargetClient(ds, client)

	sch := organizationListPoliciesForTargetSchema(t)
	raw := buildOrganizationListPoliciesForTargetRawValue(10083, "SERVICE_CONTROL_POLICY", "tf-example")
	req := newOrganizationListPoliciesForTargetReadRequest(sch, raw)
	resp := newOrganizationListPoliciesForTargetReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestOrganizationListPoliciesForTargetService_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size and returns
// the complete set (the total count stays internal).
func TestOrganizationListPoliciesForTargetService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)

	callCount := 0
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		callCount++
		// The service must drive pagination itself with the maximum page size.
		if request.Rp == nil || *request.Rp != 200 {
			t.Errorf("expected Rp 200 on call %d, got %v", callCount, request.Rp)
		}
		var page uint64
		if request.Page != nil {
			page = *request.Page
		}
		switch callCount {
		case 1:
			if page != 1 {
				t.Errorf("expected page 1 on first call, got %d", page)
			}
			policies := make([]*organizationv20210331.ListPoliciesForTarget, 0, 200)
			for i := 0; i < 200; i++ {
				policies = append(policies, &organizationv20210331.ListPoliciesForTarget{
					StrategyId:   organizationListPoliciesForTargetUint64(uint64(10000 + i)),
					StrategyName: organizationListPoliciesForTargetStr(fmt.Sprintf("policy-page1-%d", i)),
				})
			}

			return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
				TotalNum:  organizationListPoliciesForTargetUint64(201),
				List:      policies,
				RequestId: organizationListPoliciesForTargetStr("fake-request-id"),
			}}, nil
		case 2:
			if page != 2 {
				t.Errorf("expected page 2 on second call, got %d", page)
			}

			return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
				TotalNum: organizationListPoliciesForTargetUint64(201),
				List: []*organizationv20210331.ListPoliciesForTarget{
					{
						StrategyId:   organizationListPoliciesForTargetUint64(10200),
						StrategyName: organizationListPoliciesForTargetStr("policy-page2-0"),
					},
				},
				RequestId: organizationListPoliciesForTargetStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &organizationv20210331.ListPoliciesForTargetResponse{}, nil
		}
	})

	service := svorganization.NewOrganizationService(client)
	listPoliciesForTargetRequest := organizationv20210331.NewListPoliciesForTargetRequest()
	listPoliciesForTargetRequest.TargetId = organizationListPoliciesForTargetUint64(10083)

	policies, err := service.DescribeListPoliciesForTarget(context.Background(), listPoliciesForTargetRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(policies) != 201 {
		t.Fatalf("expected 201 policies across pages, got %d", len(policies))
	}
	if policies[0].StrategyName == nil || *policies[0].StrategyName != "policy-page1-0" {
		t.Errorf("unexpected first policy name: %v", policies[0].StrategyName)
	}
	if policies[200].StrategyName == nil || *policies[200].StrategyName != "policy-page2-0" {
		t.Errorf("unexpected last policy name: %v", policies[200].StrategyName)
	}
}
