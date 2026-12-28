package cetcd_test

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

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

const (
	etcdInstanceTestId            = "etcd-12345"
	etcdInstanceTestName          = "tf-example-etcd"
	etcdInstanceTestRenamedName   = "tf-example-etcd-renamed"
	etcdInstanceTestDescription   = "created by terraform"
	etcdInstanceTestVpcId         = "vpc-12345"
	etcdInstanceTestServiceSubnet = "subnet-service-12345"
	etcdInstanceTestSubnetId      = "subnet-12345"
	etcdInstanceTestVersion       = "v3.5.9"
	etcdInstanceTestNewVersion    = "v3.5.11"
	etcdInstanceTestStatus        = "running"
	etcdInstanceTestEndpoint      = "https://etcd-12345.example:2379"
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
			{Name: etcdInstanceStr("member-0"), Version: etcdInstanceStr(etcdInstanceTestVersion), Zone: etcdInstanceStr("ap-guangzhou-1"), Status: etcdInstanceStr("running")},
		},
	}
}

// etcdInstanceTimeoutsAttrTypes mirrors the timeouts block of the schema.
func etcdInstanceTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// etcdInstanceTestModel builds the terraform model used for plan/state; every
// unset attribute carries an explicit typed null value.
func etcdInstanceTestModel() svcetcd.EtcdInstanceResourceModel {
	chargePrepaidNull := types.ObjectNull(map[string]attr.Type{
		"period":     types.Int64Type,
		"renew_flag": types.StringType,
	})
	advancedSettingsNull := types.ObjectNull(etcdInstanceAdvancedSettingsAttrTypes())

	return svcetcd.EtcdInstanceResourceModel{
		Id: types.StringValue(etcdInstanceTestId),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			etcdInstanceTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
		Name:                   types.StringValue(etcdInstanceTestName),
		Description:            types.StringValue(etcdInstanceTestDescription),
		VpcId:                  types.StringValue(etcdInstanceTestVpcId),
		ServiceSubnetId:        types.StringValue(etcdInstanceTestServiceSubnet),
		SubnetIds:              types.ListValueMust(types.StringType, []attr.Value{types.StringValue(etcdInstanceTestSubnetId)}),
		EtcdVersion:            types.StringValue(etcdInstanceTestVersion),
		Size:                   types.Int64Value(3),
		Cpu:                    types.Int64Null(),
		Mem:                    types.Int64Null(),
		StorageType:            types.StringNull(),
		DiskSize:               types.Int64Null(),
		ChargePrepaid:          chargePrepaidNull,
		ChargeType:             types.StringNull(),
		SecurityGroupIds:       types.SetNull(types.StringType),
		Tags:                   types.SetNull(types.ObjectType{AttrTypes: map[string]attr.Type{"key": types.StringType, "value": types.StringType}}),
		DeletionProtection:     types.BoolValue(true),
		AdvancedSettings:       advancedSettingsNull,
		AutoCompactionSettings: types.ObjectNull(etcdInstanceAutoCompactionAttrTypes()),
		MonitorSettings:        types.ObjectNull(etcdInstanceMonitorSettingsAttrTypes()),
		EnableAuth:             types.BoolNull(),
		EnableDeleteCos:        types.BoolNull(),
		Password:               types.StringNull(),
		Status:                 types.StringNull(),
		Endpoint:               types.StringNull(),
		Members:                types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{"name": types.StringType, "version": types.StringType, "zone": types.StringType, "status": types.StringType}}),
	}
}

func etcdInstanceAutoCompactionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"auto_compaction_mode":      types.StringType,
		"auto_compaction_retention": types.StringType,
	}
}

func etcdInstanceMonitorSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"prometheus_creation_param": types.ObjectType{AttrTypes: map[string]attr.Type{
			"subnet_id":         types.StringType,
			"data_retention":    types.Int64Type,
			"grafana_user_name": types.StringType,
			"grafana_password":  types.StringType,
		}},
		"existed_prometheus_instance_id": types.StringType,
	}
}

func etcdInstanceAdvancedSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"security_settings": types.ObjectType{AttrTypes: map[string]attr.Type{"https": types.BoolType, "client_cert_auth": types.BoolType}},
		"backup_settings": types.ObjectType{AttrTypes: map[string]attr.Type{
			"backup_interval": types.Int64Type, "max_backup_count": types.Int64Type, "user": types.StringType, "password": types.StringType, "cos_bucket_name": types.StringType,
		}},
		"custom_domains": types.StringType,
		"custom_ips":     types.StringType,
	}
}

