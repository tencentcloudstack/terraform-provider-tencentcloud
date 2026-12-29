package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneStartTrainingTaskTestId      = "task-12345"
	tioneStartTrainingTaskTestProject = "proj-12345"
)

func tioneStartTrainingTaskStr(v string) *string { return &v }

// tioneStartTrainingTaskTestDetail builds the TrainingTaskDetail the cloud
// reports for DescribeTrainingTask.
func tioneStartTrainingTaskTestDetail(status string) *tionev20211111.TrainingTaskDetail {
	return &tionev20211111.TrainingTaskDetail{
		Id:     tioneStartTrainingTaskStr(tioneStartTrainingTaskTestId),
		Status: tioneStartTrainingTaskStr(status),
	}
}

// tioneStartTrainingTaskTestTimeoutsAttrTypes lists the stages of the
// `timeouts` block.
func tioneStartTrainingTaskTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

// tioneStartTrainingTaskTestTimeouts is a short user-supplied timeouts value
// so wait-path cases finish in seconds.
func tioneStartTrainingTaskTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(tioneStartTrainingTaskTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue("5s"),
		"update": types.StringValue("5s"),
	})}
}

// tioneStartTrainingTaskTestModel builds the terraform model used for
// plan/state; every unset attribute carries an explicit typed null value.
func tioneStartTrainingTaskTestModel() svtione.TioneStartTrainingTaskResourceModel {
	return svtione.TioneStartTrainingTaskResourceModel{
		Id:             types.StringValue(tioneStartTrainingTaskTestId),
		TrainingTaskId: types.StringValue(tioneStartTrainingTaskTestId),
		TiProjectId:    types.StringValue(tioneStartTrainingTaskTestProject),
		Status:         types.StringValue(svtione.TioneTrainingTaskStatusRunning),
		Timeouts:       tioneStartTrainingTaskTestTimeouts(),
	}
}

// tioneStartTrainingTaskTestCreatePlan is the plan of a real CREATE: `id` is
// UNKNOWN and an omitted status is UNKNOWN too (UseStateForUnknown has no
// prior state on create); the plain Optional ti_project_id keeps its
// configured value.
func tioneStartTrainingTaskTestCreatePlan() svtione.TioneStartTrainingTaskResourceModel {
	m := tioneStartTrainingTaskTestModel()
	m.Id = types.StringUnknown()
	m.Status = types.StringUnknown()

	return m
}

// tioneStartTrainingTaskTestUpdatePlan is the plan of a real UPDATE with the
// status attribute omitted: UseStateForUnknown keeps the prior state value
// (not unknown, so Update must not treat it as a request); `id` and the
// configured ti_project_id keep their known values.
func tioneStartTrainingTaskTestUpdatePlan() svtione.TioneStartTrainingTaskResourceModel {
	return tioneStartTrainingTaskTestModel()
}

// patchTioneStartTrainingTaskSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchTioneStartTrainingTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneStartTrainingTaskDescribe stubs DescribeTrainingTask to answer
// with the given status on every call (nil detail = fwHelper.ErrNotFound).
func stubTioneStartTrainingTaskDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, status string) {
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		var detail *tionev20211111.TrainingTaskDetail
		if status != "" {
			detail = tioneStartTrainingTaskTestDetail(status)
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: detail,
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
}

// tioneStartTrainingTaskTestContext wires the resource to a configured client.
type tioneStartTrainingTaskTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneStartTrainingTaskTestContext(t *testing.T) *tioneStartTrainingTaskTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneStartTrainingTaskResource()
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

	return &tioneStartTrainingTaskTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *tioneStartTrainingTaskTestContext) plan(t *testing.T, m svtione.TioneStartTrainingTaskResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneStartTrainingTaskTestContext) config(t *testing.T, m svtione.TioneStartTrainingTaskResourceModel) tfsdk.Config {
	t.Helper()

	plan := c.plan(t, m)

	return tfsdk.Config{Schema: c.schema, Raw: plan.Raw}
}

