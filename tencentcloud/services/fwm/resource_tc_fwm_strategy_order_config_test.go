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
	fwmStrategyOrderConfigTestStrategyId1 = "s-12345"
	fwmStrategyOrderConfigTestStrategyId2 = "s-67890"
	fwmStrategyOrderConfigTestStrategyId3 = "s-abcde"
	fwmStrategyOrderConfigTestStrategyId4 = "s-fghij"
	fwmStrategyOrderConfigTestProduct     = "cfw"
)

func fwmStrategyOrderConfigStr(v string) *string { return &v }

func fwmStrategyOrderConfigInt64(v int64) *int64 { return &v }

func fwmStrategyOrderConfigUint64(v uint64) *uint64 { return &v }

// fwmStrategyOrderConfigTestIds returns the ordered strategy ids of one exec
// area used across the tests.
func fwmStrategyOrderConfigTestIds() []string {
	return []string{
		fwmStrategyOrderConfigTestStrategyId1,
		fwmStrategyOrderConfigTestStrategyId2,
		fwmStrategyOrderConfigTestStrategyId3,
	}
}

// fwmStrategyOrderConfigTestList builds a string list value from ids.
func fwmStrategyOrderConfigTestList(ids ...string) types.List {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}

	return types.ListValueMust(types.StringType, values)
}

// fwmStrategyOrderConfigTestModel builds the terraform model used for
// plan/state: a pre list with 3 entries and a post list with 1 entry.
func fwmStrategyOrderConfigTestModel() svfwm.FwmStrategyOrderConfigResourceModel {
	return svfwm.FwmStrategyOrderConfigResourceModel{
		Id:                 types.StringNull(),
		Product:            types.StringValue(fwmStrategyOrderConfigTestProduct),
		PreStrategyIdList:  fwmStrategyOrderConfigTestList(fwmStrategyOrderConfigTestIds()...),
		PostStrategyIdList: fwmStrategyOrderConfigTestList(fwmStrategyOrderConfigTestStrategyId4),
	}
}

// patchFwmStrategyOrderConfigSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchFwmStrategyOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmStrategyOrderConfigModify stubs the ModifyStrategy API and captures
// every request in order.
func stubFwmStrategyOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture *[]*fwmv20250611.ModifyStrategyRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifyStrategy", func(request *fwmv20250611.ModifyStrategyRequest) (*fwmv20250611.ModifyStrategyResponse, error) {
		if capture != nil {
			*capture = append(*capture, request)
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

// stubFwmStrategyOrderConfigDescribeApiError stubs the DescribeStrategies API
// with a transport error: used to prove the write path never queries.
func stubFwmStrategyOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmStrategyOrderConfigDescribeByArea stubs DescribeStrategies with a
// per-area answer: the pre area returns the 3 test ids shuffled (Sequence 3,
// 1, 2 plus one unordered entry to skip); the post area returns its own id.
// It also records the seen (product, area) query pairs.
func stubFwmStrategyOrderConfigDescribeByArea(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, seenQueries *[]string) {
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		area := "unknown"
		if request.ExecArea != nil {
			area = *request.ExecArea
		}
		if seenQueries != nil {
			*seenQueries = append(*seenQueries, area+"@"+*request.Product)
		}

		if area == "pre" {
			return &fwmv20250611.DescribeStrategiesResponse{Response: &fwmv20250611.DescribeStrategiesResponseParams{
				TotalCount: fwmStrategyOrderConfigUint64(3),
				Strategies: []*fwmv20250611.StrategyResp{
					{StrategyId: fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestStrategyId3), Sequence: fwmStrategyOrderConfigInt64(3)},
					{StrategyId: fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestStrategyId1), Sequence: fwmStrategyOrderConfigInt64(1)},
					{StrategyId: fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestStrategyId2), Sequence: fwmStrategyOrderConfigInt64(2)},
					{StrategyId: fwmStrategyOrderConfigStr("s-no-seq")},
				},
				RequestId: fwmStrategyOrderConfigStr("fake-request-id"),
			}}, nil
		}

		if area == "post" {
			return &fwmv20250611.DescribeStrategiesResponse{Response: &fwmv20250611.DescribeStrategiesResponseParams{
				TotalCount: fwmStrategyOrderConfigUint64(1),
				Strategies: []*fwmv20250611.StrategyResp{
					{StrategyId: fwmStrategyOrderConfigStr(fwmStrategyOrderConfigTestStrategyId4), Sequence: fwmStrategyOrderConfigInt64(1)},
				},
				RequestId: fwmStrategyOrderConfigStr("fake-request-id"),
			}}, nil
		}

		return nil, fmt.Errorf("unexpected ExecArea %q", area)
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

