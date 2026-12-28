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
	cngwAigwResourceConsumerAttachmentTestGatewayId    = "gateway-12345"
	cngwAigwResourceConsumerAttachmentTestResourceType = "ModelAPI"
	cngwAigwResourceConsumerAttachmentTestResourceId   = "resource-12345"
	cngwAigwResourceConsumerAttachmentTestConsumerId   = "consumer-12345"
	cngwAigwResourceConsumerAttachmentTestId           = "gateway-12345#ModelAPI#resource-12345#consumer-12345"
)

// cngwAigwResourceConsumerAttachmentTestStr returns a pointer to the given
// string.
func cngwAigwResourceConsumerAttachmentTestStr(v string) *string { return &v }

// cngwAigwResourceConsumerAttachmentTestConsumer builds the describe response
// item representing the authorized consumer.
func cngwAigwResourceConsumerAttachmentTestConsumer() *cngwv20230418.CNAPIGwConsumer {
	return &cngwv20230418.CNAPIGwConsumer{
		ConsumerId: cngwAigwResourceConsumerAttachmentTestStr(cngwAigwResourceConsumerAttachmentTestConsumerId),
		Name:       cngwAigwResourceConsumerAttachmentTestStr("tf-example-consumer"),
	}
}

// cngwAigwResourceConsumerAttachmentTestModelScopeAttrTypes mirrors the
// ModelScopes element type.
func cngwAigwResourceConsumerAttachmentTestModelScopeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"scope_type": types.StringType,
		"allow_list": types.ListType{ElemType: types.StringType},
		"mag_refs":   types.ListType{ElemType: types.StringType},
		"allowed_models": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
			"model":    types.StringType,
			"provider": types.StringType,
		}}},
		"time_window": types.ObjectType{AttrTypes: map[string]attr.Type{
			"enabled": types.BoolType,
			"rules": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"name":        types.StringType,
				"priority":    types.Int64Type,
				"weekdays":    types.ListType{ElemType: types.Int64Type},
				"start_time":  types.StringType,
				"end_time":    types.StringType,
				"current_hit": types.BoolType,
			}}},
		}},
		"model_time_windows": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
			"model":    types.StringType,
			"provider": types.StringType,
			"enabled":  types.BoolType,
			"rules": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"name":        types.StringType,
				"priority":    types.Int64Type,
				"weekdays":    types.ListType{ElemType: types.Int64Type},
				"start_time":  types.StringType,
				"end_time":    types.StringType,
				"current_hit": types.BoolType,
			}}},
		}}},
	}
}

// cngwAigwResourceConsumerAttachmentTestModel builds the terraform model used
// for plan/state. Every unset attribute carries an explicit typed null value.
func cngwAigwResourceConsumerAttachmentTestModel() svcngw.CngwAigwResourceConsumerAttachmentResourceModel {
	return svcngw.CngwAigwResourceConsumerAttachmentResourceModel{
		Id:           types.StringValue(cngwAigwResourceConsumerAttachmentTestId),
		GatewayId:    types.StringValue(cngwAigwResourceConsumerAttachmentTestGatewayId),
		ResourceType: types.StringValue(cngwAigwResourceConsumerAttachmentTestResourceType),
		ResourceId:   types.StringValue(cngwAigwResourceConsumerAttachmentTestResourceId),
		ConsumerId:   types.StringValue(cngwAigwResourceConsumerAttachmentTestConsumerId),
		ModelScopes:  types.ListNull(types.ObjectType{AttrTypes: cngwAigwResourceConsumerAttachmentTestModelScopeAttrTypes()}),
	}
}

