// Unit tests for tencentcloud_tione_export (gomonkey stubbed style — no real
// cloud credentials, no TF_ACC).

package tione_test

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

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneExportTestId           = "export-12345"
	tioneExportTestProjectId    = "project-12345"
	tioneExportTestService      = "TRAIN"
	tioneExportTestServiceId    = "train-abc123-1"
	tioneExportTestStartTime    = "2024-01-01T00:00:00+08:00"
	tioneExportTestEndTime      = "2024-01-01T01:00:00+08:00"
	tioneExportTestFormat       = "csv"
	tioneExportTestPodName      = "train-abc123-1-0"
	tioneExportTestJobCategory  = "FullManagedJob"
	tioneExportTestInstanceType = "INFER"
	tioneExportTestInstanceId   = "ms-abc123-1"
	tioneExportTestLogType      = "USER"
	tioneExportTestFileName     = "export-12345.csv"
	tioneExportTestCosPath      = "https://example.cos.ap-guangzhou.myqcloud.com/export-12345.csv"
	tioneExportTestCreateTime   = "2024-01-01T02:00:00+08:00"
)

func tioneExportStr(v string) *string { return &v }

func tioneExportTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	}
}

func tioneExportTestModel() svtione.TioneExportResourceModel {
	return svtione.TioneExportResourceModel{
		Id: types.StringValue(tioneExportTestId),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			tioneExportTestTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
		Service:      types.StringValue(tioneExportTestService),
		TiProjectId:  types.StringValue(tioneExportTestProjectId),
		ServiceId:    types.StringValue(tioneExportTestServiceId),
		StartTime:    types.StringValue(tioneExportTestStartTime),
		EndTime:      types.StringValue(tioneExportTestEndTime),
		Format:       types.StringValue(tioneExportTestFormat),
		PodName:      types.StringValue(tioneExportTestPodName),
		JobCategory:  types.StringValue(tioneExportTestJobCategory),
		InstanceType: types.StringValue(tioneExportTestInstanceType),
		InstanceId:   types.StringValue(tioneExportTestInstanceId),
		Type:         types.StringValue(tioneExportTestLogType),
		FileName:     types.StringNull(),
		CosPath:      types.StringNull(),
		CreateTime:   types.StringNull(),
	}
}

func tioneExportTestDescribeResponse(status string) *tionev20211111.DescribeExportResponse {
	return &tionev20211111.DescribeExportResponse{Response: &tionev20211111.DescribeExportResponseParams{
		ExportId:   tioneExportStr(tioneExportTestId),
		Status:     tioneExportStr(status),
		FileName:   tioneExportStr(tioneExportTestFileName),
		CosPath:    tioneExportStr(tioneExportTestCosPath),
		CreateTime: tioneExportStr(tioneExportTestCreateTime),
		RequestId:  tioneExportStr("fake-request-id"),
	}}
}

type tioneExportTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneExportTestContext(t *testing.T) *tioneExportTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneExportResource()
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

	return &tioneExportTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tioneExportTestContext) plan(t *testing.T, m svtione.TioneExportResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneExportTestContext) state(t *testing.T, m svtione.TioneExportResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func patchTioneExportSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// TestTioneExportCreateSuccess verifies Create sends all request fields,
// waits for the export task and records the returned export id in state.
func TestTioneExportCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateExportRequest
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		captured = req

		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			ExportId:  tioneExportStr(tioneExportTestId),
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return tioneExportTestDescribeResponse("Completed"), nil
	})

	model := tioneExportTestModel()
	model.Id = types.StringUnknown()
	model.FileName = types.StringUnknown()
	model.CosPath = types.StringUnknown()
	model.CreateTime = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateExport request is nil")
	}
	if captured.Service == nil || *captured.Service != tioneExportTestService {
		t.Errorf("create request service = %v, want %q", captured.Service, tioneExportTestService)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneExportTestProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneExportTestProjectId)
	}
	if captured.ServiceId == nil || *captured.ServiceId != tioneExportTestServiceId {
		t.Errorf("create request service_id = %v, want %q", captured.ServiceId, tioneExportTestServiceId)
	}
	if captured.StartTime == nil || *captured.StartTime != tioneExportTestStartTime {
		t.Errorf("create request start_time = %v, want %q", captured.StartTime, tioneExportTestStartTime)
	}
	if captured.EndTime == nil || *captured.EndTime != tioneExportTestEndTime {
		t.Errorf("create request end_time = %v, want %q", captured.EndTime, tioneExportTestEndTime)
	}
	if captured.Format == nil || *captured.Format != tioneExportTestFormat {
		t.Errorf("create request format = %v, want %q", captured.Format, tioneExportTestFormat)
	}
	if captured.PodName == nil || *captured.PodName != tioneExportTestPodName {
		t.Errorf("create request pod_name = %v, want %q", captured.PodName, tioneExportTestPodName)
	}
	if captured.JobCategory == nil || *captured.JobCategory != tioneExportTestJobCategory {
		t.Errorf("create request job_category = %v, want %q", captured.JobCategory, tioneExportTestJobCategory)
	}
	if captured.InstanceType == nil || *captured.InstanceType != tioneExportTestInstanceType {
		t.Errorf("create request instance_type = %v, want %q", captured.InstanceType, tioneExportTestInstanceType)
	}
	if captured.InstanceId == nil || *captured.InstanceId != tioneExportTestInstanceId {
		t.Errorf("create request instance_id = %v, want %q", captured.InstanceId, tioneExportTestInstanceId)
	}
	if captured.Type == nil || *captured.Type != tioneExportTestLogType {
		t.Errorf("create request type = %v, want %q", captured.Type, tioneExportTestLogType)
	}

	var got svtione.TioneExportResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneExportTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneExportTestId)
	}
	if got.FileName.ValueString() != tioneExportTestFileName {
		t.Errorf("file_name = %q, want the read-back value %q", got.FileName.ValueString(), tioneExportTestFileName)
	}
	if got.CosPath.ValueString() != tioneExportTestCosPath {
		t.Errorf("cos_path = %q, want the read-back value %q", got.CosPath.ValueString(), tioneExportTestCosPath)
	}
	if got.CreateTime.ValueString() != tioneExportTestCreateTime {
		t.Errorf("create_time = %q, want the read-back value %q", got.CreateTime.ValueString(), tioneExportTestCreateTime)
	}
}

