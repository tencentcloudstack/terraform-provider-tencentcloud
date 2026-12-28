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
	cngwLlmParamRewritesV2ConfigTestGatewayId          = "gateway-12345"
	cngwLlmParamRewritesV2ConfigTestResourceType       = "ModelAPI"
	cngwLlmParamRewritesV2ConfigTestResourceId         = "a527bbe6fac844268f316d100ea9e609"
	cngwLlmParamRewritesV2ConfigTestId                 = cngwLlmParamRewritesV2ConfigTestGatewayId + "#" + cngwLlmParamRewritesV2ConfigTestResourceType + "#" + cngwLlmParamRewritesV2ConfigTestResourceId
	cngwLlmParamRewritesV2ConfigTestSchema             = "v2"
	cngwLlmParamRewritesV2ConfigTestRuleId             = "rule-1"
	cngwLlmParamRewritesV2ConfigTestKey                = "stream"
	cngwLlmParamRewritesV2ConfigTestActionKey          = "model"
	cngwLlmParamRewritesV2ConfigTestActionValueLiteral = "\"deepseek-chat\""
)

// cngwLlmParamRewritesV2ConfigTestStr returns a pointer to the given string.
func cngwLlmParamRewritesV2ConfigTestStr(v string) *string { return &v }

// cngwLlmParamRewritesV2ConfigTestBool returns a pointer to the given bool.
func cngwLlmParamRewritesV2ConfigTestBool(v bool) *bool { return &v }

// cngwLlmParamRewritesV2ConfigTestCondition builds the cloud condition.
func cngwLlmParamRewritesV2ConfigTestCondition() *cngwv20230418.AIGWLLMParamRewriteCondition {
	return &cngwv20230418.AIGWLLMParamRewriteCondition{
		Location:  cngwLlmParamRewritesV2ConfigTestStr("req-body"),
		Key:       cngwLlmParamRewritesV2ConfigTestStr(cngwLlmParamRewritesV2ConfigTestKey),
		Operator:  cngwLlmParamRewritesV2ConfigTestStr("eq"),
		ValueType: cngwLlmParamRewritesV2ConfigTestStr("boolean"),
		Value:     cngwLlmParamRewritesV2ConfigTestStr("false"),
	}
}

// cngwLlmParamRewritesV2ConfigTestAction builds the cloud action.
func cngwLlmParamRewritesV2ConfigTestAction() *cngwv20230418.AIGWLLMParamRewriteAction {
	return &cngwv20230418.AIGWLLMParamRewriteAction{
		Operate: cngwLlmParamRewritesV2ConfigTestStr("set"),
		Key:     cngwLlmParamRewritesV2ConfigTestStr(cngwLlmParamRewritesV2ConfigTestActionKey),
		Type:    cngwLlmParamRewritesV2ConfigTestStr("string"),
		Value:   cngwLlmParamRewritesV2ConfigTestStr(cngwLlmParamRewritesV2ConfigTestActionValueLiteral),
	}
}

// cngwLlmParamRewritesV2ConfigTestRule builds the cloud rule.
func cngwLlmParamRewritesV2ConfigTestRule() *cngwv20230418.AIGWLLMParamRewriteRuleV2 {
	return &cngwv20230418.AIGWLLMParamRewriteRuleV2{
		Id:         cngwLlmParamRewritesV2ConfigTestStr(cngwLlmParamRewritesV2ConfigTestRuleId),
		Location:   cngwLlmParamRewritesV2ConfigTestStr("req-body"),
		Conditions: []*cngwv20230418.AIGWLLMParamRewriteCondition{cngwLlmParamRewritesV2ConfigTestCondition()},
		Actions:    []*cngwv20230418.AIGWLLMParamRewriteAction{cngwLlmParamRewritesV2ConfigTestAction()},
	}
}

