package tione_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneLogExportTestId         = "export-12345"
	tioneLogExportTestService    = "TRAIN"
	tioneLogExportTestTiProject  = "proj-12345"
	tioneLogExportTestServiceId  = "task-12345"
	tioneLogExportTestStartTime  = "2024-01-01T00:00:00Z"
	tioneLogExportTestEndTime    = "2024-01-01T01:00:00Z"
	tioneLogExportTestFormat     = "csv"
	tioneLogExportTestPodName    = "pod-12345"
	tioneLogExportTestJobCateg   = "category-12345"
	tioneLogExportTestInstType   = "TI.S.MEDIUM4.C8CPU"
	tioneLogExportTestInstanceId = "instance-12345"
	tioneLogExportTestType       = "USER"
)

func tioneLogExportStr(v string) *string { return &v }

// tioneLogExportTimeoutsAttrTypes mirrors the attribute types of the
// timeouts block declared by the resource schema (create stage only).
func tioneLogExportTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
	}
}

// tioneLogExportTestTimeouts builds a timeouts value carrying a user-set
// create timeout (a SECOND-SCALE short value for the wait-path cases: the
// test verifies the code path is REACHED, never hard-waits a realistic
// minute-scale default).
func tioneLogExportTestTimeouts(create string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneLogExportTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(create),
		},
	)}
}

// tioneLogExportTestModel builds the terraform model used for plan/state.
// Every attribute carries an EXPLICIT TYPED value: the raw zero value
// (types.String{} etc.) breaks tfsdk Plan/State reflection.
func tioneLogExportTestModel() svtione.TioneLogExportResourceModel {
	return svtione.TioneLogExportResourceModel{
		Id:           types.StringValue(tioneLogExportTestId),
		Service:      types.StringValue(tioneLogExportTestService),
		TiProjectId:  types.StringValue(tioneLogExportTestTiProject),
		ServiceId:    types.StringValue(tioneLogExportTestServiceId),
		StartTime:    types.StringValue(tioneLogExportTestStartTime),
		EndTime:      types.StringValue(tioneLogExportTestEndTime),
		Format:       types.StringValue(tioneLogExportTestFormat),
		PodName:      types.StringValue(tioneLogExportTestPodName),
		JobCategory:  types.StringValue(tioneLogExportTestJobCateg),
		InstanceType: types.StringValue(tioneLogExportTestInstType),
		InstanceId:   types.StringValue(tioneLogExportTestInstanceId),
		Type:         types.StringValue(tioneLogExportTestType),
		// Cases unrelated to the wait path keep the plain null form.
		Timeouts: resourcetimeouts.Value{Object: types.ObjectNull(tioneLogExportTimeoutsAttrTypes())},
	}
}

// assertTioneLogExportModel asserts the identity (id) and every configurable
// attribute.
func assertTioneLogExportModel(t *testing.T, m svtione.TioneLogExportResourceModel) {
	t.Helper()

	if m.Id.ValueString() != tioneLogExportTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), tioneLogExportTestId)
	}
	if m.Service.ValueString() != tioneLogExportTestService {
		t.Errorf("service = %q, want %q", m.Service.ValueString(), tioneLogExportTestService)
	}
	if m.TiProjectId.ValueString() != tioneLogExportTestTiProject {
		t.Errorf("ti_project_id = %q, want %q", m.TiProjectId.ValueString(), tioneLogExportTestTiProject)
	}
	if m.ServiceId.ValueString() != tioneLogExportTestServiceId {
		t.Errorf("service_id = %q, want %q", m.ServiceId.ValueString(), tioneLogExportTestServiceId)
	}
	if m.StartTime.ValueString() != tioneLogExportTestStartTime {
		t.Errorf("start_time = %q, want %q", m.StartTime.ValueString(), tioneLogExportTestStartTime)
	}
	if m.EndTime.ValueString() != tioneLogExportTestEndTime {
		t.Errorf("end_time = %q, want %q", m.EndTime.ValueString(), tioneLogExportTestEndTime)
	}
	if m.Format.ValueString() != tioneLogExportTestFormat {
		t.Errorf("format = %q, want %q", m.Format.ValueString(), tioneLogExportTestFormat)
	}
	if m.PodName.ValueString() != tioneLogExportTestPodName {
		t.Errorf("pod_name = %q, want %q", m.PodName.ValueString(), tioneLogExportTestPodName)
	}
	if m.JobCategory.ValueString() != tioneLogExportTestJobCateg {
		t.Errorf("job_category = %q, want %q", m.JobCategory.ValueString(), tioneLogExportTestJobCateg)
	}
	if m.InstanceType.ValueString() != tioneLogExportTestInstType {
		t.Errorf("instance_type = %q, want %q", m.InstanceType.ValueString(), tioneLogExportTestInstType)
	}
	if m.InstanceId.ValueString() != tioneLogExportTestInstanceId {
		t.Errorf("instance_id = %q, want %q", m.InstanceId.ValueString(), tioneLogExportTestInstanceId)
	}
	if m.Type.ValueString() != tioneLogExportTestType {
		t.Errorf("type = %q, want %q", m.Type.ValueString(), tioneLogExportTestType)
	}
}

