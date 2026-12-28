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
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwMcpToolGroupToolAttachmentTestGatewayId = "gateway-12345"
	cngwMcpToolGroupToolAttachmentTestGroupId   = "group-12345"
	cngwMcpToolGroupToolAttachmentTestToolId    = "tool-12345"
	cngwMcpToolGroupToolAttachmentTestId        = cngwMcpToolGroupToolAttachmentTestGatewayId + "#" + cngwMcpToolGroupToolAttachmentTestGroupId + "#" + cngwMcpToolGroupToolAttachmentTestToolId
)

func cngwMcpToolGroupToolAttachmentTestStr(v string) *string { return &v }

func cngwMcpToolGroupToolAttachmentTestItem(toolId string) *cngwv20230418.AIGWGroupToolItem {
	return &cngwv20230418.AIGWGroupToolItem{
		ServerId:    cngwMcpToolGroupToolAttachmentTestStr("server-12345"),
		ToolId:      cngwMcpToolGroupToolAttachmentTestStr(toolId),
		AliasName:   cngwMcpToolGroupToolAttachmentTestStr("tf-example-alias"),
		CreateTime:  cngwMcpToolGroupToolAttachmentTestStr("2024-01-01 00:00:00"),
		Description: cngwMcpToolGroupToolAttachmentTestStr("created by terraform"),
		ServerName:  cngwMcpToolGroupToolAttachmentTestStr("tf-example-server"),
		Status:      cngwMcpToolGroupToolAttachmentTestStr("Enable"),
		ToolName:    cngwMcpToolGroupToolAttachmentTestStr("tf-example-tool"),
	}
}

// cngwMcpToolGroupToolAttachmentTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func cngwMcpToolGroupToolAttachmentTestModel() svcngw.CngwMcpToolGroupToolAttachmentResourceModel {
	return svcngw.CngwMcpToolGroupToolAttachmentResourceModel{
		Id:        types.StringValue(cngwMcpToolGroupToolAttachmentTestId),
		GatewayId: types.StringValue(cngwMcpToolGroupToolAttachmentTestGatewayId),
		GroupId:   types.StringValue(cngwMcpToolGroupToolAttachmentTestGroupId),
		ToolId:    types.StringValue(cngwMcpToolGroupToolAttachmentTestToolId),
	}
}

// patchCngwMcpToolGroupToolAttachmentSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods the test patches next.
func patchCngwMcpToolGroupToolAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwMcpToolGroupToolAttachmentDescribe stubs the group tool list API
// with the given tools.
func stubCngwMcpToolGroupToolAttachmentDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, tools []*cngwv20230418.AIGWGroupToolItem) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroupToolList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponseParams{
			Result: &cngwv20230418.AIGWToolGroupToolListResult{
				DataList:   tools,
				TotalCount: cngwMcpToolGroupToolAttachmentTestUint64(uint64(len(tools))),
			},
			RequestId: cngwMcpToolGroupToolAttachmentTestStr("fake-request-id"),
		}}, nil
	})
}

func cngwMcpToolGroupToolAttachmentTestUint64(v uint64) *uint64 { return &v }

