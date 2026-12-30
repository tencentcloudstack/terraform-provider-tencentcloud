package tco_test

import (
	"context"
	"fmt"
	"math/big"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	organization "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtco "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tco"
)

func organizationListTargetsForPolicyUint64(v uint64) *uint64 { return &v }

func organizationListTargetsForPolicyInt64(v int64) *int64 { return &v }

func organizationListTargetsForPolicyStr(s string) *string { return &s }

// organizationListTargetsForPolicySchema returns the framework data source
// schema used to build the raw config/state value.
func organizationListTargetsForPolicySchema(t *testing.T) schema.Schema {
	d := svtco.NewOrganizationListTargetsForPolicyDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// organizationListTargetsForPolicyRootType builds the tftypes.Object type for
// the data source root, mirroring every schema attribute.
func organizationListTargetsForPolicyRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":          tftypes.String,
			"policy_id":   tftypes.Number,
			"target_type": tftypes.String,
			"policy_type": tftypes.String,
			"keyword":     tftypes.String,
			"list":        tftypes.List{ElementType: organizationListTargetsForPolicyItemType()},
		},
	}
}

// organizationListTargetsForPolicyItemType builds the tftypes.Object type for
// a list element.
func organizationListTargetsForPolicyItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"uin":           tftypes.Number,
			"related_type":  tftypes.Number,
			"name":          tftypes.String,
			"add_time":      tftypes.String,
			"node_path":     tftypes.Set{ElementType: tftypes.String},
			"node_path_ids": tftypes.Set{ElementType: tftypes.Number},
		},
	}
}

// buildOrganizationListTargetsForPolicyRawValue builds the raw config value
// with the given query inputs; every other attribute is unset (nil).
func buildOrganizationListTargetsForPolicyRawValue(policyId int64, targetType, policyType, keyword *string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, nil),
		"policy_id":   tftypes.NewValue(tftypes.Number, big.NewFloat(float64(policyId))),
		"target_type": tftypes.NewValue(tftypes.String, nil),
		"policy_type": tftypes.NewValue(tftypes.String, nil),
		"keyword":     tftypes.NewValue(tftypes.String, nil),
		"list":        tftypes.NewValue(tftypes.List{ElementType: organizationListTargetsForPolicyItemType()}, nil),
	}
	if targetType != nil {
		attrs["target_type"] = tftypes.NewValue(tftypes.String, *targetType)
	}
	if policyType != nil {
		attrs["policy_type"] = tftypes.NewValue(tftypes.String, *policyType)
	}
	if keyword != nil {
		attrs["keyword"] = tftypes.NewValue(tftypes.String, *keyword)
	}

	return tftypes.NewValue(organizationListTargetsForPolicyRootType(), attrs)
}