// etcdInstanceTestUnknownComputed marks the Optional+Computed and Computed
// attributes the framework plans as unknown on a create / update.
func etcdInstanceTestUnknownComputed(m svcetcd.EtcdInstanceResourceModel) svcetcd.EtcdInstanceResourceModel {
	m.Name = types.StringUnknown()
	m.Description = types.StringUnknown()
	m.DeletionProtection = types.BoolUnknown()
	m.Status = types.StringUnknown()
	m.Endpoint = types.StringUnknown()
	m.Members = types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{"name": types.StringType, "version": types.StringType, "zone": types.StringType, "status": types.StringType}})

	return m
}

// assertEtcdInstanceModel asserts the identity and the read-back fields.
func assertEtcdInstanceModel(t *testing.T, m svcetcd.EtcdInstanceResourceModel) {
	t.Helper()

	if m.Id.ValueString() != etcdInstanceTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), etcdInstanceTestId)
	}
	if m.Status.ValueString() != etcdInstanceTestStatus {
		t.Errorf("status = %q, want %q", m.Status.ValueString(), etcdInstanceTestStatus)
	}
	if m.Endpoint.ValueString() != etcdInstanceTestEndpoint {
		t.Errorf("endpoint = %q, want %q", m.Endpoint.ValueString(), etcdInstanceTestEndpoint)
	}
	var members []struct {
		Name    string `tfsdk:"name"`
		Version string `tfsdk:"version"`
		Zone    string `tfsdk:"zone"`
		Status  string `tfsdk:"status"`
	}
	if diags := m.Members.ElementsAs(context.Background(), &members, false); diags.HasError() {
		t.Fatalf("members: %v", diags.Errors())
	}
	if len(members) != 1 || members[0].Name != "member-0" {
		t.Errorf("members = %v, want one member-0", members)
	}
}

// patchEtcdInstanceSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchEtcdInstanceSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cetcdv20220325.Client {
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	return cetcdClient
}

// stubEtcdInstanceDescribe stubs DescribeEtcdInstances to return the given
// items (an empty slice for "not found" / "destroyed").
func stubEtcdInstanceDescribe(patches *gomonkey.Patches, cetcdClient *cetcdv20220325.Client, items []*cetcdv20220325.Etcd) {
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
			Etcds:     items,
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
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

// TestEtcdInstanceMetadataAndSchema verifies the type name and the timeouts block.
func TestEtcdInstanceMetadataAndSchema(t *testing.T) {
	ctx := newEtcdInstanceTestContext(t)

	metadataResp := &resource.MetadataResponse{}
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, metadataResp)
	if metadataResp.TypeName != "tencentcloud_cetcd_etcd_instance" {
		t.Errorf("type name = %q", metadataResp.TypeName)
	}

	timeoutsBlock, ok := ctx.schema.Blocks["timeouts"]
	if !ok {
		t.Fatal("timeouts block is missing")
	}
	if _, ok := timeoutsBlock.(schema.SingleNestedBlock); !ok {
		t.Errorf("timeouts block type = %T, want schema.SingleNestedBlock", timeoutsBlock)
	}
	if _, ok := ctx.schema.Attributes["size"]; !ok {
		t.Error("size attribute is missing")
	}
}

// TestEtcdInstanceCreateSuccess verifies that Create sends the request fields,
// tracks the returned instance id and refreshes the state from the read-back.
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
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{etcdInstanceTestItem()})

	model := etcdInstanceTestUnknownComputed(etcdInstanceTestModel())
	// deletion_protection is explicitly configured in this plan, so it stays a
	// known value and must be sent to the create API.
	model.DeletionProtection = types.BoolValue(true)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdInstance request is nil")
	}
	if captured.ServiceSubnetId == nil || *captured.ServiceSubnetId != etcdInstanceTestServiceSubnet {
		t.Errorf("create request service_subnet_id = %v, want %q", captured.ServiceSubnetId, etcdInstanceTestServiceSubnet)
	}
	if captured.AdvancedSettings != nil {
		t.Error("create request must not build advanced settings when none are configured")
	}
	if captured.VpcId == nil || *captured.VpcId != etcdInstanceTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, etcdInstanceTestVpcId)
	}
	if captured.EtcdVersion == nil || *captured.EtcdVersion != etcdInstanceTestVersion {
		t.Errorf("create request etcd_version = %v, want %q", captured.EtcdVersion, etcdInstanceTestVersion)
	}
	if captured.Size == nil || *captured.Size != 3 {
		t.Errorf("create request size = %v, want 3", captured.Size)
	}
	if len(captured.SubnetIds) != 1 || captured.SubnetIds[0] == nil || *captured.SubnetIds[0] != etcdInstanceTestSubnetId {
		t.Errorf("create request subnet_ids = %v, want [%q]", captured.SubnetIds, etcdInstanceTestSubnetId)
	}
	if captured.DeletionProtection == nil || !*captured.DeletionProtection {
		t.Errorf("create request deletion_protection = %v, want true", captured.DeletionProtection)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertEtcdInstanceModel(t, got)
	if got.Name.ValueString() != etcdInstanceTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), etcdInstanceTestName)
	}
}

