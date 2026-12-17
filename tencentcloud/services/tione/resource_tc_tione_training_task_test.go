// Unit tests for tencentcloud_tione_training_task (gomonkey stubbed style —
// no real cloud credentials, no TF_ACC). The SDK client accessor and the SDK
// client methods are stubbed in TWO levels; the service methods run for real.
//
// Run command (the -gcflags disable inlining, which gomonkey needs):
//
//	go test -p 2 ./tencentcloud/services/tione/ -run "TestTioneTrainingTask" -v -count=1 -gcflags="all=-l"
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

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneTrainingTaskTestId           = "train-12345"
	tioneTrainingTaskTestName         = "tf-example-training-task"
	tioneTrainingTaskTestCharge       = "POSTPAID_BY_HOUR"
	tioneTrainingTaskTestProjectId    = "tf-project-123"
	tioneTrainingTaskTestInstance     = "instance-12345"
	tioneTrainingTaskTestExportId     = "export-12345"
	tioneTrainingTaskTestRole         = "WORKER"
	tioneTrainingTaskTestInstanceType = "TI.S.MEDIUM.POST"
	tioneTrainingTaskTestTagKey       = "env"
	tioneTrainingTaskTestTagValue     = "tf"
)

// tioneTrainingTaskRDMAConfigAttrTypes mirrors the attribute types of the rdma_config object declared by the resource schema.
func tioneTrainingTaskRDMAConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable": types.BoolType,
	}
}

// tioneTrainingTaskResourceConfigInfoAttrTypes mirrors the attribute types of the resource_config_info object declared by the resource schema.
func tioneTrainingTaskResourceConfigInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"role":                types.StringType,
		"cpu":                 types.Int64Type,
		"memory":              types.Int64Type,
		"gpu_type":            types.StringType,
		"gpu":                 types.Int64Type,
		"instance_type":       types.StringType,
		"instance_num":        types.Int64Type,
		"instance_type_alias": types.StringType,
		"rdma_config":         types.ObjectType{AttrTypes: tioneTrainingTaskRDMAConfigAttrTypes()},
	}
}

// tioneTrainingTaskTagAttrTypes mirrors the attribute types of the tag object declared by the resource schema.
func tioneTrainingTaskTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// tioneTrainingTaskImageSecretAttrTypes mirrors the attribute types of the image_secret object declared by the resource schema.
func tioneTrainingTaskImageSecretAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key_id":    types.StringType,
		"username":  types.StringType,
		"password":  types.StringType,
		"secret_id": types.StringType,
	}
}

// tioneTrainingTaskImageInfoAttrTypes mirrors the attribute types of the image_info object declared by the resource schema.
func tioneTrainingTaskImageInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"image_type":             types.StringType,
		"image_url":              types.StringType,
		"registry_region":        types.StringType,
		"registry_id":            types.StringType,
		"allow_save_all_content": types.BoolType,
		"image_name":             types.StringType,
		"support_data_pipeline":  types.BoolType,
		"image_secret":           types.ObjectType{AttrTypes: tioneTrainingTaskImageSecretAttrTypes()},
	}
}

// tioneTrainingTaskCosPathInfoAttrTypes mirrors the attribute types of the cos_path_info object declared by the resource schema.
func tioneTrainingTaskCosPathInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"bucket":       types.StringType,
		"region":       types.StringType,
		"paths":        types.ListType{ElemType: types.StringType},
		"mount_params": types.StringType,
	}
}

// tioneTrainingTaskStartCmdInfoAttrTypes mirrors the attribute types of the start_cmd_info object declared by the resource schema.
func tioneTrainingTaskStartCmdInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_cmd":        types.StringType,
		"ps_start_cmd":     types.StringType,
		"worker_start_cmd": types.StringType,
	}
}

// tioneTrainingTaskDataSetConfigAttrTypes mirrors the attribute types of the data_set_config object declared by the resource schema.
func tioneTrainingTaskDataSetConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id": types.StringType,
	}
}

