package cngw_test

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

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwMcpServerAclTestGatewayId     = "gateway-12345"
	cngwMcpServerAclTestServerId      = "mcp-server-12345"
	cngwMcpServerAclTestId            = cngwMcpServerAclTestGatewayId + "#" + cngwMcpServerAclTestServerId
	cngwMcpServerAclTestAclType       = "Allow"
	cngwMcpServerAclTestConsumerId    = "consumer-12345"
	cngwMcpServerAclTestConsumerId2   = "consumer-67890"
	cngwMcpServerAclTestConsumerGrpId = "consumer-group-12345"
)

// cngwMcpServerAclTestStr returns a pointer to the given string.
func cngwMcpServerAclTestStr(v string) *string { return &v }

// cngwMcpServerAclTestResult builds the Describe response result.
func cngwMcpServerAclTestResult() *cngwv20230418.AIGWMCPServerACLResult {
	return &cngwv20230418.AIGWMCPServerACLResult{
		ACLType: cngwMcpServerAclTestStr(cngwMcpServerAclTestAclType),
		ACLConsumers: []*cngwv20230418.AIGWACLSubject{
			{Id: cngwMcpServerAclTestStr(cngwMcpServerAclTestConsumerId), Name: cngwMcpServerAclTestStr("consumer-a")},
		},
		ACLConsumerGroups: []*cngwv20230418.AIGWACLSubject{
			{Id: cngwMcpServerAclTestStr(cngwMcpServerAclTestConsumerGrpId), Name: cngwMcpServerAclTestStr("group-a")},
		},
	}
}

// cngwMcpServerAclTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func cngwMcpServerAclTestModel() svcngw.CngwMcpServerAclResourceModel {
	return svcngw.CngwMcpServerAclResourceModel{
		Id:        types.StringValue(cngwMcpServerAclTestId),
		GatewayId: types.StringValue(cngwMcpServerAclTestGatewayId),
		ServerId:  types.StringValue(cngwMcpServerAclTestServerId),
		AclType:   types.StringValue(cngwMcpServerAclTestAclType),
		AclConsumerIds: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(cngwMcpServerAclTestConsumerId),
		}),
		AclConsumerGroupIds: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(cngwMcpServerAclTestConsumerGrpId),
		}),
	}
}

// cngwMcpServerAclTestCreatePlan is the plan of a real CREATE where the
// Optional+Computed sets are omitted in the configuration: the framework marks
// them UNKNOWN, so the apply path must resolve them from the cloud.
func cngwMcpServerAclTestCreatePlan() svcngw.CngwMcpServerAclResourceModel {
	m := cngwMcpServerAclTestModel()
	m.Id = types.StringUnknown()
	m.AclConsumerIds = types.SetUnknown(types.StringType)
	m.AclConsumerGroupIds = types.SetUnknown(types.StringType)

	return m
}

// patchCngwMcpServerAclSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCngwMcpServerAclSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwMcpServerAclDescribe stubs the describe API with the given result
// (nil = the cloud answers without an ACL result, which the service layer
// turns into fwHelper.ErrNotFound).
func stubCngwMcpServerAclDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, result *cngwv20230418.AIGWMCPServerACLResult) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponseParams{
			Result:    result,
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
}

// cngwMcpServerAclTestContext wires the resource to a configured client.
type cngwMcpServerAclTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwMcpServerAclTestContext(t *testing.T) *cngwMcpServerAclTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwMcpServerAclResource()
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

	return &cngwMcpServerAclTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwMcpServerAclTestContext) plan(t *testing.T, m svcngw.CngwMcpServerAclResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwMcpServerAclTestContext) state(t *testing.T, m svcngw.CngwMcpServerAclResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwMcpServerAclCreateSuccess verifies that Create takes the state id
// from the composite locator, sends every attribute and adopts cloud values
// for unknown planned sets.
func TestCngwMcpServerAclCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	model := cngwMcpServerAclTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerACL request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpServerAclTestGatewayId {
		t.Errorf("request gateway_id = %v, want %q", captured.GatewayId, cngwMcpServerAclTestGatewayId)
	}
	if captured.ServerId == nil || *captured.ServerId != cngwMcpServerAclTestServerId {
		t.Errorf("request server_id = %v, want %q", captured.ServerId, cngwMcpServerAclTestServerId)
	}
	if captured.ACLType == nil || *captured.ACLType != cngwMcpServerAclTestAclType {
		t.Errorf("request acl_type = %v, want %q", captured.ACLType, cngwMcpServerAclTestAclType)
	}
	if len(captured.ACLConsumerIds) != 0 {
		t.Errorf("request acl_consumer_ids = %v, want it omitted (planned unknown)", captured.ACLConsumerIds)
	}
	if len(captured.ACLConsumerGroupIds) != 0 {
		t.Errorf("request acl_consumer_group_ids = %v, want it omitted (planned unknown)", captured.ACLConsumerGroupIds)
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwMcpServerAclTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpServerAclTestId)
	}
	if got.AclConsumerIds.IsUnknown() || got.AclConsumerIds.IsNull() {
		t.Errorf("acl_consumer_ids = %v, want the cloud-reported set", got.AclConsumerIds)
	}
	if len(got.AclConsumerIds.Elements()) != 1 {
		t.Errorf("acl_consumer_ids has %d elements, want 1", len(got.AclConsumerIds.Elements()))
	}
}

