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
	cngwLlmModelApiTestGatewayId    = "gateway-12345"
	cngwLlmModelApiTestModelAPIId   = "modelapi-12345"
	cngwLlmModelApiTestId           = cngwLlmModelApiTestGatewayId + "#" + cngwLlmModelApiTestModelAPIId
	cngwLlmModelApiTestName         = "tf-example-model-api"
	cngwLlmModelApiTestRenamedName  = "tf-example-model-api-renamed"
	cngwLlmModelApiTestSceneType    = "Chat"
	cngwLlmModelApiTestProtocol     = "openai"
	cngwLlmModelApiTestModelService = "ms-12345"
	cngwLlmModelApiTestBasePath     = "/v1/openai"
	cngwLlmModelApiTestDescription  = "created by terraform"
	cngwLlmModelApiTestRouteName    = "route-a"
	cngwLlmModelApiTestRouteMethod  = "POST"
	cngwLlmModelApiTestRoutePath    = "/v1/chat/completions"
	cngwLlmModelApiTestDriftedName  = "tf-example-model-api-drifted"
)

func cngwLlmModelApiStr(v string) *string { return &v }

func cngwLlmModelApiTestSet(ctx context.Context, values ...string) types.Set {
	elems := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}
	return types.SetValueMust(types.StringType, elems)
}

func cngwLlmModelApiTestRouteList(ctx context.Context) types.List {
	elemType := types.ObjectType{AttrTypes: svcngw.CngwLlmModelApiRouteListAttrTypes()}
	route := types.ObjectValueMust(svcngw.CngwLlmModelApiRouteListAttrTypes(), map[string]attr.Value{
		"name":    types.StringValue(cngwLlmModelApiTestRouteName),
		"id":      types.StringNull(),
		"methods": cngwLlmModelApiTestSet(ctx, cngwLlmModelApiTestRouteMethod),
		"paths":   cngwLlmModelApiTestSet(ctx, cngwLlmModelApiTestRoutePath),
	})
	return types.ListValueMust(elemType, []attr.Value{route})
}

func cngwLlmModelApiTestItem() *cngwv20230418.CloudNativeAPIGatewayLLMModelAPI {
	return &cngwv20230418.CloudNativeAPIGatewayLLMModelAPI{
		Id:          cngwLlmModelApiStr(cngwLlmModelApiTestModelAPIId),
		Name:        cngwLlmModelApiStr(cngwLlmModelApiTestName),
		SceneType:   cngwLlmModelApiStr(cngwLlmModelApiTestSceneType),
		Description: cngwLlmModelApiStr(cngwLlmModelApiTestDescription),
		BasePath:    cngwLlmModelApiStr(cngwLlmModelApiTestBasePath),
		RouteList: []*cngwv20230418.DefaultKongRoute{
			{
				Name:    cngwLlmModelApiStr(cngwLlmModelApiTestRouteName),
				Methods: []*string{cngwLlmModelApiStr(cngwLlmModelApiTestRouteMethod)},
				Paths:   []*string{cngwLlmModelApiStr(cngwLlmModelApiTestRoutePath)},
			},
		},
	}
}

