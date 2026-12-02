package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

func csipOperateRiskRulePolicyStr(v string) *string { return &v }
func csipOperateRiskRulePolicyBool(v bool) *bool    { return &v }
func csipOperateRiskRulePolicyInt64(v int64) *int64 { return &v }

// csipOperateRiskRulePolicyConfigType mirrors EVERY attribute of the schema.
func csipOperateRiskRulePolicyConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"operate_type": tftypes.String,
		"rule_ids":     tftypes.Set{ElementType: tftypes.String},
		"check_all":    tftypes.Bool,
		"member_id":    tftypes.Set{ElementType: tftypes.String},
		"user_app_id":  tftypes.Number,
	}}
}

// csipOperateRiskRulePolicyTestConfig holds the raw input of one invoke: a nil
// field leaves the corresponding attribute null.
type csipOperateRiskRulePolicyTestConfig struct {
	operateType *string
	ruleIds     []string
	checkAll    *bool
	memberId    []string
	userAppId   *int64
}

// buildCsipOperateRiskRulePolicyConfig builds the raw config value.
func buildCsipOperateRiskRulePolicyConfig(c csipOperateRiskRulePolicyTestConfig) tftypes.Value {
	operateType := tftypes.NewValue(tftypes.String, nil)
	if c.operateType != nil {
		operateType = tftypes.NewValue(tftypes.String, *c.operateType)
	}

	ruleIds := tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, nil)
	if c.ruleIds != nil {
		elems := make([]tftypes.Value, 0, len(c.ruleIds))
		for _, v := range c.ruleIds {
			elems = append(elems, tftypes.NewValue(tftypes.String, v))
		}
		ruleIds = tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, elems)
	}

	checkAll := tftypes.NewValue(tftypes.Bool, nil)
	if c.checkAll != nil {
		checkAll = tftypes.NewValue(tftypes.Bool, *c.checkAll)
	}

	memberId := tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, nil)
	if c.memberId != nil {
		elems := make([]tftypes.Value, 0, len(c.memberId))
		for _, v := range c.memberId {
			elems = append(elems, tftypes.NewValue(tftypes.String, v))
		}
		memberId = tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, elems)
	}

	userAppId := tftypes.NewValue(tftypes.Number, nil)
	if c.userAppId != nil {
		userAppId = tftypes.NewValue(tftypes.Number, *c.userAppId)
	}

	return tftypes.NewValue(csipOperateRiskRulePolicyConfigType(), map[string]tftypes.Value{
		"operate_type": operateType,
		"rule_ids":     ruleIds,
		"check_all":    checkAll,
		"member_id":    memberId,
		"user_app_id":  userAppId,
	})
}

// patchCsipOperateRiskRulePolicySdkClient stubs the client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipOperateRiskRulePolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	return csipClient
}

// csipOperateRiskRulePolicyTestContext wires the action to a configured client.
type csipOperateRiskRulePolicyTestContext struct {
	action action.Action
	schema schema.Schema
	client *connectivity.TencentCloudClient
}

func newCsipOperateRiskRulePolicyTestContext(t *testing.T) *csipOperateRiskRulePolicyTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	act := svcsip.NewCsipOperateRiskRulePolicy()
	configured, ok := act.(action.ActionWithConfigure)
	if !ok {
		t.Fatalf("action does not implement action.ActionWithConfigure")
	}

	var configureResp action.ConfigureResponse
	configured.Configure(
		context.Background(),
		action.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure action: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp action.SchemaResponse
	act.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &csipOperateRiskRulePolicyTestContext{action: act, schema: schemaResp.Schema, client: client}
}

// invoke runs the action against the given raw config.
func (c *csipOperateRiskRulePolicyTestContext) invoke(raw tftypes.Value) *action.InvokeResponse {
	var resp action.InvokeResponse
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp
}

// TestCsipOperateRiskRulePolicyMetadataAndSchema verifies the type name and
// the action-specific schema shape: required input, no id, no timeouts block
// (purely synchronous action).
func TestCsipOperateRiskRulePolicyMetadataAndSchema(t *testing.T) {
	ctx := newCsipOperateRiskRulePolicyTestContext(t)

	var metaResp action.MetadataResponse
	ctx.action.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_csip_operate_risk_rule_policy" {
		t.Errorf("type name = %q, want tencentcloud_csip_operate_risk_rule_policy", metaResp.TypeName)
	}

	operateType, ok := ctx.schema.Attributes["operate_type"].(schema.StringAttribute)
	if !ok || !operateType.Required {
		t.Errorf("operate_type must be a Required string attribute")
	}
	for _, name := range []string{"rule_ids", "check_all", "member_id", "user_app_id"} {
		attr, ok := ctx.schema.Attributes[name]
		if !ok {
			t.Errorf("schema must declare %s", name)
			continue
		}
		if !attr.IsOptional() {
			t.Errorf("%s must be an Optional attribute", name)
		}
	}
	if _, ok := ctx.schema.Attributes["id"]; ok {
		t.Error("an action has no state: the schema must not declare an id attribute")
	}
	if _, ok := ctx.schema.Blocks["timeouts"]; ok {
		t.Error("a purely synchronous action must not declare a timeouts block")
	}
}

