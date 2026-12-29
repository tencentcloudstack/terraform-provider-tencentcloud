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

	ckafkav20190819 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ckafka/v20190819"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svckafka "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ckafka"
)

const (
	ckafkaSystemMaintenanceTimeTestInstanceId = "ckafka-12345"
	ckafkaSystemMaintenanceTimeTestStartTime  = "2019-08-19 00:00:00"
	ckafkaSystemMaintenanceTimeTestDuration   = int64(10)
	ckafkaSystemMaintenanceTimeTestRawValue   = `{"duration":10,"startTime":"2019-08-19 00:00:00","week":["1","1","1","1","1","0","0"]}`
)

func ckafkaSystemMaintenanceTimeStr(v string) *string { return &v }

// ckafkaSystemMaintenanceTimeTestWeek builds the week int64 list the plan and
// the state carry.
func ckafkaSystemMaintenanceTimeTestWeek() types.List {
	return types.ListValueMust(types.Int64Type, []attr.Value{
		types.Int64Value(1),
		types.Int64Value(1),
		types.Int64Value(1),
		types.Int64Value(1),
		types.Int64Value(1),
		types.Int64Value(0),
		types.Int64Value(0),
	})
}

// ckafkaSystemMaintenanceTimeTestAttributes builds the instance attributes the
// cloud reports.
func ckafkaSystemMaintenanceTimeTestAttributes() *ckafkav20190819.InstanceAttributesResponse {
	return &ckafkav20190819.InstanceAttributesResponse{
		InstanceId:            ckafkaSystemMaintenanceTimeStr(ckafkaSystemMaintenanceTimeTestInstanceId),
		SystemMaintenanceTime: ckafkaSystemMaintenanceTimeStr(ckafkaSystemMaintenanceTimeTestRawValue),
	}
}

// ckafkaSystemMaintenanceTimeTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an EXPLICIT TYPED null value.
func ckafkaSystemMaintenanceTimeTestModel() svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel {
	return svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel{
		Id:         types.StringValue(ckafkaSystemMaintenanceTimeTestInstanceId),
		InstanceId: types.StringValue(ckafkaSystemMaintenanceTimeTestInstanceId),
		Duration:   types.Int64Value(ckafkaSystemMaintenanceTimeTestDuration),
		Week:       ckafkaSystemMaintenanceTimeTestWeek(),
		StartTime:  types.StringValue(ckafkaSystemMaintenanceTimeTestStartTime),
	}
}

// ckafkaSystemMaintenanceTimeTestCreatePlan is the plan of a real CREATE: the
// Computed `id` attribute is UNKNOWN there.
func ckafkaSystemMaintenanceTimeTestCreatePlan() svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel {
	m := ckafkaSystemMaintenanceTimeTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCkafkaSystemMaintenanceTimeSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCkafkaSystemMaintenanceTimeSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *ckafkav20190819.Client {
	ckafkaClient := &ckafkav20190819.Client{}
	patches.ApplyMethodReturn(client, "UseCkafkaV20190819Client", ckafkaClient)

	return ckafkaClient
}

// stubCkafkaSystemMaintenanceTimeDescribe stubs the instance attributes read
// API with the given attributes (nil = the cloud answers without a result,
// which the service layer turns into fwHelper.ErrNotFound).
func stubCkafkaSystemMaintenanceTimeDescribe(patches *gomonkey.Patches, ckafkaClient *ckafkav20190819.Client, attributes *ckafkav20190819.InstanceAttributesResponse) {
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstanceAttributes", func(request *ckafkav20190819.DescribeInstanceAttributesRequest) (*ckafkav20190819.DescribeInstanceAttributesResponse, error) {
		return &ckafkav20190819.DescribeInstanceAttributesResponse{Response: &ckafkav20190819.DescribeInstanceAttributesResponseParams{
			Result:    attributes,
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})
}

// ckafkaSystemMaintenanceTimeTestContext wires the resource to a configured
// client.
type ckafkaSystemMaintenanceTimeTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCkafkaSystemMaintenanceTimeTestContext(t *testing.T) *ckafkaSystemMaintenanceTimeTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svckafka.NewCkafkaSystemMaintenanceTimeConfigResource()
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

	return &ckafkaSystemMaintenanceTimeTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *ckafkaSystemMaintenanceTimeTestContext) plan(t *testing.T, m svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *ckafkaSystemMaintenanceTimeTestContext) state(t *testing.T, m svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCkafkaSystemMaintenanceTimeConfigSchema verifies the resource reports
// the expected type name and declares the instance locator plus the write
// request fields.
func TestCkafkaSystemMaintenanceTimeConfigSchema(t *testing.T) {
	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_ckafka_system_maintenance_time_config" {
		t.Fatalf("type name = %q, want tencentcloud_ckafka_system_maintenance_time_config", metadataResp.TypeName)
	}

	for _, name := range []string{"id", "instance_id", "duration", "week", "start_time"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("schema attribute %q is missing", name)
		}
	}
}

