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
	cngwLlmModelServiceTestGatewayId      = "gateway-12345"
	cngwLlmModelServiceTestModelServiceId = "model-service-12345"
	cngwLlmModelServiceTestId             = cngwLlmModelServiceTestGatewayId + "#" + cngwLlmModelServiceTestModelServiceId
	cngwLlmModelServiceTestName           = "tf-example-model-service"
	cngwLlmModelServiceTestRenamedName    = "tf-example-model-service-renamed"
	cngwLlmModelServiceTestNormalizedName = "tf-example-model-service-normalized"
	cngwLlmModelServiceTestDescription    = "created by terraform"
	cngwLlmModelServiceTestUpstreamUrl    = "https://api.openai.com"
	cngwLlmModelServiceTestProtocol       = "OpenAI/v1"
)

// cngwLlmModelServiceTestStr returns a pointer to the given string.
func cngwLlmModelServiceTestStr(v string) *string { return &v }

// cngwLlmModelServiceTestItem builds the Describe response item.
func cngwLlmModelServiceTestItem() *cngwv20230418.CloudNativeAPIGatewayLLMModelService {
	return &cngwv20230418.CloudNativeAPIGatewayLLMModelService{
		Id:                cngwLlmModelServiceTestStr(cngwLlmModelServiceTestModelServiceId),
		Name:              cngwLlmModelServiceTestStr(cngwLlmModelServiceTestName),
		ServiceType:       cngwLlmModelServiceTestStr("LLMService"),
		ModelProvider:     cngwLlmModelServiceTestStr("OpenAI"),
		ModelProtocol:     cngwLlmModelServiceTestStr(cngwLlmModelServiceTestProtocol),
		ModelSelector:     cngwLlmModelServiceTestStr("PassThrough"),
		Description:       cngwLlmModelServiceTestStr(cngwLlmModelServiceTestDescription),
		UpstreamURL:       cngwLlmModelServiceTestStr(cngwLlmModelServiceTestUpstreamUrl),
		ConnectTimeout:    cngwLlmModelServiceTestInt64(10000),
		WriteTimeout:      cngwLlmModelServiceTestInt64(60000),
		ReadTimeout:       cngwLlmModelServiceTestInt64(60000),
		Retries:           cngwLlmModelServiceTestInt64(0),
		LoadBalanceConfig: &cngwv20230418.AIGWLoadBalanceConfig{Algorithm: cngwLlmModelServiceTestStr("RoundRobin")},
		LengthLimitConfig: &cngwv20230418.AIGWLengthLimitConfig{EnableInputLimit: cngwLlmModelServiceTestBool(true), MaxInputChars: cngwLlmModelServiceTestUint64(1024)},
		QuotaLimit: &cngwv20230418.AIGWLLMQuotaLimit{
			RPMLimit:             cngwLlmModelServiceTestInt64(100),
			TPMLimit:             cngwLlmModelServiceTestInt64(1000),
			ConcurrentCountLimit: cngwLlmModelServiceTestInt64(10),
		},
	}
}

func cngwLlmModelServiceTestInt64(v int64) *int64    { return &v }
func cngwLlmModelServiceTestUint64(v uint64) *uint64 { return &v }
func cngwLlmModelServiceTestBool(v bool) *bool       { return &v }

// cngwLlmModelServiceTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func cngwLlmModelServiceTestModel() svcngw.CngwLlmModelServiceResourceModel {
	return svcngw.CngwLlmModelServiceResourceModel{
		Id:             types.StringValue(cngwLlmModelServiceTestId),
		ModelServiceId: types.StringValue(cngwLlmModelServiceTestModelServiceId),
		GatewayId:      types.StringValue(cngwLlmModelServiceTestGatewayId),
		Name:           types.StringValue(cngwLlmModelServiceTestName),
		ServiceType:    types.StringValue("LLMService"),

		ModelProvider: types.StringValue("OpenAI"),
		ModelProtocol: types.StringValue(cngwLlmModelServiceTestProtocol),
		ModelSelector: types.StringValue("PassThrough"),

		SecretKeyIds:          types.ListNull(types.StringType),
		DefaultModel:          types.StringNull(),
		EnableModelFallback:   types.BoolNull(),
		ModelFallbackRule:     types.ObjectNull(cngwLlmModelServiceModelFallbackRuleAttrTypes()),
		EnableModelParamCheck: types.BoolNull(),
		ModelParamCheckRule:   types.ObjectNull(cngwLlmModelServiceModelParamCheckRuleAttrTypes()),
		Description:           types.StringValue(cngwLlmModelServiceTestDescription),
		UpstreamUrl:           types.StringValue(cngwLlmModelServiceTestUpstreamUrl),
		ConnectTimeout:        types.Int64Value(10000),
		WriteTimeout:          types.Int64Value(60000),
		ReadTimeout:           types.Int64Value(60000),
		Retries:               types.Int64Value(0),
		UpstreamUrlMode:       types.StringNull(),
		Sni:                   types.StringNull(),
		QuotaLimit: types.ObjectValueMust(cngwLlmModelServiceQuotaLimitAttrTypes(), map[string]attr.Value{
			"rpm_limit":              types.Int64Value(100),
			"tpm_limit":              types.Int64Value(1000),
			"concurrent_count_limit": types.Int64Value(10),
		}),
		Tags:                  types.ListNull(types.StringType),
		ModelRewriteRules:     types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{"source_model": types.StringType, "target_model": types.StringType}}),
		CustomProviderName:    types.StringNull(),
		CustomProviderId:      types.StringNull(),
		ExternalInstanceId:    types.StringNull(),
		ExtParams:             types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{"key": types.StringType, "value": types.StringType}}),
		KeyRotationEnabled:    types.BoolNull(),
		KeyRotationPeriodDays: types.Int64Null(),
		SourceId:              types.StringNull(),
		Namespace:             types.StringNull(),
		ServiceName:           types.StringNull(),
		Protocol:              types.StringNull(),
		LoadBalanceConfig: types.ObjectValueMust(cngwLlmModelServiceLoadBalanceConfigAttrTypes(), map[string]attr.Value{
			"algorithm": types.StringValue("RoundRobin"),
		}),
		SmartBalance: types.ObjectNull(cngwLlmModelServiceSmartBalanceAttrTypes()),
		LengthLimitConfig: types.ObjectValueMust(cngwLlmModelServiceLengthLimitConfigAttrTypes(), map[string]attr.Value{
			"enable_input_limit": types.BoolValue(true),
			"max_input_chars":    types.Int64Value(1024),
		}),
	}
}

func cngwLlmModelServiceModelFallbackRuleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"fallback_models": types.ListType{ElemType: types.StringType},
	}
}

func cngwLlmModelServiceModelParamCheckRuleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"allow_model_list":                  types.ListType{ElemType: types.StringType},
		"model_validation_failure_strategy": types.StringType,
	}
}

func cngwLlmModelServiceQuotaLimitAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"rpm_limit":              types.Int64Type,
		"tpm_limit":              types.Int64Type,
		"concurrent_count_limit": types.Int64Type,
	}
}

func cngwLlmModelServiceLoadBalanceConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"algorithm": types.StringType,
	}
}

func cngwLlmModelServiceSmartBalanceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"algorithm": types.StringType,
	}
}

func cngwLlmModelServiceLengthLimitConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_input_limit": types.BoolType,
		"max_input_chars":    types.Int64Type,
	}
}

