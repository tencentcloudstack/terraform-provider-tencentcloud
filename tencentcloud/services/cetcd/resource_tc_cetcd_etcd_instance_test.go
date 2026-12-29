package cetcd_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"
	tcclient "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

const (
	etcdInstanceTestId              = "etcd-12345"
	etcdInstanceTestName            = "tf-example-etcd"
	etcdInstanceTestRenamedName     = "tf-example-etcd-renamed"
	etcdInstanceTestVpcId           = "vpc-12345"
	etcdInstanceTestServiceSubnet   = "subnet-service-12345"
	etcdInstanceTestSubnetA         = "subnet-a-12345"
	etcdInstanceTestVersion         = "3.5.9"
	etcdInstanceTestUpgradedVersion = "3.5.12"
	etcdInstanceTestSize            = 3
	etcdInstanceTestResizedSize     = 5
	etcdInstanceTestDescription     = "created by terraform"
	etcdInstanceTestStatus          = "Running"
	etcdInstanceTestEndpoint        = "https://etcd-12345.example.com:2379"
	etcdInstanceTestZone            = "ap-guangzhou-1"
	etcdInstanceTestCpu             = 1
	etcdInstanceTestMem             = 2
	etcdInstanceTestStorageType     = "CLOUD_HSSD"
	etcdInstanceTestSecurityGroupId = "sg-reoc74rp"
	etcdInstanceTestChargeType      = "POSTPAID_BY_HOUR"
)

func etcdInstanceStr(v string) *string { return &v }
func etcdInstanceBool(v bool) *bool    { return &v }

// etcdInstanceTestItem builds the DescribeEtcdInstances response item.
func etcdInstanceTestItem() *cetcdv20220325.Etcd {
	return &cetcdv20220325.Etcd{
		InstanceId:         etcdInstanceStr(etcdInstanceTestId),
		Name:               etcdInstanceStr(etcdInstanceTestName),
		Description:        etcdInstanceStr(etcdInstanceTestDescription),
		VpcId:              etcdInstanceStr(etcdInstanceTestVpcId),
		Version:            etcdInstanceStr(etcdInstanceTestVersion),
		Status:             etcdInstanceStr(etcdInstanceTestStatus),
		Endpoint:           etcdInstanceStr(etcdInstanceTestEndpoint),
		DeletionProtection: etcdInstanceBool(true),
		Members: []*cetcdv20220325.EtcdMember{
			{
				Name:    etcdInstanceStr("node-0"),
				Version: etcdInstanceStr(etcdInstanceTestVersion),
				Zone:    etcdInstanceStr(etcdInstanceTestZone),
				Status:  etcdInstanceStr("Running"),
			},
		},
	}
}

// etcdInstanceTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an explicit typed null value.
func etcdInstanceTestModel() svcetcd.EtcdInstanceResourceModel {
	return svcetcd.EtcdInstanceResourceModel{
		Id:                 types.StringValue(etcdInstanceTestId),
		Name:               types.StringValue(etcdInstanceTestName),
		VpcId:              types.StringValue(etcdInstanceTestVpcId),
		ServiceSubnetId:    types.StringValue(etcdInstanceTestServiceSubnet),
		SubnetIds:          types.ListValueMust(types.StringType, []attr.Value{types.StringValue(etcdInstanceTestSubnetA)}),
		EtcdVersion:        types.StringValue(etcdInstanceTestVersion),
		Size:               types.Int64Value(etcdInstanceTestSize),
		Description:        types.StringValue(etcdInstanceTestDescription),
		Cpu:                types.Int64Null(),
		Mem:                types.Int64Null(),
		StorageType:        types.StringNull(),
		AdvancedSettings:   types.ObjectNull(svcetcd.EtcdInstanceAdvancedSettingsAttrTypes()),
		SecurityGroupIds:   types.ListNull(types.StringType),
		Tags:               types.ListNull(types.ObjectType{AttrTypes: svcetcd.EtcdInstanceTagAttrTypes()}),
		ChargeType:         types.StringNull(),
		ChargePrepaid:      types.ObjectNull(svcetcd.EtcdInstanceChargePrepaidAttrTypes()),
		DiskSize:           types.Int64Null(),
		DeletionProtection: types.BoolValue(true),
		Password:           types.StringNull(),
		EnableAuth:         types.BoolNull(),
		EnableDeleteCos:    types.BoolNull(),
		Status:             types.StringNull(),
		Version:            types.StringNull(),
		Endpoint:           types.StringNull(),
		Members:            types.ListNull(types.ObjectType{AttrTypes: svcetcd.EtcdInstanceMemberAttrTypes()}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			etcdInstanceTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// etcdInstanceTestUnknownComputed marks the attributes the framework plans
// as unknown on a create / update.
func etcdInstanceTestUnknownComputed(m svcetcd.EtcdInstanceResourceModel) svcetcd.EtcdInstanceResourceModel {
	m.Description = types.StringUnknown()
	m.DeletionProtection = types.BoolUnknown()
	m.Status = types.StringUnknown()
	m.Version = types.StringUnknown()
	m.Endpoint = types.StringUnknown()
	m.Members = types.ListUnknown(types.ObjectType{AttrTypes: svcetcd.EtcdInstanceMemberAttrTypes()})

	return m
}

// etcdInstanceTimeoutsAttrTypes mirrors the attribute types of the timeouts
// block declared by the resource schema.
func etcdInstanceTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// etcdInstanceDoneTasks is the DescribeEtcdTasks answer reporting every task
// of the instance as done.
func etcdInstanceDoneTasks() *cetcdv20220325.DescribeEtcdTasksResponse {
	return &cetcdv20220325.DescribeEtcdTasksResponse{Response: &cetcdv20220325.DescribeEtcdTasksResponseParams{
		Tasks: []*cetcdv20220325.EtcdTaskInfo{
			{TaskID: etcdInstanceStr("task-12345"), ResourceID: etcdInstanceStr(etcdInstanceTestId), LifeState: etcdInstanceStr("done")},
		},
		RequestId: etcdInstanceStr("fake-request-id"),
	}}
}

// etcdInstanceRunningTasks is the DescribeEtcdTasks answer reporting a task
// of the instance still in process.
func etcdInstanceRunningTasks() *cetcdv20220325.DescribeEtcdTasksResponse {
	return &cetcdv20220325.DescribeEtcdTasksResponse{Response: &cetcdv20220325.DescribeEtcdTasksResponseParams{
		Tasks: []*cetcdv20220325.EtcdTaskInfo{
			{TaskID: etcdInstanceStr("task-12345"), ResourceID: etcdInstanceStr(etcdInstanceTestId), LifeState: etcdInstanceStr("process")},
		},
		RequestId: etcdInstanceStr("fake-request-id"),
	}}
}

// etcdInstanceEmptyTasks is the DescribeEtcdTasks answer reporting no task
// for the instance.
func etcdInstanceEmptyTasks() *cetcdv20220325.DescribeEtcdTasksResponse {
	return &cetcdv20220325.DescribeEtcdTasksResponse{Response: &cetcdv20220325.DescribeEtcdTasksResponseParams{
		RequestId: etcdInstanceStr("fake-request-id"),
	}}
}

// stubEtcdInstanceSend stubs the SDK client Send for DescribeEtcdInstances:
// the answer built by the SDK-shaped callback is marshalled and unmarshalled
// into the raw response the resource reads, which is exactly the production
// path (the live API returns more fields than the vendored SDK struct).
func stubEtcdInstanceSend(patches *gomonkey.Patches, cetcdClient *cetcdv20220325.Client, answer func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error)) {
	patches.ApplyMethodFunc(&tcclient.Client{}, "Send", func(req tchttp.Request, resp tchttp.Response) error {
		describeReq, _ := req.(*cetcdv20220325.DescribeEtcdInstancesRequest)
		sdkResp, err := answer(describeReq)
		if err != nil {
			return err
		}

		// Enrich the SDK-shaped answer with the live-only fields of the fixture.
		var raw map[string]interface{}
		b, _ := json.Marshal(sdkResp)
		_ = json.Unmarshal(b, &raw)
		if etcds, ok := raw["Response"].(map[string]interface{})["Etcds"].([]interface{}); ok {
			for i, e := range etcds {
				if i < len(etcdInstanceTestLiveFields) {
					for k, v := range etcdInstanceTestLiveFields[i] {
						e.(map[string]interface{})[k] = v
					}
				}
			}
		}

		out, _ := json.Marshal(raw)
		return json.Unmarshal(out, resp)
	})
}

// etcdInstanceTestLiveFields carries the live-only DescribeEtcdInstances
// fields (absent from the vendored SDK struct) of the fixture item.
var etcdInstanceTestLiveFields = []map[string]interface{}{
	{
		"ServiceSubnetId":  etcdInstanceTestServiceSubnet,
		"Size":             float64(etcdInstanceTestSize),
		"Cpu":              float64(etcdInstanceTestCpu),
		"Mem":              float64(etcdInstanceTestMem),
		"StorageType":      etcdInstanceTestStorageType,
		"SubnetIds":        []string{etcdInstanceTestSubnetA},
		"SecurityGroupIds": []string{etcdInstanceTestSecurityGroupId},
		"ChargeType":       etcdInstanceTestChargeType,
		"Tags":             []map[string]string{{"Key": "createdBy", "Value": "terraform"}},
	},
}

// etcdInstanceDescribeResponse wraps the item in a DescribeEtcdInstances answer.
func etcdInstanceDescribeResponse(item *cetcdv20220325.Etcd) *cetcdv20220325.DescribeEtcdInstancesResponse {
	return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
		Etcds:     []*cetcdv20220325.Etcd{item},
		RequestId: etcdInstanceStr("fake-request-id"),
	}}
}

// etcdInstanceEmptyDescribeResponse is a DescribeEtcdInstances answer without
// the instance (not found).
func etcdInstanceEmptyDescribeResponse() *cetcdv20220325.DescribeEtcdInstancesResponse {
	return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
		RequestId: etcdInstanceStr("fake-request-id"),
	}}
}

// patchEtcdInstanceSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchEtcdInstanceSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cetcdv20220325.Client {
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	return cetcdClient
}

// etcdInstanceTestContext wires the resource to a configured client.
type etcdInstanceTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newEtcdInstanceTestContext(t *testing.T) *etcdInstanceTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcetcd.NewEtcdInstanceResource()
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

	return &etcdInstanceTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *etcdInstanceTestContext) plan(t *testing.T, m svcetcd.EtcdInstanceResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *etcdInstanceTestContext) state(t *testing.T, m svcetcd.EtcdInstanceResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// assertEtcdInstanceModel asserts the identity and the read-back fields.
func assertEtcdInstanceModel(t *testing.T, m svcetcd.EtcdInstanceResourceModel) {
	t.Helper()

	if m.Id.ValueString() != etcdInstanceTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), etcdInstanceTestId)
	}
	if m.Name.ValueString() != etcdInstanceTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), etcdInstanceTestName)
	}
	if m.Description.ValueString() != etcdInstanceTestDescription {
		t.Errorf("description = %q, want %q", m.Description.ValueString(), etcdInstanceTestDescription)
	}
	if m.Status.ValueString() != etcdInstanceTestStatus {
		t.Errorf("status = %q, want %q", m.Status.ValueString(), etcdInstanceTestStatus)
	}
	if m.Version.ValueString() != etcdInstanceTestVersion {
		t.Errorf("version = %q, want %q", m.Version.ValueString(), etcdInstanceTestVersion)
	}
	if m.Endpoint.ValueString() != etcdInstanceTestEndpoint {
		t.Errorf("endpoint = %q, want %q", m.Endpoint.ValueString(), etcdInstanceTestEndpoint)
	}
	if !m.DeletionProtection.ValueBool() {
		t.Error("deletion_protection should be true after read-back")
	}
	if len(m.Members.Elements()) != 1 {
		t.Errorf("members = %d element(s), want 1", len(m.Members.Elements()))
	}
}

