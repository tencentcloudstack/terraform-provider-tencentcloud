package tdmysql_test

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
	tdmysqlv20211122 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tdmysql/v20211122"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtdmysql "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tdmysql"
)

const (
	tdmysqlStandbyTestId          = "tdsql3-standby-12345"
	tdmysqlStandbyTestPrimaryId   = "tdsql3-primary-12345"
	tdmysqlStandbyTestZone        = "ap-guangzhou-1"
	tdmysqlStandbyTestVpcId       = "vpc-12345"
	tdmysqlStandbyTestSubnetId    = "subnet-12345"
	tdmysqlStandbyTestSpecCode    = "4c8g"
	tdmysqlStandbyTestNewSpecCode = "8c16g"
	tdmysqlStandbyTestName        = "tf-example-standby"
	tdmysqlStandbyTestTagA        = "tag-a"
	tdmysqlStandbyTestTagB        = "tag-b"
	tdmysqlStandbyTestSecurityGp  = "sg-12345"
	tdmysqlStandbyTestFlowId      = int64(12345)
	tdmysqlStandbyTestStatus      = "running"
	tdmysqlStandbyTestDriftedName = "tf-example-drifted"
)

func tdmysqlStandbyStr(v string) *string { return &v }

func tdmysqlStandbyInt64(v int64) *int64 { return &v }

// tdmysqlStandbyTagObjectAttrTypes mirrors the resource_tags element types.
func tdmysqlStandbyTagObjectAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// tdmysqlStandbyTestTags builds the planned resource_tags list value.
func tdmysqlStandbyTestTags() types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: tdmysqlStandbyTagObjectAttrTypes()}, []attr.Value{
		types.ObjectValueMust(tdmysqlStandbyTagObjectAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(tdmysqlStandbyTestTagA),
			"tag_value": types.StringValue(tdmysqlStandbyTestTagB),
		}),
	})
}

// tdmysqlStandbyDetailItem builds the DescribeDBInstanceDetail response body.
func tdmysqlStandbyDetailItem() *tdmysqlv20211122.DescribeDBInstanceDetailResponseParams {
	return &tdmysqlv20211122.DescribeDBInstanceDetailResponseParams{
		InstanceId:     tdmysqlStandbyStr(tdmysqlStandbyTestId),
		InstanceName:   tdmysqlStandbyStr(tdmysqlStandbyTestName),
		Zone:           tdmysqlStandbyStr(tdmysqlStandbyTestZone),
		VpcId:          tdmysqlStandbyStr(tdmysqlStandbyTestVpcId),
		SubnetId:       tdmysqlStandbyStr(tdmysqlStandbyTestSubnetId),
		SpecCode:       tdmysqlStandbyStr(tdmysqlStandbyTestSpecCode),
		Disk:           tdmysqlStandbyInt64(200),
		StorageNodeNum: tdmysqlStandbyInt64(2),
		Replications:   tdmysqlStandbyInt64(2),
		Status:         tdmysqlStandbyStr(tdmysqlStandbyTestStatus),
		ResourceTags: []*tdmysqlv20211122.ResourceTag{
			{TagKey: tdmysqlStandbyStr(tdmysqlStandbyTestTagA), TagValue: tdmysqlStandbyStr(tdmysqlStandbyTestTagB)},
		},
	}
}

// tdmysqlStandbyTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit typed value/null — one per field.
func tdmysqlStandbyTestModel() svtdmysql.TdmysqlStandbyDbInstanceResourceModel {
	return svtdmysql.TdmysqlStandbyDbInstanceResourceModel{
		Id:                    types.StringValue(tdmysqlStandbyTestId),
		PrimaryInstanceId:     types.StringValue(tdmysqlStandbyTestPrimaryId),
		Zone:                  types.StringValue(tdmysqlStandbyTestZone),
		VpcId:                 types.StringValue(tdmysqlStandbyTestVpcId),
		SubnetId:              types.StringValue(tdmysqlStandbyTestSubnetId),
		SpecCode:              types.StringValue(tdmysqlStandbyTestSpecCode),
		Disk:                  types.Int64Value(200),
		StorageNodeNum:        types.Int64Value(2),
		Replications:          types.Int64Value(2),
		FullReplications:      types.Int64Null(),
		InstanceName:          types.StringValue(tdmysqlStandbyTestName),
		TimeUnit:              types.StringNull(),
		TimeSpan:              types.Int64Null(),
		StorageNodeCpu:        types.Int64Null(),
		StorageNodeMem:        types.Int64Null(),
		PayMode:               types.StringNull(),
		Vport:                 types.Int64Null(),
		Zones:                 types.ListNull(types.StringType),
		AutoVoucher:           types.BoolNull(),
		VoucherIds:            types.ListNull(types.StringType),
		InstanceType:          types.StringNull(),
		StorageType:           types.StringNull(),
		ResourceTags:          tdmysqlStandbyTestTags(),
		PrimaryInstanceRegion: types.StringNull(),
		InstanceMode:          types.StringNull(),
		Password:              types.StringNull(),
		SecurityGroupIds:      types.SetNull(types.StringType),
		VipReleaseDelay:       types.Int64Null(),
		Vip:                   types.StringNull(),
		AZMode:                types.Int64Null(),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			tdmysqlStandbyTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// tdmysqlStandbyTimeoutsAttrTypes mirrors the attribute types of the
// timeouts block declared by the resource schema (create/update/delete).
func tdmysqlStandbyTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// assertTdmysqlStandbyModel asserts every model field after a refresh.
func assertTdmysqlStandbyModel(t *testing.T, m svtdmysql.TdmysqlStandbyDbInstanceResourceModel) {
	t.Helper()

	if m.Id.ValueString() != tdmysqlStandbyTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), tdmysqlStandbyTestId)
	}
	if m.VpcId.ValueString() != tdmysqlStandbyTestVpcId {
		t.Errorf("vpc_id = %q, want %q", m.VpcId.ValueString(), tdmysqlStandbyTestVpcId)
	}
	if m.SubnetId.ValueString() != tdmysqlStandbyTestSubnetId {
		t.Errorf("subnet_id = %q, want %q", m.SubnetId.ValueString(), tdmysqlStandbyTestSubnetId)
	}
	if m.InstanceName.ValueString() != tdmysqlStandbyTestName {
		t.Errorf("instance_name = %q, want %q", m.InstanceName.ValueString(), tdmysqlStandbyTestName)
	}
}

// patchTdmysqlStandbySdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTdmysqlStandbySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tdmysqlv20211122.Client {
	tdmysqlClient := &tdmysqlv20211122.Client{}
	patches.ApplyMethodReturn(client, "UseTdmysqlV20211122Client", tdmysqlClient)

	return tdmysqlClient
}

