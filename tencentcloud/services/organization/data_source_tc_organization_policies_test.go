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

func organizationPoliciesStr(s string) *string    { return &s }
func organizationPoliciesUint64(v uint64) *uint64 { return &v }

func organizationPoliciesSchema(t *testing.T) schema.Schema {
	d := svorganization.NewOrganizationPoliciesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

func organizationPoliciesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"keyword":     tftypes.String,
			"policy_type": tftypes.String,
			"scope":       tftypes.String,
			"list":        tftypes.List{ElementType: organizationPoliciesItemType()},
		},
	}
}

func organizationPoliciesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"add_time":       tftypes.String,
			"attached_times": tftypes.Number,
			"description":    tftypes.String,
			"policy_name":    tftypes.String,
			"policy_id":      tftypes.Number,
			"update_time":    tftypes.String,
			"type":           tftypes.Number,
		},
	}
}

func buildOrganizationPoliciesRawValue(keyword string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"keyword":     tftypes.NewValue(tftypes.String, keyword),
		"policy_type": tftypes.NewValue(tftypes.String, nil),
		"scope":       tftypes.NewValue(tftypes.String, nil),
		"list":        tftypes.NewValue(tftypes.List{ElementType: organizationPoliciesItemType()}, nil),
	}

	return tftypes.NewValue(organizationPoliciesRootType(), attrs)
}

func setOrganizationPoliciesClient(d *svorganization.OrganizationPoliciesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newOrganizationPoliciesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newOrganizationPoliciesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestOrganizationPolicies_MetadataAndSchema validates metadata and schema definition.
func TestOrganizationPolicies_MetadataAndSchema(t *testing.T) {
	d := svorganization.NewOrganizationPoliciesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_organization_policies", metaResp.TypeName)

	sch := organizationPoliciesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["keyword"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["policy_type"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["scope"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["list"].(schema.ListNestedAttribute).Computed)

	assert.NotContains(t, attrs, "page")
	assert.NotContains(t, attrs, "rp")
	assert.NotContains(t, attrs, "total_num")
	assert.NotContains(t, attrs, "total_count")
}

// TestOrganizationPolicies_ReadBasic tests a successful read with one record
// and asserts every leaf field is read back.
func TestOrganizationPolicies_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPolicies", func(request *organizationv20210331.ListPoliciesRequest) (*organizationv20210331.ListPoliciesResponse, error) {
		if request.Keyword == nil || *request.Keyword != "tf-test" {
			t.Errorf("expected keyword to be passed to the API request")
		}
		if request.Page == nil || *request.Page != 1 {
			t.Errorf("expected Page 1 on the first call, got %v", request.Page)
		}
		if request.Rp == nil || *request.Rp != 200 {
			t.Errorf("expected Rp 200, got %v", request.Rp)
		}

		return &organizationv20210331.ListPoliciesResponse{Response: &organizationv20210331.ListPoliciesResponseParams{
			TotalNum: organizationPoliciesUint64(1),
			List: []*organizationv20210331.ListPolicyNode{
				{
					AddTime:       organizationPoliciesStr("2024-01-01 00:00:00"),
					AttachedTimes: organizationPoliciesUint64(2),
					Description:   organizationPoliciesStr("tf-test-description"),
					PolicyName:    organizationPoliciesStr("tf-test-policy"),
					PolicyId:      organizationPoliciesUint64(12345),
					UpdateTime:    organizationPoliciesStr("2024-01-02 00:00:00"),
					Type:          organizationPoliciesUint64(1),
				},
			},
			RequestId: organizationPoliciesStr("fake-request-id"),
		}}, nil
	})

	ds := svorganization.NewOrganizationPoliciesDataSource().(*svorganization.OrganizationPoliciesDataSource)
	setOrganizationPoliciesClient(ds, client)

	sch := organizationPoliciesSchema(t)
	raw := buildOrganizationPoliciesRawValue("tf-test")
	req := newOrganizationPoliciesReadRequest(sch, raw)
	resp := newOrganizationPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svorganization.OrganizationPoliciesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.List.IsNull())

	var items []svorganization.OrganizationPoliciesItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "2024-01-01 00:00:00", items[0].AddTime.ValueString())
	assert.Equal(t, int64(2), items[0].AttachedTimes.ValueInt64())
	assert.Equal(t, "tf-test-description", items[0].Description.ValueString())
	assert.Equal(t, "tf-test-policy", items[0].PolicyName.ValueString())
	assert.Equal(t, int64(12345), items[0].PolicyId.ValueInt64())
	assert.Equal(t, "2024-01-02 00:00:00", items[0].UpdateTime.ValueString())
	assert.Equal(t, int64(1), items[0].Type.ValueInt64())
}