// cngwMcpToolGroupToolAttachmentTestContext wires the resource to a configured
// client.
type cngwMcpToolGroupToolAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwMcpToolGroupToolAttachmentTestContext(t *testing.T) *cngwMcpToolGroupToolAttachmentTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwMcpToolGroupToolAttachmentResource()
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

	return &cngwMcpToolGroupToolAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *cngwMcpToolGroupToolAttachmentTestContext) plan(t *testing.T, m svcngw.CngwMcpToolGroupToolAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwMcpToolGroupToolAttachmentTestContext) state(t *testing.T, m svcngw.CngwMcpToolGroupToolAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwMcpToolGroupToolAttachmentCreateSuccess verifies Create sends the
// bind request, composes the parent-first composite id and reads the binding
// back from the tool list of the group.
func TestCngwMcpToolGroupToolAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest
	patches.ApplyMethodFunc(cngwClient, "AddCloudNativeAPIGatewayToolsToMCPToolGroup", func(request *cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest) (*cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse, error) {
		captured = request

		return &cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse{Response: &cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupToolAttachmentTestBool(true),
			RequestId: cngwMcpToolGroupToolAttachmentTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpToolGroupToolAttachmentDescribe(patches, cngwClient, []*cngwv20230418.AIGWGroupToolItem{
		cngwMcpToolGroupToolAttachmentTestItem(cngwMcpToolGroupToolAttachmentTestToolId),
	})

	model := cngwMcpToolGroupToolAttachmentTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddCloudNativeAPIGatewayToolsToMCPToolGroup request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpToolGroupToolAttachmentTestGatewayId {
		t.Errorf("bind request gateway_id = %v, want %q", captured.GatewayId, cngwMcpToolGroupToolAttachmentTestGatewayId)
	}
	if captured.GroupId == nil || *captured.GroupId != cngwMcpToolGroupToolAttachmentTestGroupId {
		t.Errorf("bind request group_id = %v, want %q", captured.GroupId, cngwMcpToolGroupToolAttachmentTestGroupId)
	}
	if len(captured.ToolIdList) != 1 || captured.ToolIdList[0] == nil || *captured.ToolIdList[0] != cngwMcpToolGroupToolAttachmentTestToolId {
		t.Errorf("bind request tool_id_list = %v, want [%q]", captured.ToolIdList, cngwMcpToolGroupToolAttachmentTestToolId)
	}

	var got svcngw.CngwMcpToolGroupToolAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwMcpToolGroupToolAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), cngwMcpToolGroupToolAttachmentTestId)
	}
}

func cngwMcpToolGroupToolAttachmentTestBool(v bool) *bool { return &v }

// TestCngwMcpToolGroupToolAttachmentCreateApiError verifies a bind failure
// surfaces as an error diagnostic.
func TestCngwMcpToolGroupToolAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "AddCloudNativeAPIGatewayToolsToMCPToolGroup", func(request *cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest) (*cngwv20230418.AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse, error) {
		return nil, fmt.Errorf("add failed")
	})

	model := cngwMcpToolGroupToolAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwMcpToolGroupToolAttachmentReadSuccess verifies Read splits the
