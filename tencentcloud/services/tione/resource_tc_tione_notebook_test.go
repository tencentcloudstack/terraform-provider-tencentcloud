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

	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneNotebookTestId            = "nb-123456789"
	tioneNotebookTestName          = "tf-example-notebook"
	tioneNotebookTestRenamedName   = "tf-example-notebook-renamed"
	tioneNotebookTestChargeType    = "POSTPAID_BY_HOUR"
	tioneNotebookTestInstanceType  = "TI.S.LARGE.POST"
	tioneNotebookTestTagKey        = "createdBy"
	tioneNotebookTestTagValue      = "terraform"
	tioneNotebookTestDriftedTagVal = "drifted"
	tioneNotebookTestStatusRunning = "Running"
)

func tioneNotebookStr(v string) *string { return &v }

func tioneNotebookBool(v bool) *bool { return &v }

// tioneNotebookTestDetail builds the DescribeNotebook response item.
func tioneNotebookTestDetail(status string) *tionev20211111.NotebookDetail {
	return &tionev20211111.NotebookDetail{
		Id:         tioneNotebookStr(tioneNotebookTestId),
		Name:       tioneNotebookStr(tioneNotebookTestName),
		ChargeType: tioneNotebookStr(tioneNotebookTestChargeType),
		ResourceConf: &tionev20211111.ResourceConf{
			InstanceType: tioneNotebookStr(tioneNotebookTestInstanceType),
		},
		LogEnable:            tioneNotebookBool(false),
		RootAccess:           tioneNotebookBool(true),
		AutoStopping:         tioneNotebookBool(true),
		DirectInternetAccess: tioneNotebookBool(false),
		VolumeSizeInGB:       func() *uint64 { v := uint64(20); return &v }(),
		VolumeSourceType:     tioneNotebookStr("FREE"),
		Tags: []*tionev20211111.Tag{
			{TagKey: tioneNotebookStr(tioneNotebookTestTagKey), TagValue: tioneNotebookStr(tioneNotebookTestTagValue)},
		},
		Status: tioneNotebookStr(status),
	}
}

// tioneNotebookTestResourceConf builds the ResourceConf object value.
func tioneNotebookTestResourceConf() types.Object {
	return types.ObjectValueMust(svtione.TioneNotebookResourceConfAttrTypes, map[string]attr.Value{
		"cpu":              types.Int64Null(),
		"memory":           types.Int64Null(),
		"gpu":              types.Int64Null(),
		"gpu_type":         types.StringNull(),
		"instance_type":    types.StringValue(tioneNotebookTestInstanceType),
		"spec_template_id": types.StringNull(),
	})
}

// tioneNotebookTestImageInfo builds the ImageInfo object value.
func tioneNotebookTestImageInfo() types.Object {
	return types.ObjectValueMust(svtione.TioneNotebookImageInfoAttrTypes, map[string]attr.Value{
		"image_type":             types.StringValue("PreSet"),
		"image_url":              types.StringValue("ti-registry.example.com/tione/tione-notebook:latest"),
		"registry_region":        types.StringNull(),
		"registry_id":            types.StringNull(),
		"allow_save_all_content": types.BoolNull(),
		"image_name":             types.StringNull(),
		"support_data_pipeline":  types.BoolNull(),
		"image_secret":           types.ObjectNull(svtione.TioneNotebookImageSecretAttrTypes),
		"image_id":               types.StringNull(),
	})
}

// tioneNotebookTestTags builds the tags list value.
func tioneNotebookTestTags() types.List {
	tagType := types.ObjectType{AttrTypes: svtione.TioneNotebookTagAttrTypes}
	return types.ListValueMust(tagType, []attr.Value{
		types.ObjectValueMust(svtione.TioneNotebookTagAttrTypes, map[string]attr.Value{
			"tag_key":   types.StringValue(tioneNotebookTestTagKey),
			"tag_value": types.StringValue(tioneNotebookTestTagValue),
		}),
	})
}

// TioneNotebookTimeoutsAttrTypes mirrors the attribute types of the timeouts
// block declared by the resource schema.
func TioneNotebookTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

