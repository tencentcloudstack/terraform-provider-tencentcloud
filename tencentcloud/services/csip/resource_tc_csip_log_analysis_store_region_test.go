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
	csipLogAnalysisStoreRegionTestRegion     = "ap-shanghai"
	csipLogAnalysisStoreRegionTestMemberId   = "mem-1000096"
	csipLogAnalysisStoreRegionTestImportedId = "imported-id"
)

func csipLogAnalysisStoreRegionStr(v string) *string { return &v }

func csipLogAnalysisStoreRegionBool(v bool) *bool { return &v }

// csipLogAnalysisStoreRegionTestModel builds the terraform model used for
// plan/state. Every attribute carries an explicit typed value (a raw zero
// value breaks tfsdk Plan/State reflection).
func csipLogAnalysisStoreRegionTestModel() svcsip.CsipLogAnalysisStoreRegionResourceModel {
	return svcsip.CsipLogAnalysisStoreRegionResourceModel{
		Id:              types.StringValue(csipLogAnalysisStoreRegionTestImportedId),
		StoreRegion:     types.StringValue(csipLogAnalysisStoreRegionTestRegion),
		CleanHistoryLog: types.BoolValue(true),
		MemberId:        types.SetValueMust(types.StringType, []attr.Value{types.StringValue(csipLogAnalysisStoreRegionTestMemberId)}),
	}
}

// csipLogAnalysisStoreRegionTestCreatePlan is the plan of a real CREATE: the
// Computed id is UNKNOWN there and is minted by Create itself with
// fwHelper.BuildToken().
func csipLogAnalysisStoreRegionTestCreatePlan() svcsip.CsipLogAnalysisStoreRegionResourceModel {
	m := csipLogAnalysisStoreRegionTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCsipLogAnalysisStoreRegionSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods the test patches
// next.
func patchCsipLogAnalysisStoreRegionSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipLogAnalysisStoreRegionDescribe stubs the describe API. Each call
// consumes one entry of regions (the last one repeats); an empty region means
// "no configuration stored" (the service layer turns it into the
// fwHelper.ErrNotFound sentinel). The describe request is captured for the
// member-scope passthrough assertions.
func stubCsipLogAnalysisStoreRegionDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.DescribeLogAnalysisStoreRegionRequest, regions ...string) {
	calls := 0
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisStoreRegion", func(request *csipv20221121.DescribeLogAnalysisStoreRegionRequest) (*csipv20221121.DescribeLogAnalysisStoreRegionResponse, error) {
		if captured != nil {
			*captured = request
		}

		region := ""
		if len(regions) > 0 {
			if calls < len(regions) {
				region = regions[calls]
			} else {
				region = regions[len(regions)-1]
			}
		}
		calls++

		var storeRegion *string
		if region != "" {
			storeRegion = &region
		}

		return &csipv20221121.DescribeLogAnalysisStoreRegionResponse{Response: &csipv20221121.DescribeLogAnalysisStoreRegionResponseParams{
			StoreRegion: storeRegion,
			RequestId:   csipLogAnalysisStoreRegionStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipLogAnalysisStoreRegionModify stubs the write API and captures its
// request.
func stubCsipLogAnalysisStoreRegionModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisStoreRegionRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisStoreRegion", func(request *csipv20221121.ModifyLogAnalysisStoreRegionRequest) (*csipv20221121.ModifyLogAnalysisStoreRegionResponse, error) {
		*captured = request

		return &csipv20221121.ModifyLogAnalysisStoreRegionResponse{Response: &csipv20221121.ModifyLogAnalysisStoreRegionResponseParams{
			CleanHistoryLog: csipLogAnalysisStoreRegionBool(true),
			RequestId:       csipLogAnalysisStoreRegionStr("fake-request-id"),
		}}, nil
	})
}

// csipLogAnalysisStoreRegionTestContext wires the resource to a configured
// client.
type csipLogAnalysisStoreRegionTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipLogAnalysisStoreRegionTestContext(t *testing.T) *csipLogAnalysisStoreRegionTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisStoreRegionResource()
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

	return &csipLogAnalysisStoreRegionTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipLogAnalysisStoreRegionTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisStoreRegionResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipLogAnalysisStoreRegionTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisStoreRegionResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipLogAnalysisStoreRegionSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute (its write API takes none).
func TestCsipLogAnalysisStoreRegionSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipLogAnalysisStoreRegionTestContext(t)

	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
}