// TestTioneExportCreateEmptyId verifies Create fails loudly when the API
// returns no export id.
func TestTioneExportCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneExportTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty export id")
	}
}

// TestTioneExportCreateApiError verifies API failures surface as errors.
func TestTioneExportCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneExportTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneExportCreateWaitTimeout verifies a task that never reaches its
// terminal state fails once the short user timeout elapses.
func TestTioneExportCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			ExportId:  tioneExportStr(tioneExportTestId),
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return tioneExportTestDescribeResponse("Processing"), nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneExportTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the export task never reaches its terminal state")
	}
}

// TestTioneExportReadSuccess verifies Read queries DescribeExport with the
// tracked id and keeps the state.
func TestTioneExportReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)

	var gotExportId string
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		if req.ExportId != nil {
			gotExportId = *req.ExportId
		}

		return tioneExportTestDescribeResponse("Completed"), nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneExportTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotExportId != tioneExportTestId {
		t.Errorf("DescribeExport called with %q, want %q", gotExportId, tioneExportTestId)
	}

	var got svtione.TioneExportResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneExportTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneExportTestId)
	}
	if got.FileName.ValueString() != tioneExportTestFileName {
		t.Errorf("file_name = %q, want the cloud value %q", got.FileName.ValueString(), tioneExportTestFileName)
	}
	if got.CosPath.ValueString() != tioneExportTestCosPath {
		t.Errorf("cos_path = %q, want the cloud value %q", got.CosPath.ValueString(), tioneExportTestCosPath)
	}
	if got.CreateTime.ValueString() != tioneExportTestCreateTime {
		t.Errorf("create_time = %q, want the cloud value %q", got.CreateTime.ValueString(), tioneExportTestCreateTime)
	}
}

// TestTioneExportReadNotFound verifies a describe answer without an export id
// drops the resource from state.
func TestTioneExportReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: &tionev20211111.DescribeExportResponseParams{
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneExportTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the export is confirmed gone")
	}
}

// TestTioneExportReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestTioneExportReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneExportTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneExportUpdateTimeoutsOnly verifies Update is a no-op for the cloud
// side: the updated timeouts are persisted and the Computed values are
// resolved from the read-back.
func TestTioneExportUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return tioneExportTestDescribeResponse("Completed"), nil
	})

	plannedModel := tioneExportTestModel()
	plannedModel.FileName = types.StringUnknown()
	plannedModel.CosPath = types.StringUnknown()
	plannedModel.CreateTime = types.StringUnknown()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneExportTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"delete": types.StringValue("7s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneExportTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneExportTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svtione.TioneExportResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneExportTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneExportTestId)
	}
	if got.FileName.ValueString() != tioneExportTestFileName {
		t.Errorf("file_name = %q, want the read-back value %q", got.FileName.ValueString(), tioneExportTestFileName)
	}
	if got.CosPath.ValueString() != tioneExportTestCosPath {
		t.Errorf("cos_path = %q, want the read-back value %q", got.CosPath.ValueString(), tioneExportTestCosPath)
	}
	if got.CreateTime.ValueString() != tioneExportTestCreateTime {
		t.Errorf("create_time = %q, want the read-back value %q", got.CreateTime.ValueString(), tioneExportTestCreateTime)
	}
}

// TestTioneExportDeleteSuccess verifies Delete sends the delete request with
// the tracked id and waits until the export is gone.
func TestTioneExportDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneExportTestContext(t)
	tioneClient := patchTioneExportSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteExportRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		captured = req

		return &tionev20211111.DeleteExportResponse{Response: &tionev20211111.DeleteExportResponseParams{
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeExport", func(req *tionev20211111.DescribeExportRequest) (*tionev20211111.DescribeExportResponse, error) {
		return &tionev20211111.DescribeExportResponse{Response: &tionev20211111.DescribeExportResponseParams{
			RequestId: tioneExportStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneExportTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteExport request is nil")
	}
	if captured.ExportId == nil || *captured.ExportId != tioneExportTestId {
		t.Errorf("delete request export_id = %v, want %q", captured.ExportId, tioneExportTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneExportTestProjectId {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneExportTestProjectId)
	}
}