func tioneNotebookTimeouts(create, update, delete string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		TioneNotebookTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(create),
			"update": types.StringValue(update),
			"delete": types.StringValue(delete),
		},
	)}
}

// TioneNotebookTestModel builds the terraform model used for plan/state; every
// attribute carries an explicit typed value (typed null when unset).
func tioneNotebookTestModel() svtione.TioneNotebookResourceModel {
	tagType := types.ObjectType{AttrTypes: svtione.TioneNotebookTagAttrTypes}
	dataConfigType := types.ObjectType{AttrTypes: svtione.TioneNotebookDataConfigAttrTypes}
	envType := types.ObjectType{AttrTypes: svtione.TioneNotebookEnvVarAttrTypes}

	return svtione.TioneNotebookResourceModel{
		Id:                      types.StringValue(tioneNotebookTestId),
		Timeouts:                tioneNotebookTimeouts("5s", "5s", "5s"),
		Name:                    types.StringValue(tioneNotebookTestName),
		ChargeType:              types.StringValue(tioneNotebookTestChargeType),
		ResourceConf:            tioneNotebookTestResourceConf(),
		LogEnable:               types.BoolValue(false),
		RootAccess:              types.BoolValue(true),
		AutoStopping:            types.BoolValue(true),
		DirectInternetAccess:    types.BoolValue(false),
		TiProjectId:             types.StringNull(),
		ResourceGroupId:         types.StringNull(),
		VpcId:                   types.StringNull(),
		SubnetId:                types.StringNull(),
		VolumeSourceType:        types.StringValue("FREE"),
		VolumeSizeInGB:          types.Int64Value(20),
		VolumeSourceCFS:         types.ObjectNull(svtione.TioneNotebookCFSConfigAttrTypes),
		LogConfig:               types.ObjectNull(svtione.TioneNotebookLogConfigAttrTypes),
		LifecycleScriptId:       types.StringNull(),
		DefaultCodeRepoId:       types.StringNull(),
		AdditionalCodeRepoIds:   types.ListNull(types.StringType),
		AutomaticStopTime:       types.Int64Null(),
		Tags:                    types.ListNull(tagType),
		DataConfigs:             types.ListNull(dataConfigType),
		ImageInfo:               tioneNotebookTestImageInfo(),
		ImageType:               types.StringNull(),
		SSHConfig:               types.ObjectNull(svtione.TioneNotebookSSHConfigAttrTypes),
		VolumeSourceGooseFS:     types.ObjectNull(svtione.TioneNotebookGooseFSAttrTypes),
		Envs:                    types.ListNull(envType),
		ExposePortConfig:        types.ObjectNull(svtione.TioneNotebookExposePortConfigAttrTypes),
		SystemDiskConfig:        types.ObjectNull(svtione.TioneNotebookSystemDiskConfigAttrTypes),
		Description:             types.StringNull(),
		IsaacSimConfig:          types.ObjectNull(svtione.TioneNotebookIsaacSimConfigAttrTypes),
		WorkerConfig:            types.ObjectNull(svtione.TioneNotebookWorkerConfigAttrTypes),
		ResourceSupplyAttribute: types.ObjectNull(svtione.TioneNotebookResourceSupplyAttributeAttrTypes),
		Queues:                  types.ListNull(types.StringType),
		DesiredState:            types.StringValue("START"),
		Status:                  types.StringNull(),
	}
}

// tioneNotebookTestUnknownComputed marks the attributes the framework plans as
// unknown on create / update.
func tioneNotebookTestUnknownComputed(m svtione.TioneNotebookResourceModel) svtione.TioneNotebookResourceModel {
	tagType := types.ObjectType{AttrTypes: svtione.TioneNotebookTagAttrTypes}
	dataConfigType := types.ObjectType{AttrTypes: svtione.TioneNotebookDataConfigAttrTypes}
	m.TiProjectId = types.StringUnknown()
	m.VolumeSizeInGB = types.Int64Unknown()
	m.VolumeSourceCFS = types.ObjectUnknown(svtione.TioneNotebookCFSConfigAttrTypes)
	m.Tags = types.ListUnknown(tagType)
	m.DataConfigs = types.ListUnknown(dataConfigType)
	m.Status = types.StringUnknown()
	return m
}

// tioneNotebookTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type tioneNotebookTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneNotebookTestContext(t *testing.T) *tioneNotebookTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneNotebookResource()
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

	return &tioneNotebookTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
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

// patchTioneNotebookSdkClient stubs the versioned client accessor.
func patchTioneNotebookSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneNotebookDescribe stubs DescribeNotebook with the given statuses, in
// call order (the last status repeats).
func stubTioneNotebookDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, statuses ...string) *int {
	calls := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		idx := calls
		if idx >= len(statuses) {
			idx = len(statuses) - 1
		}
		calls++
		status := statuses[idx]
		if status == "" {
			return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
				RequestId: tioneNotebookStr("fake-request-id"),
			}}, nil
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: tioneNotebookTestDetail(status),
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	return &calls
}

func TestTioneNotebookMetadata(t *testing.T) {
	ctx := newTioneNotebookTestContext(t)

	var metaResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_notebook" {
		t.Errorf("type name = %q, want tencentcloud_tione_notebook", metaResp.TypeName)
	}
}

// TestTioneNotebookCreateSuccess verifies that Create sends the request fields,
// waits for the notebook, applies desired_state = START and reads back.
func TestTioneNotebookCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var capturedCreate *tionev20211111.CreateNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		capturedCreate = req

		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	startCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		startCalls++

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// creation wait -> Stopped, start wait -> Running, read-back -> Running
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Stopped", "Running", "Running")

	model := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if capturedCreate == nil {
		t.Fatal("CreateNotebook request is nil")
	}
	if capturedCreate.Name == nil || *capturedCreate.Name != tioneNotebookTestName {
		t.Errorf("create request name = %v, want %q", capturedCreate.Name, tioneNotebookTestName)
	}
	if capturedCreate.ChargeType == nil || *capturedCreate.ChargeType != tioneNotebookTestChargeType {
		t.Errorf("create request charge_type = %v, want %q", capturedCreate.ChargeType, tioneNotebookTestChargeType)
	}
	if capturedCreate.ResourceConf == nil || capturedCreate.ResourceConf.InstanceType == nil || *capturedCreate.ResourceConf.InstanceType != tioneNotebookTestInstanceType {
		t.Errorf("create request resource_conf.instance_type = %v, want %q", capturedCreate.ResourceConf, tioneNotebookTestInstanceType)
	}
	if capturedCreate.VolumeSourceType == nil || *capturedCreate.VolumeSourceType != "FREE" {
		t.Errorf("create request volume_source_type = %v, want FREE", capturedCreate.VolumeSourceType)
	}
	// volume_size_in_gb was planned unknown (omitted Optional+Computed) -> not sent
	if capturedCreate.VolumeSizeInGB != nil {
		t.Errorf("create request volume_size_in_gb = %v, want nil (planned unknown)", capturedCreate.VolumeSizeInGB)
	}
	if capturedCreate.RootAccess == nil || !*capturedCreate.RootAccess {
		t.Errorf("create request root_access = %v, want true", capturedCreate.RootAccess)
	}
	// tags were planned unknown (omitted Optional+Computed) -> not sent
	if len(capturedCreate.Tags) != 0 {
		t.Errorf("create request tags = %v, want none (planned unknown)", capturedCreate.Tags)
	}

	if startCalls != 1 {
		t.Errorf("StartNotebook was called %d time(s), want exactly once for desired_state = START", startCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneNotebookTestId)
	}
	if got.Name.ValueString() != tioneNotebookTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tioneNotebookTestName)
	}
	if got.Status.ValueString() != tioneNotebookTestStatusRunning {
		t.Errorf("status = %q, want %q (read back)", got.Status.ValueString(), tioneNotebookTestStatusRunning)
	}
	if got.DesiredState.IsUnknown() {
		t.Error("desired_state must not be persisted as unknown")
	}
	// tags were planned unknown (omitted) -> the cloud value is adopted
	var tags []svtione.TioneNotebookTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != tioneNotebookTestTagKey {
		t.Errorf("tags = %v, want the cloud value (planned unknown)", tags)
	}
}