// TestCkafkaSystemMaintenanceTimeConfigCreateSuccess verifies Create takes
// the state id from the locator input, sends every write request field, and
// keeps the planned values in state.
func TestCkafkaSystemMaintenanceTimeConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)

	var captured *ckafkav20190819.CreateSystemMaintenanceTimeRequest
	patches.ApplyMethodFunc(ckafkaClient, "CreateSystemMaintenanceTime", func(request *ckafkav20190819.CreateSystemMaintenanceTimeRequest) (*ckafkav20190819.CreateSystemMaintenanceTimeResponse, error) {
		captured = request

		return &ckafkav20190819.CreateSystemMaintenanceTimeResponse{Response: &ckafkav20190819.CreateSystemMaintenanceTimeResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				ReturnCode:    ckafkaSystemMaintenanceTimeStr("0"),
				ReturnMessage: ckafkaSystemMaintenanceTimeStr("success"),
			},
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, ckafkaSystemMaintenanceTimeTestAttributes())

	model := ckafkaSystemMaintenanceTimeTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Fatalf("Create should not warn when overwriting an existing configuration, got: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("CreateSystemMaintenanceTime request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("request instance_id = %v, want %q: the locator must be sent", captured.InstanceId, ckafkaSystemMaintenanceTimeTestInstanceId)
	}
	if captured.Duration == nil || *captured.Duration != ckafkaSystemMaintenanceTimeTestDuration {
		t.Errorf("request duration = %v, want %d", captured.Duration, ckafkaSystemMaintenanceTimeTestDuration)
	}
	if len(captured.Week) != 7 {
		t.Errorf("request week has %d elements, want 7", len(captured.Week))
	}
	if captured.StartTime == nil || *captured.StartTime != ckafkaSystemMaintenanceTimeTestStartTime {
		t.Errorf("request start_time = %v, want %q", captured.StartTime, ckafkaSystemMaintenanceTimeTestStartTime)
	}

	var got svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), ckafkaSystemMaintenanceTimeTestInstanceId)
	}
	if got.Duration.ValueInt64() != ckafkaSystemMaintenanceTimeTestDuration {
		t.Errorf("duration = %d, want %d", got.Duration.ValueInt64(), ckafkaSystemMaintenanceTimeTestDuration)
	}
	if got.StartTime.ValueString() != ckafkaSystemMaintenanceTimeTestStartTime {
		t.Errorf("start_time = %q, want %q", got.StartTime.ValueString(), ckafkaSystemMaintenanceTimeTestStartTime)
	}
}

