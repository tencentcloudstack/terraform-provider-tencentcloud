package cngw_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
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
	cngwMcpToolGroupTestGatewayId      = "gateway-12345"
	cngwMcpToolGroupTestGroupId        = "group-12345"
	cngwMcpToolGroupTestId             = cngwMcpToolGroupTestGatewayId + "#" + cngwMcpToolGroupTestGroupId
	cngwMcpToolGroupTestName           = "tf-example-mcp-tool-group"
	cngwMcpToolGroupTestDisplayName    = "tf-example-mcp-tool-group"
	cngwMcpToolGroupTestRenamedName    = "tf-example-mcp-tool-group-renamed"
	cngwMcpToolGroupTestNormalizedName = "tf-example-mcp-tool-group-normalized"
	cngwMcpToolGroupTestDescription    = "created by terraform"
)

// cngwMcpToolGroupTestStr returns a pointer to the given string.
func cngwMcpToolGroupTestStr(v string) *string { return &v }

// cngwMcpToolGroupTestUint64 returns a pointer to the given uint64.
func cngwMcpToolGroupTestUint64(v uint64) *uint64 { return &v }

// cngwMcpToolGroupTestBool returns a pointer to the given bool.
func cngwMcpToolGroupTestBool(v bool) *bool { return &v }

// cngwMcpToolGroupTestItem builds the Describe response item.
func cngwMcpToolGroupTestItem() *cngwv20230418.AIGWToolGroup {
	return &cngwv20230418.AIGWToolGroup{
		GroupId:          cngwMcpToolGroupTestStr(cngwMcpToolGroupTestGroupId),
		Name:             cngwMcpToolGroupTestStr(cngwMcpToolGroupTestName),
		DisplayName:      cngwMcpToolGroupTestStr(cngwMcpToolGroupTestDisplayName),
		ConflictStrategy: cngwMcpToolGroupTestStr("AutoPrefix"),
		Description:      cngwMcpToolGroupTestStr(cngwMcpToolGroupTestDescription),
		ToolCountLimit:   cngwMcpToolGroupTestUint64(100),
		MCPEndpoint:      cngwMcpToolGroupTestStr("https://example.com/mcp"),
		Status:           cngwMcpToolGroupTestStr("Online"),
		CreateTime:       cngwMcpToolGroupTestStr("2026-01-01 00:00:00"),
		UpdateTime:       cngwMcpToolGroupTestStr("2026-01-01 00:00:00"),
	}
}

// cngwMcpToolGroupTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit typed value.
func cngwMcpToolGroupTestModel() svcngw.CngwMcpToolGroupResourceModel {
	return svcngw.CngwMcpToolGroupResourceModel{
		Id:               types.StringValue(cngwMcpToolGroupTestId),
		GroupId:          types.StringValue(cngwMcpToolGroupTestGroupId),
		GatewayId:        types.StringValue(cngwMcpToolGroupTestGatewayId),
		Name:             types.StringValue(cngwMcpToolGroupTestName),
		DisplayName:      types.StringValue(cngwMcpToolGroupTestDisplayName),
		ConflictStrategy: types.StringValue("AutoPrefix"),
		Description:      types.StringValue(cngwMcpToolGroupTestDescription),
		ToolCountLimit:   types.Int64Value(100),
	}
}

// cngwMcpToolGroupTestUnknownComputed marks the config-omitted
// Optional+Computed attributes unknown, the way the framework plans them.
func cngwMcpToolGroupTestUnknownComputed(m svcngw.CngwMcpToolGroupResourceModel) svcngw.CngwMcpToolGroupResourceModel {
	m.ConflictStrategy = types.StringUnknown()
	m.Description = types.StringUnknown()
	m.ToolCountLimit = types.Int64Unknown()

	return m
}

// patchCngwMcpToolGroupSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCngwMcpToolGroupSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwMcpToolGroupTestContext wires the resource to a configured client.
type cngwMcpToolGroupTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwMcpToolGroupTestContext(t *testing.T) *cngwMcpToolGroupTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwMcpToolGroupResource()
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

	return &cngwMcpToolGroupTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwMcpToolGroupTestContext) plan(t *testing.T, m svcngw.CngwMcpToolGroupResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwMcpToolGroupTestContext) state(t *testing.T, m svcngw.CngwMcpToolGroupResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwMcpToolGroupCreateSuccess verifies that Create sends all request
// fields, tracks the returned group id and refreshes the state.
func TestCngwMcpToolGroupCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result: &cngwv20230418.CNAPIGwCreateCommonResult{
				ID:      cngwMcpToolGroupTestStr(cngwMcpToolGroupTestGroupId),
				Success: cngwMcpToolGroupTestBool(true),
			},
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupTestItem(),
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwMcpToolGroupTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayMCPToolGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpToolGroupTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwMcpToolGroupTestGatewayId)
	}

	if captured.Name == nil || *captured.Name != cngwMcpToolGroupTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwMcpToolGroupTestName)
	}

	if captured.DisplayName == nil || *captured.DisplayName != cngwMcpToolGroupTestDisplayName {
		t.Errorf("create request display_name = %v, want %q", captured.DisplayName, cngwMcpToolGroupTestDisplayName)
	}

	if captured.ConflictStrategy == nil || *captured.ConflictStrategy != "AutoPrefix" {
		t.Errorf("create request conflict_strategy = %v, want AutoPrefix", captured.ConflictStrategy)
	}

	if captured.Description == nil || *captured.Description != cngwMcpToolGroupTestDescription {
		t.Errorf("create request description = %v, want %q", captured.Description, cngwMcpToolGroupTestDescription)
	}

	if captured.ToolCountLimit == nil || *captured.ToolCountLimit != 100 {
		t.Errorf("create request tool_count_limit = %v, want 100", captured.ToolCountLimit)
	}

	var got svcngw.CngwMcpToolGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwMcpToolGroupTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpToolGroupTestId)
	}

	if got.GroupId.ValueString() != cngwMcpToolGroupTestGroupId {
		t.Errorf("group_id = %q, want %q", got.GroupId.ValueString(), cngwMcpToolGroupTestGroupId)
	}

	if got.Name.ValueString() != cngwMcpToolGroupTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwMcpToolGroupTestName)
	}
}

// TestCngwMcpToolGroupCreateUnknownComputed verifies that unknown computed
// attributes adopt the cloud read-back values and never leak into state.
func TestCngwMcpToolGroupCreateUnknownComputed(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result: &cngwv20230418.CNAPIGwCreateCommonResult{
				ID:      cngwMcpToolGroupTestStr(cngwMcpToolGroupTestGroupId),
				Success: cngwMcpToolGroupTestBool(true),
			},
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupTestItem(),
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwMcpToolGroupTestUnknownComputed(cngwMcpToolGroupTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpToolGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.ConflictStrategy.IsUnknown() {
		t.Error("conflict_strategy is still unknown after create")
	}

	if got.ConflictStrategy.ValueString() != "AutoPrefix" {
		t.Errorf("conflict_strategy = %q, want AutoPrefix", got.ConflictStrategy.ValueString())
	}

	if got.Description.IsUnknown() {
		t.Error("description is still unknown after create")
	}

	if got.ToolCountLimit.IsUnknown() {
		t.Error("tool_count_limit is still unknown after create")
	}

	if got.ToolCountLimit.ValueInt64() != 100 {
		t.Errorf("tool_count_limit = %d, want 100", got.ToolCountLimit.ValueInt64())
	}
}

// TestCngwMcpToolGroupCreateEmptyId verifies that Create fails loudly when the
// API returns no group id.
func TestCngwMcpToolGroupCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    &cngwv20230418.CNAPIGwCreateCommonResult{},
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwMcpToolGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty group id")
	}
}

