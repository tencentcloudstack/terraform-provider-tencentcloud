// Unit tests for tencentcloud_csip_sync_log_analysis_access_config, a
// framework config (form B) resource. gomonkey stubbed style — no real cloud
// credentials, no TF_ACC.
//
// Run command (the -gcflags disable inlining, which gomonkey needs):
//
//	go test -p 2 -gcflags="all=-l" ./tencentcloud/services/csip/ -run "TestCsipSyncLogAnalysisAccessConfig" -v -count=1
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
	csipSyncLogAnalysisAccessConfigTestId              = "imported-id"
	csipSyncLogAnalysisAccessConfigTestSyncMode        = int64(1)
	csipSyncLogAnalysisAccessConfigTestTargetAppId     = int64(1300000001)
	csipSyncLogAnalysisAccessConfigTestMemberId        = "mem-12345"
	csipSyncLogAnalysisAccessConfigTestNickName        = "tf-example"
	csipSyncLogAnalysisAccessConfigTestTaskId          = "task-12345"
	csipSyncLogAnalysisAccessConfigTestUin             = "100000000001"
	csipSyncLogAnalysisAccessConfigTestProduct         = "csp"
	csipSyncLogAnalysisAccessConfigTestVersion         = "V1"
	csipSyncLogAnalysisAccessConfigTestDescribedApp    = uint64(1300000001)
	csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode = int64(2)
)

func csipSyncLogAnalysisAccessConfigStr(v string) *string { return &v }

func csipSyncLogAnalysisAccessConfigInt64(v int64) *int64 { return &v }

func csipSyncLogAnalysisAccessConfigUint64(v uint64) *uint64 { return &v }

func csipSyncLogAnalysisAccessConfigBool(v bool) *bool { return &v }

// csipSyncLogAnalysisAccessConfigTestTargetAppIds builds the target_app_ids
// list carried by the plan and the state.
func csipSyncLogAnalysisAccessConfigTestTargetAppIds() types.List {
	return types.ListValueMust(types.Int64Type, []attr.Value{
		types.Int64Value(csipSyncLogAnalysisAccessConfigTestTargetAppId),
	})
}

// csipSyncLogAnalysisAccessConfigTestMemberIds builds the member_id list
// carried by the plan and the state.
func csipSyncLogAnalysisAccessConfigTestMemberIds() types.List {
	return types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue(csipSyncLogAnalysisAccessConfigTestMemberId),
	})
}

// csipSyncLogAnalysisAccessConfigTestList builds the sync access config list
// the cloud reports.
func csipSyncLogAnalysisAccessConfigTestList(configured bool) []*csipv20221121.SyncAccessConfig {
	isConfig := int64(0)
	if configured {
		isConfig = 1
	}

	return []*csipv20221121.SyncAccessConfig{
		{
			AppId:        csipSyncLogAnalysisAccessConfigUint64(csipSyncLogAnalysisAccessConfigTestDescribedApp),
			Uin:          csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestUin),
			NickName:     csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestNickName),
			MemberId:     csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestMemberId),
			IsConfig:     csipSyncLogAnalysisAccessConfigInt64(isConfig),
			IsSameRegion: csipSyncLogAnalysisAccessConfigBool(true),
			Version:      csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestVersion),
			ProductAccessStatus: []*csipv20221121.ProductAccessStatus{
				{
					Product:  csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestProduct),
					IsConfig: csipSyncLogAnalysisAccessConfigInt64(isConfig),
				},
			},
		},
	}
}

// csipSyncLogAnalysisAccessConfigTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an EXPLICIT TYPED null value.
func csipSyncLogAnalysisAccessConfigTestModel() svcsip.CsipSyncLogAnalysisAccessConfigResourceModel {
	return svcsip.CsipSyncLogAnalysisAccessConfigResourceModel{
		Id:           types.StringValue(csipSyncLogAnalysisAccessConfigTestId),
		SyncMode:     types.Int64Value(csipSyncLogAnalysisAccessConfigTestSyncMode),
		TargetAppIds: csipSyncLogAnalysisAccessConfigTestTargetAppIds(),
		MemberId:     csipSyncLogAnalysisAccessConfigTestMemberIds(),
	}
}

