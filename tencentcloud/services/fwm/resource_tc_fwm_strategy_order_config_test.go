package fwm_test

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
	"github.com/stretchr/testify/assert"
	fwmv20250611 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/fwm/v20250611"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svfwm "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/fwm"
)

// ---- gomonkey-based unit tests for tencentcloud_fwm_strategy_order_config
// (framework reference resource) ----
// Run with: go test ./tencentcloud/services/fwm/ -run "TestFwmStrategyOrderConfig"
//   -v -count=1 -gcflags="all=-l"
//
// Stubbing mode (mandatory): the versioned client accessor + the SDK client
// method are stubbed in TWO levels; the service method itself is never
// patched (patching service methods SIGBUS-crashes on darwin/arm64).

const (
	fwmStrategyOrderConfigTestStrategyId = "s-12345"
	fwmStrategyOrderConfigTestGroupId    = "fg-67890"
	fwmStrategyOrderConfigTestUin        = "100000000001"
	fwmStrategyOrderConfigTestNickname   = "tf-example"
	fwmStrategyOrderConfigTestGroupIdIn  = "agf-12345"
)

func fwmStrategyOrderConfigStr(v string) *string { return &v }

func fwmStrategyOrderConfigInt64(v int64) *int64 { return &v }

func fwmStrategyOrderConfigUint64(v uint64) *uint64 { return &v }

// fwmStrategyOrderConfigTestReceiveAccount builds the cloud-reported
// receiver entries: one account entry (receiver_type 0) and one account
// group entry (receiver_type 1, group id carried in Uin).
func fwmStrategyOrderConfigTestReceiveAccount() []*fwmv20250611.ReceiveAccount {
	return []*fwmv20250611.ReceiveAccount{
		{
			Uin:          fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestUin),
			Nickname:     fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestNickname),
			ReceiverType: fwmStrategyOrderConfigInt64(0),
		},
		{
			Uin:          fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestGroupIdIn),
			ReceiverType: fwmStrategyOrderConfigInt64(1),
		},
	}
}

// fwmStrategyOrderConfigTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an EXPLICIT TYPED null value —
// the raw zero value breaks tfsdk Plan/State reflection with "Value
// Conversion Error".
func fwmStrategyOrderConfigTestModel() svfwm.FwmStrategyOrderConfigResourceModel {
	return svfwm.FwmStrategyOrderConfigResourceModel{
		Id:             types.StringValue(fwmStrategyOrderConfigTestStrategyId),
		StrategyId:     types.StringValue(fwmStrategyOrderConfigTestStrategyId),
		GroupId:        types.StringValue(fwmStrategyOrderConfigTestGroupId),
		Sequence:       types.Int64Value(1),
		ReceiveAccount: types.SetValueMust(types.StringType, []attr.Value{types.StringValue(fwmStrategyOrderConfigTestUin)}),
		ReceiveGroup:   types.SetValueMust(types.StringType, []attr.Value{types.StringValue(fwmStrategyOrderConfigTestGroupIdIn)}),
	}
}

// patchFwmStrategyOrderConfigSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchFwmStrategyOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmStrategyOrderConfigDescribe stubs the DescribeStrategies API with
// the given strategy (nil = the strategy is gone: the structural not-found).
func stubFwmStrategyOrderConfigDescribe(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, strategy *fwmv20250611.StrategyResp) {
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		items := []*fwmv20250611.StrategyResp{}
		if strategy != nil {
			items = append(items, strategy)
		}

		return &fwmv20250611.DescribeStrategiesResponse{Response: &fwmv20250611.DescribeStrategiesResponseParams{
			TotalCount: fwmStrategyOrderConfigUint64(uint64(len(items))),
			Strategies: items,
			RequestId:  fwmStrategyOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmStrategyOrderConfigDescribeApiError stubs the DescribeStrategies API
// with a transport error.
func stubFwmStrategyOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmStrategyOrderConfigModify stubs the ModifyStrategy API and captures
// the request.
func stubFwmStrategyOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture **fwmv20250611.ModifyStrategyRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifyStrategy", func(request *fwmv20250611.ModifyStrategyRequest) (*fwmv20250611.ModifyStrategyResponse, error) {
		if capture != nil {
			*capture = request
		}

		return &fwmv20250611.ModifyStrategyResponse{Response: &fwmv20250611.ModifyStrategyResponseParams{
			RequestId: fwmStrategyOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmStrategyOrderConfigModifyApiError stubs the ModifyStrategy API with
// a transport error (a plain fmt.Errorf is non-retryable: no waiting).
func stubFwmStrategyOrderConfigModifyApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "ModifyStrategy", func(request *fwmv20250611.ModifyStrategyRequest) (*fwmv20250611.ModifyStrategyResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})
}

// fwmStrategyOrderConfigTestContext wires the resource to a configured client.
type fwmStrategyOrderConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newFwmStrategyOrderConfigTestContext(t *testing.T) *fwmStrategyOrderConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svfwm.NewFwmStrategyOrderConfigResource()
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

	return &fwmStrategyOrderConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *fwmStrategyOrderConfigTestContext) plan(t *testing.T, m svfwm.FwmStrategyOrderConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *fwmStrategyOrderConfigTestContext) state(t *testing.T, m svfwm.FwmStrategyOrderConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// fwmStrategyOrderConfigTestCloudStrategy builds the cloud-reported strategy
// for the test id.
func fwmStrategyOrderConfigTestCloudStrategy() *fwmv20250611.StrategyResp {
	return &fwmv20250611.StrategyResp{
		StrategyId:     fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestStrategyId),
		GroupId:        fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestGroupId),
		Sequence:       fwmStrategyOrderConfigInt64(1),
		ReceiveAccount: fwmStrategyOrderConfigTestReceiveAccount(),
	}
}

// TestFwmStrategyOrderConfigCreateSuccess verifies Create takes the state id
// from the locator input, sends the configuration, and records the
// cloud-reported values.
func TestFwmStrategyOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured *fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)
	stubFwmStrategyOrderConfigDescribe(patches, fwmClient, fwmStrategyOrderConfigTestCloudStrategy())

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assert.NotNil(t, captured, "ModifyStrategy request is nil")
	if captured != nil {
		assert.NotNil(t, captured.StrategyId)
		if captured.StrategyId != nil {
			assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, *captured.StrategyId, "the locator must be sent")
		}
		assert.NotNil(t, captured.GroupId)
		if captured.GroupId != nil {
			assert.Equal(t, fwmStrategyOrderConfigTestGroupId, *captured.GroupId)
		}
		assert.NotNil(t, captured.Sequence)
		if captured.Sequence != nil {
			assert.Equal(t, int64(1), *captured.Sequence)
		}
		assert.NotNil(t, captured.ReceiveAccount, "receive_account must be sent")
		assert.NotNil(t, captured.ReceiveGroup, "receive_group must be sent")
	}

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, got.Id.ValueString(), "id must be the locator value")
	assert.Equal(t, fwmStrategyOrderConfigTestGroupId, got.GroupId.ValueString())
	assert.Equal(t, int64(1), got.Sequence.ValueInt64())
	assert.False(t, got.ReceiveAccount.IsNull(), "receive_account must be recorded from the cloud read-back")
	assert.Equal(t, fwmStrategyOrderConfigTestUin, fwmStrategyOrderConfigFirstSetString(t, got.ReceiveAccount))
	assert.Equal(t, fwmStrategyOrderConfigTestGroupIdIn, fwmStrategyOrderConfigFirstSetString(t, got.ReceiveGroup))
}

// fwmStrategyOrderConfigFirstSetString extracts the first element of a string
// set value.
func fwmStrategyOrderConfigFirstSetString(t *testing.T, set types.Set) string {
	t.Helper()

	elements := set.Elements()
	if len(elements) == 0 {
		return ""
	}

	strValue, ok := elements[0].(types.String)
	if !ok {
		t.Fatalf("unexpected set element type %T", elements[0])
	}

	return strValue.ValueString()
}

// TestFwmStrategyOrderConfigCreateApiError verifies a write failure surfaces
// as an error diagnostic.
func TestFwmStrategyOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigDescribe(patches, fwmClient, fwmStrategyOrderConfigTestCloudStrategy())
	stubFwmStrategyOrderConfigModifyApiError(patches, fwmClient)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmStrategyOrderConfigCreateDescribeError verifies a describe failure
// before the write surfaces as an error diagnostic.
func TestFwmStrategyOrderConfigCreateDescribeError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when the pre-create describe fails")
}

// TestFwmStrategyOrderConfigCreateManagedWarning verifies the create-time
// warning when the strategy looks already managed (a real UpdateBy).
func TestFwmStrategyOrderConfigCreateManagedWarning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured *fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)

	managed := fwmStrategyOrderConfigTestCloudStrategy()
	managed.UpdateBy = fwmStrategyOrderConfigStr("someone-else")
	stubFwmStrategyOrderConfigDescribe(patches, fwmClient, managed)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())
	assert.Equal(t, 1, createResp.Diagnostics.WarningsCount(), "an already managed strategy must raise exactly one warning")
}

