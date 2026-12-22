// Unit tests for tencentcloud_tione_model_service (gomonkey stubbed style —
// no real cloud credentials, no TF_ACC).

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
	tioneModelServiceTestId                 = "svc-12345"
	tioneModelServiceTestProjectId          = "project-12345"
	tioneModelServiceTestGroupId            = "sg-12345"
	tioneModelServiceTestName               = "tf-example-service"
	tioneModelServiceTestDescription        = "created by terraform"
	tioneModelServiceTestCloudDescription   = "cloud description"
	tioneModelServiceTestRenamedDescription = "updated description"
	tioneModelServiceTestChargeType         = "POSTPAID_BY_HOUR"
	tioneModelServiceTestResourceGroupId    = "rg-12345"
	tioneModelServiceTestCloudResourceGroup = "rg-cloud"
	tioneModelServiceTestInstanceType       = "TI.S.MEDIUM.POST"
	tioneModelServiceTestCloudInstanceType  = "TI.LARGE.POST"
	tioneModelServiceTestScaleMode          = "MANUAL"
	tioneModelServiceTestCloudScaleMode     = "AUTO"
	tioneModelServiceTestDeployType         = "STANDARD"
	tioneModelServiceTestCategory           = "svc-cat"
	tioneModelServiceTestVpcId              = "vpc-12345"
	tioneModelServiceTestModelVersionId     = "mv-cloud"
	tioneModelServiceTestWeight             = int64(80)
)

func tioneModelServiceStr(v string) *string { return &v }

func tioneModelServiceInt64(v int64) *int64 { return &v }

func tioneModelServiceTestService() *tionev20211111.Service {
	return &tionev20211111.Service{
		ServiceId:          tioneModelServiceStr(tioneModelServiceTestId),
		ServiceGroupId:     tioneModelServiceStr(tioneModelServiceTestGroupId),
		ServiceGroupName:   tioneModelServiceStr(tioneModelServiceTestName),
		ServiceDescription: tioneModelServiceStr(tioneModelServiceTestCloudDescription),
		ChargeType:         tioneModelServiceStr(tioneModelServiceTestChargeType),
		ResourceGroupId:    tioneModelServiceStr(tioneModelServiceTestCloudResourceGroup),
		Status:             tioneModelServiceStr("Normal"),
		BusinessStatus:     tioneModelServiceStr("CREATE_SUCCEED"),
		ServiceInfo: &tionev20211111.ServiceInfo{
			Replicas:     tioneModelServiceInt64(2),
			InstanceType: tioneModelServiceStr(tioneModelServiceTestCloudInstanceType),
			ScaleMode:    tioneModelServiceStr(tioneModelServiceTestCloudScaleMode),
			ModelInfo: &tionev20211111.ModelInfo{
				ModelVersionId: tioneModelServiceStr(tioneModelServiceTestModelVersionId),
			},
			ServicePort: tioneModelServiceInt64(8501),
		},
	}
}

func tioneModelServiceTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