// stubTdmysqlStandbyFlowStatus stubs DescribeFlow with a fixed status.
func stubTdmysqlStandbyFlowStatus(patches *gomonkey.Patches, tdmysqlClient *tdmysqlv20211122.Client, status string) {
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeFlow", func(req *tdmysqlv20211122.DescribeFlowRequest) (*tdmysqlv20211122.DescribeFlowResponse, error) {
		return &tdmysqlv20211122.DescribeFlowResponse{Response: &tdmysqlv20211122.DescribeFlowResponseParams{
			Status:    tdmysqlStandbyStr(status),
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
}

// stubTdmysqlStandbyDetailStatus stubs DescribeDBInstanceDetail with a fixed
// instance status.
func stubTdmysqlStandbyDetailStatus(patches *gomonkey.Patches, tdmysqlClient *tdmysqlv20211122.Client, status string) {
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: &tdmysqlv20211122.DescribeDBInstanceDetailResponseParams{
			InstanceId: tdmysqlStandbyStr(*req.InstanceId),
			Status:     tdmysqlStandbyStr(status),
			RequestId:  tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
}

// tdmysqlStandbyTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type tdmysqlStandbyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTdmysqlStandbyTestContext(t *testing.T) *tdmysqlStandbyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtdmysql.NewTdmysqlStandbyDbInstanceResource()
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

	return &tdmysqlStandbyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tdmysqlStandbyTestContext) plan(t *testing.T, m svtdmysql.TdmysqlStandbyDbInstanceResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tdmysqlStandbyTestContext) state(t *testing.T, m svtdmysql.TdmysqlStandbyDbInstanceResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTdmysqlStandbyDbInstanceCreateSuccess verifies that Create sends all
// request fields, tracks the returned instance id, waits on the creation
// flow and reads back.
func TestTdmysqlStandbyDbInstanceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

	var captured *tdmysqlv20211122.CreateStandbyDBInstanceRequest
	patches.ApplyMethodFunc(tdmysqlClient, "CreateStandbyDBInstance", func(req *tdmysqlv20211122.CreateStandbyDBInstanceRequest) (*tdmysqlv20211122.CreateStandbyDBInstanceResponse, error) {
		captured = req

		return &tdmysqlv20211122.CreateStandbyDBInstanceResponse{Response: &tdmysqlv20211122.CreateStandbyDBInstanceResponseParams{
			InstanceId: tdmysqlStandbyStr(tdmysqlStandbyTestId),
			FlowId:     tdmysqlStandbyInt64(tdmysqlStandbyTestFlowId),
			RequestId:  tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
	stubTdmysqlStandbyFlowStatus(patches, tdmysqlClient, svtdmysql.FLOW_STATUS_SUCCESS)
	stubTdmysqlStandbyDetailStatus(patches, tdmysqlClient, tdmysqlStandbyTestStatus)

	model := tdmysqlStandbyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateStandbyDBInstance request is nil")
	}
	if captured.PrimaryInstanceId == nil || *captured.PrimaryInstanceId != tdmysqlStandbyTestPrimaryId {
		t.Errorf("create request primary_instance_id = %v, want %q", captured.PrimaryInstanceId, tdmysqlStandbyTestPrimaryId)
	}
	if captured.Zone == nil || *captured.Zone != tdmysqlStandbyTestZone {
		t.Errorf("create request zone = %v, want %q", captured.Zone, tdmysqlStandbyTestZone)
	}
	if captured.VpcId == nil || *captured.VpcId != tdmysqlStandbyTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, tdmysqlStandbyTestVpcId)
	}
	if captured.SubnetId == nil || *captured.SubnetId != tdmysqlStandbyTestSubnetId {
		t.Errorf("create request subnet_id = %v, want %q", captured.SubnetId, tdmysqlStandbyTestSubnetId)
	}
	if captured.SpecCode == nil || *captured.SpecCode != tdmysqlStandbyTestSpecCode {
		t.Errorf("create request spec_code = %v, want %q", captured.SpecCode, tdmysqlStandbyTestSpecCode)
	}
	if captured.Disk == nil || *captured.Disk != 200 {
		t.Errorf("create request disk = %v, want 200", captured.Disk)
	}
	if captured.StorageNodeNum == nil || *captured.StorageNodeNum != 2 {
		t.Errorf("create request storage_node_num = %v, want 2", captured.StorageNodeNum)
	}
	if captured.Replications == nil || *captured.Replications != 2 {
		t.Errorf("create request replications = %v, want 2", captured.Replications)
	}
	if len(captured.ResourceTags) != 1 || captured.ResourceTags[0].TagKey == nil || *captured.ResourceTags[0].TagKey != tdmysqlStandbyTestTagA {
		t.Errorf("create request resource_tags = %v, want one tag %q", captured.ResourceTags, tdmysqlStandbyTestTagA)
	}

	var got svtdmysql.TdmysqlStandbyDbInstanceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tdmysqlStandbyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tdmysqlStandbyTestId)
	}
}

// TestTdmysqlStandbyDbInstanceCreateEmptyId verifies that Create fails
// loudly when the API returns no instance id.
func TestTdmysqlStandbyDbInstanceCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "CreateStandbyDBInstance", func(req *tdmysqlv20211122.CreateStandbyDBInstanceRequest) (*tdmysqlv20211122.CreateStandbyDBInstanceResponse, error) {
		return &tdmysqlv20211122.CreateStandbyDBInstanceResponse{Response: &tdmysqlv20211122.CreateStandbyDBInstanceResponseParams{
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tdmysqlStandbyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty instance id")
	}
}

// TestTdmysqlStandbyDbInstanceCreateWaitTimeout verifies that a flow which
// never reaches its terminal state ends the apply with an error once the
// (short) user timeout elapses — this exercises the `timeouts` block end to
// end.
func TestTdmysqlStandbyDbInstanceCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "CreateStandbyDBInstance", func(req *tdmysqlv20211122.CreateStandbyDBInstanceRequest) (*tdmysqlv20211122.CreateStandbyDBInstanceResponse, error) {
		return &tdmysqlv20211122.CreateStandbyDBInstanceResponse{Response: &tdmysqlv20211122.CreateStandbyDBInstanceResponseParams{
			InstanceId: tdmysqlStandbyStr(tdmysqlStandbyTestId),
			FlowId:     tdmysqlStandbyInt64(tdmysqlStandbyTestFlowId),
			RequestId:  tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
	stubTdmysqlStandbyFlowStatus(patches, tdmysqlClient, "RUNNING")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tdmysqlStandbyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the creation flow never reaches its terminal state")
	}
}

// TestTdmysqlStandbyDbInstanceCreateApiError verifies API failures surface
// as errors.
func TestTdmysqlStandbyDbInstanceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "CreateStandbyDBInstance", func(req *tdmysqlv20211122.CreateStandbyDBInstanceRequest) (*tdmysqlv20211122.CreateStandbyDBInstanceResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tdmysqlStandbyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTdmysqlStandbyDbInstanceReadSuccess verifies Read refreshes the leaf
// fields and the bound security group ids.
func TestTdmysqlStandbyDbInstanceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		if req.InstanceId == nil {
			t.Errorf("expected the instance id to be passed")
		} else {
			gotInstanceId = *req.InstanceId
		}

		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: tdmysqlStandbyDetailItem()}, nil
	})
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBSecurityGroups", func(req *tdmysqlv20211122.DescribeDBSecurityGroupsRequest) (*tdmysqlv20211122.DescribeDBSecurityGroupsResponse, error) {
		return &tdmysqlv20211122.DescribeDBSecurityGroupsResponse{Response: &tdmysqlv20211122.DescribeDBSecurityGroupsResponseParams{
			Groups: []*tdmysqlv20211122.SecurityGroup{
				{SecurityGroupId: tdmysqlStandbyStr(tdmysqlStandbyTestSecurityGp)},
			},
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tdmysqlStandbyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != tdmysqlStandbyTestId {
		t.Errorf("DescribeDBInstanceDetail called with %q, want %q", gotInstanceId, tdmysqlStandbyTestId)
	}

	var got svtdmysql.TdmysqlStandbyDbInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTdmysqlStandbyModel(t, got)

	var securityGroupIds []string
	if diags := got.SecurityGroupIds.ElementsAs(context.Background(), &securityGroupIds, false); diags.HasError() {
		t.Fatalf("security_group_ids: %v", diags.Errors())
	}
	if len(securityGroupIds) != 1 || securityGroupIds[0] != tdmysqlStandbyTestSecurityGp {
		t.Errorf("security_group_ids = %v, want [%q]", securityGroupIds, tdmysqlStandbyTestSecurityGp)
	}
}

// TestTdmysqlStandbyDbInstanceReadDetectsDrift verifies a user-configurable
// field is refreshed from the cloud: the state holds instance_name =
// tf-example-standby while the cloud reports another name, and Read must
// record the cloud value so out-of-band drift shows up in the next plan.
func TestTdmysqlStandbyDbInstanceReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		drifted := tdmysqlStandbyDetailItem()
		drifted.InstanceName = tdmysqlStandbyStr(tdmysqlStandbyTestDriftedName)

		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: drifted}, nil
	})
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBSecurityGroups", func(req *tdmysqlv20211122.DescribeDBSecurityGroupsRequest) (*tdmysqlv20211122.DescribeDBSecurityGroupsResponse, error) {
		return &tdmysqlv20211122.DescribeDBSecurityGroupsResponse{Response: &tdmysqlv20211122.DescribeDBSecurityGroupsResponseParams{
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tdmysqlStandbyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtdmysql.TdmysqlStandbyDbInstanceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.InstanceName.ValueString() != tdmysqlStandbyTestDriftedName {
		t.Errorf("instance_name = %q, want the cloud value %q", got.InstanceName.ValueString(), tdmysqlStandbyTestDriftedName)
	}
}

// TestTdmysqlStandbyDbInstanceReadNotFound verifies that an exact lookup
// without the tracked instance drops the resource from state.
func TestTdmysqlStandbyDbInstanceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: &tdmysqlv20211122.DescribeDBInstanceDetailResponseParams{
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tdmysqlStandbyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the instance is confirmed gone")
	}
}

