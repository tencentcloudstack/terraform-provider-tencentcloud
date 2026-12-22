package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneAttachedWorkspacesStr(s string) *string { return &s }

// tioneAttachedWorkspacesSchema returns the framework data source schema used
// to build the raw config/state value.
func tioneAttachedWorkspacesSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneAttachedWorkspacesRootType builds the tftypes Object type for the
// data source root, mirroring every schema attribute.
func tioneAttachedWorkspacesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"resource_group_id": tftypes.String,
			"ti_project_id":     tftypes.String,
		},
	}
}

// buildTioneAttachedWorkspacesRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTioneAttachedWorkspacesRawValue(resourceGroupId string, tiProjectId interface{}) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"resource_group_id": tftypes.NewValue(tftypes.String, resourceGroupId),
		"ti_project_id":     tftypes.NewValue(tftypes.String, tiProjectId),
	}

	return tftypes.NewValue(tioneAttachedWorkspacesRootType(), attrs)
}

// setTioneAttachedWorkspacesClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setTioneAttachedWorkspacesClient(d *svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneAttachedWorkspacesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneAttachedWorkspacesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneBillingResourceGroupAttachedWorkspaces_MetadataAndSchema validates
// metadata and schema definition.
func TestTioneBillingResourceGroupAttachedWorkspaces_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_billing_resource_group_attached_workspaces", metaResp.TypeName)

	sch := tioneAttachedWorkspacesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["resource_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadBasic tests a successful
// read and asserts the query inputs are passed through to the API request.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		if request.ResourceGroupId == nil || *request.ResourceGroupId != "tf-test-group" {
			t.Errorf("expected resource_group_id to be passed to the API request")
		}
		if request.TiProjectId == nil || *request.TiProjectId != "tf-test-project" {
			t.Errorf("expected ti_project_id to be passed to the API request")
		}

		return &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse{Response: &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponseParams{
			RequestId: tioneAttachedWorkspacesStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneAttachedWorkspacesClient(ds, client)

	sch := tioneAttachedWorkspacesSchema(t)
	raw := buildTioneAttachedWorkspacesRawValue("tf-test-group", "tf-test-project")
	req := newTioneAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupAttachedWorkspacesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadEmpty covers the unset
// optional query input and the API's empty response: a legitimate answer, not
// a failure. The API response currently carries no business field (only
// RequestId), so there is no output list to assert on.
// TODO(human): add a case for the attached workspace list output once the API
// exposes response fields.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		if request.TiProjectId != nil {
			t.Errorf("expected nil ti_project_id in the API request, got %v", *request.TiProjectId)
		}

		return &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse{Response: &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponseParams{}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneAttachedWorkspacesClient(ds, client)

	sch := tioneAttachedWorkspacesSchema(t)
	raw := buildTioneAttachedWorkspacesRawValue("tf-test-group", nil)
	req := newTioneAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupAttachedWorkspacesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadApiError covers an
// API-level failure: the error must surface through diagnostics instead of
// silently persisting empty state.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneAttachedWorkspacesClient(ds, client)

	sch := tioneAttachedWorkspacesSchema(t)
	raw := buildTioneAttachedWorkspacesRawValue("tf-test-group", nil)
	req := newTioneAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