// tioneTrainingTaskCFSConfigAttrTypes mirrors the attribute types of the cfs_config object declared by the resource schema.
func tioneTrainingTaskCFSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                types.StringType,
		"path":              types.StringType,
		"mount_type":        types.StringType,
		"protocol":          types.StringType,
		"is_preset_storage": types.BoolType,
	}
}

// tioneTrainingTaskHDFSConfigAttrTypes mirrors the attribute types of the hdfs_config object declared by the resource schema.
func tioneTrainingTaskHDFSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// tioneTrainingTaskGooseFSAttrTypes mirrors the attribute types of the goosefs object declared by the resource schema.
func tioneTrainingTaskGooseFSAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":            types.StringType,
		"type":          types.StringType,
		"path":          types.StringType,
		"name_space":    types.StringType,
		"mount_options": types.StringType,
		"fuse_options":  types.StringType,
	}
}

// tioneTrainingTaskCFSTurboAttrTypes mirrors the attribute types of the cfs_turbo object declared by the resource schema.
func tioneTrainingTaskCFSTurboAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// tioneTrainingTaskLocalDiskAttrTypes mirrors the attribute types of the local_disk object declared by the resource schema.
func tioneTrainingTaskLocalDiskAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"instance_id": types.StringType,
		"local_path":  types.StringType,
	}
}

// tioneTrainingTaskCBSConfigAttrTypes mirrors the attribute types of the cbs_config object declared by the resource schema.
func tioneTrainingTaskCBSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"volume_size_in_gb": types.Int64Type,
	}
}

// tioneTrainingTaskHostPathAttrTypes mirrors the attribute types of the host_path object declared by the resource schema.
func tioneTrainingTaskHostPathAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"path": types.StringType,
	}
}

// tioneTrainingTaskPublicDataSourceFSAttrTypes mirrors the attribute types of the public_data_source_fs object declared by the resource schema.
func tioneTrainingTaskPublicDataSourceFSAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"data_source_id": types.StringType,
		"sub_path":       types.StringType,
	}
}

// tioneTrainingTaskDataConfigAttrTypes mirrors the attribute types of the data_config object declared by the resource schema.
func tioneTrainingTaskDataConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mapping_path":       types.StringType,
		"data_source_usage":  types.StringType,
		"data_source_type":   types.StringType,
		"data_set_source":    types.ObjectType{AttrTypes: tioneTrainingTaskDataSetConfigAttrTypes()},
		"cos_source":         types.ObjectType{AttrTypes: tioneTrainingTaskCosPathInfoAttrTypes()},
		"cfs_source":         types.ObjectType{AttrTypes: tioneTrainingTaskCFSConfigAttrTypes()},
		"hdfs_source":        types.ObjectType{AttrTypes: tioneTrainingTaskHDFSConfigAttrTypes()},
		"goosefs_source":     types.ObjectType{AttrTypes: tioneTrainingTaskGooseFSAttrTypes()},
		"cfs_turbo_source":   types.ObjectType{AttrTypes: tioneTrainingTaskCFSTurboAttrTypes()},
		"local_disk_source":  types.ObjectType{AttrTypes: tioneTrainingTaskLocalDiskAttrTypes()},
		"cbs_source":         types.ObjectType{AttrTypes: tioneTrainingTaskCBSConfigAttrTypes()},
		"host_path_source":   types.ObjectType{AttrTypes: tioneTrainingTaskHostPathAttrTypes()},
		"public_data_source": types.ObjectType{AttrTypes: tioneTrainingTaskPublicDataSourceFSAttrTypes()},
		"read_only":          types.BoolType,
	}
}

// tioneTrainingTaskLogConfigAttrTypes mirrors the attribute types of the log_config object declared by the resource schema.
func tioneTrainingTaskLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"logset_id": types.StringType,
		"topic_id":  types.StringType,
	}
}

// tioneTrainingTaskResourceReservationConfigAttrTypes mirrors the attribute types of the resource_reservation_config object declared by the resource schema.
func tioneTrainingTaskResourceReservationConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":                    types.BoolType,
		"reserve_duration_in_hours": types.Int64Type,
	}
}