func tioneModelServiceTestModel() svtione.TioneModelServiceResourceModel {
	return svtione.TioneModelServiceResourceModel{
		Id:                            types.StringValue(tioneModelServiceTestId),
		Timeouts:                      resourcetimeouts.Value{Object: types.ObjectValueMust(tioneModelServiceTestTimeoutsAttrTypes(), map[string]attr.Value{"create": types.StringValue("5s"), "update": types.StringValue("5s")})},
		TiProjectId:                   types.StringValue(tioneModelServiceTestProjectId),
		ServiceGroupId:                types.StringValue(tioneModelServiceTestGroupId),
		ServiceGroupName:              types.StringValue(tioneModelServiceTestName),
		ServiceDescription:            types.StringValue(tioneModelServiceTestDescription),
		ChargeType:                    types.StringValue(tioneModelServiceTestChargeType),
		ResourceGroupId:               types.StringValue(tioneModelServiceTestResourceGroupId),
		ModelInfo:                     types.ObjectNull(svtione.TioneModelServiceModelInfoAttrTypes()),
		ImageInfo:                     types.ObjectNull(svtione.TioneModelServiceImageInfoAttrTypes()),
		Env:                           types.ListNull(types.ObjectType{AttrTypes: svtione.TioneModelServiceEnvVarAttrTypes()}),
		Resources:                     types.ObjectNull(svtione.TioneModelServiceResourceInfoAttrTypes()),
		InstanceType:                  types.StringValue(tioneModelServiceTestInstanceType),
		ScaleMode:                     types.StringValue(tioneModelServiceTestScaleMode),
		Replicas:                      types.Int64Value(1),
		HorizontalPodAutoscaler:       types.ObjectNull(svtione.TioneModelServiceHorizontalPodAutoscalerAttrTypes()),
		LogEnable:                     types.BoolValue(false),
		LogConfig:                     types.ObjectNull(svtione.TioneModelServiceLogConfigAttrTypes()),
		AuthorizationEnable:           types.BoolNull(),
		Tags:                          types.SetNull(types.ObjectType{AttrTypes: svtione.TioneModelServiceTagAttrTypes()}),
		NewVersion:                    types.BoolNull(),
		CronScaleJobs:                 types.ListNull(types.ObjectType{AttrTypes: svtione.TioneModelServiceCronScaleJobAttrTypes()}),
		ScaleStrategy:                 types.StringNull(),
		HybridBillingPrepaidReplicas:  types.Int64Null(),
		CreateSource:                  types.StringNull(),
		ModelHotUpdateEnable:          types.BoolNull(),
		ScheduledAction:               types.ObjectNull(svtione.TioneModelServiceScheduledActionAttrTypes()),
		VolumeMount:                   types.ObjectNull(svtione.TioneModelServiceVolumeMountAttrTypes()),
		ServiceLimit:                  types.ObjectNull(svtione.TioneModelServiceServiceLimitAttrTypes()),
		CallbackUrl:                   types.StringNull(),
		ModelTurboEnable:              types.BoolNull(),
		ServiceCategory:               types.StringValue(tioneModelServiceTestCategory),
		Command:                       types.StringNull(),
		ServiceEIP:                    types.ObjectValueMust(svtione.TioneModelServiceServiceEIPAttrTypes(), map[string]attr.Value{"enable_eip": types.BoolValue(true), "vpc_id": types.StringValue(tioneModelServiceTestVpcId), "subnet_id": types.StringNull()}),
		CommandBase64:                 types.StringNull(),
		ServicePort:                   types.Int64Value(8501),
		DeployType:                    types.StringValue(tioneModelServiceTestDeployType),
		InstancePerReplicas:           types.Int64Null(),
		TerminationGracePeriodSeconds: types.Int64Null(),
		PreStopCommand:                types.ListNull(types.StringType),
		GrpcEnable:                    types.BoolNull(),
		HealthProbe:                   types.ObjectNull(svtione.TioneModelServiceHealthProbeAttrTypes()),
		RollingUpdate:                 types.ObjectNull(svtione.TioneModelServiceRollingUpdateAttrTypes()),
		Sidecar:                       types.ObjectNull(svtione.TioneModelServiceSidecarSpecAttrTypes()),
		VolumeMounts:                  types.ListNull(types.ObjectType{AttrTypes: svtione.TioneModelServiceVolumeMountAttrTypes()}),
		SchedulingStrategy:            types.StringNull(),
		GatewayLogConfig:              types.ObjectNull(svtione.TioneModelServiceLogConfigAttrTypes()),
		GatewayConfig:                 types.ObjectNull(svtione.TioneModelServiceGatewayConfigAttrTypes()),
		ResourceSupplyAttribute:       types.ObjectNull(svtione.TioneModelServiceResourceSupplyAttributeAttrTypes()),
		InferTemplateId:               types.StringNull(),
		Priority:                      types.Int64Null(),
		Weight:                        types.Int64Null(),
	}
}