// cngwAigwResourceConsumerAttachmentTestModelWithScope builds a model that
// carries one configured model scope covering every nested attribute.
func cngwAigwResourceConsumerAttachmentTestModelWithScope() svcngw.CngwAigwResourceConsumerAttachmentResourceModel {
	model := cngwAigwResourceConsumerAttachmentTestModel()
	ruleAttrTypes := map[string]attr.Type{
		"name":        types.StringType,
		"priority":    types.Int64Type,
		"weekdays":    types.ListType{ElemType: types.Int64Type},
		"start_time":  types.StringType,
		"end_time":    types.StringType,
		"current_hit": types.BoolType,
	}
	ruleType := types.ObjectType{AttrTypes: ruleAttrTypes}
	rule := types.ObjectValueMust(ruleAttrTypes, map[string]attr.Value{
		"name":        types.StringValue("work"),
		"priority":    types.Int64Value(100),
		"weekdays":    types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1), types.Int64Value(7)}),
		"start_time":  types.StringValue("09:00"),
		"end_time":    types.StringValue("18:00"),
		"current_hit": types.BoolValue(true),
	})
	rules := types.ListValueMust(ruleType, []attr.Value{rule})

	allowedModelType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"model":    types.StringType,
		"provider": types.StringType,
	}}
	allowedModels := types.ListValueMust(allowedModelType, []attr.Value{
		types.ObjectValueMust(allowedModelType.AttrTypes, map[string]attr.Value{
			"model":    types.StringValue("deepseek-v4"),
			"provider": types.StringValue("deepseek"),
		}),
	})

	timeWindowType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"enabled": types.BoolType,
		"rules":   types.ListType{ElemType: ruleType},
	}}
	timeWindow := types.ObjectValueMust(timeWindowType.AttrTypes, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"rules":   rules,
	})

	modelTimeWindowType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"model":    types.StringType,
		"provider": types.StringType,
		"enabled":  types.BoolType,
		"rules":    types.ListType{ElemType: ruleType},
	}}
	modelTimeWindows := types.ListValueMust(modelTimeWindowType, []attr.Value{
		types.ObjectValueMust(modelTimeWindowType.AttrTypes, map[string]attr.Value{
			"model":    types.StringValue("deepseek-v4"),
			"provider": types.StringValue("deepseek"),
			"enabled":  types.BoolValue(true),
			"rules":    rules,
		}),
	})

	scopeAttrTypes := cngwAigwResourceConsumerAttachmentTestModelScopeAttrTypes()
	scope := types.ObjectValueMust(scopeAttrTypes, map[string]attr.Value{
		"scope_type":         types.StringValue("ALL"),
		"allow_list":         types.ListValueMust(types.StringType, []attr.Value{types.StringValue("deepseek-v4")}),
		"mag_refs":           types.ListValueMust(types.StringType, []attr.Value{types.StringValue("mag-12345")}),
		"allowed_models":     allowedModels,
		"time_window":        timeWindow,
		"model_time_windows": modelTimeWindows,
	})
	model.ModelScopes = types.ListValueMust(types.ObjectType{AttrTypes: scopeAttrTypes}, []attr.Value{scope})

	return model
}

// patchCngwAigwResourceConsumerAttachmentSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods the test patches
// next.
func patchCngwAigwResourceConsumerAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwAigwResourceConsumerAttachmentDescribe stubs the parent-level
// consumer list API with the given consumers.
func stubCngwAigwResourceConsumerAttachmentDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, consumers []*cngwv20230418.CNAPIGwConsumer) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerList{
				TotalCount: cngwAigwResourceConsumerAttachmentTestUint64(uint64(len(consumers))),
				Consumers:  consumers,
			},
			RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
		}}, nil
	})
}

// cngwAigwResourceConsumerAttachmentTestUint64 returns a pointer to the given uint64.
func cngwAigwResourceConsumerAttachmentTestUint64(v uint64) *uint64 { return &v }

// cngwAigwResourceConsumerAttachmentTestContext wires the resource to a
// configured client.
type cngwAigwResourceConsumerAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwAigwResourceConsumerAttachmentTestContext(t *testing.T) *cngwAigwResourceConsumerAttachmentTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwAigwResourceConsumerAttachmentResource()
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

	return &cngwAigwResourceConsumerAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *cngwAigwResourceConsumerAttachmentTestContext) plan(t *testing.T, m svcngw.CngwAigwResourceConsumerAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwAigwResourceConsumerAttachmentTestContext) state(t *testing.T, m svcngw.CngwAigwResourceConsumerAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwAigwResourceConsumerAttachmentMetadata verifies the registered type
// name.
func TestCngwAigwResourceConsumerAttachmentMetadata(t *testing.T) {
	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)

	var resp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &resp)
	if resp.TypeName != "tencentcloud_cngw_aigw_resource_consumer_attachment" {
		t.Errorf("TypeName = %q, want %q", resp.TypeName, "tencentcloud_cngw_aigw_resource_consumer_attachment")
	}
}