func (c *tioneStartTrainingTaskTestContext) state(t *testing.T, m svtione.TioneStartTrainingTaskResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTioneStartTrainingTaskCreateSuccess verifies Create takes the state id
// from the locator input, sends the start request with every configured
// field, waits for RUNNING and records the cloud-reported values.
func TestTioneStartTrainingTaskCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		captured = request

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// Pre-create check answers STOPPED; after the start the task is RUNNING.
	describeCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		describeCalls++
		status := "STOPPED"
		if describeCalls > 1 {
			status = svtione.TioneTrainingTaskStatusRunning
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(status),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneStartTrainingTaskTestCreatePlan()
	model.Status = types.StringValue(svtione.TioneTrainingTaskStatusRunning)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create should not warn for a task that is not running, got %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("StartTrainingTask request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneStartTrainingTaskTestId {
		t.Errorf("request Id = %v, want %q: the locator must be sent", captured.Id, tioneStartTrainingTaskTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneStartTrainingTaskTestProject {
		t.Errorf("request TiProjectId = %v, want %q", captured.TiProjectId, tioneStartTrainingTaskTestProject)
	}
	if describeCalls < 2 {
		t.Errorf("DescribeTrainingTask called %d times, want the pre-create check plus the wait/read-back", describeCalls)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneStartTrainingTaskTestId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), tioneStartTrainingTaskTestId)
	}
	if got.TiProjectId.ValueString() != tioneStartTrainingTaskTestProject {
		t.Errorf("ti_project_id = %q, want the planned value %q", got.TiProjectId.ValueString(), tioneStartTrainingTaskTestProject)
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskCreateWarnsWhenRunning verifies Create warns
// (instead of erroring) when the task is already running.
func TestTioneStartTrainingTaskCreateWarnsWhenRunning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodReturn(tioneClient, "StartTrainingTask", &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
		RequestId: tioneStartTrainingTaskStr("fake-request-id"),
	}}, nil)
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusRunning)

	model := tioneStartTrainingTaskTestCreatePlan()
	model.Status = types.StringValue(svtione.TioneTrainingTaskStatusRunning)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create should warn when the training task is already running")
	}
}

// TestTioneStartTrainingTaskCreateOmitsUnsetProject verifies a null
// ti_project_id is left out of both the start and the describe requests.
func TestTioneStartTrainingTaskCreateOmitsUnsetProject(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		captured = request

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	var capturedDescribeProject *string
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		capturedDescribeProject = request.TiProjectId

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(svtione.TioneTrainingTaskStatusRunning),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneStartTrainingTaskTestCreatePlan()
	model.TiProjectId = types.StringNull()
	model.Status = types.StringValue(svtione.TioneTrainingTaskStatusRunning)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || captured.TiProjectId != nil {
		t.Errorf("start request TiProjectId = %v, want it omitted (planned null)", captured)
	}
	if capturedDescribeProject != nil {
		t.Errorf("describe request TiProjectId = %v, want it omitted (planned null)", *capturedDescribeProject)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.TiProjectId.IsNull() {
		t.Errorf("ti_project_id = %v, want null", got.TiProjectId)
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskCreateWaitTimeout verifies a task that never
// reaches RUNNING fails the apply within the short user timeout.
func TestTioneStartTrainingTaskCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodReturn(tioneClient, "StartTrainingTask", &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
		RequestId: tioneStartTrainingTaskStr("fake-request-id"),
	}}, nil)
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, "STARTING")

	model := tioneStartTrainingTaskTestCreatePlan()
	model.Status = types.StringValue(svtione.TioneTrainingTaskStatusRunning)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the task never reaches the desired status")
	}
}

// TestTioneStartTrainingTaskCreateApiError verifies a start failure surfaces
// as an error diagnostic.
func TestTioneStartTrainingTaskCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, "STOPPED")
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		return nil, fmt.Errorf("start failed")
	})

	model := tioneStartTrainingTaskTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneStartTrainingTaskReadSuccess verifies Read addresses the task by
// the state id, passes the configured workspace and refreshes the status.
func TestTioneStartTrainingTaskReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var gotId, gotProject string
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		if request.Id != nil {
			gotId = *request.Id
		}
		if request.TiProjectId != nil {
			gotProject = *request.TiProjectId
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(svtione.TioneTrainingTaskStatusRunning),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneStartTrainingTaskTestModel()
	model.Status = types.StringValue("STARTING")
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotId != tioneStartTrainingTaskTestId {
		t.Errorf("DescribeTrainingTask called with Id %q, want %q", gotId, tioneStartTrainingTaskTestId)
	}
	if gotProject != tioneStartTrainingTaskTestProject {
		t.Errorf("DescribeTrainingTask called with TiProjectId %q, want %q", gotProject, tioneStartTrainingTaskTestProject)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want the cloud value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskReadAfterImport verifies Read fills the locator,
// the workspace and the status from the cloud when only the id is known.
func TestTioneStartTrainingTaskReadAfterImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(svtione.TioneTrainingTaskStatusRunning),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	imported := svtione.TioneStartTrainingTaskResourceModel{
		Id:             types.StringValue(tioneStartTrainingTaskTestId),
		TrainingTaskId: types.StringNull(),
		TiProjectId:    types.StringNull(),
		Status:         types.StringNull(),
		Timeouts:       tioneStartTrainingTaskTestTimeouts(),
	}
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TrainingTaskId.ValueString() != tioneStartTrainingTaskTestId {
		t.Errorf("training_task_id = %q, want %q (split back out of the id)", got.TrainingTaskId.ValueString(), tioneStartTrainingTaskTestId)
	}
	// ti_project_id is write-only on the cloud side (DescribeTrainingTask does
	// not report it), so Read keeps the state value instead of inventing one.
	if !got.TiProjectId.IsNull() {
		t.Errorf("ti_project_id = %v, want it to keep the state value null", got.TiProjectId)
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want the cloud value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskReadNotFound verifies that a describe answer
// without a task detail (fwHelper.ErrNotFound) drops the resource from state.
func TestTioneStartTrainingTaskReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, "")

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneStartTrainingTaskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneStartTrainingTaskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the training task is confirmed gone")
	}
}

