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
	csipOrgAutoShareTestAccountScope = "ALL"
	csipOrgAutoShareTestImportedId   = "imported-id"
)

func csipOrgAutoShareStr(v string) *string { return &v }

func csipOrgAutoShareInt64(v int64) *int64 { return &v }

func csipOrgAutoShareBool(v bool) *bool { return &v }

// csipOrgAutoShareTestModules builds the module configuration the cloud
// reports: two enabled billing modules plus one disabled module.
func csipOrgAutoShareTestModules() []*csipv20221121.AutoShareModule {
	return []*csipv20221121.AutoShareModule{
		{Module: csipOrgAutoShareStr("AKSK"), Enabled: csipOrgAutoShareBool(true)},
		{Module: csipOrgAutoShareStr("DNS"), Enabled: csipOrgAutoShareBool(true)},
		{Module: csipOrgAutoShareStr("CWP"), Enabled: csipOrgAutoShareBool(false)},
	}
}

// csipOrgAutoShareTestModel builds the terraform model used for plan/state.
// Every field carries an explicit typed value; unset ones carry typed nulls.
func csipOrgAutoShareTestModel() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	return svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:           types.StringValue(csipOrgAutoShareTestImportedId),
		Enabled:      types.BoolValue(true),
		OwnerAppId:   types.Int64Value(1302114615),
		AccountScope: types.StringValue(csipOrgAutoShareTestAccountScope),
		ModuleList:   types.SetValueMust(types.StringType, []attr.Value{types.StringValue("AKSK"), types.StringValue("DNS")}),
	}
}

// csipOrgAutoShareTestCreatePlan mirrors a real CREATE: the provider-minted id
// is unknown; the Optional+Computed attributes are unknown because the
// framework marks config-null computed attributes unknown.
func csipOrgAutoShareTestCreatePlan() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	return svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:           types.StringUnknown(),
		Enabled:      types.BoolValue(true),
		OwnerAppId:   types.Int64Unknown(),
		AccountScope: types.StringUnknown(),
		ModuleList:   types.SetUnknown(types.StringType),
	}
}

// csipOrgAutoShareTestUpdatePlan mirrors a real UPDATE of the enabled switch:
// the config leaves the Optional+Computed attributes out, so they plan
// unknown; the id keeps its prior state value.
func csipOrgAutoShareTestUpdatePlan() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	return svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:           types.StringValue(csipOrgAutoShareTestImportedId),
		Enabled:      types.BoolValue(true),
		OwnerAppId:   types.Int64Unknown(),
		AccountScope: types.StringUnknown(),
		ModuleList:   types.SetUnknown(types.StringType),
	}
}

// patchCsipOrgAutoShareSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipOrgAutoShareSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipOrgAutoShareDescribe stubs the describe API with the given enabled
// flag and account scope.
func stubCsipOrgAutoShareDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, enabled bool, accountScope string, modules []*csipv20221121.AutoShareModule) {
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationAutoShareConfig", func(request *csipv20221121.DescribeOrganizationAutoShareConfigRequest) (*csipv20221121.DescribeOrganizationAutoShareConfigResponse, error) {
		return &csipv20221121.DescribeOrganizationAutoShareConfigResponse{Response: &csipv20221121.DescribeOrganizationAutoShareConfigResponseParams{
			Enabled:      csipOrgAutoShareBool(enabled),
			OwnerAppID:   csipOrgAutoShareInt64(1302114615),
			AccountScope: csipOrgAutoShareStr(accountScope),
			ModuleList:   modules,
			RequestId:    csipOrgAutoShareStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipOrgAutoShareModify stubs the write API and captures its request.
func stubCsipOrgAutoShareModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyOrganizationAutoShareConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyOrganizationAutoShareConfig", func(request *csipv20221121.ModifyOrganizationAutoShareConfigRequest) (*csipv20221121.ModifyOrganizationAutoShareConfigResponse, error) {
		*captured = request

		return &csipv20221121.ModifyOrganizationAutoShareConfigResponse{Response: &csipv20221121.ModifyOrganizationAutoShareConfigResponseParams{
			Result:    csipOrgAutoShareInt64(0),
			Msg:       csipOrgAutoShareStr("success"),
			RequestId: csipOrgAutoShareStr("fake-request-id"),
		}}, nil
	})
}

