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
	tioneModelServiceTestId          = "msvc-12345"
	tioneModelServiceTestTiProjectId = "proj-12345"
	tioneModelServiceTestGroupId     = "sg-12345"
	tioneModelServiceTestGroupName   = "tf-example-model-service"
	tioneModelServiceTestDescription = "created by terraform"
	tioneModelServiceTestRenamedDesc = "renamed by terraform"
	tioneModelServiceTestChargeType  = "POSTPAID_BY_HOUR"
	tioneModelServiceTestInstance    = "TI.S.MEDIUM.POST"
	tioneModelServiceTestCommand     = "python serve.py"
	tioneModelServiceTestRenamedCmd  = "python serve_v2.py"
	tioneModelServiceTestReplicas    = int64(1)
	tioneModelServiceTestModelVerId  = "mv-12345"
	tioneModelServiceTestModelName   = "tf-example-model"
	tioneModelServiceTestEnvKey      = "K"
	tioneModelServiceTestEnvValue    = "V"
	tioneModelServiceTestTagKey      = "tf-example"
	tioneModelServiceTestTagValue    = "tf-example-value"
)

// tioneModelServiceStr is the pointer helper used by the stub fixtures.
func tioneModelServiceStr(v string) *string { return &v }

// tioneModelServiceObjectAttributeTypes returns the attribute types of a
// single nested attribute of the given schema attribute map.
func tioneModelServiceObjectAttributeTypes(t *testing.T, attributes map[string]schema.Attribute, name string) map[string]attr.Type {
	t.Helper()

	nested, ok := attributes[name].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("attribute %q is not a single nested attribute", name)
	}
	objectType, ok := nested.GetType().(types.ObjectType)
	if !ok {
		t.Fatalf("attribute %q does not have an object type", name)
	}

	return objectType.AttrTypes
}

// tioneModelServiceNestedObjectTypes returns the attribute types of a nested
// object attribute inside an already derived parent type map.
func tioneModelServiceNestedObjectTypes(t *testing.T, parent map[string]attr.Type, name string) map[string]attr.Type {
	t.Helper()

	objectType, ok := parent[name].(types.ObjectType)
	if !ok {
		t.Fatalf("attribute %q does not have an object type", name)
	}

	return objectType.AttrTypes
}

// tioneModelServiceSetElementAttributeTypes returns the element attribute
// types of a set nested attribute, derived from the schema.
func tioneModelServiceSetElementAttributeTypes(t *testing.T, attributes map[string]schema.Attribute, name string) map[string]attr.Type {
	t.Helper()

	nested, ok := attributes[name].(schema.SetNestedAttribute)
	if !ok {
		t.Fatalf("attribute %q is not a set nested attribute", name)
	}
	setType, ok := nested.GetType().(types.SetType)
	if !ok {
		t.Fatalf("attribute %q does not have a set type", name)
	}
	objectType, ok := setType.ElemType.(types.ObjectType)
	if !ok {
		t.Fatalf("attribute %q does not have an object element type", name)
	}

	return objectType.AttrTypes
}

func tioneModelServiceMustObject(t *testing.T, attributeTypes map[string]attr.Type, values map[string]attr.Value) types.Object {
	t.Helper()

	object, diags := types.ObjectValue(attributeTypes, values)
	if diags.HasError() {
		t.Fatalf("failed to build object value: %v", diags.Errors())
	}

	return object
}

func tioneModelServiceMustSet(t *testing.T, elementTypes map[string]attr.Type, elements ...map[string]attr.Value) types.Set {
	t.Helper()

	objectType := types.ObjectType{AttrTypes: elementTypes}
	values := make([]attr.Value, 0, len(elements))
	for _, element := range elements {
		object, diags := types.ObjectValue(elementTypes, element)
		if diags.HasError() {
			t.Fatalf("failed to build set element: %v", diags.Errors())
		}
		values = append(values, object)
	}

	set, diags := types.SetValue(objectType, values)
	if diags.HasError() {
		t.Fatalf("failed to build set value: %v", diags.Errors())
	}

	return set
}

// tioneModelServiceTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type tioneModelServiceTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneModelServiceTestContext(t *testing.T) *tioneModelServiceTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneModelServiceResource()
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

	return &tioneModelServiceTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tioneModelServiceTestContext) plan(t *testing.T, m svtione.TioneModelServiceResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneModelServiceTestContext) state(t *testing.T, m svtione.TioneModelServiceResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// tioneModelServiceTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT typed null value.
func (c *tioneModelServiceTestContext) testModel(t *testing.T) svtione.TioneModelServiceResourceModel {
	t.Helper()

	top := c.schema.Attributes
	modelInfoTypes := tioneModelServiceObjectAttributeTypes(t, top, "model_info")
	imageInfoTypes := tioneModelServiceObjectAttributeTypes(t, top, "image_info")
	resourcesTypes := tioneModelServiceObjectAttributeTypes(t, top, "resources")
	hpaTypes := tioneModelServiceObjectAttributeTypes(t, top, "horizontal_pod_autoscaler")
	logConfigTypes := tioneModelServiceObjectAttributeTypes(t, top, "log_config")
	scheduledActionTypes := tioneModelServiceObjectAttributeTypes(t, top, "scheduled_action")
	volumeMountTypes := tioneModelServiceObjectAttributeTypes(t, top, "volume_mount")
	serviceLimitTypes := tioneModelServiceObjectAttributeTypes(t, top, "service_limit")
	serviceEipTypes := tioneModelServiceObjectAttributeTypes(t, top, "service_eip")
	healthProbeTypes := tioneModelServiceObjectAttributeTypes(t, top, "health_probe")
	rollingUpdateTypes := tioneModelServiceObjectAttributeTypes(t, top, "rolling_update")
	sidecarTypes := tioneModelServiceObjectAttributeTypes(t, top, "sidecar")
	gatewayLogConfigTypes := tioneModelServiceObjectAttributeTypes(t, top, "gateway_log_config")
	gatewayConfigTypes := tioneModelServiceObjectAttributeTypes(t, top, "gateway_config")
	resourceSupplyTypes := tioneModelServiceObjectAttributeTypes(t, top, "resource_supply_attribute")
	envTypes := tioneModelServiceSetElementAttributeTypes(t, top, "env")
	tagsTypes := tioneModelServiceSetElementAttributeTypes(t, top, "tags")
	cronScaleJobsTypes := tioneModelServiceSetElementAttributeTypes(t, top, "cron_scale_jobs")
	volumeMountsTypes := tioneModelServiceSetElementAttributeTypes(t, top, "volume_mounts")

	modelInfo := tioneModelServiceMustObject(t, modelInfoTypes, map[string]attr.Value{
		"model_version_id":    types.StringValue(tioneModelServiceTestModelVerId),
		"model_id":            types.StringNull(),
		"model_name":          types.StringValue(tioneModelServiceTestModelName),
		"model_version":       types.StringNull(),
		"model_source":        types.StringNull(),
		"cos_path_info":       types.ObjectNull(tioneModelServiceNestedObjectTypes(t, modelInfoTypes, "cos_path_info")),
		"goose_fsx":           types.ObjectNull(tioneModelServiceNestedObjectTypes(t, modelInfoTypes, "goose_fsx")),
		"algorithm_framework": types.StringNull(),
		"model_type":          types.StringNull(),
		"model_format":        types.StringNull(),
		"is_private_model":    types.BoolNull(),
		"model_category":      types.StringNull(),
		"public_data_source":  types.ObjectNull(tioneModelServiceNestedObjectTypes(t, modelInfoTypes, "public_data_source")),
	})

	return svtione.TioneModelServiceResourceModel{
		Id:                 types.StringValue(tioneModelServiceTestId),
		TiProjectId:        types.StringValue(tioneModelServiceTestTiProjectId),
		ServiceGroupId:     types.StringValue(tioneModelServiceTestGroupId),
		ServiceGroupName:   types.StringValue(tioneModelServiceTestGroupName),
		ServiceDescription: types.StringValue(tioneModelServiceTestDescription),
		ChargeType:         types.StringValue(tioneModelServiceTestChargeType),
		ResourceGroupId:    types.StringNull(),
		ModelInfo:          modelInfo,
		ImageInfo:          types.ObjectNull(imageInfoTypes),
		Env: tioneModelServiceMustSet(t, envTypes, map[string]attr.Value{
			"name":       types.StringValue(tioneModelServiceTestEnvKey),
			"value":      types.StringValue(tioneModelServiceTestEnvValue),
			"is_private": types.BoolNull(),
		}),
		Resources:               types.ObjectNull(resourcesTypes),
		InstanceType:            types.StringValue(tioneModelServiceTestInstance),
		ScaleMode:               types.StringNull(),
		Replicas:                types.Int64Value(tioneModelServiceTestReplicas),
		HorizontalPodAutoscaler: types.ObjectNull(hpaTypes),
		LogEnable:               types.BoolNull(),
		LogConfig:               types.ObjectNull(logConfigTypes),
		AuthorizationEnable:     types.BoolNull(),
		Tags: tioneModelServiceMustSet(t, tagsTypes, map[string]attr.Value{
			"tag_key":   types.StringValue(tioneModelServiceTestTagKey),
			"tag_value": types.StringValue(tioneModelServiceTestTagValue),
		}),
		NewVersion:                    types.BoolNull(),
		CronScaleJobs:                 types.SetNull(types.ObjectType{AttrTypes: cronScaleJobsTypes}),
		ScaleStrategy:                 types.StringNull(),
		HybridBillingPrepaidReplicas:  types.Int64Null(),
		CreateSource:                  types.StringNull(),
		ModelHotUpdateEnable:          types.BoolNull(),
		ScheduledAction:               types.ObjectNull(scheduledActionTypes),
		VolumeMount:                   types.ObjectNull(volumeMountTypes),
		ServiceLimit:                  types.ObjectNull(serviceLimitTypes),
		CallbackUrl:                   types.StringNull(),
		ModelTurboEnable:              types.BoolNull(),
		ServiceCategory:               types.StringNull(),
		Command:                       types.StringValue(tioneModelServiceTestCommand),
		ServiceEIP:                    types.ObjectNull(serviceEipTypes),
		CommandBase64:                 types.StringNull(),
		ServicePort:                   types.Int64Null(),
		DeployType:                    types.StringNull(),
		InstancePerReplicas:           types.Int64Null(),
		TerminationGracePeriodSeconds: types.Int64Null(),
		PreStopCommand:                types.ListNull(types.StringType),
		GrpcEnable:                    types.BoolNull(),
		HealthProbe:                   types.ObjectNull(healthProbeTypes),
		RollingUpdate:                 types.ObjectNull(rollingUpdateTypes),
		Sidecar:                       types.ObjectNull(sidecarTypes),
		VolumeMounts:                  types.SetNull(types.ObjectType{AttrTypes: volumeMountsTypes}),
		SchedulingStrategy:            types.StringNull(),
		GatewayLogConfig:              types.ObjectNull(gatewayLogConfigTypes),
		GatewayConfig:                 types.ObjectNull(gatewayConfigTypes),
		ResourceSupplyAttribute:       types.ObjectNull(resourceSupplyTypes),
		InferTemplateId:               types.StringNull(),
		Priority:                      types.Int64Null(),
	}
}

// tioneModelServiceTestService builds the DescribeModelService response item.
func tioneModelServiceTestService() *tionev20211111.Service {
	return &tionev20211111.Service{
		ServiceId:      tioneModelServiceStr(tioneModelServiceTestId),
		ServiceGroupId: tioneModelServiceStr(tioneModelServiceTestGroupId),
	}
}

// patchTioneModelServiceSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTioneModelServiceSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

func stubTioneModelServiceDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, service *tionev20211111.Service) {
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
}

