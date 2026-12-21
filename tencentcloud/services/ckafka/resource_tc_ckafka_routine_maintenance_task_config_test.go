package ckafka_test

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

	ckafkav20190819 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ckafka/v20190819"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svckafka "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ckafka"
)

const (
	ckafkaRoutineMaintenanceTaskConfigTestInstanceId  = "ckafka-12345"
	ckafkaRoutineMaintenanceTaskConfigTestType        = "QUOTA"
	ckafkaRoutineMaintenanceTaskConfigTestSubtype     = "INSTANCE_STORAGE_CAPACITY"
	ckafkaRoutineMaintenanceTaskConfigTestTopicName   = "tf-example-topic"
	ckafkaRoutineMaintenanceTaskConfigTestExtraConfig = "{}"
	ckafkaRoutineMaintenanceTaskConfigTestWeek        = "1,2"
	ckafkaRoutineMaintenanceTaskConfigTestFlowId      = int64(12345)
	ckafkaRoutineMaintenanceTaskConfigTestThreshold   = int64(80)
	ckafkaRoutineMaintenanceTaskConfigTestStepSize    = int64(10)
	ckafkaRoutineMaintenanceTaskConfigTestLimit       = int64(100)
	ckafkaRoutineMaintenanceTaskConfigTestPlannedTime = int64(3600)
	ckafkaRoutineMaintenanceTaskConfigTestStatus      = int64(0)
)

func ckafkaRoutineMaintenanceTaskConfigStr(v string) *string { return &v }

func ckafkaRoutineMaintenanceTaskConfigInt64(v int64) *int64 { return &v }

// ckafkaRoutineMaintenanceTaskConfigTimeoutsAttrTypes mirrors the attribute
// types of the timeouts block declared by the resource schema.
func ckafkaRoutineMaintenanceTaskConfigTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

// ckafkaRoutineMaintenanceTaskConfigTestTimeouts builds the short user timeout
// used by every case that may reach a wait path.
func ckafkaRoutineMaintenanceTaskConfigTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		ckafkaRoutineMaintenanceTaskConfigTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("5s"),
		},
	)}
}

// ckafkaRoutineMaintenanceTaskConfigTestModel builds the terraform model used
// for plan/state; every unset attribute carries an explicit typed null value.
func ckafkaRoutineMaintenanceTaskConfigTestModel() svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel {
	return svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel{
		Id:                 types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestInstanceId),
		Timeouts:           ckafkaRoutineMaintenanceTaskConfigTestTimeouts(),
		InstanceId:         types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestInstanceId),
		MaintenanceType:    types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestType),
		MaintenanceSubtype: types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestSubtype),
		TopicName:          types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestTopicName),
		ConfigureThreshold: types.Int64Value(ckafkaRoutineMaintenanceTaskConfigTestThreshold),
		ConfigureStepSize:  types.Int64Value(ckafkaRoutineMaintenanceTaskConfigTestStepSize),
		ConfigureLimit:     types.Int64Value(ckafkaRoutineMaintenanceTaskConfigTestLimit),
		PlannedTime:        types.Int64Value(ckafkaRoutineMaintenanceTaskConfigTestPlannedTime),
		ExtraConfig:        types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestExtraConfig),
		Status:             types.Int64Value(ckafkaRoutineMaintenanceTaskConfigTestStatus),
		Week:               types.StringValue(ckafkaRoutineMaintenanceTaskConfigTestWeek),
	}
}

// ckafkaRoutineMaintenanceTaskConfigTestCreatePlan is the plan of a real
// CREATE: the Computed `id` attribute is UNKNOWN there, so the apply path must
// resolve it from the locator input.
func ckafkaRoutineMaintenanceTaskConfigTestCreatePlan() svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel {
	m := ckafkaRoutineMaintenanceTaskConfigTestModel()
	m.Id = types.StringUnknown()

	return m
}