// setOrganizationListTargetsForPolicyClient injects a mock connectivity client
// into the data source instance via the Configure method.
func setOrganizationListTargetsForPolicyClient(d *svtco.OrganizationListTargetsForPolicyDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newOrganizationListTargetsForPolicyReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newOrganizationListTargetsForPolicyReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestOrganizationListTargetsForPolicy_MetadataAndSchema validates metadata
// and schema definition.
func TestOrganizationListTargetsForPolicy_MetadataAndSchema(t *testing.T) {
	d := svtco.NewOrganizationListTargetsForPolicyDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_organization_list_targets_for_policy", metaResp.TypeName)

	sch := organizationListTargetsForPolicySchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["policy_id"].(schema.Int64Attribute).Required)
	assert.True(t, attrs["target_type"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["policy_type"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["keyword"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["list"].(schema.ListNestedAttribute).Computed)

	listAttrs := attrs["list"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, listAttrs["node_path"].(schema.SetAttribute).Computed)
	assert.True(t, listAttrs["node_path_ids"].(schema.SetAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
	assert.NotContains(t, attrs, "total_num")
}

// TestOrganizationListTargetsForPolicy_ReadBasic tests a successful read with
// one record and asserts every leaf field is read back.
func TestOrganizationListTargetsForPolicy_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organization.ListTargetsForPolicyRequest) (*organization.ListTargetsForPolicyResponse, error) {
		if request.PolicyId == nil || *request.PolicyId != 12345 {
			t.Errorf("expected policy_id to be passed to the API request, got %v", request.PolicyId)
		}
		if request.TargetType == nil || *request.TargetType != "User" {
			t.Errorf("expected target_type to be passed to the API request, got %v", request.TargetType)
		}
		if request.Rp == nil || *request.Rp != 200 {
			t.Errorf("expected page size 200, got %v", request.Rp)
		}
		if request.Page == nil || *request.Page != 1 {
			t.Errorf("expected page 1, got %v", request.Page)
		}

		return &organization.ListTargetsForPolicyResponse{Response: &organization.ListTargetsForPolicyResponseParams{
			TotalNum: organizationListTargetsForPolicyUint64(1),
			List: []*organization.ListTargetsForPolicyNode{
				{
					Uin:         organizationListTargetsForPolicyUint64(100000000001),
					RelatedType: organizationListTargetsForPolicyUint64(2),
					Name:        organizationListTargetsForPolicyStr("tf-test-member"),
					AddTime:     organizationListTargetsForPolicyStr("2024-01-01 00:00:00"),
					NodePath: []*string{
						organizationListTargetsForPolicyStr("root"),
						organizationListTargetsForPolicyStr("unit"),
					},
					NodePathIds: []*int64{
						organizationListTargetsForPolicyInt64(1),
						organizationListTargetsForPolicyInt64(2),
					},
				},
			},
			RequestId: organizationListTargetsForPolicyStr("fake-request-id"),
		}}, nil
	})

	ds := svtco.NewOrganizationListTargetsForPolicyDataSource().(*svtco.OrganizationListTargetsForPolicyDataSource)
	setOrganizationListTargetsForPolicyClient(ds, client)

	targetType := "User"
	sch := organizationListTargetsForPolicySchema(t)
	raw := buildOrganizationListTargetsForPolicyRawValue(12345, &targetType, nil, nil)
	req := newOrganizationListTargetsForPolicyReadRequest(sch, raw)
	resp := newOrganizationListTargetsForPolicyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtco.OrganizationListTargetsForPolicyDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.List.IsNull())

	var items []svtco.OrganizationListTargetsForPolicyItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.EqualValues(t, 100000000001, items[0].Uin.ValueInt64())
	assert.EqualValues(t, 2, items[0].RelatedType.ValueInt64())
	assert.Equal(t, "tf-test-member", items[0].Name.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].AddTime.ValueString())

	var nodePath []string
	resp.Diagnostics.Append(items[0].NodePath.ElementsAs(context.Background(), &nodePath, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.ElementsMatch(t, []string{"root", "unit"}, nodePath)

	var nodePathIds []int64
	resp.Diagnostics.Append(items[0].NodePathIds.ElementsAs(context.Background(), &nodePathIds, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.ElementsMatch(t, []int64{1, 2}, nodePathIds)
}

// TestOrganizationListTargetsForPolicy_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestOrganizationListTargetsForPolicy_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organization.ListTargetsForPolicyRequest) (*organization.ListTargetsForPolicyResponse, error) {
		return &organization.ListTargetsForPolicyResponse{Response: &organization.ListTargetsForPolicyResponseParams{}}, nil
	})

	ds := svtco.NewOrganizationListTargetsForPolicyDataSource().(*svtco.OrganizationListTargetsForPolicyDataSource)
	setOrganizationListTargetsForPolicyClient(ds, client)

	sch := organizationListTargetsForPolicySchema(t)
	raw := buildOrganizationListTargetsForPolicyRawValue(12345, nil, nil, nil)
	req := newOrganizationListTargetsForPolicyReadRequest(sch, raw)
	resp := newOrganizationListTargetsForPolicyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtco.OrganizationListTargetsForPolicyDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.List.IsNull())

	var items []svtco.OrganizationListTargetsForPolicyItemModel
	resp.Diagnostics.Append(result.List.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestOrganizationListTargetsForPolicy_ReadApiError covers an API-level
// failure: the error must surface through diagnostics instead of silently
// persisting empty state.
func TestOrganizationListTargetsForPolicy_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organization.ListTargetsForPolicyRequest) (*organization.ListTargetsForPolicyResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtco.NewOrganizationListTargetsForPolicyDataSource().(*svtco.OrganizationListTargetsForPolicyDataSource)
	setOrganizationListTargetsForPolicyClient(ds, client)

	sch := organizationListTargetsForPolicySchema(t)
	raw := buildOrganizationListTargetsForPolicyRawValue(12345, nil, nil, nil)
	req := newOrganizationListTargetsForPolicyReadRequest(sch, raw)
	resp := newOrganizationListTargetsForPolicyReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestOrganizationListTargetsForPolicyService_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size 200 and
// returns the complete set (TotalNum stays internal).
func TestOrganizationListTargetsForPolicyService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)

	callCount := 0
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organization.ListTargetsForPolicyRequest) (*organization.ListTargetsForPolicyResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 200.
		if request.Rp == nil || *request.Rp != 200 {
			t.Errorf("expected Rp 200 on call %d, got %v", callCount, request.Rp)
		}
		var page uint64 = 1
		if request.Page != nil {
			page = *request.Page
		}
		switch page {
		case 1:
			nodes := make([]*organization.ListTargetsForPolicyNode, 0, 200)
			for i := 0; i < 200; i++ {
				nodes = append(nodes, &organization.ListTargetsForPolicyNode{
					Uin:         organizationListTargetsForPolicyUint64(uint64(100000000000) + uint64(i)),
					RelatedType: organizationListTargetsForPolicyUint64(1),
					Name:        organizationListTargetsForPolicyStr(fmt.Sprintf("node-page1-%d", i)),
				})
			}

			return &organization.ListTargetsForPolicyResponse{Response: &organization.ListTargetsForPolicyResponseParams{
				TotalNum:  organizationListTargetsForPolicyUint64(201),
				List:      nodes,
				RequestId: organizationListTargetsForPolicyStr("fake-request-id"),
			}}, nil
		case 2:
			return &organization.ListTargetsForPolicyResponse{Response: &organization.ListTargetsForPolicyResponseParams{
				TotalNum: organizationListTargetsForPolicyUint64(201),
				List: []*organization.ListTargetsForPolicyNode{
					{
						Uin:         organizationListTargetsForPolicyUint64(100000000200),
						RelatedType: organizationListTargetsForPolicyUint64(2),
						Name:        organizationListTargetsForPolicyStr("user-page2-0"),
					},
				},
				RequestId: organizationListTargetsForPolicyStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &organization.ListTargetsForPolicyResponse{}, nil
		}
	})

	service := svtco.NewOrganizationService(client)
	listTargetsForPolicyRequest := organization.NewListTargetsForPolicyRequest()
	listTargetsForPolicyRequest.PolicyId = organizationListTargetsForPolicyUint64(12345)

	targets, err := service.ListTargetsForPolicy(context.Background(), listTargetsForPolicyRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(targets) != 201 {
		t.Fatalf("expected 201 targets across pages, got %d", len(targets))
	}
	if targets[0].Name == nil || *targets[0].Name != "node-page1-0" {
		t.Errorf("unexpected first target name: %v", targets[0].Name)
	}
	if targets[200].Name == nil || *targets[200].Name != "user-page2-0" {
		t.Errorf("unexpected last target name: %v", targets[200].Name)
	}
}

// TestOrganizationListTargetsForPolicyService_PageUpperBound verifies the
// service never issues a Page greater than the documented API maximum of 200.
func TestOrganizationListTargetsForPolicyService_PageUpperBound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)

	callCount := 0
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organization.ListTargetsForPolicyRequest) (*organization.ListTargetsForPolicyResponse, error) {
		callCount++
		if request.Page == nil || *request.Page > 200 {
			t.Errorf("page must never exceed 200, got %v", request.Page)
		}

		nodes := make([]*organization.ListTargetsForPolicyNode, 0, 200)
		for i := 0; i < 200; i++ {
			nodes = append(nodes, &organization.ListTargetsForPolicyNode{
				Uin:         organizationListTargetsForPolicyUint64(uint64(100000000000) + uint64(i)),
				RelatedType: organizationListTargetsForPolicyUint64(1),
				Name:        organizationListTargetsForPolicyStr("node"),
			})
		}

		return &organization.ListTargetsForPolicyResponse{Response: &organization.ListTargetsForPolicyResponseParams{
			TotalNum:  organizationListTargetsForPolicyUint64(1000000),
			List:      nodes,
			RequestId: organizationListTargetsForPolicyStr("fake-request-id"),
		}}, nil
	})

	service := svtco.NewOrganizationService(client)
	listTargetsForPolicyRequest := organization.NewListTargetsForPolicyRequest()
	listTargetsForPolicyRequest.PolicyId = organizationListTargetsForPolicyUint64(12345)

	_, err := service.ListTargetsForPolicy(context.Background(), listTargetsForPolicyRequest)
	if err == nil {
		t.Fatalf("expected an error when the result exceeds the paging limit, got nil")
	}
	if callCount != 200 {
		t.Errorf("expected exactly 200 API calls, got %d", callCount)
	}
}
