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
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwConsumerGroupAuthAttachmentTestGatewayId       = "gateway-12345"
	cngwConsumerGroupAuthAttachmentTestResourceType    = "ModelAPI"
	cngwConsumerGroupAuthAttachmentTestResourceId      = "model-api-12345"
	cngwConsumerGroupAuthAttachmentTestConsumerGroupId = "cg-12345"
	cngwConsumerGroupAuthAttachmentTestId              = cngwConsumerGroupAuthAttachmentTestGatewayId + "#" + cngwConsumerGroupAuthAttachmentTestResourceType + "#" + cngwConsumerGroupAuthAttachmentTestResourceId + "#" + cngwConsumerGroupAuthAttachmentTestConsumerGroupId
)

func cngwConsumerGroupAuthAttachmentTestStr(v string) *string { return &v }

func cngwConsumerGroupAuthAttachmentTestUint64(v uint64) *uint64 { return &v }

func cngwConsumerGroupAuthAttachmentTestRuleAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":        types.StringType,
		"priority":    types.Int64Type,
		"weekdays":    types.ListType{ElemType: types.Int64Type},
		"start_time":  types.StringType,
		"end_time":    types.StringType,
		"current_hit": types.BoolType,
	}}
}

func cngwConsumerGroupAuthAttachmentTestAllowedModelAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"model":    types.StringType,
		"provider": types.StringType,
	}}
}

func cngwConsumerGroupAuthAttachmentTestModelTimeWindowAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"model":    types.StringType,
		"provider": types.StringType,
		"enabled":  types.BoolType,
		"rules":    types.ListType{ElemType: cngwConsumerGroupAuthAttachmentTestRuleAttrType()},
	}}
}

func cngwConsumerGroupAuthAttachmentTestTimeWindowAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"enabled": types.BoolType,
		"rules":   types.ListType{ElemType: cngwConsumerGroupAuthAttachmentTestRuleAttrType()},
	}}
}

func cngwConsumerGroupAuthAttachmentTestModelScopeAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"scope_type":         types.StringType,
		"allow_list":         types.ListType{ElemType: types.StringType},
		"mag_refs":           types.ListType{ElemType: types.StringType},
		"allowed_models":     types.ListType{ElemType: cngwConsumerGroupAuthAttachmentTestAllowedModelAttrType()},
		"time_window":        cngwConsumerGroupAuthAttachmentTestTimeWindowAttrType(),
		"model_time_windows": types.ListType{ElemType: cngwConsumerGroupAuthAttachmentTestModelTimeWindowAttrType()},
	}}
}

// cngwConsumerGroupAuthAttachmentTestConsumerGroup builds the parent-level
// describe answer carrying the consumer group under test.
func cngwConsumerGroupAuthAttachmentTestConsumerGroup() *cngwv20230418.CNAPIGwConsumerGroup {
	return &cngwv20230418.CNAPIGwConsumerGroup{
		ConsumerGroupId: cngwConsumerGroupAuthAttachmentTestStr(cngwConsumerGroupAuthAttachmentTestConsumerGroupId),
		Name:            cngwConsumerGroupAuthAttachmentTestStr("tf-example-consumer-group"),
		Status:          cngwConsumerGroupAuthAttachmentTestStr("Enable"),
	}
}

// cngwConsumerGroupAuthAttachmentTestModel builds the terraform model used
// for plan/state, with explicit typed nulls for every unset attribute.
func cngwConsumerGroupAuthAttachmentTestModel() svcngw.CngwConsumerGroupAuthAttachmentResourceModel {
	return svcngw.CngwConsumerGroupAuthAttachmentResourceModel{
		Id:              types.StringValue(cngwConsumerGroupAuthAttachmentTestId),
		GatewayId:       types.StringValue(cngwConsumerGroupAuthAttachmentTestGatewayId),
		ResourceType:    types.StringValue(cngwConsumerGroupAuthAttachmentTestResourceType),
		ResourceId:      types.StringValue(cngwConsumerGroupAuthAttachmentTestResourceId),
		ConsumerGroupId: types.StringValue(cngwConsumerGroupAuthAttachmentTestConsumerGroupId),
		ModelScopes:     types.ListNull(cngwConsumerGroupAuthAttachmentTestModelScopeAttrType()),
	}
}