func tioneModelServiceTestUnknownComputed(m svtione.TioneModelServiceResourceModel) svtione.TioneModelServiceResourceModel {
	m.ResourceGroupId = types.StringUnknown()
	m.ScaleMode = types.StringUnknown()
	m.ModelInfo = types.ObjectUnknown(svtione.TioneModelServiceModelInfoAttrTypes())

	return m
}

func patchTioneSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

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

func TestTioneModelServiceMetadata(t *testing.T) {
	ctx := newTioneModelServiceTestContext(t)

	var metaResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_model_service" {
		t.Errorf("TypeName = %q, want tencentcloud_tione_model_service", metaResp.TypeName)
	}
}

func TestTioneModelServiceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		captured = req

		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateModelService request is nil")
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneModelServiceTestProjectId {
		t.Errorf("create request ti_project_id = %v, want %q", captured.TiProjectId, tioneModelServiceTestProjectId)
	}
	if captured.ServiceGroupId == nil || *captured.ServiceGroupId != tioneModelServiceTestGroupId {
		t.Errorf("create request service_group_id = %v, want %q", captured.ServiceGroupId, tioneModelServiceTestGroupId)
	}
	if captured.ServiceGroupName == nil || *captured.ServiceGroupName != tioneModelServiceTestName {
		t.Errorf("create request service_group_name = %v, want %q", captured.ServiceGroupName, tioneModelServiceTestName)
	}
	if captured.NewVersion == nil || !*captured.NewVersion {
		t.Errorf("create request new_version = %v, want true when service_group_id is configured and new_version is omitted", captured.NewVersion)
	}
	if captured.ServiceDescription == nil || *captured.ServiceDescription != tioneModelServiceTestDescription {
		t.Errorf("create request service_description = %v, want %q", captured.ServiceDescription, tioneModelServiceTestDescription)
	}
	if captured.InstanceType == nil || *captured.InstanceType != tioneModelServiceTestInstanceType {
		t.Errorf("create request instance_type = %v, want %q", captured.InstanceType, tioneModelServiceTestInstanceType)
	}
	if captured.Replicas == nil || *captured.Replicas != 1 {
		t.Errorf("create request replicas = %v, want 1", captured.Replicas)
	}
	if captured.ServiceEIP == nil || captured.ServiceEIP.EnableEIP == nil || !*captured.ServiceEIP.EnableEIP || captured.ServiceEIP.VpcId == nil || *captured.ServiceEIP.VpcId != tioneModelServiceTestVpcId {
		t.Errorf("create request service_eip = %+v, want enable_eip=true and vpc_id=%q", captured.ServiceEIP, tioneModelServiceTestVpcId)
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
	if got.ResourceGroupId.ValueString() != tioneModelServiceTestCloudResourceGroup {
		t.Errorf("resource_group_id = %q, want the read-back value %q", got.ResourceGroupId.ValueString(), tioneModelServiceTestCloudResourceGroup)
	}
	if got.ScaleMode.ValueString() != tioneModelServiceTestCloudScaleMode {
		t.Errorf("scale_mode = %q, want the read-back value %q", got.ScaleMode.ValueString(), tioneModelServiceTestCloudScaleMode)
	}
	modelInfoAttr, ok := got.ModelInfo.Attributes()["model_version_id"].(types.String)
	if !ok || modelInfoAttr.ValueString() != tioneModelServiceTestModelVersionId {
		t.Errorf("model_info.model_version_id = %v, want %q", got.ModelInfo.Attributes()["model_version_id"], tioneModelServiceTestModelVersionId)
	}
}