// TestTioneNotebookCreateDesiredStateStop verifies that desired_state = STOP
// issues no StartNotebook call.
func TestTioneNotebookCreateDesiredStateStop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	startCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		startCalls++

		return nil, fmt.Errorf("StartNotebook must not be called")
	})
	stopCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		stopCalls++

		return nil, fmt.Errorf("StopNotebook must not be called on create: the cloud creates the notebook stopped")
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Stopped")

	model := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	model.DesiredState = types.StringValue("STOP")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if startCalls != 0 || stopCalls != 0 {
		t.Errorf("start = %d, stop = %d, want 0/0 for desired_state = STOP on create", startCalls, stopCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DesiredState.ValueString() != "STOP" {
		t.Errorf("desired_state = %q, want STOP (kept verbatim)", got.DesiredState.ValueString())
	}
}

// TestTioneNotebookCreateEmptyId verifies that Create fails loudly when the API
// returns no notebook id.
func TestTioneNotebookCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty notebook id")
	}
}

// TestTioneNotebookCreateApiError verifies API failures surface as errors.
func TestTioneNotebookCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneNotebookCreateWaitTimeout verifies that a notebook which never
// settles ends the apply with an error once the short user timeout elapses.
func TestTioneNotebookCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// never settles
	stubTioneNotebookDescribe(patches, tioneClient, "Starting")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the notebook never settles")
	}
}

// TestTioneNotebookCreateWaitFailedStatus verifies that a terminal failure
// status stops the wait immediately with an error.
func TestTioneNotebookCreateWaitFailedStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "SubmitFailed")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the notebook reaches a terminal failure status")
	}
}

// TestTioneNotebookReadSuccess verifies Read refreshes the model from the cloud.
func TestTioneNotebookReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var gotId string
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		if req.Id != nil {
			gotId = *req.Id
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: tioneNotebookTestDetail(tioneNotebookTestStatusRunning),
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
		t.Errorf("DescribeNotebook called with %q, want %q", gotId, tioneNotebookTestId)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != tioneNotebookTestStatusRunning {
		t.Errorf("status = %q, want %q", got.Status.ValueString(), tioneNotebookTestStatusRunning)
	}
	if got.Name.ValueString() != tioneNotebookTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tioneNotebookTestName)
	}
	// desired_state is user-owned: Read must not touch it
	if got.DesiredState.ValueString() != "START" {
		t.Errorf("desired_state = %q, want START (kept from state)", got.DesiredState.ValueString())
	}
}

// TestTioneNotebookReadDetectsTagsDrift verifies a user-configurable collection
// is refreshed from the cloud.
func TestTioneNotebookReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		drifted := tioneNotebookTestDetail(tioneNotebookTestStatusRunning)
		drifted.Tags = []*tionev20211111.Tag{{TagKey: tioneNotebookStr(tioneNotebookTestTagKey), TagValue: tioneNotebookStr(tioneNotebookTestDriftedTagVal)}}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: drifted,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var tags []svtione.TioneNotebookTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagValue.ValueString() != tioneNotebookTestDriftedTagVal {
		t.Errorf("tags = %v, want the drifted cloud value %q", tags, tioneNotebookTestDriftedTagVal)
	}
}

// TestTioneNotebookReadNotFound verifies that a missing notebook drops the
// resource from state (confirmed not-found).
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

// TestTioneNotebookReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestTioneNotebookReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneNotebookDeleteSuccess verifies Delete sends the delete request with
// the tracked id and then waits until the notebook is gone.
func TestTioneNotebookDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		captured = req

		return &tionev20211111.DeleteNotebookResponse{Response: &tionev20211111.DeleteNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// the destroyed wait polls DescribeNotebook; an answer without detail is
	// the terminal state, reported on the first call
	stubTioneNotebookDescribe(patches, tioneClient, "")

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if captured == nil || captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Fatalf("delete request id = %v, want %q", captured, tioneNotebookTestId)
	}
}