// TestEtcdInstanceCreateSuccess verifies that Create sends the request fields,
// waits on the task, tracks the returned instance id and refreshes the state.
func TestEtcdInstanceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	model := etcdInstanceTestUnknownComputed(etcdInstanceTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdInstance request is nil")
	}
	if captured.Name == nil || *captured.Name != etcdInstanceTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, etcdInstanceTestName)
	}
	if captured.VpcId == nil || *captured.VpcId != etcdInstanceTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, etcdInstanceTestVpcId)
	}
	if captured.ServiceSubnetId == nil || *captured.ServiceSubnetId != etcdInstanceTestServiceSubnet {
		t.Errorf("create request service_subnet_id = %v, want %q", captured.ServiceSubnetId, etcdInstanceTestServiceSubnet)
	}
	if len(captured.SubnetIds) != 1 || captured.SubnetIds[0] == nil || *captured.SubnetIds[0] != etcdInstanceTestSubnetA {
		t.Errorf("create request subnet_ids = %v, want [%q]", captured.SubnetIds, etcdInstanceTestSubnetA)
	}
	if captured.EtcdVersion == nil || *captured.EtcdVersion != etcdInstanceTestVersion {
		t.Errorf("create request etcd_version = %v, want %q", captured.EtcdVersion, etcdInstanceTestVersion)
	}
	if captured.Size == nil || *captured.Size != etcdInstanceTestSize {
		t.Errorf("create request size = %v, want %d", captured.Size, etcdInstanceTestSize)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertEtcdInstanceModel(t, got)
}

// stubEtcdInstanceTasks stubs the DescribeEtcdTasks API with a fixed answer.
func stubEtcdInstanceTasks(patches *gomonkey.Patches, cetcdClient *cetcdv20220325.Client, answer *cetcdv20220325.DescribeEtcdTasksResponse) {
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdTasks", func(req *cetcdv20220325.DescribeEtcdTasksRequest) (*cetcdv20220325.DescribeEtcdTasksResponse, error) {
		return answer, nil
	})
}

// TestEtcdInstanceCreateEmptyId verifies that Create fails loudly when the API
// returns no instance id.
func TestEtcdInstanceCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty instance id")
	}
}

// TestEtcdInstanceCreateWaitTimeout verifies that a task never reaching its
// terminal state ends the apply with an error once the short user timeout
// elapses.
func TestEtcdInstanceCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceRunningTasks())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the task never reaches its terminal state")
	}
}

// TestEtcdInstanceCreateApiError verifies API failures surface as errors.
func TestEtcdInstanceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestEtcdInstanceReadSuccess verifies Read refreshes the cloud-owned fields.
func TestEtcdInstanceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var gotInstanceId string
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		if len(req.InstanceIds) != 1 || req.InstanceIds[0] == nil {
			t.Errorf("expected the instance id filter to be passed")
		} else {
			gotInstanceId = *req.InstanceIds[0]
		}

		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, etcdInstanceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != etcdInstanceTestId {
		t.Errorf("DescribeEtcdInstances called with %q, want %q", gotInstanceId, etcdInstanceTestId)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertEtcdInstanceModel(t, got)
	// Live-only fields (absent from the vendored SDK struct) must be refreshed.
	if got.ServiceSubnetId.ValueString() != etcdInstanceTestServiceSubnet {
		t.Errorf("service_subnet_id = %q, want %q", got.ServiceSubnetId.ValueString(), etcdInstanceTestServiceSubnet)
	}
	if got.Size.ValueInt64() != int64(etcdInstanceTestSize) {
		t.Errorf("size = %d, want the live Size %d", got.Size.ValueInt64(), etcdInstanceTestSize)
	}
	if got.Cpu.ValueInt64() != int64(etcdInstanceTestCpu) {
		t.Errorf("cpu = %d, want %d", got.Cpu.ValueInt64(), etcdInstanceTestCpu)
	}
	if got.Mem.ValueInt64() != int64(etcdInstanceTestMem) {
		t.Errorf("mem = %d, want %d", got.Mem.ValueInt64(), etcdInstanceTestMem)
	}
	if got.StorageType.ValueString() != etcdInstanceTestStorageType {
		t.Errorf("storage_type = %q, want %q", got.StorageType.ValueString(), etcdInstanceTestStorageType)
	}
	if got.ChargeType.ValueString() != etcdInstanceTestChargeType {
		t.Errorf("charge_type = %q, want %q", got.ChargeType.ValueString(), etcdInstanceTestChargeType)
	}
	if len(got.SecurityGroupIds.Elements()) != 1 {
		t.Errorf("security_group_ids = %d element(s), want 1", len(got.SecurityGroupIds.Elements()))
	}
	if len(got.Tags.Elements()) != 1 {
		t.Errorf("tags = %d element(s), want 1", len(got.Tags.Elements()))
	}
}

// TestEtcdInstanceReadDetectsDrift verifies Read records the cloud value of a
// user-configurable attribute when it drifted.
func TestEtcdInstanceReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		drifted := etcdInstanceTestItem()
		drifted.Name = etcdInstanceStr(etcdInstanceTestRenamedName)
		drifted.Version = etcdInstanceStr(etcdInstanceTestUpgradedVersion)
		etcdInstanceTestLiveFields[0]["Size"] = float64(etcdInstanceTestResizedSize)
		etcdInstanceTestLiveFields[0]["Cpu"] = float64(4)
		t.Cleanup(func() {
			etcdInstanceTestLiveFields[0]["Size"] = float64(etcdInstanceTestSize)
			etcdInstanceTestLiveFields[0]["Cpu"] = float64(etcdInstanceTestCpu)
		})

		return etcdInstanceDescribeResponse(drifted), nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, etcdInstanceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != etcdInstanceTestRenamedName {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), etcdInstanceTestRenamedName)
	}
	if got.EtcdVersion.ValueString() != etcdInstanceTestUpgradedVersion {
		t.Errorf("etcd_version = %q, want the cloud value %q", got.EtcdVersion.ValueString(), etcdInstanceTestUpgradedVersion)
	}
	if got.Size.ValueInt64() != int64(etcdInstanceTestResizedSize) {
		t.Errorf("size = %d, want the cloud value %d", got.Size.ValueInt64(), etcdInstanceTestResizedSize)
	}
	if got.Cpu.ValueInt64() != 4 {
		t.Errorf("cpu = %d, want the cloud value 4", got.Cpu.ValueInt64())
	}
}