// csipSyncLogAnalysisAccessConfigTestCreatePlan is the plan of a real CREATE:
// the Computed `id` is UNKNOWN there — Create mints it with
// fwHelper.BuildToken() at the end.
func csipSyncLogAnalysisAccessConfigTestCreatePlan() svcsip.CsipSyncLogAnalysisAccessConfigResourceModel {
	m := csipSyncLogAnalysisAccessConfigTestModel()
	m.Id = types.StringUnknown()

	return m
}

// csipSyncLogAnalysisAccessConfigTestUpdatePlan is the plan of a real UPDATE:
// the id keeps its prior state value and sync_mode differs from the state, so
// Update triggers the write API.
func csipSyncLogAnalysisAccessConfigTestUpdatePlan() svcsip.CsipSyncLogAnalysisAccessConfigResourceModel {
	m := csipSyncLogAnalysisAccessConfigTestModel()
	m.SyncMode = types.Int64Value(csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode)

	return m
}

// patchCsipSyncLogAnalysisAccessConfigSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCsipSyncLogAnalysisAccessConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipSyncLogAnalysisAccessConfigList stubs the sync list read API with
// the given items (nil = the cloud answers without the list field, which the
// service layer turns into fwHelper.ErrNotFound) and captures its request.
func stubCsipSyncLogAnalysisAccessConfigList(patches *gomonkey.Patches, csipClient *csipv20221121.Client, list []*csipv20221121.SyncAccessConfig, captured **csipv20221121.DescribeLogAnalysisAccessSyncListRequest) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessSyncList", func(request *csipv20221121.DescribeLogAnalysisAccessSyncListRequest) (*csipv20221121.DescribeLogAnalysisAccessSyncListResponse, error) {
		if captured != nil {
			*captured = request
		}

		return &csipv20221121.DescribeLogAnalysisAccessSyncListResponse{Response: &csipv20221121.DescribeLogAnalysisAccessSyncListResponseParams{
			SyncAccessConfigList: list,
			RequestId:            csipSyncLogAnalysisAccessConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipSyncLogAnalysisAccessConfigSync stubs the write API and captures its
// request.
func stubCsipSyncLogAnalysisAccessConfigSync(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.SyncLogAnalysisAccessConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "SyncLogAnalysisAccessConfig", func(request *csipv20221121.SyncLogAnalysisAccessConfigRequest) (*csipv20221121.SyncLogAnalysisAccessConfigResponse, error) {
		*captured = request

		return &csipv20221121.SyncLogAnalysisAccessConfigResponse{Response: &csipv20221121.SyncLogAnalysisAccessConfigResponseParams{
			TaskId:    csipSyncLogAnalysisAccessConfigStr(csipSyncLogAnalysisAccessConfigTestTaskId),
			RequestId: csipSyncLogAnalysisAccessConfigStr("fake-request-id"),
		}}, nil
	})
}

// csipSyncLogAnalysisAccessConfigTestContext wires the resource to a
// configured client.
type csipSyncLogAnalysisAccessConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipSyncLogAnalysisAccessConfigTestContext(t *testing.T) *csipSyncLogAnalysisAccessConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipSyncLogAnalysisAccessConfigResource()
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

	return &csipSyncLogAnalysisAccessConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipSyncLogAnalysisAccessConfigTestContext) plan(t *testing.T, m svcsip.CsipSyncLogAnalysisAccessConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipSyncLogAnalysisAccessConfigTestContext) state(t *testing.T, m svcsip.CsipSyncLogAnalysisAccessConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipSyncLogAnalysisAccessConfigSchema verifies the resource reports the
// expected type name, declares no locator attribute and exposes the write
// request fields.
func TestCsipSyncLogAnalysisAccessConfigSchema(t *testing.T) {
	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_csip_sync_log_analysis_access_config" {
		t.Fatalf("type name = %q, want tencentcloud_csip_sync_log_analysis_access_config", metadataResp.TypeName)
	}

	for _, name := range []string{"id", "sync_mode", "target_app_ids", "member_id"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("schema attribute %q is missing", name)
		}
	}
	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
}