// TestTioneNotebookDeleteWaitTimeout verifies the destroy wait ends with an
// error when the notebook still exists after the short user timeout.
func TestTioneNotebookDeleteWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		return &tionev20211111.DeleteNotebookResponse{Response: &tionev20211111.DeleteNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Stopping")

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when the notebook still exists after the timeout")
	}
}

// TestTioneNotebookDeleteApiError verifies a delete API failure surfaces as an
// error diagnostic.
func TestTioneNotebookDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestTioneNotebookUpdateDesiredStateStart verifies changing desired_state to
// START issues StartNotebook (and not StopNotebook / ModifyNotebook).
func TestTioneNotebookUpdateDesiredStateStart(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	startCalls, stopCalls, modifyCalls := 0, 0, 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		startCalls++
		if req.Id == nil || *req.Id != tioneNotebookTestId {
			t.Errorf("start request id = %v, want %q", req.Id, tioneNotebookTestId)
		}

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		stopCalls++

		return nil, fmt.Errorf("StopNotebook must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("ModifyNotebook must not be called for a desired_state-only change")
	})
	// start wait -> Running, read-back -> Running
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Running", "Running")

	state := tioneNotebookTestModel()
	state.DesiredState = types.StringValue("STOP")
	planned := tioneNotebookTestModel()
	planned.DesiredState = types.StringValue("START")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, planned), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if startCalls != 1 || stopCalls != 0 || modifyCalls != 0 {
		t.Errorf("start/stop/modify calls = %d/%d/%d, want 1/0/0", startCalls, stopCalls, modifyCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DesiredState.ValueString() != "START" {
		t.Errorf("desired_state = %q, want START (planned value kept verbatim)", got.DesiredState.ValueString())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneNotebookTestId)
	}
}

// TestTioneNotebookUpdateDesiredStateStop verifies changing desired_state to
// STOP issues StopNotebook (and not StartNotebook).
func TestTioneNotebookUpdateDesiredStateStop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	startCalls, stopCalls := 0, 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		startCalls++

		return nil, fmt.Errorf("StartNotebook must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		stopCalls++

		return &tionev20211111.StopNotebookResponse{Response: &tionev20211111.StopNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Running", "Stopped", "Stopped")

	// state: START (running), plan: STOP
	planned := tioneNotebookTestModel()
	planned.DesiredState = types.StringValue("STOP")
	state := tioneNotebookTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, planned), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if startCalls != 0 || stopCalls != 1 {
		t.Errorf("start/stop calls = %d/%d, want 0/1", startCalls, stopCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DesiredState.ValueString() != "STOP" {
		t.Errorf("desired_state = %q, want STOP (planned value kept verbatim)", got.DesiredState.ValueString())
	}
}

// TestTioneNotebookUpdateModifySuccess verifies an attribute change covered by
// ModifyNotebook sends the planned values, waits, and keeps known planned
// values verbatim while resolving unknown ones from the read-back.
func TestTioneNotebookUpdateModifySuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.ModifyNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		captured = req

		return &tionev20211111.ModifyNotebookResponse{Response: &tionev20211111.ModifyNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	startCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		startCalls++

		return nil, fmt.Errorf("StartNotebook must not be called when desired_state did not change")
	})
	// update wait -> Stopped, read-back reports a cloud-normalized name
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		item := tioneNotebookTestDetail("Stopped")
		item.Name = tioneNotebookStr("cloud-normalized-name")

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: item,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	state := tioneNotebookTestModel()
	planned := tioneNotebookTestModel()
	planned.Name = types.StringValue(tioneNotebookTestRenamedName)
	planned.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, planned), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyNotebook request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Errorf("modify request id = %v, want %q", captured.Id, tioneNotebookTestId)
	}
	if captured.Name == nil || *captured.Name != tioneNotebookTestRenamedName {
		t.Errorf("modify request name = %v, want the planned %q", captured.Name, tioneNotebookTestRenamedName)
	}
	if startCalls != 0 {
		t.Errorf("StartNotebook was called %d time(s), want 0 (desired_state unchanged)", startCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != tioneNotebookTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), tioneNotebookTestRenamedName)
	}
	if got.Status.ValueString() != "Stopped" {
		t.Errorf("status = %q, want the read-back value Stopped (planned unknown)", got.Status.ValueString())
	}
}