// TestEtcdInstanceReadNotFound verifies that a describe list without the
// tracked instance drops the resource from state.
func TestEtcdInstanceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceEmptyDescribeResponse(), nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, etcdInstanceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the instance is confirmed gone")
	}
}

// TestEtcdInstanceReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestEtcdInstanceReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, etcdInstanceTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error")
	}
}

// TestEtcdInstanceUpdateAttributeSuccess verifies Update sends the planned
// name through ModifyEtcdAttribute only, waits on the task, keeps the known
// planned values verbatim and resolves the unknown Computed values from the
// read-back.
func TestEtcdInstanceUpdateAttributeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.ModifyEtcdAttributeRequest
	upgradeCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		captured = req

		return &cetcdv20220325.ModifyEtcdAttributeResponse{Response: &cetcdv20220325.ModifyEtcdAttributeResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "UpgradeEtcdInstance", func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
		upgradeCalls++

		return nil, fmt.Errorf("UpgradeEtcdInstance must not be called")
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		normalized := etcdInstanceTestItem()
		normalized.Name = etcdInstanceStr("cloud-normalized-name")

		return etcdInstanceDescribeResponse(normalized), nil
	})

	plannedModel := etcdInstanceTestModel()
	plannedModel.Name = types.StringValue(etcdInstanceTestRenamedName)
	plannedModel.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, etcdInstanceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyEtcdAttribute request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != etcdInstanceTestId {
		t.Errorf("update request instance_id = %v, want %q", captured.InstanceId, etcdInstanceTestId)
	}
	if captured.Name == nil || *captured.Name != etcdInstanceTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, etcdInstanceTestRenamedName)
	}
	if upgradeCalls != 0 {
		t.Errorf("UpgradeEtcdInstance was called %d time(s) for an attribute-only change", upgradeCalls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != etcdInstanceTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), etcdInstanceTestId)
	}
	if got.Name.ValueString() != etcdInstanceTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), etcdInstanceTestRenamedName)
	}
	if got.Status.ValueString() != etcdInstanceTestStatus {
		t.Errorf("status = %q, want the read-back value %q (planned unknown)", got.Status.ValueString(), etcdInstanceTestStatus)
	}
}

// TestEtcdInstanceUpdateVersionSuccess verifies an etcd_version change goes
// through UpgradeEtcdInstance.
func TestEtcdInstanceUpdateVersionSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.UpgradeEtcdInstanceRequest
	modifyCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "UpgradeEtcdInstance", func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.UpgradeEtcdInstanceResponse{Response: &cetcdv20220325.UpgradeEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("ModifyEtcdAttribute must not be called")
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	plannedModel := etcdInstanceTestModel()
	plannedModel.EtcdVersion = types.StringValue(etcdInstanceTestUpgradedVersion)
	plannedModel.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, etcdInstanceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpgradeEtcdInstance request is nil")
	}
	if captured.EtcdVersion == nil || *captured.EtcdVersion != etcdInstanceTestUpgradedVersion {
		t.Errorf("upgrade request etcd_version = %v, want %q", captured.EtcdVersion, etcdInstanceTestUpgradedVersion)
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyEtcdAttribute was called %d time(s) for a version-only change", modifyCalls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.EtcdVersion.ValueString() != etcdInstanceTestUpgradedVersion {
		t.Errorf("etcd_version = %q, want the planned %q", got.EtcdVersion.ValueString(), etcdInstanceTestUpgradedVersion)
	}
}

// TestEtcdInstanceUpdateSizeSuccess verifies a size change goes through
// ResizeEtcdInstance.
func TestEtcdInstanceUpdateSizeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.ResizeEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "ResizeEtcdInstance", func(req *cetcdv20220325.ResizeEtcdInstanceRequest) (*cetcdv20220325.ResizeEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.ResizeEtcdInstanceResponse{Response: &cetcdv20220325.ResizeEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	plannedModel := etcdInstanceTestModel()
	plannedModel.Size = types.Int64Value(etcdInstanceTestResizedSize)
	plannedModel.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, etcdInstanceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ResizeEtcdInstance request is nil")
	}
	if captured.Size == nil || *captured.Size != uint64(etcdInstanceTestResizedSize) {
		t.Errorf("resize request size = %v, want %d", captured.Size, etcdInstanceTestResizedSize)
	}
}

// TestEtcdInstanceUpdateDeletionProtectionSuccess verifies a deletion_protection
// change goes through the matching enable / disable API.
func TestEtcdInstanceUpdateDeletionProtectionSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest
	enableCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		captured = req

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "EnableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse, error) {
		enableCalls++

		return nil, fmt.Errorf("EnableEtcdInstanceDeletionProtection must not be called")
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		item := etcdInstanceTestItem()
		item.DeletionProtection = etcdInstanceBool(false)

		return etcdInstanceDescribeResponse(item), nil
	})

	plannedModel := etcdInstanceTestModel()
	plannedModel.DeletionProtection = types.BoolValue(false)
	plannedModel.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, etcdInstanceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DisableEtcdInstanceDeletionProtection request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != etcdInstanceTestId {
		t.Errorf("disable request instance_id = %v, want %q", captured.InstanceId, etcdInstanceTestId)
	}
	if enableCalls != 0 {
		t.Errorf("EnableEtcdInstanceDeletionProtection was called %d time(s)", enableCalls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DeletionProtection.ValueBool() {
		t.Error("deletion_protection should keep the planned false")
	}
}

// TestEtcdInstanceUpdateTimeoutsOnly verifies that a plan differing from the
// state in the `timeouts` block alone calls NO write API.
func TestEtcdInstanceUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	writeCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	patches.ApplyMethodFunc(cetcdClient, "UpgradeEtcdInstance", func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdConfiguration", func(req *cetcdv20220325.ModifyEtcdConfigurationRequest) (*cetcdv20220325.ModifyEtcdConfigurationResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	patches.ApplyMethodFunc(cetcdClient, "ResizeEtcdInstance", func(req *cetcdv20220325.ResizeEtcdInstanceRequest) (*cetcdv20220325.ResizeEtcdInstanceResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	patches.ApplyMethodFunc(cetcdClient, "EnableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		writeCalls++
		return nil, fmt.Errorf("write APIs must not be called")
	})
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	// With no configured attribute changing, only the Computed attributes are
	// planned unknown; the apply path resolves them from the read-back.
	plannedModel := etcdInstanceTestModel()
	plannedModel.Status = types.StringUnknown()
	plannedModel.Version = types.StringUnknown()
	plannedModel.Endpoint = types.StringUnknown()
	plannedModel.Members = types.ListUnknown(types.ObjectType{AttrTypes: svcetcd.EtcdInstanceMemberAttrTypes()})
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		etcdInstanceTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, etcdInstanceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if writeCalls != 0 {
		t.Errorf("write APIs were called %d time(s) for a timeouts-only change", writeCalls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertEtcdInstanceModel(t, got)
}

// TestEtcdInstanceDeleteSuccess verifies Delete sends the delete request with
// the tracked id and then waits for the deletion task.
func TestEtcdInstanceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.DeleteEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdInstance", func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.DeleteEtcdInstanceResponse{Response: &cetcdv20220325.DeleteEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceEmptyTasks())

	model := etcdInstanceTestModel()
	model.DeletionProtection = types.BoolValue(false)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteEtcdInstance request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != etcdInstanceTestId {
		t.Errorf("delete request instance_id = %v, want %q", captured.InstanceId, etcdInstanceTestId)
	}
}