// TestOrganizationPolicies_ReadEmpty covers an empty result: a legitimate
// answer, not a failure.
func TestOrganizationPolicies_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPolicies", func(request *organizationv20210331.ListPoliciesRequest) (*organizationv20210331.ListPoliciesResponse, error) {
		return &organizationv20210331.ListPoliciesResponse{Response: &organizationv20210331.ListPoliciesResponseParams{
			TotalNum: organizationPoliciesUint64(0),
		}}, nil
	})

	ds := svorganization.NewOrganizationPoliciesDataSource().(*svorganization.OrganizationPoliciesDataSource)
	setOrganizationPoliciesClient(ds, client)

	sch := organizationPoliciesSchema(t)
	raw := buildOrganizationPoliciesRawValue("tf-empty")
	req := newOrganizationPoliciesReadRequest(sch, raw)
	resp := newOrganizationPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svorganization.OrganizationPoliciesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.List.IsNull())

	var items []svorganization.OrganizationPoliciesItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestOrganizationPolicies_ReadApiError covers an API-level failure.
func TestOrganizationPolicies_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListPolicies", func(request *organizationv20210331.ListPoliciesRequest) (*organizationv20210331.ListPoliciesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svorganization.NewOrganizationPoliciesDataSource().(*svorganization.OrganizationPoliciesDataSource)
	setOrganizationPoliciesClient(ds, client)

	sch := organizationPoliciesSchema(t)
	raw := buildOrganizationPoliciesRawValue("tf-test")
	req := newOrganizationPoliciesReadRequest(sch, raw)
	resp := newOrganizationPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestOrganizationPoliciesService_ReadAllPages verifies that the service layer
// loops through every page and returns the complete set.
func TestOrganizationPoliciesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)

	callCount := 0
	patches.ApplyMethodFunc(organizationClient, "ListPolicies", func(request *organizationv20210331.ListPoliciesRequest) (*organizationv20210331.ListPoliciesResponse, error) {
		callCount++
		if request.Rp == nil || *request.Rp != 200 {
			t.Errorf("expected Rp 200 on call %d, got %v", callCount, request.Rp)
		}

		switch callCount {
		case 1:
			if request.Page == nil || *request.Page != 1 {
				t.Errorf("expected page 1 on first call, got %v", request.Page)
			}
			items := make([]*organizationv20210331.ListPolicyNode, 0, 200)
			for i := 0; i < 200; i++ {
				items = append(items, &organizationv20210331.ListPolicyNode{
					PolicyId:   organizationPoliciesUint64(uint64(i)),
					PolicyName: organizationPoliciesStr(fmt.Sprintf("policy-page1-%d", i)),
				})
			}

			return &organizationv20210331.ListPoliciesResponse{Response: &organizationv20210331.ListPoliciesResponseParams{
				TotalNum: organizationPoliciesUint64(201),
				List:     items,
			}}, nil
		case 2:
			if request.Page == nil || *request.Page != 2 {
				t.Errorf("expected page 2 on second call, got %v", request.Page)
			}

			return &organizationv20210331.ListPoliciesResponse{Response: &organizationv20210331.ListPoliciesResponseParams{
				TotalNum: organizationPoliciesUint64(201),
				List: []*organizationv20210331.ListPolicyNode{
					{PolicyId: organizationPoliciesUint64(200), PolicyName: organizationPoliciesStr("policy-page2-0")},
				},
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &organizationv20210331.ListPoliciesResponse{}, nil
		}
	})

	service := svorganization.NewOrganizationService(client)
	listPoliciesRequest := organizationv20210331.NewListPoliciesRequest()
	listPoliciesRequest.Keyword = organizationPoliciesStr("tf-test")

	policies, err := service.DescribeListPolicies(context.Background(), listPoliciesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(policies) != 201 {
		t.Fatalf("expected 201 policies across pages, got %d", len(policies))
	}
	if policies[0].PolicyId == nil || *policies[0].PolicyId != 0 {
		t.Errorf("unexpected first policy id: %v", policies[0].PolicyId)
	}
	if policies[200].PolicyId == nil || *policies[200].PolicyId != 200 {
		t.Errorf("unexpected last policy id: %v", policies[200].PolicyId)
	}
}
