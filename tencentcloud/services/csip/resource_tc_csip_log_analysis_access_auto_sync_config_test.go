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
	csipAutoSyncTestSourceAppId         = int64(1250000001)
	csipAutoSyncTestAccountScope        = "SPECIFIED"
	csipAutoSyncTestSyncMode            = int64(2)
	csipAutoSyncTestUpdateTime          = "2024-01-01 00:00:00"
	csipAutoSyncTestImportedId          = "imported-id"
	csipAutoSyncTestTargetAppIdFirst    = int64(1250000002)
	csipAutoSyncTestTargetAppIdSecond   = int64(1250000003)
	csipAutoSyncTestDriftedSyncMode     = int64(1)
	csipAutoSyncTestProviderTokenLength = 24
)

func csipAutoSyncBool(v bool) *bool { return &v }

func csipAutoSyncStr(v string) *string { return &v }

func csipAutoSyncUint64(v uint64) *uint64 { return &v }

func csipAutoSyncInt64(v int64) *int64 { return &v }

// csipAutoSyncTestTargetAppIds builds the target app id set the cloud reports.
func csipAutoSyncTestTargetAppIds() []*uint64 {
	return []*uint64{
		csipAutoSyncUint64(uint64(csipAutoSyncTestTargetAppIdFirst)),
		csipAutoSyncUint64(uint64(csipAutoSyncTestTargetAppIdSecond)),
	}
}

// csipAutoSyncTestTargetAppIdSet builds the matching terraform set value.
func csipAutoSyncTestTargetAppIdSet() types.Set {
	return types.SetValueMust(types.Int64Type, []attr.Value{
		types.Int64Value(csipAutoSyncTestTargetAppIdFirst),
		types.Int64Value(csipAutoSyncTestTargetAppIdSecond),
	})
}

// csipAutoSyncTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an explicit typed null value.
func csipAutoSyncTestModel() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	return svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel{
		Id:                  types.StringValue(csipAutoSyncTestImportedId),
		Enabled:             types.BoolValue(true),
		SourceAppId:         types.Int64Value(csipAutoSyncTestSourceAppId),
		AccountScope:        types.StringValue(csipAutoSyncTestAccountScope),
		SyncMode:            types.Int64Value(csipAutoSyncTestSyncMode),
		SyncStorageLanguage: types.BoolValue(true),
		TargetAppIds:        csipAutoSyncTestTargetAppIdSet(),
		UpdateTime:          types.StringNull(),
	}
}

// csipAutoSyncTestCreatePlan is the plan of a real CREATE: the Computed
// update_time is UNKNOWN there, and the id is minted by Create itself.
func csipAutoSyncTestCreatePlan() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	m := csipAutoSyncTestModel()
	m.Id = types.StringUnknown()
	m.UpdateTime = types.StringUnknown()

	return m
}

// csipAutoSyncTestUpdatePlan is the plan of a real UPDATE.
func csipAutoSyncTestUpdatePlan() svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel {
	m := csipAutoSyncTestModel()
	m.UpdateTime = types.StringUnknown()

	return m
}

// csipAutoSyncTestContext wires the resource to a configured client.
type csipAutoSyncTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipAutoSyncTestContext(t *testing.T) *csipAutoSyncTestContext {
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

	return &csipAutoSyncTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipAutoSyncTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipAutoSyncTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchCsipAutoSyncSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchCsipAutoSyncSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipAutoSyncDescribe stubs the singleton describe API; a nil enabled
// switch models the account having no configuration at all.
func stubCsipAutoSyncDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, enabled *bool, updateTime string) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
			return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams{
				Enabled:             enabled,
				SourceAppId:         csipAutoSyncUint64(uint64(csipAutoSyncTestSourceAppId)),
				AccountScope:        csipAutoSyncStr(csipAutoSyncTestAccountScope),
				SyncMode:            csipAutoSyncInt64(csipAutoSyncTestSyncMode),
				SyncStorageLanguage: csipAutoSyncBool(true),
				TargetAppIds:        csipAutoSyncTestTargetAppIds(),
				UpdateTime:          csipAutoSyncStr(updateTime),
				RequestId:           csipAutoSyncStr("fake-request-id"),
			}}, nil
		})
}