// TestEtcdInstanceCreateOmittedSizeAdoptsCloud verifies the Optional+Computed
// shape of size: when the config omits it the plan is unknown, the create
// request carries none, and the state adopts the member count from the cloud.
func TestEtcdInstanceCreateOmittedSizeAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	item := etcdInstanceTestItem()
	item.Members = []*cetcdv20220325.EtcdMember{item.Members[0], item.Members[0], item.Members[0]}
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(item), nil
	})

	model := etcdInstanceTestUnknownComputed(etcdInstanceTestModel())
	model.Size = types.Int64Unknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdInstance request is nil")
	}
	if captured.Size != nil {
		t.Errorf("create request size = %v, want none (omitted from the config)", captured.Size)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Size.ValueInt64() != int64(etcdInstanceTestSize) {
		t.Errorf("size = %d, want the cloud member count %d (planned unknown)", got.Size.ValueInt64(), etcdInstanceTestSize)
	}
}

// TestEtcdInstanceDeleteDisableProtectionFirst verifies that deleting with
// deletion_protection = false while the cloud still reports the protection
// enabled calls DisableEtcdInstanceDeletionProtection (and waits for it)
// before DeleteEtcdInstance.
func TestEtcdInstanceDeleteDisableProtectionFirst(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var calls []string
	var capturedDisable *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest
	var capturedDelete *cetcdv20220325.DeleteEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		calls = append(calls, "disable")
		capturedDisable = req

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdInstance", func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
		calls = append(calls, "delete")
		capturedDelete = req

		return &cetcdv20220325.DeleteEtcdInstanceResponse{Response: &cetcdv20220325.DeleteEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())

	// The configuration says protection off, while the cloud state (read
	// back before the destroy) still reports it enabled.
	model := etcdInstanceTestModel()
	model.DeletionProtection = types.BoolValue(false)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if len(calls) != 2 || calls[0] != "disable" || calls[1] != "delete" {
		t.Errorf("call order = %v, want [disable delete]", calls)
	}
	if capturedDisable == nil || capturedDisable.InstanceId == nil || *capturedDisable.InstanceId != etcdInstanceTestId {
		t.Errorf("disable request instance_id = %v, want %q", capturedDisable, etcdInstanceTestId)
	}
	if capturedDelete == nil || capturedDelete.InstanceId == nil || *capturedDelete.InstanceId != etcdInstanceTestId {
		t.Errorf("delete request instance_id = %v, want %q", capturedDelete, etcdInstanceTestId)
	}
}

// TestEtcdInstanceDeleteKeepsProtection verifies that deleting with
// deletion_protection = true fails with a hint to set it to false, without
// calling DisableEtcdInstanceDeletionProtection or DeleteEtcdInstance.
func TestEtcdInstanceDeleteKeepsProtection(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	disableCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		disableCalls++

		return nil, fmt.Errorf("DisableEtcdInstanceDeletionProtection must not be called")
	})
	deleteCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdInstance", func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
		deleteCalls++

		return nil, fmt.Errorf("DeleteEtcdInstance must not be called")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, etcdInstanceTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when deletion_protection is true")
	}
	if !strings.Contains(deleteResp.Diagnostics.Errors()[0].Detail(), "please set deletion_protection to `false` to disable deletion protection and then run destroy again") {
		t.Errorf("error detail = %q, want hint to set deletion_protection to false", deleteResp.Diagnostics.Errors()[0].Detail())
	}
	if disableCalls != 0 {
		t.Errorf("DisableEtcdInstanceDeletionProtection was called %d time(s) although protection is kept", disableCalls)
	}
	if deleteCalls != 0 {
		t.Errorf("DeleteEtcdInstance was called %d time(s) although protection is kept", deleteCalls)
	}
}