// TestTioneModelServiceCreateSuccess verifies that Create sends all request
// fields and tracks the returned service id.
func TestTioneModelServiceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		captured = req

		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	stubTioneModelServiceDescribe(patches, tioneClient, tioneModelServiceTestService())

	model := ctx.testModel(t)
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateModelService request is nil")
	}
	if captured.ServiceGroupId == nil || *captured.ServiceGroupId != tioneModelServiceTestGroupId {
		t.Errorf("create request service_group_id = %v, want %q", captured.ServiceGroupId, tioneModelServiceTestGroupId)
	}
	if captured.ServiceGroupName == nil || *captured.ServiceGroupName != tioneModelServiceTestGroupName {
		t.Errorf("create request service_group_name = %v, want %q", captured.ServiceGroupName, tioneModelServiceTestGroupName)
	}
	if captured.ChargeType == nil || *captured.ChargeType != tioneModelServiceTestChargeType {
		t.Errorf("create request charge_type = %v, want %q", captured.ChargeType, tioneModelServiceTestChargeType)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneModelServiceTestTiProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneModelServiceTestTiProjectId)
	}
	if captured.InstanceType == nil || *captured.InstanceType != tioneModelServiceTestInstance {
		t.Errorf("create request instance_type = %v, want %q", captured.InstanceType, tioneModelServiceTestInstance)
	}
	if captured.Replicas == nil || *captured.Replicas != tioneModelServiceTestReplicas {
		t.Errorf("create request replicas = %v, want %d", captured.Replicas, tioneModelServiceTestReplicas)
	}
	if captured.Command == nil || *captured.Command != tioneModelServiceTestCommand {
		t.Errorf("create request command = %v, want %q", captured.Command, tioneModelServiceTestCommand)
	}
	if captured.ModelInfo == nil || captured.ModelInfo.ModelVersionId == nil || *captured.ModelInfo.ModelVersionId != tioneModelServiceTestModelVerId {
		t.Errorf("create request model_info.model_version_id = %v, want %q", captured.ModelInfo, tioneModelServiceTestModelVerId)
	}
	if len(captured.Env) != 1 || captured.Env[0] == nil || captured.Env[0].Name == nil || *captured.Env[0].Name != tioneModelServiceTestEnvKey {
		t.Errorf("create request env = %v, want one entry with name %q", captured.Env, tioneModelServiceTestEnvKey)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != tioneModelServiceTestTagKey {
		t.Errorf("create request tags = %v, want one entry with tag_key %q", captured.Tags, tioneModelServiceTestTagKey)
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneModelServiceTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneModelServiceTestId)
	}
	if got.ServiceDescription.ValueString() != tioneModelServiceTestDescription {
		t.Errorf("service_description = %q, want the planned value %q", got.ServiceDescription.ValueString(), tioneModelServiceTestDescription)
	}
}

