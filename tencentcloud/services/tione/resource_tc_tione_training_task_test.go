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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneTrainingTaskTestId          = "train-23091792777383936"
	tioneTrainingTaskTestName        = "tf-example-training-task"
	tioneTrainingTaskTestChargeType  = "POSTPAID_BY_HOUR"
	tioneTrainingTaskTestTiProjectId = "tf-example-project"
	tioneTrainingTaskTestFramework   = "PYTORCH"
	tioneTrainingTaskTestRole        = "WORKER"
	tioneTrainingTaskTestInstanceNum = 1
	tioneTrainingTaskTestInstanceTyp = "TI.S.MEDIUM.POST"
	tioneTrainingTaskTestCpu         = 4000
	tioneTrainingTaskTestMemory      = 8192
	tioneTrainingTaskTestTagKey      = "CreatedBy"
	tioneTrainingTaskTestTagValue    = "Terraform"
	tioneTrainingTaskTestQueue       = "tf-example-queue"
	tioneTrainingTaskTestStartCmd    = "python train.py"
	tioneTrainingTaskTestMappingPath = "/data/training"
	tioneTrainingTaskTestBucket      = "tf-example-bucket"
	tioneTrainingTaskTestRegion      = "ap-guangzhou"
	tioneTrainingTaskTestPath        = "/data/training/"
	tioneTrainingTaskTestEnvName     = "TF_ENV"
	tioneTrainingTaskTestEnvValue    = "tf-example"
)

// tioneTrainingTaskStr is the pointer helper for stub values.
func tioneTrainingTaskStr(v string) *string { return &v }

func tioneTrainingTaskBool(v bool) *bool { return &v }

// tioneTrainingTaskTimeoutsAttrTypes mirrors the attribute types of the
// timeouts block declared by the resource schema (create stage only).
func tioneTrainingTaskTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
	}
}

// tioneTrainingTaskTestDetail builds the DescribeTrainingTask response
// detail. The status is RUNNING, the terminal state of the create wait.
func tioneTrainingTaskTestDetail() *tionev20211111.TrainingTaskDetail {
	return &tionev20211111.TrainingTaskDetail{
		Id:         tioneTrainingTaskStr(tioneTrainingTaskTestId),
		Name:       tioneTrainingTaskStr(tioneTrainingTaskTestName),
		Status:     tioneTrainingTaskStr("RUNNING"),
		CreateTime: tioneTrainingTaskStr("2026-01-01T00:00:00Z"),
	}
}

// tioneTrainingTaskTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an EXPLICIT TYPED null value.
// The create/delete wait path uses a second-scale short user value for the
// timeouts block, so a stub that misses its terminal state fails in
// seconds instead of hanging for the default.
func tioneTrainingTaskTestModel() svtione.TioneTrainingTaskResourceModel {
	return svtione.TioneTrainingTaskResourceModel{
		Id:         types.StringValue(tioneTrainingTaskTestId),
		Name:       types.StringValue(tioneTrainingTaskTestName),
		ChargeType: types.StringValue(tioneTrainingTaskTestChargeType),
		ResourceConfigInfos: types.SetValueMust(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskResourceConfigInfoAttrTypes()}, []attr.Value{types.ObjectValueMust(svtione.TioneTrainingTaskResourceConfigInfoAttrTypes(), map[string]attr.Value{
			"role":                types.StringValue(tioneTrainingTaskTestRole),
			"cpu":                 types.Int64Value(tioneTrainingTaskTestCpu),
			"memory":              types.Int64Value(tioneTrainingTaskTestMemory),
			"gpu_type":            types.StringNull(),
			"gpu":                 types.Int64Null(),
			"instance_type":       types.StringValue(tioneTrainingTaskTestInstanceTyp),
			"instance_num":        types.Int64Value(tioneTrainingTaskTestInstanceNum),
			"instance_type_alias": types.StringNull(),
			"rdma_config":         types.ObjectNull(svtione.TioneTrainingTaskRdmaConfigAttrTypes()),
		})}),
		TiProjectId:          types.StringValue(tioneTrainingTaskTestTiProjectId),
		FrameworkName:        types.StringValue(tioneTrainingTaskTestFramework),
		FrameworkVersion:     types.StringNull(),
		FrameworkEnvironment: types.StringNull(),
		ResourceGroupId:      types.StringNull(),
		Tags: types.SetValueMust(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskTagAttrTypes()}, []attr.Value{types.ObjectValueMust(svtione.TioneTrainingTaskTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(tioneTrainingTaskTestTagKey),
			"tag_value": types.StringValue(tioneTrainingTaskTestTagValue),
		})}),
		ImageInfo:       types.ObjectNull(svtione.TioneTrainingTaskImageInfoAttrTypes()),
		CodePackagePath: types.ObjectNull(svtione.TioneTrainingTaskCosPathInfoAttrTypes()),
		StartCmdInfo: types.ObjectValueMust(svtione.TioneTrainingTaskStartCmdInfoAttrTypes(), map[string]attr.Value{
			"start_cmd":        types.StringValue(tioneTrainingTaskTestStartCmd),
			"ps_start_cmd":     types.StringNull(),
			"worker_start_cmd": types.StringNull(),
		}),
		TrainingMode: types.StringNull(),
		DataConfigs: types.SetValueMust(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskDataConfigAttrTypes()}, []attr.Value{types.ObjectValueMust(svtione.TioneTrainingTaskDataConfigAttrTypes(), map[string]attr.Value{
			"mapping_path":      types.StringValue(tioneTrainingTaskTestMappingPath),
			"data_source_usage": types.StringNull(),
			"data_source_type":  types.StringValue("COS"),
			"data_set_source":   types.ObjectNull(svtione.TioneTrainingTaskDataSetSourceAttrTypes()),
			"cos_source": types.ObjectValueMust(svtione.TioneTrainingTaskCosPathInfoAttrTypes(), map[string]attr.Value{
				"bucket":       types.StringValue(tioneTrainingTaskTestBucket),
				"region":       types.StringValue(tioneTrainingTaskTestRegion),
				"paths":        types.ListValueMust(types.StringType, []attr.Value{types.StringValue(tioneTrainingTaskTestPath)}),
				"mount_params": types.StringNull(),
			}),
			"cfs_source":                 types.ObjectNull(svtione.TioneTrainingTaskCFSSourceAttrTypes()),
			"hdfs_source":                types.ObjectNull(svtione.TioneTrainingTaskHDFSSourceAttrTypes()),
			"goose_fs_source":            types.ObjectNull(svtione.TioneTrainingTaskGooseFSSourceAttrTypes()),
			"cfs_turbo_source":           types.ObjectNull(svtione.TioneTrainingTaskCFSTurboSourceAttrTypes()),
			"local_disk_source":          types.ObjectNull(svtione.TioneTrainingTaskLocalDiskSourceAttrTypes()),
			"cbs_source":                 types.ObjectNull(svtione.TioneTrainingTaskCBSSourceAttrTypes()),
			"host_path_source":           types.ObjectNull(svtione.TioneTrainingTaskHostPathSourceAttrTypes()),
			"public_data_source":         types.ObjectNull(svtione.TioneTrainingTaskPublicDataSourceAttrTypes()),
			"preload_file_source":        types.ObjectNull(svtione.TioneTrainingTaskPreloadFileSourceAttrTypes()),
			"goosefsx_client_cluster_id": types.StringNull(),
			"read_only":                  types.BoolNull(),
		})}),
		VpcId:               types.StringNull(),
		SubnetId:            types.StringNull(),
		Output:              types.ObjectNull(svtione.TioneTrainingTaskCosPathInfoAttrTypes()),
		LogConfig:           types.ObjectNull(svtione.TioneTrainingTaskLogConfigAttrTypes()),
		TuningParameters:    types.StringNull(),
		LogEnable:           types.BoolNull(),
		Remark:              types.StringNull(),
		DataSource:          types.StringNull(),
		CallbackUrl:         types.StringNull(),
		SchedulePolicy:      types.ObjectNull(svtione.TioneTrainingTaskSchedulePolicyAttrTypes()),
		EncodedStartCmdInfo: types.ObjectNull(svtione.TioneTrainingTaskEncodedStartCmdInfoAttrTypes()),
		CodeRepos:           types.SetNull(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskCodeRepoAttrTypes()}),
		ExposeNetworkConfig: types.ObjectNull(svtione.TioneTrainingTaskExposeNetworkConfigAttrTypes()),
		Envs: types.SetValueMust(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskEnvAttrTypes()}, []attr.Value{types.ObjectValueMust(svtione.TioneTrainingTaskEnvAttrTypes(), map[string]attr.Value{
			"name":       types.StringValue(tioneTrainingTaskTestEnvName),
			"value":      types.StringValue(tioneTrainingTaskTestEnvValue),
			"is_private": types.BoolNull(),
		})}),
		TrainToolConfig:        types.ObjectNull(svtione.TioneTrainingTaskTrainToolConfigAttrTypes()),
		ResourceSupplyAttrType: types.ObjectNull(svtione.TioneTrainingTaskResourceSupplyAttributeAttrTypes()),
		Queues:                 types.SetValueMust(types.StringType, []attr.Value{types.StringValue(tioneTrainingTaskTestQueue)}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			tioneTrainingTaskTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
			},
		)},
	}
}