// TestEtcdInstanceReadBuildsAdvancedSettingsFromCloud verifies the import path:
// with no advanced_settings in state, Read builds every nested object the
// cloud reports with its full attribute types (a zero-value types.Object{}
// would fail the framework type check on the next plan).
func TestEtcdInstanceReadBuildsAdvancedSettingsFromCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})
	etcdInstanceTestLiveFields[0]["AdvancedConfigurations"] = map[string]interface{}{
		"AutoCompactionConfigurations": map[string]interface{}{"AutoCompactionMode": "periodic", "AutoCompactionRetention": "5m"},
		"SecurityConfigurations":       map[string]interface{}{"Https": true, "ClientCertAuth": true},
		"MonitorSettings":              map[string]interface{}{"ExistedPrometheusInstanceId": "prom-12345"},
	}
	t.Cleanup(func() {
		delete(etcdInstanceTestLiveFields[0], "AdvancedConfigurations")
	})

	// Import: advanced_settings is null in state.
	model := etcdInstanceTestModel()
	model.AdvancedSettings = types.ObjectNull(svcetcd.EtcdInstanceAdvancedSettingsAttrTypes())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var advanced svcetcd.EtcdInstanceAdvancedSettingsModel
	if diags := got.AdvancedSettings.As(context.Background(), &advanced, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("advanced_settings: %v", diags.Errors())
	}
	if !advanced.BackupSettings.IsNull() {
		t.Errorf("backup_settings = %v, want null (not reported by the cloud)", advanced.BackupSettings)
	}
	if advanced.SecuritySettings.IsNull() || advanced.AutoCompactionSettings.IsNull() || advanced.MonitorSettings.IsNull() {
		t.Fatalf("security/auto_compaction/monitor settings must be built from the cloud: %v %v %v", advanced.SecuritySettings, advanced.AutoCompactionSettings, advanced.MonitorSettings)
	}

	var security svcetcd.EtcdInstanceSecuritySettingsModel
	if diags := advanced.SecuritySettings.As(context.Background(), &security, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("security_settings: %v", diags.Errors())
	}
	if !security.Https.ValueBool() || !security.ClientCertAuth.ValueBool() {
		t.Errorf("security_settings = https %v / client_cert_auth %v, want true / true", security.Https, security.ClientCertAuth)
	}

	var monitor svcetcd.EtcdInstanceMonitorSettingsModel
	if diags := advanced.MonitorSettings.As(context.Background(), &monitor, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("monitor_settings: %v", diags.Errors())
	}
	if monitor.ExistedPrometheusInstanceId.ValueString() != "prom-12345" {
		t.Errorf("existed_prometheus_instance_id = %q, want prom-12345", monitor.ExistedPrometheusInstanceId.ValueString())
	}
	if !monitor.PrometheusCreationParam.IsNull() {
		t.Errorf("prometheus_creation_param = %v, want a typed null", monitor.PrometheusCreationParam)
	}

	// The cloud reports "" when no Prometheus instance is bound: a second Read
	// must record null, not "", so an omitted config shows no diff.
	etcdInstanceTestLiveFields[0]["AdvancedConfigurations"] = map[string]interface{}{
		"SecurityConfigurations": map[string]interface{}{"Https": true, "ClientCertAuth": true},
		"MonitorSettings":        map[string]interface{}{"ExistedPrometheusInstanceId": ""},
	}
	var secondResp resource.ReadResponse
	secondResp.State = ctx.state(t, got)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, got)}, &secondResp)
	if secondResp.Diagnostics.HasError() {
		t.Fatalf("second Read failed: %v", secondResp.Diagnostics.Errors())
	}
	var second svcetcd.EtcdInstanceResourceModel
	if diags := secondResp.State.Get(context.Background(), &second); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if diags := second.AdvancedSettings.As(context.Background(), &advanced, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("advanced_settings: %v", diags.Errors())
	}
	// With the binding removed on the cloud side the monitor object has no
	// non-null leaf left and is normalized to null (conventions section 2
	// rule 10); an omitted config then shows no diff.
	if !advanced.MonitorSettings.IsNull() {
		t.Errorf("monitor_settings = %v, want null when the cloud reports an empty instance id", advanced.MonitorSettings)
	}
}

// TestEtcdInstanceDeleteAfterReadKeepsConfiguredFalse reproduces the real
// flow: the configuration sets deletion_protection = false while the cloud
// still reports true. Read must keep the configured false (the desired
// state), so a following Delete turns the protection off before deleting.
func TestEtcdInstanceDeleteAfterReadKeepsConfiguredFalse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil // DeletionProtection: true on the cloud
	})

	model := etcdInstanceTestModel()
	model.DeletionProtection = types.BoolValue(false)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var afterRead svcetcd.EtcdInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &afterRead); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if afterRead.DeletionProtection.ValueBool() {
		t.Fatalf("deletion_protection = true after Read, want the configured false")
	}

	var calls []string
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		calls = append(calls, "disable")

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdInstance", func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
		calls = append(calls, "delete")

		return &cetcdv20220325.DeleteEtcdInstanceResponse{Response: &cetcdv20220325.DeleteEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if len(calls) != 2 || calls[0] != "disable" || calls[1] != "delete" {
		t.Errorf("call order = %v, want [disable delete]", calls)
	}
}

