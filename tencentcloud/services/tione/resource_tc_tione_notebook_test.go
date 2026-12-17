package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneNotebookTestId        = "nb-123456789"
	tioneNotebookTestProjectId = "proj-12345"
)

func tioneNotebookStr(v string) *string { return &v }

// tioneNotebookTimeoutsAttrTypes mirrors the attribute types of the timeouts
// block declared by the resource schema (create/update stages only).
func tioneNotebookTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

// tioneNotebookTestTimeouts builds a short SECOND-scale user timeouts value
// so wait-path cases finish in seconds instead of the minute-scale default.
func tioneNotebookTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneNotebookTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("5s"),
		},
	)}
}

// tioneNotebookTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value; cases
// exercising the wait path override the timeouts with the 5s user value.
func tioneNotebookTestModel() svtione.TioneNotebookResourceModel {
	return svtione.TioneNotebookResourceModel{
		Id:          types.StringValue(tioneNotebookTestId),
		TiProjectId: types.StringValue(tioneNotebookTestProjectId),
		Timeouts:    tioneNotebookTestTimeouts(),
	}
}

// tioneNotebookTestDetail builds the notebook detail the cloud reports.
func tioneNotebookTestDetail(status string) *tionev20211111.NotebookDetail {
	return &tionev20211111.NotebookDetail{
		Id:     tioneNotebookStr(tioneNotebookTestId),
		Status: tioneNotebookStr(status),
	}
}

// patchTioneNotebookSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTioneNotebookSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneNotebookDescribe stubs the describe API with a status sequence:
// each call pops the next status (the last one repeats). A nil status means
// the response carries no NotebookDetail object, which the service layer
// turns into fwHelper.ErrNotFound.
func stubTioneNotebookDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, statuses ...string) {
	call := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(request *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		status := statuses[len(statuses)-1]
		if call < len(statuses) {
			status = statuses[call]
		}
		call++

		var detail *tionev20211111.NotebookDetail
		if status != "" {
			detail = tioneNotebookTestDetail(status)
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: detail,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})
}

// tioneNotebookTestContext wires the resource to a configured client.
type tioneNotebookTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneNotebookTestContext(t *testing.T) *tioneNotebookTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneNotebookResource()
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

	return &tioneNotebookTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *tioneNotebookTestContext) plan(t *testing.T, m svtione.TioneNotebookResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneNotebookTestContext) state(t *testing.T, m svtione.TioneNotebookResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTioneNotebookCreateSuccess verifies Create sends the locator and the
// workspace scoping parameter through StartNotebook, waits for the Running
// status, and records the id straight from the locator input.
func TestTioneNotebookCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		captured = request

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// The pre-create describe reports Stopped (nothing running yet); every
	// wait poll then reports Running, so the wait returns on its first poll.
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Running")

	model := tioneNotebookTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StartNotebook request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Errorf("request Id = %v, want %q: the locator must be sent", captured.Id, tioneNotebookTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneNotebookTestProjectId {
		t.Errorf("request TiProjectId = %v, want %q", captured.TiProjectId, tioneNotebookTestProjectId)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), tioneNotebookTestId)
	}
	if got.TiProjectId.ValueString() != tioneNotebookTestProjectId {
		t.Errorf("ti_project_id = %q, want %q", got.TiProjectId.ValueString(), tioneNotebookTestProjectId)
	}
}

// TestTioneNotebookCreateAlreadyRunning verifies Create warns (without
// failing) when the notebook is already in the Running status: the started
// state this resource manages is already in place.
func TestTioneNotebookCreateAlreadyRunning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Running")

	model := tioneNotebookTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create should not fail on an already-running notebook: %v", createResp.Diagnostics.Errors())
	}

	if len(createResp.Diagnostics.Warnings()) < 1 {
		t.Error("Create should warn when the notebook is already running")
	}
}

