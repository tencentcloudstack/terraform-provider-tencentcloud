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

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipScanTaskTestId         = "csip-main-task-12345"
	csipScanTaskTestMemberId   = "mem-6wfo0fzks3"
	csipScanTaskTestTaskMode   = int64(3)
	csipScanTaskTestRuleId     = "tc_003"
	csipScanTaskTestStandardId = int64(5)
	csipScanTaskTestStatus     = "completed"
)

func csipScanTaskStr(v string) *string { return &v }

// csipScanTaskTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an EXPLICIT TYPED null value; the resource declares
// no `timeouts` block (purely synchronous APIs), so the model has no Timeouts
// field.
func csipScanTaskTestModel() svcsip.CsipScanTaskResourceModel {
	return svcsip.CsipScanTaskResourceModel{
		Id:          types.StringNull(),
		MemberId:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue(csipScanTaskTestMemberId)}),
		TaskMode:    types.Int64Value(csipScanTaskTestTaskMode),
		RuleIDs:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue(csipScanTaskTestRuleId)}),
		StandardIDs: types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(csipScanTaskTestStandardId)}),
	}
}

// csipScanTaskTestStateModel is csipScanTaskTestModel with the id already
// set, the shape a state carries between apply and refresh.
func csipScanTaskTestStateModel() svcsip.CsipScanTaskResourceModel {
	m := csipScanTaskTestModel()
	m.Id = types.StringValue(csipScanTaskTestId)

	return m
}

// csipScanTaskTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type csipScanTaskTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipScanTaskTestContext(t *testing.T) *csipScanTaskTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipScanTaskResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: connectivityClient}},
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

	return &csipScanTaskTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *csipScanTaskTestContext) plan(t *testing.T, m svcsip.CsipScanTaskResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipScanTaskTestContext) state(t *testing.T, m svcsip.CsipScanTaskResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchCsipScanTaskSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next (the two-level
// mode; the service method itself is never patched).
func patchCsipScanTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipScanTaskStatus stubs the exact-query describe API with a found task.
func stubCsipScanTaskStatus(patches *gomonkey.Patches, csipClient *csipv20221121.Client) {
	patches.ApplyMethodFunc(csipClient, "DescribeScanTaskStatus", func(req *csipv20221121.DescribeScanTaskStatusRequest) (*csipv20221121.DescribeScanTaskStatusResponse, error) {
		return &csipv20221121.DescribeScanTaskStatusResponse{Response: &csipv20221121.DescribeScanTaskStatusResponseParams{
			TaskID:    csipScanTaskStr(csipScanTaskTestId),
			Status:    csipScanTaskStr(csipScanTaskTestStatus),
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})
}

// TestCsipScanTaskMetadataAndSchema verifies the registered type name and the
// schema attribute flags.
func TestCsipScanTaskMetadataAndSchema(t *testing.T) {
	ctx := newCsipScanTaskTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_csip_scan_task" {
		t.Errorf("TypeName = %q, want %q", metadataResp.TypeName, "tencentcloud_csip_scan_task")
	}

	attributes := ctx.schema.Attributes
	id, ok := attributes["id"].(schema.StringAttribute)
	if !ok || !id.Computed {
		t.Errorf("id must be a Computed StringAttribute, got %#v", attributes["id"])
	}
	for _, name := range []string{"member_id", "rule_ids", "standard_ids"} {
		attr, ok := attributes[name].(schema.SetAttribute)
		if !ok || !attr.Optional {
			t.Errorf("%s must be an Optional SetAttribute, got %#v", name, attributes[name])
		}
	}
	taskMode, ok := attributes["task_mode"].(schema.Int64Attribute)
	if !ok || !taskMode.Optional {
		t.Errorf("task_mode must be an Optional Int64Attribute, got %#v", attributes["task_mode"])
	}
}

// TestCsipScanTaskCreateSuccess verifies that Create sends every request
// field and records the returned task id in the state.
func TestCsipScanTaskCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)

	var captured *csipv20221121.CreateScanTaskRequest
	patches.ApplyMethodFunc(csipClient, "CreateScanTask", func(req *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		captured = req

		return &csipv20221121.CreateScanTaskResponse{Response: &csipv20221121.CreateScanTaskResponseParams{
			TaskID:    csipScanTaskStr(csipScanTaskTestId),
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})

	model := csipScanTaskTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateScanTask request is nil")
	}
	if len(captured.MemberId) != 1 || captured.MemberId[0] == nil || *captured.MemberId[0] != csipScanTaskTestMemberId {
		t.Errorf("create request member_id = %v, want [%q]", captured.MemberId, csipScanTaskTestMemberId)
	}
	if captured.TaskMode == nil || *captured.TaskMode != uint64(csipScanTaskTestTaskMode) {
		t.Errorf("create request task_mode = %v, want %d", captured.TaskMode, csipScanTaskTestTaskMode)
	}
	if len(captured.RuleIDs) != 1 || captured.RuleIDs[0] == nil || *captured.RuleIDs[0] != csipScanTaskTestRuleId {
		t.Errorf("create request rule_ids = %v, want [%q]", captured.RuleIDs, csipScanTaskTestRuleId)
	}
	if len(captured.StandardIDs) != 1 || captured.StandardIDs[0] == nil || *captured.StandardIDs[0] != uint64(csipScanTaskTestStandardId) {
		t.Errorf("create request standard_ids = %v, want [%d]", captured.StandardIDs, csipScanTaskTestStandardId)
	}

	var got svcsip.CsipScanTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipScanTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), csipScanTaskTestId)
	}
	if got.TaskMode.ValueInt64() != csipScanTaskTestTaskMode {
		t.Errorf("task_mode = %d, want %d", got.TaskMode.ValueInt64(), csipScanTaskTestTaskMode)
	}
}