// TestCkafkaSystemMaintenanceTimeConfigCreateReturnCodeError verifies a
// non-zero ReturnCode in the write response surfaces as an error diagnostic
// instead of being silently treated as success.
func TestCkafkaSystemMaintenanceTimeConfigCreateReturnCodeError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(ckafkaClient, "CreateSystemMaintenanceTime", func(request *ckafkav20190819.CreateSystemMaintenanceTimeRequest) (*ckafkav20190819.CreateSystemMaintenanceTimeResponse, error) {
		return &ckafkav20190819.CreateSystemMaintenanceTimeResponse{Response: &ckafkav20190819.CreateSystemMaintenanceTimeResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				ReturnCode:    ckafkaSystemMaintenanceTimeStr("1"),
				ReturnMessage: ckafkaSystemMaintenanceTimeStr("create failed"),
			},
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})

	model := ckafkaSystemMaintenanceTimeTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the write API returns a non-zero ReturnCode")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCkafkaSystemMaintenanceTimeConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, ckafkaSystemMaintenanceTimeTestAttributes())
	patches.ApplyMethodFunc(ckafkaClient, "CreateSystemMaintenanceTime", func(request *ckafkav20190819.CreateSystemMaintenanceTimeRequest) (*ckafkav20190819.CreateSystemMaintenanceTimeResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := ckafkaSystemMaintenanceTimeTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigReadSuccess verifies Read addresses the
// instance by the state id and keeps the recorded configuration.
func TestCkafkaSystemMaintenanceTimeConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstanceAttributes", func(request *ckafkav20190819.DescribeInstanceAttributesRequest) (*ckafkav20190819.DescribeInstanceAttributesResponse, error) {
		if request.InstanceId != nil {
			gotInstanceId = *request.InstanceId
		}

		return &ckafkav20190819.DescribeInstanceAttributesResponse{Response: &ckafkav20190819.DescribeInstanceAttributesResponseParams{
			Result:    ckafkaSystemMaintenanceTimeTestAttributes(),
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("DescribeInstanceAttributes called with %q, want %q", gotInstanceId, ckafkaSystemMaintenanceTimeTestInstanceId)
	}

	var got svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.InstanceId.ValueString() != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), ckafkaSystemMaintenanceTimeTestInstanceId)
	}
	if got.Duration.ValueInt64() != ckafkaSystemMaintenanceTimeTestDuration {
		t.Errorf("duration = %d, want %d", got.Duration.ValueInt64(), ckafkaSystemMaintenanceTimeTestDuration)
	}
}

// TestCkafkaSystemMaintenanceTimeConfigReadParsesSystemMaintenanceTime
// verifies Read parses the SystemMaintenanceTime JSON string returned by
// DescribeInstanceAttributes into duration, week and start_time.
func TestCkafkaSystemMaintenanceTimeConfigReadParsesSystemMaintenanceTime(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	attributes := &ckafkav20190819.InstanceAttributesResponse{
		InstanceId:            ckafkaSystemMaintenanceTimeStr(ckafkaSystemMaintenanceTimeTestInstanceId),
		SystemMaintenanceTime: ckafkaSystemMaintenanceTimeStr(`{"duration":1,"startTime":"2026-12-22 23:30:00","week":["1","1","1","1","1","1","1"]}`),
	}
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, attributes)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Duration.ValueInt64() != 1 {
		t.Errorf("duration = %d, want 1", got.Duration.ValueInt64())
	}
	if got.StartTime.ValueString() != "2026-12-22 23:30:00" {
		t.Errorf("start_time = %q, want %q", got.StartTime.ValueString(), "2026-12-22 23:30:00")
	}

	gotWeek := make([]int64, 0)
	if diags := got.Week.ElementsAs(context.Background(), &gotWeek, false); diags.HasError() {
		t.Fatalf("failed to read week: %v", diags.Errors())
	}
	wantWeek := []int64{1, 1, 1, 1, 1, 1, 1}
	if len(gotWeek) != len(wantWeek) {
		t.Fatalf("week = %v, want %v", gotWeek, wantWeek)
	}
	for i := range wantWeek {
		if gotWeek[i] != wantWeek[i] {
			t.Errorf("week[%d] = %d, want %d", i, gotWeek[i], wantWeek[i])
		}
	}
}