// TestCngwAigwResourceConsumerAttachmentCreateSuccess verifies Create sends
// the bind request, composes the parent-first composite id and persists the
// read-back binding.
func TestCngwAigwResourceConsumerAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.AddAIGWConsumerAuthToResourceRequest
	patches.ApplyMethodFunc(cngwClient, "AddAIGWConsumerAuthToResource", func(request *cngwv20230418.AddAIGWConsumerAuthToResourceRequest) (*cngwv20230418.AddAIGWConsumerAuthToResourceResponse, error) {
		captured = request

		return &cngwv20230418.AddAIGWConsumerAuthToResourceResponse{Response: &cngwv20230418.AddAIGWConsumerAuthToResourceResponseParams{
			RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwAigwResourceConsumerAttachmentDescribe(patches, cngwClient, []*cngwv20230418.CNAPIGwConsumer{
		cngwAigwResourceConsumerAttachmentTestConsumer(),
	})

	model := cngwAigwResourceConsumerAttachmentTestModelWithScope()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddAIGWConsumerAuthToResource request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwAigwResourceConsumerAttachmentTestGatewayId {
		t.Errorf("bind request gateway_id = %v, want %q", captured.GatewayId, cngwAigwResourceConsumerAttachmentTestGatewayId)
	}
	if captured.ResourceType == nil || *captured.ResourceType != cngwAigwResourceConsumerAttachmentTestResourceType {
		t.Errorf("bind request resource_type = %v, want %q", captured.ResourceType, cngwAigwResourceConsumerAttachmentTestResourceType)
	}
	if captured.ResourceId == nil || *captured.ResourceId != cngwAigwResourceConsumerAttachmentTestResourceId {
		t.Errorf("bind request resource_id = %v, want %q", captured.ResourceId, cngwAigwResourceConsumerAttachmentTestResourceId)
	}
	if len(captured.ConsumerIds) != 1 || captured.ConsumerIds[0] == nil || *captured.ConsumerIds[0] != cngwAigwResourceConsumerAttachmentTestConsumerId {
		t.Errorf("bind request consumer_ids = %v, want [%q]", captured.ConsumerIds, cngwAigwResourceConsumerAttachmentTestConsumerId)
	}
	if len(captured.ModelScopes) != 1 {
		t.Fatalf("bind request model_scopes len = %d, want 1", len(captured.ModelScopes))
	}
	scope := captured.ModelScopes[0]
	if scope.ScopeType == nil || *scope.ScopeType != "ALL" {
		t.Errorf("bind request model_scopes[0].scope_type = %v, want %q", scope.ScopeType, "ALL")
	}
	if len(scope.AllowList) != 1 || scope.AllowList[0] == nil || *scope.AllowList[0] != "deepseek-v4" {
		t.Errorf("bind request model_scopes[0].allow_list = %v, want [deepseek-v4]", scope.AllowList)
	}
	if len(scope.MagRefs) != 1 || scope.MagRefs[0] == nil || *scope.MagRefs[0] != "mag-12345" {
		t.Errorf("bind request model_scopes[0].mag_refs = %v, want [mag-12345]", scope.MagRefs)
	}
	if len(scope.AllowedModels) != 1 || scope.AllowedModels[0] == nil || scope.AllowedModels[0].Model == nil || *scope.AllowedModels[0].Model != "deepseek-v4" {
		t.Errorf("bind request model_scopes[0].allowed_models = %v, want one deepseek-v4 entry", scope.AllowedModels)
	}
	if scope.TimeWindow == nil || scope.TimeWindow.Enabled == nil || !*scope.TimeWindow.Enabled {
		t.Errorf("bind request model_scopes[0].time_window = %v, want enabled", scope.TimeWindow)
	}
	if len(scope.ModelTimeWindows) != 1 || scope.ModelTimeWindows[0] == nil || scope.ModelTimeWindows[0].Model == nil || *scope.ModelTimeWindows[0].Model != "deepseek-v4" {
		t.Errorf("bind request model_scopes[0].model_time_windows = %v, want one deepseek-v4 entry", scope.ModelTimeWindows)
	}

	var got svcngw.CngwAigwResourceConsumerAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwAigwResourceConsumerAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), cngwAigwResourceConsumerAttachmentTestId)
	}
}