// TestCsipOperateRiskRulePolicyInvokeSuccess verifies every input reaches
// the API request.
func TestCsipOperateRiskRulePolicyInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOperateRiskRulePolicyTestContext(t)
	csipClient := patchCsipOperateRiskRulePolicySdkClient(patches, ctx.client)

	var captured *csipv20221121.OperateRiskRulePolicyRequest
	patches.ApplyMethodFunc(csipClient, "OperateRiskRulePolicyWithContext", func(_ context.Context, request *csipv20221121.OperateRiskRulePolicyRequest) (*csipv20221121.OperateRiskRulePolicyResponse, error) {
		captured = request

		return &csipv20221121.OperateRiskRulePolicyResponse{Response: &csipv20221121.OperateRiskRulePolicyResponseParams{
			Message:   csipOperateRiskRulePolicyStr("ok"),
			RequestId: csipOperateRiskRulePolicyStr("fake-request-id"),
		}}, nil
	})

	resp := ctx.invoke(buildCsipOperateRiskRulePolicyConfig(csipOperateRiskRulePolicyTestConfig{
		operateType: csipOperateRiskRulePolicyStr("enable"),
		ruleIds:     []string{"tc-001", "tc-002"},
		checkAll:    csipOperateRiskRulePolicyBool(false),
		memberId:    []string{"mem-6wfo0fzks3"},
		userAppId:   csipOperateRiskRulePolicyInt64(14323111),
	}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("OperateRiskRulePolicy request is nil")
	}
	if captured.OperateType == nil || *captured.OperateType != "enable" {
		t.Errorf("request OperateType = %v, want %q", captured.OperateType, "enable")
	}
	if len(captured.RuleIDs) != 2 || *captured.RuleIDs[0] != "tc-001" || *captured.RuleIDs[1] != "tc-002" {
		t.Errorf("request RuleIDs = %v, want [tc-001 tc-002]", captured.RuleIDs)
	}
	if captured.CheckAll == nil || *captured.CheckAll != false {
		t.Errorf("request CheckAll = %v, want false", captured.CheckAll)
	}
	if len(captured.MemberId) != 1 || *captured.MemberId[0] != "mem-6wfo0fzks3" {
		t.Errorf("request MemberId = %v, want [mem-6wfo0fzks3]", captured.MemberId)
	}
	if captured.UserAppID == nil || *captured.UserAppID != 14323111 {
		t.Errorf("request UserAppID = %v, want 14323111", captured.UserAppID)
	}
}

// TestCsipOperateRiskRulePolicyInvokeMissingOperateType verifies a missing
// required input fails before any API is called.
func TestCsipOperateRiskRulePolicyInvokeMissingOperateType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOperateRiskRulePolicyTestContext(t)
	csipClient := patchCsipOperateRiskRulePolicySdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(csipClient, "OperateRiskRulePolicyWithContext", func(_ context.Context, request *csipv20221121.OperateRiskRulePolicyRequest) (*csipv20221121.OperateRiskRulePolicyResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.invoke(buildCsipOperateRiskRulePolicyConfig(csipOperateRiskRulePolicyTestConfig{}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail without operate_type")
	}
	if called {
		t.Error("no API may be called when the required input is missing")
	}
}

// TestCsipOperateRiskRulePolicyInvokeApiError verifies an API failure surfaces
// as an error diagnostic.
func TestCsipOperateRiskRulePolicyInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipOperateRiskRulePolicyTestContext(t)
	csipClient := patchCsipOperateRiskRulePolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "OperateRiskRulePolicyWithContext", func(_ context.Context, request *csipv20221121.OperateRiskRulePolicyRequest) (*csipv20221121.OperateRiskRulePolicyResponse, error) {
		return nil, fmt.Errorf("[TencentCloudSDKError] Code=InvalidParameterValue, Message=invalid operate type")
	})

	resp := ctx.invoke(buildCsipOperateRiskRulePolicyConfig(csipOperateRiskRulePolicyTestConfig{
		operateType: csipOperateRiskRulePolicyStr("enable"),
	}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail on an API error")
	}
	if got := resp.Diagnostics.Errors()[0].Summary(); got != "Operating CSIP risk rule policy" {
		t.Errorf("error summary = %q, want %q", got, "Operating CSIP risk rule policy")
	}
}