// cngwLlmModelServiceTestUnknownComputed marks the config-omitted
// Optional+Computed attributes unknown, the way the framework plans them.
// Attributes the fixture configures stay KNOWN and must be kept verbatim.
func cngwLlmModelServiceTestUnknownComputed(m svcngw.CngwLlmModelServiceResourceModel) svcngw.CngwLlmModelServiceResourceModel {
	m.SecretKeyIds = types.ListUnknown(types.StringType)
	m.DefaultModel = types.StringUnknown()
	m.EnableModelFallback = types.BoolUnknown()
	m.ModelFallbackRule = types.ObjectUnknown(cngwLlmModelServiceModelFallbackRuleAttrTypes())
	m.EnableModelParamCheck = types.BoolUnknown()
	m.ModelParamCheckRule = types.ObjectUnknown(cngwLlmModelServiceModelParamCheckRuleAttrTypes())
	m.UpstreamUrlMode = types.StringUnknown()
	m.Sni = types.StringUnknown()
	m.ModelRewriteRules = types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{"source_model": types.StringType, "target_model": types.StringType}})
	m.CustomProviderName = types.StringUnknown()
	m.CustomProviderId = types.StringUnknown()
	m.ExternalInstanceId = types.StringUnknown()
	m.ExtParams = types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{"key": types.StringType, "value": types.StringType}})
	m.KeyRotationEnabled = types.BoolUnknown()
	m.KeyRotationPeriodDays = types.Int64Unknown()
	m.SourceId = types.StringUnknown()
	m.Namespace = types.StringUnknown()
	m.ServiceName = types.StringUnknown()
	m.Protocol = types.StringUnknown()
	m.SmartBalance = types.ObjectUnknown(cngwLlmModelServiceSmartBalanceAttrTypes())

	return m
}

// patchCngwLlmModelServiceSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCngwLlmModelServiceSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwLlmModelServiceTestContext wires the resource to a configured client.
type cngwLlmModelServiceTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwLlmModelServiceTestContext(t *testing.T) *cngwLlmModelServiceTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwLlmModelServiceResource()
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

	return &cngwLlmModelServiceTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwLlmModelServiceTestContext) plan(t *testing.T, m svcngw.CngwLlmModelServiceResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwLlmModelServiceTestContext) state(t *testing.T, m svcngw.CngwLlmModelServiceResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwLlmModelServiceCreateSuccess verifies that Create sends all request
// fields, tracks the returned model service id and refreshes the state.
func TestCngwLlmModelServiceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponseParams{
			ModelServiceId: cngwLlmModelServiceTestStr(cngwLlmModelServiceTestModelServiceId),
			RequestId:      cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams{
			Result:    cngwLlmModelServiceTestItem(),
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmModelServiceTestUnknownComputed(cngwLlmModelServiceTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayLLMModelService request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelServiceTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelServiceTestGatewayId)
	}

	if captured.Name == nil || *captured.Name != cngwLlmModelServiceTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwLlmModelServiceTestName)
	}

	if captured.ServiceType == nil || *captured.ServiceType != "LLMService" {
		t.Errorf("create request service_type = %v, want LLMService", captured.ServiceType)
	}

	if captured.ModelProvider == nil || *captured.ModelProvider != "OpenAI" {
		t.Errorf("create request model_provider = %v, want OpenAI", captured.ModelProvider)
	}

	if captured.ModelProtocol == nil || *captured.ModelProtocol != cngwLlmModelServiceTestProtocol {
		t.Errorf("create request model_protocol = %v, want %q", captured.ModelProtocol, cngwLlmModelServiceTestProtocol)
	}

	if captured.ConnectTimeout == nil || *captured.ConnectTimeout != 10000 {
		t.Errorf("create request connect_timeout = %v, want 10000", captured.ConnectTimeout)
	}

	if captured.LoadBalanceConfig == nil || captured.LoadBalanceConfig.Algorithm == nil || *captured.LoadBalanceConfig.Algorithm != "RoundRobin" {
		t.Errorf("create request load_balance_config = %v, want algorithm RoundRobin", captured.LoadBalanceConfig)
	}

	var got svcngw.CngwLlmModelServiceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwLlmModelServiceTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwLlmModelServiceTestId)
	}

	if got.Name.ValueString() != cngwLlmModelServiceTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwLlmModelServiceTestName)
	}

	if got.LoadBalanceConfig.IsUnknown() {
		t.Error("load_balance_config is still unknown after create")
	}

	if got.QuotaLimit.IsUnknown() {
		t.Error("quota_limit is still unknown after create")
	}

	if got.Tags.IsUnknown() {
		t.Error("tags is still unknown after create")
	}
}