// cngwLlmParamRewritesV2ConfigTestCloudConfig builds the cloud config.
func cngwLlmParamRewritesV2ConfigTestCloudConfig() *cngwv20230418.AIGWLLMParamRewriteConfigV2 {
	return &cngwv20230418.AIGWLLMParamRewriteConfigV2{
		Schema:        cngwLlmParamRewritesV2ConfigTestStr(cngwLlmParamRewritesV2ConfigTestSchema),
		Enabled:       cngwLlmParamRewritesV2ConfigTestBool(true),
		Legacy:        cngwLlmParamRewritesV2ConfigTestBool(false),
		RequestRules:  []*cngwv20230418.AIGWLLMParamRewriteRuleV2{cngwLlmParamRewritesV2ConfigTestRule()},
		ResponseRules: nil,
	}
}

// cngwLlmParamRewritesV2ConfigTestConditionValue builds the terraform
// condition object.
func cngwLlmParamRewritesV2ConfigTestConditionValue() types.Object {
	return types.ObjectValueMust(svcngw.CngwLlmParamRewritesV2ConfigConditionAttrTypes(), map[string]attr.Value{
		"location":   types.StringValue("req-body"),
		"key":        types.StringValue(cngwLlmParamRewritesV2ConfigTestKey),
		"operator":   types.StringValue("eq"),
		"value_type": types.StringValue("boolean"),
		"value":      types.StringValue("false"),
	})
}

// cngwLlmParamRewritesV2ConfigTestActionValue builds the terraform action
// object; new_key is left null.
func cngwLlmParamRewritesV2ConfigTestActionValue() types.Object {
	return types.ObjectValueMust(svcngw.CngwLlmParamRewritesV2ConfigActionAttrTypes(), map[string]attr.Value{
		"operate": types.StringValue("set"),
		"key":     types.StringValue(cngwLlmParamRewritesV2ConfigTestActionKey),
		"type":    types.StringValue("string"),
		"value":   types.StringValue(cngwLlmParamRewritesV2ConfigTestActionValueLiteral),
		"new_key": types.StringNull(),
		"legacy":  types.BoolNull(),
	})
}

// cngwLlmParamRewritesV2ConfigTestRuleValue builds the terraform rule object.
func cngwLlmParamRewritesV2ConfigTestRuleValue() types.Object {
	conditionType := types.ObjectType{AttrTypes: svcngw.CngwLlmParamRewritesV2ConfigConditionAttrTypes()}
	actionType := types.ObjectType{AttrTypes: svcngw.CngwLlmParamRewritesV2ConfigActionAttrTypes()}

	return types.ObjectValueMust(svcngw.CngwLlmParamRewritesV2ConfigRuleAttrTypes(), map[string]attr.Value{
		"id":       types.StringValue(cngwLlmParamRewritesV2ConfigTestRuleId),
		"location": types.StringValue("req-body"),
		"conditions": types.ListValueMust(conditionType, []attr.Value{
			cngwLlmParamRewritesV2ConfigTestConditionValue(),
		}),
		"actions": types.ListValueMust(actionType, []attr.Value{
			cngwLlmParamRewritesV2ConfigTestActionValue(),
		}),
	})
}

// cngwLlmParamRewritesV2ConfigTestConfigValue builds the terraform config
// object.
func cngwLlmParamRewritesV2ConfigTestConfigValue() types.Object {
	ruleType := types.ObjectType{AttrTypes: svcngw.CngwLlmParamRewritesV2ConfigRuleAttrTypes()}

	return types.ObjectValueMust(svcngw.CngwLlmParamRewritesV2ConfigAttrTypes(), map[string]attr.Value{
		"schema":  types.StringValue(cngwLlmParamRewritesV2ConfigTestSchema),
		"enabled": types.BoolValue(true),
		"legacy":  types.BoolValue(false),
		"request_rules": types.ListValueMust(ruleType, []attr.Value{
			cngwLlmParamRewritesV2ConfigTestRuleValue(),
		}),
		"response_rules": types.ListNull(ruleType),
	})
}

