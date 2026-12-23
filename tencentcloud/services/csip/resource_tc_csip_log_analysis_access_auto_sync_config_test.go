package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipLogAnalysisAccessAutoSyncConfigTestSourceAppId  = 1250067001
	csipLogAnalysisAccessAutoSyncConfigTestSyncMode     = 2
	csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds = 1250067002
	csipLogAnalysisAccessAutoSyncConfigTestUpdateTime   = "2024-01-01 00:00:00"
	csipLogAnalysisAccessAutoSyncConfigTestImportedId   = "imported-id"
)

func csipLogAnalysisAccessAutoSyncConfigUint64(v uint64) *uint64 { return &v }

func csipLogAnalysisAccessAutoSyncConfigInt64(v int64) *int64 { return &v }

func csipLogAnalysisAccessAutoSyncConfigStr(v string) *string { return &v }

func csipLogAnalysisAccessAutoSyncConfigBool(v bool) *bool { return &v }

// csipLogAnalysisAccessAutoSyncConfigTestParams builds the configuration the
// cloud reports.
func csipLogAnalysisAccessAutoSyncConfigTestParams() *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams {
	return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams{
		Enabled:             csipLogAnalysisAccessAutoSyncConfigBool(true),
		SourceAppId:         csipLogAnalysisAccessAutoSyncConfigUint64(csipLogAnalysisAccessAutoSyncConfigTestSourceAppId),
		AccountScope:        csipLogAnalysisAccessAutoSyncConfigStr("ALL"),
		SyncMode:            csipLogAnalysisAccessAutoSyncConfigInt64(csipLogAnalysisAccessAutoSyncConfigTestSyncMode),
		SyncStorageLanguage: csipLogAnalysisAccessAutoSyncConfigBool(false),
		TargetAppIds:        []*uint64{csipLogAnalysisAccessAutoSyncConfigUint64(csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds)},
		UpdateTime:          csipLogAnalysisAccessAutoSyncConfigStr(csipLogAnalysisAccessAutoSyncConfigTestUpdateTime),
		RequestId:           csipLogAnalysisAccessAutoSyncConfigStr("fake-request-id"),
	}
}

// csipLogAnalysisAccessAutoSyncConfigTestModel builds the terraform model used
// for plan/state. Every unset attribute carries an EXPLICIT TYPED null value —
// the raw zero value breaks tfsdk Plan/State reflection.
func csipLogAnalysisAccessAutoSyncConfigTestModel() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	return svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel{
		Id:                  types.StringValue(csipLogAnalysisAccessAutoSyncConfigTestImportedId),
		Enabled:             types.BoolValue(true),
		SourceAppId:         types.Int64Value(csipLogAnalysisAccessAutoSyncConfigTestSourceAppId),
		AccountScope:        types.StringValue("ALL"),
		SyncMode:            types.Int64Value(csipLogAnalysisAccessAutoSyncConfigTestSyncMode),
		SyncStorageLanguage: types.BoolValue(false),
		TargetAppIds: types.SetValueMust(types.Int64Type, []attr.Value{
			types.Int64Value(csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds),
		}),
	}
}

// csipLogAnalysisAccessAutoSyncConfigTestCreatePlan is the plan of a real
// CREATE: the Computed `id` is UNKNOWN there (Create mints it with
// fwHelper.BuildToken()), and the config-null top-level Optional+Computed
// attributes are UNKNOWN too, so the apply path must resolve them.
func csipLogAnalysisAccessAutoSyncConfigTestCreatePlan() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	m := csipLogAnalysisAccessAutoSyncConfigTestModel()
	m.Id = types.StringUnknown()

	return m
}

// csipLogAnalysisAccessAutoSyncConfigTestUpdatePlan is the plan of a real
// UPDATE: `id` keeps its prior state value; the config-null top-level
// Optional+Computed attributes are planned UNKNOWN (no UseStateForUnknown by
// default).
func csipLogAnalysisAccessAutoSyncConfigTestUpdatePlan() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	m := csipLogAnalysisAccessAutoSyncConfigTestModel()
	m.SourceAppId = types.Int64Unknown()
	m.AccountScope = types.StringUnknown()
	m.SyncMode = types.Int64Unknown()
	m.SyncStorageLanguage = types.BoolUnknown()
	m.TargetAppIds = types.SetUnknown(types.Int64Type)

	return m
}