// TestEtcdInstanceUpdateDeletionProtectionTrueToFalse reproduces the import
// flow: the imported state holds deletion_protection = true and the user sets
// it to false. Update must call DisableEtcdInstanceDeletionProtection (never
// Enable) before the read-back.
func TestEtcdInstanceUpdateDeletionProtectionTrueToFalse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var calls []string
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		calls = append(calls, "disable")

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "EnableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse, error) {
		calls = append(calls, "enable")

		return &cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	// The other write APIs must stay silent for a deletion_protection-only change.
	for _, api := range []string{"ModifyEtcdAttribute", "UpgradeEtcdInstance", "ModifyEtcdConfiguration", "ResizeEtcdInstance", "DeleteEtcdInstance"} {
		switch api {
		case "ModifyEtcdAttribute":
			patches.ApplyMethodFunc(cetcdClient, api, func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
				calls = append(calls, api)
				return nil, fmt.Errorf("%s must not be called", api)
			})
		case "UpgradeEtcdInstance":
			patches.ApplyMethodFunc(cetcdClient, api, func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
				calls = append(calls, api)
				return nil, fmt.Errorf("%s must not be called", api)
			})
		case "ModifyEtcdConfiguration":
			patches.ApplyMethodFunc(cetcdClient, api, func(req *cetcdv20220325.ModifyEtcdConfigurationRequest) (*cetcdv20220325.ModifyEtcdConfigurationResponse, error) {
				calls = append(calls, api)
				return nil, fmt.Errorf("%s must not be called", api)
			})
		case "ResizeEtcdInstance":
			patches.ApplyMethodFunc(cetcdClient, api, func(req *cetcdv20220325.ResizeEtcdInstanceRequest) (*cetcdv20220325.ResizeEtcdInstanceResponse, error) {
				calls = append(calls, api)
				return nil, fmt.Errorf("%s must not be called", api)
			})
		case "DeleteEtcdInstance":
			patches.ApplyMethodFunc(cetcdClient, api, func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
				calls = append(calls, api)
				return nil, fmt.Errorf("%s must not be called", api)
			})
		}
	}
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil // cloud still true
	})

	// Exactly like the real plan: the user flips deletion_protection while the
	// Computed attributes and the omitted description are planned unknown.
	stateModel := etcdInstanceTestModel() // DeletionProtection: true
	plannedModel := etcdInstanceTestUnknownComputed(stateModel)
	plannedModel.DeletionProtection = types.BoolValue(false)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if len(calls) != 1 || calls[0] != "disable" {
		t.Errorf("calls = %v, want exactly [disable]", calls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DeletionProtection.ValueBool() {
		t.Error("deletion_protection should keep the planned false")
	}
	// The planned-unknown Computed values are all resolved by the read-back.
	if got.Description.ValueString() != etcdInstanceTestDescription {
		t.Errorf("description = %q, want the read-back value %q (planned unknown)", got.Description.ValueString(), etcdInstanceTestDescription)
	}
	if got.Status.ValueString() != etcdInstanceTestStatus {
		t.Errorf("status = %q, want the read-back value %q", got.Status.ValueString(), etcdInstanceTestStatus)
	}
	if got.Version.ValueString() != etcdInstanceTestVersion {
		t.Errorf("version = %q, want the read-back value %q", got.Version.ValueString(), etcdInstanceTestVersion)
	}
	if got.Endpoint.ValueString() != etcdInstanceTestEndpoint {
		t.Errorf("endpoint = %q, want the read-back value %q", got.Endpoint.ValueString(), etcdInstanceTestEndpoint)
	}
	if len(got.Members.Elements()) != 1 {
		t.Errorf("members = %d element(s), want the read-back value 1", len(got.Members.Elements()))
	}
}

// TestEtcdInstanceCreateWaitAbortedThenDone reproduces a real DescribeEtcdTasks
// answer: an older create task ended in "abort" and a later task is "done".
// The wait must succeed at once instead of polling "abort" until the timeout.
func TestEtcdInstanceCreateWaitAbortedThenDone(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, &cetcdv20220325.DescribeEtcdTasksResponse{Response: &cetcdv20220325.DescribeEtcdTasksResponseParams{
		Tasks: []*cetcdv20220325.EtcdTaskInfo{
			{TaskID: etcdInstanceStr("task-create"), TaskType: etcdInstanceStr("create_instance"), ResourceID: etcdInstanceStr(etcdInstanceTestId), LifeState: etcdInstanceStr("abort"), UpdatedAt: etcdInstanceStr("2026-12-29T10:43:26+08:00")},
			{TaskID: etcdInstanceStr("task-delete"), TaskType: etcdInstanceStr("delete_instance"), ResourceID: etcdInstanceStr(etcdInstanceTestId), LifeState: etcdInstanceStr("done"), UpdatedAt: etcdInstanceStr("2026-12-29T10:43:37+08:00")},
		},
		RequestId: etcdInstanceStr("fake-request-id"),
	}})
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
}

// TestEtcdInstanceCreateWaitAbortedFailsFast verifies that when the latest
// task ended in "abort" the wait fails immediately (no polling to the
// timeout) and reports the task type, id and state.
func TestEtcdInstanceCreateWaitAbortedFailsFast(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, &cetcdv20220325.DescribeEtcdTasksResponse{Response: &cetcdv20220325.DescribeEtcdTasksResponseParams{
		Tasks: []*cetcdv20220325.EtcdTaskInfo{
			{TaskID: etcdInstanceStr("task-create"), TaskType: etcdInstanceStr("create_instance"), ResourceID: etcdInstanceStr(etcdInstanceTestId), LifeState: etcdInstanceStr("abort"), UpdatedAt: etcdInstanceStr("2026-12-29T10:43:26+08:00")},
		},
		RequestId: etcdInstanceStr("fake-request-id"),
	}})

	start := time.Now()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the latest task ended in abort")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Create took %s, want an immediate failure on abort", elapsed)
	}
}