// stubCsipAutoSyncModify stubs the write API and captures its request.
func stubCsipAutoSyncModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
			*captured = request

			return &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponseParams{
				Result:    csipAutoSyncInt64(0),
				Msg:       csipAutoSyncStr("ok"),
				RequestId: csipAutoSyncStr("fake-request-id"),
			}}, nil
		})
}

// TestCsipAutoSyncSchemaHasNoLocator verifies a form-B configuration exposes
// no locator attribute (its APIs take none).
func TestCsipAutoSyncSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipAutoSyncTestContext(t)

	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
	for _, locator := range []string{"instance_id", "config_id", "app_id"} {
		if _, ok := ctx.schema.Attributes[locator]; ok {
			t.Errorf("a form-B config must not declare a locator attribute, found %q", locator)
		}
	}
}

// TestCsipAutoSyncCreateSuccess verifies Create mints the state id with
// fwHelper.BuildToken(), sends every configured field through the write API
// and records the cloud-reported values.
func TestCsipAutoSyncCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	stubCsipAutoSyncModify(patches, csipClient, &captured)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), "")

	model := csipAutoSyncTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an untouched configuration: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}
	if captured.Enabled == nil || !*captured.Enabled {
		t.Errorf("enabled = %v, want it passed through the request", captured.Enabled)
	}
	if captured.SourceAppId == nil || *captured.SourceAppId != uint64(csipAutoSyncTestSourceAppId) {
		t.Errorf("source_app_id = %v, want %d passed through the request", captured.SourceAppId, csipAutoSyncTestSourceAppId)
	}
	if captured.AccountScope == nil || *captured.AccountScope != csipAutoSyncTestAccountScope {
		t.Errorf("account_scope = %v, want %q passed through the request", captured.AccountScope, csipAutoSyncTestAccountScope)
	}
	if captured.SyncMode == nil || *captured.SyncMode != csipAutoSyncTestSyncMode {
		t.Errorf("sync_mode = %v, want %d passed through the request", captured.SyncMode, csipAutoSyncTestSyncMode)
	}
	if captured.SyncStorageLanguage == nil || !*captured.SyncStorageLanguage {
		t.Errorf("sync_storage_language = %v, want it passed through the request", captured.SyncStorageLanguage)
	}
	if len(captured.TargetAppIds) != 2 {
		t.Fatalf("target_app_ids = %v, want the two configured app ids in the request", captured.TargetAppIds)
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	minted := got.Id.ValueString()
	if len(minted) != csipAutoSyncTestProviderTokenLength {
		t.Errorf("id = %q, want a %d-character provider-minted token", minted, csipAutoSyncTestProviderTokenLength)
	}
	if minted == csipAutoSyncTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if got.UpdateTime.ValueString() != "" {
		t.Errorf("update_time = %q, want the untouched empty value reported by the cloud", got.UpdateTime.ValueString())
	}
}

// TestCsipAutoSyncCreateWarnsWhenTouched verifies the pre-create check warns
// (without failing) when the configuration was already modified.
func TestCsipAutoSyncCreateWarnsWhenTouched(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	stubCsipAutoSyncModify(patches, csipClient, &captured)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), csipAutoSyncTestUpdateTime)

	model := csipAutoSyncTestCreatePlan()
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

// TestCsipAutoSyncCreateApiError verifies a write failure surfaces as an error
// diagnostic (a plain fmt.Errorf is non-retryable: no waiting).
func TestCsipAutoSyncCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	stubCsipAutoSyncDescribe(patches, csipClient, nil, csipAutoSyncTestUpdateTime)
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
			return nil, fmt.Errorf("update failed")
		})

	model := csipAutoSyncTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipAutoSyncCreateFailsOnNonZeroResult verifies a non-zero save result
// from the write API is reported as an error.
func TestCsipAutoSyncCreateFailsOnNonZeroResult(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), "")
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse, error) {
			return &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigResponseParams{
				Result: csipAutoSyncInt64(1),
				Msg:    csipAutoSyncStr("save failed"),
			}}, nil
		})

	model := csipAutoSyncTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the save result is not 0")
	}
}