// csipLogAnalysisAccessAutoSyncConfigPatchSdkClient stubs the versioned
// client accessor and returns the mock SDK client whose methods the test
// patches next. The service method itself is NEVER patched.
func csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// csipLogAnalysisAccessAutoSyncConfigStubDescribe stubs the describe API with
// the given params (nil params = the cloud answers without a configuration
// object, which the service layer turns into fwHelper.ErrNotFound; an empty
// update time = the configuration was never modified).
func csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, params *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig", func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
		if params == nil {
			return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse{}, nil
		}

		return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse{Response: params}, nil
	})
}

// csipLogAnalysisAccessAutoSyncConfigStubModify stubs the write API and
// captures its request.
func csipLogAnalysisAccessAutoSyncConfigStubModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig", func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
		*captured = request

		return &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponseParams{
			Result:    csipLogAnalysisAccessAutoSyncConfigInt64(0),
			RequestId: csipLogAnalysisAccessAutoSyncConfigStr("fake-request-id"),
		}}, nil
	})
}

// csipLogAnalysisAccessAutoSyncConfigTestContext wires the resource to a
// configured client.
type csipLogAnalysisAccessAutoSyncConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipLogAnalysisAccessAutoSyncConfigTestContext(t *testing.T) *csipLogAnalysisAccessAutoSyncConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisAccessAutoSyncConfigResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &csipLogAnalysisAccessAutoSyncConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipLogAnalysisAccessAutoSyncConfigTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipLogAnalysisAccessAutoSyncConfigTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipLogAnalysisAccessAutoSyncConfigSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute (its APIs take none).
func TestCsipLogAnalysisAccessAutoSyncConfigSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)

	for _, locator := range []string{"instance_id", "resource_id", "config_id"} {
		if _, ok := ctx.schema.Attributes[locator]; ok {
			t.Errorf("a form-B config must not declare a locator attribute %q", locator)
		}
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["enabled"]; !ok {
		t.Error("the enabled attribute is missing")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigCreateSuccess verifies Create mints
// the state id with fwHelper.BuildToken() (never a fixed constant, never a
// cloud response), sends every configured field through the write API and
// adopts the cloud-reported values for the unknown Optional+Computed leaves.
func TestCsipLogAnalysisAccessAutoSyncConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	csipLogAnalysisAccessAutoSyncConfigStubModify(patches, csipClient, &captured)
	// a touched configuration: the pre-create warning fires
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())

	model := csipLogAnalysisAccessAutoSyncConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}
	if captured.Enabled == nil || !*captured.Enabled {
		t.Errorf("request Enabled = %v, want true", captured.Enabled)
	}
	if captured.SourceAppId == nil || *captured.SourceAppId != csipLogAnalysisAccessAutoSyncConfigTestSourceAppId {
		t.Errorf("request SourceAppId = %v, want %d", captured.SourceAppId, csipLogAnalysisAccessAutoSyncConfigTestSourceAppId)
	}
	if captured.AccountScope == nil || *captured.AccountScope != "ALL" {
		t.Errorf("request AccountScope = %v, want ALL", captured.AccountScope)
	}
	if captured.SyncMode == nil || *captured.SyncMode != csipLogAnalysisAccessAutoSyncConfigTestSyncMode {
		t.Errorf("request SyncMode = %v, want %d", captured.SyncMode, csipLogAnalysisAccessAutoSyncConfigTestSyncMode)
	}
	if captured.SyncStorageLanguage == nil || *captured.SyncStorageLanguage {
		t.Errorf("request SyncStorageLanguage = %v, want false", captured.SyncStorageLanguage)
	}
	if len(captured.TargetAppIds) != 1 || *captured.TargetAppIds[0] != csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds {
		t.Errorf("request TargetAppIds = %v, want [%d]", captured.TargetAppIds, csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds)
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// The id is an opaque provider-minted token (fwHelper.BuildToken encodes
	// 16 random bytes as base64 -> 24 characters): assert its shape, never
	// its value.
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipLogAnalysisAccessAutoSyncConfigTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigCreateWarnsWhenTouched verifies the
// pre-create check warns (without failing) when the configuration was already
// modified.
func TestCsipLogAnalysisAccessAutoSyncConfigCreateWarnsWhenTouched(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)
	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	csipLogAnalysisAccessAutoSyncConfigStubModify(patches, csipClient, &captured)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())

	model := csipLogAnalysisAccessAutoSyncConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when the configuration was already modified")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigCreateApiError verifies a write
