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
	csipSecurityLakeTestMemberId  = "mem-12345"
	csipSecurityLakeTestOtherMem  = "mem-67890"
	csipSecurityLakeTestSharedApp = int64(1234567890)
	csipSecurityLakeTestOtherApp  = int64(9876543210)
	csipSecurityLakeTestImportId  = "imported-id"
)

func csipSecurityLakeStr(v string) *string { return &v }

func csipSecurityLakeInt64(v int64) *int64 { return &v }

// csipSecurityLakeTestLake builds one account security lake item the cloud
// reports.
func csipSecurityLakeTestLake(appId, sharedFrom int64, isShared int64) *csipv20221121.UserSecurityLakeInfo {
	return &csipv20221121.UserSecurityLakeInfo{
		AppID:          csipSecurityLakeInt64(appId),
		Uin:            csipSecurityLakeStr("100000000001"),
		NickName:       csipSecurityLakeStr("tf-example"),
		NodeName:       csipSecurityLakeStr("default"),
		LogIngestion:   csipSecurityLakeInt64(10),
		LogStorage:     csipSecurityLakeInt64(20),
		IsShared:       csipSecurityLakeInt64(isShared),
		IsSelfBuy:      csipSecurityLakeInt64(2),
		ShareFromAppID: csipSecurityLakeInt64(sharedFrom),
		IsIsolating:    csipSecurityLakeBool(false),
		IsDataCleaning: csipSecurityLakeBool(false),
		CloudType:      csipSecurityLakeInt64(1),
	}
}

func csipSecurityLakeBool(v bool) *bool { return &v }

// csipSecurityLakeTestLakes builds the security lake list the cloud reports.
func csipSecurityLakeTestLakes() []*csipv20221121.UserSecurityLakeInfo {
	return []*csipv20221121.UserSecurityLakeInfo{
		csipSecurityLakeTestLake(csipSecurityLakeTestSharedApp, 0, 1),
		csipSecurityLakeTestLake(csipSecurityLakeTestOtherApp, 0, 2),
	}
}

// csipSecurityLakeTestMemberSet builds the member_id set.
func csipSecurityLakeTestMemberSet() types.Set {
	return types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(csipSecurityLakeTestMemberId),
	})
}

// csipSecurityLakeTestSharedAppSet builds the shared_app_id_list set.
func csipSecurityLakeTestSharedAppSet() types.Set {
	return types.SetValueMust(types.Int64Type, []attr.Value{
		types.Int64Value(csipSecurityLakeTestSharedApp),
	})
}

// csipSecurityLakeTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit value (null where unset).
func csipSecurityLakeTestModel() svcsip.CsipDisableShareSecurityLakeResourceModel {
	return svcsip.CsipDisableShareSecurityLakeResourceModel{
		Id:              types.StringValue(csipSecurityLakeTestImportId),
		MemberId:        csipSecurityLakeTestMemberSet(),
		SharedAppIdList: csipSecurityLakeTestSharedAppSet(),
	}
}

