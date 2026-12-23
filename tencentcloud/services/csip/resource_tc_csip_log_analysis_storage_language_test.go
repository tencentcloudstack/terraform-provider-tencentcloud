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
	csipLogAnalysisStorageLanguageTestImportedId = "imported-id"
	csipLogAnalysisStorageLanguageTestMemberId   = "mem-g1"
	csipLogAnalysisStorageLanguageTestProduct    = "csip_soc"
	csipLogAnalysisStorageLanguageTestLanguage   = "en"
)

func csipLogAnalysisStorageLanguageStr(v string) *string { return &v }

func csipLogAnalysisStorageLanguageUint64(v uint64) *uint64 { return &v }

func csipLogAnalysisStorageLanguageInt64(v int64) *int64 { return &v }

// csipLogAnalysisStorageLanguageTestEntries builds the entry list the cloud
// reports.
func csipLogAnalysisStorageLanguageTestEntries() []*csipv20221121.LogAnalysisStorageLanguageEntry {
	return []*csipv20221121.LogAnalysisStorageLanguageEntry{
		{
			Product:  csipLogAnalysisStorageLanguageStr(csipLogAnalysisStorageLanguageTestProduct),
			Language: csipLogAnalysisStorageLanguageStr(csipLogAnalysisStorageLanguageTestLanguage),
			AppId:    csipLogAnalysisStorageLanguageUint64(1400000000),
		},
	}
}

// csipLogAnalysisStorageLanguageTestModel builds the terraform model used for
// plan/state. Every attribute carries an explicit typed value; unset nested
// leaves (app_id) are null.
func csipLogAnalysisStorageLanguageTestModel() svcsip.CsipLogAnalysisStorageLanguageResourceModel {
	return svcsip.CsipLogAnalysisStorageLanguageResourceModel{
		Id:       types.StringValue(csipLogAnalysisStorageLanguageTestImportedId),
		MemberId: types.SetValueMust(types.StringType, []attr.Value{types.StringValue(csipLogAnalysisStorageLanguageTestMemberId)}),
		StorageLanguageList: types.SetValueMust(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisStorageLanguageEntryAttrTypes()}, []attr.Value{
			types.ObjectValueMust(svcsip.CsipLogAnalysisStorageLanguageEntryAttrTypes(), map[string]attr.Value{
				"product":  types.StringValue(csipLogAnalysisStorageLanguageTestProduct),
				"language": types.StringValue(csipLogAnalysisStorageLanguageTestLanguage),
				"app_id":   types.Int64Null(),
			}),
		}),
	}
}

// csipLogAnalysisStorageLanguageTestCreatePlan is the plan of a real CREATE:
// the Computed id is UNKNOWN there (it is minted by Create itself with
// fwHelper.BuildToken()), the known storage_language_list comes from the
// config.
func csipLogAnalysisStorageLanguageTestCreatePlan() svcsip.CsipLogAnalysisStorageLanguageResourceModel {
	m := csipLogAnalysisStorageLanguageTestModel()
	m.Id = types.StringUnknown()

	return m
}

// csipLogAnalysisStorageLanguageTestCreateAdoptPlan is the plan of a CREATE
// that omits the optional storage_language_list: the framework marks the
// config-null Optional+Computed set UNKNOWN, so the apply path must resolve
// it from the read-back.
func csipLogAnalysisStorageLanguageTestCreateAdoptPlan() svcsip.CsipLogAnalysisStorageLanguageResourceModel {
	m := csipLogAnalysisStorageLanguageTestModel()
	m.Id = types.StringUnknown()
	m.StorageLanguageList = types.SetUnknown(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisStorageLanguageEntryAttrTypes()})

	return m
}

// csipLogAnalysisStorageLanguageTestUpdatePlan is the plan of a real UPDATE:
// `id` keeps its prior state value.
func csipLogAnalysisStorageLanguageTestUpdatePlan() svcsip.CsipLogAnalysisStorageLanguageResourceModel {
	return csipLogAnalysisStorageLanguageTestModel()
}

// patchCsipLogAnalysisStorageLanguageSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods the test patches
// next.
func patchCsipLogAnalysisStorageLanguageSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipLogAnalysisStorageLanguageDescribe stubs the describe API with the
// given entries (empty entries = the cloud answers without a configuration,
// which the service layer turns into fwHelper.ErrNotFound).
func stubCsipLogAnalysisStorageLanguageDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, entries []*csipv20221121.LogAnalysisStorageLanguageEntry, captured **csipv20221121.DescribeLogAnalysisStorageLanguageRequest) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisStorageLanguage", func(request *csipv20221121.DescribeLogAnalysisStorageLanguageRequest) (*csipv20221121.DescribeLogAnalysisStorageLanguageResponse, error) {
		if captured != nil {
			*captured = request
		}

		return &csipv20221121.DescribeLogAnalysisStorageLanguageResponse{Response: &csipv20221121.DescribeLogAnalysisStorageLanguageResponseParams{
			StorageLanguageList: entries,
			RequestId:           csipLogAnalysisStorageLanguageStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipLogAnalysisStorageLanguageModify stubs the write API and captures
// its request.
func stubCsipLogAnalysisStorageLanguageModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisStorageLanguageRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisStorageLanguage", func(request *csipv20221121.ModifyLogAnalysisStorageLanguageRequest) (*csipv20221121.ModifyLogAnalysisStorageLanguageResponse, error) {
		*captured = request

		return &csipv20221121.ModifyLogAnalysisStorageLanguageResponse{Response: &csipv20221121.ModifyLogAnalysisStorageLanguageResponseParams{
			ReturnCode:    csipLogAnalysisStorageLanguageInt64(0),
			ReturnMessage: csipLogAnalysisStorageLanguageStr("success"),
			RequestId:     csipLogAnalysisStorageLanguageStr("fake-request-id"),
		}}, nil
	})
}

// csipLogAnalysisStorageLanguageTestContext wires the resource to a
// configured client.
type csipLogAnalysisStorageLanguageTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipLogAnalysisStorageLanguageTestContext(t *testing.T) *csipLogAnalysisStorageLanguageTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisStorageLanguageResource()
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

	return &csipLogAnalysisStorageLanguageTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipLogAnalysisStorageLanguageTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisStorageLanguageResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipLogAnalysisStorageLanguageTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisStorageLanguageResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipLogAnalysisStorageLanguageSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute (its APIs take none).
func TestCsipLogAnalysisStorageLanguageSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
}

// TestCsipLogAnalysisStorageLanguageCreateSuccess verifies Create mints the
// state id with fwHelper.BuildToken() (never a fixed constant, never a cloud
// response), sends every configured field through the write API and keeps the
// planned set verbatim in state.
func TestCsipLogAnalysisStorageLanguageCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStorageLanguageRequest
	stubCsipLogAnalysisStorageLanguageModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, csipLogAnalysisStorageLanguageTestEntries(), nil)

	model := csipLogAnalysisStorageLanguageTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned unexpectedly: %v", createResp.Diagnostics.Warnings())
	}

	if capturedModify == nil {
		t.Fatal("ModifyLogAnalysisStorageLanguage request is nil")
	}
	if len(capturedModify.MemberId) != 1 || *capturedModify.MemberId[0] != csipLogAnalysisStorageLanguageTestMemberId {
		t.Errorf("request member_id = %v, want [%s]", capturedModify.MemberId, csipLogAnalysisStorageLanguageTestMemberId)
	}
	if len(capturedModify.StorageLanguageList) != 1 {
		t.Fatalf("request storage_language_list = %v, want 1 entry", capturedModify.StorageLanguageList)
	}
	entry := capturedModify.StorageLanguageList[0]
	if entry.Product == nil || *entry.Product != csipLogAnalysisStorageLanguageTestProduct {
		t.Errorf("request entry product = %v, want %s", entry.Product, csipLogAnalysisStorageLanguageTestProduct)
	}
	if entry.Language == nil || *entry.Language != csipLogAnalysisStorageLanguageTestLanguage {
		t.Errorf("request entry language = %v, want %s", entry.Language, csipLogAnalysisStorageLanguageTestLanguage)
	}
	if entry.AppId != nil {
		t.Errorf("request entry app_id = %v, want it omitted from the request (planned null)", *entry.AppId)
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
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
	if minted == csipLogAnalysisStorageLanguageTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	// plan-equality: the known planned set is kept verbatim, including the
	// omitted app_id leaf (the cloud reports one, the plan must win).
	if !got.StorageLanguageList.Equal(model.StorageLanguageList) {
		t.Errorf("storage_language_list = %v, want the planned set kept verbatim %v", got.StorageLanguageList, model.StorageLanguageList)
	}
}