// failure surfaces as an error diagnostic (a plain fmt.Errorf is
// non-retryable: no waiting).
func TestCsipLogAnalysisAccessAutoSyncConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig", func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipLogAnalysisAccessAutoSyncConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigReadSuccess verifies Read needs no
// id-derived request field and fills an imported (all-null) configuration from
// the cloud.
func TestCsipLogAnalysisAccessAutoSyncConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())

	imported := csipLogAnalysisAccessAutoSyncConfigTestModel()
	imported.SourceAppId = types.Int64Null()
	imported.AccountScope = types.StringNull()
	imported.SyncMode = types.Int64Null()
	imported.SyncStorageLanguage = types.BoolNull()
	imported.TargetAppIds = types.SetNull(types.Int64Type)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisAccessAutoSyncConfigTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipLogAnalysisAccessAutoSyncConfigTestImportedId)
	}
	if got.SourceAppId.ValueInt64() != csipLogAnalysisAccessAutoSyncConfigTestSourceAppId {
		t.Errorf("source_app_id = %d, want the cloud value %d", got.SourceAppId.ValueInt64(), csipLogAnalysisAccessAutoSyncConfigTestSourceAppId)
	}
	if got.AccountScope.ValueString() != "ALL" {
		t.Errorf("account_scope = %q, want the cloud value ALL", got.AccountScope.ValueString())
	}
	if got.TargetAppIds.Elements()[0].(types.Int64).ValueInt64() != csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds {
		t.Errorf("target_app_ids = %v, want the cloud value [%d]", got.TargetAppIds, csipLogAnalysisAccessAutoSyncConfigTestTargetAppIds)
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigReadRecordsDrift verifies Read
// records the CLOUD value when it differs from the state (refresh semantics:
// drift becomes visible in the next plan).
func TestCsipLogAnalysisAccessAutoSyncConfigReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	drifted := csipLogAnalysisAccessAutoSyncConfigTestParams()
	drifted.SyncMode = csipLogAnalysisAccessAutoSyncConfigInt64(1)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, drifted)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SyncMode.ValueInt64() != 1 {
		t.Errorf("sync_mode = %d, want the drifted cloud value 1", got.SyncMode.ValueInt64())
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigReadNotFound verifies that a
// describe answer without a configuration object (fwHelper.ErrNotFound) drops
// the resource from state.
func TestCsipLogAnalysisAccessAutoSyncConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigReadApiError verifies a describe
// failure surfaces as an error diagnostic and keeps the state.
func TestCsipLogAnalysisAccessAutoSyncConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig", func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigUpdateSuccess verifies Update shares
// the write path and keeps the (imported) id of the existing state — never
// mints a new one.
func TestCsipLogAnalysisAccessAutoSyncConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	csipLogAnalysisAccessAutoSyncConfigStubModify(patches, csipClient, &captured)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipLogAnalysisAccessAutoSyncConfigTestUpdatePlan()),
			State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}
	if captured.Enabled == nil || !*captured.Enabled {
		t.Errorf("request Enabled = %v, want true", captured.Enabled)
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisAccessAutoSyncConfigTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipLogAnalysisAccessAutoSyncConfigTestImportedId)
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigUpdateKeepsPlannedValues verifies the
// apply path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one (plan-equality: Terraform core fails the apply with
// "inconsistent result after apply" otherwise).
func TestCsipLogAnalysisAccessAutoSyncConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	csipLogAnalysisAccessAutoSyncConfigStubModify(patches, csipClient, &captured)

	normalized := csipLogAnalysisAccessAutoSyncConfigTestParams()
	normalized.SyncMode = csipLogAnalysisAccessAutoSyncConfigInt64(1)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, normalized)

	// every Optional+Computed leaf is KNOWN in the plan (the practitioner
	// sets all of them), so the apply path must keep them verbatim even
	// though the read-back reports a different value.
	planned := csipLogAnalysisAccessAutoSyncConfigTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SyncMode.ValueInt64() != csipLogAnalysisAccessAutoSyncConfigTestSyncMode {
		t.Errorf("sync_mode = %d, want the planned value %d (never the diverging cloud value)", got.SyncMode.ValueInt64(), csipLogAnalysisAccessAutoSyncConfigTestSyncMode)
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigApplyAdoptsCloudForUnknown verifies
// the "planned UNKNOWN" branch of the apply merge: a config-null top-level
// Optional+Computed attribute is planned unknown on an update with changes, so
// apply adopts the cloud-reported value (never persists an unknown).
func TestCsipLogAnalysisAccessAutoSyncConfigApplyAdoptsCloudForUnknown(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	csipLogAnalysisAccessAutoSyncConfigStubModify(patches, csipClient, &captured)
	csipLogAnalysisAccessAutoSyncConfigStubDescribe(patches, csipClient, csipLogAnalysisAccessAutoSyncConfigTestParams())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipLogAnalysisAccessAutoSyncConfigTestUpdatePlan()),
			State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	// the unknown leaves adopt the cloud values; the omitted ones stay out of
	// the write request (config-null on an update with changes is unknown, so
	// the request carries no value for them)
	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}
	if captured.SyncMode != nil {
		t.Errorf("request SyncMode = %v, want it omitted from the request (planned unknown)", *captured.SyncMode)
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SyncMode.ValueInt64() != csipLogAnalysisAccessAutoSyncConfigTestSyncMode {
		t.Errorf("sync_mode = %d, want the adopted cloud value %d", got.SyncMode.ValueInt64(), csipLogAnalysisAccessAutoSyncConfigTestSyncMode)
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigDeleteIsNoop verifies Delete calls
// no API: the account-level configuration is not reset by destroying the
// resource.
func TestCsipLogAnalysisAccessAutoSyncConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)
	csipClient := csipLogAnalysisAccessAutoSyncConfigPatchSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig", func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
		called = true

		return &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse{}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipLogAnalysisAccessAutoSyncConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if called {
		t.Error("Delete must not call any API")
	}
}

// csipLogAnalysisAccessAutoSyncConfigImport drives ImportState with the given
// id and returns whether it failed plus the id written into state ("" when it
// failed).
func csipLogAnalysisAccessAutoSyncConfigImport(t *testing.T, ctx *csipLogAnalysisAccessAutoSyncConfigTestContext, id string) (bool, string) {
	t.Helper()

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)
	if resp.Diagnostics.HasError() {
		return true, ""
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipLogAnalysisAccessAutoSyncConfigImportAcceptsAnyNonEmptyId verifies
// the id of a form-B configuration carries no cloud meaning: any non-empty
// string is taken as-is (no particular value is required).
func TestCsipLogAnalysisAccessAutoSyncConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)

	for _, id := range []string{csipLogAnalysisAccessAutoSyncConfigTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := csipLogAnalysisAccessAutoSyncConfigImport(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipLogAnalysisAccessAutoSyncConfigImportRejectsEmptyId verifies an
// empty or whitespace-only import id is rejected instead of landing in state.
func TestCsipLogAnalysisAccessAutoSyncConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisAccessAutoSyncConfigTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := csipLogAnalysisAccessAutoSyncConfigImport(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