// patchCngwConsumerGroupAuthAttachmentSdkClient stubs the versioned client
// accessor and returns the mock SDK client.
func patchCngwConsumerGroupAuthAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwConsumerGroupAuthAttachmentDescribe stubs the parent-level consumer
// group list API with the given consumer groups.
func stubCngwConsumerGroupAuthAttachmentDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, groups []*cngwv20230418.CNAPIGwConsumerGroup) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroupList", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerGroupList{
				ConsumerGroups: groups,
				TotalCount:     cngwConsumerGroupAuthAttachmentTestUint64(uint64(len(groups))),
			},
			RequestId: cngwConsumerGroupAuthAttachmentTestStr("fake-request-id"),
		}}, nil
	})
}

// cngwConsumerGroupAuthAttachmentTestContext wires the resource to a
// configured client.
type cngwConsumerGroupAuthAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwConsumerGroupAuthAttachmentTestContext(t *testing.T) *cngwConsumerGroupAuthAttachmentTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwConsumerGroupAuthAttachmentResource()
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

	return &cngwConsumerGroupAuthAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwConsumerGroupAuthAttachmentTestContext) plan(t *testing.T, m svcngw.CngwConsumerGroupAuthAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwConsumerGroupAuthAttachmentTestContext) state(t *testing.T, m svcngw.CngwConsumerGroupAuthAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwConsumerGroupAuthAttachmentCreateSuccess verifies Create sends the
// bind request, composes the parent-first composite id and records the state.
func TestCngwConsumerGroupAuthAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthRequest
	patches.ApplyMethodFunc(cngwClient, "AddCloudNativeAPIGatewayConsumerGroupAuth", func(req *cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthRequest) (*cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthResponse, error) {
		captured = req

		return &cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthResponse{Response: &cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthResponseParams{
			RequestId: cngwConsumerGroupAuthAttachmentTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwConsumerGroupAuthAttachmentDescribe(patches, cngwClient, []*cngwv20230418.CNAPIGwConsumerGroup{cngwConsumerGroupAuthAttachmentTestConsumerGroup()})

	model := cngwConsumerGroupAuthAttachmentTestModel()
	model.Id = types.StringUnknown()
	model.ModelScopes = types.ListValueMust(cngwConsumerGroupAuthAttachmentTestModelScopeAttrType(), []attr.Value{
		types.ObjectValueMust(cngwConsumerGroupAuthAttachmentTestModelScopeAttrType().AttrTypes, map[string]attr.Value{
			"scope_type":         types.StringValue("ALLOWLIST"),
			"allow_list":         types.ListValueMust(types.StringType, []attr.Value{types.StringValue("deepseek-v3")}),
			"mag_refs":           types.ListNull(types.StringType),
			"allowed_models":     types.ListNull(cngwConsumerGroupAuthAttachmentTestAllowedModelAttrType()),
			"time_window":        types.ObjectNull(cngwConsumerGroupAuthAttachmentTestTimeWindowAttrType().AttrTypes),
			"model_time_windows": types.ListNull(cngwConsumerGroupAuthAttachmentTestModelTimeWindowAttrType()),
		}),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddCloudNativeAPIGatewayConsumerGroupAuth request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwConsumerGroupAuthAttachmentTestGatewayId {
		t.Errorf("bind request gateway_id = %v, want %q", captured.GatewayId, cngwConsumerGroupAuthAttachmentTestGatewayId)
	}
	if captured.ResourceType == nil || *captured.ResourceType != cngwConsumerGroupAuthAttachmentTestResourceType {
		t.Errorf("bind request resource_type = %v, want %q", captured.ResourceType, cngwConsumerGroupAuthAttachmentTestResourceType)
	}
	if captured.ResourceId == nil || *captured.ResourceId != cngwConsumerGroupAuthAttachmentTestResourceId {
		t.Errorf("bind request resource_id = %v, want %q", captured.ResourceId, cngwConsumerGroupAuthAttachmentTestResourceId)
	}
	if len(captured.ConsumerGroupIds) != 1 || captured.ConsumerGroupIds[0] == nil || *captured.ConsumerGroupIds[0] != cngwConsumerGroupAuthAttachmentTestConsumerGroupId {
		t.Errorf("bind request consumer_group_ids = %v, want [%q]", captured.ConsumerGroupIds, cngwConsumerGroupAuthAttachmentTestConsumerGroupId)
	}
	if len(captured.ModelScopes) != 1 || captured.ModelScopes[0] == nil || captured.ModelScopes[0].ScopeType == nil || *captured.ModelScopes[0].ScopeType != "ALLOWLIST" {
		t.Errorf("bind request model_scopes = %v, want one ALLOWLIST scope", captured.ModelScopes)
	}

	var got svcngw.CngwConsumerGroupAuthAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwConsumerGroupAuthAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), cngwConsumerGroupAuthAttachmentTestId)
	}
	if got.ConsumerGroupId.ValueString() != cngwConsumerGroupAuthAttachmentTestConsumerGroupId {
		t.Errorf("consumer_group_id = %q, want %q", got.ConsumerGroupId.ValueString(), cngwConsumerGroupAuthAttachmentTestConsumerGroupId)
	}
}

// TestCngwConsumerGroupAuthAttachmentCreateApiError verifies a bind failure
// surfaces as an error diagnostic.
func TestCngwConsumerGroupAuthAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "AddCloudNativeAPIGatewayConsumerGroupAuth", func(req *cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthRequest) (*cngwv20230418.AddCloudNativeAPIGatewayConsumerGroupAuthResponse, error) {
		return nil, fmt.Errorf("add auth failed")
	})

	model := cngwConsumerGroupAuthAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwConsumerGroupAuthAttachmentReadSuccess verifies Read splits the
// composite id into the gateway query and finds the consumer group.
func TestCngwConsumerGroupAuthAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)

	var gotGatewayId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroupList", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse, error) {
		if req.GatewayId != nil {
			gotGatewayId = *req.GatewayId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerGroupList{
				ConsumerGroups: []*cngwv20230418.CNAPIGwConsumerGroup{cngwConsumerGroupAuthAttachmentTestConsumerGroup()},
				TotalCount:     cngwConsumerGroupAuthAttachmentTestUint64(1),
			},
			RequestId: cngwConsumerGroupAuthAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwConsumerGroupAuthAttachmentTestGatewayId {
		t.Errorf("DescribeCloudNativeAPIGatewayConsumerGroupList called with gateway %q, want %q", gotGatewayId, cngwConsumerGroupAuthAttachmentTestGatewayId)
	}

	var got svcngw.CngwConsumerGroupAuthAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ConsumerGroupId.ValueString() != cngwConsumerGroupAuthAttachmentTestConsumerGroupId {
		t.Errorf("consumer_group_id = %q, want %q", got.ConsumerGroupId.ValueString(), cngwConsumerGroupAuthAttachmentTestConsumerGroupId)
	}
}

// TestCngwConsumerGroupAuthAttachmentReadPagination verifies Read pages
// through the consumer group list until it finds the group.
func TestCngwConsumerGroupAuthAttachmentReadPagination(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)

	firstPage := make([]*cngwv20230418.CNAPIGwConsumerGroup, 0, 100)
	for i := 0; i < 100; i++ {
		firstPage = append(firstPage, &cngwv20230418.CNAPIGwConsumerGroup{
			ConsumerGroupId: cngwConsumerGroupAuthAttachmentTestStr(fmt.Sprintf("cg-other-%d", i)),
		})
	}

	callCount := 0
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroupList", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse, error) {
		callCount++
		groups := firstPage
		if callCount > 1 {
			groups = []*cngwv20230418.CNAPIGwConsumerGroup{cngwConsumerGroupAuthAttachmentTestConsumerGroup()}
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerGroupList{
				ConsumerGroups: groups,
				TotalCount:     cngwConsumerGroupAuthAttachmentTestUint64(uint64(len(groups))),
			},
			RequestId: cngwConsumerGroupAuthAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if callCount != 2 {
		t.Errorf("DescribeCloudNativeAPIGatewayConsumerGroupList called %d time(s), want 2 pages", callCount)
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state should be kept when the consumer group is found on the second page")
	}
}

// TestCngwConsumerGroupAuthAttachmentReadNotFound verifies that a describe
// answer without the consumer group drops the resource from state.
func TestCngwConsumerGroupAuthAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)
	stubCngwConsumerGroupAuthAttachmentDescribe(patches, cngwClient, []*cngwv20230418.CNAPIGwConsumerGroup{})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestCngwConsumerGroupAuthAttachmentReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestCngwConsumerGroupAuthAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroupList", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupListResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCngwConsumerGroupAuthAttachmentDeleteSuccess verifies Delete splits the
