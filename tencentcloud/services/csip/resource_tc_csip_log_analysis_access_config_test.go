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
	csipLogAccessConfigTestMemberId   = "mem-12345"
	csipLogAccessConfigTestExpireTime = "2026-07-23 00:00:00"
	csipLogAccessConfigTestImportedId = "imported-id"
)

func csipLogAccessConfigStr(v string) *string { return &v }

// csipLogAccessConfigTestEntries builds the log access entries the cloud
// reports.
func csipLogAccessConfigTestEntries(expireTime string) []*csipv20221121.LogAccessSourceEntry {
	return []*csipv20221121.LogAccessSourceEntry{
		{LogExpireTime: csipLogAccessConfigStr(expireTime)},
	}
}

// csipLogAccessConfigTestMemberList builds the member_id list value.
func csipLogAccessConfigTestMemberList() types.List {
	list, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue(csipLogAccessConfigTestMemberId),
	})

	return list
}

// csipLogAccessConfigTestEntriesList builds the log_access_change_list value
// with the given log_expire_time leaf.
func csipLogAccessConfigTestEntriesList(expireTime types.String) types.List {
	list, _ := types.ListValue(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisAccessConfigLogAccessChangeListAttrTypes()}, []attr.Value{
		types.ObjectValueMust(svcsip.CsipLogAnalysisAccessConfigLogAccessChangeListAttrTypes(), map[string]attr.Value{
			"log_expire_time": expireTime,
		}),
	})

	return list
}

// csipLogAccessConfigTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value — the raw zero
// value breaks tfsdk Plan/State reflection.
func csipLogAccessConfigTestModel() svcsip.CsipLogAnalysisAccessConfigResourceModel {
	return svcsip.CsipLogAnalysisAccessConfigResourceModel{
		Id:                  types.StringValue(csipLogAccessConfigTestImportedId),
		MemberId:            csipLogAccessConfigTestMemberList(),
		LogAccessChangeList: csipLogAccessConfigTestEntriesList(types.StringValue(csipLogAccessConfigTestExpireTime)),
	}
}

// csipLogAccessConfigTestCreatePlan is the plan of a real CREATE: the Computed
// id and the computed list are UNKNOWN there.
func csipLogAccessConfigTestCreatePlan() svcsip.CsipLogAnalysisAccessConfigResourceModel {
	return svcsip.CsipLogAnalysisAccessConfigResourceModel{
		Id:       types.StringUnknown(),
		MemberId: csipLogAccessConfigTestMemberList(),
		LogAccessChangeList: csipLogAccessConfigTestEntriesList(
			types.StringValue(csipLogAccessConfigTestExpireTime),
		),
	}
}

// patchCsipLogAccessConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipLogAccessConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipLogAccessConfigDescribe stubs the describe API with the given
// entries (nil = the cloud answers without any configuration, which the service
// layer turns into fwHelper.ErrNotFound).
func stubCsipLogAccessConfigDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, entries []*csipv20221121.LogAccessSourceEntry) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessConfig", func(request *csipv20221121.DescribeLogAnalysisAccessConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessConfigResponse, error) {
		return &csipv20221121.DescribeLogAnalysisAccessConfigResponse{Response: &csipv20221121.DescribeLogAnalysisAccessConfigResponseParams{
			ActiveVersion:       csipLogAccessConfigInt64(2),
			ConfigLogAccessList: entries,
			RequestId:           csipLogAccessConfigStr("fake-request-id"),
		}}, nil
	})
}

func csipLogAccessConfigInt64(v int64) *int64 { return &v }

// stubCsipLogAccessConfigModify stubs the write API and captures its request.
func stubCsipLogAccessConfigModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisAccessConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessConfig", func(request *csipv20221121.ModifyLogAnalysisAccessConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessConfigResponse, error) {
		*captured = request

		return &csipv20221121.ModifyLogAnalysisAccessConfigResponse{Response: &csipv20221121.ModifyLogAnalysisAccessConfigResponseParams{
			ReturnCode:    csipLogAccessConfigInt64(0),
			ReturnMessage: csipLogAccessConfigStr("success"),
			RequestId:     csipLogAccessConfigStr("fake-request-id"),
		}}, nil
	})
}