// assertTioneTrainingTaskModel asserts the identity and the fields the
// fixture carries through the write and read paths.
func assertTioneTrainingTaskModel(t *testing.T, m svtione.TioneTrainingTaskResourceModel) {
	t.Helper()

	if m.Id.ValueString() != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), tioneTrainingTaskTestId)
	}
	if m.Name.ValueString() != tioneTrainingTaskTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), tioneTrainingTaskTestName)
	}
	if m.ChargeType.ValueString() != tioneTrainingTaskTestChargeType {
		t.Errorf("charge_type = %q, want %q", m.ChargeType.ValueString(), tioneTrainingTaskTestChargeType)
	}

	var resourceConfigInfos []svtione.TioneTrainingTaskResourceConfigInfoModel
	if diags := m.ResourceConfigInfos.ElementsAs(context.Background(), &resourceConfigInfos, false); diags.HasError() {
		t.Fatalf("resource_config_infos: %v", diags.Errors())
	}
	if len(resourceConfigInfos) != 1 || resourceConfigInfos[0].Role.ValueString() != tioneTrainingTaskTestRole {
		t.Errorf("resource_config_infos = %v, want one %q entry", resourceConfigInfos, tioneTrainingTaskTestRole)
	}
}

// tioneTrainingTaskTestContext wires the resource to a configured client;
// the SDK client methods are stubbed per test case.
type tioneTrainingTaskTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneTrainingTaskTestContext(t *testing.T) *tioneTrainingTaskTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneTrainingTaskResource()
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

	return &tioneTrainingTaskTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tioneTrainingTaskTestContext) plan(t *testing.T, m svtione.TioneTrainingTaskResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneTrainingTaskTestContext) state(t *testing.T, m svtione.TioneTrainingTaskResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchTioneTrainingTaskSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level mode; the service methods themselves are never patched).
func patchTioneTrainingTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneTrainingTaskDescribe stubs DescribeTrainingTask with a fixed
// status. The create wait polls this API; the status RUNNNING is the
// terminal state reported on the first call, so the wait finishes at once.
func stubTioneTrainingTaskDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, status string) {
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     req.Id,
				Name:   tioneTrainingTaskStr(tioneTrainingTaskTestName),
				Status: tioneTrainingTaskStr(status),
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
}