// composite id into the unbind request.
func TestCngwConsumerGroupAuthAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)
	cngwClient := patchCngwConsumerGroupAuthAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest
	patches.ApplyMethodFunc(cngwClient, "RemoveCloudNativeAPIGatewayConsumerGroupAuth", func(req *cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) (*cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse, error) {
		captured = req

		return &cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse{Response: &cngwv20230418.RemoveCloudNativeAPIGatewayConsumerGroupAuthResponseParams{
			RequestId: cngwConsumerGroupAuthAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwConsumerGroupAuthAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("RemoveCloudNativeAPIGatewayConsumerGroupAuth request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwConsumerGroupAuthAttachmentTestGatewayId {
		t.Errorf("unbind request gateway_id = %v, want %q", captured.GatewayId, cngwConsumerGroupAuthAttachmentTestGatewayId)
	}
	if captured.ResourceType == nil || *captured.ResourceType != cngwConsumerGroupAuthAttachmentTestResourceType {
		t.Errorf("unbind request resource_type = %v, want %q", captured.ResourceType, cngwConsumerGroupAuthAttachmentTestResourceType)
	}
	if captured.ResourceId == nil || *captured.ResourceId != cngwConsumerGroupAuthAttachmentTestResourceId {
		t.Errorf("unbind request resource_id = %v, want %q", captured.ResourceId, cngwConsumerGroupAuthAttachmentTestResourceId)
	}
	if len(captured.ConsumerGroupIds) != 1 || captured.ConsumerGroupIds[0] == nil || *captured.ConsumerGroupIds[0] != cngwConsumerGroupAuthAttachmentTestConsumerGroupId {
		t.Errorf("unbind request consumer_group_ids = %v, want [%q]", captured.ConsumerGroupIds, cngwConsumerGroupAuthAttachmentTestConsumerGroupId)
	}
}

// TestCngwConsumerGroupAuthAttachmentImportState verifies the composite id is
// split into the id and all segment attributes.
func TestCngwConsumerGroupAuthAttachmentImportState(t *testing.T) {
	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwConsumerGroupAuthAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svcngw.CngwConsumerGroupAuthAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwConsumerGroupAuthAttachmentTestGatewayId ||
		got.ResourceType.ValueString() != cngwConsumerGroupAuthAttachmentTestResourceType ||
		got.ResourceId.ValueString() != cngwConsumerGroupAuthAttachmentTestResourceId ||
		got.ConsumerGroupId.ValueString() != cngwConsumerGroupAuthAttachmentTestConsumerGroupId {
		t.Errorf("segments = %q / %q / %q / %q, want %q / %q / %q / %q",
			got.GatewayId.ValueString(), got.ResourceType.ValueString(), got.ResourceId.ValueString(), got.ConsumerGroupId.ValueString(),
			cngwConsumerGroupAuthAttachmentTestGatewayId, cngwConsumerGroupAuthAttachmentTestResourceType, cngwConsumerGroupAuthAttachmentTestResourceId, cngwConsumerGroupAuthAttachmentTestConsumerGroupId)
	}
}

// TestCngwConsumerGroupAuthAttachmentImportStateInvalidId verifies a
// malformed id is rejected instead of producing a half-filled state.
func TestCngwConsumerGroupAuthAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newCngwConsumerGroupAuthAttachmentTestContext(t)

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
		t.Fatal("ImportState should reject an id without all four segments")
	}
}