// TestCngwLlmModelServiceCreateEmptyId verifies that Create fails loudly when
// the API returns no model service id.
func TestCngwLlmModelServiceCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponseParams{
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwLlmModelServiceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty model service id")
	}
}

// TestCngwLlmModelServiceCreateApiError verifies API failures surface as errors.
func TestCngwLlmModelServiceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwLlmModelServiceTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwLlmModelServiceReadSuccess verifies Read refreshes the leaf fields.
func TestCngwLlmModelServiceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)

	var gotGatewayId string
	var gotModelServiceId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		gotGatewayId = *req.GatewayId
		gotModelServiceId = *req.ModelServiceId

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams{
			Result:    cngwLlmModelServiceTestItem(),
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwLlmModelServiceTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwLlmModelServiceTestGatewayId)
	}

	if gotModelServiceId != cngwLlmModelServiceTestModelServiceId {
		t.Errorf("Describe called with model_service_id %q, want %q", gotModelServiceId, cngwLlmModelServiceTestModelServiceId)
	}

	var got svcngw.CngwLlmModelServiceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwLlmModelServiceTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwLlmModelServiceTestName)
	}
}

// TestCngwLlmModelServiceReadNotFound verifies that a nil describe result drops
// the resource from state (confirmed not-found).
func TestCngwLlmModelServiceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams{
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmModelServiceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the model service is confirmed gone")
	}
}

// TestCngwLlmModelServiceReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestCngwLlmModelServiceReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmModelServiceTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwLlmModelServiceUpdateSuccess verifies Update sends the PLANNED value
// to the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN computed values from the read-back.
func TestCngwLlmModelServiceUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceResponseParams{
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		normalized := cngwLlmModelServiceTestItem()
		normalized.Name = cngwLlmModelServiceTestStr(cngwLlmModelServiceTestNormalizedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams{
			Result:    normalized,
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwLlmModelServiceTestModel()
	plannedModel.Name = types.StringValue(cngwLlmModelServiceTestRenamedName)
	plannedModel.Sni = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwLlmModelServiceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMModelService request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelServiceTestGatewayId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelServiceTestGatewayId)
	}

	if captured.ModelServiceId == nil || *captured.ModelServiceId != cngwLlmModelServiceTestModelServiceId {
		t.Errorf("update request model_service_id = %v, want %q", captured.ModelServiceId, cngwLlmModelServiceTestModelServiceId)
	}

	if captured.Name == nil || *captured.Name != cngwLlmModelServiceTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, cngwLlmModelServiceTestRenamedName)
	}

	var got svcngw.CngwLlmModelServiceResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwLlmModelServiceTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), cngwLlmModelServiceTestRenamedName)
	}
}

// TestCngwLlmModelServiceUpdateNoChange verifies that a plan which differs from
// the state only in unknown computed values calls NO write API.
func TestCngwLlmModelServiceUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams{
			Result:    cngwLlmModelServiceTestItem(),
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwLlmModelServiceTestModel()
	plannedModel.Sni = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwLlmModelServiceTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwLlmModelServiceTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewayLLMModelService was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwLlmModelServiceDeleteSuccess verifies Delete sends the delete request
// with the tracked gateway id and model service id.
func TestCngwLlmModelServiceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmModelServiceTestContext(t)
	cngwClient := patchCngwLlmModelServiceSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayLLMModelService", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayLLMModelServiceResponseParams{
			RequestId: cngwLlmModelServiceTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwLlmModelServiceTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayLLMModelService request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmModelServiceTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwLlmModelServiceTestGatewayId)
	}

	if captured.ModelServiceId == nil || *captured.ModelServiceId != cngwLlmModelServiceTestModelServiceId {
		t.Errorf("delete request model_service_id = %v, want %q", captured.ModelServiceId, cngwLlmModelServiceTestModelServiceId)
	}
}