// TestTioneTrainingTaskCreateSuccess verifies that Create sends the request
// fields, tracks the returned training task id, waits for the instance
// status and persists the state.
func TestTioneTrainingTaskCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		captured = req

		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			Id:        tioneTrainingTaskStr(tioneTrainingTaskTestId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneTrainingTaskDescribe(patches, tioneClient, "RUNNING")

	// The plan carries a null id: Create must fill it from the response.
	model := tioneTrainingTaskTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateTrainingTask request is nil")
	}
	if captured.Name == nil || *captured.Name != tioneTrainingTaskTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, tioneTrainingTaskTestName)
	}
	if captured.ChargeType == nil || *captured.ChargeType != tioneTrainingTaskTestChargeType {
		t.Errorf("create request charge_type = %v, want %q", captured.ChargeType, tioneTrainingTaskTestChargeType)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneTrainingTaskTestTiProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneTrainingTaskTestTiProjectId)
	}
	if captured.FrameworkName == nil || *captured.FrameworkName != tioneTrainingTaskTestFramework {
		t.Errorf("create request framework_name = %v, want %q", captured.FrameworkName, tioneTrainingTaskTestFramework)
	}
	if len(captured.ResourceConfigInfos) != 1 {
		t.Fatalf("create request resource_config_infos = %v, want one entry", captured.ResourceConfigInfos)
	} else {
		info := captured.ResourceConfigInfos[0]
		if info.Role == nil || *info.Role != tioneTrainingTaskTestRole {
			t.Errorf("create request role = %v, want %q", info.Role, tioneTrainingTaskTestRole)
		}
		if info.InstanceType == nil || *info.InstanceType != tioneTrainingTaskTestInstanceTyp {
			t.Errorf("create request instance_type = %v, want %q", info.InstanceType, tioneTrainingTaskTestInstanceTyp)
		}
		if info.InstanceNum == nil || *info.InstanceNum != tioneTrainingTaskTestInstanceNum {
			t.Errorf("create request instance_num = %v, want %d", info.InstanceNum, tioneTrainingTaskTestInstanceNum)
		}
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != tioneTrainingTaskTestTagKey {
		t.Errorf("create request tags = %v, want [%q]", captured.Tags, tioneTrainingTaskTestTagKey)
	}
	if captured.StartCmdInfo == nil || captured.StartCmdInfo.StartCmd == nil || *captured.StartCmdInfo.StartCmd != tioneTrainingTaskTestStartCmd {
		t.Errorf("create request start_cmd_info.start_cmd = %v, want %q", captured.StartCmdInfo, tioneTrainingTaskTestStartCmd)
	}
	if len(captured.DataConfigs) != 1 || captured.DataConfigs[0].COSSource == nil || captured.DataConfigs[0].COSSource.Bucket == nil || *captured.DataConfigs[0].COSSource.Bucket != tioneTrainingTaskTestBucket {
		t.Errorf("create request data_configs[0].cos_source.bucket is wrong: %v", captured.DataConfigs)
	}
	if len(captured.Envs) != 1 || captured.Envs[0].Name == nil || *captured.Envs[0].Name != tioneTrainingTaskTestEnvName {
		t.Errorf("create request envs = %v, want [%q]", captured.Envs, tioneTrainingTaskTestEnvName)
	}
	if len(captured.Queues) != 1 || captured.Queues[0] == nil || *captured.Queues[0] != tioneTrainingTaskTestQueue {
		t.Errorf("create request queues = %v, want [%q]", captured.Queues, tioneTrainingTaskTestQueue)
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneTrainingTaskModel(t, got)
}

// TestTioneTrainingTaskCreateEmptyId verifies that Create fails loudly when
// the API returns no training task id.
func TestTioneTrainingTaskCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneTrainingTaskTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty training task id")
	}
}

// TestTioneTrainingTaskCreateWaitTimeout verifies that a task which never
// reaches its terminal state ends the apply with an error once the (short)
// user timeout elapses — this exercises the `timeouts` block end to end.
func TestTioneTrainingTaskCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			Id:        tioneTrainingTaskStr(tioneTrainingTaskTestId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// SUBMITTING never settles: the only stub allowed to never report a
	// terminal state; the 5s user timeout ends the wait.
	stubTioneTrainingTaskDescribe(patches, tioneClient, "SUBMITTING")

	model := tioneTrainingTaskTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the task never reaches its terminal state")
	}
}