// TestCsipSyncLogAnalysisAccessConfigCreateSuccess verifies Create mints the
// state id with fwHelper.BuildToken() (never a fixed constant, never a cloud
// response), sends every write request field and records the planned values.
func TestCsipSyncLogAnalysisAccessConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.SyncLogAnalysisAccessConfigRequest
	stubCsipSyncLogAnalysisAccessConfigSync(patches, csipClient, &captured)
	// an unconfigured account list: no pre-create warning
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, csipSyncLogAnalysisAccessConfigTestList(false), nil)

	model := csipSyncLogAnalysisAccessConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an unconfigured account: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("SyncLogAnalysisAccessConfig request is nil")
	}
	if captured.SyncMode == nil || *captured.SyncMode != csipSyncLogAnalysisAccessConfigTestSyncMode {
		t.Errorf("request sync_mode = %v, want %d", captured.SyncMode, csipSyncLogAnalysisAccessConfigTestSyncMode)
	}
	if len(captured.TargetAppIds) != 1 || captured.TargetAppIds[0] == nil || *captured.TargetAppIds[0] != csipSyncLogAnalysisAccessConfigTestTargetAppId {
		t.Errorf("request target_app_ids = %v, want [%d]", captured.TargetAppIds, csipSyncLogAnalysisAccessConfigTestTargetAppId)
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipSyncLogAnalysisAccessConfigTestMemberId {
		t.Errorf("request member_id = %v, want [%s]", captured.MemberId, csipSyncLogAnalysisAccessConfigTestMemberId)
	}

	var got svcsip.CsipSyncLogAnalysisAccessConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// The id is an opaque provider-minted token (fwHelper.BuildToken encodes
	// 16 random bytes as base64 -> 24 characters): assert its shape, never its
	// value.
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipSyncLogAnalysisAccessConfigTestId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if got.SyncMode.ValueInt64() != csipSyncLogAnalysisAccessConfigTestSyncMode {
		t.Errorf("sync_mode = %d, want the planned value %d", got.SyncMode.ValueInt64(), csipSyncLogAnalysisAccessConfigTestSyncMode)
	}
}

// TestCsipSyncLogAnalysisAccessConfigCreateWarnsWhenConfigured verifies the
// pre-create check warns (without failing) when an account already has a log
// analysis access configuration.
func TestCsipSyncLogAnalysisAccessConfigCreateWarnsWhenConfigured(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)
	var captured *csipv20221121.SyncLogAnalysisAccessConfigRequest
	stubCsipSyncLogAnalysisAccessConfigSync(patches, csipClient, &captured)
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, csipSyncLogAnalysisAccessConfigTestList(true), nil)

	model := csipSyncLogAnalysisAccessConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when a log analysis access config already exists")
	}
}

// TestCsipSyncLogAnalysisAccessConfigCreateApiError verifies a write failure
// surfaces as an error diagnostic (a plain fmt.Errorf is non-retryable).
func TestCsipSyncLogAnalysisAccessConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, nil, nil)
	patches.ApplyMethodFunc(csipClient, "SyncLogAnalysisAccessConfig", func(request *csipv20221121.SyncLogAnalysisAccessConfigRequest) (*csipv20221121.SyncLogAnalysisAccessConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipSyncLogAnalysisAccessConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipSyncLogAnalysisAccessConfigReadSuccess verifies Read sends the
// member_id from state and keeps the state untouched (the read API reports the
// per-account access status, not the sync configuration itself).
func TestCsipSyncLogAnalysisAccessConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)
	var captured *csipv20221121.DescribeLogAnalysisAccessSyncListRequest
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, csipSyncLogAnalysisAccessConfigTestList(true), &captured)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DescribeLogAnalysisAccessSyncList request is nil")
	}
	if len(captured.MemberId) != 1 || *captured.MemberId[0] != csipSyncLogAnalysisAccessConfigTestMemberId {
		t.Errorf("request member_id = %v, want [%s]", captured.MemberId, csipSyncLogAnalysisAccessConfigTestMemberId)
	}

	var got svcsip.CsipSyncLogAnalysisAccessConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipSyncLogAnalysisAccessConfigTestId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipSyncLogAnalysisAccessConfigTestId)
	}
	if got.SyncMode.ValueInt64() != csipSyncLogAnalysisAccessConfigTestSyncMode {
		t.Errorf("sync_mode = %d, want the kept %d", got.SyncMode.ValueInt64(), csipSyncLogAnalysisAccessConfigTestSyncMode)
	}
}