// tioneTrainingTaskSchedulePolicyAttrTypes mirrors the attribute types of the schedule_policy object declared by the resource schema.
func tioneTrainingTaskSchedulePolicyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"priority_class":                          types.StringType,
		"back_off_limit":                          types.Int64Type,
		"cross_resource_group_scheduling":         types.BoolType,
		"disable_task_failure_as_restart_trigger": types.BoolType,
		"check_node_failure_as_restart_trigger":   types.BoolType,
		"resource_reservation_config":             types.ObjectType{AttrTypes: tioneTrainingTaskResourceReservationConfigAttrTypes()},
	}
}

// tioneTrainingTaskEncodedStartCmdInfoAttrTypes mirrors the attribute types of the encoded_start_cmd_info object declared by the resource schema.
func tioneTrainingTaskEncodedStartCmdInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_cmd_info": types.StringType,
	}
}

// tioneTrainingTaskCodeRepoConfigAttrTypes mirrors the attribute types of the code_repo_config object declared by the resource schema.
func tioneTrainingTaskCodeRepoConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":          types.StringType,
		"target_path": types.StringType,
	}
}

// tioneTrainingTaskSSHConfigAttrTypes mirrors the attribute types of the ssh_config object declared by the resource schema.
func tioneTrainingTaskSSHConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":             types.BoolType,
		"public_key":         types.StringType,
		"port":               types.Int64Type,
		"login_command":      types.StringType,
		"is_address_changed": types.BoolType,
	}
}

// tioneTrainingTaskExposePortConfigAttrTypes mirrors the attribute types of the expose_port_config object declared by the resource schema.
func tioneTrainingTaskExposePortConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":   types.BoolType,
		"vpc_id":   types.StringType,
		"clb_id":   types.StringType,
		"clb_host": types.StringType,
	}
}

// tioneTrainingTaskExposeNetworkConfigAttrTypes mirrors the attribute types of the expose_network_config object declared by the resource schema.
func tioneTrainingTaskExposeNetworkConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"ssh_config":         types.ObjectType{AttrTypes: tioneTrainingTaskSSHConfigAttrTypes()},
		"expose_port_config": types.ObjectType{AttrTypes: tioneTrainingTaskExposePortConfigAttrTypes()},
	}
}

// tioneTrainingTaskEnvVarAttrTypes mirrors the attribute types of the env_var object declared by the resource schema.
func tioneTrainingTaskEnvVarAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":       types.StringType,
		"value":      types.StringType,
		"is_private": types.BoolType,
	}
}

// tioneTrainingTaskTrainToolConfigAttrTypes mirrors the attribute types of the train_tool_config object declared by the resource schema.
func tioneTrainingTaskTrainToolConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_hang_monitor":        types.BoolType,
		"hang_monitor_nodes":         types.ListType{ElemType: types.StringType},
		"log_hang_timeout_in_minute": types.Int64Type,
	}
}

// tioneTrainingTaskResourceSupplyAttributeAttrTypes mirrors the attribute types of the resource_supply_attribute object declared by the resource schema.
func tioneTrainingTaskResourceSupplyAttributeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"supply_type":  types.StringType,
		"cluster_type": types.StringType,
	}
}

// tioneTrainingTaskTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value (raw zero values
// break tfsdk Plan/State reflection); resource_config_infos, tags and service
// carry fixture values, the rest are null.
func tioneTrainingTaskTestModel() svtione.TioneTrainingTaskResourceModel {
	return svtione.TioneTrainingTaskResourceModel{
		Id:         types.StringValue(tioneTrainingTaskTestId),
		ExportId:   types.StringValue(tioneTrainingTaskTestExportId),
		Name:       types.StringValue(tioneTrainingTaskTestName),
		ChargeType: types.StringValue(tioneTrainingTaskTestCharge),
		ResourceConfigInfos: types.ListValueMust(
			types.ObjectType{AttrTypes: tioneTrainingTaskResourceConfigInfoAttrTypes()},
			[]attr.Value{types.ObjectValueMust(
				tioneTrainingTaskResourceConfigInfoAttrTypes(),
				map[string]attr.Value{
					"role":                types.StringValue(tioneTrainingTaskTestRole),
					"cpu":                 types.Int64Null(),
					"memory":              types.Int64Null(),
					"gpu_type":            types.StringNull(),
					"gpu":                 types.Int64Null(),
					"instance_type":       types.StringValue(tioneTrainingTaskTestInstanceType),
					"instance_num":        types.Int64Value(1),
					"instance_type_alias": types.StringNull(),
					"rdma_config":         types.ObjectNull(tioneTrainingTaskRDMAConfigAttrTypes()),
				},
			)},
		),
		TiProjectId:          types.StringValue(tioneTrainingTaskTestProjectId),
		FrameworkName:        types.StringNull(),
		FrameworkVersion:     types.StringNull(),
		FrameworkEnvironment: types.StringNull(),
		ResourceGroupId:      types.StringNull(),
		Tags: types.SetValueMust(
			types.ObjectType{AttrTypes: tioneTrainingTaskTagAttrTypes()},
			[]attr.Value{types.ObjectValueMust(
				tioneTrainingTaskTagAttrTypes(),
				map[string]attr.Value{
					"tag_key":   types.StringValue(tioneTrainingTaskTestTagKey),
					"tag_value": types.StringValue(tioneTrainingTaskTestTagValue),
				},
			)},
		),
		ImageInfo:               types.ObjectNull(tioneTrainingTaskImageInfoAttrTypes()),
		CodePackagePath:         types.ObjectNull(tioneTrainingTaskCosPathInfoAttrTypes()),
		StartCmdInfo:            types.ObjectNull(tioneTrainingTaskStartCmdInfoAttrTypes()),
		TrainingMode:            types.StringNull(),
		DataConfigs:             types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTaskDataConfigAttrTypes()}),
		VpcId:                   types.StringNull(),
		SubnetId:                types.StringNull(),
		Output:                  types.ObjectNull(tioneTrainingTaskCosPathInfoAttrTypes()),
		LogConfig:               types.ObjectNull(tioneTrainingTaskLogConfigAttrTypes()),
		TuningParameters:        types.StringNull(),
		LogEnable:               types.BoolNull(),
		Remark:                  types.StringNull(),
		DataSource:              types.StringNull(),
		CallbackUrl:             types.StringNull(),
		SchedulePolicy:          types.ObjectNull(tioneTrainingTaskSchedulePolicyAttrTypes()),
		EncodedStartCmdInfo:     types.ObjectNull(tioneTrainingTaskEncodedStartCmdInfoAttrTypes()),
		CodeRepos:               types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTaskCodeRepoConfigAttrTypes()}),
		ExposeNetworkConfig:     types.ObjectNull(tioneTrainingTaskExposeNetworkConfigAttrTypes()),
		Envs:                    types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTaskEnvVarAttrTypes()}),
		TrainToolConfig:         types.ObjectNull(tioneTrainingTaskTrainToolConfigAttrTypes()),
		ResourceSupplyAttribute: types.ObjectNull(tioneTrainingTaskResourceSupplyAttributeAttrTypes()),
		Queues:                  types.SetNull(types.StringType),
		Service:                 types.StringValue("TRAIN"),
		ServiceId:               types.StringNull(),
		StartTime:               types.StringNull(),
		EndTime:                 types.StringNull(),
		Format:                  types.StringNull(),
		PodName:                 types.StringNull(),
		JobCategory:             types.StringNull(),
		InstanceType:            types.StringNull(),
		InstanceId:              types.StringNull(),
		Type:                    types.StringNull(),
	}
}