// TestTioneTrainingTaskCreateApiError verifies API failures surface as
// errors.
func TestTioneTrainingTaskCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := tioneTrainingTaskTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneTrainingTaskReadSuccess verifies Read keeps the tracked task in
// state when the cloud still reports it.
func TestTioneTrainingTaskReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var gotTrainingTaskId string
	var gotTiProjectId string
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		if req.Id != nil {
			gotTrainingTaskId = *req.Id
		}
		if req.TiProjectId != nil {
			gotTiProjectId = *req.TiProjectId
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneTrainingTaskTestDetail(),
			RequestId:          tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneTrainingTaskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTrainingTaskId != tioneTrainingTaskTestId {
		t.Errorf("DescribeTrainingTask called with id %q, want %q", gotTrainingTaskId, tioneTrainingTaskTestId)
	}
	if gotTiProjectId != tioneTrainingTaskTestTiProjectId {
		t.Errorf("DescribeTrainingTask called with ti_project_id %q, want %q", gotTiProjectId, tioneTrainingTaskTestTiProjectId)
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneTrainingTaskModel(t, got)
}

// TestTioneTrainingTaskReadRefreshesCloudFields verifies that Read (and the
// import path) backfills cloud-reported fields into state through
// refreshTioneTrainingTaskModel (the same refresh pattern as
// tencentcloud_antiddos_protection).
func TestTioneTrainingTaskReadRefreshesCloudFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		detail := tioneTrainingTaskTestDetail()
		detail.Name = tioneTrainingTaskStr(tioneTrainingTaskTestName)
		detail.ChargeType = tioneTrainingTaskStr(tioneTrainingTaskTestChargeType)
		detail.FrameworkName = tioneTrainingTaskStr(tioneTrainingTaskTestFramework)
		cpu, memory, instanceNum := uint64(tioneTrainingTaskTestCpu), uint64(tioneTrainingTaskTestMemory), uint64(tioneTrainingTaskTestInstanceNum)
		detail.ResourceConfigInfos = []*tionev20211111.ResourceConfigInfo{
			{
				Role:         tioneTrainingTaskStr(tioneTrainingTaskTestRole),
				Cpu:          &cpu,
				Memory:       &memory,
				InstanceType: tioneTrainingTaskStr(tioneTrainingTaskTestInstanceTyp),
				InstanceNum:  &instanceNum,
			},
		}
		detail.Tags = []*tionev20211111.Tag{
			{TagKey: tioneTrainingTaskStr(tioneTrainingTaskTestTagKey), TagValue: tioneTrainingTaskStr(tioneTrainingTaskTestTagValue)},
		}
		detail.ImageInfo = &tionev20211111.ImageInfo{
			ImageType: tioneTrainingTaskStr("CUSTOM"),
			ImageUrl:  tioneTrainingTaskStr("tione.tencentcloudcr.com/test/image:v1"),
		}
		detail.CallbackUrl = tioneTrainingTaskStr("")
		detail.CodePackagePath = &tionev20211111.CosPathInfo{
			Bucket: tioneTrainingTaskStr(""),
			Region: tioneTrainingTaskStr(""),
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: detail,
			RequestId:          tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneTrainingTaskTestModel()
	model.Name = types.StringNull()
	model.ChargeType = types.StringNull()
	model.FrameworkName = types.StringNull()
	model.ResourceConfigInfos = types.SetNull(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskResourceConfigInfoAttrTypes()})
	model.Tags = types.SetNull(types.ObjectType{AttrTypes: svtione.TioneTrainingTaskTagAttrTypes()})
	model.ImageInfo = types.ObjectNull(svtione.TioneTrainingTaskImageInfoAttrTypes())
	model.CallbackUrl = types.StringNull()
	model.CodePackagePath = types.ObjectNull(svtione.TioneTrainingTaskCosPathInfoAttrTypes())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != tioneTrainingTaskTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tioneTrainingTaskTestName)
	}
	if got.ChargeType.ValueString() != tioneTrainingTaskTestChargeType {
		t.Errorf("charge_type = %q, want %q", got.ChargeType.ValueString(), tioneTrainingTaskTestChargeType)
	}
	if got.ResourceConfigInfos.IsNull() || len(got.ResourceConfigInfos.Elements()) != 1 {
		t.Fatalf("resource_config_infos = %v, want one entry", got.ResourceConfigInfos)
	}
	entry := got.ResourceConfigInfos.Elements()[0].(types.Object).Attributes()
	if v := entry["role"].(types.String); v.ValueString() != tioneTrainingTaskTestRole {
		t.Errorf("resource_config_infos[0].role = %v, want %q", v, tioneTrainingTaskTestRole)
	}
	if got.Tags.IsNull() || len(got.Tags.Elements()) != 1 {
		t.Fatalf("tags = %v, want one entry", got.Tags)
	}
	if got.ImageInfo.IsNull() {
		t.Fatal("image_info = null, want the cloud object")
	}
	if v := got.ImageInfo.Attributes()["image_type"].(types.String); v.ValueString() != "CUSTOM" {
		t.Errorf("image_info.image_type = %v, want CUSTOM", v)
	}
	if !got.CallbackUrl.IsNull() {
		t.Errorf("callback_url = %v, want null for an empty cloud string", got.CallbackUrl)
	}
	if !got.CodePackagePath.IsNull() {
		t.Errorf("code_package_path = %v, want null for an all-empty cloud object", got.CodePackagePath)
	}
}