// TestEtcdInstanceCreateEmptyId verifies that Create fails loudly when the
// API returns no instance id.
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

// TestEtcdInstanceReadSuccess verifies Read refreshes the read-only fields and
// passes the instance id to the describe request.
func TestEtcdInstanceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
		if len(req.InstanceIds) != 1 || req.InstanceIds[0] == nil {
			t.Error("expected the instance id filter to be passed")
		} else {
			gotInstanceId = *req.InstanceIds[0]
		}

		return &cetcdv20220325.DescribeEtcdInstancesResponse{Response: &cetcdv20220325.DescribeEtcdInstancesResponseParams{
			Etcds:     []*cetcdv20220325.Etcd{etcdInstanceTestItem()},
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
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
}

// TestEtcdInstanceCreateWaitTimeout verifies that an instance which never
// reaches the running status ends the apply with an error once the (short)
// user timeout elapses.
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
	creating := etcdInstanceTestItem()
	creating.Status = etcdInstanceStr("creating")
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{creating})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, etcdInstanceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, etcdInstanceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the instance never reaches the running status")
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

// TestEtcdInstanceReadNotFound verifies that a describe list without the
// tracked instance drops the resource from state (confirmed not-found).
func TestEtcdInstanceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	stubEtcdInstanceDescribe(patches, cetcdClient, nil)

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
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdInstances", func(req *cetcdv20220325.DescribeEtcdInstancesRequest) (*cetcdv20220325.DescribeEtcdInstancesResponse, error) {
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

// TestEtcdInstanceReadDetectsDrift verifies a user-configurable attribute is
// refreshed from the cloud: the cloud now reports a different name and the
// state must record the cloud value.
func TestEtcdInstanceReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)
	drifted := etcdInstanceTestItem()
	drifted.Name = etcdInstanceStr(etcdInstanceTestRenamedName)
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{drifted})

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
}

// TestEtcdInstanceUpdateAttribute verifies that a name change calls only
// ModifyEtcdAttribute with the planned name, keeps the planned value verbatim
// and resolves the unknown Computed values from the read-back.
func TestEtcdInstanceUpdateAttribute(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.ModifyEtcdAttributeRequest
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		captured = req

		return &cetcdv20220325.ModifyEtcdAttributeResponse{Response: &cetcdv20220325.ModifyEtcdAttributeResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	// The read-back reports a name that differs from the plan: a KNOWN planned
	// value must still be written back verbatim.
	normalized := etcdInstanceTestItem()
	normalized.Name = etcdInstanceStr("cloud-normalized-name")
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{normalized})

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

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != etcdInstanceTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), etcdInstanceTestRenamedName)
	}
	if got.Status.ValueString() != etcdInstanceTestStatus {
		t.Errorf("status = %q, want the read-back value %q (planned unknown)", got.Status.ValueString(), etcdInstanceTestStatus)
	}
}