// csipLogAccessConfigTestContext wires the resource to a configured client.
type csipLogAccessConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipLogAccessConfigTestContext(t *testing.T) *csipLogAccessConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisAccessConfigResource()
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

	return &csipLogAccessConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipLogAccessConfigTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisAccessConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipLogAccessConfigTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisAccessConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipLogAccessConfigSchemaHasNoLocator verifies a form-B configuration
// exposes no locator attribute.
func TestCsipLogAccessConfigSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipLogAccessConfigTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["member_id"]; !ok {
		t.Error("the member_id attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["log_access_change_list"]; !ok {
		t.Error("the log_access_change_list attribute is missing")
	}
}

// TestCsipLogAccessConfigCreateSuccess verifies Create mints the state id with
// fwHelper.BuildToken(), sends the configuration through the write API and
// records the cloud-reported values.
func TestCsipLogAccessConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessConfigRequest
	stubCsipLogAccessConfigModify(patches, csipClient, &captured)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries(csipLogAccessConfigTestExpireTime))

	model := csipLogAccessConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessConfig request is nil")
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipLogAccessConfigTestMemberId {
		t.Errorf("request MemberId = %+v, want [%s]", captured.MemberId, csipLogAccessConfigTestMemberId)
	}
	if len(captured.LogAccessChangeList) != 1 || captured.LogAccessChangeList[0] == nil ||
		captured.LogAccessChangeList[0].LogExpireTime == nil ||
		*captured.LogAccessChangeList[0].LogExpireTime != csipLogAccessConfigTestExpireTime {
		t.Errorf("request LogAccessChangeList = %+v, want one entry with %s", captured.LogAccessChangeList, csipLogAccessConfigTestExpireTime)
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipLogAccessConfigTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
}

// TestCsipLogAccessConfigCreateWarnsWhenExisting verifies the pre-create check
// warns (without failing) when the cloud already reports configuration entries.
func TestCsipLogAccessConfigCreateWarnsWhenExisting(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	var captured *csipv20221121.ModifyLogAnalysisAccessConfigRequest
	stubCsipLogAccessConfigModify(patches, csipClient, &captured)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries(csipLogAccessConfigTestExpireTime))

	model := csipLogAccessConfigTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when the configuration already exists")
	}
}

// TestCsipLogAccessConfigCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestCsipLogAccessConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	stubCsipLogAccessConfigDescribe(patches, csipClient, nil)
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisAccessConfig", func(request *csipv20221121.ModifyLogAnalysisAccessConfigRequest) (*csipv20221121.ModifyLogAnalysisAccessConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipLogAccessConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipLogAccessConfigReadSuccess verifies Read needs no id-derived request
// field and fills an imported (all-null) list from the cloud.
func TestCsipLogAccessConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries(csipLogAccessConfigTestExpireTime))

	imported := csipLogAccessConfigTestModel()
	imported.LogAccessChangeList = types.ListNull(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisAccessConfigLogAccessChangeListAttrTypes()})
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAccessConfigTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipLogAccessConfigTestImportedId)
	}
	if len(got.LogAccessChangeList.Elements()) != 1 {
		t.Fatalf("log_access_change_list = %v, want one cloud entry", got.LogAccessChangeList)
	}
	element, _ := got.LogAccessChangeList.Elements()[0].(types.Object)
	expireTime, _ := element.Attributes()["log_expire_time"].(types.String)
	if expireTime.ValueString() != csipLogAccessConfigTestExpireTime {
		t.Errorf("log_expire_time = %q, want the cloud value %q", expireTime.ValueString(), csipLogAccessConfigTestExpireTime)
	}
}

// TestCsipLogAccessConfigReadRecordsDrift verifies Read records the CLOUD value
// when it differs from the state.
func TestCsipLogAccessConfigReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries("2027-01-01 00:00:00"))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAccessConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	element, _ := got.LogAccessChangeList.Elements()[0].(types.Object)
	expireTime, _ := element.Attributes()["log_expire_time"].(types.String)
	if expireTime.ValueString() != "2027-01-01 00:00:00" {
		t.Errorf("log_expire_time = %q, want the drifted cloud value", expireTime.ValueString())
	}
}