// tioneLogExportTestExport builds the DescribeExport response item.
func tioneLogExportTestExport() *tionev20211111.DescribeExportResponseParams {
	return &tionev20211111.DescribeExportResponseParams{
		ExportId:   tioneLogExportStr(tioneLogExportTestId),
		FileName:   tioneLogExportStr("log-12345.csv"),
		CosPath:    tioneLogExportStr("/cos/path/log-12345.csv"),
		CreateTime: tioneLogExportStr("2024-01-01T02:00:00Z"),
		FileSize:   tioneLogExportStr("1024"),
		Status:     tioneLogExportStr("Completed"),
		RequestId:  tioneLogExportStr("fake-request-id"),
	}
}

// patchTioneLogExportSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level mode).
func patchTioneLogExportSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// tioneLogExportTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type tioneLogExportTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneLogExportTestContext(t *testing.T) *tioneLogExportTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneLogExportResource()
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

	return &tioneLogExportTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tioneLogExportTestContext) plan(t *testing.T, m svtione.TioneLogExportResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneLogExportTestContext) state(t *testing.T, m svtione.TioneLogExportResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTioneLogExportCreateSuccess verifies that Create sends every request
// field, tracks the returned export id and persists the planned values.
func TestTioneLogExportCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateExportRequest
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		captured = req

		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			ExportId:  tioneLogExportStr(tioneLogExportTestId),
			RequestId: tioneLogExportStr("fake-request-id"),
		}}, nil
	})
	// The same describe stub serves the instance-status wait (first call) and
	// the post-wait read-back: it reports the terminal Completed status on
	// the first call.
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: tioneLogExportTestExport()}, nil
	})

	model := tioneLogExportTestModel()
	model.Id = types.StringUnknown()
	model.Timeouts = tioneLogExportTestTimeouts("5s")
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateExport request is nil")
	}
	if captured.Service == nil || *captured.Service != tioneLogExportTestService {
		t.Errorf("create request service = %v, want %q", captured.Service, tioneLogExportTestService)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneLogExportTestTiProject {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneLogExportTestTiProject)
	}
	if captured.ServiceId == nil || *captured.ServiceId != tioneLogExportTestServiceId {
		t.Errorf("create request service_id = %v, want %q", captured.ServiceId, tioneLogExportTestServiceId)
	}
	if captured.StartTime == nil || *captured.StartTime != tioneLogExportTestStartTime {
		t.Errorf("create request start_time = %v, want %q", captured.StartTime, tioneLogExportTestStartTime)
	}
	if captured.EndTime == nil || *captured.EndTime != tioneLogExportTestEndTime {
		t.Errorf("create request end_time = %v, want %q", captured.EndTime, tioneLogExportTestEndTime)
	}
	if captured.Format == nil || *captured.Format != tioneLogExportTestFormat {
		t.Errorf("create request format = %v, want %q", captured.Format, tioneLogExportTestFormat)
	}
	if captured.PodName == nil || *captured.PodName != tioneLogExportTestPodName {
		t.Errorf("create request pod_name = %v, want %q", captured.PodName, tioneLogExportTestPodName)
	}
	if captured.JobCategory == nil || *captured.JobCategory != tioneLogExportTestJobCateg {
		t.Errorf("create request job_category = %v, want %q", captured.JobCategory, tioneLogExportTestJobCateg)
	}
	if captured.InstanceType == nil || *captured.InstanceType != tioneLogExportTestInstType {
		t.Errorf("create request instance_type = %v, want %q", captured.InstanceType, tioneLogExportTestInstType)
	}
	if captured.InstanceId == nil || *captured.InstanceId != tioneLogExportTestInstanceId {
		t.Errorf("create request instance_id = %v, want %q", captured.InstanceId, tioneLogExportTestInstanceId)
	}
	if captured.Type == nil || *captured.Type != tioneLogExportTestType {
		t.Errorf("create request type = %v, want %q", captured.Type, tioneLogExportTestType)
	}

	var got svtione.TioneLogExportResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneLogExportModel(t, got)
}

