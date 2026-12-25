// Unit tests for the account-level organization auto share configuration
// resource (form B: no locator, Create mints the state id, Delete is a
// no-op). Gomonkey stubbed style — no real cloud credentials, no TF_ACC.
package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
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
	csipOrgAutoShareTestId            = "imported-id"
	csipOrgAutoShareTestInvalidReason = "OWNER_NOT_ADMIN"
)

func csipOrgAutoShareStr(v string) *string { return &v }

func csipOrgAutoShareInt64(v int64) *int64 { return &v }

func csipOrgAutoShareBool(v bool) *bool { return &v }

// csipOrgAutoShareTestDescribeParams builds the configuration the cloud
// reports for a saved configuration.
func csipOrgAutoShareTestDescribeParams() *csipv20221121.DescribeOrganizationAutoShareConfigResponseParams {
	return &csipv20221121.DescribeOrganizationAutoShareConfigResponseParams{
		Enabled:               csipOrgAutoShareBool(true),
		OwnerAppID:            csipOrgAutoShareInt64(1302114615),
		OwnerInvalidReason:    csipOrgAutoShareStr(csipOrgAutoShareTestInvalidReason),
		OwnerManageAllMembers: csipOrgAutoShareBool(true),
		AccountScope:          csipOrgAutoShareStr("ALL"),
		ModuleList: []*csipv20221121.AutoShareModule{
			{Module: csipOrgAutoShareStr("AKSK"), Enabled: csipOrgAutoShareBool(true)},
			{Module: csipOrgAutoShareStr("DNS"), Enabled: csipOrgAutoShareBool(true)},
		},
	}
}

// csipOrgAutoShareTestModel builds the terraform model used for plan/state.
// Every attribute carries an EXPLICIT TYPED value or null — the raw zero
// value breaks tfsdk Plan/State reflection with "Value Conversion Error".
func csipOrgAutoShareTestModel() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	return svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:                    types.StringValue(csipOrgAutoShareTestId),
		Enabled:               types.BoolValue(true),
		OwnerAppID:            types.Int64Value(1302114615),
		AccountScope:          types.StringValue("ALL"),
		ModuleList:            csipOrgAutoShareTestModuleList(),
		OwnerManageAllMembers: types.BoolNull(),
		OwnerInvalidReason:    types.StringNull(),
	}
}

func csipOrgAutoShareTestModuleList() types.List {
	list, _ := types.ListValueFrom(context.Background(), types.StringType, []string{"AKSK", "DNS"})

	return list
}

// csipOrgAutoShareTestCreatePlan is the plan of a real CREATE: the Computed
// owner status signals are UNKNOWN there — the framework marks a config-null
// top-level Computed attribute unknown — so the apply path must resolve
// them; the `id` is minted by Create itself with fwHelper.BuildToken(), not
// by the read-back.
func csipOrgAutoShareTestCreatePlan() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	m := csipOrgAutoShareTestModel()
	m.Id = types.StringUnknown()
	m.OwnerManageAllMembers = types.BoolUnknown()
	m.OwnerInvalidReason = types.StringUnknown()

	return m
}

// csipOrgAutoShareTestUpdatePlan is the plan of a real UPDATE: the config
// leaves the computed owner signals out, so the framework plans them UNKNOWN
// (no UseStateForUnknown by default); `id` keeps its prior state value.
func csipOrgAutoShareTestUpdatePlan() svcsip.CsipOrganizationAutoShareConfigResourceModel {
	m := csipOrgAutoShareTestModel()
	m.OwnerManageAllMembers = types.BoolUnknown()
	m.OwnerInvalidReason = types.StringUnknown()

	return m
}

// patchCsipOrgAutoShareSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipOrgAutoShareSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipOrgAutoShareDescribe stubs the describe API with the given params;
// passing nil params makes the stub return an UNSAVED configuration (all
// response fields nil), which the service layer turns into
// fwHelper.ErrNotFound.
func stubCsipOrgAutoShareDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, params *csipv20221121.DescribeOrganizationAutoShareConfigResponseParams) {
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationAutoShareConfig", func(request *csipv20221121.DescribeOrganizationAutoShareConfigRequest) (*csipv20221121.DescribeOrganizationAutoShareConfigResponse, error) {
		if params == nil {
			return &csipv20221121.DescribeOrganizationAutoShareConfigResponse{
				Response: &csipv20221121.DescribeOrganizationAutoShareConfigResponseParams{},
			}, nil
		}

		return &csipv20221121.DescribeOrganizationAutoShareConfigResponse{Response: params}, nil
	})
}

// stubCsipOrgAutoShareModify stubs the write API and captures its request.
func stubCsipOrgAutoShareModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyOrganizationAutoShareConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyOrganizationAutoShareConfig", func(request *csipv20221121.ModifyOrganizationAutoShareConfigRequest) (*csipv20221121.ModifyOrganizationAutoShareConfigResponse, error) {
		*captured = request

		return &csipv20221121.ModifyOrganizationAutoShareConfigResponse{Response: &csipv20221121.ModifyOrganizationAutoShareConfigResponseParams{
			Result: csipOrgAutoShareInt64(0),
			Msg:    csipOrgAutoShareStr("success"),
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

// TestCsipOrgAutoShareSchemaHasNoLocator verifies a form-B configuration
// exposes no locator attribute (its APIs take none).
func TestCsipOrgAutoShareSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
}

// TestCsipOrgAutoShareCreateSuccess verifies Create mints the state id with
// fwHelper.BuildToken() (never a fixed constant, never a cloud response),
// sends the configuration through the write API and records the
// cloud-reported owner signals.
func TestCsipOrgAutoShareCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	// real sequence: the pre-create describe sees NO saved configuration yet
	// (unsaved shape => fwHelper.ErrNotFound), the apply read-back after the
	// successful write sees the saved one
	describeCalls := 0
	patches.ApplyMethodFunc(csipClient, "DescribeOrganizationAutoShareConfig", func(request *csipv20221121.DescribeOrganizationAutoShareConfigRequest) (*csipv20221121.DescribeOrganizationAutoShareConfigResponse, error) {
		describeCalls++
		if describeCalls == 1 {
			return &csipv20221121.DescribeOrganizationAutoShareConfigResponse{
				Response: &csipv20221121.DescribeOrganizationAutoShareConfigResponseParams{},
			}, nil
		}

		return &csipv20221121.DescribeOrganizationAutoShareConfigResponse{Response: csipOrgAutoShareTestDescribeParams()}, nil
	})

	model := csipOrgAutoShareTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an unsaved configuration: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("ModifyOrganizationAutoShareConfig request is nil")
	}
	if captured.Enabled == nil || !*captured.Enabled {
		t.Error("request Enabled must be the planned true")
	}
	if captured.OwnerAppID == nil || *captured.OwnerAppID != 1302114615 {
		t.Errorf("request OwnerAppID = %v, want 1302114615", captured.OwnerAppID)
	}
	if captured.AccountScope == nil || *captured.AccountScope != "ALL" {
		t.Errorf("request AccountScope = %v, want ALL", captured.AccountScope)
	}
	if len(captured.ModuleList) != 2 || *captured.ModuleList[0] != "AKSK" || *captured.ModuleList[1] != "DNS" {
		t.Errorf("request ModuleList = %v, want [AKSK DNS]", captured.ModuleList)
	}

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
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
	if minted == csipOrgAutoShareTestId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if got.OwnerManageAllMembers.ValueBool() != true {
		t.Errorf("owner_manage_all_members = %t, want the cloud-reported true", got.OwnerManageAllMembers.ValueBool())
	}
	if got.OwnerInvalidReason.ValueString() != csipOrgAutoShareTestInvalidReason {
		t.Errorf("owner_invalid_reason = %q, want the cloud-reported %q", got.OwnerInvalidReason.ValueString(), csipOrgAutoShareTestInvalidReason)
	}
}