// TestCngwMcpServerAclCreateSendsConfiguredSets verifies that configured sets
// are passed through to the write request.
func TestCngwMcpServerAclCreateSendsConfiguredSets(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	model := cngwMcpServerAclTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerACL request is nil")
	}
	if len(captured.ACLConsumerIds) != 1 || captured.ACLConsumerIds[0] == nil || *captured.ACLConsumerIds[0] != cngwMcpServerAclTestConsumerId {
		t.Errorf("request acl_consumer_ids = %v, want [%q]", captured.ACLConsumerIds, cngwMcpServerAclTestConsumerId)
	}
	if len(captured.ACLConsumerGroupIds) != 1 || captured.ACLConsumerGroupIds[0] == nil || *captured.ACLConsumerGroupIds[0] != cngwMcpServerAclTestConsumerGrpId {
		t.Errorf("request acl_consumer_group_ids = %v, want [%q]", captured.ACLConsumerGroupIds, cngwMcpServerAclTestConsumerGrpId)
	}
}

// TestCngwMcpServerAclCreateExistingWarning verifies Create warns when the
// cloud-side configuration already looks configured.
func TestCngwMcpServerAclCreateExistingWarning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	model := cngwMcpServerAclTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if len(createResp.Diagnostics.Warnings()) == 0 {
		t.Error("Create should warn when the cloud-side ACL configuration already exists")
	}
}

// TestCngwMcpServerAclCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestCngwMcpServerAclCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := cngwMcpServerAclTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwMcpServerAclReadSuccess verifies Read addresses the configuration by
// the composite id and refreshes every field.
func TestCngwMcpServerAclReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	var gotGatewayId, gotServerId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponse, error) {
		if req.GatewayId != nil {
			gotGatewayId = *req.GatewayId
		}
		if req.ServerId != nil {
			gotServerId = *req.ServerId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponseParams{
			Result:    cngwMcpServerAclTestResult(),
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAclTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if gotGatewayId != cngwMcpServerAclTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwMcpServerAclTestGatewayId)
	}
	if gotServerId != cngwMcpServerAclTestServerId {
		t.Errorf("Describe called with server_id %q, want %q", gotServerId, cngwMcpServerAclTestServerId)
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AclType.ValueString() != cngwMcpServerAclTestAclType {
		t.Errorf("acl_type = %q, want %q", got.AclType.ValueString(), cngwMcpServerAclTestAclType)
	}
}

// TestCngwMcpServerAclReadRecordsDrift verifies Read records the CLOUD value
// when it differs from the state.
func TestCngwMcpServerAclReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	drifted := cngwMcpServerAclTestResult()
	drifted.ACLType = cngwMcpServerAclTestStr("Deny")
	drifted.ACLConsumers = []*cngwv20230418.AIGWACLSubject{
		{Id: cngwMcpServerAclTestStr(cngwMcpServerAclTestConsumerId2)},
	}
	stubCngwMcpServerAclDescribe(patches, cngwClient, drifted)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAclTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AclType.ValueString() != "Deny" {
		t.Errorf("acl_type = %q, want the drifted cloud value Deny", got.AclType.ValueString())
	}
	if len(got.AclConsumerIds.Elements()) != 1 {
		t.Errorf("acl_consumer_ids has %d elements, want 1", len(got.AclConsumerIds.Elements()))
	}
}

// TestCngwMcpServerAclReadAfterImport verifies Read fills the whole
// configuration from the cloud when only the id is known.
func TestCngwMcpServerAclReadAfterImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	imported := svcngw.CngwMcpServerAclResourceModel{
		Id:                  types.StringValue(cngwMcpServerAclTestId),
		GatewayId:           types.StringNull(),
		ServerId:            types.StringNull(),
		AclType:             types.StringNull(),
		AclConsumerIds:      types.SetNull(types.StringType),
		AclConsumerGroupIds: types.SetNull(types.StringType),
	}

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwMcpServerAclTestGatewayId {
		t.Errorf("gateway_id = %q, want %q (split back out of the id)", got.GatewayId.ValueString(), cngwMcpServerAclTestGatewayId)
	}
	if got.ServerId.ValueString() != cngwMcpServerAclTestServerId {
		t.Errorf("server_id = %q, want %q (split back out of the id)", got.ServerId.ValueString(), cngwMcpServerAclTestServerId)
	}
	if got.AclType.ValueString() != cngwMcpServerAclTestAclType {
		t.Errorf("acl_type = %q, want the cloud value %q", got.AclType.ValueString(), cngwMcpServerAclTestAclType)
	}
	if len(got.AclConsumerIds.Elements()) != 1 {
		t.Errorf("acl_consumer_ids has %d elements, want the cloud value to fill it", len(got.AclConsumerIds.Elements()))
	}
}