// TestTioneNotebookUpdateTagsCallsModifyNotebookTags verifies a tags-only
// change calls ModifyNotebookTags with the planned tags and nothing else.
func TestTioneNotebookUpdateTagsCallsModifyNotebookTags(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.ModifyNotebookTagsRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebookTags", func(req *tionev20211111.ModifyNotebookTagsRequest) (*tionev20211111.ModifyNotebookTagsResponse, error) {
		captured = req

		return &tionev20211111.ModifyNotebookTagsResponse{Response: &tionev20211111.ModifyNotebookTagsResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("ModifyNotebook must not be called for a tags-only change")
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Running")

	state := tioneNotebookTestModel()
	planned := tioneNotebookTestModel()
	planned.Tags = tioneNotebookTestTags()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, planned), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyNotebook was called %d time(s) for a tags-only change", modifyCalls)
	}
	if captured == nil || captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Fatalf("tags request = %v, want id %q", captured, tioneNotebookTestId)
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != tioneNotebookTestTagKey || captured.Tags[0].TagValue == nil || *captured.Tags[0].TagValue != tioneNotebookTestTagValue {
		t.Errorf("tags request = %v, want [%s=%s]", captured.Tags, tioneNotebookTestTagKey, tioneNotebookTestTagValue)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// the describe stub echoes the same single tag; the planned tags are kept verbatim
	var tags []svtione.TioneNotebookTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagValue.ValueString() != tioneNotebookTestTagValue {
		t.Errorf("tags = %v, want the planned value kept verbatim", tags)
	}
}

// TestTioneNotebookUpdateTimeoutsOnly verifies that a plan differing from the
// state in the `timeouts` block alone calls NO write API.
func TestTioneNotebookUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	writeCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("StartNotebook must not be called for a timeouts-only change")
	})
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("StopNotebook must not be called for a timeouts-only change")
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("ModifyNotebook must not be called for a timeouts-only change")
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebookTags", func(req *tionev20211111.ModifyNotebookTagsRequest) (*tionev20211111.ModifyNotebookTagsResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("ModifyNotebookTags must not be called for a timeouts-only change")
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Running")

	state := tioneNotebookTestModel()
	planned := tioneNotebookTestModel()
	planned.Timeouts = tioneNotebookTimeouts("5s", "7s", "5s")
	planned.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{Plan: ctx.plan(t, planned), State: ctx.state(t, state)}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if writeCalls != 0 {
		t.Errorf("write APIs were called %d time(s) for a timeouts-only change", writeCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != "Running" {
		t.Errorf("status = %q, want the read-back value Running (planned unknown)", got.Status.ValueString())
	}
}

// TestTioneNotebookCreateOmittedTiProjectIdIsKnown verifies that an omitted
// ti_project_id (Optional+Computed, planned unknown, never echoed by
// DescribeNotebook) resolves to null in state instead of staying unknown,
// which Terraform rejects as "invalid result object after apply".
func TestTioneNotebookCreateOmittedTiProjectIdIsKnown(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, "Stopped", "Stopped")

	model := tioneNotebookTestModel()
	model.DesiredState = types.StringValue("STOP")
	model.TiProjectId = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TiProjectId.IsUnknown() {
		t.Fatal("ti_project_id must not be persisted as unknown when the config omits it")
	}
	if !got.TiProjectId.IsNull() {
		t.Errorf("ti_project_id = %q, want null (never echoed by the cloud)", got.TiProjectId.ValueString())
	}
}