// tioneTrainingTaskTestUnknownComputed marks the Computed attributes the
// framework plans as unknown on a create (id and export_id).
func tioneTrainingTaskTestUnknownComputed(m svtione.TioneTrainingTaskResourceModel) svtione.TioneTrainingTaskResourceModel {
	m.Id = types.StringUnknown()
	m.ExportId = types.StringUnknown()

	return m
}

// tioneTrainingTaskTestDetail builds the DescribeTrainingTask response detail.
func tioneTrainingTaskTestDetail() *tionev20211111.TrainingTaskDetail {
	return &tionev20211111.TrainingTaskDetail{
		Id:               tioneTrainingTaskStr(tioneTrainingTaskTestId),
		Name:             tioneTrainingTaskStr(tioneTrainingTaskTestName),
		LatestInstanceId: tioneTrainingTaskStr(tioneTrainingTaskTestInstance),
		Status:           tioneTrainingTaskStr("RUNNING"),
	}
}

func tioneTrainingTaskStr(v string) *string { return &v }

// tioneTrainingTaskTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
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

// patchTioneTrainingTaskSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next (the two-level mode).
func patchTioneTrainingTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// TestTioneTrainingTaskCreateSuccess verifies that Create sends all the key
// request fields of CreateTrainingTask, derives the CreateExport ServiceId from
// the training task read-back when the config omits it, and tracks both ids.
func TestTioneTrainingTaskCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var capturedCreate *tionev20211111.CreateTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		capturedCreate = req

		return &tionev20211111.CreateTrainingTaskResponse{Response: &tionev20211111.CreateTrainingTaskResponseParams{
			Id:        tioneTrainingTaskStr(tioneTrainingTaskTestId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	var capturedDescribeId string
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		if req.Id != nil {
			capturedDescribeId = *req.Id
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneTrainingTaskTestDetail(),
			RequestId:          tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	var capturedExport *tionev20211111.CreateExportRequest
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		capturedExport = req

		return &tionev20211111.CreateExportResponse{Response: &tionev20211111.CreateExportResponseParams{
			ExportId:  tioneTrainingTaskStr(tioneTrainingTaskTestExportId),
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneTrainingTaskTestUnknownComputed(tioneTrainingTaskTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if capturedCreate == nil {
		t.Fatal("CreateTrainingTask request is nil")
	}
	if capturedCreate.Name == nil || *capturedCreate.Name != tioneTrainingTaskTestName {
		t.Errorf("create request name = %v, want %q", capturedCreate.Name, tioneTrainingTaskTestName)
	}
	if capturedCreate.ChargeType == nil || *capturedCreate.ChargeType != tioneTrainingTaskTestCharge {
		t.Errorf("create request charge_type = %v, want %q", capturedCreate.ChargeType, tioneTrainingTaskTestCharge)
	}
	if capturedCreate.TiProjectId == nil || *capturedCreate.TiProjectId != tioneTrainingTaskTestProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", capturedCreate.TiProjectId, tioneTrainingTaskTestProjectId)
	}
	if len(capturedCreate.ResourceConfigInfos) != 1 || capturedCreate.ResourceConfigInfos[0] == nil {
		t.Fatal("create request resource_config_infos is empty")
	}
	rci := capturedCreate.ResourceConfigInfos[0]
	if rci.Role == nil || *rci.Role != tioneTrainingTaskTestRole {
		t.Errorf("create request role = %v, want %q", rci.Role, tioneTrainingTaskTestRole)
	}
	if rci.InstanceType == nil || *rci.InstanceType != tioneTrainingTaskTestInstanceType {
		t.Errorf("create request instance_type = %v, want %q", rci.InstanceType, tioneTrainingTaskTestInstanceType)
	}
	if rci.InstanceNum == nil || *rci.InstanceNum != 1 {
		t.Errorf("create request instance_num = %v, want 1", rci.InstanceNum)
	}
	if len(capturedCreate.Tags) != 1 || capturedCreate.Tags[0] == nil {
		t.Fatal("create request tags is empty")
	}
	if capturedCreate.Tags[0].TagKey == nil || *capturedCreate.Tags[0].TagKey != tioneTrainingTaskTestTagKey {
		t.Errorf("create request tag_key = %v, want %q", capturedCreate.Tags[0].TagKey, tioneTrainingTaskTestTagKey)
	}

	if capturedDescribeId != tioneTrainingTaskTestId {
		t.Errorf("DescribeTrainingTask called with %q, want %q", capturedDescribeId, tioneTrainingTaskTestId)
	}

	if capturedExport == nil {
		t.Fatal("CreateExport request is nil")
	}
	if capturedExport.Service == nil || *capturedExport.Service != "TRAIN" {
		t.Errorf("export request service = %v, want TRAIN", capturedExport.Service)
	}
	// service_id is omitted from the config: it must be derived from the
	// LatestInstanceId of the read-back.
	if capturedExport.ServiceId == nil || *capturedExport.ServiceId != tioneTrainingTaskTestInstance {
		t.Errorf("export request service_id = %v, want the derived %q", capturedExport.ServiceId, tioneTrainingTaskTestInstance)
	}
	if capturedExport.TiProjectId == nil || *capturedExport.TiProjectId != tioneTrainingTaskTestProjectId {
		t.Errorf("export request ti_project_id = %v, want %q", capturedExport.TiProjectId, tioneTrainingTaskTestProjectId)
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneTrainingTaskTestId)
	}
	if got.ExportId.ValueString() != tioneTrainingTaskTestExportId {
		t.Errorf("export_id = %q, want %q", got.ExportId.ValueString(), tioneTrainingTaskTestExportId)
	}
	if got.Name.ValueString() != tioneTrainingTaskTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tioneTrainingTaskTestName)
	}
	if got.ChargeType.ValueString() != tioneTrainingTaskTestCharge {
		t.Errorf("charge_type = %q, want %q", got.ChargeType.ValueString(), tioneTrainingTaskTestCharge)
	}
}

// TestTioneTrainingTaskCreateExportFailureKeepsState verifies that a failed
// CreateExport surfaces an error while the created training task stays in
// state (a destroyable partial resource).
func TestTioneTrainingTaskCreateExportFailureKeepsState(t *testing.T) {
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
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: tioneTrainingTaskTestDetail(),
			RequestId:          tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "CreateExport", func(req *tionev20211111.CreateExportRequest) (*tionev20211111.CreateExportResponse, error) {
		return nil, fmt.Errorf("create export failed")
	})

	model := tioneTrainingTaskTestUnknownComputed(tioneTrainingTaskTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when CreateExport fails")
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want the persisted %q", got.Id.ValueString(), tioneTrainingTaskTestId)
	}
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

	model := tioneTrainingTaskTestUnknownComputed(tioneTrainingTaskTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty training task id")
	}
}

// TestTioneTrainingTaskCreateApiError verifies API failures surface as errors.
func TestTioneTrainingTaskCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateTrainingTask", func(req *tionev20211111.CreateTrainingTaskRequest) (*tionev20211111.CreateTrainingTaskResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := tioneTrainingTaskTestUnknownComputed(tioneTrainingTaskTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneTrainingTaskReadSuccess verifies Read keeps the state verbatim
// (no configurable attribute is refreshed) and addresses the task by id.
func TestTioneTrainingTaskReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var gotDescribeId, gotProjectId string
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		if req.Id != nil {
			gotDescribeId = *req.Id
		}
		if req.TiProjectId != nil {
			gotProjectId = *req.TiProjectId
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

	if gotDescribeId != tioneTrainingTaskTestId {
		t.Errorf("DescribeTrainingTask called with %q, want %q", gotDescribeId, tioneTrainingTaskTestId)
	}
	if gotProjectId != tioneTrainingTaskTestProjectId {
		t.Errorf("DescribeTrainingTask ti_project_id = %q, want %q", gotProjectId, tioneTrainingTaskTestProjectId)
	}

	var got svtione.TioneTrainingTaskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneTrainingTaskTestId)
	}
	if got.Name.ValueString() != tioneTrainingTaskTestName {
		t.Errorf("name = %q, want the unchanged %q", got.Name.ValueString(), tioneTrainingTaskTestName)
	}
	if got.ExportId.ValueString() != tioneTrainingTaskTestExportId {
		t.Errorf("export_id = %q, want the unchanged %q", got.ExportId.ValueString(), tioneTrainingTaskTestExportId)
	}
}