// TestFwmStrategyOrderConfigReadSuccess verifies Read addresses the strategy
// by the state id and refreshes every field.
func TestFwmStrategyOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var gotStrategyId string
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		if len(request.Filters) > 0 && request.Filters[0] != nil && len(request.Filters[0].Values) > 0 && request.Filters[0].Values[0] != nil {
			gotStrategyId = *request.Filters[0].Values[0]
		}

		return &fwmv20250611.DescribeStrategiesResponse{Response: &fwmv20250611.DescribeStrategiesResponseParams{
			TotalCount: fwmStrategyOrderConfigUint64(1),
			Strategies: []*fwmv20250611.StrategyResp{fwmStrategyOrderConfigTestCloudStrategy()},
			RequestId:  fwmStrategyOrderConfigStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, fwmStrategyOrderConfigTestModel())}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, gotStrategyId, "DescribeStrategies must be addressed by the state id")

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, got.Id.ValueString())
	assert.Equal(t, fwmStrategyOrderConfigTestGroupId, got.GroupId.ValueString())
	assert.Equal(t, int64(1), got.Sequence.ValueInt64())
	assert.False(t, got.ReceiveAccount.IsNull(), "receive_account must be refreshed from the cloud")
	assert.Equal(t, fwmStrategyOrderConfigTestUin, fwmStrategyOrderConfigFirstSetString(t, got.ReceiveAccount))
	assert.Equal(t, fwmStrategyOrderConfigTestGroupIdIn, fwmStrategyOrderConfigFirstSetString(t, got.ReceiveGroup))
}

// TestFwmStrategyOrderConfigReadNotFound verifies that a describe answer
// without the strategy drops the resource from state.
func TestFwmStrategyOrderConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigDescribe(patches, fwmClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, fwmStrategyOrderConfigTestModel())}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	assert.True(t, readResp.State.Raw.IsNull(), "state should be removed after the strategy is confirmed gone")
}

// TestFwmStrategyOrderConfigReadApiError verifies a describe failure surfaces
// as an error diagnostic and keeps the state.
func TestFwmStrategyOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigDescribeApiError(patches, fwmClient)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, fwmStrategyOrderConfigTestModel())}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmStrategyOrderConfigUpdateSuccess verifies Update shares the write
// path, keeps the id of the existing state, and records the cloud-reported
// values after the write.
func TestFwmStrategyOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured *fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)

	updated := fwmStrategyOrderConfigTestCloudStrategy()
	updated.GroupId = fwmStrategyOrderConfigStr("fg-cloud-normalized")
	updated.ReceiveAccount = fwmStrategyOrderConfigTestReceiveAccount()
	stubFwmStrategyOrderConfigDescribe(patches, fwmClient, updated)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, fwmStrategyOrderConfigTestModel()),
			State: ctx.state(t, fwmStrategyOrderConfigTestModel()),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assert.NotNil(t, captured, "ModifyStrategy request is nil")
	if captured != nil {
		assert.NotNil(t, captured.StrategyId)
		if captured.StrategyId != nil {
			assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, *captured.StrategyId)
		}
		assert.NotNil(t, captured.ReceiveGroup, "receive_group must be sent")
	}

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, got.Id.ValueString(), "the id must stay the locator value")
	// The plan was known: the state keeps the planned values verbatim even
	// when the cloud read-back reports different values (the drift surfaces
	// through Read).
	assert.Equal(t, fwmStrategyOrderConfigTestGroupId, got.GroupId.ValueString())
}

// TestFwmStrategyOrderConfigUpdateApiError verifies a write failure surfaces
// as an error diagnostic.
func TestFwmStrategyOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigModifyApiError(patches, fwmClient)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, fwmStrategyOrderConfigTestModel()),
			State: ctx.state(t, fwmStrategyOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmStrategyOrderConfigDeleteIsNoop verifies Delete calls no API: the
// configuration belongs to its parent strategy.
func TestFwmStrategyOrderConfigDeleteIsNoop(t *testing.T) {
	ctx := newFwmStrategyOrderConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmStrategyOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmStrategyOrderConfigImportSuccess verifies the by-id import sets the
// locator attribute from the state id.
func TestFwmStrategyOrderConfigImportSuccess(t *testing.T) {
	ctx := newFwmStrategyOrderConfigTestContext(t)

	res, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	// Pre-populate the state with the full schema shape: ImportStatePassthroughID
	// rewrites the `id` attribute in place, which requires a valid object value.
	baseModel := fwmStrategyOrderConfigTestModel()
	baseModel.Id = types.StringNull()
	baseModel.StrategyId = types.StringNull()
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmStrategyOrderConfigTestStrategyId}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmStrategyOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmStrategyOrderConfigTestStrategyId, got.Id.ValueString())
		// The passthrough import only fills `id`; the locator attribute is
		// backfilled by the Read refresh that Terraform runs right after
		// the import.
		assert.True(t, got.StrategyId.IsNull(), "the locator is set by the follow-up Read refresh, not by the import")
	}
}
