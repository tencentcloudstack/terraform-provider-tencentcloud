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

func albSecurityPolicyCapabilitiesStr(s string) *string { return &s }

// albSecurityPolicyCapabilitiesSchema returns the framework data source schema
// used to build the raw config/state value.
func albSecurityPolicyCapabilitiesSchema(t *testing.T) schema.Schema {
	d := svallb.NewAlbSecurityPolicyCapabilitiesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// albSecurityPolicyCapabilitiesItemType builds the tftypes.Object type for a
// security_policy_capabilities element.
func albSecurityPolicyCapabilitiesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"ciphers":     tftypes.List{ElementType: tftypes.String},
			"tls_version": tftypes.String,
		},
	}
}

// albSecurityPolicyCapabilitiesRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func albSecurityPolicyCapabilitiesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                           tftypes.String,
			"security_policy_capabilities": tftypes.List{ElementType: albSecurityPolicyCapabilitiesItemType()},
		},
	}
}

// buildAlbSecurityPolicyCapabilitiesRawValue builds the raw config value; the
// data source has no query input so every attribute is unset (nil).
func buildAlbSecurityPolicyCapabilitiesRawValue() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                           tftypes.NewValue(tftypes.String, nil),
		"security_policy_capabilities": tftypes.NewValue(tftypes.List{ElementType: albSecurityPolicyCapabilitiesItemType()}, nil),
	}

	return tftypes.NewValue(albSecurityPolicyCapabilitiesRootType(), attrs)
}

// setAlbSecurityPolicyCapabilitiesClient injects a mock connectivity client
// into the data source instance via the Configure method.
func setAlbSecurityPolicyCapabilitiesClient(d *svallb.AlbSecurityPolicyCapabilitiesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newAlbSecurityPolicyCapabilitiesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newAlbSecurityPolicyCapabilitiesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestAlbSecurityPolicyCapabilities_MetadataAndSchema validates metadata and
// schema definition.
func TestAlbSecurityPolicyCapabilities_MetadataAndSchema(t *testing.T) {
	d := svallb.NewAlbSecurityPolicyCapabilitiesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_alb_security_policy_capabilities", metaResp.TypeName)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)

	capabilitiesAttr := attrs["security_policy_capabilities"].(schema.ListNestedAttribute)
	assert.True(t, capabilitiesAttr.Computed)
	assert.True(t, capabilitiesAttr.NestedObject.Attributes["ciphers"].(schema.ListAttribute).Computed)
	assert.True(t, capabilitiesAttr.NestedObject.Attributes["tls_version"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestAlbSecurityPolicyCapabilities_ReadBasic tests a successful read with one
// capability and asserts every leaf field is read back.
func TestAlbSecurityPolicyCapabilities_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilitiesWithContext", func(_ context.Context, request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return &albv20251030.DescribeSecurityPolicyCapabilitiesResponse{Response: &albv20251030.DescribeSecurityPolicyCapabilitiesResponseParams{
			SecurityPolicyCapabilities: []*albv20251030.SecurityPolicyCapability{
				{
					Ciphers:    []*string{albSecurityPolicyCapabilitiesStr("TLS_AES_128_GCM_SHA256"), albSecurityPolicyCapabilitiesStr("ECDHE-RSA-AES128-GCM-SHA256")},
					TLSVersion: albSecurityPolicyCapabilitiesStr("TLSv1.2"),
				},
			},
			RequestId: albSecurityPolicyCapabilitiesStr("fake-request-id"),
		}}, nil
	})

	ds := svallb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svallb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svallb.AlbSecurityPolicyCapabilitiesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.SecurityPolicyCapabilities.IsNull())

	var items []svallb.AlbSecurityPolicyCapabilityItemModel
	resp.Diagnostics.Append(result.SecurityPolicyCapabilities.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)
	assert.Equal(t, "TLSv1.2", items[0].TlsVersion.ValueString())

	var ciphers []string
	resp.Diagnostics.Append(items[0].Ciphers.ElementsAs(context.Background(), &ciphers, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"TLS_AES_128_GCM_SHA256", "ECDHE-RSA-AES128-GCM-SHA256"}, ciphers)
}

// TestAlbSecurityPolicyCapabilities_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestAlbSecurityPolicyCapabilities_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilitiesWithContext", func(_ context.Context, request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return &albv20251030.DescribeSecurityPolicyCapabilitiesResponse{Response: &albv20251030.DescribeSecurityPolicyCapabilitiesResponseParams{}}, nil
	})

	ds := svallb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svallb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svallb.AlbSecurityPolicyCapabilitiesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.SecurityPolicyCapabilities.IsNull())

	var items []svallb.AlbSecurityPolicyCapabilityItemModel
	resp.Diagnostics.Append(result.SecurityPolicyCapabilities.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestAlbSecurityPolicyCapabilities_ReadApiError covers an API-level failure:
// the error must surface through diagnostics.
func TestAlbSecurityPolicyCapabilities_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	patches.ApplyMethodFunc(albClient, "DescribeSecurityPolicyCapabilitiesWithContext", func(_ context.Context, request *albv20251030.DescribeSecurityPolicyCapabilitiesRequest) (*albv20251030.DescribeSecurityPolicyCapabilitiesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svallb.NewAlbSecurityPolicyCapabilitiesDataSource().(*svallb.AlbSecurityPolicyCapabilitiesDataSource)
	setAlbSecurityPolicyCapabilitiesClient(ds, client)

	sch := albSecurityPolicyCapabilitiesSchema(t)
	raw := buildAlbSecurityPolicyCapabilitiesRawValue()
	req := newAlbSecurityPolicyCapabilitiesReadRequest(sch, raw)
	resp := newAlbSecurityPolicyCapabilitiesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