// TestCsipSyncLogAnalysisAccessConfigReadNotFound verifies that a read answer
// without the sync access config list (fwHelper.ErrNotFound) drops the
// resource from state.
func TestCsipSyncLogAnalysisAccessConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, nil, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipSyncLogAnalysisAccessConfigReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipSyncLogAnalysisAccessConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessSyncList", func(request *csipv20221121.DescribeLogAnalysisAccessSyncListRequest) (*csipv20221121.DescribeLogAnalysisAccessSyncListResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipSyncLogAnalysisAccessConfigUpdateSuccess verifies Update shares the
// write path and keeps the (imported) id of the existing state — never mints a
// new one.
func TestCsipSyncLogAnalysisAccessConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.SyncLogAnalysisAccessConfigRequest
	stubCsipSyncLogAnalysisAccessConfigSync(patches, csipClient, &captured)
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, csipSyncLogAnalysisAccessConfigTestList(true), nil)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipSyncLogAnalysisAccessConfigTestUpdatePlan()),
			State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("SyncLogAnalysisAccessConfig request is nil")
	}
	if captured.SyncMode == nil || *captured.SyncMode != csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode {
		t.Errorf("request sync_mode = %v, want %d", captured.SyncMode, csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode)
	}

	var got svcsip.CsipSyncLogAnalysisAccessConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipSyncLogAnalysisAccessConfigTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipSyncLogAnalysisAccessConfigTestId)
	}
	if got.SyncMode.ValueInt64() != csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode {
		t.Errorf("sync_mode = %d, want the planned value %d", got.SyncMode.ValueInt64(), csipSyncLogAnalysisAccessConfigTestUpdatedSyncMode)
	}
}

// TestCsipSyncLogAnalysisAccessConfigUpdateSkipsWriteWhenUnchanged verifies
// Update does not call the write API when no configuration field changed (only
// an unrelated block such as timeouts changed).
func TestCsipSyncLogAnalysisAccessConfigUpdateSkipsWriteWhenUnchanged(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)
	csipClient := patchCsipSyncLogAnalysisAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.SyncLogAnalysisAccessConfigRequest
	stubCsipSyncLogAnalysisAccessConfigSync(patches, csipClient, &captured)
	stubCsipSyncLogAnalysisAccessConfigList(patches, csipClient, csipSyncLogAnalysisAccessConfigTestList(true), nil)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipSyncLogAnalysisAccessConfigTestModel()),
			State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if captured != nil {
		t.Error("SyncLogAnalysisAccessConfig must not be called when no configuration field changed")
	}
}

// TestCsipSyncLogAnalysisAccessConfigDeleteIsNoop verifies Delete calls no API:
// the account-level configuration is not reset by destroying the resource.
func TestCsipSyncLogAnalysisAccessConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipSyncLogAnalysisAccessConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// csipSyncLogAnalysisAccessConfigImport drives ImportState with the given id.
func csipSyncLogAnalysisAccessConfigImport(t *testing.T, ctx *csipSyncLogAnalysisAccessConfigTestContext, id string) (bool, string) {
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

	var got svcsip.CsipSyncLogAnalysisAccessConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipSyncLogAnalysisAccessConfigImportAcceptsAnyNonEmptyId verifies the id
// of a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is.
func TestCsipSyncLogAnalysisAccessConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)

	for _, id := range []string{csipSyncLogAnalysisAccessConfigTestId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := csipSyncLogAnalysisAccessConfigImport(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipSyncLogAnalysisAccessConfigImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipSyncLogAnalysisAccessConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipSyncLogAnalysisAccessConfigTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := csipSyncLogAnalysisAccessConfigImport(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