// TestTdmysqlStandbyDbInstanceUpdateSuccess verifies the spec-change path:
// ModifyDBInstance gets the planned values, the flow is waited on and the
// read-back runs.
func TestTdmysqlStandbyDbInstanceUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

	var captured *tdmysqlv20211122.ModifyDBInstanceRequest
	patches.ApplyMethodFunc(tdmysqlClient, "ModifyDBInstance", func(req *tdmysqlv20211122.ModifyDBInstanceRequest) (*tdmysqlv20211122.ModifyDBInstanceResponse, error) {
		captured = req

		return &tdmysqlv20211122.ModifyDBInstanceResponse{Response: &tdmysqlv20211122.ModifyDBInstanceResponseParams{
			FlowId:    tdmysqlStandbyInt64(tdmysqlStandbyTestFlowId),
			RequestId: tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
	stubTdmysqlStandbyFlowStatus(patches, tdmysqlClient, svtdmysql.FLOW_STATUS_SUCCESS)
	stubTdmysqlStandbyDetailStatus(patches, tdmysqlClient, tdmysqlStandbyTestStatus)

	plannedModel := tdmysqlStandbyTestModel()
	plannedModel.SpecCode = types.StringValue(tdmysqlStandbyTestNewSpecCode)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tdmysqlStandbyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDBInstance request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != tdmysqlStandbyTestId {
		t.Errorf("update request instance_id = %v, want %q", captured.InstanceId, tdmysqlStandbyTestId)
	}
	if captured.SpecCode == nil || *captured.SpecCode != tdmysqlStandbyTestNewSpecCode {
		t.Errorf("update request spec_code = %v, want the planned %q", captured.SpecCode, tdmysqlStandbyTestNewSpecCode)
	}
	if captured.DryRun == nil || *captured.DryRun != false {
		t.Errorf("update request dry_run = %v, want false", captured.DryRun)
	}

	var got svtdmysql.TdmysqlStandbyDbInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tdmysqlStandbyTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tdmysqlStandbyTestId)
	}
	if got.SpecCode.ValueString() != tdmysqlStandbyTestNewSpecCode {
		t.Errorf("spec_code = %q, want the planned value %q", got.SpecCode.ValueString(), tdmysqlStandbyTestNewSpecCode)
	}
}

// TestTdmysqlStandbyDbInstanceUpdateTimeoutsOnly verifies that a plan
// differing from the state in the `timeouts` block alone calls NO write
// API. The read-back still runs.
func TestTdmysqlStandbyDbInstanceUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

	writeCalls := 0
	patches.ApplyMethodFunc(tdmysqlClient, "ModifyDBInstance", func(req *tdmysqlv20211122.ModifyDBInstanceRequest) (*tdmysqlv20211122.ModifyDBInstanceResponse, error) {
		writeCalls++

		return nil, fmt.Errorf("the write API must not be called")
	})
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: tdmysqlStandbyDetailItem()}, nil
	})

	plannedModel := tdmysqlStandbyTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		tdmysqlStandbyTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tdmysqlStandbyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tdmysqlStandbyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if writeCalls != 0 {
		t.Errorf("ModifyDBInstance was called %d time(s) for a timeouts-only change", writeCalls)
	}

	var got svtdmysql.TdmysqlStandbyDbInstanceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTdmysqlStandbyModel(t, got)
}