// TestTioneStartTrainingTaskReadApiError verifies a describe failure surfaces
// as an error diagnostic.
func TestTioneStartTrainingTaskReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneStartTrainingTaskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneStartTrainingTaskTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestTioneStartTrainingTaskUpdateRestartsOnProjectChange verifies Update
// calls the write API when a covered field changed and keeps the id.
func TestTioneStartTrainingTaskUpdateRestartsOnProjectChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		captured = request

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusRunning)

	plan := tioneStartTrainingTaskTestUpdatePlan()
	plan.TiProjectId = types.StringValue("proj-other")
	state := tioneStartTrainingTaskTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, plan), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StartTrainingTask request is nil: a change of a covered field must call the write API")
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != "proj-other" {
		t.Errorf("request TiProjectId = %v, want proj-other", captured.TiProjectId)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneStartTrainingTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneStartTrainingTaskTestId)
	}
	if got.TiProjectId.ValueString() != "proj-other" {
		t.Errorf("ti_project_id = %q, want the planned value proj-other", got.TiProjectId.ValueString())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want the read-back value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskUpdateSkipsWriteWhenUnchanged verifies Update
// only reads the task back (no start request) when no covered field changed,
// and still resolves the unknown status.
func TestTioneStartTrainingTaskUpdateSkipsWriteWhenUnchanged(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	startCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		startCalls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusRunning)

	state := tioneStartTrainingTaskTestModel()
	state.Status = types.StringValue("STARTING")
	plan := tioneStartTrainingTaskTestUpdatePlan()
	plan.Status = types.StringValue("STARTING")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, plan), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if startCalls != 0 {
		t.Errorf("StartTrainingTask called %d times, want 0 when no covered field changed", startCalls)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// status was configured in the plan, so the apply read-back keeps the
	// planned value verbatim (plan-equality); only a value planned unknown
	// would adopt the cloud-reported one.
	if got.Status.ValueString() != "STARTING" {
		t.Errorf("status = %q, want the planned value STARTING kept verbatim", got.Status.ValueString())
	}
}

// TestTioneStartTrainingTaskDeleteIsNoop verifies Delete calls no API: start
// and stop are both driven by the status attribute through Update.
func TestTioneStartTrainingTaskDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var calls int
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		calls++

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		calls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		calls++

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(svtione.TioneTrainingTaskStatusRunning),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneStartTrainingTaskTestModel()
	var deleteResp resource.DeleteResponse
	deleteResp.State = ctx.state(t, model)
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if calls != 0 {
		t.Errorf("API called %d times, want 0: Delete must be a no-op", calls)
	}
}