// csipSecurityLakeTestCreatePlan is the plan of a real CREATE: the Computed
// `id` is UNKNOWN there (the framework marks a config-null top-level Computed
// attribute unknown); Create mints it with fwHelper.BuildToken().
func csipSecurityLakeTestCreatePlan() svcsip.CsipDisableShareSecurityLakeResourceModel {
	m := csipSecurityLakeTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCsipSecurityLakeSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipSecurityLakeSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipSecurityLakeDescribe stubs DescribeUserSecurityLakeInfoList with the
// given items (nil = the cloud answers without any security lake, which the
// service layer turns into fwHelper.ErrNotFound).
func stubCsipSecurityLakeDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, lakes []*csipv20221121.UserSecurityLakeInfo) {
	patches.ApplyMethodFunc(csipClient, "DescribeUserSecurityLakeInfoList", func(request *csipv20221121.DescribeUserSecurityLakeInfoListRequest) (*csipv20221121.DescribeUserSecurityLakeInfoListResponse, error) {
		return &csipv20221121.DescribeUserSecurityLakeInfoListResponse{Response: &csipv20221121.DescribeUserSecurityLakeInfoListResponseParams{
			List:      lakes,
			Count:     csipSecurityLakeInt64(int64(len(lakes))),
			RequestId: csipSecurityLakeStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipSecurityLakeModify stubs ModifyEnableShareSecurityLake and captures
// its request.
func stubCsipSecurityLakeModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyEnableShareSecurityLakeRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyEnableShareSecurityLake", func(request *csipv20221121.ModifyEnableShareSecurityLakeRequest) (*csipv20221121.ModifyEnableShareSecurityLakeResponse, error) {
		*captured = request

		return &csipv20221121.ModifyEnableShareSecurityLakeResponse{Response: &csipv20221121.ModifyEnableShareSecurityLakeResponseParams{
			Result:    csipSecurityLakeInt64(0),
			Msg:       csipSecurityLakeStr("success"),
			RequestId: csipSecurityLakeStr("fake-request-id"),
		}}, nil
	})
}

// csipSecurityLakeTestContext wires the resource to a configured client.
type csipSecurityLakeTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipSecurityLakeTestContext(t *testing.T) *csipSecurityLakeTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipDisableShareSecurityLakeResource()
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

	return &csipSecurityLakeTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipSecurityLakeTestContext) plan(t *testing.T, m svcsip.CsipDisableShareSecurityLakeResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipSecurityLakeTestContext) state(t *testing.T, m svcsip.CsipDisableShareSecurityLakeResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipDisableShareSecurityLakeSchemaHasNoLocator verifies the form-B
// configuration exposes no locator attribute.
func TestCsipDisableShareSecurityLakeSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipSecurityLakeTestContext(t)

	if _, ok := ctx.schema.Attributes["member_id"]; !ok {
		t.Error("the member_id attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["shared_app_id_list"]; !ok {
		t.Error("the shared_app_id_list attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
}

// TestCsipDisableShareSecurityLakeCreateSuccess verifies Create mints the
// state id with fwHelper.BuildToken(), sends the configuration through the
// write API and keeps the configured values.
func TestCsipDisableShareSecurityLakeCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyEnableShareSecurityLakeRequest
	stubCsipSecurityLakeModify(patches, csipClient, &captured)
	stubCsipSecurityLakeDescribe(patches, csipClient, csipSecurityLakeTestLakes())

	model := csipSecurityLakeTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyEnableShareSecurityLake request is nil")
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipSecurityLakeTestMemberId {
		t.Errorf("request member_id = %v, want %q", captured.MemberId, csipSecurityLakeTestMemberId)
	}
	if len(captured.SharedAppIDList) != 1 || captured.SharedAppIDList[0] == nil || *captured.SharedAppIDList[0] != csipSecurityLakeTestSharedApp {
		t.Errorf("request shared_app_id_list = %v, want %d", captured.SharedAppIDList, csipSecurityLakeTestSharedApp)
	}

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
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
	if minted == csipSecurityLakeTestImportId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if !got.MemberId.Equal(csipSecurityLakeTestMemberSet()) {
		t.Errorf("member_id = %v, want the configured value", got.MemberId)
	}
	if !got.SharedAppIdList.Equal(csipSecurityLakeTestSharedAppSet()) {
		t.Errorf("shared_app_id_list = %v, want the configured value", got.SharedAppIdList)
	}
}

// TestCsipDisableShareSecurityLakeCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCsipDisableShareSecurityLakeCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)
	stubCsipSecurityLakeDescribe(patches, csipClient, csipSecurityLakeTestLakes())
	patches.ApplyMethodFunc(csipClient, "ModifyEnableShareSecurityLake", func(request *csipv20221121.ModifyEnableShareSecurityLakeRequest) (*csipv20221121.ModifyEnableShareSecurityLakeResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipSecurityLakeTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipDisableShareSecurityLakeReadSuccess verifies Read sends the
// configured member ids and keeps the configured values.
func TestCsipDisableShareSecurityLakeReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)

	var captured *csipv20221121.DescribeUserSecurityLakeInfoListRequest
	patches.ApplyMethodFunc(csipClient, "DescribeUserSecurityLakeInfoList", func(request *csipv20221121.DescribeUserSecurityLakeInfoListRequest) (*csipv20221121.DescribeUserSecurityLakeInfoListResponse, error) {
		captured = request
		return &csipv20221121.DescribeUserSecurityLakeInfoListResponse{Response: &csipv20221121.DescribeUserSecurityLakeInfoListResponseParams{
			List:      csipSecurityLakeTestLakes(),
			RequestId: csipSecurityLakeStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSecurityLakeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if captured == nil {
		t.Fatal("DescribeUserSecurityLakeInfoList request is nil")
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipSecurityLakeTestMemberId {
		t.Errorf("request member_id = %v, want %q", captured.MemberId, csipSecurityLakeTestMemberId)
	}

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipSecurityLakeTestImportId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipSecurityLakeTestImportId)
	}
	if !got.MemberId.Equal(csipSecurityLakeTestMemberSet()) {
		t.Errorf("member_id = %v, want the configured value", got.MemberId)
	}
	if !got.SharedAppIdList.Equal(csipSecurityLakeTestSharedAppSet()) {
		t.Errorf("shared_app_id_list = %v, want the configured value", got.SharedAppIdList)
	}
}

// TestCsipDisableShareSecurityLakeReadNotFound verifies that a describe answer
// without any security lake (fwHelper.ErrNotFound) drops the resource from
// state.
func TestCsipDisableShareSecurityLakeReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)
	stubCsipSecurityLakeDescribe(patches, csipClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSecurityLakeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipDisableShareSecurityLakeReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipDisableShareSecurityLakeReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeUserSecurityLakeInfoList", func(request *csipv20221121.DescribeUserSecurityLakeInfoListRequest) (*csipv20221121.DescribeUserSecurityLakeInfoListResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSecurityLakeTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipDisableShareSecurityLakeUpdateSuccess verifies Update shares the
// write path and keeps the (imported) id of the existing state — never mints
// a new one.
func TestCsipDisableShareSecurityLakeUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyEnableShareSecurityLakeRequest
	stubCsipSecurityLakeModify(patches, csipClient, &captured)
	stubCsipSecurityLakeDescribe(patches, csipClient, csipSecurityLakeTestLakes())

	planned := csipSecurityLakeTestModel()
	planned.MemberId = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(csipSecurityLakeTestMemberId),
		types.StringValue(csipSecurityLakeTestOtherMem),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipSecurityLakeTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyEnableShareSecurityLake request is nil")
	}

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipSecurityLakeTestImportId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipSecurityLakeTestImportId)
	}
	if !got.MemberId.Equal(planned.MemberId) {
		t.Errorf("member_id = %v, want the planned value", got.MemberId)
	}
}

// TestCsipDisableShareSecurityLakeUpdateKeepsPlannedValues verifies the apply
// path keeps every KNOWN planned value verbatim even when the read-back
// reports different security lake items (plan-equality).
func TestCsipDisableShareSecurityLakeUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyEnableShareSecurityLakeRequest
	stubCsipSecurityLakeModify(patches, csipClient, &captured)
	stubCsipSecurityLakeDescribe(patches, csipClient, csipSecurityLakeTestLakes())

	planned := csipSecurityLakeTestModel()
	planned.SharedAppIdList = types.SetValueMust(types.Int64Type, []attr.Value{
		types.Int64Value(csipSecurityLakeTestOtherApp),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipSecurityLakeTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.SharedAppIDList) != 1 || captured.SharedAppIDList[0] == nil || *captured.SharedAppIDList[0] != csipSecurityLakeTestOtherApp {
		t.Errorf("request shared_app_id_list = %v, want %d", captured.SharedAppIDList, csipSecurityLakeTestOtherApp)
	}

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.SharedAppIdList.Equal(planned.SharedAppIdList) {
		t.Errorf("shared_app_id_list = %v, want the planned value", got.SharedAppIdList)
	}
}

// TestCsipDisableShareSecurityLakeUpdateKeepsOmittedOptionNull verifies an
// omitted optional configuration stays null in the state and is not sent to
// the write API.
func TestCsipDisableShareSecurityLakeUpdateKeepsOmittedOptionNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSecurityLakeTestContext(t)
	csipClient := patchCsipSecurityLakeSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyEnableShareSecurityLakeRequest
	stubCsipSecurityLakeModify(patches, csipClient, &captured)
	stubCsipSecurityLakeDescribe(patches, csipClient, csipSecurityLakeTestLakes())

	planned := csipSecurityLakeTestModel()
	planned.SharedAppIdList = types.SetNull(types.Int64Type)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSecurityLakeTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipSecurityLakeTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyEnableShareSecurityLake request is nil")
	}
	if captured.SharedAppIDList != nil {
		t.Errorf("request shared_app_id_list = %v, want it omitted from the request (planned null)", captured.SharedAppIDList)
	}

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.SharedAppIdList.IsNull() {
		t.Errorf("shared_app_id_list = %v, want it to stay null", got.SharedAppIdList)
	}
}

// TestCsipDisableShareSecurityLakeDeleteIsNoop verifies Delete calls no API:
// the account-level configuration is not reset by destroying the resource.
func TestCsipDisableShareSecurityLakeDeleteIsNoop(t *testing.T) {
	ctx := newCsipSecurityLakeTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipSecurityLakeTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipSecurityLake drives ImportState with the given id and returns
// whether it failed plus the id written into state ("" when it failed).
func importCsipSecurityLake(t *testing.T, ctx *csipSecurityLakeTestContext, id string) (bool, string) {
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

	var got svcsip.CsipDisableShareSecurityLakeResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipDisableShareSecurityLakeImportAcceptsAnyNonEmptyId verifies the id of
// a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is.
func TestCsipDisableShareSecurityLakeImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipSecurityLakeTestContext(t)

	for _, id := range []string{csipSecurityLakeTestImportId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipSecurityLake(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipDisableShareSecurityLakeImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipDisableShareSecurityLakeImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipSecurityLakeTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipSecurityLake(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