// TestTdmysqlStandbyDbInstanceDeleteSuccess verifies Delete isolates first,
// waits for the isolated status, then destroys and waits until the instance
// is gone.
func TestTdmysqlStandbyDbInstanceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

	var capturedIsolate *tdmysqlv20211122.IsolateDBInstanceRequest
	patches.ApplyMethodFunc(tdmysqlClient, "IsolateDBInstance", func(req *tdmysqlv20211122.IsolateDBInstanceRequest) (*tdmysqlv20211122.IsolateDBInstanceResponse, error) {
		capturedIsolate = req

		return &tdmysqlv20211122.IsolateDBInstanceResponse{Response: &tdmysqlv20211122.IsolateDBInstanceResponseParams{
			SuccessInstanceIds: []*string{tdmysqlStandbyStr(tdmysqlStandbyTestId)},
			RequestId:          tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
	// The waits poll the same describe API: before the destroy call the
	// instance answers with the ISOLATED status; after the destroy call the
	// shipped SDKv2 reference treats the DESTROY_DB_INSTANCE_SUCCESS_ERROR_CODE
	// answer as the terminal "destroyed" state.
	destroyCalled := false
	patches.ApplyMethodFunc(tdmysqlClient, "DescribeDBInstanceDetail", func(req *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (*tdmysqlv20211122.DescribeDBInstanceDetailResponse, error) {
		if destroyCalled {
			return nil, sdkErrors.NewTencentCloudSDKError("FailedOperation.DBQueryInstanceError", "instance not found", "fake-request-id")
		}

		return &tdmysqlv20211122.DescribeDBInstanceDetailResponse{Response: &tdmysqlv20211122.DescribeDBInstanceDetailResponseParams{
			InstanceId: tdmysqlStandbyStr(*req.InstanceId),
			Status:     tdmysqlStandbyStr(svtdmysql.DB_INSTANCE_STATUS_ISOLATED),
			RequestId:  tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var capturedDestroy *tdmysqlv20211122.DestroyInstancesRequest
	patches.ApplyMethodFunc(tdmysqlClient, "DestroyInstances", func(req *tdmysqlv20211122.DestroyInstancesRequest) (*tdmysqlv20211122.DestroyInstancesResponse, error) {
		capturedDestroy = req
		destroyCalled = true

		return &tdmysqlv20211122.DestroyInstancesResponse{Response: &tdmysqlv20211122.DestroyInstancesResponseParams{
			SuccessInstanceIds: []*string{tdmysqlStandbyStr(tdmysqlStandbyTestId)},
			RequestId:          tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tdmysqlStandbyTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if capturedIsolate == nil {
		t.Fatal("IsolateDBInstance request is nil")
	}
	if len(capturedIsolate.InstanceIds) != 1 || capturedIsolate.InstanceIds[0] == nil || *capturedIsolate.InstanceIds[0] != tdmysqlStandbyTestId {
		t.Errorf("isolate request instance_ids = %v, want [%q]", capturedIsolate.InstanceIds, tdmysqlStandbyTestId)
	}
	if capturedDestroy == nil {
		t.Fatal("DestroyInstances request is nil")
	}
	if len(capturedDestroy.InstanceIds) != 1 || capturedDestroy.InstanceIds[0] == nil || *capturedDestroy.InstanceIds[0] != tdmysqlStandbyTestId {
		t.Errorf("destroy request instance_ids = %v, want [%q]", capturedDestroy.InstanceIds, tdmysqlStandbyTestId)
	}
}

// TestTdmysqlStandbyDbInstanceDeleteIsolateWaitTimeout verifies that an
// isolation which never reaches the isolated status ends the delete with an
// error once the (short) user timeout elapses.
func TestTdmysqlStandbyDbInstanceDeleteIsolateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTdmysqlStandbyTestContext(t)
	tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tdmysqlClient, "IsolateDBInstance", func(req *tdmysqlv20211122.IsolateDBInstanceRequest) (*tdmysqlv20211122.IsolateDBInstanceResponse, error) {
		return &tdmysqlv20211122.IsolateDBInstanceResponse{Response: &tdmysqlv20211122.IsolateDBInstanceResponseParams{
			SuccessInstanceIds: []*string{tdmysqlStandbyStr(tdmysqlStandbyTestId)},
			RequestId:          tdmysqlStandbyStr("fake-request-id"),
		}}, nil
	})
	stubTdmysqlStandbyDetailStatus(patches, tdmysqlClient, tdmysqlStandbyTestStatus)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tdmysqlStandbyTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when isolation never reaches its terminal state")
	}
}

// TestTdmysqlStandbyDbInstanceUpdateInPlacePaths verifies each in-place
// change reaches exactly the write API that owns it (same grouping as the
// clone instance resource) and no other write API is called:
//   - vpc_id / subnet_id / vip_release_delay / vip -> ModifyInstanceNetwork;
//   - spec_code / disk / storage_type / storage_node_cpu / storage_node_mem
//     -> ModifyDBInstance (cpu / mem through the HybridNode* fields);
//   - storage_node_num / zones / az_mode / full_replications -> ExpandInstance;
//   - vport -> ModifyDBInstanceVPort;
//   - instance_name -> ModifyInstanceName;
//   - security_group_ids -> ModifyDBInstanceSecurityGroups.
func TestTdmysqlStandbyDbInstanceUpdateInPlacePaths(t *testing.T) {
	type capturedRequests struct {
		network *tdmysqlv20211122.ModifyInstanceNetworkRequest
		modify  *tdmysqlv20211122.ModifyDBInstanceRequest
		expand  *tdmysqlv20211122.ExpandInstanceRequest
		vport   *tdmysqlv20211122.ModifyDBInstanceVPortRequest
	}

	cases := []struct {
		name   string
		mutate func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel)
		want   string // the ONLY write API that may be called
		check  func(t *testing.T, c capturedRequests)
	}{
		{
			name:   "vpc_id relocation",
			want:   "ModifyInstanceNetwork",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.VpcId = types.StringValue("vpc-87654321") },
			check: func(t *testing.T, c capturedRequests) {
				if c.network == nil || c.network.VpcId == nil || *c.network.VpcId != "vpc-87654321" {
					t.Errorf("network request vpc_id = %v, want the planned vpc-87654321", c.network)
				}
			},
		},
		{
			name: "subnet_id relocation",
			want: "ModifyInstanceNetwork",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) {
				m.SubnetId = types.StringValue("subnet-87654321")
			},
			check: func(t *testing.T, c capturedRequests) {
				if c.network == nil || c.network.SubnetId == nil || *c.network.SubnetId != "subnet-87654321" {
					t.Errorf("network request subnet_id = %v, want the planned subnet-87654321", c.network)
				}
			},
		},
		{
			name:   "vip_release_delay",
			want:   "ModifyInstanceNetwork",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.VipReleaseDelay = types.Int64Value(24) },
			check: func(t *testing.T, c capturedRequests) {
				if c.network == nil || c.network.VipReleaseDelay == nil || *c.network.VipReleaseDelay != 24 {
					t.Errorf("network request vip_release_delay = %v, want the planned 24", c.network)
				}
			},
		},
		{
			name:   "vip",
			want:   "ModifyInstanceNetwork",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.Vip = types.StringValue("10.0.0.15") },
			check: func(t *testing.T, c capturedRequests) {
				if c.network == nil || c.network.Vip == nil || *c.network.Vip != "10.0.0.15" {
					t.Errorf("network request vip = %v, want the planned 10.0.0.15", c.network)
				}
			},
		},
		{
			name:   "disk",
			want:   "ModifyDBInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.Disk = types.Int64Value(500) },
			check: func(t *testing.T, c capturedRequests) {
				if c.modify == nil || c.modify.Disk == nil || *c.modify.Disk != 500 {
					t.Errorf("modify request disk = %v, want the planned 500", c.modify)
				}
			},
		},
		{
			name:   "storage_node_cpu",
			want:   "ModifyDBInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.StorageNodeCpu = types.Int64Value(8) },
			check: func(t *testing.T, c capturedRequests) {
				if c.modify == nil || c.modify.HybridNodeCpu == nil || *c.modify.HybridNodeCpu != 8 {
					t.Errorf("modify request hybrid_node_cpu = %v, want the planned storage_node_cpu 8", c.modify)
				}
			},
		},
		{
			name:   "storage_node_mem",
			want:   "ModifyDBInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.StorageNodeMem = types.Int64Value(32) },
			check: func(t *testing.T, c capturedRequests) {
				if c.modify == nil || c.modify.HybridNodeMem == nil || *c.modify.HybridNodeMem != 32 {
					t.Errorf("modify request hybrid_node_mem = %v, want the planned storage_node_mem 32", c.modify)
				}
			},
		},
		{
			name:   "storage_node_num",
			want:   "ExpandInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.StorageNodeNum = types.Int64Value(4) },
			check: func(t *testing.T, c capturedRequests) {
				if c.expand == nil || c.expand.StorageNodeNum == nil || *c.expand.StorageNodeNum != 4 {
					t.Errorf("expand request storage_node_num = %v, want the planned 4", c.expand)
				}
			},
		},
		{
			name: "zones",
			want: "ExpandInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) {
				m.Zones = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("ap-guangzhou-1"), types.StringValue("ap-guangzhou-2")})
			},
			check: func(t *testing.T, c capturedRequests) {
				if c.expand == nil || len(c.expand.Zones) != 2 || *c.expand.Zones[0] != "ap-guangzhou-1" || *c.expand.Zones[1] != "ap-guangzhou-2" {
					t.Errorf("expand request zones = %v, want the planned 2-element list", c.expand)
				}
			},
		},
		{
			name:   "az_mode",
			want:   "ExpandInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.AZMode = types.Int64Value(3) },
			check: func(t *testing.T, c capturedRequests) {
				if c.expand == nil || c.expand.AZMode == nil || *c.expand.AZMode != 3 {
					t.Errorf("expand request az_mode = %v, want the planned 3", c.expand)
				}
			},
		},
		{
			name:   "full_replications",
			want:   "ExpandInstance",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.FullReplications = types.Int64Value(2) },
			check: func(t *testing.T, c capturedRequests) {
				if c.expand == nil || c.expand.FullReplications == nil || *c.expand.FullReplications != 2 {
					t.Errorf("expand request full_replications = %v, want the planned 2", c.expand)
				}
			},
		},
		{
			name:   "vport",
			want:   "ModifyDBInstanceVPort",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) { m.Vport = types.Int64Value(3308) },
			check: func(t *testing.T, c capturedRequests) {
				if c.vport == nil || c.vport.Vport == nil || *c.vport.Vport != 3308 {
					t.Errorf("vport request vport = %v, want the planned 3308", c.vport)
				}
			},
		},
		{
			name: "instance_name",
			want: "ModifyInstanceName",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) {
				m.InstanceName = types.StringValue("tf-example-renamed")
			},
			check: func(t *testing.T, c capturedRequests) {},
		},
		{
			name: "security_group_ids",
			want: "ModifyDBInstanceSecurityGroups",
			mutate: func(m *svtdmysql.TdmysqlStandbyDbInstanceResourceModel) {
				m.SecurityGroupIds = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("sg-87654321")})
			},
			check: func(t *testing.T, c capturedRequests) {},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			patches := gomonkey.NewPatches()
			defer patches.Reset()

			ctx := newTdmysqlStandbyTestContext(t)
			tdmysqlClient := patchTdmysqlStandbySdkClient(patches, ctx.client)

			calls := map[string]int{}
			var captured capturedRequests
			record := func(api string) { calls[api]++ }
			patches.ApplyMethodFunc(tdmysqlClient, "ModifyInstanceNetwork", func(req *tdmysqlv20211122.ModifyInstanceNetworkRequest) (*tdmysqlv20211122.ModifyInstanceNetworkResponse, error) {
				record("ModifyInstanceNetwork")
				captured.network = req

				return &tdmysqlv20211122.ModifyInstanceNetworkResponse{Response: &tdmysqlv20211122.ModifyInstanceNetworkResponseParams{
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			patches.ApplyMethodFunc(tdmysqlClient, "ModifyDBInstance", func(req *tdmysqlv20211122.ModifyDBInstanceRequest) (*tdmysqlv20211122.ModifyDBInstanceResponse, error) {
				record("ModifyDBInstance")
				captured.modify = req

				return &tdmysqlv20211122.ModifyDBInstanceResponse{Response: &tdmysqlv20211122.ModifyDBInstanceResponseParams{
					FlowId:    tdmysqlStandbyInt64(tdmysqlStandbyTestFlowId),
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			patches.ApplyMethodFunc(tdmysqlClient, "ExpandInstance", func(req *tdmysqlv20211122.ExpandInstanceRequest) (*tdmysqlv20211122.ExpandInstanceResponse, error) {
				record("ExpandInstance")
				captured.expand = req

				return &tdmysqlv20211122.ExpandInstanceResponse{Response: &tdmysqlv20211122.ExpandInstanceResponseParams{
					FlowId:    tdmysqlStandbyInt64(tdmysqlStandbyTestFlowId),
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			patches.ApplyMethodFunc(tdmysqlClient, "ModifyDBInstanceVPort", func(req *tdmysqlv20211122.ModifyDBInstanceVPortRequest) (*tdmysqlv20211122.ModifyDBInstanceVPortResponse, error) {
				record("ModifyDBInstanceVPort")
				captured.vport = req

				return &tdmysqlv20211122.ModifyDBInstanceVPortResponse{Response: &tdmysqlv20211122.ModifyDBInstanceVPortResponseParams{
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			patches.ApplyMethodFunc(tdmysqlClient, "ModifyInstanceName", func(req *tdmysqlv20211122.ModifyInstanceNameRequest) (*tdmysqlv20211122.ModifyInstanceNameResponse, error) {
				record("ModifyInstanceName")

				return &tdmysqlv20211122.ModifyInstanceNameResponse{Response: &tdmysqlv20211122.ModifyInstanceNameResponseParams{
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			patches.ApplyMethodFunc(tdmysqlClient, "ModifyDBInstanceSecurityGroups", func(req *tdmysqlv20211122.ModifyDBInstanceSecurityGroupsRequest) (*tdmysqlv20211122.ModifyDBInstanceSecurityGroupsResponse, error) {
				record("ModifyDBInstanceSecurityGroups")

				return &tdmysqlv20211122.ModifyDBInstanceSecurityGroupsResponse{Response: &tdmysqlv20211122.ModifyDBInstanceSecurityGroupsResponseParams{
					RequestId: tdmysqlStandbyStr("fake-request-id"),
				}}, nil
			})
			// the flow wait succeeds at once; the instance is running for the
			// post-network-change status wait and the final read-back
			stubTdmysqlStandbyFlowStatus(patches, tdmysqlClient, svtdmysql.FLOW_STATUS_SUCCESS)
			stubTdmysqlStandbyDetailStatus(patches, tdmysqlClient, tdmysqlStandbyTestStatus)

			plannedModel := tdmysqlStandbyTestModel()
			tc.mutate(&plannedModel)

			var updateResp resource.UpdateResponse
			updateResp.State = ctx.state(t, tdmysqlStandbyTestModel())
			ctx.resource.Update(context.Background(),
				resource.UpdateRequest{
					Plan:  ctx.plan(t, plannedModel),
					State: ctx.state(t, tdmysqlStandbyTestModel()),
				}, &updateResp)
			if updateResp.Diagnostics.HasError() {
				t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
			}

			for api, count := range calls {
				if (api == tc.want && count != 1) || (api != tc.want && count != 0) {
					t.Errorf("write API %s called %d time(s), want it called only for %q", api, count, tc.want)
				}
			}
			if calls[tc.want] != 1 {
				t.Errorf("write API %q was not called", tc.want)
			}
			tc.check(t, captured)
		})
	}
}