// TestEtcdInstanceUpdateVersionAndSize verifies etcd_version and size changes
// are routed to UpgradeEtcdInstance and ResizeEtcdInstance respectively.
func TestEtcdInstanceUpdateVersionAndSize(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var upgradeReq *cetcdv20220325.UpgradeEtcdInstanceRequest
	var resizeReq *cetcdv20220325.ResizeEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "UpgradeEtcdInstance", func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
		upgradeReq = req

		return &cetcdv20220325.UpgradeEtcdInstanceResponse{Response: &cetcdv20220325.UpgradeEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "ResizeEtcdInstance", func(req *cetcdv20220325.ResizeEtcdInstanceRequest) (*cetcdv20220325.ResizeEtcdInstanceResponse, error) {
		resizeReq = req

		return &cetcdv20220325.ResizeEtcdInstanceResponse{Response: &cetcdv20220325.ResizeEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		t.Error("ModifyEtcdAttribute must not be called for a version/size only change")

		return nil, fmt.Errorf("unexpected call")
	})
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{etcdInstanceTestItem()})

	plannedModel := etcdInstanceTestModel()
	plannedModel.EtcdVersion = types.StringValue(etcdInstanceTestNewVersion)
	plannedModel.Size = types.Int64Value(5)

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

	if upgradeReq == nil || upgradeReq.EtcdVersion == nil || *upgradeReq.EtcdVersion != etcdInstanceTestNewVersion {
		t.Errorf("UpgradeEtcdInstance request = %+v, want etcd_version %q", upgradeReq, etcdInstanceTestNewVersion)
	}
	if resizeReq == nil || resizeReq.Size == nil || *resizeReq.Size != 5 {
		t.Errorf("ResizeEtcdInstance request = %+v, want size 5", resizeReq)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.EtcdVersion.ValueString() != etcdInstanceTestNewVersion || got.Size.ValueInt64() != 5 {
		t.Errorf("state = version %q size %d, want the planned values", got.EtcdVersion.ValueString(), got.Size.ValueInt64())
	}
}

// TestEtcdInstanceUpdateDeletionProtection verifies deletion_protection
// changes are routed to the enable / disable APIs.
func TestEtcdInstanceUpdateDeletionProtection(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	disableCalls := 0
	enableCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		disableCalls++

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "EnableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse, error) {
		enableCalls++

		return &cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	cloud := etcdInstanceTestItem()
	cloud.DeletionProtection = etcdInstanceBool(false)
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{cloud})

	plannedModel := etcdInstanceTestModel()
	plannedModel.DeletionProtection = types.BoolValue(false)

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

	if disableCalls != 1 || enableCalls != 0 {
		t.Errorf("disable called %d time(s), enable called %d time(s), want 1 / 0", disableCalls, enableCalls)
	}

	var got svcetcd.EtcdInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// deletion_protection is a KNOWN planned value (false): it must be kept
	// verbatim, never replaced by the cloud value read back after the call.
	if got.DeletionProtection.ValueBool() {
		t.Errorf("deletion_protection = %v, want the planned false", got.DeletionProtection.ValueBool())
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
	unexpected := func() error {
		writeCalls++

		return fmt.Errorf("the write API must not be called")
	}
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdAttribute", func(req *cetcdv20220325.ModifyEtcdAttributeRequest) (*cetcdv20220325.ModifyEtcdAttributeResponse, error) {
		return nil, unexpected()
	})
	patches.ApplyMethodFunc(cetcdClient, "UpgradeEtcdInstance", func(req *cetcdv20220325.UpgradeEtcdInstanceRequest) (*cetcdv20220325.UpgradeEtcdInstanceResponse, error) {
		return nil, unexpected()
	})
	patches.ApplyMethodFunc(cetcdClient, "ResizeEtcdInstance", func(req *cetcdv20220325.ResizeEtcdInstanceRequest) (*cetcdv20220325.ResizeEtcdInstanceResponse, error) {
		return nil, unexpected()
	})
	patches.ApplyMethodFunc(cetcdClient, "EnableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse, error) {
		return nil, unexpected()
	})
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		return nil, unexpected()
	})
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdConfiguration", func(req *cetcdv20220325.ModifyEtcdConfigurationRequest) (*cetcdv20220325.ModifyEtcdConfigurationResponse, error) {
		return nil, unexpected()
	})
	stubEtcdInstanceDescribe(patches, cetcdClient, []*cetcdv20220325.Etcd{etcdInstanceTestItem()})

	plannedModel := etcdInstanceTestModel()
	// Computed and config-omitted Optional+Computed values are planned unknown
	// whenever the plan changes; an unknown value is NOT a change.
	plannedModel = etcdInstanceTestUnknownComputed(plannedModel)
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

// TestEtcdInstanceDeleteSuccess verifies Delete disables deletion protection
// first, then sends the delete request and waits until the instance is gone.
func TestEtcdInstanceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newEtcdInstanceTestContext(t)
	cetcdClient := patchEtcdInstanceSdkClient(patches, ctx.client)

	var disableReq *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest
	var deleteReq *cetcdv20220325.DeleteEtcdInstanceRequest
	patches.ApplyMethodFunc(cetcdClient, "DisableEtcdInstanceDeletionProtection", func(req *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (*cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse, error) {
		disableReq = req

		return &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse{Response: &cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdInstance", func(req *cetcdv20220325.DeleteEtcdInstanceRequest) (*cetcdv20220325.DeleteEtcdInstanceResponse, error) {
		deleteReq = req

		return &cetcdv20220325.DeleteEtcdInstanceResponse{Response: &cetcdv20220325.DeleteEtcdInstanceResponseParams{
			RequestId: etcdInstanceStr("fake-request-id"),
		}}, nil
	})
	// Empty describe answer = the instance no longer exists = terminal state.
	stubEtcdInstanceDescribe(patches, cetcdClient, nil)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, etcdInstanceTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if disableReq == nil || disableReq.InstanceId == nil || *disableReq.InstanceId != etcdInstanceTestId {
		t.Errorf("disable deletion protection request = %+v, want instance id %q", disableReq, etcdInstanceTestId)
	}
	if deleteReq == nil || deleteReq.InstanceId == nil || *deleteReq.InstanceId != etcdInstanceTestId {
		t.Errorf("delete request = %+v, want instance id %q", deleteReq, etcdInstanceTestId)
	}
}