// TestCsipAutoSyncReadSuccess verifies Read needs no id-derived request field
// and fills an imported (all-null) configuration from the cloud.
func TestCsipAutoSyncReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), csipAutoSyncTestUpdateTime)

	imported := svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel{
		Id:                  types.StringValue(csipAutoSyncTestImportedId),
		Enabled:             types.BoolNull(),
		SourceAppId:         types.Int64Null(),
		AccountScope:        types.StringNull(),
		SyncMode:            types.Int64Null(),
		SyncStorageLanguage: types.BoolNull(),
		TargetAppIds:        types.SetNull(types.Int64Type),
		UpdateTime:          types.StringNull(),
	}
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
	if got.Id.ValueString() != csipAutoSyncTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipAutoSyncTestImportedId)
	}
	if !got.Enabled.ValueBool() {
		t.Error("enabled should be filled from the cloud")
	}
	if got.SourceAppId.ValueInt64() != csipAutoSyncTestSourceAppId {
		t.Errorf("source_app_id = %d, want %d", got.SourceAppId.ValueInt64(), csipAutoSyncTestSourceAppId)
	}
	if got.AccountScope.ValueString() != csipAutoSyncTestAccountScope {
		t.Errorf("account_scope = %q, want %q", got.AccountScope.ValueString(), csipAutoSyncTestAccountScope)
	}
	if got.SyncMode.ValueInt64() != csipAutoSyncTestSyncMode {
		t.Errorf("sync_mode = %d, want %d", got.SyncMode.ValueInt64(), csipAutoSyncTestSyncMode)
	}
	if len(got.TargetAppIds.Elements()) != 2 {
		t.Errorf("target_app_ids = %v, want the two cloud values", got.TargetAppIds)
	}
	if got.UpdateTime.ValueString() != csipAutoSyncTestUpdateTime {
		t.Errorf("update_time = %q, want %q", got.UpdateTime.ValueString(), csipAutoSyncTestUpdateTime)
	}
}

// TestCsipAutoSyncReadRecordsDrift verifies Read records the CLOUD value when
// it differs from the state (refresh semantics: drift becomes visible in the
// next plan).
func TestCsipAutoSyncReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
			return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams{
				Enabled:             csipAutoSyncBool(false),
				SourceAppId:         csipAutoSyncUint64(uint64(csipAutoSyncTestSourceAppId)),
				AccountScope:        csipAutoSyncStr(csipAutoSyncTestAccountScope),
				SyncMode:            csipAutoSyncInt64(csipAutoSyncTestDriftedSyncMode),
				SyncStorageLanguage: csipAutoSyncBool(true),
				TargetAppIds:        csipAutoSyncTestTargetAppIds(),
				UpdateTime:          csipAutoSyncStr(csipAutoSyncTestUpdateTime),
			}}, nil
		})

	model := csipAutoSyncTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SyncMode.ValueInt64() != csipAutoSyncTestDriftedSyncMode {
		t.Errorf("sync_mode = %d, want the drifted cloud value %d", got.SyncMode.ValueInt64(), csipAutoSyncTestDriftedSyncMode)
	}
	if got.Enabled.ValueBool() {
		t.Error("enabled should record the drifted cloud value false")
	}
}

// TestCsipAutoSyncReadNotFound verifies that a describe answer without a
// configuration object (fwHelper.ErrNotFound) drops the resource from state.
func TestCsipAutoSyncReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	stubCsipAutoSyncDescribe(patches, csipClient, nil, csipAutoSyncTestUpdateTime)

	model := csipAutoSyncTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipAutoSyncReadApiError verifies a describe failure surfaces as an
// error diagnostic and keeps the state.
func TestCsipAutoSyncReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
			return nil, fmt.Errorf("describe failed")
		})

	model := csipAutoSyncTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipAutoSyncUpdateSuccess verifies Update shares the write path and
// keeps the (imported) id of the existing state — never mints a new one.
func TestCsipAutoSyncUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	stubCsipAutoSyncModify(patches, csipClient, &captured)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), csipAutoSyncTestUpdateTime)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipAutoSyncTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipAutoSyncTestUpdatePlan()),
			State: ctx.state(t, csipAutoSyncTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipAutoSyncTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipAutoSyncTestImportedId)
	}
}