// TestTioneLogExportCreateWaitTimeout verifies that an export which never
// reaches its terminal status ends the apply with an error once the (short)
// user timeout elapses — this exercises the `timeouts` block end to end.
func TestTioneLogExportCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			ExportId:  tioneLogExportStr(tioneLogExportTestId),
			RequestId: tioneLogExportStr("fake-request-id"),
		}}, nil
	})
	// The stub never reports a terminal status: this is the one case allowed
	// to never terminate, so the wait ends at the short user timeout.
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		processing := tioneLogExportTestExport()
		processing.Status = tioneLogExportStr("Processing")

		return &tionev20211111.DescribeExportResponse{Response: processing}, nil
	})

	model := tioneLogExportTestModel()
	model.Id = types.StringUnknown()
	model.Timeouts = tioneLogExportTestTimeouts("5s")
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the export never reaches its terminal status")
	}
}

// TestTioneLogExportCreateEmptyId verifies that Create fails loudly when the
// API returns no export id.
func TestTioneLogExportCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			RequestId: tioneLogExportStr("fake-request-id"),
		}}, nil
	})

	model := tioneLogExportTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty export id")
	}
}

// TestTioneLogExportCreateApiError verifies API failures surface as errors.
func TestTioneLogExportCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := tioneLogExportTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneLogExportReadSuccess verifies Read addresses the export by its id
// (and workspace) and keeps the state unchanged.
func TestTioneLogExportReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	var gotExportId, gotTiProjectId string
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		if req.ExportId == nil {
			t.Errorf("expected the export id filter to be passed")
		} else {
			gotExportId = *req.ExportId
		}
		if req.TiProjectId != nil {
			gotTiProjectId = *req.TiProjectId
		}

		return &tionev20211111.DescribeExportResponse{Response: tioneLogExportTestExport()}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneLogExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneLogExportTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotExportId != tioneLogExportTestId {
		t.Errorf("DescribeExport called with %q, want %q", gotExportId, tioneLogExportTestId)
	}
	if gotTiProjectId != tioneLogExportTestTiProject {
		t.Errorf("DescribeExport called with ti_project_id %q, want %q", gotTiProjectId, tioneLogExportTestTiProject)
	}

	var got svtione.TioneLogExportResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneLogExportModel(t, got)
}

// TestTioneLogExportReadNotFound verifies that an empty describe answer
// drops the resource from state (confirmed not-found).
func TestTioneLogExportReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: &tionev20211111.DescribeExportResponseParams{
			RequestId: tioneLogExportStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneLogExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneLogExportTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the export is confirmed gone")
	}
}

// TestTioneLogExportReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it). A plain fmt.Errorf is non-retryable, so the
// service retry returns at once.
func TestTioneLogExportReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneLogExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneLogExportTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneLogExportUpdateTimeoutsOnly verifies that a plan differing from
// the state in the `timeouts` block alone calls NO write API (there is no
// update API at all) and persists the planned values.
func TestTioneLogExportUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	createCalls := 0
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		createCalls++

		return nil, fmt.Errorf("the create API must not be called")
	})
	deleteCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		deleteCalls++

		return nil, fmt.Errorf("the delete API must not be called")
	})

	plannedModel := tioneLogExportTestModel()
	plannedModel.Timeouts = tioneLogExportTestTimeouts("7s")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneLogExportTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneLogExportTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if createCalls != 0 {
		t.Errorf("CreateExport was called %d time(s) for a timeouts-only change", createCalls)
	}
	if deleteCalls != 0 {
		t.Errorf("DeleteExport was called %d time(s) for a timeouts-only change", deleteCalls)
	}

	var got svtione.TioneLogExportResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneLogExportModel(t, got)

	createTimeout, timeoutDiags := got.Timeouts.Create(context.Background(), 0)
	if timeoutDiags.HasError() {
		t.Fatalf("failed to read the persisted create timeout: %v", timeoutDiags.Errors())
	}
	if createTimeout != 7*time.Second {
		t.Errorf("persisted create timeout = %v, want 7s", createTimeout)
	}
}

// TestTioneLogExportDeleteSuccess verifies Delete sends the delete request
// with the tracked id (and workspace). The delete API is synchronous, so no
// wait path exists.
func TestTioneLogExportDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteExportRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		captured = req

		return &tionev20211111.DeleteExportResponse{Response: &tionev20211111.DeleteExportResponseParams{
			RequestId: tioneLogExportStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneLogExportTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteExport request is nil")
	}
	if captured.ExportId == nil || *captured.ExportId != tioneLogExportTestId {
		t.Errorf("delete request export_id = %v, want %q", captured.ExportId, tioneLogExportTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneLogExportTestTiProject {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneLogExportTestTiProject)
	}
}