// TestCsipLogAnalysisStorageLanguageCreateAdoptsCloudValues verifies the
// apply path resolves an UNKNOWN (config-omitted) storage_language_list from
// the read-back: the cloud-reported entries land in state as known values.
func TestCsipLogAnalysisStorageLanguageCreateAdoptsCloudValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStorageLanguageRequest
	stubCsipLogAnalysisStorageLanguageModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, csipLogAnalysisStorageLanguageTestEntries(), nil)

	model := csipLogAnalysisStorageLanguageTestCreateAdoptPlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.StorageLanguageList.IsNull() || got.StorageLanguageList.IsUnknown() {
		t.Fatalf("storage_language_list = %v, want the adopted cloud values", got.StorageLanguageList)
	}
	entries := []svcsip.CsipLogAnalysisStorageLanguageEntryModel{}
	if diags := got.StorageLanguageList.ElementsAs(context.Background(), &entries, false); diags.HasError() {
		t.Fatalf("failed to decode storage_language_list: %v", diags.Errors())
	}
	if len(entries) != 1 {
		t.Fatalf("storage_language_list has %d entries, want 1", len(entries))
	}
	if entries[0].Product.ValueString() != csipLogAnalysisStorageLanguageTestProduct {
		t.Errorf("product = %q, want the cloud value %q", entries[0].Product.ValueString(), csipLogAnalysisStorageLanguageTestProduct)
	}
	if entries[0].AppId.ValueInt64() != 1400000000 {
		t.Errorf("app_id = %d, want the cloud value 1400000000", entries[0].AppId.ValueInt64())
	}
}

// TestCsipLogAnalysisStorageLanguageCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCsipLogAnalysisStorageLanguageCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisStorageLanguage", func(request *csipv20221121.ModifyLogAnalysisStorageLanguageRequest) (*csipv20221121.ModifyLogAnalysisStorageLanguageResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipLogAnalysisStorageLanguageTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipLogAnalysisStorageLanguageReadSuccess verifies Read derives the
// describe request from the managed configuration body (member_id, no
// id-derived field) and fills an imported (all-null) set from the cloud.
func TestCsipLogAnalysisStorageLanguageReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	var capturedDescribe *csipv20221121.DescribeLogAnalysisStorageLanguageRequest
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, csipLogAnalysisStorageLanguageTestEntries(), &capturedDescribe)

	imported := csipLogAnalysisStorageLanguageTestModel()
	imported.StorageLanguageList = types.SetNull(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisStorageLanguageEntryAttrTypes()})
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if capturedDescribe == nil {
		t.Fatal("DescribeLogAnalysisStorageLanguage request is nil")
	}
	if len(capturedDescribe.MemberId) != 1 || *capturedDescribe.MemberId[0] != csipLogAnalysisStorageLanguageTestMemberId {
		t.Errorf("describe request member_id = %v, want [%s]", capturedDescribe.MemberId, csipLogAnalysisStorageLanguageTestMemberId)
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisStorageLanguageTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipLogAnalysisStorageLanguageTestImportedId)
	}
	entries := []svcsip.CsipLogAnalysisStorageLanguageEntryModel{}
	if diags := got.StorageLanguageList.ElementsAs(context.Background(), &entries, false); diags.HasError() {
		t.Fatalf("failed to decode storage_language_list: %v", diags.Errors())
	}
	if len(entries) != 1 {
		t.Fatalf("storage_language_list has %d entries, want 1", len(entries))
	}
	if entries[0].Language.ValueString() != csipLogAnalysisStorageLanguageTestLanguage {
		t.Errorf("language = %q, want the cloud value %q", entries[0].Language.ValueString(), csipLogAnalysisStorageLanguageTestLanguage)
	}
	if entries[0].AppId.ValueInt64() != 1400000000 {
		t.Errorf("app_id = %d, want the cloud value 1400000000", entries[0].AppId.ValueInt64())
	}
}

// TestCsipLogAnalysisStorageLanguageReadRecordsDrift verifies Read records
// the CLOUD value when it differs from the state (refresh semantics: drift
// becomes visible in the next plan).
func TestCsipLogAnalysisStorageLanguageReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	drifted := csipLogAnalysisStorageLanguageTestEntries()
	drifted[0].Language = csipLogAnalysisStorageLanguageStr("zh")
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, drifted, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStorageLanguageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	entries := []svcsip.CsipLogAnalysisStorageLanguageEntryModel{}
	if diags := got.StorageLanguageList.ElementsAs(context.Background(), &entries, false); diags.HasError() {
		t.Fatalf("failed to decode storage_language_list: %v", diags.Errors())
	}
	if len(entries) != 1 {
		t.Fatalf("storage_language_list has %d entries, want 1", len(entries))
	}
	if entries[0].Language.ValueString() != "zh" {
		t.Errorf("language = %q, want the drifted cloud value %q", entries[0].Language.ValueString(), "zh")
	}
}