// cngwLlmParamRewritesV2ConfigTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func cngwLlmParamRewritesV2ConfigTestModel() svcngw.CngwLlmParamRewritesV2ConfigResourceModel {
	return svcngw.CngwLlmParamRewritesV2ConfigResourceModel{
		Id:           types.StringValue(cngwLlmParamRewritesV2ConfigTestId),
		GatewayId:    types.StringValue(cngwLlmParamRewritesV2ConfigTestGatewayId),
		ResourceType: types.StringValue(cngwLlmParamRewritesV2ConfigTestResourceType),
		ResourceId:   types.StringValue(cngwLlmParamRewritesV2ConfigTestResourceId),
		Config:       cngwLlmParamRewritesV2ConfigTestConfigValue(),
	}
}

// cngwLlmParamRewritesV2ConfigTestCreatePlan is the plan of a real CREATE:
// the Computed id is UNKNOWN there.
func cngwLlmParamRewritesV2ConfigTestCreatePlan() svcngw.CngwLlmParamRewritesV2ConfigResourceModel {
	m := cngwLlmParamRewritesV2ConfigTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCngwLlmParamRewritesV2ConfigSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCngwLlmParamRewritesV2ConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwLlmParamRewritesV2ConfigDescribe stubs the describe API with the
// given config (nil = not configured, reported as fwHelper.ErrNotFound).
func stubCngwLlmParamRewritesV2ConfigDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, config *cngwv20230418.AIGWLLMParamRewriteConfigV2) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			Result:    config,
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})
}

// cngwLlmParamRewritesV2ConfigTestContext wires the resource to a configured
// client.
type cngwLlmParamRewritesV2ConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwLlmParamRewritesV2ConfigTestContext(t *testing.T) *cngwLlmParamRewritesV2ConfigTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwLlmParamRewritesV2ConfigResource()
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

	return &cngwLlmParamRewritesV2ConfigTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwLlmParamRewritesV2ConfigTestContext) plan(t *testing.T, m svcngw.CngwLlmParamRewritesV2ConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwLlmParamRewritesV2ConfigTestContext) state(t *testing.T, m svcngw.CngwLlmParamRewritesV2ConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwLlmParamRewritesV2ConfigCreateSuccess verifies Create takes the
// state id from the composite locator, sends the config, and records the
// cloud-reported values.
func TestCngwLlmParamRewritesV2ConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})

	describeCalls := 0
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		describeCalls++
		var result *cngwv20230418.AIGWLLMParamRewriteConfigV2
		if describeCalls > 1 {
			result = cngwLlmParamRewritesV2ConfigTestCloudConfig()
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			Result:    result,
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwLlmParamRewritesV2ConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMParamRewritesV2 request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwLlmParamRewritesV2ConfigTestGatewayId {
		t.Errorf("request gateway_id = %v, want %q", captured.GatewayId, cngwLlmParamRewritesV2ConfigTestGatewayId)
	}
	if captured.ResourceType == nil || *captured.ResourceType != cngwLlmParamRewritesV2ConfigTestResourceType {
		t.Errorf("request resource_type = %v, want %q", captured.ResourceType, cngwLlmParamRewritesV2ConfigTestResourceType)
	}
	if captured.ResourceId == nil || *captured.ResourceId != cngwLlmParamRewritesV2ConfigTestResourceId {
		t.Errorf("request resource_id = %v, want %q", captured.ResourceId, cngwLlmParamRewritesV2ConfigTestResourceId)
	}
	if captured.Config == nil || captured.Config.Schema == nil || *captured.Config.Schema != cngwLlmParamRewritesV2ConfigTestSchema {
		t.Errorf("request config schema = %+v, want %q", captured.Config, cngwLlmParamRewritesV2ConfigTestSchema)
	}
	if captured.Config == nil || len(captured.Config.RequestRules) != 1 {
		t.Fatalf("request config request_rules = %+v, want 1 rule", captured.Config)
	}
	rule := captured.Config.RequestRules[0]
	if len(rule.Conditions) != 1 || rule.Conditions[0].Key == nil || *rule.Conditions[0].Key != cngwLlmParamRewritesV2ConfigTestKey {
		t.Errorf("request condition = %+v, want key %q", rule.Conditions, cngwLlmParamRewritesV2ConfigTestKey)
	}
	if len(rule.Actions) != 1 || rule.Actions[0].Value == nil || *rule.Actions[0].Value != cngwLlmParamRewritesV2ConfigTestActionValueLiteral {
		t.Errorf("request action = %+v, want value %q", rule.Actions, cngwLlmParamRewritesV2ConfigTestActionValueLiteral)
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwLlmParamRewritesV2ConfigTestId {
		t.Errorf("id = %q, want the composite locator value %q", got.Id.ValueString(), cngwLlmParamRewritesV2ConfigTestId)
	}
	if got.Config.IsNull() {
		t.Error("config should be recorded in state")
	}
}

// TestCngwLlmParamRewritesV2ConfigCreateWarnsExisting verifies Create warns
// when the configuration already exists on the cloud side.
func TestCngwLlmParamRewritesV2ConfigCreateWarnsExisting(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, cngwLlmParamRewritesV2ConfigTestCloudConfig())

	model := cngwLlmParamRewritesV2ConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if len(createResp.Diagnostics.Warnings()) == 0 {
		t.Error("Create should warn when the configuration already exists")
	}
}