// TestTioneModelServiceCreateEmptyId verifies that Create fails loudly when
// the API returns no service id.
func TestTioneModelServiceCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := ctx.testModel(t)
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty service id")
	}
}

// TestTioneModelServiceCreateApiError verifies API failures surface as errors.
func TestTioneModelServiceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := ctx.testModel(t)
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneModelServiceReadSuccess verifies Read keeps the tracked resource
// in state when the service is still present.
func TestTioneModelServiceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)

	var gotServiceId string
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		if req.ServiceId == nil {
			t.Errorf("expected the service id filter to be passed")
		} else {
			gotServiceId = *req.ServiceId
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ctx.testModel(t))}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotServiceId != tioneModelServiceTestId {
		t.Errorf("DescribeModelService called with %q, want %q", gotServiceId, tioneModelServiceTestId)
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneModelServiceTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tioneModelServiceTestId)
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept when the service is still present")
	}
}

// TestTioneModelServiceReadNotFound verifies that an empty describe answer
// drops the resource from state (confirmed not-found).
func TestTioneModelServiceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)
	stubTioneModelServiceDescribe(patches, tioneClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ctx.testModel(t))}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the service is confirmed gone")
	}
}

// TestTioneModelServiceReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestTioneModelServiceReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, ctx.testModel(t))}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneModelServiceUpdateSuccess verifies Update sends the PLANNED values
// to the modify request and keeps them verbatim in state (there is no
// Optional+Computed attribute whose unknown would adopt the cloud value).
func TestTioneModelServiceUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)

	var captured *tionev20211111.ModifyModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		captured = req

		return &tionev20211111.ModifyModelServiceResponse{Response: &tionev20211111.ModifyModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	stubTioneModelServiceDescribe(patches, tioneClient, tioneModelServiceTestService())

	plannedModel := ctx.testModel(t)
	plannedModel.ServiceDescription = types.StringValue(tioneModelServiceTestRenamedDesc)
	plannedModel.Command = types.StringValue(tioneModelServiceTestRenamedCmd)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, ctx.testModel(t)),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyModelService request is nil")
	}
	if captured.ServiceId == nil || *captured.ServiceId != tioneModelServiceTestId {
		t.Errorf("update request service_id = %v, want %q", captured.ServiceId, tioneModelServiceTestId)
	}
	if captured.ServiceDescription == nil || *captured.ServiceDescription != tioneModelServiceTestRenamedDesc {
		t.Errorf("update request service_description = %v, want the planned %q", captured.ServiceDescription, tioneModelServiceTestRenamedDesc)
	}
	if captured.Command == nil || *captured.Command != tioneModelServiceTestRenamedCmd {
		t.Errorf("update request command = %v, want the planned %q", captured.Command, tioneModelServiceTestRenamedCmd)
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneModelServiceTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneModelServiceTestId)
	}
	if got.ServiceDescription.ValueString() != tioneModelServiceTestRenamedDesc {
		t.Errorf("service_description = %q, want the planned value %q", got.ServiceDescription.ValueString(), tioneModelServiceTestRenamedDesc)
	}
	if got.Command.ValueString() != tioneModelServiceTestRenamedCmd {
		t.Errorf("command = %q, want the planned value %q", got.Command.ValueString(), tioneModelServiceTestRenamedCmd)
	}
}