// ckafkaRoutineMaintenanceTaskConfigTestContext wires the resource to a
// configured client.
type ckafkaRoutineMaintenanceTaskConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCkafkaRoutineMaintenanceTaskConfigTestContext(t *testing.T) *ckafkaRoutineMaintenanceTaskConfigTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svckafka.NewCkafkaRoutineMaintenanceTaskConfigResource()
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

	return &ckafkaRoutineMaintenanceTaskConfigTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *ckafkaRoutineMaintenanceTaskConfigTestContext) plan(t *testing.T, m svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *ckafkaRoutineMaintenanceTaskConfigTestContext) state(t *testing.T, m svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchCkafkaRoutineMaintenanceTaskConfigSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *ckafkav20190819.Client {
	ckafkaClient := &ckafkav20190819.Client{}
	patches.ApplyMethodReturn(client, "UseCkafkaV20190819Client", ckafkaClient)

	return ckafkaClient
}

// stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances stubs DescribeInstances
// with an answer carrying the parent instance when found is true, and an empty
// list otherwise (which the resource treats as not-found).
func stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches *gomonkey.Patches, ckafkaClient *ckafkav20190819.Client, found bool) {
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstances", func(req *ckafkav20190819.DescribeInstancesRequest) (*ckafkav20190819.DescribeInstancesResponse, error) {
		instanceList := make([]*ckafkav20190819.Instance, 0)
		if found {
			instanceList = append(instanceList, &ckafkav20190819.Instance{
				InstanceId:   ckafkaRoutineMaintenanceTaskConfigStr(ckafkaRoutineMaintenanceTaskConfigTestInstanceId),
				InstanceName: ckafkaRoutineMaintenanceTaskConfigStr("tf-example-instance"),
			})
		}

		return &ckafkav20190819.DescribeInstancesResponse{Response: &ckafkav20190819.DescribeInstancesResponseParams{
			Result: &ckafkav20190819.InstanceResponse{
				InstanceList: instanceList,
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubCkafkaRoutineMaintenanceTaskConfigFlowStatus stubs the async task query
// API with a fixed status; the terminal state is returned on the FIRST call so
// wait cases finish immediately.
func stubCkafkaRoutineMaintenanceTaskConfigFlowStatus(patches *gomonkey.Patches, ckafkaClient *ckafkav20190819.Client, status int64) {
	patches.ApplyMethodFunc(ckafkaClient, "DescribeTaskStatus", func(req *ckafkav20190819.DescribeTaskStatusRequest) (*ckafkav20190819.DescribeTaskStatusResponse, error) {
		return &ckafkav20190819.DescribeTaskStatusResponse{Response: &ckafkav20190819.DescribeTaskStatusResponseParams{
			Result: &ckafkav20190819.TaskStatusResponse{
				Status: ckafkaRoutineMaintenanceTaskConfigInt64(status),
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
}

// TestCkafkaRoutineMaintenanceTaskConfigMetadata verifies the registered type
// name.
func TestCkafkaRoutineMaintenanceTaskConfigMetadata(t *testing.T) {
	res := svckafka.NewCkafkaRoutineMaintenanceTaskConfigResource()

	var metadataResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)

	if metadataResp.TypeName != "tencentcloud_ckafka_routine_maintenance_task_config" {
		t.Errorf("type name = %q, want %q", metadataResp.TypeName, "tencentcloud_ckafka_routine_maintenance_task_config")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigCreateSuccess verifies Create takes
// the state id from the locator input, sends every planned attribute, waits
// for the flow and records the state.
func TestCkafkaRoutineMaintenanceTaskConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)

	var captured *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest
	patches.ApplyMethodFunc(ckafkaClient, "ModifyRoutineMaintenanceTask", func(req *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest) (*ckafkav20190819.ModifyRoutineMaintenanceTaskResponse, error) {
		captured = req

		return &ckafkav20190819.ModifyRoutineMaintenanceTaskResponse{Response: &ckafkav20190819.ModifyRoutineMaintenanceTaskResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				Data: &ckafkav20190819.OperateResponseData{
					FlowId: ckafkaRoutineMaintenanceTaskConfigInt64(ckafkaRoutineMaintenanceTaskConfigTestFlowId),
				},
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaRoutineMaintenanceTaskConfigFlowStatus(patches, ckafkaClient, svckafka.CkafkaRoutineMaintenanceTaskStatusSuccess)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, true)

	model := ckafkaRoutineMaintenanceTaskConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRoutineMaintenanceTask request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("request instance_id = %v, want %q: the locator must be sent", captured.InstanceId, ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if captured.MaintenanceType == nil || *captured.MaintenanceType != ckafkaRoutineMaintenanceTaskConfigTestType {
		t.Errorf("request maintenance_type = %v, want %q", captured.MaintenanceType, ckafkaRoutineMaintenanceTaskConfigTestType)
	}
	if captured.MaintenanceSubtype == nil || *captured.MaintenanceSubtype != ckafkaRoutineMaintenanceTaskConfigTestSubtype {
		t.Errorf("request maintenance_subtype = %v, want %q", captured.MaintenanceSubtype, ckafkaRoutineMaintenanceTaskConfigTestSubtype)
	}
	if captured.TopicName == nil || *captured.TopicName != ckafkaRoutineMaintenanceTaskConfigTestTopicName {
		t.Errorf("request topic_name = %v, want %q", captured.TopicName, ckafkaRoutineMaintenanceTaskConfigTestTopicName)
	}
	if captured.ConfigureThreshold == nil || *captured.ConfigureThreshold != ckafkaRoutineMaintenanceTaskConfigTestThreshold {
		t.Errorf("request configure_threshold = %v, want %d", captured.ConfigureThreshold, ckafkaRoutineMaintenanceTaskConfigTestThreshold)
	}
	if captured.ConfigureStepSize == nil || *captured.ConfigureStepSize != ckafkaRoutineMaintenanceTaskConfigTestStepSize {
		t.Errorf("request configure_step_size = %v, want %d", captured.ConfigureStepSize, ckafkaRoutineMaintenanceTaskConfigTestStepSize)
	}
	if captured.ConfigureLimit == nil || *captured.ConfigureLimit != ckafkaRoutineMaintenanceTaskConfigTestLimit {
		t.Errorf("request configure_limit = %v, want %d", captured.ConfigureLimit, ckafkaRoutineMaintenanceTaskConfigTestLimit)
	}
	if captured.PlannedTime == nil || *captured.PlannedTime != ckafkaRoutineMaintenanceTaskConfigTestPlannedTime {
		t.Errorf("request planned_time = %v, want %d", captured.PlannedTime, ckafkaRoutineMaintenanceTaskConfigTestPlannedTime)
	}
	if captured.ExtraConfig == nil || *captured.ExtraConfig != ckafkaRoutineMaintenanceTaskConfigTestExtraConfig {
		t.Errorf("request extra_config = %v, want %q", captured.ExtraConfig, ckafkaRoutineMaintenanceTaskConfigTestExtraConfig)
	}
	if captured.Status == nil || *captured.Status != ckafkaRoutineMaintenanceTaskConfigTestStatus {
		t.Errorf("request status = %v, want %d", captured.Status, ckafkaRoutineMaintenanceTaskConfigTestStatus)
	}
	if captured.Week == nil || *captured.Week != ckafkaRoutineMaintenanceTaskConfigTestWeek {
		t.Errorf("request week = %v, want %q", captured.Week, ckafkaRoutineMaintenanceTaskConfigTestWeek)
	}

	var got svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if got.InstanceId.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if got.MaintenanceType.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestType {
		t.Errorf("maintenance_type = %q, want %q", got.MaintenanceType.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestType)
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigCreateApiError verifies a write
// failure surfaces as an error diagnostic.
func TestCkafkaRoutineMaintenanceTaskConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, true)
	patches.ApplyMethodFunc(ckafkaClient, "ModifyRoutineMaintenanceTask", func(req *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest) (*ckafkav20190819.ModifyRoutineMaintenanceTaskResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := ckafkaRoutineMaintenanceTaskConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigCreateWaitFailed verifies a flow that
// reaches its failure terminal state fails the apply immediately.
func TestCkafkaRoutineMaintenanceTaskConfigCreateWaitFailed(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(ckafkaClient, "ModifyRoutineMaintenanceTask", func(req *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest) (*ckafkav20190819.ModifyRoutineMaintenanceTaskResponse, error) {
		return &ckafkav20190819.ModifyRoutineMaintenanceTaskResponse{Response: &ckafkav20190819.ModifyRoutineMaintenanceTaskResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				Data: &ckafkav20190819.OperateResponseData{
					FlowId: ckafkaRoutineMaintenanceTaskConfigInt64(ckafkaRoutineMaintenanceTaskConfigTestFlowId),
				},
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaRoutineMaintenanceTaskConfigFlowStatus(patches, ckafkaClient, svckafka.CkafkaRoutineMaintenanceTaskStatusFailed)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, true)

	model := ckafkaRoutineMaintenanceTaskConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the async flow reports failure")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigCreateInstanceNotFound verifies the
// pre-create instance confirmation fails loudly.
func TestCkafkaRoutineMaintenanceTaskConfigCreateInstanceNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, false)

	model := ckafkaRoutineMaintenanceTaskConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the parent instance does not exist")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigReadSuccess verifies Read addresses the
// instance by the state id and keeps the configuration state.
func TestCkafkaRoutineMaintenanceTaskConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstances", func(req *ckafkav20190819.DescribeInstancesRequest) (*ckafkav20190819.DescribeInstancesResponse, error) {
		if req.InstanceId != nil {
			gotInstanceId = *req.InstanceId
		}

		return &ckafkav20190819.DescribeInstancesResponse{Response: &ckafkav20190819.DescribeInstancesResponseParams{
			Result: &ckafkav20190819.InstanceResponse{
				InstanceList: []*ckafkav20190819.Instance{
					{
						InstanceId: ckafkaRoutineMaintenanceTaskConfigStr(ckafkaRoutineMaintenanceTaskConfigTestInstanceId),
					},
				},
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("DescribeInstances called with %q, want %q", gotInstanceId, ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("state should be kept when the instance exists")
	}

	var got svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.InstanceId.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if got.MaintenanceType.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestType {
		t.Errorf("maintenance_type = %q, want %q", got.MaintenanceType.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestType)
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigReadNotFound verifies that an empty
// DescribeInstances answer drops the resource from state.
func TestCkafkaRoutineMaintenanceTaskConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, false)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the parent instance is confirmed gone")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigReadApiError verifies a describe
// failure surfaces as an error diagnostic and keeps the state.
func TestCkafkaRoutineMaintenanceTaskConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstances", func(req *ckafkav20190819.DescribeInstancesRequest) (*ckafkav20190819.DescribeInstancesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigUpdateSuccess verifies Update shares
// the write path and keeps the id of the existing state.
func TestCkafkaRoutineMaintenanceTaskConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)

	var captured *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest
	patches.ApplyMethodFunc(ckafkaClient, "ModifyRoutineMaintenanceTask", func(req *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest) (*ckafkav20190819.ModifyRoutineMaintenanceTaskResponse, error) {
		captured = req

		return &ckafkav20190819.ModifyRoutineMaintenanceTaskResponse{Response: &ckafkav20190819.ModifyRoutineMaintenanceTaskResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				Data: &ckafkav20190819.OperateResponseData{
					FlowId: ckafkaRoutineMaintenanceTaskConfigInt64(ckafkaRoutineMaintenanceTaskConfigTestFlowId),
				},
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaRoutineMaintenanceTaskConfigFlowStatus(patches, ckafkaClient, svckafka.CkafkaRoutineMaintenanceTaskStatusSuccess)
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, true)

	planned := ckafkaRoutineMaintenanceTaskConfigTestModel()
	planned.MaintenanceType = types.StringValue("ANALYSIS")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRoutineMaintenanceTask request is nil")
	}
	if captured.MaintenanceType == nil || *captured.MaintenanceType != "ANALYSIS" {
		t.Errorf("request maintenance_type = %v, want %q", captured.MaintenanceType, "ANALYSIS")
	}

	var got svckafka.CkafkaRoutineMaintenanceTaskConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != ckafkaRoutineMaintenanceTaskConfigTestInstanceId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), ckafkaRoutineMaintenanceTaskConfigTestInstanceId)
	}
	if got.MaintenanceType.ValueString() != "ANALYSIS" {
		t.Errorf("maintenance_type = %q, want the planned value %q", got.MaintenanceType.ValueString(), "ANALYSIS")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigUpdateTimeoutsOnly verifies that a plan
// differing from the state in the timeouts block alone does NOT call the write
// API, while the parent instance is still read back.
func TestCkafkaRoutineMaintenanceTaskConfigUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)
	ckafkaClient := patchCkafkaRoutineMaintenanceTaskConfigSdkClient(patches, ctx.client)

	writeCalled := false
	patches.ApplyMethodFunc(ckafkaClient, "ModifyRoutineMaintenanceTask", func(req *ckafkav20190819.ModifyRoutineMaintenanceTaskRequest) (*ckafkav20190819.ModifyRoutineMaintenanceTaskResponse, error) {
		writeCalled = true

		return &ckafkav20190819.ModifyRoutineMaintenanceTaskResponse{Response: &ckafkav20190819.ModifyRoutineMaintenanceTaskResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				Data: &ckafkav20190819.OperateResponseData{
					FlowId: ckafkaRoutineMaintenanceTaskConfigInt64(ckafkaRoutineMaintenanceTaskConfigTestFlowId),
				},
			},
			RequestId: ckafkaRoutineMaintenanceTaskConfigStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaRoutineMaintenanceTaskConfigDescribeInstances(patches, ckafkaClient, true)

	planned := ckafkaRoutineMaintenanceTaskConfigTestModel()
	planned.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		ckafkaRoutineMaintenanceTaskConfigTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("30s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if writeCalled {
		t.Error("ModifyRoutineMaintenanceTask should not be called when only the timeouts block changed")
	}
}

// TestCkafkaRoutineMaintenanceTaskConfigDeleteIsNoop verifies Delete calls no
// API: the configuration lives and dies with its parent instance.
func TestCkafkaRoutineMaintenanceTaskConfigDeleteIsNoop(t *testing.T) {
	ctx := newCkafkaRoutineMaintenanceTaskConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, ckafkaRoutineMaintenanceTaskConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