// TestCsipAutoSyncUpdateKeepsPlannedValues verifies the apply path keeps every
// KNOWN planned value verbatim even when the read-back reports a different one.
func TestCsipAutoSyncUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	stubCsipAutoSyncModify(patches, csipClient, &captured)

	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessAutoSyncConfig",
		func(request *csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse, error) {
			return &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponse{Response: &csipv20221121.DescribeLogAnalysisAccessAutoSyncConfigResponseParams{
				Enabled:             csipAutoSyncBool(false),
				SourceAppId:         csipAutoSyncUint64(uint64(csipAutoSyncTestSourceAppId)),
				AccountScope:        csipAutoSyncStr(csipAutoSyncTestAccountScope),
				SyncMode:            csipAutoSyncInt64(csipAutoSyncTestDriftedSyncMode),
				SyncStorageLanguage: csipAutoSyncBool(false),
				TargetAppIds:        csipAutoSyncTestTargetAppIds(),
				UpdateTime:          csipAutoSyncStr(csipAutoSyncTestUpdateTime),
			}}, nil
		})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipAutoSyncTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, csipAutoSyncTestUpdatePlan()),
		State: ctx.state(t, csipAutoSyncTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SyncMode.ValueInt64() != csipAutoSyncTestSyncMode {
		t.Errorf("sync_mode = %d, want the planned value %d (never the diverging cloud value)",
			got.SyncMode.ValueInt64(), csipAutoSyncTestSyncMode)
	}
	if !got.Enabled.ValueBool() {
		t.Error("enabled should keep the planned value true (never the diverging cloud value)")
	}
}

// TestCsipAutoSyncUpdateKeepsOmittedLeafNull verifies the "previous null"
// branch of the apply merge: an optional attribute the practitioner did not
// configure stays null even when the cloud reports a value, and it stays out of
// the write request.
func TestCsipAutoSyncUpdateKeepsOmittedLeafNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipAutoSyncTestContext(t)
	csipClient := patchCsipAutoSyncSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessAutoSyncConfigRequest
	stubCsipAutoSyncModify(patches, csipClient, &captured)
	stubCsipAutoSyncDescribe(patches, csipClient, csipAutoSyncBool(true), csipAutoSyncTestUpdateTime)

	planned := csipAutoSyncTestModel()
	planned.TargetAppIds = types.SetNull(types.Int64Type)
	planned.AccountScope = types.StringNull()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipAutoSyncTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, csipAutoSyncTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessAutoSyncConfig request is nil")
	}
	if captured.TargetAppIds != nil {
		t.Errorf("target_app_ids = %v, want it omitted from the request (planned null)", captured.TargetAppIds)
	}
	if captured.AccountScope != nil {
		t.Errorf("account_scope = %q, want it omitted from the request (planned null)", *captured.AccountScope)
	}

	var got svcsip.CsipLogAnalysisAccessAutoSyncConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.TargetAppIds.IsNull() {
		t.Errorf("target_app_ids = %v, want it to stay null (planned null, never the cloud value)", got.TargetAppIds)
	}
	if !got.AccountScope.IsNull() {
		t.Errorf("account_scope = %v, want it to stay null (planned null, never the cloud value)", got.AccountScope)
	}
}

// TestCsipAutoSyncDeleteIsNoop verifies Delete calls no API: the account-level
// configuration is not reset by destroying the resource.
func TestCsipAutoSyncDeleteIsNoop(t *testing.T) {
	ctx := newCsipAutoSyncTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipAutoSyncTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipAutoSync drives ImportState with the given id and returns whether
// it failed plus the id written into state ("" when it failed).
func importCsipAutoSync(t *testing.T, ctx *csipAutoSyncTestContext, id string) (bool, string) {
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

// TestCsipAutoSyncImportAcceptsAnyNonEmptyId verifies the id carries no cloud
// meaning: any non-empty string is taken as-is.
func TestCsipAutoSyncImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipAutoSyncTestContext(t)

	for _, id := range []string{csipAutoSyncTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipAutoSync(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipAutoSyncImportRejectsEmptyId verifies an empty or whitespace-only
// import id is rejected instead of landing in state.
func TestCsipAutoSyncImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipAutoSyncTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipAutoSync(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