// TestTioneModelServiceUpdateNoChange verifies that a plan with no covered
// attribute changed calls NO write API; the read-back still runs.
func TestTioneModelServiceUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubTioneModelServiceDescribe(patches, tioneClient, tioneModelServiceTestService())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, ctx.testModel(t)),
			State: ctx.state(t, ctx.testModel(t)),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyModelService was called %d time(s) for a no-change update", modifyCalls)
	}
}

// TestTioneModelServiceUpdateApiError verifies modify failures surface as
// errors.
func TestTioneModelServiceUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := ctx.testModel(t)
	plannedModel.ServiceDescription = types.StringValue(tioneModelServiceTestRenamedDesc)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, ctx.testModel(t))
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, ctx.testModel(t)),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestTioneModelServiceDeleteSuccess verifies Delete sends the delete request
// with the tracked id and the read-context fields.
func TestTioneModelServiceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneModelServiceSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteModelService", func(req *tionev20211111.DeleteModelServiceRequest) (*tionev20211111.DeleteModelServiceResponse, error) {
		captured = req

		return &tionev20211111.DeleteModelServiceResponse{Response: &tionev20211111.DeleteModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, ctx.testModel(t))}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteModelService request is nil")
	}
	if captured.ServiceId == nil || *captured.ServiceId != tioneModelServiceTestId {
		t.Errorf("delete request service_id = %v, want %q", captured.ServiceId, tioneModelServiceTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneModelServiceTestTiProjectId {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneModelServiceTestTiProjectId)
	}
}