// TestCngwLlmParamRewritesV2ConfigCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCngwLlmParamRewritesV2ConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, nil)
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := cngwLlmParamRewritesV2ConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwLlmParamRewritesV2ConfigReadSuccess verifies Read addresses the
// configuration by the state id segments and refreshes every field.
func TestCngwLlmParamRewritesV2ConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	var gotGatewayId, gotResourceType, gotResourceId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		if request.GatewayId != nil {
			gotGatewayId = *request.GatewayId
		}
		if request.ResourceType != nil {
			gotResourceType = *request.ResourceType
		}
		if request.ResourceId != nil {
			gotResourceId = *request.ResourceId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			Result:    cngwLlmParamRewritesV2ConfigTestCloudConfig(),
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwLlmParamRewritesV2ConfigTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwLlmParamRewritesV2ConfigTestGatewayId)
	}
	if gotResourceType != cngwLlmParamRewritesV2ConfigTestResourceType {
		t.Errorf("Describe called with resource_type %q, want %q", gotResourceType, cngwLlmParamRewritesV2ConfigTestResourceType)
	}
	if gotResourceId != cngwLlmParamRewritesV2ConfigTestResourceId {
		t.Errorf("Describe called with resource_id %q, want %q", gotResourceId, cngwLlmParamRewritesV2ConfigTestResourceId)
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	schema, _ := got.Config.Attributes()["schema"].(types.String)
	if schema.ValueString() != cngwLlmParamRewritesV2ConfigTestSchema {
		t.Errorf("config.schema = %q, want %q", schema.ValueString(), cngwLlmParamRewritesV2ConfigTestSchema)
	}
}