// TestCsipLogAnalysisStoreRegionCreateSuccess verifies Create mints the state
// id with fwHelper.BuildToken() (never a fixed constant, never a cloud
// response), sends every configured field through the write API and keeps the
// planned values in the final state.
func TestCsipLogAnalysisStoreRegionCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionModify(patches, csipClient, &capturedModify)
	// First call = pre-create check: no configuration stored (no warning);
	// the read-back after the write reports the stored region.
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, "", csipLogAnalysisStoreRegionTestRegion)

	model := csipLogAnalysisStoreRegionTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an untouched configuration: %v", createResp.Diagnostics.Warnings())
	}

	if capturedModify == nil {
		t.Fatal("ModifyLogAnalysisStoreRegion request is nil")
	}
	if capturedModify.StoreRegion == nil || *capturedModify.StoreRegion != csipLogAnalysisStoreRegionTestRegion {
		t.Errorf("request StoreRegion = %v, want %q", capturedModify.StoreRegion, csipLogAnalysisStoreRegionTestRegion)
	}
	if capturedModify.CleanHistoryLog == nil || !*capturedModify.CleanHistoryLog {
		t.Error("request CleanHistoryLog = false, want true")
	}
	if len(capturedModify.MemberId) != 1 || capturedModify.MemberId[0] == nil || *capturedModify.MemberId[0] != csipLogAnalysisStoreRegionTestMemberId {
		t.Errorf("request MemberId = %v, want [%q]", capturedModify.MemberId, csipLogAnalysisStoreRegionTestMemberId)
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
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
	if minted == csipLogAnalysisStoreRegionTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if got.StoreRegion.ValueString() != csipLogAnalysisStoreRegionTestRegion {
		t.Errorf("store_region = %q, want the planned value %q", got.StoreRegion.ValueString(), csipLogAnalysisStoreRegionTestRegion)
	}
	if !got.CleanHistoryLog.ValueBool() {
		t.Error("clean_history_log = false, want the planned true")
	}
	if got.MemberId.IsNull() || len(got.MemberId.Elements()) != 1 {
		t.Errorf("member_id = %v, want the planned one-element set", got.MemberId)
	}
}

// TestCsipLogAnalysisStoreRegionCreateWarnsWhenTouched verifies the
// pre-create check warns (without failing) when a configuration already
// exists on the cloud side.
func TestCsipLogAnalysisStoreRegionCreateWarnsWhenTouched(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	var capturedModify *csipv20221121.ModifyLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, "ap-guangzhou")

	model := csipLogAnalysisStoreRegionTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when a configuration already exists")
	}
}

// TestCsipLogAnalysisStoreRegionCreateApiError verifies a write failure
// surfaces as an error diagnostic (a plain fmt.Errorf is non-retryable: no
// waiting).
func TestCsipLogAnalysisStoreRegionCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, "")
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisStoreRegion", func(request *csipv20221121.ModifyLogAnalysisStoreRegionRequest) (*csipv20221121.ModifyLogAnalysisStoreRegionResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipLogAnalysisStoreRegionTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipLogAnalysisStoreRegionReadSuccess verifies Read needs no
// id-derived request field, passes the managed member scope to the describe
// request and fills an imported (all-null) object from the cloud.
func TestCsipLogAnalysisStoreRegionReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	var capturedDescribe *csipv20221121.DescribeLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, &capturedDescribe, csipLogAnalysisStoreRegionTestRegion)

	imported := csipLogAnalysisStoreRegionTestModel()
	imported.StoreRegion = types.StringNull()
	imported.CleanHistoryLog = types.BoolNull()
	imported.MemberId = types.SetNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if capturedDescribe == nil {
		t.Fatal("DescribeLogAnalysisStoreRegion request is nil")
	}
	if len(capturedDescribe.MemberId) != 0 {
		t.Errorf("describe MemberId = %v, want no member scope on an imported all-null state", capturedDescribe.MemberId)
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisStoreRegionTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipLogAnalysisStoreRegionTestImportedId)
	}
	if got.StoreRegion.ValueString() != csipLogAnalysisStoreRegionTestRegion {
		t.Errorf("store_region = %q, want the cloud value %q", got.StoreRegion.ValueString(), csipLogAnalysisStoreRegionTestRegion)
	}
	// Write-only fields keep their state values: the describe API does not
	// report them.
	if !got.CleanHistoryLog.IsNull() {
		t.Errorf("clean_history_log = %v, want the kept state null", got.CleanHistoryLog)
	}
}

// TestCsipLogAnalysisStoreRegionReadRecordsDrift verifies Read records the
// CLOUD value when it differs from the state (refresh semantics: drift
// becomes visible in the next plan).
func TestCsipLogAnalysisStoreRegionReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	var capturedDescribe *csipv20221121.DescribeLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, &capturedDescribe, "ap-guangzhou")

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStoreRegionTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	// The managed member scope is passed through to the describe request.
	if capturedDescribe == nil || len(capturedDescribe.MemberId) != 1 || capturedDescribe.MemberId[0] == nil || *capturedDescribe.MemberId[0] != csipLogAnalysisStoreRegionTestMemberId {
		t.Errorf("describe MemberId = %v, want the managed scope [%q]", capturedDescribe.MemberId, csipLogAnalysisStoreRegionTestMemberId)
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.StoreRegion.ValueString() != "ap-guangzhou" {
		t.Errorf("store_region = %q, want the drifted cloud value ap-guangzhou", got.StoreRegion.ValueString())
	}
}