// TestTioneTrainingTaskReadNotFound verifies that a nil training task detail
// drops the resource from state (confirmed not-found).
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

// TestTioneTrainingTaskReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it).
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

// TestTioneTrainingTaskUpdateNoop verifies Update persists the plan verbatim
// without calling any write API (no update API covers this resource).
func TestTioneTrainingTaskUpdateNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	patchTioneTrainingTaskSdkClient(patches, ctx.client)

	// No SDK method is stubbed: any write API call fails the test loudly.
	plannedModel := tioneTrainingTaskTestModel()
	plannedModel.Name = types.StringValue("tf-example-renamed")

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

	var got svtione.TioneTrainingTaskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneTrainingTaskTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneTrainingTaskTestId)
	}
	if got.Name.ValueString() != "tf-example-renamed" {
		t.Errorf("name = %q, want the planned value", got.Name.ValueString())
	}
}

// TestTioneTrainingTaskDeleteSuccess verifies Delete runs DeleteExport with
// the recorded export id first and then StopTrainingTask with the task id.
func TestTioneTrainingTaskDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	var capturedDeleteExport *tionev20211111.DeleteExportRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		capturedDeleteExport = req

		return &tionev20211111.DeleteExportResponse{Response: &tionev20211111.DeleteExportResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	var capturedStop *tionev20211111.StopTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(req *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		capturedStop = req

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if capturedDeleteExport == nil {
		t.Fatal("DeleteExport request is nil")
	}
	if capturedDeleteExport.ExportId == nil || *capturedDeleteExport.ExportId != tioneTrainingTaskTestExportId {
		t.Errorf("delete export request export_id = %v, want %q", capturedDeleteExport.ExportId, tioneTrainingTaskTestExportId)
	}
	if capturedDeleteExport.TiProjectId == nil || *capturedDeleteExport.TiProjectId != tioneTrainingTaskTestProjectId {
		t.Errorf("delete export request ti_project_id = %v, want %q", capturedDeleteExport.TiProjectId, tioneTrainingTaskTestProjectId)
	}

	if capturedStop == nil {
		t.Fatal("StopTrainingTask request is nil")
	}
	if capturedStop.Id == nil || *capturedStop.Id != tioneTrainingTaskTestId {
		t.Errorf("stop request id = %v, want %q", capturedStop.Id, tioneTrainingTaskTestId)
	}
}

// TestTioneTrainingTaskDeleteWithoutExport verifies Delete skips DeleteExport
// when no export id is recorded (e.g. an imported resource) and only stops the
// training task.
func TestTioneTrainingTaskDeleteWithoutExport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		return nil, fmt.Errorf("the DeleteExport API must not be called")
	})
	var capturedStop *tionev20211111.StopTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(req *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		capturedStop = req

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	model := tioneTrainingTaskTestModel()
	model.ExportId = types.StringNull()

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if capturedStop == nil {
		t.Fatal("StopTrainingTask request is nil")
	}
	if capturedStop.Id == nil || *capturedStop.Id != tioneTrainingTaskTestId {
		t.Errorf("stop request id = %v, want %q", capturedStop.Id, tioneTrainingTaskTestId)
	}
}

// TestTioneTrainingTaskDeleteApiError verifies a DeleteExport failure surfaces
// as an error diagnostic.
func TestTioneTrainingTaskDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskTestContext(t)
	tioneClient := patchTioneTrainingTaskSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DeleteExport", func(req *tionev20211111.DeleteExportRequest) (*tionev20211111.DeleteExportResponse, error) {
		return nil, fmt.Errorf("delete export failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneTrainingTaskTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on a DeleteExport API error")
	}
}