// TestCngwMcpToolGroupCreateApiError verifies API failures surface as errors.
func TestCngwMcpToolGroupCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwMcpToolGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwMcpToolGroupReadSuccess verifies Read refreshes the leaf fields.
func TestCngwMcpToolGroupReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	var gotGatewayId string
	var gotGroupId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		gotGatewayId = *req.GatewayId
		gotGroupId = *req.GroupId

		item := cngwMcpToolGroupTestItem()
		item.DisplayName = cngwMcpToolGroupTestStr(cngwMcpToolGroupTestNormalizedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    item,
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwMcpToolGroupTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwMcpToolGroupTestGatewayId)
	}

	if gotGroupId != cngwMcpToolGroupTestGroupId {
		t.Errorf("Describe called with group_id %q, want %q", gotGroupId, cngwMcpToolGroupTestGroupId)
	}

	var got svcngw.CngwMcpToolGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.DisplayName.ValueString() != cngwMcpToolGroupTestNormalizedName {
		t.Errorf("display_name = %q, want the cloud value %q", got.DisplayName.ValueString(), cngwMcpToolGroupTestNormalizedName)
	}
}

// TestCngwMcpToolGroupReadNotFound verifies that a nil describe result drops
// the resource from state (confirmed not-found).
func TestCngwMcpToolGroupReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the MCP tool group is confirmed gone")
	}
}

// TestCngwMcpToolGroupReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestCngwMcpToolGroupReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwMcpToolGroupUpdateSuccess verifies Update sends the PLANNED value
// to the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN computed values from the read-back.
func TestCngwMcpToolGroupUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupTestBool(true),
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		normalized := cngwMcpToolGroupTestItem()
		normalized.DisplayName = cngwMcpToolGroupTestStr(cngwMcpToolGroupTestNormalizedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    normalized,
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwMcpToolGroupTestModel()
	plannedModel.DisplayName = types.StringValue(cngwMcpToolGroupTestRenamedName)
	plannedModel.ConflictStrategy = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwMcpToolGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPToolGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpToolGroupTestGatewayId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwMcpToolGroupTestGatewayId)
	}

	if captured.GroupId == nil || *captured.GroupId != cngwMcpToolGroupTestGroupId {
		t.Errorf("update request group_id = %v, want %q", captured.GroupId, cngwMcpToolGroupTestGroupId)
	}

	if captured.DisplayName == nil || *captured.DisplayName != cngwMcpToolGroupTestRenamedName {
		t.Errorf("update request display_name = %v, want the planned %q", captured.DisplayName, cngwMcpToolGroupTestRenamedName)
	}

	var got svcngw.CngwMcpToolGroupResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.DisplayName.ValueString() != cngwMcpToolGroupTestRenamedName {
		t.Errorf("display_name = %q, want the planned value %q (never the diverging cloud value)", got.DisplayName.ValueString(), cngwMcpToolGroupTestRenamedName)
	}

	if got.ConflictStrategy.IsUnknown() {
		t.Error("conflict_strategy is still unknown after update")
	}

	if got.ConflictStrategy.ValueString() != "AutoPrefix" {
		t.Errorf("conflict_strategy = %q, want AutoPrefix", got.ConflictStrategy.ValueString())
	}
}

// TestCngwMcpToolGroupUpdateNoChange verifies that a plan which differs from
// the state only in unknown computed values calls NO write API.
func TestCngwMcpToolGroupUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupTestItem(),
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwMcpToolGroupTestModel()
	plannedModel.ConflictStrategy = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpToolGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwMcpToolGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewayMCPToolGroup was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwMcpToolGroupDeleteSuccess verifies Delete sends the delete request
// with the tracked gateway id and group id.
func TestCngwMcpToolGroupDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupTestContext(t)
	cngwClient := patchCngwMcpToolGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayMCPToolGroupRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayMCPToolGroup", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayMCPToolGroupRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayMCPToolGroupResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayMCPToolGroupResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupTestBool(true),
			RequestId: cngwMcpToolGroupTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpToolGroupTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayMCPToolGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpToolGroupTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwMcpToolGroupTestGatewayId)
	}

	if captured.GroupId == nil || *captured.GroupId != cngwMcpToolGroupTestGroupId {
		t.Errorf("delete request group_id = %v, want %q", captured.GroupId, cngwMcpToolGroupTestGroupId)
	}
}