// TestCngwLlmParamRewritesV2ConfigReadRecordsDrift verifies Read records the
// CLOUD value when it differs from the state.
func TestCngwLlmParamRewritesV2ConfigReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	drifted := cngwLlmParamRewritesV2ConfigTestCloudConfig()
	drifted.Enabled = cngwLlmParamRewritesV2ConfigTestBool(false)
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, drifted)

	stateModel := cngwLlmParamRewritesV2ConfigTestModel()
	stateModel.Config = types.ObjectValueMust(svcngw.CngwLlmParamRewritesV2ConfigAttrTypes(), map[string]attr.Value{
		"schema":  types.StringValue(cngwLlmParamRewritesV2ConfigTestSchema),
		"enabled": types.BoolValue(true),
		"legacy":  types.BoolValue(false),
		"request_rules": types.ListValueMust(types.ObjectType{AttrTypes: svcngw.CngwLlmParamRewritesV2ConfigRuleAttrTypes()}, []attr.Value{
			cngwLlmParamRewritesV2ConfigTestRuleValue(),
		}),
		"response_rules": types.ListNull(types.ObjectType{AttrTypes: svcngw.CngwLlmParamRewritesV2ConfigRuleAttrTypes()}),
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	enabled, _ := got.Config.Attributes()["enabled"].(types.Bool)
	if enabled.ValueBool() != false {
		t.Errorf("config.enabled = %v, want the drifted cloud value false", enabled.ValueBool())
	}
}

// TestCngwLlmParamRewritesV2ConfigReadAfterImport verifies Read fills the
// config object from the cloud when only the id is known.
func TestCngwLlmParamRewritesV2ConfigReadAfterImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, cngwLlmParamRewritesV2ConfigTestCloudConfig())

	imported := cngwLlmParamRewritesV2ConfigTestModel()
	imported.GatewayId = types.StringNull()
	imported.ResourceType = types.StringNull()
	imported.ResourceId = types.StringNull()
	imported.Config = types.ObjectNull(svcngw.CngwLlmParamRewritesV2ConfigAttrTypes())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwLlmParamRewritesV2ConfigTestGatewayId {
		t.Errorf("gateway_id = %q, want %q", got.GatewayId.ValueString(), cngwLlmParamRewritesV2ConfigTestGatewayId)
	}
	if got.ResourceType.ValueString() != cngwLlmParamRewritesV2ConfigTestResourceType {
		t.Errorf("resource_type = %q, want %q", got.ResourceType.ValueString(), cngwLlmParamRewritesV2ConfigTestResourceType)
	}
	if got.ResourceId.ValueString() != cngwLlmParamRewritesV2ConfigTestResourceId {
		t.Errorf("resource_id = %q, want %q", got.ResourceId.ValueString(), cngwLlmParamRewritesV2ConfigTestResourceId)
	}
	schema, _ := got.Config.Attributes()["schema"].(types.String)
	if schema.ValueString() != cngwLlmParamRewritesV2ConfigTestSchema {
		t.Errorf("config.schema = %q, want the cloud value %q", schema.ValueString(), cngwLlmParamRewritesV2ConfigTestSchema)
	}
}

// TestCngwLlmParamRewritesV2ConfigReadNotFound verifies that a describe
// answer without a config object (fwHelper.ErrNotFound) drops the resource
// from state.
func TestCngwLlmParamRewritesV2ConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCngwLlmParamRewritesV2ConfigReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCngwLlmParamRewritesV2ConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwLlmParamRewritesV2ConfigUpdateSuccess verifies Update shares the
// write path and keeps the id of the existing state.
func TestCngwLlmParamRewritesV2ConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, cngwLlmParamRewritesV2ConfigTestCloudConfig())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cngwLlmParamRewritesV2ConfigTestModel()),
			State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMParamRewritesV2 request is nil")
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwLlmParamRewritesV2ConfigTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwLlmParamRewritesV2ConfigTestId)
	}
}

// TestCngwLlmParamRewritesV2ConfigUpdateKeepsPlannedValues verifies the apply
// path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one.
func TestCngwLlmParamRewritesV2ConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})

	normalized := cngwLlmParamRewritesV2ConfigTestCloudConfig()
	normalized.Enabled = cngwLlmParamRewritesV2ConfigTestBool(false)
	normalized.Schema = cngwLlmParamRewritesV2ConfigTestStr("v99")
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, normalized)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cngwLlmParamRewritesV2ConfigTestModel()),
			State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	enabled, _ := got.Config.Attributes()["enabled"].(types.Bool)
	if !enabled.ValueBool() {
		t.Error("config.enabled should keep the planned value true, never the diverging cloud value")
	}
	schema, _ := got.Config.Attributes()["schema"].(types.String)
	if schema.ValueString() != cngwLlmParamRewritesV2ConfigTestSchema {
		t.Errorf("config.schema = %q, want the planned value %q", schema.ValueString(), cngwLlmParamRewritesV2ConfigTestSchema)
	}
}