// composite id and queries the tool list of the group.
func TestCngwMcpToolGroupToolAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)

	var gotGatewayId, gotGroupId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroupToolList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse, error) {
		if request.GatewayId != nil {
			gotGatewayId = *request.GatewayId
		}
		if request.GroupId != nil {
			gotGroupId = *request.GroupId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponseParams{
			Result: &cngwv20230418.AIGWToolGroupToolListResult{
				DataList:   []*cngwv20230418.AIGWGroupToolItem{cngwMcpToolGroupToolAttachmentTestItem(cngwMcpToolGroupToolAttachmentTestToolId)},
				TotalCount: cngwMcpToolGroupToolAttachmentTestUint64(1),
			},
			RequestId: cngwMcpToolGroupToolAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwMcpToolGroupToolAttachmentTestGatewayId {
		t.Errorf("DescribeCloudNativeAPIGatewayMCPToolGroupToolList called with gateway_id %q, want %q", gotGatewayId, cngwMcpToolGroupToolAttachmentTestGatewayId)
	}
	if gotGroupId != cngwMcpToolGroupToolAttachmentTestGroupId {
		t.Errorf("DescribeCloudNativeAPIGatewayMCPToolGroupToolList called with group_id %q, want %q", gotGroupId, cngwMcpToolGroupToolAttachmentTestGroupId)
	}

	var got svcngw.CngwMcpToolGroupToolAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ToolId.ValueString() != cngwMcpToolGroupToolAttachmentTestToolId {
		t.Errorf("tool_id = %q, want %q", got.ToolId.ValueString(), cngwMcpToolGroupToolAttachmentTestToolId)
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state should not be removed when the binding is present")
	}
}

// TestCngwMcpToolGroupToolAttachmentReadPagination verifies the built-in
// pagination loop of the describe service method drives Limit/Offset and
// collects every page.
func TestCngwMcpToolGroupToolAttachmentReadPagination(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)

	fullPage := make([]*cngwv20230418.AIGWGroupToolItem, 100)
	for i := range fullPage {
		fullPage[i] = cngwMcpToolGroupToolAttachmentTestItem(fmt.Sprintf("tool-page1-%d", i))
	}
	lastPage := []*cngwv20230418.AIGWGroupToolItem{
		cngwMcpToolGroupToolAttachmentTestItem(cngwMcpToolGroupToolAttachmentTestToolId),
	}

	callCount := 0
	var offsets []uint64
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroupToolList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse, error) {
		callCount++
		if request.Offset != nil {
			offsets = append(offsets, *request.Offset)
		}

		page := lastPage
		if callCount == 1 {
			page = fullPage
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponseParams{
			Result: &cngwv20230418.AIGWToolGroupToolListResult{
				DataList:   page,
				TotalCount: cngwMcpToolGroupToolAttachmentTestUint64(uint64(len(page))),
			},
			RequestId: cngwMcpToolGroupToolAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if callCount != 2 {
		t.Errorf("DescribeCloudNativeAPIGatewayMCPToolGroupToolList call count = %d, want 2 pages", callCount)
	}
	if len(offsets) != 2 || offsets[0] != 0 || offsets[1] != 100 {
		t.Errorf("pagination offsets = %v, want [0 100]", offsets)
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state should not be removed when the tool is on the last page")
	}
}

// TestCngwMcpToolGroupToolAttachmentReadNotFound verifies that a tool list
// without the tool drops the resource from state.
func TestCngwMcpToolGroupToolAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)
	stubCngwMcpToolGroupToolAttachmentDescribe(patches, cngwClient, []*cngwv20230418.AIGWGroupToolItem{
		cngwMcpToolGroupToolAttachmentTestItem("tool-other"),
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestCngwMcpToolGroupToolAttachmentReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestCngwMcpToolGroupToolAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPToolGroupToolList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCngwMcpToolGroupToolAttachmentDeleteSuccess verifies Delete splits the
// composite id into the unbind request.
func TestCngwMcpToolGroupToolAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest
	patches.ApplyMethodFunc(cngwClient, "RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup", func(request *cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest) (*cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse, error) {
		captured = request

		return &cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse{Response: &cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponseParams{
			Result:    cngwMcpToolGroupToolAttachmentTestBool(true),
			RequestId: cngwMcpToolGroupToolAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpToolGroupToolAttachmentTestGatewayId {
		t.Errorf("unbind request gateway_id = %v, want %q", captured.GatewayId, cngwMcpToolGroupToolAttachmentTestGatewayId)
	}
	if captured.GroupId == nil || *captured.GroupId != cngwMcpToolGroupToolAttachmentTestGroupId {
		t.Errorf("unbind request group_id = %v, want %q", captured.GroupId, cngwMcpToolGroupToolAttachmentTestGroupId)
	}
	if len(captured.ToolIdList) != 1 || captured.ToolIdList[0] == nil || *captured.ToolIdList[0] != cngwMcpToolGroupToolAttachmentTestToolId {
		t.Errorf("unbind request tool_id_list = %v, want [%q]", captured.ToolIdList, cngwMcpToolGroupToolAttachmentTestToolId)
	}
}

// TestCngwMcpToolGroupToolAttachmentDeleteApiError verifies a remove failure
// surfaces as an error diagnostic.
func TestCngwMcpToolGroupToolAttachmentDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)
	cngwClient := patchCngwMcpToolGroupToolAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup", func(request *cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest) (*cngwv20230418.RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse, error) {
		return nil, fmt.Errorf("remove failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpToolGroupToolAttachmentTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestCngwMcpToolGroupToolAttachmentImportState verifies the composite id is
// split into the id and all three segment attributes.
func TestCngwMcpToolGroupToolAttachmentImportState(t *testing.T) {
	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwMcpToolGroupToolAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpToolGroupToolAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwMcpToolGroupToolAttachmentTestGatewayId ||
		got.GroupId.ValueString() != cngwMcpToolGroupToolAttachmentTestGroupId ||
		got.ToolId.ValueString() != cngwMcpToolGroupToolAttachmentTestToolId {
		t.Errorf("segments = %q / %q / %q, want %q / %q / %q",
			got.GatewayId.ValueString(), got.GroupId.ValueString(), got.ToolId.ValueString(),
			cngwMcpToolGroupToolAttachmentTestGatewayId, cngwMcpToolGroupToolAttachmentTestGroupId, cngwMcpToolGroupToolAttachmentTestToolId)
	}
}

// TestCngwMcpToolGroupToolAttachmentImportStateInvalidId verifies a malformed
// id is rejected instead of producing a half-filled state.
func TestCngwMcpToolGroupToolAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newCngwMcpToolGroupToolAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "only-one-segment"}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an id without all three segments")
	}
}