// TestTioneTrainingTaskReadNotFound verifies that a describe answer without
// the task detail drops the resource from state (confirmed not-found).
func TestTioneTrainingTaskReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneTrainingTaskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the training task is confirmed gone")
	}
}

// TestTioneTrainingTaskReadApiError verifies a transport failure surfaces
// as an error diagnostic and keeps the resource in state.
func TestTioneTrainingTaskReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneTrainingTaskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneTrainingTaskUpdateTimeoutsOnly verifies that a plan differing
// from the state in the `timeouts` block alone calls NO write API: the
// cloud has no update API, so every attribute change replaces the resource
// and only a timeouts-only plan reaches Update.
func TestTioneTrainingTaskUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	createCalls := 0
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		createCalls++

		return nil, fmt.Errorf("the create API must not be called")
	})
	deleteCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DeleteTrainingTask", func(req *tionev20211111.DeleteTrainingTaskRequest) (*tionev20211111.DeleteTrainingTaskResponse, error) {
		deleteCalls++

		return nil, fmt.Errorf("the delete API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneTrainingTaskTestDetail(),
			RequestId:          tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	plannedModel := tioneTrainingTaskTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneTrainingTaskTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("7s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneTrainingTaskTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneTrainingTaskTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if createCalls != 0 || deleteCalls != 0 {
		t.Errorf("write APIs were called (create=%d, delete=%d) for a timeouts-only change", createCalls, deleteCalls)
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneTrainingTaskModel(t, got)
}

// TestTioneTrainingTaskDeleteSuccess verifies Delete sends the delete
// request with the tracked id and project.
func TestTioneTrainingTaskDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteTrainingTask", func(req *tionev20211111.DeleteTrainingTaskRequest) (*tionev20211111.DeleteTrainingTaskResponse, error) {
		captured = req

		return &tionev20211111.DeleteTrainingTaskResponse{Response: &tionev20211111.DeleteTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteTrainingTask request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneTrainingTaskTestId {
		t.Errorf("delete request id = %v, want %q", captured.Id, tioneTrainingTaskTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneTrainingTaskTestTiProjectId {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneTrainingTaskTestTiProjectId)
	}
}

// TestTioneTrainingTaskDeleteApiError verifies delete failures surface as
// errors.
func TestTioneTrainingTaskDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DeleteTrainingTask", func(req *tionev20211111.DeleteTrainingTaskRequest) (*tionev20211111.DeleteTrainingTaskResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestTioneTrainingTaskServiceCreateTrainingTask verifies the service
// method extracts the training task id from the response and fails loudly
// on a nil id.
func TestTioneTrainingTaskServiceCreateTrainingTask(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := patchTioneTrainingTaskSdkClient(patches, client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			Id:        tioneTrainingTaskStr(tioneTrainingTaskTestId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	service := svtione.NewTioneService(client)
	id, err := service.CreateTrainingTask(context.Background(), tionev20211111.NewCreateTrainingTaskRequest())
	if err != nil {
		t.Fatalf("CreateTrainingTask failed: %v", err)
	}
	if id != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want %q", id, tioneTrainingTaskTestId)
	}

	patches.Reset()
	tioneClient = patchTioneTrainingTaskSdkClient(patches, client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	if _, err := service.CreateTrainingTask(context.Background(), tionev20211111.NewCreateTrainingTaskRequest()); err == nil {
		t.Fatal("CreateTrainingTask should fail on an empty id")
	}
}

// TestTioneTrainingTaskServiceWaitCreateResult verifies the instance-status
// wait: a terminal status on the first poll returns at once, and a failure
// status ends the wait with an error.
func TestTioneTrainingTaskServiceWaitCreateResult(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := patchTioneTrainingTaskSdkClient(patches, client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     tioneTrainingTaskStr(tioneTrainingTaskTestId),
				Status: tioneTrainingTaskStr("RUNNING"),
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	service := svtione.NewTioneService(client)
	if err := service.WaitTioneTrainingTaskCreateResult(context.Background(), tioneTrainingTaskTestId, "", tioneTrainingTaskShortTimeout()); err != nil {
		t.Fatalf("wait failed on the terminal status: %v", err)
	}

	patches.Reset()
	tioneClient = patchTioneTrainingTaskSdkClient(patches, client)
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     tioneTrainingTaskStr(tioneTrainingTaskTestId),
				Status: tioneTrainingTaskStr("SUBMIT_FAILED"),
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	if err := service.WaitTioneTrainingTaskCreateResult(context.Background(), tioneTrainingTaskTestId, "", tioneTrainingTaskShortTimeout()); err == nil {
		t.Fatal("wait should fail on the SUBMIT_FAILED status")
	}
}

// tioneTrainingTaskShortTimeout returns the short timeout used by the
// service wait test.
func tioneTrainingTaskShortTimeout() time.Duration {
	return 5 * time.Second
}

// TestTioneTrainingTaskCreateKeepsPlannedExposeNetworkConfig reproduces the
// "inconsistent result after apply" report: expose_network_config is a
// create-only (RequiresReplace) Optional object, so a configured ssh_config
// whose pod_ssh_info is omitted is planned as a KNOWN null. The cloud assigns
// a real pod SSH address after the apply; the apply read-back must keep the
// planned null verbatim (the read-time refresh may adopt it on the next plan).
func TestTioneTrainingTaskCreateKeepsPlannedExposeNetworkConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			Id:        tioneTrainingTaskStr(tioneTrainingTaskTestId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// the cloud reports the pod SSH address it assigned
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:         req.Id,
				Name:       tioneTrainingTaskStr(tioneTrainingTaskTestName),
				Status:     tioneTrainingTaskStr("RUNNING"),
				ChargeType: tioneTrainingTaskStr(tioneTrainingTaskTestChargeType),
				ExposeNetworkConfig: &tionev20211111.ExposeNetworkConfig{
					SSHConfig: &tionev20211111.SSHConfig{
						Enable: tioneTrainingTaskBool(true),
						PodSSHInfo: &tionev20211111.PodSSHInfo{
							Host:         tioneTrainingTaskStr("172.16.32.23"),
							Port:         func() *int64 { v := int64(12345); return &v }(),
							LoginCommand: tioneTrainingTaskStr("ssh -p 12345 arunma@172.16.32.23"),
						},
					},
				},
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	// the plan configures expose_network_config.ssh_config but omits pod_ssh_info
	model := tioneTrainingTaskTestModel()
	model.Id = types.StringNull()
	model.ExposeNetworkConfig = types.ObjectValueMust(svtione.TioneTrainingTaskExposeNetworkConfigAttrTypes(), map[string]attr.Value{
		"ssh_config": types.ObjectValueMust(svtione.TioneTrainingTaskSSHConfigAttrTypes(), map[string]attr.Value{
			"enable":                       types.BoolValue(true),
			"public_key":                   types.StringNull(),
			"port":                         types.Int64Null(),
			"login_command":                types.StringNull(),
			"is_address_changed":           types.BoolNull(),
			"pod_ssh_info":                 types.ObjectNull(svtione.TioneTrainingTaskPodSSHInfoAttrTypes()),
			"user_credential_id_list":      types.ListNull(types.StringType),
			"disable_shared_public_access": types.BoolNull(),
		}),
		"expose_port_config": types.ObjectNull(svtione.TioneTrainingTaskExposePortConfigAttrTypes()),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var expose svtione.TioneTrainingTaskExposeNetworkConfigModel
	if diags := got.ExposeNetworkConfig.As(context.Background(), &expose, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("expose_network_config: %v", diags.Errors())
	}
	if !expose.SSHConfig.IsNull() {
		var ssh svtione.TioneTrainingTaskSSHConfigModel
		if diags := expose.SSHConfig.As(context.Background(), &ssh, basetypes.ObjectAsOptions{}); diags.HasError() {
			t.Fatalf("ssh_config: %v", diags.Errors())
		}
		if !ssh.PodSSHInfo.IsNull() {
			var pod svtione.TioneTrainingTaskPodSSHInfoModel
			if diags := ssh.PodSSHInfo.As(context.Background(), &pod, basetypes.ObjectAsOptions{}); !diags.HasError() {
				t.Errorf("pod_ssh_info = {host:%q port:%d login_command:%q}, want the planned null (known planned values stay verbatim)", pod.Host.ValueString(), pod.Port.ValueInt64(), pod.LoginCommand.ValueString())
			}
		}
	}
}

// TestTioneTrainingTaskModifyPlanTimeoutsNoDrift verifies the `timeouts` block
// is compared by duration semantics: the configuration spells the create
// timeout differently from the value recorded in state (the shape left by an
// import or an earlier apply, e.g. `30m` vs `30m0s`), and the plan must report
// no change for the block instead of a spurious in-place update.
func TestTioneTrainingTaskModifyPlanTimeoutsNoDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)

	state := tioneTrainingTaskTestModel()
	state.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneTrainingTaskTimeoutsAttrTypes(),
		map[string]attr.Value{"create": types.StringValue("30m0s")},
	)}
	config := tioneTrainingTaskTestModel()
	config.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneTrainingTaskTimeoutsAttrTypes(),
		map[string]attr.Value{"create": types.StringValue("30m")},
	)}
	// the literal plan the framework would produce before ModifyPlan runs
	plan := config

	var modifyResp resource.ModifyPlanResponse
	modifyResp.Plan = tfsdk.Plan{Schema: ctx.schema, Raw: ctx.plan(t, plan).Raw}
	ctx.resource.(resource.ResourceWithModifyPlan).ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: ctx.plan(t, config).Raw},
		State:  ctx.state(t, state),
		Plan:   ctx.plan(t, plan),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	plannedCreate, _ := got.Timeouts.Object.Attributes()["create"].(types.String)
	if plannedCreate.IsNull() {
		t.Fatal("timeouts.create is missing from the planned timeouts block")
	}
	if plannedCreate.ValueString() != "30m0s" {
		t.Errorf("planned timeouts.create = %q, want the state spelling 30m0s (same duration, no diff)", plannedCreate.ValueString())
	}
}