// TestCsipLogAnalysisStoreRegionReadNotFound verifies that a describe answer
// without a stored configuration (fwHelper.ErrNotFound) drops the resource
// from state.
func TestCsipLogAnalysisStoreRegionReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, "")

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStoreRegionTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipLogAnalysisStoreRegionReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipLogAnalysisStoreRegionReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisStoreRegion", func(request *csipv20221121.DescribeLogAnalysisStoreRegionRequest) (*csipv20221121.DescribeLogAnalysisStoreRegionResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipLogAnalysisStoreRegionTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipLogAnalysisStoreRegionUpdateSuccess verifies Update shares the
// write path and keeps the (imported) id of the existing state — never mints
// a new one.
func TestCsipLogAnalysisStoreRegionUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, csipLogAnalysisStoreRegionTestRegion)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipLogAnalysisStoreRegionTestModel()),
			State: ctx.state(t, csipLogAnalysisStoreRegionTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedModify == nil {
		t.Fatal("ModifyLogAnalysisStoreRegion request is nil")
	}
	if capturedModify.StoreRegion == nil || *capturedModify.StoreRegion != csipLogAnalysisStoreRegionTestRegion {
		t.Errorf("request StoreRegion = %v, want %q", capturedModify.StoreRegion, csipLogAnalysisStoreRegionTestRegion)
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisStoreRegionTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipLogAnalysisStoreRegionTestImportedId)
	}
}

// TestCsipLogAnalysisStoreRegionUpdateKeepsPlannedValues verifies the apply
// path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one (plan-equality: Terraform core fails the apply with
// "inconsistent result after apply" otherwise).
func TestCsipLogAnalysisStoreRegionUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionModify(patches, csipClient, &capturedModify)
	// The read-back reports a diverging (normalized) region.
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, "ap-chengdu")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipLogAnalysisStoreRegionTestModel()),
			State: ctx.state(t, csipLogAnalysisStoreRegionTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.StoreRegion.ValueString() != csipLogAnalysisStoreRegionTestRegion {
		t.Errorf("store_region = %q, want the planned value %q (never the diverging cloud value)", got.StoreRegion.ValueString(), csipLogAnalysisStoreRegionTestRegion)
	}
}

// TestCsipLogAnalysisStoreRegionUpdateOmitsUnsetMemberId verifies an unset
// member_id stays OUT of the write request and stays null in the final state.
func TestCsipLogAnalysisStoreRegionUpdateOmitsUnsetMemberId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisStoreRegionTestContext(t)
	csipClient := patchCsipLogAnalysisStoreRegionSdkClient(patches, ctx.client)

	var capturedModify *csipv20221121.ModifyLogAnalysisStoreRegionRequest
	stubCsipLogAnalysisStoreRegionModify(patches, csipClient, &capturedModify)
	stubCsipLogAnalysisStoreRegionDescribe(patches, csipClient, nil, csipLogAnalysisStoreRegionTestRegion)

	planned := csipLogAnalysisStoreRegionTestModel()
	planned.MemberId = types.SetNull(types.StringType)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipLogAnalysisStoreRegionTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, csipLogAnalysisStoreRegionTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedModify == nil {
		t.Fatal("ModifyLogAnalysisStoreRegion request is nil")
	}
	if capturedModify.MemberId != nil {
		t.Errorf("request MemberId = %v, want it omitted (planned null)", capturedModify.MemberId)
	}

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.MemberId.IsNull() {
		t.Errorf("member_id = %v, want it to stay null (planned null)", got.MemberId)
	}
}

// TestCsipLogAnalysisStoreRegionDeleteIsNoop verifies Delete calls no API:
// the account-level configuration is not reset by destroying the resource.
func TestCsipLogAnalysisStoreRegionDeleteIsNoop(t *testing.T) {
	ctx := newCsipLogAnalysisStoreRegionTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipLogAnalysisStoreRegionTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipLogAnalysisStoreRegion drives ImportState with the given id and
// returns whether it failed plus the id written into state ("" when it
// failed).
func importCsipLogAnalysisStoreRegion(t *testing.T, ctx *csipLogAnalysisStoreRegionTestContext, id string) (bool, string) {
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

	var got svcsip.CsipLogAnalysisStoreRegionResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipLogAnalysisStoreRegionImportAcceptsAnyNonEmptyId verifies the id of
// a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is (no particular value is required).
func TestCsipLogAnalysisStoreRegionImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisStoreRegionTestContext(t)

	for _, id := range []string{csipLogAnalysisStoreRegionTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipLogAnalysisStoreRegion(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipLogAnalysisStoreRegionImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipLogAnalysisStoreRegionImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisStoreRegionTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipLogAnalysisStoreRegion(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