// TestCngwLlmParamRewritesV2ConfigApplyKeepsOmittedLeafNull verifies the
// "previous NULL" branch of the apply merge: an omitted nested leaf stays
// null even when the cloud reports a value, and it is not sent in the write
// request.
func TestCngwLlmParamRewritesV2ConfigApplyKeepsOmittedLeafNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)
	cngwClient := patchCngwLlmParamRewritesV2ConfigSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayLLMParamRewritesV2", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) (*cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams{
			RequestId: cngwLlmParamRewritesV2ConfigTestStr("fake-request-id"),
		}}, nil
	})

	cloud := cngwLlmParamRewritesV2ConfigTestCloudConfig()
	cloud.RequestRules[0].Actions[0].NewKey = cngwLlmParamRewritesV2ConfigTestStr("modelAPI")
	stubCngwLlmParamRewritesV2ConfigDescribe(patches, cngwClient, cloud)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, cngwLlmParamRewritesV2ConfigTestModel()),
		State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil || captured.Config == nil || len(captured.Config.RequestRules) != 1 || len(captured.Config.RequestRules[0].Actions) != 1 {
		t.Fatal("ModifyCloudNativeAPIGatewayLLMParamRewritesV2 request is missing the nested action")
	}
	action := captured.Config.RequestRules[0].Actions[0]
	if action.NewKey != nil {
		t.Errorf("new_key = %q, want it omitted from the request (planned null)", *action.NewKey)
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	rules, _ := got.Config.Attributes()["request_rules"].(types.List)
	if len(rules.Elements()) != 1 {
		t.Fatalf("state request_rules = %v, want 1 rule", rules)
	}
	rule, _ := rules.Elements()[0].(types.Object)
	actions, _ := rule.Attributes()["actions"].(types.List)
	if len(actions.Elements()) != 1 {
		t.Fatalf("state actions = %v, want 1 action", actions)
	}
	stateAction, _ := actions.Elements()[0].(types.Object)
	newKey, _ := stateAction.Attributes()["new_key"].(types.String)
	if !newKey.IsNull() {
		t.Errorf("state new_key = %v, want it to stay null (planned null, never the cloud value)", newKey)
	}
}

// TestCngwLlmParamRewritesV2ConfigDeleteIsNoop verifies Delete calls no API:
// the configuration lives and dies with its parent resource.
func TestCngwLlmParamRewritesV2ConfigDeleteIsNoop(t *testing.T) {
	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// TestCngwLlmParamRewritesV2ConfigImportState verifies the composite id is
// split into the three locator attributes and a malformed id is rejected.
func TestCngwLlmParamRewritesV2ConfigImportState(t *testing.T) {
	ctx := newCngwLlmParamRewritesV2ConfigTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwLlmParamRewritesV2ConfigTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svcngw.CngwLlmParamRewritesV2ConfigResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwLlmParamRewritesV2ConfigTestGatewayId {
		t.Errorf("gateway_id = %q, want %q", got.GatewayId.ValueString(), cngwLlmParamRewritesV2ConfigTestGatewayId)
	}
	if got.ResourceType.ValueString() != cngwLlmParamRewritesV2ConfigTestResourceType {
		t.Errorf("resource_type = %q, want %q", got.ResourceType.ValueString(), cngwLlmParamRewritesV2ConfigTestResourceType)
	}
	if got.ResourceId.ValueString() != cngwLlmParamRewritesV2ConfigTestResourceId {
		t.Errorf("resource_id = %q, want %q", got.ResourceId.ValueString(), cngwLlmParamRewritesV2ConfigTestResourceId)
	}

	var invalidResp resource.ImportStateResponse
	invalidResp.State = ctx.state(t, cngwLlmParamRewritesV2ConfigTestModel())
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "only-one-segment"}, &invalidResp)
	if !invalidResp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject a malformed composite id")
	}
}