// TestCsipScanTaskCreateOmittedOptional verifies that omitted Optional
// attributes are not sent to the API.
func TestCsipScanTaskCreateOmittedOptional(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)

	var captured *csipv20221121.CreateScanTaskRequest
	patches.ApplyMethodFunc(csipClient, "CreateScanTask", func(req *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		captured = req

		return &csipv20221121.CreateScanTaskResponse{Response: &csipv20221121.CreateScanTaskResponseParams{
			TaskID:    csipScanTaskStr(csipScanTaskTestId),
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})

	model := csipScanTaskTestModel()
	model.MemberId = types.SetNull(types.StringType)
	model.TaskMode = types.Int64Null()
	model.RuleIDs = types.SetNull(types.StringType)
	model.StandardIDs = types.SetNull(types.Int64Type)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateScanTask request is nil")
	}
	if captured.MemberId != nil || captured.TaskMode != nil || captured.RuleIDs != nil || captured.StandardIDs != nil {
		t.Errorf("omitted attributes must not be sent, got member_id=%v task_mode=%v rule_ids=%v standard_ids=%v",
			captured.MemberId, captured.TaskMode, captured.RuleIDs, captured.StandardIDs)
	}
}

// TestCsipScanTaskCreateEmptyId verifies that Create fails loudly when the
// API returns no task id.
func TestCsipScanTaskCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "CreateScanTask", func(req *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		return &csipv20221121.CreateScanTaskResponse{Response: &csipv20221121.CreateScanTaskResponseParams{
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipScanTaskTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, csipScanTaskTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty task id")
	}
}

// TestCsipScanTaskCreateApiError verifies API failures surface as errors.
func TestCsipScanTaskCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "CreateScanTask", func(req *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, csipScanTaskTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, csipScanTaskTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipScanTaskReadSuccess verifies Read passes the tracked id (and the
// member id) to the describe request and keeps the state.
func TestCsipScanTaskReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)

	var gotTaskId string
	var gotMemberId []string
	patches.ApplyMethodFunc(csipClient, "DescribeScanTaskStatus", func(req *csipv20221121.DescribeScanTaskStatusRequest) (*csipv20221121.DescribeScanTaskStatusResponse, error) {
		if req.TaskID != nil {
			gotTaskId = *req.TaskID
		}
		for _, m := range req.MemberId {
			if m != nil {
				gotMemberId = append(gotMemberId, *m)
			}
		}

		return &csipv20221121.DescribeScanTaskStatusResponse{Response: &csipv20221121.DescribeScanTaskStatusResponseParams{
			TaskID:    csipScanTaskStr(csipScanTaskTestId),
			Status:    csipScanTaskStr(csipScanTaskTestStatus),
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipScanTaskTestStateModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipScanTaskTestStateModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTaskId != csipScanTaskTestId {
		t.Errorf("DescribeScanTaskStatus called with %q, want %q", gotTaskId, csipScanTaskTestId)
	}
	if len(gotMemberId) != 1 || gotMemberId[0] != csipScanTaskTestMemberId {
		t.Errorf("DescribeScanTaskStatus member_id = %v, want [%q]", gotMemberId, csipScanTaskTestMemberId)
	}

	var got svcsip.CsipScanTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipScanTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), csipScanTaskTestId)
	}
	if got.TaskMode.ValueInt64() != csipScanTaskTestTaskMode {
		t.Errorf("task_mode = %d, want %d", got.TaskMode.ValueInt64(), csipScanTaskTestTaskMode)
	}
}

// TestCsipScanTaskReadNotFound verifies that a describe answer without a
// task id drops the resource from state (confirmed not-found).
func TestCsipScanTaskReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeScanTaskStatus", func(req *csipv20221121.DescribeScanTaskStatusRequest) (*csipv20221121.DescribeScanTaskStatusResponse, error) {
		return &csipv20221121.DescribeScanTaskStatusResponse{Response: &csipv20221121.DescribeScanTaskStatusResponseParams{
			RequestId: csipScanTaskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipScanTaskTestStateModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipScanTaskTestStateModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the scan task is confirmed gone")
	}
}

// TestCsipScanTaskReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it).
func TestCsipScanTaskReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeScanTaskStatus", func(req *csipv20221121.DescribeScanTaskStatusRequest) (*csipv20221121.DescribeScanTaskStatusResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipScanTaskTestStateModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipScanTaskTestStateModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCsipScanTaskUpdatePersistsPlan verifies the no-op Update persists the
// plan and never calls a write API (the resource has no update API; every
// configurable attribute forces a replacement instead).
func TestCsipScanTaskUpdatePersistsPlan(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)

	createCalls := 0
	patches.ApplyMethodFunc(csipClient, "CreateScanTask", func(req *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		createCalls++

		return nil, fmt.Errorf("the create API must not be called")
	})
	stubCsipScanTaskStatus(patches, csipClient)

	plannedModel := csipScanTaskTestStateModel()
	plannedModel.TaskMode = types.Int64Value(7)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipScanTaskTestStateModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, csipScanTaskTestStateModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if createCalls != 0 {
		t.Errorf("CreateScanTask was called %d time(s) by Update", createCalls)
	}

	var got svcsip.CsipScanTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TaskMode.ValueInt64() != 7 {
		t.Errorf("task_mode = %d, want the planned 7", got.TaskMode.ValueInt64())
	}
	if got.Id.ValueString() != csipScanTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), csipScanTaskTestId)
	}
}

// TestCsipScanTaskDeleteSuccess verifies Delete contacts no API (no delete
// API exists for a scan task; destroying only removes the state).
func TestCsipScanTaskDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipScanTaskTestContext(t)
	csipClient := patchCsipScanTaskSdkClient(patches, ctx.client)

	describeCalls := 0
	patches.ApplyMethodFunc(csipClient, "DescribeScanTaskStatus", func(req *csipv20221121.DescribeScanTaskStatusRequest) (*csipv20221121.DescribeScanTaskStatusResponse, error) {
		describeCalls++

		return nil, fmt.Errorf("the describe API must not be called by Delete")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipScanTaskTestStateModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if describeCalls != 0 {
		t.Errorf("DescribeScanTaskStatus was called %d time(s) by Delete", describeCalls)
	}
}