func cngwLlmModelApiTestModel(ctx context.Context) svcngw.CngwLlmModelApiResourceModel {
	return svcngw.CngwLlmModelApiResourceModel{
		Id:                         types.StringValue(cngwLlmModelApiTestId),
		GatewayId:                  types.StringValue(cngwLlmModelApiTestGatewayId),
		Name:                       types.StringValue(cngwLlmModelApiTestName),
		SceneType:                  types.StringValue(cngwLlmModelApiTestSceneType),
		RequestProtocol:            types.StringValue(cngwLlmModelApiTestProtocol),
		ListModelServiceId:         cngwLlmModelApiTestSet(ctx, cngwLlmModelApiTestModelService),
		RouteList:                  cngwLlmModelApiTestRouteList(ctx),
		BasePath:                   types.StringValue(cngwLlmModelApiTestBasePath),
		Description:                types.StringValue(cngwLlmModelApiTestDescription),
		ModelServiceRoute:          types.ObjectNull(svcngw.CngwLlmModelApiModelServiceRouteAttrTypes()),
		MatchHeaders:               types.ListNull(types.ObjectType{AttrTypes: svcngw.CngwLlmModelApiMatchHeadersAttrTypes()}),
		EnableCrossServiceFallback: types.BoolNull(),
		CrossServiceFallbackConfig: types.ObjectNull(svcngw.CngwLlmModelApiCrossServiceFallbackConfigAttrTypes()),
		TagFilter:                  types.ObjectNull(svcngw.CngwLlmModelApiTagFilterAttrTypes()),
		LogConfig:                  types.ObjectNull(svcngw.CngwLlmModelApiLogConfigAttrTypes()),
		MaxDocumentsConfig:         types.ObjectNull(svcngw.CngwLlmModelApiMaxDocumentsConfigAttrTypes()),
		SensitiveWordRoute:         types.ObjectNull(svcngw.CngwLlmModelApiSensitiveWordRouteAttrTypes()),
		PriorityScheduleConfig:     types.ObjectNull(svcngw.CngwLlmModelApiPriorityScheduleConfigAttrTypes()),
		ModelNameRoute:             types.ObjectNull(svcngw.CngwLlmModelApiModelNameRouteAttrTypes()),
		StandardModelName:          types.StringNull(),
	}
}

// cngwLlmModelApiTestUnknownComputed marks the Optional+Computed attributes
// as unknown, as the framework plans them on create / update when config omits them.
func cngwLlmModelApiTestUnknownComputed(m svcngw.CngwLlmModelApiResourceModel) svcngw.CngwLlmModelApiResourceModel {
	m.ModelServiceRoute = types.ObjectUnknown(svcngw.CngwLlmModelApiModelServiceRouteAttrTypes())
	m.MatchHeaders = types.ListUnknown(types.ObjectType{AttrTypes: svcngw.CngwLlmModelApiMatchHeadersAttrTypes()})
	m.EnableCrossServiceFallback = types.BoolUnknown()
	m.CrossServiceFallbackConfig = types.ObjectUnknown(svcngw.CngwLlmModelApiCrossServiceFallbackConfigAttrTypes())
	m.TagFilter = types.ObjectUnknown(svcngw.CngwLlmModelApiTagFilterAttrTypes())
	m.LogConfig = types.ObjectUnknown(svcngw.CngwLlmModelApiLogConfigAttrTypes())
	m.MaxDocumentsConfig = types.ObjectUnknown(svcngw.CngwLlmModelApiMaxDocumentsConfigAttrTypes())
	m.SensitiveWordRoute = types.ObjectUnknown(svcngw.CngwLlmModelApiSensitiveWordRouteAttrTypes())
	m.PriorityScheduleConfig = types.ObjectUnknown(svcngw.CngwLlmModelApiPriorityScheduleConfigAttrTypes())
	m.ModelNameRoute = types.ObjectUnknown(svcngw.CngwLlmModelApiModelNameRouteAttrTypes())
	m.StandardModelName = types.StringUnknown()
	return m
}

// cngwLlmModelApiTestModelWithName replaces the name in the fixture model.
func cngwLlmModelApiTestModelWithName(ctx context.Context, name types.String) svcngw.CngwLlmModelApiResourceModel {
	m := cngwLlmModelApiTestModel(ctx)
	m.Name = name
	return m
}