// TestCsipOrgAutoShareCreateWarnsWhenSaved verifies the pre-create check
// warns (without failing) when the configuration was already saved.
func TestCsipOrgAutoShareCreateWarnsWhenSaved(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	stubCsipOrgAutoShareDescribe(patches, csipClient, csipOrgAutoShareTestDescribeParams())

	model := csipOrgAutoShareTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when the configuration was already saved")
	}
}

// TestCsipOrgAutoShareCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestCsipOrgAutoShareCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	// the pre-create describe sees no saved configuration; the write fails
	// before any read-back happens
	stubCsipOrgAutoShareDescribe(patches, csipClient, nil)
	patches.ApplyMethodFunc(csipClient, "ModifyOrganizationAutoShareConfig", func(request *csipv20221121.ModifyOrganizationAutoShareConfigRequest) (*csipv20221121.ModifyOrganizationAutoShareConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipOrgAutoShareTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipOrgAutoShareReadSuccess verifies Read needs no id-derived request
// field and fills an imported (all-null) object from the cloud.
func TestCsipOrgAutoShareReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	stubCsipOrgAutoShareDescribe(patches, csipClient, csipOrgAutoShareTestDescribeParams())

	imported := svcsip.CsipOrganizationAutoShareConfigResourceModel{
		Id:                    types.StringValue(csipOrgAutoShareTestId),
		Enabled:               types.BoolNull(),
		OwnerAppID:            types.Int64Null(),
		AccountScope:          types.StringNull(),
		ModuleList:            types.ListNull(types.StringType),
		OwnerManageAllMembers: types.BoolNull(),
		OwnerInvalidReason:    types.StringNull(),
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
	if got.Id.ValueString() != csipOrgAutoShareTestId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipOrgAutoShareTestId)
	}
	if !got.Enabled.ValueBool() {
		t.Errorf("enabled = %t, want the cloud value true", got.Enabled.ValueBool())
	}
	if got.OwnerAppID.ValueInt64() != 1302114615 {
		t.Errorf("owner_app_id = %d, want the cloud value 1302114615", got.OwnerAppID.ValueInt64())
	}
	if got.AccountScope.ValueString() != "ALL" {
		t.Errorf("account_scope = %q, want the cloud value ALL", got.AccountScope.ValueString())
	}
	modules := []string{}
	if diags := got.ModuleList.ElementsAs(context.Background(), &modules, false); diags.HasError() {
		t.Fatalf("failed to decode module_list: %v", diags.Errors())
	}
	if len(modules) != 2 || modules[0] != "AKSK" || modules[1] != "DNS" {
		t.Errorf("module_list = %v, want the cloud value [AKSK DNS]", modules)
	}
	if got.OwnerManageAllMembers.ValueBool() != true {
		t.Errorf("owner_manage_all_members = %t, want the cloud value true", got.OwnerManageAllMembers.ValueBool())
	}
	if got.OwnerInvalidReason.ValueString() != csipOrgAutoShareTestInvalidReason {
		t.Errorf("owner_invalid_reason = %q, want the cloud value %q", got.OwnerInvalidReason.ValueString(), csipOrgAutoShareTestInvalidReason)
	}
}

// TestCsipOrgAutoShareReadRecordsDrift verifies Read records the CLOUD value
// when it differs from the state (refresh semantics: drift becomes visible
// in the next plan).
func TestCsipOrgAutoShareReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	drifted := csipOrgAutoShareTestDescribeParams()
	drifted.Enabled = csipOrgAutoShareBool(false)
	drifted.OwnerAppID = csipOrgAutoShareInt64(999)
	drifted.AccountScope = csipOrgAutoShareStr("ADMIN")
	drifted.ModuleList = []*csipv20221121.AutoShareModule{{Module: csipOrgAutoShareStr("CWP"), Enabled: csipOrgAutoShareBool(true)}}
	stubCsipOrgAutoShareDescribe(patches, csipClient, drifted)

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
	if got.Enabled.ValueBool() != false {
		t.Errorf("enabled = %t, want the drifted cloud value false", got.Enabled.ValueBool())
	}
	if got.OwnerAppID.ValueInt64() != 999 {
		t.Errorf("owner_app_id = %d, want the drifted cloud value 999", got.OwnerAppID.ValueInt64())
	}
	if got.AccountScope.ValueString() != "ADMIN" {
		t.Errorf("account_scope = %q, want the drifted cloud value ADMIN", got.AccountScope.ValueString())
	}
	modules := []string{}
	if diags := got.ModuleList.ElementsAs(context.Background(), &modules, false); diags.HasError() {
		t.Fatalf("failed to decode module_list: %v", diags.Errors())
	}
	if len(modules) != 1 || modules[0] != "CWP" {
		t.Errorf("module_list = %v, want the drifted cloud value [CWP]", modules)
	}
}