// TestCsipLogAccessConfigReadNotFound verifies that a describe answer without
// any configuration object (fwHelper.ErrNotFound) drops the resource from state.
func TestCsipLogAccessConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	stubCsipLogAccessConfigDescribe(patches, csipClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAccessConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipLogAccessConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic and keeps the state.
func TestCsipLogAccessConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisAccessConfig", func(request *csipv20221121.DescribeLogAnalysisAccessConfigRequest) (*csipv20221121.DescribeLogAnalysisAccessConfigResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAccessConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAccessConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipLogAccessConfigUpdateSuccess verifies Update shares the write path
// and keeps the (imported) id of the existing state — never mints a new one.
func TestCsipLogAccessConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessConfigRequest
	stubCsipLogAccessConfigModify(patches, csipClient, &captured)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries(csipLogAccessConfigTestExpireTime))

	stateModel := csipLogAccessConfigTestModel()
	planModel := csipLogAccessConfigTestModel()
	planModel.LogAccessChangeList = csipLogAccessConfigTestEntriesList(types.StringValue("2027-01-01 00:00:00"))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisAccessConfig request is nil")
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAccessConfigTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipLogAccessConfigTestImportedId)
	}
}

// TestCsipLogAccessConfigUpdateKeepsPlannedValues verifies the apply path keeps
// every KNOWN planned value verbatim even when the read-back reports a
// different one.
func TestCsipLogAccessConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessConfigRequest
	stubCsipLogAccessConfigModify(patches, csipClient, &captured)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries("2027-01-01 00:00:00"))

	stateModel := csipLogAccessConfigTestModel()
	planModel := csipLogAccessConfigTestModel()
	planModel.LogAccessChangeList = csipLogAccessConfigTestEntriesList(types.StringValue("2028-01-01 00:00:00"))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	element, _ := got.LogAccessChangeList.Elements()[0].(types.Object)
	expireTime, _ := element.Attributes()["log_expire_time"].(types.String)
	if expireTime.ValueString() != "2028-01-01 00:00:00" {
		t.Errorf("log_expire_time = %q, want the planned value (never the diverging cloud value)", expireTime.ValueString())
	}
}

// TestCsipLogAccessConfigApplyKeepsOmittedListNull verifies the "previous
// NULL" branch of the apply merge: a list the practitioner did not configure is
// planned as NULL, so apply must keep NULL even when the cloud reports entries.
func TestCsipLogAccessConfigApplyKeepsOmittedListNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAccessConfigTestContext(t)
	csipClient := patchCsipLogAccessConfigSdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisAccessConfigRequest
	stubCsipLogAccessConfigModify(patches, csipClient, &captured)
	stubCsipLogAccessConfigDescribe(patches, csipClient, csipLogAccessConfigTestEntries(csipLogAccessConfigTestExpireTime))

	stateModel := csipLogAccessConfigTestModel()
	planModel := csipLogAccessConfigTestModel()
	planModel.LogAccessChangeList = types.ListNull(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisAccessConfigLogAccessChangeListAttrTypes()})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured != nil && len(captured.LogAccessChangeList) != 0 {
		t.Errorf("LogAccessChangeList = %+v, want it omitted from the request (planned null)", captured.LogAccessChangeList)
	}

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.LogAccessChangeList.IsNull() {
		t.Errorf("log_access_change_list = %v, want it to stay null (planned null, never the cloud value)", got.LogAccessChangeList)
	}
}

// TestCsipLogAccessConfigDeleteIsNoop verifies Delete calls no API.
func TestCsipLogAccessConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipLogAccessConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipLogAccessConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipLogAccessConfig drives ImportState with the given id.
func importCsipLogAccessConfig(t *testing.T, ctx *csipLogAccessConfigTestContext, id string) (bool, string) {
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

	var got svcsip.CsipLogAnalysisAccessConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipLogAccessConfigImportAcceptsAnyNonEmptyId verifies any non-empty
// string is taken as-is.
func TestCsipLogAccessConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipLogAccessConfigTestContext(t)

	for _, id := range []string{csipLogAccessConfigTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipLogAccessConfig(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipLogAccessConfigImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected.
func TestCsipLogAccessConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipLogAccessConfigTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipLogAccessConfig(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