// TestCkafkaSystemMaintenanceTimeConfigReadMalformedSystemMaintenanceTime
// verifies an unparsable SystemMaintenanceTime value surfaces as an error.
func TestCkafkaSystemMaintenanceTimeConfigReadMalformedSystemMaintenanceTime(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	attributes := &ckafkav20190819.InstanceAttributesResponse{
		InstanceId:            ckafkaSystemMaintenanceTimeStr(ckafkaSystemMaintenanceTimeTestInstanceId),
		SystemMaintenanceTime: ckafkaSystemMaintenanceTimeStr("not-json"),
	}
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, attributes)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail when SystemMaintenanceTime cannot be parsed")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigReadNotFound verifies that a describe
// answer without a result object (fwHelper.ErrNotFound) drops the resource
// from state.
func TestCkafkaSystemMaintenanceTimeConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the instance is confirmed gone")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigReadApiError verifies a describe
// failure surfaces as an error diagnostic and keeps the state.
func TestCkafkaSystemMaintenanceTimeConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(ckafkaClient, "DescribeInstanceAttributes", func(request *ckafkav20190819.DescribeInstanceAttributesRequest) (*ckafkav20190819.DescribeInstanceAttributesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigUpdateSuccess verifies Update shares
// the write path and keeps the id of the existing state.
func TestCkafkaSystemMaintenanceTimeConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)

	var captured *ckafkav20190819.CreateSystemMaintenanceTimeRequest
	patches.ApplyMethodFunc(ckafkaClient, "CreateSystemMaintenanceTime", func(request *ckafkav20190819.CreateSystemMaintenanceTimeRequest) (*ckafkav20190819.CreateSystemMaintenanceTimeResponse, error) {
		captured = request

		return &ckafkav20190819.CreateSystemMaintenanceTimeResponse{Response: &ckafkav20190819.CreateSystemMaintenanceTimeResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				ReturnCode:    ckafkaSystemMaintenanceTimeStr("0"),
				ReturnMessage: ckafkaSystemMaintenanceTimeStr("success"),
			},
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, ckafkaSystemMaintenanceTimeTestAttributes())

	planned := ckafkaSystemMaintenanceTimeTestModel()
	planned.Duration = types.Int64Value(12)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateSystemMaintenanceTime request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("request instance_id = %v, want %q", captured.InstanceId, ckafkaSystemMaintenanceTimeTestInstanceId)
	}

	var got svckafka.CkafkaSystemMaintenanceTimeConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != ckafkaSystemMaintenanceTimeTestInstanceId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), ckafkaSystemMaintenanceTimeTestInstanceId)
	}
}

// TestCkafkaSystemMaintenanceTimeConfigUpdateAlwaysWrites verifies Update
// calls the write API unconditionally so the cloud configuration is
// overwritten even when plan and state look identical.
func TestCkafkaSystemMaintenanceTimeConfigUpdateAlwaysWrites(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)
	ckafkaClient := patchCkafkaSystemMaintenanceTimeSdkClient(patches, ctx.client)

	var captured *ckafkav20190819.CreateSystemMaintenanceTimeRequest
	patches.ApplyMethodFunc(ckafkaClient, "CreateSystemMaintenanceTime", func(request *ckafkav20190819.CreateSystemMaintenanceTimeRequest) (*ckafkav20190819.CreateSystemMaintenanceTimeResponse, error) {
		captured = request

		return &ckafkav20190819.CreateSystemMaintenanceTimeResponse{Response: &ckafkav20190819.CreateSystemMaintenanceTimeResponseParams{
			Result: &ckafkav20190819.JgwOperateResponse{
				ReturnCode:    ckafkaSystemMaintenanceTimeStr("0"),
				ReturnMessage: ckafkaSystemMaintenanceTimeStr("success"),
			},
			RequestId: ckafkaSystemMaintenanceTimeStr("fake-request-id"),
		}}, nil
	})
	stubCkafkaSystemMaintenanceTimeDescribe(patches, ckafkaClient, ckafkaSystemMaintenanceTimeTestAttributes())

	model := ckafkaSystemMaintenanceTimeTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, model)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, model),
			State: ctx.state(t, model),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if captured == nil {
		t.Fatal("Update should call CreateSystemMaintenanceTime unconditionally")
	}
}

// TestCkafkaSystemMaintenanceTimeConfigDeleteIsNoop verifies Delete calls no
// API: the configuration lives and dies with its parent instance.
func TestCkafkaSystemMaintenanceTimeConfigDeleteIsNoop(t *testing.T) {
	ctx := newCkafkaSystemMaintenanceTimeTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, ckafkaSystemMaintenanceTimeTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