// assertCngwLlmModelApiModel asserts the id and the main configured fields.
func assertCngwLlmModelApiModel(t *testing.T, m svcngw.CngwLlmModelApiResourceModel) {
	t.Helper()

	if m.Id.ValueString() != cngwLlmModelApiTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), cngwLlmModelApiTestId)
	}
	if m.GatewayId.ValueString() != cngwLlmModelApiTestGatewayId {
		t.Errorf("gateway_id = %q, want %q", m.GatewayId.ValueString(), cngwLlmModelApiTestGatewayId)
	}
	if m.Name.ValueString() != cngwLlmModelApiTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), cngwLlmModelApiTestName)
	}
	if m.SceneType.ValueString() != cngwLlmModelApiTestSceneType {
		t.Errorf("scene_type = %q, want %q", m.SceneType.ValueString(), cngwLlmModelApiTestSceneType)
	}
	if m.Description.ValueString() != cngwLlmModelApiTestDescription {
		t.Errorf("description = %q, want %q", m.Description.ValueString(), cngwLlmModelApiTestDescription)
	}
}

func patchCngwLlmModelApiSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

type cngwLlmModelApiTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwLlmModelApiTestContext(t *testing.T) *cngwLlmModelApiTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwLlmModelApiResource()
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

	return &cngwLlmModelApiTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwLlmModelApiTestContext) plan(t *testing.T, m svcngw.CngwLlmModelApiResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwLlmModelApiTestContext) state(t *testing.T, m svcngw.CngwLlmModelApiResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwLlmModelApiCreateSuccess verifies that Create sends the request
// fields and tracks the combined id.
func TestCngwLlmModelApiCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:     &[]bool{true}[0],
			ModelAPIId: cngwLlmModelApiStr(cngwLlmModelApiTestModelAPIId),
			RequestId:  cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    cngwLlmModelApiTestItem(),
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestUnknownComputed(cngwLlmModelApiTestModel(context.Background()))
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayLLMModelAPI request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelApiTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelApiTestGatewayId)
	}
	if captured.Name == nil || *captured.Name != cngwLlmModelApiTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwLlmModelApiTestName)
	}
	if captured.BasePath == nil || *captured.BasePath != cngwLlmModelApiTestBasePath {
		t.Errorf("create request base_path = %v, want %q", captured.BasePath, cngwLlmModelApiTestBasePath)
	}
	if len(captured.ListModelServiceId) != 1 || captured.ListModelServiceId[0] == nil || *captured.ListModelServiceId[0] != cngwLlmModelApiTestModelService {
		t.Errorf("create request list_model_service_id = %v, want [%q]", captured.ListModelServiceId, cngwLlmModelApiTestModelService)
	}
	if len(captured.RouteList) != 1 || captured.RouteList[0].Name == nil || *captured.RouteList[0].Name != cngwLlmModelApiTestRouteName {
		t.Errorf("create request route_list = %v, want route %q", captured.RouteList, cngwLlmModelApiTestRouteName)
	}

	var got svcngw.CngwLlmModelApiResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCngwLlmModelApiModel(t, got)
}

// TestCngwLlmModelApiCreateEmptyId verifies that Create fails when the API
// returns no model API id.
func TestCngwLlmModelApiCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponseParams{
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty model API id")
	}
}

// TestCngwLlmModelApiCreateApiError verifies API failures surface as errors.
func TestCngwLlmModelApiCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwLlmModelApiReadSuccess verifies Read refreshes the model.
func TestCngwLlmModelApiReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)

	var gotGatewayId, gotModelAPIId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		if req.GatewayId != nil {
			gotGatewayId = *req.GatewayId
		}
		if req.ModelAPIId != nil {
			gotModelAPIId = *req.ModelAPIId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    cngwLlmModelApiTestItem(),
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwLlmModelApiTestGatewayId {
		t.Errorf("DescribeCloudNativeAPIGatewayLLMModelAPI gateway_id = %q, want %q", gotGatewayId, cngwLlmModelApiTestGatewayId)
	}
	if gotModelAPIId != cngwLlmModelApiTestModelAPIId {
		t.Errorf("DescribeCloudNativeAPIGatewayLLMModelAPI model_api_id = %q, want %q", gotModelAPIId, cngwLlmModelApiTestModelAPIId)
	}

	var got svcngw.CngwLlmModelApiResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCngwLlmModelApiModel(t, got)
}