// csipOrgAutoShareTestContext wires the resource to a configured client.
type csipOrgAutoShareTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipOrgAutoShareTestContext(t *testing.T) *csipOrgAutoShareTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipOrganizationAutoShareConfigResource()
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

	return &csipOrgAutoShareTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipOrgAutoShareTestContext) plan(t *testing.T, m svcsip.CsipOrganizationAutoShareConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipOrgAutoShareTestContext) state(t *testing.T, m svcsip.CsipOrganizationAutoShareConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipOrganizationAutoShareConfigSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute and declares the expected schema.
func TestCsipOrganizationAutoShareConfigSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	for _, name := range []string{"enabled", "owner_app_id", "account_scope", "module_list", "id"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("attribute %q is missing", name)
		}
	}
	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
}

// TestCsipOrganizationAutoShareConfigCreateSuccess verifies Create mints the
// state id, sends the configuration through the write API and records the
// cloud-reported values.
func TestCsipOrganizationAutoShareConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	// an untouched configuration (empty account scope): no pre-create warning
	stubCsipOrgAutoShareDescribe(patches, csipClient, false, "", nil)

	model := csipOrgAutoShareTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an untouched configuration: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("ModifyOrganizationAutoShareConfig request is nil")
	}
	if captured.Enabled == nil || !*captured.Enabled {
		t.Errorf("request Enabled = %v, want true", captured.Enabled)
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipOrgAutoShareTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
}

// TestCsipOrganizationAutoShareConfigCreateWarnsWhenSaved verifies the
// pre-create check warns (without failing) when a configuration was already
// saved.
func TestCsipOrganizationAutoShareConfigCreateWarnsWhenSaved(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	stubCsipOrgAutoShareDescribe(patches, csipClient, true, csipOrgAutoShareTestAccountScope, csipOrgAutoShareTestModules())

	model := csipOrgAutoShareTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when the configuration was already saved")
	}
}

// TestCsipOrganizationAutoShareConfigCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCsipOrganizationAutoShareConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	stubCsipOrgAutoShareDescribe(patches, csipClient, false, "", nil)
	patches.ApplyMethodFunc(csipClient, "ModifyOrganizationAutoShareConfig", func(request *csipv20221121.ModifyOrganizationAutoShareConfigRequest) (*csipv20221121.ModifyOrganizationAutoShareConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipOrgAutoShareTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipOrganizationAutoShareConfigReadSuccess verifies Read needs no
// id-derived request field and fills an imported (all-null) object from the
// cloud.
func TestCsipOrganizationAutoShareConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	stubCsipOrgAutoShareDescribe(patches, csipClient, true, csipOrgAutoShareTestAccountScope, csipOrgAutoShareTestModules())

	imported := svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:           types.StringValue(csipOrgAutoShareTestImportedId),
		Enabled:      types.BoolNull(),
		OwnerAppId:   types.Int64Null(),
		AccountScope: types.StringNull(),
		ModuleList:   types.SetNull(types.StringType),
	}
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipOrgAutoShareTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipOrgAutoShareTestImportedId)
	}
	if got.AccountScope.ValueString() != csipOrgAutoShareTestAccountScope {
		t.Errorf("account_scope = %q, want %q", got.AccountScope.ValueString(), csipOrgAutoShareTestAccountScope)
	}
}

// TestCsipOrganizationAutoShareConfigReadRecordsDrift verifies Read records
// the cloud value when it differs from the state.
func TestCsipOrganizationAutoShareConfigReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	stubCsipOrgAutoShareDescribe(patches, csipClient, false, "ADMIN", csipOrgAutoShareTestModules())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipOrgAutoShareTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AccountScope.ValueString() != "ADMIN" {
		t.Errorf("account_scope = %q, want the drifted cloud value %q", got.AccountScope.ValueString(), "ADMIN")
	}
}

// TestCsipOrganizationAutoShareConfigReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipOrganizationAutoShareConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationAutoShareConfig", func(request *csipv20221121.DescribeOrganizationAutoShareConfigRequest) (*csipv20221121.DescribeOrganizationAutoShareConfigResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipOrgAutoShareTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipOrganizationAutoShareConfigUpdateSuccess verifies Update shares the
// write path and keeps the (imported) id of the existing state.
func TestCsipOrganizationAutoShareConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	stubCsipOrgAutoShareDescribe(patches, csipClient, true, csipOrgAutoShareTestAccountScope, csipOrgAutoShareTestModules())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipOrgAutoShareTestUpdatePlan()),
			State: ctx.state(t, csipOrgAutoShareTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyOrganizationAutoShareConfig request is nil")
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipOrgAutoShareTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipOrgAutoShareTestImportedId)
	}
}

// TestCsipOrganizationAutoShareConfigUpdateKeepsPlannedValues verifies the
// apply path keeps every known planned value verbatim even when the read-back
// reports a different one.
func TestCsipOrganizationAutoShareConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)

	planned := svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:           types.StringValue(csipOrgAutoShareTestImportedId),
		Enabled:      types.BoolValue(true),
		OwnerAppId:   types.Int64Value(1302114615),
		AccountScope: types.StringValue(csipOrgAutoShareTestAccountScope),
		ModuleList:   types.SetValueMust(types.StringType, []attr.Value{types.StringValue("AKSK")}),
	}
	normalized := []*csipv20221121.AutoShareModule{
		{Module: csipOrgAutoShareStr("DNS"), Enabled: csipOrgAutoShareBool(true)},
	}
	stubCsipOrgAutoShareDescribe(patches, csipClient, true, csipOrgAutoShareTestAccountScope, normalized)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, csipOrgAutoShareTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var moduleNames []string
	if diags := got.ModuleList.ElementsAs(context.Background(), &moduleNames, false); diags.HasError() {
		t.Fatalf("failed to read module_list: %v", diags.Errors())
	}
	if len(moduleNames) != 1 || moduleNames[0] != "AKSK" {
		t.Errorf("module_list = %v, want the planned value kept verbatim", moduleNames)
	}
}

// TestCsipOrganizationAutoShareConfigUpdateDisabledOmitsDependentFields
// verifies that disabling the switch sends only Enabled=false: the API rejects
// the other fields in that case.
func TestCsipOrganizationAutoShareConfigUpdateDisabledOmitsDependentFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	stubCsipOrgAutoShareDescribe(patches, csipClient, false, csipOrgAutoShareTestAccountScope, csipOrgAutoShareTestModules())

	planned := csipOrgAutoShareTestModel()
	planned.Enabled = types.BoolValue(false)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, csipOrgAutoShareTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil || captured.Enabled == nil || *captured.Enabled {
		t.Fatalf("request Enabled = %v, want false", captured)
	}
	if captured.OwnerAppID != nil || captured.AccountScope != nil || captured.ModuleList != nil {
		t.Errorf("disabling must send only Enabled=false, got %+v", captured)
	}
}

// TestCsipOrganizationAutoShareConfigDeleteIsNoop verifies Delete calls no API:
// the account-level configuration is not reset by destroying the resource.
func TestCsipOrganizationAutoShareConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipOrgAutoShareTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipOrgAutoShare drives ImportState with the given id and returns
// whether it failed plus the id written into state ("" when it failed).
func importCsipOrgAutoShare(t *testing.T, ctx *csipOrgAutoShareTestContext, id string) (bool, string) {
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

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipOrganizationAutoShareConfigImportAcceptsAnyNonEmptyId verifies any
// non-empty import id is taken as-is.
func TestCsipOrganizationAutoShareConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	for _, id := range []string{csipOrgAutoShareTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipOrgAutoShare(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipOrganizationAutoShareConfigImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected.
func TestCsipOrganizationAutoShareConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipOrgAutoShare(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
