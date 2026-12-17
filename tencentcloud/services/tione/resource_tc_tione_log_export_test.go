package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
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
	tioneLogExportTestId           = "export-a85ac32e-42a8-49e3-b19b-c2a9ba831b40"
	tioneLogExportTestService      = "TRAIN"
	tioneLogExportTestTiProjectId  = "0"
	tioneLogExportTestServiceId    = "train-fsdjl-1"
	tioneLogExportTestStartTime    = "2021-11-30T16:22:09+08:00"
	tioneLogExportTestEndTime      = "2021-11-30T17:22:09+08:00"
	tioneLogExportTestFormat       = "csv"
	tioneLogExportTestPodName      = "train-fsdjl-1"
	tioneLogExportTestJobCategory  = "FullManagedJob"
	tioneLogExportTestInstanceType = "INFER"
	tioneLogExportTestInstanceId   = "ms-mcgxxxxx-1"
	tioneLogExportTestType         = "PLATFORM_INIT"
)

// tioneLogExportStr is the pointer helper for stub values.
func tioneLogExportStr(v string) *string { return &v }

// tioneLogExportTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit value, so no typed null is needed; the
// resource is purely synchronous, so there is no Timeouts field.
func tioneLogExportTestModel() svtione.TioneLogExportResourceModel {
	return svtione.TioneLogExportResourceModel{
		Id:           types.StringValue(tioneLogExportTestId),
		Service:      types.StringValue(tioneLogExportTestService),
		TiProjectId:  types.StringValue(tioneLogExportTestTiProjectId),
		ServiceId:    types.StringValue(tioneLogExportTestServiceId),
		StartTime:    types.StringValue(tioneLogExportTestStartTime),
		EndTime:      types.StringValue(tioneLogExportTestEndTime),
		Format:       types.StringValue(tioneLogExportTestFormat),
		PodName:      types.StringValue(tioneLogExportTestPodName),
		JobCategory:  types.StringValue(tioneLogExportTestJobCategory),
		InstanceType: types.StringValue(tioneLogExportTestInstanceType),
		InstanceId:   types.StringValue(tioneLogExportTestInstanceId),
		Type:         types.StringValue(tioneLogExportTestType),
	}
}

// tioneLogExportTestItem builds the DescribeExport answer item.
func tioneLogExportTestItem() *tionev20211111.DescribeExportResponseParams {
	return &tionev20211111.DescribeExportResponseParams{
		ExportId:   tioneLogExportStr(tioneLogExportTestId),
		FileName:   tioneLogExportStr("log_tf-example_export.tar.gz"),
		CosPath:    tioneLogExportStr("https://example.cos.ap-shanghai.myqcloud.com/example"),
		CreateTime: tioneLogExportStr("2024-05-28T03:39:06Z"),
		FileSize:   tioneLogExportStr("65535"),
		Status:     tioneLogExportStr("Completed"),
		RequestId:  tioneLogExportStr("fake-request-id"),
	}
}

// assertTioneLogExportModel asserts the identity and every configurable
// attribute of the model.
func assertTioneLogExportModel(t *testing.T, m svtione.TioneLogExportResourceModel) {
	t.Helper()

	if m.Id.ValueString() != tioneLogExportTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), tioneLogExportTestId)
	}
	if m.Service.ValueString() != tioneLogExportTestService {
		t.Errorf("service = %q, want %q", m.Service.ValueString(), tioneLogExportTestService)
	}
	if m.TiProjectId.ValueString() != tioneLogExportTestTiProjectId {
		t.Errorf("ti_project_id = %q, want %q", m.TiProjectId.ValueString(), tioneLogExportTestTiProjectId)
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
	if m.JobCategory.ValueString() != tioneLogExportTestJobCategory {
		t.Errorf("job_category = %q, want %q", m.JobCategory.ValueString(), tioneLogExportTestJobCategory)
	}
	if m.InstanceType.ValueString() != tioneLogExportTestInstanceType {
		t.Errorf("instance_type = %q, want %q", m.InstanceType.ValueString(), tioneLogExportTestInstanceType)
	}
	if m.InstanceId.ValueString() != tioneLogExportTestInstanceId {
		t.Errorf("instance_id = %q, want %q", m.InstanceId.ValueString(), tioneLogExportTestInstanceId)
	}
	if m.Type.ValueString() != tioneLogExportTestType {
		t.Errorf("type = %q, want %q", m.Type.ValueString(), tioneLogExportTestType)
	}
}

// patchTioneLogExportSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level stubbing mode).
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

// TestTioneLogExportMetadata verifies the registered type name.
func TestTioneLogExportMetadata(t *testing.T) {
	res := svtione.NewTioneLogExportResource()

	var metaResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_log_export" {
		t.Errorf("TypeName = %q, want %q", metaResp.TypeName, "tencentcloud_tione_log_export")
	}
}

// TestTioneLogExportCreateSuccess verifies that Create sends all request
// fields, tracks the returned export id and persists the planned attributes.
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
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: tioneLogExportTestItem()}, nil
	})

	model := tioneLogExportTestModel()
	// The framework plans the Computed id as unknown on create.
	model.Id = types.StringUnknown()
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
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneLogExportTestTiProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneLogExportTestTiProjectId)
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
	if captured.JobCategory == nil || *captured.JobCategory != tioneLogExportTestJobCategory {
		t.Errorf("create request job_category = %v, want %q", captured.JobCategory, tioneLogExportTestJobCategory)
	}
	if captured.InstanceType == nil || *captured.InstanceType != tioneLogExportTestInstanceType {
		t.Errorf("create request instance_type = %v, want %q", captured.InstanceType, tioneLogExportTestInstanceType)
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

// TestTioneLogExportCreateOmittedOptional verifies that an omitted Optional
// attribute is simply not sent (null -> nil).
func TestTioneLogExportCreateOmittedOptional(t *testing.T) {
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
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: tioneLogExportTestItem()}, nil
	})

	model := tioneLogExportTestModel()
	model.Id = types.StringUnknown()
	model.TiProjectId = types.StringNull()
	model.PodName = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateExport request is nil")
	}
	if captured.TiProjectId != nil {
		t.Errorf("create request ti_project_id = %v, want nil (omitted from the config)", captured.TiProjectId)
	}
	if captured.PodName != nil {
		t.Errorf("create request pod_name = %v, want nil (omitted from the config)", captured.PodName)
	}
	if captured.Service == nil || *captured.Service != tioneLogExportTestService {
		t.Errorf("create request service = %v, want %q", captured.Service, tioneLogExportTestService)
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

// TestTioneLogExportReadSuccess verifies Read addresses the describe request
// with the tracked id and workspace and keeps the state.
func TestTioneLogExportReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	var gotExportId, gotTiProjectId string
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		if req.ExportId != nil {
			gotExportId = *req.ExportId
		}
		if req.TiProjectId != nil {
			gotTiProjectId = *req.TiProjectId
		}

		return &tionev20211111.DescribeExportResponse{Response: tioneLogExportTestItem()}, nil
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
	if gotTiProjectId != tioneLogExportTestTiProjectId {
		t.Errorf("DescribeExport called with ti_project_id %q, want %q", gotTiProjectId, tioneLogExportTestTiProjectId)
	}

	var got svtione.TioneLogExportResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneLogExportModel(t, got)
}

// TestTioneLogExportReadNotFound verifies that a describe answer without the
// export item drops the resource from state (confirmed not-found).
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
		t.Error("state should be removed after the log export is confirmed gone")
	}
}

// TestTioneLogExportReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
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

// TestTioneLogExportUpdateNoop verifies that Update (reachable only for a
// plan with no replace-triggering change) calls NO SDK method and persists
// the plan into state.
func TestTioneLogExportUpdateNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneLogExportTestContext(t)
	tioneClient := patchTioneLogExportSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return nil, fmt.Errorf("the create API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return nil, fmt.Errorf("the describe API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		return nil, fmt.Errorf("the delete API must not be called")
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneLogExportTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, tioneLogExportTestModel()),
			State: ctx.state(t, tioneLogExportTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svtione.TioneLogExportResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneLogExportModel(t, got)
}

// TestTioneLogExportDeleteSuccess verifies Delete sends the delete request
// with the tracked id and workspace.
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
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneLogExportTestTiProjectId {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneLogExportTestTiProjectId)
	}
}