// TestCngwLlmModelApiReadNotFound verifies a missing model API is removed
// from state.
func TestCngwLlmModelApiReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("Read should remove the resource from state when the API returns no result")
	}
}

// TestCngwLlmModelApiReadApiError verifies Describe failures surface as errors.
func TestCngwLlmModelApiReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestCngwLlmModelApiReadDetectsDrift verifies Read records the cloud value
// when it differs from state.
func TestCngwLlmModelApiReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		drifted := cngwLlmModelApiTestItem()
		drifted.Name = cngwLlmModelApiStr(cngwLlmModelApiTestDriftedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    drifted,
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwLlmModelApiResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != cngwLlmModelApiTestDriftedName {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), cngwLlmModelApiTestDriftedName)
	}
}

// TestCngwLlmModelApiUpdateSuccess verifies Update sends the change and keeps
// the known planned value verbatim.
func TestCngwLlmModelApiUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    &[]bool{true}[0],
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		normalized := cngwLlmModelApiTestItem()
		normalized.Description = cngwLlmModelApiStr("cloud normalized description")

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    normalized,
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	stateModel := cngwLlmModelApiTestModel(context.Background())
	planModel := cngwLlmModelApiTestUnknownComputed(cngwLlmModelApiTestModelWithName(context.Background(), types.StringValue(cngwLlmModelApiTestRenamedName)))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planModel),
		State: ctx.state(t, stateModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMModelAPI request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelApiTestGatewayId {
		t.Errorf("modify request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelApiTestGatewayId)
	}
	if captured.ModelAPIId == nil || *captured.ModelAPIId != cngwLlmModelApiTestModelAPIId {
		t.Errorf("modify request model_api_id = %v, want %q", captured.ModelAPIId, cngwLlmModelApiTestModelAPIId)
	}
	if captured.Name == nil || *captured.Name != cngwLlmModelApiTestRenamedName {
		t.Errorf("modify request name = %v, want %q", captured.Name, cngwLlmModelApiTestRenamedName)
	}

	var got svcngw.CngwLlmModelApiResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != cngwLlmModelApiTestRenamedName {
		t.Errorf("name = %q, want the planned value %q", got.Name.ValueString(), cngwLlmModelApiTestRenamedName)
	}
}

// TestCngwLlmModelApiUpdateNoChange verifies the write API is skipped when no
// managed attribute changed.
func TestCngwLlmModelApiUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)

	modifyCalled := false
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		modifyCalled = true

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    &[]bool{true}[0],
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    cngwLlmModelApiTestItem(),
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, model)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, model),
		State: ctx.state(t, model),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalled {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMModelAPI should not be called when nothing changed")
	}
}

// TestCngwLlmModelApiUpdateApiError verifies Modify failures surface as errors.
func TestCngwLlmModelApiUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	stateModel := cngwLlmModelApiTestModel(context.Background())
	planModel := cngwLlmModelApiTestUnknownComputed(cngwLlmModelApiTestModelWithName(context.Background(), types.StringValue(cngwLlmModelApiTestRenamedName)))
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planModel),
		State: ctx.state(t, stateModel),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestCngwLlmModelApiDeleteSuccess verifies Delete sends the delete request.
func TestCngwLlmModelApiDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIResponseParams{
			Result:    &[]bool{true}[0],
			RequestId: cngwLlmModelApiStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayLLMModelAPI request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelApiTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelApiTestGatewayId)
	}
	if captured.ModelAPIId == nil || *captured.ModelAPIId != cngwLlmModelApiTestModelAPIId {
		t.Errorf("delete request model_api_id = %v, want %q", captured.ModelAPIId, cngwLlmModelApiTestModelAPIId)
	}
}

// TestCngwLlmModelApiDeleteApiError verifies Delete failures surface as errors.
func TestCngwLlmModelApiDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelApiTestContext(t)
	cngwClient := patchCngwLlmModelApiSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayLLMModelAPI", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelAPIResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := cngwLlmModelApiTestModel(context.Background())
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