// TestTioneModelServiceCreateResourceSupplyAttribute verifies that the
// Optional+Computed leaves of resource_supply_attribute omitted from the
// configuration are resolved from the read-back (supply_type recorded as ""
// when the cloud omits it) instead of staying unknown.
func TestTioneModelServiceCreateResourceSupplyAttribute(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		service.ResourceSupplyAttribute = &tionev20211111.ResourceSupplyAttribute{
			ClusterType: tioneModelServiceStr("DEFAULT"),
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	model.ResourceSupplyAttribute = types.ObjectValueMust(svtione.TioneModelServiceResourceSupplyAttributeAttrTypes(), map[string]attr.Value{
		"supply_type":  types.StringUnknown(),
		"cluster_type": types.StringValue("DEFAULT"),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ResourceSupplyAttribute.IsNull() || got.ResourceSupplyAttribute.IsUnknown() {
		t.Fatalf("resource_supply_attribute = %v, want a known object", got.ResourceSupplyAttribute)
	}
	supplyType, ok := got.ResourceSupplyAttribute.Attributes()["supply_type"].(types.String)
	if !ok || supplyType.IsNull() || supplyType.IsUnknown() || supplyType.ValueString() != "" {
		t.Errorf("resource_supply_attribute.supply_type = %v, want \"\"", got.ResourceSupplyAttribute.Attributes()["supply_type"])
	}
	clusterType, ok := got.ResourceSupplyAttribute.Attributes()["cluster_type"].(types.String)
	if !ok || clusterType.ValueString() != "DEFAULT" {
		t.Errorf("resource_supply_attribute.cluster_type = %v, want DEFAULT", got.ResourceSupplyAttribute.Attributes()["cluster_type"])
	}
}

// TestTioneModelServiceCreateResolvesUnknownResourceLeaves verifies that the
// display-only Computed leaves omitted from a configured `resources` object
// (real_gpu, real_gpu_detail_set) are resolved from the read-back instead of
// leaking unknown values into the state ("provider still indicated an unknown
// value after apply").
func TestTioneModelServiceCreateResolvesUnknownResourceLeaves(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		cpu, memory, gpu, realGpu, detailValue := uint64(2000), uint64(4096), uint64(70), uint64(70), uint64(70)
		service.ServiceInfo.Resources = &tionev20211111.ResourceInfo{
			Cpu:     &cpu,
			Memory:  &memory,
			Gpu:     &gpu,
			GpuType: tioneModelServiceStr("T4"),
			RealGpu: &realGpu,
			RealGpuDetailSet: []*tionev20211111.GpuDetail{
				{Name: tioneModelServiceStr("T4"), Value: &detailValue},
			},
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	model.Resources = types.ObjectValueMust(svtione.TioneModelServiceResourceInfoAttrTypes(), map[string]attr.Value{
		"cpu":                 types.Int64Value(2000),
		"memory":              types.Int64Value(4096),
		"gpu":                 types.Int64Value(70),
		"gpu_type":            types.StringValue("T4"),
		"real_gpu":            types.Int64Unknown(),
		"real_gpu_detail_set": types.ListUnknown(types.ObjectType{AttrTypes: svtione.TioneModelServiceGpuDetailAttrTypes()}),
		"enable_rdma":         types.BoolNull(),
		"rdma_number":         types.Int64Null(),
		"root_disk":           types.Int64Null(),
		"data_disk":           types.Int64Null(),
		"rdma":                types.Int64Null(),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Resources.IsNull() || got.Resources.IsUnknown() {
		t.Fatalf("resources = %v, want a known object", got.Resources)
	}
	resAttrs := got.Resources.Attributes()
	if v := resAttrs["cpu"].(types.Int64); v.IsUnknown() || v.ValueInt64() != 2000 {
		t.Errorf("resources.cpu = %v, want the planned value 2000", v)
	}
	if v := resAttrs["real_gpu"].(types.Int64); v.IsUnknown() || v.ValueInt64() != 70 {
		t.Errorf("resources.real_gpu = %v, want 70", v)
	}
	details, ok := resAttrs["real_gpu_detail_set"].(types.List)
	if !ok || details.IsUnknown() || details.IsNull() || len(details.Elements()) != 1 {
		t.Fatalf("resources.real_gpu_detail_set = %v, want a known list with 1 element", resAttrs["real_gpu_detail_set"])
	}
	detail := details.Elements()[0].(types.Object).Attributes()
	if v := detail["name"].(types.String); v.ValueString() != "T4" {
		t.Errorf("real_gpu_detail_set[0].name = %v, want T4", v)
	}
	if v := detail["value"].(types.Int64); v.ValueInt64() != 70 {
		t.Errorf("real_gpu_detail_set[0].value = %v, want 70", v)
	}
}

// TestTioneModelServiceCreateResolvesUnknownWeight verifies that an omitted
// Optional+Computed weight (planned unknown) is resolved from the read-back
// instead of leaking an unknown into the state.
func TestTioneModelServiceCreateResolvesUnknownWeight(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		cloudWeight := tioneModelServiceTestWeight
		service.Weight = &cloudWeight

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	model.Weight = types.Int64Unknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Weight.IsUnknown() || got.Weight.ValueInt64() != tioneModelServiceTestWeight {
		t.Errorf("weight = %v, want the read-back value %d", got.Weight, tioneModelServiceTestWeight)
	}
}

// TestTioneModelServiceReadBackfillsWeight verifies that Read records the
// cloud-side weight when the state does not carry one.
func TestTioneModelServiceReadBackfillsWeight(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		cloudWeight := tioneModelServiceTestWeight
		service.Weight = &cloudWeight

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Weight.IsUnknown() || got.Weight.ValueInt64() != tioneModelServiceTestWeight {
		t.Errorf("weight = %v, want the cloud value %d", got.Weight, tioneModelServiceTestWeight)
	}
}

// TestTioneModelServiceCreateGroupNameOnly verifies that service_group_name is
// sent (and service_group_id is not) when only the name is configured.
func TestTioneModelServiceCreateGroupNameOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		captured = req

		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	model.ServiceGroupId = types.StringNull()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if captured == nil {
		t.Fatal("CreateModelService request is nil")
	}
	if captured.ServiceGroupId != nil {
		t.Errorf("create request service_group_id = %v, want nil when only the name is configured", captured.ServiceGroupId)
	}
	if captured.ServiceGroupName == nil || *captured.ServiceGroupName != tioneModelServiceTestName {
		t.Errorf("create request service_group_name = %v, want %q", captured.ServiceGroupName, tioneModelServiceTestName)
	}
	if captured.NewVersion != nil {
		t.Errorf("create request new_version = %v, want nil when only the group name is configured", captured.NewVersion)
	}
}

func TestTioneModelServiceCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneModelServiceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty service id")
	}
}

func TestTioneModelServiceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneModelServiceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

func TestTioneModelServiceCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateModelService", func(req *tionev20211111.CreateModelServiceRequest) (*tionev20211111.CreateModelServiceResponse, error) {
		return &tionev20211111.CreateModelServiceResponse{Response: &tionev20211111.CreateModelServiceResponseParams{
			Service:   &tionev20211111.Service{ServiceId: tioneModelServiceStr(tioneModelServiceTestId)},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service: &tionev20211111.Service{
				ServiceId:      tioneModelServiceStr(tioneModelServiceTestId),
				Status:         tioneModelServiceStr("CREATING"),
				BusinessStatus: tioneModelServiceStr("CREATING"),
			},
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestModel()
	model.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(tioneModelServiceTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue("1s"),
		"update": types.StringValue("5s"),
	})}

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the service never becomes Normal")
	}
}

// TestTioneModelServiceReadResourceSupplyAttribute verifies that a refresh
// rewrites a recorded null supply_type to "" when the cloud omits the field.
// TestTioneModelServiceReadEmptyImageSecret verifies that an ImageSecret
// object whose credentials are all empty is recorded as null, so a
// configuration omitting image_secret does not plan a spurious `{} -> null`
// diff.
func TestTioneModelServiceReadEmptyImageSecret(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		service.ServiceInfo.ImageInfo = &tionev20211111.ImageInfo{
			ImageType: tioneModelServiceStr("PRE_SET"),
			ImageUrl:  tioneModelServiceStr("tione.tencentcloudcr.com/tione-public-images/test:v1"),
			ImageSecret: &tionev20211111.ImageSecret{
				KeyId:    tioneModelServiceStr(""),
				Username: tioneModelServiceStr(""),
				Password: tioneModelServiceStr(""),
				SecretId: tioneModelServiceStr(""),
			},
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	imageInfo, ok := got.ImageInfo.Attributes()["image_secret"].(types.Object)
	if !ok {
		t.Fatalf("image_info.image_secret = %v, want an object", got.ImageInfo.Attributes()["image_secret"])
	}
	if !imageInfo.IsNull() {
		t.Errorf("image_info.image_secret = %v, want null for an all-empty cloud ImageSecret", imageInfo)
	}
}

// TestTioneModelServiceReadNormalizesEmptyNestedStrings verifies that empty
// strings from the cloud inside nested objects are recorded as null and that
// an all-empty nested object becomes null.
func TestTioneModelServiceReadNormalizesEmptyNestedStrings(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		service.ServiceInfo.ModelInfo = &tionev20211111.ModelInfo{
			ModelVersionId: tioneModelServiceStr("mv-1"),
			ModelName:      tioneModelServiceStr(""),
			CosPathInfo: &tionev20211111.CosPathInfo{
				Bucket:      tioneModelServiceStr(""),
				Region:      tioneModelServiceStr(""),
				MountParams: tioneModelServiceStr(""),
			},
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ModelInfo.IsNull() {
		t.Fatal("model_info is null, want the cloud object")
	}
	attrs := got.ModelInfo.Attributes()
	if v := attrs["model_version_id"].(types.String).ValueString(); v != "mv-1" {
		t.Errorf("model_info.model_version_id = %q, want mv-1", v)
	}
	if !attrs["model_name"].(types.String).IsNull() {
		t.Errorf("model_info.model_name = %v, want null for an empty cloud string", attrs["model_name"])
	}
	if !attrs["cos_path_info"].(types.Object).IsNull() {
		t.Errorf("model_info.cos_path_info = %v, want null for an all-empty cloud object", attrs["cos_path_info"])
	}
}

func TestTioneModelServiceReadResourceSupplyAttribute(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		service.ResourceSupplyAttribute = &tionev20211111.ResourceSupplyAttribute{
			ClusterType: tioneModelServiceStr("DEFAULT"),
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	model := tioneModelServiceTestModel()
	model.ResourceSupplyAttribute = types.ObjectValueMust(svtione.TioneModelServiceResourceSupplyAttributeAttrTypes(), map[string]attr.Value{
		"supply_type":  types.StringNull(),
		"cluster_type": types.StringValue("DEFAULT"),
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	supplyType, ok := got.ResourceSupplyAttribute.Attributes()["supply_type"].(types.String)
	if !ok || supplyType.IsNull() || supplyType.ValueString() != "" {
		t.Errorf("resource_supply_attribute.supply_type = %v, want \"\"", got.ResourceSupplyAttribute.Attributes()["supply_type"])
	}
}

func TestTioneModelServiceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	var gotServiceId string
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		if req.ServiceId != nil {
			gotServiceId = *req.ServiceId
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if gotServiceId != tioneModelServiceTestId {
		t.Errorf("DescribeModelService called with service_id %q, want %q", gotServiceId, tioneModelServiceTestId)
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ServiceDescription.ValueString() != tioneModelServiceTestCloudDescription {
		t.Errorf("service_description = %q, want the cloud value %q", got.ServiceDescription.ValueString(), tioneModelServiceTestCloudDescription)
	}
	if got.InstanceType.ValueString() != tioneModelServiceTestCloudInstanceType {
		t.Errorf("instance_type = %q, want the cloud value %q", got.InstanceType.ValueString(), tioneModelServiceTestCloudInstanceType)
	}
	if got.Replicas.ValueInt64() != 2 {
		t.Errorf("replicas = %d, want the cloud value 2", got.Replicas.ValueInt64())
	}
	if got.ScaleMode.ValueString() != tioneModelServiceTestCloudScaleMode {
		t.Errorf("scale_mode = %q, want the cloud value %q", got.ScaleMode.ValueString(), tioneModelServiceTestCloudScaleMode)
	}
	if got.ModelInfo.IsNull() {
		t.Errorf("model_info is null, want the cloud object")
	}
}

func TestTioneModelServiceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the model service is confirmed gone")
	}
}

func TestTioneModelServiceReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

func TestTioneModelServiceUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	var captured *tionev20211111.ModifyModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		captured = req

		return &tionev20211111.ModifyModelServiceResponse{Response: &tionev20211111.ModifyModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	plannedModel := tioneModelServiceTestUnknownComputed(tioneModelServiceTestModel())
	plannedModel.ServiceDescription = types.StringValue(tioneModelServiceTestRenamedDescription)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneModelServiceTestModel()),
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
	if captured.ServiceDescription == nil || *captured.ServiceDescription != tioneModelServiceTestRenamedDescription {
		t.Errorf("update request service_description = %v, want the planned %q", captured.ServiceDescription, tioneModelServiceTestRenamedDescription)
	}

	var got svtione.TioneModelServiceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneModelServiceTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneModelServiceTestId)
	}
	if got.ServiceDescription.ValueString() != tioneModelServiceTestRenamedDescription {
		t.Errorf("service_description = %q, want the planned value %q (never the diverging cloud value)", got.ServiceDescription.ValueString(), tioneModelServiceTestRenamedDescription)
	}
	if got.ResourceGroupId.ValueString() != tioneModelServiceTestCloudResourceGroup {
		t.Errorf("resource_group_id = %q, want the read-back value %q", got.ResourceGroupId.ValueString(), tioneModelServiceTestCloudResourceGroup)
	}
}

func TestTioneModelServiceUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	plannedModel := tioneModelServiceTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(tioneModelServiceTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue("5s"),
		"update": types.StringValue("7s"),
	})}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneModelServiceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyModelService was called %d time(s) for a timeouts-only change", modifyCalls)
	}
}