// TestEtcdInstanceCreateSendsNoEmptyAdvancedSubObjects verifies that the
// advanced_settings sub-objects the user left out are not sent as objects
// with empty required members: only the configured backup_settings reaches
// the CreateEtcdInstance request.
func TestEtcdInstanceCreateSendsNoEmptyAdvancedSubObjects(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdInstance", func(req *cetcdv20220325.CreateEtcdInstanceRequest) (*cetcdv20220325.CreateEtcdInstanceResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdInstanceResponse{Response: &cetcdv20220325.CreateEtcdInstanceResponseParams{
			InstanceId: etcdInstanceStr(etcdInstanceTestId),
			RequestId:  etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	stubEtcdInstanceTasks(patches, cetcdClient, etcdInstanceDoneTasks())
	stubEtcdInstanceSend(patches, cetcdClient, func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return etcdInstanceDescribeResponse(etcdInstanceTestItem()), nil
	})

	model := etcdInstanceTestUnknownComputed(etcdInstanceTestModel())
	model.AdvancedSettings = types.ObjectValueMust(svcetcd.EtcdInstanceAdvancedSettingsAttrTypes(), map[string]attr.Value{
		"security_settings":        types.ObjectNull(svcetcd.EtcdInstanceSecuritySettingsAttrTypes()),
		"auto_compaction_settings": types.ObjectNull(svcetcd.EtcdInstanceAutoCompactionSettingsAttrTypes()),
		"monitor_settings":         types.ObjectNull(svcetcd.EtcdInstanceMonitorSettingsAttrTypes()),
		"backup_settings": types.ObjectValueMust(svcetcd.EtcdInstanceBackupSettingsAttrTypes(), map[string]attr.Value{
			"backup_interval":  types.Int64Value(86400),
			"max_backup_count": types.Int64Value(7),
			"user":             types.StringNull(),
			"password":         types.StringNull(),
			"cos_bucket_name":  types.StringValue("tf-example-bucket"),
		}),
		"custom_domains": types.StringNull(),
		"custom_ips":     types.StringNull(),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || captured.AdvancedSettings == nil {
		t.Fatal("CreateEtcdInstance request or AdvancedSettings is nil")
	}
	if captured.AdvancedSettings.SecuritySettings != nil {
		t.Errorf("SecuritySettings = %v, want nil (not configured)", captured.AdvancedSettings.SecuritySettings)
	}
	if captured.AdvancedSettings.AutoCompactionSettings != nil {
		t.Errorf("AutoCompactionSettings = %v, want nil (not configured)", captured.AdvancedSettings.AutoCompactionSettings)
	}
	if captured.AdvancedSettings.MonitorSettings != nil {
		t.Errorf("MonitorSettings = %v, want nil (not configured)", captured.AdvancedSettings.MonitorSettings)
	}
	if captured.AdvancedSettings.BackupSettings == nil || captured.AdvancedSettings.BackupSettings.BackupInterval == nil {
		t.Errorf("BackupSettings = %v, want the configured backup settings", captured.AdvancedSettings.BackupSettings)
	}
}

// etcdInstanceTimeoutsValue builds a timeouts block value with the given stage
// spellings (missing stages are null).
func etcdInstanceTimeoutsValue(stages map[string]string) resourcetimeouts.Value {
	values := map[string]attr.Value{"create": types.StringNull(), "update": types.StringNull(), "delete": types.StringNull()}
	for name, spelling := range stages {
		values[name] = types.StringValue(spelling)
	}

	return resourcetimeouts.Value{Object: types.ObjectValueMust(etcdInstanceTimeoutsAttrTypes(), values)}
}

// TestEtcdInstanceModifyPlanTimeoutsEquivalentSpelling verifies that a
// timeouts stage spelled differently but denoting the same duration as the
// state (1800s vs 30m) produces no plan diff after import.
func TestEtcdInstanceModifyPlanTimeoutsEquivalentSpelling(t *testing.T) {
	ctx := newEtcdInstanceTestContext(t)
	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := etcdInstanceTestModel()
	stateModel.Timeouts = etcdInstanceTimeoutsValue(map[string]string{"create": "30m", "update": "30m", "delete": "30m"})
	configModel := stateModel
	configModel.Timeouts = etcdInstanceTimeoutsValue(map[string]string{"create": "1800s", "update": "30m", "delete": "0.5h"})
	planModel := configModel

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, planModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: ctx.plan(t, configModel).Raw},
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	if modifyResp.Plan.Raw.IsNull() {
		t.Fatal("ModifyPlan must not null the plan")
	}

	var planned svcetcd.EtcdInstanceResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &planned); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	if !planned.Timeouts.Equal(stateModel.Timeouts) {
		t.Errorf("timeouts plan = %v, want the state spelling %v for equivalent durations", planned.Timeouts, stateModel.Timeouts)
	}
}

// TestEtcdInstanceModifyPlanTimeoutsDifferentDuration verifies that a genuinely
// different duration is left to the normal in-place diff.
func TestEtcdInstanceModifyPlanTimeoutsDifferentDuration(t *testing.T) {
	ctx := newEtcdInstanceTestContext(t)
	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := etcdInstanceTestModel()
	stateModel.Timeouts = etcdInstanceTimeoutsValue(map[string]string{"create": "30m", "update": "30m", "delete": "30m"})
	configModel := stateModel
	configModel.Timeouts = etcdInstanceTimeoutsValue(map[string]string{"create": "45m", "update": "30m", "delete": "30m"})
	planModel := configModel

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, planModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: ctx.plan(t, configModel).Raw},
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var planned svcetcd.EtcdInstanceResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &planned); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	create := planned.Timeouts.Object.Attributes()["create"].(types.String).ValueString()
	if create != "45m" {
		t.Errorf("create timeout plan = %q, want the configured 45m", create)
	}
}

// TestEtcdInstanceModifyPlanDestroyRejectsDeletionProtectionTrue verifies a
// destroy plan fails when the prior state records deletion_protection = true.
// Terraform passes a null configuration for destroy plans, so the check can
// only rely on state.
func TestEtcdInstanceModifyPlanDestroyRejectsDeletionProtectionTrue(t *testing.T) {
	ctx := newEtcdInstanceTestContext(t)
	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := etcdInstanceTestModel()
	stateModel.DeletionProtection = types.BoolValue(true)

	plan := ctx.plan(t, stateModel)
	plan.Raw = tftypes.NewValue(plan.Raw.Type(), nil)
	nullConfig := ctx.plan(t, stateModel)
	nullConfig.Raw = tftypes.NewValue(nullConfig.Raw.Type(), nil)

	modifyResp := &resource.ModifyPlanResponse{Plan: plan}
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: nullConfig.Raw},
		Plan:   plan,
		State:  ctx.state(t, stateModel),
	}, modifyResp)
	if !modifyResp.Diagnostics.HasError() {
		t.Fatal("ModifyPlan should fail the destroy plan when state records deletion_protection = true")
	}
	if !strings.Contains(modifyResp.Diagnostics.Errors()[0].Detail(), "please set deletion_protection to `false` to disable deletion protection and then run destroy again") {
		t.Errorf("error detail = %q, want hint to set deletion_protection to false", modifyResp.Diagnostics.Errors()[0].Detail())
	}
}

// TestEtcdInstanceModifyPlanDestroyAllowsDeletionProtectionFalse verifies a
// destroy plan is left alone when the prior state records
// deletion_protection = false.
func TestEtcdInstanceModifyPlanDestroyAllowsDeletionProtectionFalse(t *testing.T) {
	ctx := newEtcdInstanceTestContext(t)
	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := etcdInstanceTestModel()
	stateModel.DeletionProtection = types.BoolValue(false)

	plan := ctx.plan(t, stateModel)
	plan.Raw = tftypes.NewValue(plan.Raw.Type(), nil)
	nullConfig := ctx.plan(t, stateModel)
	nullConfig.Raw = tftypes.NewValue(nullConfig.Raw.Type(), nil)

	modifyResp := &resource.ModifyPlanResponse{Plan: plan}
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: nullConfig.Raw},
		Plan:   plan,
		State:  ctx.state(t, stateModel),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan must not fail the destroy plan when deletion_protection is false: %v", modifyResp.Diagnostics.Errors())
	}
}