// TestTioneNotebookCreateApiError verifies a write failure surfaces as an
// error diagnostic (a plain fmt.Errorf is non-retryable: no waiting).
func TestTioneNotebookCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	stubTioneNotebookDescribe(patches, tioneClient, "Stopped")
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		return nil, fmt.Errorf("start failed")
	})

	model := tioneNotebookTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneNotebookCreateWaitTimeout verifies the wait path fails fast on
// the short user timeout when the notebook never reaches a terminal status
// (the only stub allowed to never reach a terminal state).
func TestTioneNotebookCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// Stopped (pre-check) then forever Starting: never terminal.
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Starting")

	model := tioneNotebookTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the notebook never reaches the Running status")
	}
}

// TestTioneNotebookReadSuccess verifies Read addresses the notebook by the
// state id and keeps the state when the notebook is running.
func TestTioneNotebookReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var gotId, gotTiProjectId string
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(request *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		if request.Id != nil {
			gotId = *request.Id
		}
		if request.TiProjectId != nil {
			gotTiProjectId = *request.TiProjectId
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: tioneNotebookTestDetail("Running"),
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotId != tioneNotebookTestId {
		t.Errorf("DescribeNotebook called with Id %q, want %q", gotId, tioneNotebookTestId)
	}
	if gotTiProjectId != tioneNotebookTestProjectId {
		t.Errorf("DescribeNotebook called with TiProjectId %q, want %q", gotTiProjectId, tioneNotebookTestProjectId)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneNotebookTestId)
	}
}

// TestTioneNotebookReadAfterImport verifies Read keeps the resource in state
// when only the id is known (the state right after `terraform import`).
func TestTioneNotebookReadAfterImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	stubTioneNotebookDescribe(patches, tioneClient, "Running")

	imported := tioneNotebookTestModel()
	imported.TiProjectId = types.StringNull()
	imported.Timeouts = resourcetimeouts.Value{Object: types.ObjectNull(tioneNotebookTimeoutsAttrTypes())}

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("state should be kept after import read for a running notebook")
	}
}

// TestTioneNotebookReadNotFound verifies that a describe answer without a
// notebook object (fwHelper.ErrNotFound) drops the resource from state.
func TestTioneNotebookReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	stubTioneNotebookDescribe(patches, tioneClient, "")

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the notebook is confirmed gone")
	}
}

// TestTioneNotebookReadStopped verifies a stopped notebook is treated as
// "started state gone": the resource is removed from state so the next plan
// recreates it and starts the notebook again.
func TestTioneNotebookReadStopped(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped")

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a stopped notebook: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the notebook is stopped")
	}
}

// TestTioneNotebookReadApiError verifies a describe failure surfaces as an
// error diagnostic and keeps the state.
func TestTioneNotebookReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(request *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestTioneNotebookUpdateSuccess verifies Update shares the write path,
// sends the changed workspace parameter, and keeps the id of the existing
// state.
func TestTioneNotebookUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		captured = request

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Running")

	planned := tioneNotebookTestModel()
	planned.TiProjectId = types.StringValue("proj-67890")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, tioneNotebookTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StartNotebook request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Errorf("request Id = %v, want %q", captured.Id, tioneNotebookTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != "proj-67890" {
		t.Errorf("request TiProjectId = %v, want %q", captured.TiProjectId, "proj-67890")
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneNotebookTestId)
	}
	if got.TiProjectId.ValueString() != "proj-67890" {
		t.Errorf("ti_project_id = %q, want the planned value %q", got.TiProjectId.ValueString(), "proj-67890")
	}
}

// TestTioneNotebookUpdateNoChange verifies a plan that differs from the
// state in nothing the write API covers (only the timeouts block here) does
// NOT call StartNotebook.
func TestTioneNotebookUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(request *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		called = true

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, tioneNotebookTestModel()),
			State: ctx.state(t, tioneNotebookTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if called {
		t.Error("StartNotebook should not be called when no covered attribute changed")
	}
}

// TestTioneNotebookDeleteIsNoop verifies Delete calls no API: the started
// state lives on the notebook itself.
func TestTioneNotebookDeleteIsNoop(t *testing.T) {
	ctx := newTioneNotebookTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