func TestTioneModelServiceUpdateWeights(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	var captured *tionev20211111.ModifyServiceGroupWeightsRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyServiceGroupWeights", func(req *tionev20211111.ModifyServiceGroupWeightsRequest) (*tionev20211111.ModifyServiceGroupWeightsResponse, error) {
		captured = req

		return &tionev20211111.ModifyServiceGroupWeightsResponse{Response: &tionev20211111.ModifyServiceGroupWeightsResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		cloudWeight := tioneModelServiceTestWeight
		service.Weight = &cloudWeight

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	plannedModel := tioneModelServiceTestModel()
	plannedModel.Weight = types.Int64Value(tioneModelServiceTestWeight)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneModelServiceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneModelServiceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyModelService was called %d time(s) for a weights-only change", modifyCalls)
	}
	if captured == nil {
		t.Fatal("ModifyServiceGroupWeights request is nil")
	}
	if captured.ServiceGroupId == nil || *captured.ServiceGroupId != tioneModelServiceTestGroupId {
		t.Errorf("weights request service_group_id = %v, want %q", captured.ServiceGroupId, tioneModelServiceTestGroupId)
	}
	if len(captured.Weights) != 1 || captured.Weights[0].ServiceId == nil || *captured.Weights[0].ServiceId != tioneModelServiceTestId || captured.Weights[0].Weight == nil || *captured.Weights[0].Weight != uint64(tioneModelServiceTestWeight) {
		t.Errorf("weights request weights = %+v, want one entry for %q with weight %d", captured.Weights, tioneModelServiceTestId, tioneModelServiceTestWeight)
	}
}

func TestTioneModelServiceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	var capturedModify *tionev20211111.ModifyModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		capturedModify = req

		return &tionev20211111.ModifyModelServiceResponse{Response: &tionev20211111.ModifyModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var captured *tionev20211111.DeleteModelServiceRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteModelService", func(req *tionev20211111.DeleteModelServiceRequest) (*tionev20211111.DeleteModelServiceResponse, error) {
		captured = req

		return &tionev20211111.DeleteModelServiceResponse{Response: &tionev20211111.DeleteModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	// Before the stop call the service is running; once ModifyModelService(STOP)
	// has been sent the poll reports the terminal Stopped status.
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		if capturedModify != nil {
			service.Status = tioneModelServiceStr("Stopped")
		}

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if capturedModify == nil {
		t.Fatal("ModifyModelService request is nil: the service must be stopped before it is deleted")
	}
	if capturedModify.ServiceId == nil || *capturedModify.ServiceId != tioneModelServiceTestId {
		t.Errorf("stop request service_id = %v, want %q", capturedModify.ServiceId, tioneModelServiceTestId)
	}
	if capturedModify.TiProjectId == nil || *capturedModify.TiProjectId != tioneModelServiceTestProjectId {
		t.Errorf("stop request ti_project_id = %v, want %q", capturedModify.TiProjectId, tioneModelServiceTestProjectId)
	}
	if capturedModify.ServiceAction == nil || *capturedModify.ServiceAction != svtione.TioneModelServiceActionStop {
		t.Errorf("stop request service_action = %v, want %q", capturedModify.ServiceAction, svtione.TioneModelServiceActionStop)
	}

	if captured == nil {
		t.Fatal("DeleteModelService request is nil")
	}
	if captured.ServiceId == nil || *captured.ServiceId != tioneModelServiceTestId {
		t.Errorf("delete request service_id = %v, want %q", captured.ServiceId, tioneModelServiceTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneModelServiceTestProjectId {
		t.Errorf("delete request ti_project_id = %v, want %q", captured.TiProjectId, tioneModelServiceTestProjectId)
	}
	if captured.ServiceCategory == nil || *captured.ServiceCategory != tioneModelServiceTestCategory {
		t.Errorf("delete request service_category = %v, want %q", captured.ServiceCategory, tioneModelServiceTestCategory)
	}
}

// TestTioneModelServiceDeleteAlreadyStopped verifies that an already stopped
// service is deleted without an extra ModifyModelService(STOP) call.
func TestTioneModelServiceDeleteAlreadyStopped(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the stop action must not be sent to an already stopped service")
	})

	deleteCalls := 0
	patches.ApplyMethodFunc(tioneClient, "DeleteModelService", func(req *tionev20211111.DeleteModelServiceRequest) (*tionev20211111.DeleteModelServiceResponse, error) {
		deleteCalls++

		return &tionev20211111.DeleteModelServiceResponse{Response: &tionev20211111.DeleteModelServiceResponseParams{
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		service := tioneModelServiceTestService()
		service.Status = tioneModelServiceStr("Stopped")

		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   service,
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyModelService was called %d time(s) for an already stopped service", modifyCalls)
	}
	if deleteCalls != 1 {
		t.Errorf("DeleteModelService was called %d time(s), want 1", deleteCalls)
	}
}

// TestTioneModelServiceDeleteStopError verifies that a failure to stop the
// service aborts the delete before DeleteModelService is called.
func TestTioneModelServiceDeleteStopError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneModelServiceTestContext(t)
	tioneClient := patchTioneSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "ModifyModelService", func(req *tionev20211111.ModifyModelServiceRequest) (*tionev20211111.ModifyModelServiceResponse, error) {
		return nil, fmt.Errorf("stop failed")
	})
	patches.ApplyMethodFunc(tioneClient, "DeleteModelService", func(req *tionev20211111.DeleteModelServiceRequest) (*tionev20211111.DeleteModelServiceResponse, error) {
		return nil, fmt.Errorf("DeleteModelService must not be called when stopping failed")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeModelService", func(req *tionev20211111.DescribeModelServiceRequest) (*tionev20211111.DescribeModelServiceResponse, error) {
		return &tionev20211111.DescribeModelServiceResponse{Response: &tionev20211111.DescribeModelServiceResponseParams{
			Service:   tioneModelServiceTestService(),
			RequestId: tioneModelServiceStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneModelServiceTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when the service cannot be stopped")
	}
}