// TestTioneNotebookReadKeepsUnsetOptionalStringsNull verifies the cloud's ""
// echo for unset optional strings (vpc_id / subnet_id would otherwise force a
// replacement on every plan) stays null after a refresh.
func TestTioneNotebookReadKeepsUnsetOptionalStringsNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		item := tioneNotebookTestDetail("Running")
		item.VpcId = tioneNotebookStr("")
		item.SubnetId = tioneNotebookStr("")
		item.ImageType = tioneNotebookStr("CUSTOM")
		item.RootAccess = tioneNotebookBool(true)
		item.DirectInternetAccess = tioneNotebookBool(true)
		item.LogConfig = &tionev20211111.LogConfig{LogsetId: tioneNotebookStr(""), TopicId: tioneNotebookStr("")}
		item.DataConfigs = []*tionev20211111.DataConfig{{
			MappingPath:    tioneNotebookStr("/home/tione/notebook"),
			DataSourceType: tioneNotebookStr("CLOUD_PREMIUM"),
			CBSSource:      &tionev20211111.CBSConfig{VolumeSizeInGB: func() *int64 { v := int64(10); return &v }()},
		}}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: item,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	state := tioneNotebookTestModel()
	// the configuration sets root_access = true but direct_internet_access = false
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, state)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, state)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.VpcId.IsNull() || !got.SubnetId.IsNull() {
		t.Errorf("vpc_id/subnet_id = %q/%q, want null/null (cloud echoes an empty string)", got.VpcId.ValueString(), got.SubnetId.ValueString())
	}
	if !got.ImageType.IsNull() {
		t.Errorf("image_type = %q, want null (cloud derives CUSTOM when unset)", got.ImageType.ValueString())
	}
	if got.DirectInternetAccess.ValueBool() {
		t.Error("direct_internet_access must keep the configured false, not the cloud-forced true")
	}
	if !got.LogConfig.IsNull() {
		t.Error("log_config must stay null when the cloud echoes an all-empty object")
	}
	if !got.DataConfigs.IsNull() {
		t.Error("data_configs must stay null when the cloud only auto-filled the system disk entry")
	}
}

// TestTioneNotebookDeleteNotFoundDuringWaitIsSuccess verifies the destroy wait
// treats a ResourceNotFound answer from DescribeNotebook as the terminal
// "destroyed" state instead of failing the destroy.
func TestTioneNotebookDeleteNotFoundDuringWaitIsSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	deleteCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		deleteCalls++

		return &tionev20211111.DeleteNotebookResponse{Response: &tionev20211111.DeleteNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// status pre-check -> Stopped (nothing to stop); the destroy wait then
	// answers ResourceNotFound, the terminal state.
	describeCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		describeCalls++
		if describeCalls == 1 {
			return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
				NotebookDetail: tioneNotebookTestDetail("Stopped"),
				RequestId:      tioneNotebookStr("fake-request-id"),
			}}, nil
		}

		return nil, &sdkErrors.TencentCloudSDKError{Code: "ResourceNotFound", Message: "The instance does not exist"}
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete must succeed when the notebook is gone: %v", deleteResp.Diagnostics.Errors())
	}
	if deleteCalls != 1 {
		t.Errorf("DeleteNotebook was called %d time(s), want 1", deleteCalls)
	}
}

// TestTioneNotebookDeleteStopsRunningNotebookFirst verifies destroy stops a
// running notebook before deleting it (the cloud only deletes stopped ones).
func TestTioneNotebookDeleteStopsRunningNotebookFirst(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	stopCalls, deleteCalls := 0, 0
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		stopCalls++

		return &tionev20211111.StopNotebookResponse{Response: &tionev20211111.StopNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		deleteCalls++

		return &tionev20211111.DeleteNotebookResponse{Response: &tionev20211111.DeleteNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	// status pre-check -> Running; stop wait -> Stopped; destroy wait -> gone
	stubTioneNotebookDescribe(patches, tioneClient, "Running", "Stopped", "")

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if stopCalls != 1 || deleteCalls != 1 {
		t.Errorf("stop/delete calls = %d/%d, want 1/1", stopCalls, deleteCalls)
	}
}