// assertFwmStrategyOrderConfigSequence checks that one captured request
// carries the expected strategy id and the expected sequence value.
func assertFwmStrategyOrderConfigSequence(t *testing.T, request *fwmv20250611.ModifyStrategyRequest, index int, strategyId string, sequence int64) {
	t.Helper()

	if !assert.NotNil(t, request, "ModifyStrategy request %d is nil", index) {
		return
	}

	assert.NotNil(t, request.StrategyId, "request %d: StrategyId is nil", index)
	if request.StrategyId != nil {
		assert.Equal(t, strategyId, *request.StrategyId, "request %d: the strategy id must match the list entry", index)
	}

	assert.NotNil(t, request.Sequence, "request %d: Sequence is nil", index)
	if request.Sequence != nil {
		assert.Equal(t, sequence, *request.Sequence, "request %d: the sequence must follow the list position", index)
	}
}

// assertFwmStrategyOrderConfigCapturedOrder checks the captured write
// requests cover the pre list (Sequence 1..3) followed by the post list
// (Sequence 1), i.e. the two areas are ordered independently.
func assertFwmStrategyOrderConfigCapturedOrder(t *testing.T, captured []*fwmv20250611.ModifyStrategyRequest) {
	t.Helper()

	assert.Len(t, captured, 4, "one ModifyStrategy call per list entry across both areas")
	assertFwmStrategyOrderConfigSequence(t, captured[0], 0, fwmStrategyOrderConfigTestStrategyId1, 1)
	assertFwmStrategyOrderConfigSequence(t, captured[1], 1, fwmStrategyOrderConfigTestStrategyId2, 2)
	assertFwmStrategyOrderConfigSequence(t, captured[2], 2, fwmStrategyOrderConfigTestStrategyId3, 3)
	assertFwmStrategyOrderConfigSequence(t, captured[3], 3, fwmStrategyOrderConfigTestStrategyId4, 1)
}

// TestFwmStrategyOrderConfigCreateSuccess verifies Create calls ModifyStrategy
// once per list entry across both areas with independent ordering and records
// the product value as the state id.
func TestFwmStrategyOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured []*fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assertFwmStrategyOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmStrategyOrderConfigTestProduct, got.Id.ValueString(), "id must be the product value")
	assert.Equal(t, model.PreStrategyIdList, got.PreStrategyIdList, "the pre list must be recorded verbatim")
	assert.Equal(t, model.PostStrategyIdList, got.PostStrategyIdList, "the post list must be recorded verbatim")
}

// TestFwmStrategyOrderConfigCreateApiError verifies a write failure surfaces
// as an error diagnostic.
func TestFwmStrategyOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigModifyApiError(patches, fwmClient)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmStrategyOrderConfigCreateNoDescribe verifies the write path never
// queries DescribeStrategies (a plain for-loop write).
func TestFwmStrategyOrderConfigCreateNoDescribe(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured []*fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)
	// If the write path queried the describe API it would fail loudly here.
	stubFwmStrategyOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmStrategyOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create must not call DescribeStrategies: %v", createResp.Diagnostics.Errors())
	assert.Len(t, captured, 4)
}

// TestFwmStrategyOrderConfigReadSuccess verifies Read queries each exec area
// separately with ExecArea (pre, post), sorts the returned strategies by
// Sequence and records the StrategyId lists back into the matching attributes.
func TestFwmStrategyOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmStrategyOrderConfigDescribeByArea(patches, fwmClient, &seenQueries)

	model := fwmStrategyOrderConfigTestModel()
	model.PreStrategyIdList = types.ListNull(types.StringType)
	model.PostStrategyIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())
	assert.Equal(t, []string{"pre@" + fwmStrategyOrderConfigTestProduct, "post@" + fwmStrategyOrderConfigTestProduct}, seenQueries,
		"Read must query exactly the pre and post areas of the configured product")

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, model.Id, got.Id, "Read must keep the id verbatim")

	preElements := got.PreStrategyIdList.Elements()
	assert.Len(t, preElements, 3, "the unordered pre entry must be skipped")
	for i, want := range fwmStrategyOrderConfigTestIds() {
		strValue, ok := preElements[i].(types.String)
		if !ok {
			t.Fatalf("unexpected list element type %T", preElements[i])
		}
		assert.Equal(t, want, strValue.ValueString(), "pre element %d must follow the Sequence order", i)
	}

	postElements := got.PostStrategyIdList.Elements()
	assert.Len(t, postElements, 1)
	strValue, ok := postElements[0].(types.String)
	if !ok {
		t.Fatalf("unexpected list element type %T", postElements[0])
	}
	assert.Equal(t, fwmStrategyOrderConfigTestStrategyId4, strValue.ValueString())
}

