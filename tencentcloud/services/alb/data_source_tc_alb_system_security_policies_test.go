package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albSystemSecurityPoliciesTestId     = "tls-12345678"
	albSystemSecurityPoliciesTestName   = "tf-example-policy"
	albSystemSecurityPoliciesTestTls    = "TLSv1.2"
	albSystemSecurityPoliciesTestCipher = "TLS_AES_128_GCM_SHA256"
	albSystemSecurityPoliciesTestStatus = "Active"
	albSystemSecurityPoliciesTestTime   = "2024-01-01 00:00:00"
	albSystemSecurityPoliciesTestTagK   = "createdBy"
	albSystemSecurityPoliciesTestTagV   = "terraform"
)

// albSystemSecurityPoliciesStr returns a pointer to the given string.
func albSystemSecurityPoliciesStr(v string) *string { return &v }

// albSystemSecurityPoliciesInt64 returns a pointer to the given int64.
func albSystemSecurityPoliciesInt64(v int64) *int64 { return &v }

// albSystemSecurityPoliciesSchema returns the framework data source schema used
// to build the raw config/state value.
func albSystemSecurityPoliciesSchema(t *testing.T) schema.Schema {
	d := svallb.NewAlbSystemSecurityPoliciesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albSystemSecurityPoliciesTagType builds the tftypes.Object type for a tags
// element.
func albSystemSecurityPoliciesTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// albSystemSecurityPoliciesItemType builds the tftypes.Object type for a
// security_policies element.
func albSystemSecurityPoliciesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"ciphers":              tftypes.List{ElementType: tftypes.String},
			"create_time":          tftypes.String,
			"security_policy_id":   tftypes.String,
			"security_policy_name": tftypes.String,
			"status":               tftypes.String,
			"tls_versions":         tftypes.List{ElementType: tftypes.String},
			"tags":                 tftypes.List{ElementType: albSystemSecurityPoliciesTagType()},
		},
	}
}

// albSystemSecurityPoliciesRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func albSystemSecurityPoliciesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"security_policies": tftypes.List{ElementType: albSystemSecurityPoliciesItemType()},
		},
	}
}

// buildAlbSystemSecurityPoliciesRawValue builds the raw config value; the data
// source takes no query input, so every attribute is unset.
func buildAlbSystemSecurityPoliciesRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"security_policies": tftypes.NewValue(tftypes.List{ElementType: albSystemSecurityPoliciesItemType()}, nil),
	}

	return tftypes.NewValue(albSystemSecurityPoliciesRootType(), attrs)
}

// setAlbSystemSecurityPoliciesClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setAlbSystemSecurityPoliciesClient(d *svallb.AlbSystemSecurityPoliciesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbSystemSecurityPoliciesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbSystemSecurityPoliciesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbSystemSecurityPolicies_MetadataAndSchema validates metadata and schema
// definition.
func TestAlbSystemSecurityPolicies_MetadataAndSchema(t *testing.T) {
	d := svallb.NewAlbSystemSecurityPoliciesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_system_security_policies", metaResp.TypeName)

	sch := albSystemSecurityPoliciesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	policiesAttr, ok := attrs["security_policies"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, policiesAttr.Computed)

	leaf := policiesAttr.NestedObject.Attributes
	assert.True(t, leaf["ciphers"].(schema.ListAttribute).Computed)
	assert.True(t, leaf["create_time"].(schema.StringAttribute).Computed)
	assert.True(t, leaf["security_policy_id"].(schema.StringAttribute).Computed)
	assert.True(t, leaf["security_policy_name"].(schema.StringAttribute).Computed)
	assert.True(t, leaf["status"].(schema.StringAttribute).Computed)
	assert.True(t, leaf["tls_versions"].(schema.ListAttribute).Computed)

	tagsAttr, ok := leaf["tags"].(schema.ListNestedAttribute)
	assert.True(t, ok)
	assert.True(t, tagsAttr.Computed)
	assert.True(t, tagsAttr.NestedObject.Attributes["tag_key"].(schema.StringAttribute).Computed)
	assert.True(t, tagsAttr.NestedObject.Attributes["tag_value"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbSystemSecurityPolicies_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestAlbSystemSecurityPolicies_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSystemSecurityPoliciesWithContext", func(ctx context.Context, request *albv20251030.DescribeSystemSecurityPoliciesRequest) (*albv20251030.DescribeSystemSecurityPoliciesResponse, error) {
		return &albv20251030.DescribeSystemSecurityPoliciesResponse{Response: &albv20251030.DescribeSystemSecurityPoliciesResponseParams{
			SecurityPolicies: []*albv20251030.SecurityPolicyInfo{
				{
					Ciphers:            []*string{albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestCipher)},
					CreateTime:         albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestTime),
					SecurityPolicyId:   albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestId),
					SecurityPolicyName: albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestName),
					Status:             albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestStatus),
					TLSVersions:        []*string{albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestTls)},
					Tags: []*albv20251030.TagInfo{
						{
							TagKey:   albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestTagK),
							TagValue: albSystemSecurityPoliciesStr(albSystemSecurityPoliciesTestTagV),
						},
					},
				},
			},
			TotalCount: albSystemSecurityPoliciesInt64(1),
			RequestId:  albSystemSecurityPoliciesStr("fake-request-id"),
		}}, nil
	})

	ds := svallb.NewAlbSystemSecurityPoliciesDataSource().(*svallb.AlbSystemSecurityPoliciesDataSource)
	setAlbSystemSecurityPoliciesClient(ds, client)

	sch := albSystemSecurityPoliciesSchema(t)
	raw := buildAlbSystemSecurityPoliciesRawValue()
	req := newAlbSystemSecurityPoliciesReadRequest(sch, raw)
	resp := newAlbSystemSecurityPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svallb.AlbSystemSecurityPoliciesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.SecurityPolicies.IsNull())

	var items []svallb.AlbSystemSecurityPoliciesItemModel
	resp.Diagnostics.Append(result.SecurityPolicies.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, albSystemSecurityPoliciesTestTime, items[0].CreateTime.ValueString())
	assert.Equal(t, albSystemSecurityPoliciesTestId, items[0].SecurityPolicyId.ValueString())
	assert.Equal(t, albSystemSecurityPoliciesTestName, items[0].SecurityPolicyName.ValueString())
	assert.Equal(t, albSystemSecurityPoliciesTestStatus, items[0].Status.ValueString())

	var ciphers []string
	resp.Diagnostics.Append(items[0].Ciphers.ElementsAs(context.Background(), &ciphers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{albSystemSecurityPoliciesTestCipher}, ciphers)

	var tlsVersions []string
	resp.Diagnostics.Append(items[0].TlsVersions.ElementsAs(context.Background(), &tlsVersions, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{albSystemSecurityPoliciesTestTls}, tlsVersions)

	var tags []svallb.AlbSystemSecurityPolicyTagModel
	resp.Diagnostics.Append(items[0].Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, albSystemSecurityPoliciesTestTagK, tags[0].TagKey.ValueString())
	assert.Equal(t, albSystemSecurityPoliciesTestTagV, tags[0].TagValue.ValueString())
}

// TestAlbSystemSecurityPolicies_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestAlbSystemSecurityPolicies_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSystemSecurityPoliciesWithContext", func(ctx context.Context, request *albv20251030.DescribeSystemSecurityPoliciesRequest) (*albv20251030.DescribeSystemSecurityPoliciesResponse, error) {
		return &albv20251030.DescribeSystemSecurityPoliciesResponse{Response: &albv20251030.DescribeSystemSecurityPoliciesResponseParams{}}, nil
	})

	ds := svallb.NewAlbSystemSecurityPoliciesDataSource().(*svallb.AlbSystemSecurityPoliciesDataSource)
	setAlbSystemSecurityPoliciesClient(ds, client)

	sch := albSystemSecurityPoliciesSchema(t)
	raw := buildAlbSystemSecurityPoliciesRawValue()
	req := newAlbSystemSecurityPoliciesReadRequest(sch, raw)
	resp := newAlbSystemSecurityPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svallb.AlbSystemSecurityPoliciesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.SecurityPolicies.IsNull())

	var items []svallb.AlbSystemSecurityPoliciesItemModel
	resp.Diagnostics.Append(result.SecurityPolicies.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbSystemSecurityPolicies_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestAlbSystemSecurityPolicies_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSystemSecurityPoliciesWithContext", func(ctx context.Context, request *albv20251030.DescribeSystemSecurityPoliciesRequest) (*albv20251030.DescribeSystemSecurityPoliciesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svallb.NewAlbSystemSecurityPoliciesDataSource().(*svallb.AlbSystemSecurityPoliciesDataSource)
	setAlbSystemSecurityPoliciesClient(ds, client)

	sch := albSystemSecurityPoliciesSchema(t)
	raw := buildAlbSystemSecurityPoliciesRawValue()
	req := newAlbSystemSecurityPoliciesReadRequest(sch, raw)
	resp := newAlbSystemSecurityPoliciesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