// TestCngwAigwResourceConsumerAttachmentCreateApiError verifies a bind failure
// surfaces as an error diagnostic.
func TestCngwAigwResourceConsumerAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "AddAIGWConsumerAuthToResource", func(request *cngwv20230418.AddAIGWConsumerAuthToResourceRequest) (*cngwv20230418.AddAIGWConsumerAuthToResourceResponse, error) {
		return nil, fmt.Errorf("add auth failed")
	})

	model := cngwAigwResourceConsumerAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwAigwResourceConsumerAttachmentReadSuccess verifies Read splits the
// composite id into the parent query and picks the consumer from the
// parent-level list.
func TestCngwAigwResourceConsumerAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)

	var gotGatewayId, gotResourceType, gotResourceId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse, error) {
		if request.GatewayId != nil {
			gotGatewayId = *request.GatewayId
		}
		if request.ResourceType != nil {
			gotResourceType = *request.ResourceType
		}
		if request.ResourceId != nil {
			gotResourceId = *request.ResourceId
		}
		if request.Limit == nil || *request.Limit != 20 {
			t.Errorf("describe request limit = %v, want 20", request.Limit)
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerList{
				TotalCount: cngwAigwResourceConsumerAttachmentTestUint64(1),
				Consumers:  []*cngwv20230418.CNAPIGwConsumer{cngwAigwResourceConsumerAttachmentTestConsumer()},
			},
			RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwAigwResourceConsumerAttachmentTestGatewayId {
		t.Errorf("DescribeCloudNativeAPIGatewayConsumerList called with gateway_id %q, want %q", gotGatewayId, cngwAigwResourceConsumerAttachmentTestGatewayId)
	}
	if gotResourceType != cngwAigwResourceConsumerAttachmentTestResourceType {
		t.Errorf("DescribeCloudNativeAPIGatewayConsumerList called with resource_type %q, want %q", gotResourceType, cngwAigwResourceConsumerAttachmentTestResourceType)
	}
	if gotResourceId != cngwAigwResourceConsumerAttachmentTestResourceId {
		t.Errorf("DescribeCloudNativeAPIGatewayConsumerList called with resource_id %q, want %q", gotResourceId, cngwAigwResourceConsumerAttachmentTestResourceId)
	}

	var got svcngw.CngwAigwResourceConsumerAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ConsumerId.ValueString() != cngwAigwResourceConsumerAttachmentTestConsumerId {
		t.Errorf("consumer_id = %q, want %q", got.ConsumerId.ValueString(), cngwAigwResourceConsumerAttachmentTestConsumerId)
	}
}

// TestCngwAigwResourceConsumerAttachmentReadNotFound verifies that a
// parent-level list without the consumer drops the resource from state.
func TestCngwAigwResourceConsumerAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)
	stubCngwAigwResourceConsumerAttachmentDescribe(patches, cngwClient, []*cngwv20230418.CNAPIGwConsumer{
		{
			ConsumerId: cngwAigwResourceConsumerAttachmentTestStr("consumer-other"),
		},
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestCngwAigwResourceConsumerAttachmentReadApiError verifies a describe
// failure surfaces as an error diagnostic.
func TestCngwAigwResourceConsumerAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCngwAigwResourceConsumerAttachmentReadPagination verifies the service
// method pages through the consumer list until a short page is returned.
func TestCngwAigwResourceConsumerAttachmentReadPagination(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)

	callCount := 0
	var offsets []uint64
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerList", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse, error) {
		callCount++
		if request.Offset != nil {
			offsets = append(offsets, *request.Offset)
		}

		if callCount == 1 {
			page := make([]*cngwv20230418.CNAPIGwConsumer, 0, 20)
			for i := 0; i < 20; i++ {
				page = append(page, &cngwv20230418.CNAPIGwConsumer{
					ConsumerId: cngwAigwResourceConsumerAttachmentTestStr(fmt.Sprintf("consumer-%d", i)),
				})
			}

			return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponseParams{
				Result:    &cngwv20230418.CNAPIGwConsumerList{TotalCount: cngwAigwResourceConsumerAttachmentTestUint64(21), Consumers: page},
				RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
			}}, nil
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerListResponseParams{
			Result: &cngwv20230418.CNAPIGwConsumerList{
				TotalCount: cngwAigwResourceConsumerAttachmentTestUint64(21),
				Consumers:  []*cngwv20230418.CNAPIGwConsumer{cngwAigwResourceConsumerAttachmentTestConsumer()},
			},
			RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if callCount != 2 {
		t.Fatalf("describe called %d times, want 2", callCount)
	}
	if len(offsets) != 2 || offsets[0] != 0 || offsets[1] != 20 {
		t.Errorf("offsets = %v, want [0 20]", offsets)
	}
}

// TestCngwAigwResourceConsumerAttachmentDeleteSuccess verifies Delete splits
// the composite id into the unbind request.
func TestCngwAigwResourceConsumerAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)
	cngwClient := patchCngwAigwResourceConsumerAttachmentSdkClient(patches, ctx.client)

	var captured *cngwv20230418.RemoveAIGWConsumerAuthFromResourceRequest
	patches.ApplyMethodFunc(cngwClient, "RemoveAIGWConsumerAuthFromResource", func(request *cngwv20230418.RemoveAIGWConsumerAuthFromResourceRequest) (*cngwv20230418.RemoveAIGWConsumerAuthFromResourceResponse, error) {
		captured = request

		return &cngwv20230418.RemoveAIGWConsumerAuthFromResourceResponse{Response: &cngwv20230418.RemoveAIGWConsumerAuthFromResourceResponseParams{
			RequestId: cngwAigwResourceConsumerAttachmentTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwAigwResourceConsumerAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("RemoveAIGWConsumerAuthFromResource request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwAigwResourceConsumerAttachmentTestGatewayId {
		t.Errorf("unbind request gateway_id = %v, want %q", captured.GatewayId, cngwAigwResourceConsumerAttachmentTestGatewayId)
	}
	if captured.ResourceType == nil || *captured.ResourceType != cngwAigwResourceConsumerAttachmentTestResourceType {
		t.Errorf("unbind request resource_type = %v, want %q", captured.ResourceType, cngwAigwResourceConsumerAttachmentTestResourceType)
	}
	if captured.ResourceId == nil || *captured.ResourceId != cngwAigwResourceConsumerAttachmentTestResourceId {
		t.Errorf("unbind request resource_id = %v, want %q", captured.ResourceId, cngwAigwResourceConsumerAttachmentTestResourceId)
	}
	if len(captured.ConsumerIds) != 1 || captured.ConsumerIds[0] == nil || *captured.ConsumerIds[0] != cngwAigwResourceConsumerAttachmentTestConsumerId {
		t.Errorf("unbind request consumer_ids = %v, want [%q]", captured.ConsumerIds, cngwAigwResourceConsumerAttachmentTestConsumerId)
	}
}

// TestCngwAigwResourceConsumerAttachmentImportState verifies the composite id
// is split into the id and all segment attributes.
func TestCngwAigwResourceConsumerAttachmentImportState(t *testing.T) {
	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwAigwResourceConsumerAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svcngw.CngwAigwResourceConsumerAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwAigwResourceConsumerAttachmentTestGatewayId ||
		got.ResourceType.ValueString() != cngwAigwResourceConsumerAttachmentTestResourceType ||
		got.ResourceId.ValueString() != cngwAigwResourceConsumerAttachmentTestResourceId ||
		got.ConsumerId.ValueString() != cngwAigwResourceConsumerAttachmentTestConsumerId {
		t.Errorf("segments = %q / %q / %q / %q, want %q / %q / %q / %q",
			got.GatewayId.ValueString(), got.ResourceType.ValueString(), got.ResourceId.ValueString(), got.ConsumerId.ValueString(),
			cngwAigwResourceConsumerAttachmentTestGatewayId, cngwAigwResourceConsumerAttachmentTestResourceType,
			cngwAigwResourceConsumerAttachmentTestResourceId, cngwAigwResourceConsumerAttachmentTestConsumerId)
	}
}

// TestCngwAigwResourceConsumerAttachmentImportStateInvalidId verifies a
// malformed id is rejected instead of producing a half-filled state.
func TestCngwAigwResourceConsumerAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newCngwAigwResourceConsumerAttachmentTestContext(t)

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