// TestTioneTrainingTaskModifyPlanTimeoutsRealDiffKept verifies a genuinely
// different configured duration still produces the normal in-place diff.
func TestTioneTrainingTaskModifyPlanTimeoutsRealDiffKept(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)

	state := tioneTrainingTaskTestModel()
	state.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneTrainingTaskTimeoutsAttrTypes(),
		map[string]attr.Value{"create": types.StringValue("30m")},
	)}
	config := tioneTrainingTaskTestModel()
	config.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneTrainingTaskTimeoutsAttrTypes(),
		map[string]attr.Value{"create": types.StringValue("45m")},
	)}
	plan := config

	var modifyResp resource.ModifyPlanResponse
	modifyResp.Plan = tfsdk.Plan{Schema: ctx.schema, Raw: ctx.plan(t, plan).Raw}
	ctx.resource.(resource.ResourceWithModifyPlan).ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: ctx.plan(t, config).Raw},
		State:  ctx.state(t, state),
		Plan:   ctx.plan(t, plan),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	plannedCreate, _ := got.Timeouts.Object.Attributes()["create"].(types.String)
	if plannedCreate.ValueString() != "45m" {
		t.Errorf("planned timeouts.create = %q, want the configured 45m (a real change)", plannedCreate.ValueString())
	}
}