// TestCsipLogAnalysisStorageLanguageReadNotFound verifies that a describe
// answer without any entry (fwHelper.ErrNotFound) drops the resource from
// state.
func TestCsipLogAnalysisStorageLanguageReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, nil, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStorageLanguageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipLogAnalysisStorageLanguageReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipLogAnalysisStorageLanguageReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisStorageLanguage", func(request *csipv20221121.DescribeLogAnalysisStorageLanguageRequest) (*csipv20221121.DescribeLogAnalysisStorageLanguageResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStorageLanguageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipLogAnalysisStorageLanguageUpdateSuccess verifies Update shares the
// write path and keeps the (imported) id of the existing state — never mints
// a new one.
func TestCsipLogAnalysisStorageLanguageUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStorageLanguageRequest
	stubCsipLogAnalysisStorageLanguageModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, csipLogAnalysisStorageLanguageTestEntries(), nil)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisStorageLanguageTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipLogAnalysisStorageLanguageTestUpdatePlan()),
			State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedModify == nil {
		t.Fatal("ModifyLogAnalysisStorageLanguage request is nil")
	}
	if len(capturedModify.StorageLanguageList) != 1 || capturedModify.StorageLanguageList[0].Product == nil || *capturedModify.StorageLanguageList[0].Product != csipLogAnalysisStorageLanguageTestProduct {
		t.Errorf("request storage_language_list = %v, want one %s entry", capturedModify.StorageLanguageList, csipLogAnalysisStorageLanguageTestProduct)
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisStorageLanguageTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipLogAnalysisStorageLanguageTestImportedId)
	}
}

// TestCsipLogAnalysisStorageLanguageUpdateKeepsPlannedValues verifies the
// apply path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one (plan-equality: Terraform core fails the apply
// with "inconsistent result after apply" otherwise).
func TestCsipLogAnalysisStorageLanguageUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)
	csipClient := patchCsipLogAnalysisStorageLanguageSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStorageLanguageRequest
	stubCsipLogAnalysisStorageLanguageModify(patches, csipClient, &capturedModify)

	normalized := csipLogAnalysisStorageLanguageTestEntries()
	normalized[0].Language = csipLogAnalysisStorageLanguageStr("zh")
	stubCsipLogAnalysisStorageLanguageDescribe(patches, csipClient, normalized, nil)

	plan := csipLogAnalysisStorageLanguageTestUpdatePlan()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisStorageLanguageTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plan),
			State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.StorageLanguageList.Equal(plan.StorageLanguageList) {
		t.Errorf("storage_language_list = %v, want the planned set kept verbatim %v (never the diverging cloud value)", got.StorageLanguageList, plan.StorageLanguageList)
	}
}

// TestCsipLogAnalysisStorageLanguageDeleteIsNoop verifies Delete calls no
// API: the account-level configuration is not reset by destroying the
// resource.
func TestCsipLogAnalysisStorageLanguageDeleteIsNoop(t *testing.T) {
	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipLogAnalysisStorageLanguageTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipLogAnalysisStorageLanguage drives ImportState with the given id
// and returns whether it failed plus the id written into state ("" when it
// failed).
func importCsipLogAnalysisStorageLanguage(t *testing.T, ctx *csipLogAnalysisStorageLanguageTestContext, id string) (bool, string) {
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

	var got svcsip.CsipLogAnalysisStorageLanguageResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipLogAnalysisStorageLanguageImportAcceptsAnyNonEmptyId verifies the
// id of a form-B configuration carries no cloud meaning: any non-empty
// string is taken as-is (no particular value is required).
func TestCsipLogAnalysisStorageLanguageImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)

	for _, id := range []string{csipLogAnalysisStorageLanguageTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipLogAnalysisStorageLanguage(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipLogAnalysisStorageLanguageImportRejectsEmptyId verifies an empty
// or whitespace-only import id is rejected instead of landing in state.
func TestCsipLogAnalysisStorageLanguageImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisStorageLanguageTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipLogAnalysisStorageLanguage(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