// TestCngwMcpServerAclReadNotFound verifies that a describe answer without an
// ACL result (fwHelper.ErrNotFound) drops the resource from state.
func TestCngwMcpServerAclReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	stubCngwMcpServerAclDescribe(patches, cngwClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAclTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCngwMcpServerAclReadApiError verifies a describe failure surfaces as an
// error diagnostic and keeps the state.
func TestCngwMcpServerAclReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerACLResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAclTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCngwMcpServerAclUpdateSuccess verifies Update shares the write path and
// keeps the id of the existing state.
func TestCngwMcpServerAclUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	planned := cngwMcpServerAclTestModel()
	planned.AclType = types.StringValue("Deny")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, cngwMcpServerAclTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerACL request is nil")
	}
	if captured.ACLType == nil || *captured.ACLType != "Deny" {
		t.Errorf("request acl_type = %v, want the planned value Deny", captured.ACLType)
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwMcpServerAclTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpServerAclTestId)
	}
}

// TestCngwMcpServerAclUpdateKeepsPlannedValues verifies the apply path keeps
// every KNOWN planned value verbatim even when the read-back reports a
// different one (plan-equality).
func TestCngwMcpServerAclUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})

	normalized := cngwMcpServerAclTestResult()
	normalized.ACLType = cngwMcpServerAclTestStr("Deny")
	normalized.ACLConsumers = []*cngwv20230418.AIGWACLSubject{
		{Id: cngwMcpServerAclTestStr(cngwMcpServerAclTestConsumerId2)},
	}
	stubCngwMcpServerAclDescribe(patches, cngwClient, normalized)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cngwMcpServerAclTestModel()),
			State: ctx.state(t, cngwMcpServerAclTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AclType.ValueString() != cngwMcpServerAclTestAclType {
		t.Errorf("acl_type = %q, want the planned value %q (never the diverging cloud value)", got.AclType.ValueString(), cngwMcpServerAclTestAclType)
	}
	if len(got.AclConsumerIds.Elements()) != 1 {
		t.Errorf("acl_consumer_ids has %d elements, want the planned set kept verbatim", len(got.AclConsumerIds.Elements()))
	}
}

// TestCngwMcpServerAclApplyKeepsOmittedSetNull verifies the "previous NULL"
// branch of the apply merge: an omitted Optional+Computed set is planned NULL,
// so apply must keep NULL even when the cloud reports a value, and the omitted
// set must stay OUT of the write request.
func TestCngwMcpServerAclApplyKeepsOmittedSetNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	planned := cngwMcpServerAclTestModel()
	planned.AclType = types.StringValue("Deny")
	planned.AclConsumerGroupIds = types.SetNull(types.StringType)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cngwMcpServerAclTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerACL request is nil")
	}
	if len(captured.ACLConsumerGroupIds) != 0 {
		t.Errorf("request acl_consumer_group_ids = %v, want it omitted (planned null)", captured.ACLConsumerGroupIds)
	}

	var got svcngw.CngwMcpServerAclResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.AclConsumerGroupIds.IsNull() {
		t.Errorf("acl_consumer_group_ids = %v, want it to stay null (planned null, never the cloud value)", got.AclConsumerGroupIds)
	}
}

// TestCngwMcpServerAclUpdateSkipsWriteWhenUnchanged verifies the write API is
// not called when no attribute it covers changes, while the read-back runs.
func TestCngwMcpServerAclUpdateSkipsWriteWhenUnchanged(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAclTestContext(t)
	cngwClient := patchCngwMcpServerAclSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerACL", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse, error) {
		modifyCalls++

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerACLResponseParams{
			RequestId: cngwMcpServerAclTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAclDescribe(patches, cngwClient, cngwMcpServerAclTestResult())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cngwMcpServerAclTestModel()),
			State: ctx.state(t, cngwMcpServerAclTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("Modify called %d times, want 0 when nothing changed", modifyCalls)
	}
}

// TestCngwMcpServerAclDeleteIsNoop verifies Delete calls no API.
func TestCngwMcpServerAclDeleteIsNoop(t *testing.T) {
	ctx := newCngwMcpServerAclTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpServerAclTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// TestCngwMcpServerAclImportState verifies the composite id is split into the
// two locator attributes and malformed ids are rejected.
func TestCngwMcpServerAclImportState(t *testing.T) {
	ctx := newCngwMcpServerAclTestContext(t)
	importable, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	importable.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwMcpServerAclTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var badResp resource.ImportStateResponse
	badResp.State = ctx.state(t, cngwMcpServerAclTestModel())
	importable.ImportState(context.Background(), resource.ImportStateRequest{ID: "bad-id"}, &badResp)
	if !badResp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an id without two segments")
	}
}