// TestFwmStrategyOrderConfigReadEmpty verifies Read keeps a null state list
// untouched when the cloud reports an empty area (no spurious diff).
func TestFwmStrategyOrderConfigReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(fwmClient, "DescribeStrategies", func(request *fwmv20250611.DescribeStrategiesRequest) (*fwmv20250611.DescribeStrategiesResponse, error) {
		return &fwmv20250611.DescribeStrategiesResponse{Response: &fwmv20250611.DescribeStrategiesResponseParams{
			TotalCount: fwmStrategyOrderConfigUint64(0),
			Strategies: []*fwmv20250611.StrategyResp{},
			RequestId:  fwmStrategyOrderConfigStr("fake-request-id"),
		}}, nil
	})

	model := fwmStrategyOrderConfigTestModel()
	model.PreStrategyIdList = types.ListNull(types.StringType)
	model.PostStrategyIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.True(t, got.PreStrategyIdList.IsNull(), "a null list must stay null when the cloud area is empty")
	assert.True(t, got.PostStrategyIdList.IsNull(), "a null list must stay null when the cloud area is empty")
}

// TestFwmStrategyOrderConfigReadApiError verifies a describe failure surfaces
// as an error diagnostic and keeps the state.
func TestFwmStrategyOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmStrategyOrderConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmStrategyOrderConfigUpdateSuccess verifies Update shares the write
// path, keeps the id of the existing state, and applies the new order of
// both areas.
func TestFwmStrategyOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)

	var captured []*fwmv20250611.ModifyStrategyRequest
	stubFwmStrategyOrderConfigModify(patches, fwmClient, &captured)

	planModel := fwmStrategyOrderConfigTestModel()
	stateModel := fwmStrategyOrderConfigTestModel()
	stateModel.Id = types.StringValue(fwmStrategyOrderConfigTestProduct)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assertFwmStrategyOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmStrategyOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmStrategyOrderConfigTestProduct, got.Id.ValueString(), "the id must be carried over from the existing state")
	assert.Equal(t, planModel.PreStrategyIdList, got.PreStrategyIdList)
	assert.Equal(t, planModel.PostStrategyIdList, got.PostStrategyIdList)
}

// TestFwmStrategyOrderConfigUpdateApiError verifies a write failure surfaces
// as an error diagnostic.
func TestFwmStrategyOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigModifyApiError(patches, fwmClient)

	planModel := fwmStrategyOrderConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmStrategyOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, fwmStrategyOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmStrategyOrderConfigDeleteIsNoop verifies Delete calls no API: the
// resource only applies an ordering to strategies it does not own.
func TestFwmStrategyOrderConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmStrategyOrderConfigTestContext(t)
	fwmClient := patchFwmStrategyOrderConfigSdkClient(patches, ctx.client)
	stubFwmStrategyOrderConfigModifyApiError(patches, fwmClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmStrategyOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmStrategyOrderConfigImportSuccess verifies the import addresses the
// resource by its product: the given string is stored verbatim in the id
// attribute; the lists stay null and are backfilled by the user
// configuration after the import.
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
	baseModel.PreStrategyIdList = types.ListNull(types.StringType)
	baseModel.PostStrategyIdList = types.ListNull(types.StringType)
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmStrategyOrderConfigTestProduct}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmStrategyOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmStrategyOrderConfigTestProduct, got.Id.ValueString(), "the import must store the product verbatim")
		assert.Equal(t, fwmStrategyOrderConfigTestProduct, got.Product.ValueString(), "the import must also fill the product attribute, otherwise the next apply forces a replacement")
		assert.True(t, got.PreStrategyIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
		assert.True(t, got.PostStrategyIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
	}
}