// TestCsipOrgAutoShareReadNotFound verifies that a describe answer without a
// saved configuration (fwHelper.ErrNotFound) drops the resource from state.
func TestCsipOrgAutoShareReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)
	stubCsipOrgAutoShareDescribe(patches, csipClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipOrgAutoShareTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipOrgAutoShareTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipOrgAutoShareReadApiError verifies a describe failure surfaces as
// an error diagnostic and keeps the state.
func TestCsipOrgAutoShareReadApiError(t *testing.T) {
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

// TestCsipOrgAutoShareUpdateSuccess verifies Update shares the write path
// and keeps the (imported) id of the existing state — never mints a new one.
func TestCsipOrgAutoShareUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)
	stubCsipOrgAutoShareDescribe(patches, csipClient, csipOrgAutoShareTestDescribeParams())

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
	if got.Id.ValueString() != csipOrgAutoShareTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipOrgAutoShareTestId)
	}
}

// TestCsipOrgAutoShareUpdateKeepsPlannedValues verifies the apply path keeps
// every KNOWN planned value verbatim even when the read-back reports a
// different one (plan-equality: Terraform core fails the apply with
// "inconsistent result after apply" otherwise). The computed owner signals
// are UNKNOWN in the plan and adopt the cloud read-back.
func TestCsipOrgAutoShareUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOrgAutoShareTestContext(t)
	csipClient := patchCsipOrgAutoShareSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyOrganizationAutoShareConfigRequest
	stubCsipOrgAutoShareModify(patches, csipClient, &captured)

	normalized := csipOrgAutoShareTestDescribeParams()
	normalized.OwnerManageAllMembers = csipOrgAutoShareBool(false)
	normalized.OwnerInvalidReason = csipOrgAutoShareStr("OWNER_LEFT_ORGANIZATION")
	stubCsipOrgAutoShareDescribe(patches, csipClient, normalized)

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

	var got svcsip.CsipOrganizationAutoShareConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Enabled.ValueBool() != true {
		t.Errorf("enabled = %t, want the planned value true (never the diverging cloud value)", got.Enabled.ValueBool())
	}
	if got.OwnerManageAllMembers.ValueBool() != false {
		t.Errorf("owner_manage_all_members = %t, want the cloud-reported false (planned unknown)", got.OwnerManageAllMembers.ValueBool())
	}
	if got.OwnerInvalidReason.ValueString() != "OWNER_LEFT_ORGANIZATION" {
		t.Errorf("owner_invalid_reason = %q, want the cloud-reported value (planned unknown)", got.OwnerInvalidReason.ValueString())
	}
}

// TestCsipOrgAutoShareDeleteIsNoop verifies Delete calls no API: the
// account-level configuration is not reset by destroying the resource.
func TestCsipOrgAutoShareDeleteIsNoop(t *testing.T) {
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

// TestCsipOrgAutoShareImportAcceptsAnyNonEmptyId verifies the id of a form-B
// configuration carries no cloud meaning: any non-empty string is taken
// as-is (no particular value is required).
func TestCsipOrgAutoShareImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	for _, id := range []string{csipOrgAutoShareTestId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipOrgAutoShare(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipOrgAutoShareImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipOrgAutoShareImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipOrgAutoShareTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipOrgAutoShare(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