// TestTioneStartTrainingTaskUpdateStopsWhenStatusStopped verifies Update calls
// StopTrainingTask (never StartTrainingTask) when the status attribute is
// set to STOPPED, and records STOPPED.
func TestTioneStartTrainingTaskUpdateStopsWhenStatusStopped(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var stopCalls, startCalls int
	var captured *tionev20211111.StopTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		stopCalls++
		captured = request

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		startCalls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusStopped)

	plan := tioneStartTrainingTaskTestModel()
	plan.Status = types.StringValue(svtione.TioneTrainingTaskStatusStopped)
	state := tioneStartTrainingTaskTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, plan), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if startCalls != 0 || stopCalls != 1 {
		t.Errorf("StartTrainingTask called %d times / StopTrainingTask called %d times, want 0 / 1", startCalls, stopCalls)
	}
	if captured == nil || captured.Id == nil || *captured.Id != tioneStartTrainingTaskTestId {
		t.Errorf("stop request = %+v, want Id %q", captured, tioneStartTrainingTaskTestId)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusStopped {
		t.Errorf("status = %q, want the requested value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusStopped)
	}
}

// TestTioneStartTrainingTaskUpdateRestartsWhenStatusRunning verifies Update
// calls StartTrainingTask (never StopTrainingTask) when the status attribute
// is set back to RUNNING from a STOPPED state.
func TestTioneStartTrainingTaskUpdateRestartsWhenStatusRunning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var stopCalls, startCalls int
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		stopCalls++

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		startCalls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusRunning)

	plan := tioneStartTrainingTaskTestModel()
	state := tioneStartTrainingTaskTestModel()
	state.Status = types.StringValue(svtione.TioneTrainingTaskStatusStopped)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, plan), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if startCalls != 1 || stopCalls != 0 {
		t.Errorf("StartTrainingTask called %d times / StopTrainingTask called %d times, want 1 / 0", startCalls, stopCalls)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusRunning {
		t.Errorf("status = %q, want the requested value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusRunning)
	}
}

// TestTioneStartTrainingTaskCreateStopsWhenStatusStopped verifies Create with
// status = STOPPED calls StopTrainingTask and waits for STOPPED.
func TestTioneStartTrainingTaskCreateStopsWhenStatusStopped(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var stopCalls, startCalls int
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		stopCalls++

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		startCalls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	describeCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		describeCalls++
		status := svtione.TioneTrainingTaskStatusRunning
		if describeCalls > 1 {
			status = svtione.TioneTrainingTaskStatusStopped
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneStartTrainingTaskTestDetail(status),
			RequestId:          tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneStartTrainingTaskTestCreatePlan()
	model.Status = types.StringValue(svtione.TioneTrainingTaskStatusStopped)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if startCalls != 0 || stopCalls != 1 {
		t.Errorf("StartTrainingTask called %d times / StopTrainingTask called %d times, want 0 / 1", startCalls, stopCalls)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusStopped {
		t.Errorf("status = %q, want the requested value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusStopped)
	}
}

// TestTioneStartTrainingTaskCreateOmitsStatusCallsNoWrite verifies Create with
// the status attribute omitted calls no write API and only reads the task
// back (the status attribute is not required).
func TestTioneStartTrainingTaskCreateOmitsStatusCallsNoWrite(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var calls int
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		calls++

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(request *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		calls++

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskDescribe(patches, tioneClient, svtione.TioneTrainingTaskStatusStopped)

	model := tioneStartTrainingTaskTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if calls != 0 {
		t.Errorf("write API called %d times, want 0 when status is omitted", calls)
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != svtione.TioneTrainingTaskStatusStopped {
		t.Errorf("status = %q, want the cloud value %q", got.Status.ValueString(), svtione.TioneTrainingTaskStatusStopped)
	}
}

// tioneStartTrainingTaskTestTimeoutsWith builds a timeouts value with the
// given stage spellings.
func tioneStartTrainingTaskTestTimeoutsWith(create, update string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(tioneStartTrainingTaskTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue(create),
		"update": types.StringValue(update),
	})}
}

// TestTioneStartTrainingTaskModifyPlanEquivalentsTimeoutSpelling verifies
// ModifyPlan keeps the state spelling of a `timeouts` stage whose configured
// duration is equivalent (`15m0s` in config vs `15m` in state), so the
// resource does not plan a permanent in-place diff after `terraform import`.
func TestTioneStartTrainingTaskModifyPlanEquivalentsTimeoutSpelling(t *testing.T) {
	ctx := newTioneStartTrainingTaskTestContext(t)

	state := tioneStartTrainingTaskTestModel()
	state.Timeouts = tioneStartTrainingTaskTestTimeoutsWith("15m", "15m")

	config := state
	config.Timeouts = tioneStartTrainingTaskTestTimeoutsWith("15m0s", "15m0s")
	plan := config

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	svtione.NewTioneStartTrainingTaskResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctx.config(t, config),
			Plan:   ctx.plan(t, plan),
			State:  ctx.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	if !got.Timeouts.Equal(state.Timeouts) {
		t.Errorf("timeouts = %v, want the state spelling %v for an equivalent duration", got.Timeouts, state.Timeouts)
	}
}

// TestTioneStartTrainingTaskModifyPlanKeepsDifferentTimeout verifies a
// genuinely different configured duration still produces the normal diff.
func TestTioneStartTrainingTaskModifyPlanKeepsDifferentTimeout(t *testing.T) {
	ctx := newTioneStartTrainingTaskTestContext(t)

	state := tioneStartTrainingTaskTestModel()
	state.Timeouts = tioneStartTrainingTaskTestTimeoutsWith("15m", "15m")

	config := state
	config.Timeouts = tioneStartTrainingTaskTestTimeoutsWith("20m", "20m")
	plan := config

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	svtione.NewTioneStartTrainingTaskResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctx.config(t, config),
			Plan:   ctx.plan(t, plan),
			State:  ctx.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	if !got.Timeouts.Equal(config.Timeouts) {
		t.Errorf("timeouts = %v, want the configured value %v kept as a real diff", got.Timeouts, config.Timeouts)
	}
}

// TestTioneStartTrainingTaskModifyPlanAfterImport verifies that a state
// without the `timeouts` block (right after `terraform import`) is left to
// the normal plan: the helper must not error and must not invent a block.
func TestTioneStartTrainingTaskModifyPlanAfterImport(t *testing.T) {
	ctx := newTioneStartTrainingTaskTestContext(t)

	state := tioneStartTrainingTaskTestModel()
	state.Timeouts = resourcetimeouts.Value{Object: types.ObjectNull(tioneStartTrainingTaskTestTimeoutsAttrTypes())}

	config := state
	config.Timeouts = tioneStartTrainingTaskTestTimeoutsWith("15m", "15m")
	plan := config

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	svtione.NewTioneStartTrainingTaskResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctx.config(t, config),
			Plan:   ctx.plan(t, plan),
			State:  ctx.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svtione.TioneStartTrainingTaskResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	if !got.Timeouts.Equal(config.Timeouts) {
		t.Errorf("timeouts = %v, want the configured value %v (first apply after import adds the block)", got.Timeouts, config.Timeouts)
	}
}

// TestTioneStartTrainingTaskMetadata verifies the registered type name.
func TestTioneStartTrainingTaskMetadata(t *testing.T) {
	res := svtione.NewTioneStartTrainingTaskResource()

	var metadataResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_tione_start_training_task" {
		t.Errorf("TypeName = %q, want tencentcloud_tione_start_training_task", metadataResp.TypeName)
	}
}

// TestTioneStartTrainingTaskSchema verifies the schema contract the sibling
// documentation describes: status is Optional+Computed and only accepts the
// requested values RUNNING / STOPPED, training_task_id is Required, and the
// timeouts block exposes exactly the create / update stages.
func TestTioneStartTrainingTaskSchema(t *testing.T) {
	ctx := newTioneStartTrainingTaskTestContext(t)

	statusAttr, ok := ctx.schema.Attributes["status"]
	if !ok {
		t.Fatal("status attribute is missing")
	}
	if !statusAttr.IsOptional() || !statusAttr.IsComputed() {
		t.Errorf("status must be Optional+Computed, got optional=%v computed=%v", statusAttr.IsOptional(), statusAttr.IsComputed())
	}
	statusStringAttr, ok := statusAttr.(schema.StringAttribute)
	if !ok {
		t.Fatalf("status attribute has type %T, want schema.StringAttribute", statusAttr)
	}
	if len(statusStringAttr.Validators) != 1 {
		t.Fatalf("status must carry exactly one validator, got %d", len(statusStringAttr.Validators))
	}
	statusValidator := statusStringAttr.Validators[0]
	validateStatus := func(value string) bool {
		var validateResp validator.StringResponse
		statusValidator.ValidateString(context.Background(),
			validator.StringRequest{Path: path.Root("status"), ConfigValue: types.StringValue(value)},
			&validateResp,
		)

		return !validateResp.Diagnostics.HasError()
	}
	for _, value := range []string{"RUNNING", "STOPPED"} {
		if !validateStatus(value) {
			t.Errorf("status %q should be accepted by the validator", value)
		}
	}
	for _, value := range []string{"STARTING", "running", "SUCCEED"} {
		if validateStatus(value) {
			t.Errorf("status %q should be rejected by the validator", value)
		}
	}

	locatorAttr, ok := ctx.schema.Attributes["training_task_id"]
	if !ok || !locatorAttr.IsRequired() {
		t.Errorf("training_task_id must be Required, got %+v", locatorAttr)
	}

	timeoutsBlock, ok := ctx.schema.Blocks["timeouts"]
	if !ok {
		t.Fatal("timeouts block is missing")
	}
	nested, ok := timeoutsBlock.(schema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T, want schema.SingleNestedBlock", timeoutsBlock)
	}
	for _, stage := range []string{"create", "update"} {
		if _, ok := nested.Attributes[stage]; !ok {
			t.Errorf("timeouts block is missing the %s stage", stage)
		}
	}
	if _, ok := nested.Attributes["delete"]; ok {
		t.Error("timeouts block must not expose a delete stage: Delete is a no-op")
	}
}
