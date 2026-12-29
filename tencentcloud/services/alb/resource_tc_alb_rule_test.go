package alb_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albRuleTestId             = "rule-12345"
	albRuleTestLoadBalancerId = "alb-12345"
	albRuleTestListenerId     = "lst-12345"
	// albRuleTestCompositeId is the state id: the rule API addresses a rule by
	// the load balancer, the listener and the rule id, so the id is parent
	// first and import takes the same shape.
	albRuleTestCompositeId     = "alb-12345#lst-12345#rule-12345"
	albRuleTestPriority        = 100
	albRuleTestRenamedPriority = 50
	albRuleTestRuleName        = "tf-example-rule"
	albRuleTestRequestId       = "req-12345"
	albRuleTestTargetGroupId   = "lbtg-12345"
	albRuleTestActionType      = "TargetGroup"
	albRuleTestActionOrder     = 1
	albRuleTestWeight          = 10
	albRuleTestTagKey          = "team"
	albRuleTestTagValue        = "tf"
	albRuleTestDriftedTagKey   = "drifted"
	albRuleTestDriftedTagValue = "cloud"
	albRuleTestConditionType   = "Path"
	albRuleTestPath            = "/example"
)

// albRuleStr returns a pointer to the given string.
func albRuleStr(v string) *string { return &v }

// albRuleInt64 returns a pointer to the given int64.
func albRuleInt64(v int64) *int64 { return &v }

// albRuleTestTimeoutsAttrTypes mirrors the timeouts block attributes declared
// by the resource schema.
func albRuleTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albRuleTestTagAttrTypes mirrors the tags element object type.
func albRuleTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albRuleTestFixedResponseConfigAttrTypes mirrors the fixed_response_config
// object type.
func albRuleTestFixedResponseConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http_code":    types.Int64Type,
		"content":      types.StringType,
		"content_type": types.StringType,
	}
}

// albRuleTestInsertHeaderConfigAttrTypes mirrors the insert_header_config
// object type.
func albRuleTestInsertHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":        types.StringType,
		"value":      types.StringType,
		"value_type": types.StringType,
	}
}

// albRuleTestRedirectConfigAttrTypes mirrors the redirect_config object type.
func albRuleTestRedirectConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http_code": types.Int64Type,
		"host":      types.StringType,
		"path":      types.StringType,
		"port":      types.StringType,
		"protocol":  types.StringType,
		"query":     types.StringType,
	}
}

// albRuleTestRemoveHeaderConfigAttrTypes mirrors the remove_header_config
// object type.
func albRuleTestRemoveHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key": types.StringType,
	}
}

// albRuleTestRewriteConfigAttrTypes mirrors the rewrite_config object type.
func albRuleTestRewriteConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host":  types.StringType,
		"path":  types.StringType,
		"query": types.StringType,
	}
}

// albRuleTestTargetGroupTupleAttrTypes mirrors the target_groups element
// object type.
func albRuleTestTargetGroupTupleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}
}

// albRuleTestTargetGroupStickySessionAttrTypes mirrors the
// target_group_sticky_session object type.
func albRuleTestTargetGroupStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}
}

// albRuleTestTargetGroupConfigAttrTypes mirrors the target_group_config object
// type.
func albRuleTestTargetGroupConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_groups":               types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleTestTargetGroupTupleAttrTypes()}},
		"target_group_sticky_session": types.ObjectType{AttrTypes: albRuleTestTargetGroupStickySessionAttrTypes()},
	}
}

// albRuleTestActionAttrTypes mirrors the actions element object type.
func albRuleTestActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"order":                 types.Int64Type,
		"type":                  types.StringType,
		"fixed_response_config": types.ObjectType{AttrTypes: albRuleTestFixedResponseConfigAttrTypes()},
		"insert_header_config":  types.ObjectType{AttrTypes: albRuleTestInsertHeaderConfigAttrTypes()},
		"redirect_config":       types.ObjectType{AttrTypes: albRuleTestRedirectConfigAttrTypes()},
		"remove_header_config":  types.ObjectType{AttrTypes: albRuleTestRemoveHeaderConfigAttrTypes()},
		"rewrite_config":        types.ObjectType{AttrTypes: albRuleTestRewriteConfigAttrTypes()},
		"target_group_config":   types.ObjectType{AttrTypes: albRuleTestTargetGroupConfigAttrTypes()},
	}
}

// albRuleTestCookieAttrTypes mirrors the cookie_config element object type.
func albRuleTestCookieAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
}

// albRuleTestHeaderConfigAttrTypes mirrors the header_config object type.
func albRuleTestHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":    types.StringType,
		"values": types.SetType{ElemType: types.StringType},
	}
}

// albRuleTestQueryStringAttrTypes mirrors the query_string_config element
// object type.
func albRuleTestQueryStringAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
}

// albRuleTestConditionAttrTypes mirrors the conditions element object type.
func albRuleTestConditionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":                types.StringType,
		"cookie_config":       types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleTestCookieAttrTypes()}},
		"header_config":       types.ObjectType{AttrTypes: albRuleTestHeaderConfigAttrTypes()},
		"host_config":         types.SetType{ElemType: types.StringType},
		"method_config":       types.SetType{ElemType: types.StringType},
		"path_config":         types.SetType{ElemType: types.StringType},
		"query_string_config": types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleTestQueryStringAttrTypes()}},
		"source_ip_config":    types.SetType{ElemType: types.StringType},
	}
}

// albRuleTestActions builds the actions set of the fixture model.
func albRuleTestActions() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestActionAttrTypes(), map[string]attr.Value{
			"order":                 types.Int64Value(albRuleTestActionOrder),
			"type":                  types.StringValue(albRuleTestActionType),
			"fixed_response_config": types.ObjectNull(albRuleTestFixedResponseConfigAttrTypes()),
			"insert_header_config":  types.ObjectNull(albRuleTestInsertHeaderConfigAttrTypes()),
			"redirect_config":       types.ObjectNull(albRuleTestRedirectConfigAttrTypes()),
			"remove_header_config":  types.ObjectNull(albRuleTestRemoveHeaderConfigAttrTypes()),
			"rewrite_config":        types.ObjectNull(albRuleTestRewriteConfigAttrTypes()),
			"target_group_config": types.ObjectValueMust(albRuleTestTargetGroupConfigAttrTypes(), map[string]attr.Value{
				"target_groups": types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestTargetGroupTupleAttrTypes()}, []attr.Value{
					types.ObjectValueMust(albRuleTestTargetGroupTupleAttrTypes(), map[string]attr.Value{
						"target_group_id": types.StringValue(albRuleTestTargetGroupId),
						"weight":          types.Int64Value(albRuleTestWeight),
					}),
				}),
				"target_group_sticky_session": types.ObjectNull(albRuleTestTargetGroupStickySessionAttrTypes()),
			}),
		}),
	})
}

// albRuleTestConditions builds the conditions set of the fixture model.
func albRuleTestConditions() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestConditionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestConditionAttrTypes(), map[string]attr.Value{
			"type":                types.StringValue(albRuleTestConditionType),
			"cookie_config":       types.SetNull(types.ObjectType{AttrTypes: albRuleTestCookieAttrTypes()}),
			"header_config":       types.ObjectNull(albRuleTestHeaderConfigAttrTypes()),
			"host_config":         types.SetNull(types.StringType),
			"method_config":       types.SetNull(types.StringType),
			"path_config":         types.SetValueMust(types.StringType, []attr.Value{types.StringValue(albRuleTestPath)}),
			"query_string_config": types.SetNull(types.ObjectType{AttrTypes: albRuleTestQueryStringAttrTypes()}),
			"source_ip_config":    types.SetNull(types.StringType),
		}),
	})
}

// albRuleTestTags builds the tags set of the fixture model.
func albRuleTestTags() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(albRuleTestTagKey),
			"tag_value": types.StringValue(albRuleTestTagValue),
		}),
	})
}

// albRuleTestModel builds the terraform model used for plan/state.
func albRuleTestModel() svalb.AlbRuleResourceModel {
	return svalb.AlbRuleResourceModel{
		Id:             types.StringValue(albRuleTestCompositeId),
		LoadBalancerId: types.StringValue(albRuleTestLoadBalancerId),
		ListenerId:     types.StringValue(albRuleTestListenerId),
		Actions:        albRuleTestActions(),
		Conditions:     albRuleTestConditions(),
		Priority:       types.Int64Value(albRuleTestPriority),
		Direction:      types.StringValue("Request"),
		RuleName:       types.StringValue(albRuleTestRuleName),
		Tags:           albRuleTestTags(),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			albRuleTestTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// albRuleTestItem builds the DescribeRules response item.
func albRuleTestItem() *albv20251030.RuleOutput {
	return &albv20251030.RuleOutput{
		RuleId:    albRuleStr(albRuleTestId),
		Priority:  albRuleInt64(albRuleTestPriority),
		Direction: albRuleStr("Request"),
		RuleName:  albRuleStr(albRuleTestRuleName),
		Actions: []*albv20251030.RuleAction{{
			Order: albRuleInt64(albRuleTestActionOrder),
			Type:  albRuleStr(albRuleTestActionType),
			TargetGroupConfig: &albv20251030.TargetGroupConfig{
				TargetGroups: []*albv20251030.TargetGroupTuple{{
					TargetGroupId: albRuleStr(albRuleTestTargetGroupId),
					Weight:        albRuleInt64(albRuleTestWeight),
				}},
			},
		}},
		Conditions: []*albv20251030.RuleCondition{{
			Type:       albRuleStr(albRuleTestConditionType),
			PathConfig: []*string{albRuleStr(albRuleTestPath)},
		}},
		Tags: []*albv20251030.TagInfo{{
			TagKey:   albRuleStr(albRuleTestTagKey),
			TagValue: albRuleStr(albRuleTestTagValue),
		}},
	}
}

// assertAlbRuleModel asserts the identity, the configurable attributes and
// the read-back values of the fixture model.
func assertAlbRuleModel(t *testing.T, m svalb.AlbRuleResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albRuleTestCompositeId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albRuleTestCompositeId)
	}
	if m.LoadBalancerId.ValueString() != albRuleTestLoadBalancerId {
		t.Errorf("load_balancer_id = %q, want %q", m.LoadBalancerId.ValueString(), albRuleTestLoadBalancerId)
	}
	if m.ListenerId.ValueString() != albRuleTestListenerId {
		t.Errorf("listener_id = %q, want %q", m.ListenerId.ValueString(), albRuleTestListenerId)
	}
	if m.Priority.ValueInt64() != albRuleTestPriority {
		t.Errorf("priority = %d, want %d", m.Priority.ValueInt64(), albRuleTestPriority)
	}
	if m.Direction.ValueString() != "Request" {
		t.Errorf("direction = %q, want Request", m.Direction.ValueString())
	}
	if m.RuleName.ValueString() != albRuleTestRuleName {
		t.Errorf("rule_name = %q, want %q", m.RuleName.ValueString(), albRuleTestRuleName)
	}

	var tags []svalb.AlbRuleTagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albRuleTestTagKey || tags[0].TagValue.ValueString() != albRuleTestTagValue {
		t.Errorf("tags = %v, want [%q: %q]", tags, albRuleTestTagKey, albRuleTestTagValue)
	}

	var actions []svalb.AlbRuleActionModel
	if diags := m.Actions.ElementsAs(context.Background(), &actions, false); diags.HasError() {
		t.Fatalf("actions: %v", diags.Errors())
	}
	if len(actions) != 1 || actions[0].Type.ValueString() != albRuleTestActionType || actions[0].Order.ValueInt64() != albRuleTestActionOrder {
		t.Fatalf("actions = %v, want one %q action with order %d", actions, albRuleTestActionType, albRuleTestActionOrder)
	}

	var conditions []svalb.AlbRuleConditionModel
	if diags := m.Conditions.ElementsAs(context.Background(), &conditions, false); diags.HasError() {
		t.Fatalf("conditions: %v", diags.Errors())
	}
	if len(conditions) != 1 || conditions[0].Type.ValueString() != albRuleTestConditionType {
		t.Fatalf("conditions = %v, want one %q condition", conditions, albRuleTestConditionType)
	}
}

// albRuleTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type albRuleTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbRuleTestContext(t *testing.T) *albRuleTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbRuleResource()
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

	return &albRuleTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albRuleTestContext) plan(t *testing.T, m svalb.AlbRuleResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albRuleTestContext) state(t *testing.T, m svalb.AlbRuleResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func (c *albRuleTestContext) config(t *testing.T, m svalb.AlbRuleResourceModel) tfsdk.Config {
	t.Helper()

	plan := c.plan(t, m)
	return tfsdk.Config{Schema: c.schema, Raw: plan.Raw}
}

// patchAlbRuleSdkClient stubs the versioned client accessor and returns the
// mock SDK client whose methods the test patches next.
func patchAlbRuleSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbRuleAsyncJob stubs the async job poll with a fixed status. A status
// of "Succeeded" terminates the wait on the first poll; "Processing" never
// reaches a terminal state, so the wait ends at the short user timeout.
func stubAlbRuleAsyncJob(patches *gomonkey.Patches, albClient *albv20251030.Client, status string, calls *int) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		if calls != nil {
			*calls++
		}

		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{{
				ApiName:   albRuleStr("CreateRules"),
				RequestId: albRuleStr(albRuleTestRequestId),
				Status:    albRuleStr(status),
			}},
			RequestId: albRuleStr("fake-describe-async-jobs-request-id"),
		}}, nil
	})
}

// stubAlbRuleDescribeRules stubs the rule describe with a fixed rule list.
func stubAlbRuleDescribeRules(patches *gomonkey.Patches, albClient *albv20251030.Client, rules []*albv20251030.RuleOutput) {
	patches.ApplyMethodFunc(albClient, "DescribeRulesWithContext", func(_ context.Context, req *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{
			Rules:     rules,
			RequestId: albRuleStr("fake-describe-rules-request-id"),
		}}, nil
	})
}

// TestAlbRuleCreateSuccess verifies that Create sends all request fields,
// tracks the returned rule id, waits for the async job and refreshes the
// state from the read-back.
func TestAlbRuleCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	// The cloud answers with a DIVERGING direction: the plan value is known,
	// so the state must keep it verbatim (an Update that adopted the cloud
	// value would fail the apply consistency check).
	item := albRuleTestItem()
	item.Direction = albRuleStr("Response")
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{item})

	model := albRuleTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateRules request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albRuleTestLoadBalancerId {
		t.Errorf("create request load_balancer_id = %v, want %q", captured.LoadBalancerId, albRuleTestLoadBalancerId)
	}
	if captured.ListenerId == nil || *captured.ListenerId != albRuleTestListenerId {
		t.Errorf("create request listener_id = %v, want %q", captured.ListenerId, albRuleTestListenerId)
	}
	if captured.ClientToken == nil || *captured.ClientToken == "" {
		t.Error("create request client_token should be generated internally")
	}
	if len(captured.Rules) != 1 {
		t.Fatalf("create request rules = %v, want exactly one rule", captured.Rules)
	}
	rule := captured.Rules[0]
	if rule.Priority == nil || *rule.Priority != albRuleTestPriority {
		t.Errorf("create request priority = %v, want %d", rule.Priority, albRuleTestPriority)
	}
	if rule.Direction == nil || *rule.Direction != "Request" {
		t.Errorf("create request direction = %v, want Request", rule.Direction)
	}
	if rule.RuleName == nil || *rule.RuleName != albRuleTestRuleName {
		t.Errorf("create request rule_name = %v, want %q", rule.RuleName, albRuleTestRuleName)
	}
	if len(rule.Actions) != 1 || rule.Actions[0].Type == nil || *rule.Actions[0].Type != albRuleTestActionType {
		t.Errorf("create request actions = %v, want one %q action", rule.Actions, albRuleTestActionType)
	}
	if len(rule.Conditions) != 1 || rule.Conditions[0].Type == nil || *rule.Conditions[0].Type != albRuleTestConditionType {
		t.Errorf("create request conditions = %v, want one %q condition", rule.Conditions, albRuleTestConditionType)
	}
	if len(rule.Tags) != 1 || rule.Tags[0].TagKey == nil || *rule.Tags[0].TagKey != albRuleTestTagKey {
		t.Errorf("create request tags = %v, want one %q tag", rule.Tags, albRuleTestTagKey)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbRuleModel(t, got)
}

// TestAlbRuleCreateOmittedComputedAdoptsCloud verifies the Optional+Computed
// shape of direction / rule_name / tags: when the config omits them the plan
// is unknown, the create request carries none, and the state adopts the
// cloud value — an unknown value never reaches the state.
func TestAlbRuleCreateOmittedComputedAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestItem()})

	model := albRuleTestModel()
	model.Direction = types.StringUnknown()
	model.RuleName = types.StringUnknown()
	model.Tags = types.SetUnknown(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateRules request is nil")
	}
	if len(captured.Rules) != 1 {
		t.Fatalf("create request rules = %v, want exactly one rule", captured.Rules)
	}
	if captured.Rules[0].Direction != nil {
		t.Errorf("create request direction = %v, want none (omitted from the config)", captured.Rules[0].Direction)
	}
	if captured.Rules[0].RuleName != nil {
		t.Errorf("create request rule_name = %v, want none (omitted from the config)", captured.Rules[0].RuleName)
	}
	if captured.Rules[0].Tags != nil {
		t.Errorf("create request tags = %v, want none (omitted from the config)", captured.Rules[0].Tags)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Direction.ValueString() != "Request" {
		t.Errorf("direction = %q, want the cloud value Request (planned unknown)", got.Direction.ValueString())
	}
	if got.RuleName.ValueString() != albRuleTestRuleName {
		t.Errorf("rule_name = %q, want the cloud value %q (planned unknown)", got.RuleName.ValueString(), albRuleTestRuleName)
	}

	var tags []svalb.AlbRuleTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albRuleTestTagKey || tags[0].TagValue.ValueString() != albRuleTestTagValue {
		t.Errorf("tags = %v, want the cloud value [%q: %q] (planned unknown)", tags, albRuleTestTagKey, albRuleTestTagValue)
	}
}

// TestAlbRuleCreateEmptyRuleId verifies that Create fails loudly when the API
// returns no rule id.
func TestAlbRuleCreateEmptyRuleId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albRuleTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty rule id")
	}
}

// TestAlbRuleCreateWaitTimeout verifies that a task which never reaches its
// terminal state ends the apply with an error once the (short) user timeout
// elapses.
func TestAlbRuleCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Processing", nil)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albRuleTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the async job never reaches its terminal state")
	}
}

// TestAlbRuleCreateApiError verifies API failures surface as errors.
func TestAlbRuleCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albRuleTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbRuleReadSuccess verifies Read refreshes the leaf fields.
func TestAlbRuleReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var gotLoadBalancerId, gotListenerId, gotRuleId string
	patches.ApplyMethodFunc(albClient, "DescribeRulesWithContext", func(_ context.Context, req *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		if len(req.RuleIds) != 1 || req.RuleIds[0] == nil {
			t.Errorf("expected the rule id filter to be passed")
		} else {
			gotRuleId = *req.RuleIds[0]
		}
		if req.LoadBalancerId != nil {
			gotLoadBalancerId = *req.LoadBalancerId
		}
		if req.ListenerId != nil {
			gotListenerId = *req.ListenerId
		}

		return &albv20251030.DescribeRulesResponse{Response: &albv20251030.DescribeRulesResponseParams{
			Rules:     []*albv20251030.RuleOutput{albRuleTestItem()},
			RequestId: albRuleStr("fake-describe-rules-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albRuleTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	// The parent addressing segments come from the composite id.
	if gotLoadBalancerId != albRuleTestLoadBalancerId || gotListenerId != albRuleTestListenerId {
		t.Errorf("DescribeRules called with %s/%s, want %s/%s", gotLoadBalancerId, gotListenerId, albRuleTestLoadBalancerId, albRuleTestListenerId)
	}
	if gotRuleId != albRuleTestId {
		t.Errorf("DescribeRules called with rule id %q, want %q", gotRuleId, albRuleTestId)
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbRuleModel(t, got)
}

// TestAlbRuleReadDetectsTagsDrift verifies a user-configurable collection is
// refreshed from the cloud: the state holds [team: tf], the cloud now answers
// [drifted: cloud], and Read must record the cloud value so a change made
// outside Terraform shows up in the next plan.
func TestAlbRuleReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	drifted := albRuleTestItem()
	drifted.Tags = []*albv20251030.TagInfo{{
		TagKey:   albRuleStr(albRuleTestDriftedTagKey),
		TagValue: albRuleStr(albRuleTestDriftedTagValue),
	}}
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{drifted})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albRuleTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var tags []svalb.AlbRuleTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albRuleTestDriftedTagKey || tags[0].TagValue.ValueString() != albRuleTestDriftedTagValue {
		t.Errorf("tags = %v, want the cloud value [%q: %q]", tags, albRuleTestDriftedTagKey, albRuleTestDriftedTagValue)
	}
}

// TestAlbRuleReadNotFound verifies that a describe list without the tracked
// rule drops the resource from state (confirmed not-found).
func TestAlbRuleReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	stubAlbRuleDescribeRules(patches, albClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albRuleTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the rule is confirmed gone")
	}
}

// TestAlbRuleReadResourceNotFoundError verifies the ResourceNotFound API
// error (the form the cloud actually reports a missing rule with) is
// translated into "not found", so Read removes the resource from state
// instead of failing the refresh.
func TestAlbRuleReadResourceNotFoundError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeRulesWithContext", func(_ context.Context, req *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND, "the rule does not exist", albRuleTestRequestId)
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albRuleTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error when the rule is confirmed gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the rule is confirmed gone")
	}
}

// TestAlbRuleReadApiError verifies a transport failure surfaces as an error
// diagnostic and keeps the resource in state.
func TestAlbRuleReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeRulesWithContext", func(_ context.Context, req *albv20251030.DescribeRulesRequest) (*albv20251030.DescribeRulesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albRuleTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestAlbRuleUpdateSuccess verifies Update sends the PLANNED value to the
// modify request, waits for the async job, keeps every KNOWN planned value
// verbatim and resolves the UNKNOWN Optional+Computed value from the
// read-back.
func TestAlbRuleUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyRulesAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyRulesAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyRulesAttributesRequest) (*albv20251030.ModifyRulesAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyRulesAttributesResponse{Response: &albv20251030.ModifyRulesAttributesResponseParams{
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	// The cloud answers with a DIVERGING direction and rule name: known
	// planned values must stay verbatim, only the UNKNOWN rule_name (the
	// config omitted it) adopts the read-back value.
	item := albRuleTestItem()
	item.Direction = albRuleStr("Response")
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{item})

	plannedModel := albRuleTestModel()
	plannedModel.Priority = types.Int64Value(albRuleTestRenamedPriority)
	plannedModel.RuleName = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albRuleTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRulesAttributes request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albRuleTestLoadBalancerId {
		t.Errorf("update request load_balancer_id = %v, want %q", captured.LoadBalancerId, albRuleTestLoadBalancerId)
	}
	if captured.ListenerId == nil || *captured.ListenerId != albRuleTestListenerId {
		t.Errorf("update request listener_id = %v, want %q", captured.ListenerId, albRuleTestListenerId)
	}
	if len(captured.Rules) != 1 {
		t.Fatalf("update request rules = %v, want exactly one rule", captured.Rules)
	}
	rule := captured.Rules[0]
	if rule.RuleId == nil || *rule.RuleId != albRuleTestId {
		t.Errorf("update request rule id = %v, want %q", rule.RuleId, albRuleTestId)
	}
	if rule.Priority == nil || *rule.Priority != albRuleTestRenamedPriority {
		t.Errorf("update request priority = %v, want %d", rule.Priority, albRuleTestRenamedPriority)
	}
	if rule.RuleName != nil {
		t.Errorf("update request rule_name = %v, want none (planned unknown, not sent)", rule.RuleName)
	}
	if len(rule.Actions) != 1 || rule.Actions[0].Type == nil || *rule.Actions[0].Type != albRuleTestActionType {
		t.Errorf("update request actions = %v, want one %q action", rule.Actions, albRuleTestActionType)
	}
	if len(rule.Conditions) != 1 || rule.Conditions[0].Type == nil || *rule.Conditions[0].Type != albRuleTestConditionType {
		t.Errorf("update request conditions = %v, want one %q condition", rule.Conditions, albRuleTestConditionType)
	}

	var got svalb.AlbRuleResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albRuleTestCompositeId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albRuleTestCompositeId)
	}
	if got.Priority.ValueInt64() != albRuleTestRenamedPriority {
		t.Errorf("priority = %d, want the planned %d", got.Priority.ValueInt64(), albRuleTestRenamedPriority)
	}
	if got.Direction.ValueString() != "Request" {
		t.Errorf("direction = %q, want the planned value Request (never the diverging cloud value)", got.Direction.ValueString())
	}
	if got.RuleName.ValueString() != albRuleTestRuleName {
		t.Errorf("rule_name = %q, want the read-back value %q (planned unknown)", got.RuleName.ValueString(), albRuleTestRuleName)
	}
}

// TestAlbRuleUpdateTimeoutsOnly verifies that a plan differing from the state
// in the `timeouts` block alone calls NO write API: no attribute the modify
// API covers changed. The read-back still runs and the new state is written.
func TestAlbRuleUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyRulesAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyRulesAttributesRequest) (*albv20251030.ModifyRulesAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestItem()})

	plannedModel := albRuleTestModel()
	// The config-omitted rule_name is planned unknown (no UseStateForUnknown
	// on rule_name): unknown is NOT a change, so it must not trigger the
	// modify API, and the read-back resolves it.
	plannedModel.RuleName = types.StringUnknown()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albRuleTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albRuleTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albRuleTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyRulesAttributes was called %d time(s) for a timeouts-only change", modifyCalls)
	}

	var got svalb.AlbRuleResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbRuleModel(t, got)
}

// TestAlbRuleDeleteSuccess verifies Delete sends the delete request with the
// tracked id and then waits until the async deletion job succeeds.
func TestAlbRuleDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteRulesRequest
	patches.ApplyMethodFunc(albClient, "DeleteRulesWithContext", func(_ context.Context, req *albv20251030.DeleteRulesRequest) (*albv20251030.DeleteRulesResponse, error) {
		captured = req

		return &albv20251030.DeleteRulesResponse{Response: &albv20251030.DeleteRulesResponseParams{
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	asyncCalls := 0
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", &asyncCalls)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albRuleTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteRules request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albRuleTestLoadBalancerId {
		t.Errorf("delete request load_balancer_id = %v, want %q", captured.LoadBalancerId, albRuleTestLoadBalancerId)
	}
	if captured.ListenerId == nil || *captured.ListenerId != albRuleTestListenerId {
		t.Errorf("delete request listener_id = %v, want %q", captured.ListenerId, albRuleTestListenerId)
	}
	if len(captured.RuleIds) != 1 || captured.RuleIds[0] == nil || *captured.RuleIds[0] != albRuleTestId {
		t.Errorf("delete request rule_ids = %v, want [%q]", captured.RuleIds, albRuleTestId)
	}
	if asyncCalls < 1 {
		t.Error("the async deletion job wait was not exercised")
	}
}

// TestAlbRuleReadPreservesExplicitEmptyContent verifies that an explicit
// content = "" in the prior state keeps the cloud Content="" as "" on Read.
// The omitted-leaf behavior (prior state null -> cloud "" normalizes to null)
// is covered by TestAlbRuleReadFixedResponseConfig.
func TestAlbRuleReadPreservesExplicitEmptyContent(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestFixedResponseCloudItem()})

	stateModel := albRuleTestModel()
	stateModel.Actions = albRuleTestFixedResponseActions(types.StringValue(""), types.StringValue("text/plain"))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	content, contentType := albRuleTestFixedResponseLeaves(t, got.Actions)
	if content.IsNull() || content.IsUnknown() || content.ValueString() != "" {
		t.Errorf("content = %v, want the explicit empty string preserved from the prior state", content)
	}
	// The cloud fixture reports ContentType="text/html", which still wins over
	// the prior state value (drift stays visible); only the empty string needs
	// the prior-state context.
	if contentType.IsNull() || contentType.IsUnknown() || contentType.ValueString() != "text/html" {
		t.Errorf("content_type = %v, want the cloud value text/html", contentType)
	}
}

// TestAlbRuleModifyPlanConvergesExplicitEmptyContent verifies that explicit
// content = "" preserved in state produces no diff: ModifyPlan keeps both
// content and content_type as planned.
func TestAlbRuleModifyPlanConvergesExplicitEmptyContent(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Actions = albRuleTestFixedResponseActions(types.StringValue(""), types.StringValue("text/plain"))
	state.Direction = types.StringValue("Request")
	state.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	// With state content="" the framework plans the configured "" verbatim.
	plan := state
	config := state

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	content, contentType := albRuleTestFixedResponseLeaves(t, got.Actions)
	if content.IsNull() || content.IsUnknown() || content.ValueString() != "" {
		t.Errorf("content = %v, want the configured empty string (no diff)", content)
	}
	if contentType.IsNull() || contentType.IsUnknown() || contentType.ValueString() != "text/plain" {
		t.Errorf("content_type = %v, want text/plain", contentType)
	}
}

// TestAlbRuleDeleteNotFound verifies that a rule already deleted outside
// Terraform (ResourceNotFound.Rule) is treated as an idempotent delete.
func TestAlbRuleDeleteNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteRulesWithContext", func(_ context.Context, req *albv20251030.DeleteRulesRequest) (*albv20251030.DeleteRulesResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND_RULE, "Rule `rule-12345` not found.", albRuleTestRequestId)
	})

	asyncCalls := 0
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		asyncCalls++
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{{
				ApiName:   albRuleStr("DeleteRules"),
				RequestId: albRuleStr(albRuleTestRequestId),
				Status:    albRuleStr("Succeeded"),
			}},
			RequestId: albRuleStr("fake-describe-async-jobs-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albRuleTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when the rule is already gone: %v", deleteResp.Diagnostics.Errors())
	}
	if asyncCalls != 0 {
		t.Errorf("DescribeAsyncJobs was called %d time(s) for a not-found delete, want 0", asyncCalls)
	}
}

// albRuleTestMinimalActions builds the actions set of the minimal fixture:
// the target group weight is omitted in the configuration, so the framework
// plans it as unknown (the cloud default 10 is only known after apply).
func albRuleTestMinimalActions(weight types.Int64) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestActionAttrTypes(), map[string]attr.Value{
			"order":                 types.Int64Value(albRuleTestActionOrder),
			"type":                  types.StringValue(albRuleTestActionType),
			"fixed_response_config": types.ObjectNull(albRuleTestFixedResponseConfigAttrTypes()),
			"insert_header_config":  types.ObjectNull(albRuleTestInsertHeaderConfigAttrTypes()),
			"redirect_config":       types.ObjectNull(albRuleTestRedirectConfigAttrTypes()),
			"remove_header_config":  types.ObjectNull(albRuleTestRemoveHeaderConfigAttrTypes()),
			"rewrite_config":        types.ObjectNull(albRuleTestRewriteConfigAttrTypes()),
			"target_group_config": types.ObjectValueMust(albRuleTestTargetGroupConfigAttrTypes(), map[string]attr.Value{
				"target_groups": types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestTargetGroupTupleAttrTypes()}, []attr.Value{
					types.ObjectValueMust(albRuleTestTargetGroupTupleAttrTypes(), map[string]attr.Value{
						"target_group_id": types.StringValue(albRuleTestTargetGroupId),
						"weight":          weight,
					}),
				}),
				"target_group_sticky_session": types.ObjectNull(albRuleTestTargetGroupStickySessionAttrTypes()),
			}),
		}),
	})
}

// albRuleTestActionWeight extracts the weight leaf of the fixture action set.
func albRuleTestActionWeight(t *testing.T, actions types.Set) types.Int64 {
	t.Helper()

	var actionsModel []svalb.AlbRuleActionModel
	if diags := actions.ElementsAs(context.Background(), &actionsModel, false); diags.HasError() {
		t.Fatalf("actions: %v", diags.Errors())
	}
	if len(actionsModel) != 1 {
		t.Fatalf("actions has %d element(s), want 1", len(actionsModel))
	}

	var cfg svalb.AlbRuleTargetGroupConfigModel
	if diags := actionsModel[0].TargetGroupConfig.As(context.Background(), &cfg, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("target_group_config: %v", diags.Errors())
	}

	var tuples []svalb.AlbRuleTargetGroupTupleModel
	if diags := cfg.TargetGroups.ElementsAs(context.Background(), &tuples, false); diags.HasError() {
		t.Fatalf("target_groups: %v", diags.Errors())
	}
	if len(tuples) != 1 {
		t.Fatalf("target_groups has %d element(s), want 1", len(tuples))
	}

	return tuples[0].Weight
}

// TestAlbRuleCreateOmittedWeightAdoptsCloud verifies that the documented
// default weight (10) filled by the cloud is adopted on create. weight is
// Optional+Computed, so the omitted leaf is planned unknown, the request
// carries no weight, and the state records the cloud value.
func TestAlbRuleCreateOmittedWeightAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestItem()})

	model := albRuleTestModel()
	model.Actions = albRuleTestMinimalActions(types.Int64Unknown())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.Rules) != 1 || len(captured.Rules[0].Actions) != 1 {
		t.Fatal("CreateRules request is nil or has no action")
	}
	tgc := captured.Rules[0].Actions[0].TargetGroupConfig
	if tgc == nil || len(tgc.TargetGroups) != 1 {
		t.Fatalf("create request target group config = %v, want one tuple", tgc)
	}
	if tgc.TargetGroups[0].Weight != nil {
		t.Errorf("create request weight = %v, want nil for an unknown plan value", tgc.TargetGroups[0].Weight)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if weight := albRuleTestActionWeight(t, got.Actions); weight.IsUnknown() || weight.IsNull() || weight.ValueInt64() != albRuleTestWeight {
		t.Errorf("weight = %v, want the cloud value %d (planned unknown)", weight, albRuleTestWeight)
	}
}

// TestAlbRuleModifyPlanConvergesOmittedDefaults verifies that config-omitted
// rule_name and target group weight (the minimal configuration) are planned
// unknown on refresh and restored from prior state by ModifyPlan.
func TestAlbRuleModifyPlanConvergesOmittedDefaults(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Actions = albRuleTestMinimalActions(types.Int64Value(albRuleTestWeight))
	state.RuleName = types.StringValue("Rule_1001")
	state.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	// Proposed plan after MarkComputedNilsAsUnknown: config-omitted
	// Optional+Computed attributes are unknown.
	plan := state
	plan.RuleName = types.StringUnknown()
	plan.Actions = albRuleTestMinimalActions(types.Int64Unknown())

	config := state
	config.RuleName = types.StringNull()
	config.Actions = albRuleTestMinimalActions(types.Int64Null())
	config.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	if !got.RuleName.Equal(state.RuleName) {
		t.Errorf("rule_name = %v, want the prior state value %v (plan converged)", got.RuleName, state.RuleName)
	}
	if weight := albRuleTestActionWeight(t, got.Actions); !weight.Equal(types.Int64Value(albRuleTestWeight)) {
		t.Errorf("weight = %v, want the prior state value %d (plan converged)", weight, albRuleTestWeight)
	}
	if len(modifyResp.RequiresReplace) != 0 {
		t.Errorf("RequiresReplace = %v, want none when the configuration omits tags and prior tags are empty", modifyResp.RequiresReplace)
	}

	// A configured change still produces a real diff: weight 20 replaces the
	// prior 10 and rule_name "renamed" replaces the prior name.
	changedConfig := config
	changedConfig.RuleName = types.StringValue("renamed")
	changedConfig.Actions = albRuleTestMinimalActions(types.Int64Value(20))
	changedPlan := plan
	changedPlan.RuleName = types.StringValue("renamed")
	changedPlan.Actions = albRuleTestMinimalActions(types.Int64Value(20))

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, changedPlan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, changedConfig),
		Plan:   ctx.plan(t, changedPlan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var changedGot svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &changedGot); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if changedGot.RuleName.ValueString() != "renamed" {
		t.Errorf("rule_name = %q, want the configured renamed", changedGot.RuleName.ValueString())
	}
	if weight := albRuleTestActionWeight(t, changedGot.Actions); weight.ValueInt64() != 20 {
		t.Errorf("weight = %d, want the configured 20", weight.ValueInt64())
	}
}

// TestAlbRuleModifyPlanClearsRemovedTags verifies that removing a previously
// configured `tags` set clears the planned tags and requests replacement, so
// the removed tags clear from the cloud.
func TestAlbRuleModifyPlanClearsRemovedTags(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Tags = albRuleTestTags()

	config := albRuleTestModel()
	config.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	// The framework ran UseStateForUnknown before ModifyPlan, so the planned
	// tags still hold the prior state set.
	plan := albRuleTestModel()
	plan.Tags = albRuleTestTags()

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	if !got.Tags.IsNull() {
		t.Errorf("tags = %v, want null after the configuration removed it", got.Tags)
	}
	if !modifyResp.RequiresReplace.Contains(path.Root("tags")) {
		t.Errorf("RequiresReplace = %v, want tags to trigger replacement when removed", modifyResp.RequiresReplace)
	}

	// Removing tags when the prior state has no tags must not trigger a
	// replacement (the common unconfigured path stays a no-op).
	emptyState := albRuleTestModel()
	emptyState.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})
	emptyPlan := albRuleTestModel()
	emptyPlan.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, emptyPlan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, emptyPlan),
		State:  ctx.state(t, emptyState),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	if modifyResp.RequiresReplace.Contains(path.Root("tags")) {
		t.Errorf("RequiresReplace = %v, want none when the prior tags are already empty", modifyResp.RequiresReplace)
	}
}

// TestAlbRuleModifyPlanImportTagsNoReplace verifies that an imported rule
// whose tags were read back from the cloud is not replaced when the
// configuration never configured `tags`. The import marker in private state
// exempts omitted tags from replacement, and prior tags stay in the plan.
func TestAlbRuleModifyPlanImportTagsNoReplace(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Tags = albRuleTestTags()

	config := albRuleTestModel()
	config.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	plan := albRuleTestModel()
	plan.Tags = albRuleTestTags()

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyReq := resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}
	albRuleTestSetPrivateData(t, &modifyReq, "Private", map[string][]byte{"imported_without_config": []byte("true")})

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	albRuleTestSetPrivateData(t, modifyResp, "Private", map[string][]byte{"imported_without_config": []byte("true")})
	modifier.ModifyPlan(context.Background(), modifyReq, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	if modifyResp.RequiresReplace.Contains(path.Root("tags")) {
		t.Errorf("RequiresReplace = %v, want no tags replacement for an imported rule without configured tags", modifyResp.RequiresReplace)
	}
	if !got.Tags.Equal(state.Tags) {
		t.Errorf("tags = %v, want the prior state tags %v kept in the plan", got.Tags, state.Tags)
	}

	// Once the configuration writes tags, the marker is cleared and a later
	// removal triggers replacement.
	withTags := config
	withTags.Tags = albRuleTestTags()
	clearReq := resource.ModifyPlanRequest{
		Config: ctx.config(t, withTags),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}
	albRuleTestSetPrivateData(t, &clearReq, "Private", map[string][]byte{"imported_without_config": []byte("true")})
	clearResp := &resource.ModifyPlanResponse{}
	clearResp.Plan = ctx.plan(t, plan)
	albRuleTestSetPrivateData(t, clearResp, "Private", map[string][]byte{"imported_without_config": []byte("true")})
	modifier.ModifyPlan(context.Background(), clearReq, clearResp)
	if clearResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", clearResp.Diagnostics.Errors())
	}
	if marker := albRuleTestPrivateDataValue(t, clearResp, "Private", "imported_without_config"); marker != nil {
		t.Errorf("import marker = %q, want cleared once the configuration writes tags", marker)
	}
}

// albRuleTestSetPrivateData fills a request/response Private field with an
// initialized ProviderData populated with the given keys. The concrete type
// lives in a terraform-plugin-framework internal package, so it is built via
// reflection without naming the type.
func albRuleTestSetPrivateData(t *testing.T, target any, field string, keys map[string][]byte) {
	t.Helper()

	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr || targetValue.Elem().Kind() != reflect.Struct {
		t.Fatalf("target must be a pointer to a struct")
	}

	fieldValue := targetValue.Elem().FieldByName(field)
	if !fieldValue.IsValid() || !fieldValue.CanSet() {
		t.Fatalf("field %s is not settable", field)
	}

	privateData := reflect.New(fieldValue.Type().Elem())
	setKey := privateData.MethodByName("SetKey")
	for k, v := range keys {
		out := setKey.Call([]reflect.Value{
			reflect.ValueOf(context.Background()),
			reflect.ValueOf(k),
			reflect.ValueOf(v),
		})
		if len(out) > 0 && !out[len(out)-1].IsNil() && out[len(out)-1].Len() > 0 {
			t.Fatalf("SetKey(%q) returned diagnostics", k)
		}
	}

	fieldValue.Set(privateData)
}

// albRuleTestPrivateDataValue reads a key out of the Private field of a
// resource response.
func albRuleTestPrivateDataValue(t *testing.T, target any, field, key string) []byte {
	t.Helper()

	fieldValue := reflect.ValueOf(target).Elem().FieldByName(field)
	if !fieldValue.IsValid() || fieldValue.IsNil() {
		return nil
	}

	out := fieldValue.MethodByName("GetKey").Call([]reflect.Value{
		reflect.ValueOf(context.Background()),
		reflect.ValueOf(key),
	})
	if len(out) != 2 {
		t.Fatalf("GetKey returned %d values, want 2", len(out))
	}
	if !out[1].IsNil() && out[1].Len() > 0 {
		t.Fatalf("GetKey(%q) returned diagnostics", key)
	}
	if out[0].IsNil() {
		return nil
	}

	return out[0].Bytes()
}

// TestAlbRuleImportState verifies `terraform import` accepts the composite id
// `load_balancer_id#listener_id#rule_id`, seeds the id and both addressing
// segments, and rejects a malformed id (wrong segment count or empty segment).
func TestAlbRuleImportState(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State.Schema = ctx.schema
	// The framework server initializes the import state raw value to a fully
	// null object of the schema type before ImportState runs; mirror that so
	// SetAttribute can store into it.
	importResp.State.Raw = tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil)
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: albRuleTestCompositeId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back imported state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albRuleTestCompositeId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albRuleTestCompositeId)
	}
	if got.LoadBalancerId.ValueString() != albRuleTestLoadBalancerId {
		t.Errorf("load_balancer_id = %q, want the id segment %q", got.LoadBalancerId.ValueString(), albRuleTestLoadBalancerId)
	}
	if got.ListenerId.ValueString() != albRuleTestListenerId {
		t.Errorf("listener_id = %q, want the id segment %q", got.ListenerId.ValueString(), albRuleTestListenerId)
	}
	// The rule id segment is part of the composite id; every other attribute
	// stays null for the post-import Read to populate.
	if !got.Priority.IsNull() {
		t.Errorf("priority = %v, want null before the first Read", got.Priority)
	}

	for _, invalidId := range []string{
		"rule-12345",
		"alb-12345#lst-12345",
		"alb-12345#lst-12345#rule-12345#extra",
		"#lst-12345#rule-12345",
		"alb-12345##rule-12345",
		"alb-12345#lst-12345#",
	} {
		var invalidResp resource.ImportStateResponse
		invalidResp.State.Schema = ctx.schema
		invalidResp.State.Raw = tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil)
		importer.ImportState(context.Background(), resource.ImportStateRequest{ID: invalidId}, &invalidResp)
		if !invalidResp.Diagnostics.HasError() {
			t.Errorf("ImportState(%q) should fail on a malformed composite id", invalidId)
		}
	}
}

// albRuleTestFixedResponseActions builds a FixedResponse actions set with the
// given content / content_type leaves (types.String value, null or unknown).
func albRuleTestFixedResponseActions(content, contentType types.String) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestActionAttrTypes(), map[string]attr.Value{
			"order":                types.Int64Value(albRuleTestActionOrder),
			"type":                 types.StringValue("FixedResponse"),
			"insert_header_config": types.ObjectNull(albRuleTestInsertHeaderConfigAttrTypes()),
			"redirect_config":      types.ObjectNull(albRuleTestRedirectConfigAttrTypes()),
			"remove_header_config": types.ObjectNull(albRuleTestRemoveHeaderConfigAttrTypes()),
			"rewrite_config":       types.ObjectNull(albRuleTestRewriteConfigAttrTypes()),
			"target_group_config":  types.ObjectNull(albRuleTestTargetGroupConfigAttrTypes()),
			"fixed_response_config": types.ObjectValueMust(albRuleTestFixedResponseConfigAttrTypes(), map[string]attr.Value{
				"http_code":    types.Int64Value(200),
				"content":      content,
				"content_type": contentType,
			}),
		}),
	})
}

// albRuleTestFixedResponseCloudItem builds a DescribeRules item whose action is
// a FixedResponse with the cloud-filled defaults (Content="",
// ContentType="text/html").
func albRuleTestFixedResponseCloudItem() *albv20251030.RuleOutput {
	return &albv20251030.RuleOutput{
		RuleId:    albRuleStr(albRuleTestId),
		Priority:  albRuleInt64(albRuleTestPriority),
		Direction: albRuleStr("Request"),
		RuleName:  albRuleStr(albRuleTestRuleName),
		Actions: []*albv20251030.RuleAction{{
			Order: albRuleInt64(albRuleTestActionOrder),
			Type:  albRuleStr("FixedResponse"),
			FixedResponseConfig: &albv20251030.FixedResponseInfo{
				HttpCode:    albRuleInt64(200),
				Content:     albRuleStr(""),
				ContentType: albRuleStr("text/html"),
			},
		}},
		Conditions: []*albv20251030.RuleCondition{{
			Type:       albRuleStr(albRuleTestConditionType),
			PathConfig: []*string{albRuleStr(albRuleTestPath)},
		}},
	}
}

// albRuleTestFixedResponseLeaves extracts content / content_type from a
// FixedResponse actions set.
func albRuleTestFixedResponseLeaves(t *testing.T, actions types.Set) (types.String, types.String) {
	t.Helper()

	var actionsModel []svalb.AlbRuleActionModel
	if diags := actions.ElementsAs(context.Background(), &actionsModel, false); diags.HasError() {
		t.Fatalf("actions: %v", diags.Errors())
	}
	if len(actionsModel) != 1 {
		t.Fatalf("actions has %d element(s), want 1", len(actionsModel))
	}

	var cfg svalb.AlbRuleFixedResponseConfigModel
	if diags := actionsModel[0].FixedResponseConfig.As(context.Background(), &cfg, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("fixed_response_config: %v", diags.Errors())
	}

	return cfg.Content, cfg.ContentType
}

// TestAlbRuleModifyPlanConvergesOmittedFixedResponseLeaves verifies that
// config-omitted fixed_response_config leaves keep prior state, while a
// configured value still produces a real diff.
func TestAlbRuleModifyPlanConvergesOmittedFixedResponseLeaves(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Actions = albRuleTestFixedResponseActions(types.StringNull(), types.StringValue("text/html"))
	state.Direction = types.StringValue("Request")
	state.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	// Proposed plan after MarkComputedNilsAsUnknown: the config-omitted
	// Optional+Computed fixed response leaves are unknown.
	plan := state
	plan.RuleName = types.StringUnknown()
	plan.Actions = albRuleTestFixedResponseActions(types.StringUnknown(), types.StringUnknown())

	config := state
	config.RuleName = types.StringNull()
	config.Actions = albRuleTestFixedResponseActions(types.StringNull(), types.StringNull())

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	content, contentType := albRuleTestFixedResponseLeaves(t, got.Actions)
	if !content.IsNull() {
		t.Errorf("content = %v, want the prior state null (plan converged)", content)
	}
	if !contentType.Equal(types.StringValue("text/html")) {
		t.Errorf("content_type = %v, want the prior state value text/html (plan converged)", contentType)
	}

	// An explicit configured change still produces a real diff (content and
	// content_type are replaced by the configured values).
	changedConfig := config
	changedConfig.Actions = albRuleTestFixedResponseActions(types.StringValue("tf-alb-rule-updated"), types.StringValue("text/plain"))
	changedPlan := plan
	changedPlan.Actions = albRuleTestFixedResponseActions(types.StringValue("tf-alb-rule-updated"), types.StringValue("text/plain"))

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, changedPlan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, changedConfig),
		Plan:   ctx.plan(t, changedPlan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var changedGot svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &changedGot); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	content, contentType = albRuleTestFixedResponseLeaves(t, changedGot.Actions)
	if content.ValueString() != "tf-alb-rule-updated" {
		t.Errorf("content = %v, want the configured tf-alb-rule-updated", content)
	}
	if contentType.ValueString() != "text/plain" {
		t.Errorf("content_type = %v, want the configured text/plain", contentType)
	}
}

// TestAlbRuleCreateOmittedFixedResponseAdoptsCloud verifies that an omitted
// (planned unknown) content / content_type is not sent in the request and
// adopts the cloud answer (Content="" normalizes to null,
// ContentType="text/html").
func TestAlbRuleCreateOmittedFixedResponseAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestFixedResponseCloudItem()})

	model := albRuleTestModel()
	model.Actions = albRuleTestFixedResponseActions(types.StringUnknown(), types.StringUnknown())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.Rules) != 1 || len(captured.Rules[0].Actions) != 1 {
		t.Fatal("CreateRules request is nil or has no action")
	}
	fr := captured.Rules[0].Actions[0].FixedResponseConfig
	if fr == nil {
		t.Fatal("create request fixed_response_config is nil")
	}
	if fr.Content != nil {
		t.Errorf("create request content = %v, want nil for an unknown plan value", fr.Content)
	}
	if fr.ContentType != nil {
		t.Errorf("create request content_type = %v, want nil for an unknown plan value", fr.ContentType)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	content, contentType := albRuleTestFixedResponseLeaves(t, got.Actions)
	if !content.IsNull() {
		t.Errorf("content = %v, want null for the cloud empty string", content)
	}
	if contentType.IsUnknown() || contentType.IsNull() || contentType.ValueString() != "text/html" {
		t.Errorf("content_type = %v, want the cloud value text/html (planned unknown)", contentType)
	}
}

// TestAlbRuleReadFixedResponseConfig verifies Read records the cloud-filled
// fixed_response_config leaves (ContentType="text/html") in state so the
// Optional+Computed attributes stay consistent after refresh.
func TestAlbRuleReadFixedResponseConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestFixedResponseCloudItem()})

	stateModel := albRuleTestModel()
	stateModel.Actions = albRuleTestFixedResponseActions(types.StringNull(), types.StringNull())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	content, contentType := albRuleTestFixedResponseLeaves(t, got.Actions)
	if !content.IsNull() {
		t.Errorf("content = %v, want null for the cloud empty string", content)
	}
	if contentType.IsUnknown() || contentType.IsNull() || contentType.ValueString() != "text/html" {
		t.Errorf("content_type = %v, want the cloud value text/html", contentType)
	}
}

// albRuleTestRedirectActions builds a Redirect actions set with the given
// redirect_config leaves (types.String value, null or unknown).
func albRuleTestRedirectActions(host, path, port, protocol, query types.String) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestActionAttrTypes(), map[string]attr.Value{
			"order":                 types.Int64Value(albRuleTestActionOrder),
			"type":                  types.StringValue("Redirect"),
			"fixed_response_config": types.ObjectNull(albRuleTestFixedResponseConfigAttrTypes()),
			"insert_header_config":  types.ObjectNull(albRuleTestInsertHeaderConfigAttrTypes()),
			"remove_header_config":  types.ObjectNull(albRuleTestRemoveHeaderConfigAttrTypes()),
			"rewrite_config":        types.ObjectNull(albRuleTestRewriteConfigAttrTypes()),
			"target_group_config":   types.ObjectNull(albRuleTestTargetGroupConfigAttrTypes()),
			"redirect_config": types.ObjectValueMust(albRuleTestRedirectConfigAttrTypes(), map[string]attr.Value{
				"http_code": types.Int64Value(302),
				"host":      host,
				"path":      path,
				"port":      port,
				"protocol":  protocol,
				"query":     query,
			}),
		}),
	})
}

// albRuleTestRedirectCloudItem builds a DescribeRules item whose action is a
// Redirect with the cloud placeholder defaults for the omitted leaves.
func albRuleTestRedirectCloudItem() *albv20251030.RuleOutput {
	return &albv20251030.RuleOutput{
		RuleId:    albRuleStr(albRuleTestId),
		Priority:  albRuleInt64(albRuleTestPriority),
		Direction: albRuleStr("Request"),
		RuleName:  albRuleStr(albRuleTestRuleName),
		Actions: []*albv20251030.RuleAction{{
			Order: albRuleInt64(albRuleTestActionOrder),
			Type:  albRuleStr("Redirect"),
			RedirectConfig: &albv20251030.HTTPRedirectInfo{
				HttpCode: albRuleInt64(302),
				Host:     albRuleStr("example.com"),
				Path:     albRuleStr("${path}"),
				Port:     albRuleStr("${port}"),
				Protocol: albRuleStr("${protocol}"),
				Query:    albRuleStr("${query}"),
			},
		}},
		Conditions: []*albv20251030.RuleCondition{{
			Type:       albRuleStr(albRuleTestConditionType),
			PathConfig: []*string{albRuleStr(albRuleTestPath)},
		}},
	}
}

// albRuleTestRedirectLeaves extracts the redirect_config leaves from a
// Redirect actions set.
func albRuleTestRedirectLeaves(t *testing.T, actions types.Set) (host, path, port, protocol, query types.String) {
	t.Helper()

	var actionsModel []svalb.AlbRuleActionModel
	if diags := actions.ElementsAs(context.Background(), &actionsModel, false); diags.HasError() {
		t.Fatalf("actions: %v", diags.Errors())
	}
	if len(actionsModel) != 1 {
		t.Fatalf("actions has %d element(s), want 1", len(actionsModel))
	}

	var cfg svalb.AlbRuleRedirectConfigModel
	if diags := actionsModel[0].RedirectConfig.As(context.Background(), &cfg, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("redirect_config: %v", diags.Errors())
	}

	return cfg.Host, cfg.Path, cfg.Port, cfg.Protocol, cfg.Query
}

// TestAlbRuleCreateOmittedRedirectLeavesAdoptsCloud verifies that an omitted
// (planned unknown) redirect leaf is not sent in the request and adopts the
// cloud answer, with the cloud placeholder defaults (${path}/${port}/
// ${protocol}/${query}) normalized to null while a real cloud value wins.
func TestAlbRuleCreateOmittedRedirectLeavesAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestRedirectCloudItem()})

	model := albRuleTestModel()
	model.Actions = albRuleTestRedirectActions(
		types.StringValue("example.com"),
		types.StringUnknown(),
		types.StringUnknown(),
		types.StringUnknown(),
		types.StringUnknown(),
	)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.Rules) != 1 || len(captured.Rules[0].Actions) != 1 {
		t.Fatal("CreateRules request is nil or has no action")
	}
	rd := captured.Rules[0].Actions[0].RedirectConfig
	if rd == nil {
		t.Fatal("create request redirect_config is nil")
	}
	if rd.Host == nil || *rd.Host != "example.com" {
		t.Errorf("create request host = %v, want example.com", rd.Host)
	}
	if rd.Path != nil || rd.Port != nil || rd.Protocol != nil || rd.Query != nil {
		t.Errorf("create request omitted leaves = %v/%v/%v/%v, want all nil", rd.Path, rd.Port, rd.Protocol, rd.Query)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	host, path, port, protocol, query := albRuleTestRedirectLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !port.IsNull() || !protocol.IsNull() || !query.IsNull() {
		t.Errorf("omitted redirect leaves = %v/%v/%v/%v, want all null (cloud placeholders normalized)", path, port, protocol, query)
	}
}

// TestAlbRuleReadRedirectConfig verifies Read keeps a config-omitted redirect
// leaf null when the cloud returns its placeholder default, while a real cloud
// value still becomes visible in state.
func TestAlbRuleReadRedirectConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestRedirectCloudItem()})

	stateModel := albRuleTestModel()
	stateModel.Actions = albRuleTestRedirectActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
	)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	host, path, port, protocol, query := albRuleTestRedirectLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !port.IsNull() || !protocol.IsNull() || !query.IsNull() {
		t.Errorf("omitted redirect leaves = %v/%v/%v/%v, want all null (cloud placeholders normalized)", path, port, protocol, query)
	}

	// A real cloud value still wins when the cloud changed the leaf outside
	// Terraform (drift stays visible).
	drifted := albRuleTestRedirectCloudItem()
	drifted.Actions[0].RedirectConfig.Path = albRuleStr("/drifted")
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{drifted})
	readResp = resource.ReadResponse{}
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	got = svalb.AlbRuleResourceModel{}
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	_, path, _, _, _ = albRuleTestRedirectLeaves(t, got.Actions)
	if !path.Equal(types.StringValue("/drifted")) {
		t.Errorf("path = %v, want the cloud value /drifted", path)
	}
}

// TestAlbRuleModifyPlanConvergesOmittedRedirectLeaves verifies that
// config-omitted redirect_config leaves keep prior state (null) in the plan,
// while a configured value still produces a real diff.
func TestAlbRuleModifyPlanConvergesOmittedRedirectLeaves(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Actions = albRuleTestRedirectActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
	)
	state.Direction = types.StringValue("Request")
	state.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	// Proposed plan after MarkComputedNilsAsUnknown: the config-omitted
	// Optional+Computed redirect leaves are unknown.
	plan := state
	plan.RuleName = types.StringUnknown()
	plan.Actions = albRuleTestRedirectActions(
		types.StringValue("example.com"),
		types.StringUnknown(),
		types.StringUnknown(),
		types.StringUnknown(),
		types.StringUnknown(),
	)

	config := state
	config.RuleName = types.StringNull()
	config.Actions = albRuleTestRedirectActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
	)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	host, path, port, protocol, query := albRuleTestRedirectLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !port.IsNull() || !protocol.IsNull() || !query.IsNull() {
		t.Errorf("omitted redirect leaves = %v/%v/%v/%v, want prior state null (plan converged)", path, port, protocol, query)
	}
	if !reflect.DeepEqual(got.Actions, state.Actions) {
		t.Errorf("actions = %v, want the prior state actions %v (plan converged)", got.Actions, state.Actions)
	}

	// A configured change still produces a real diff.
	changedConfig := config
	changedConfig.Actions = albRuleTestRedirectActions(
		types.StringValue("changed.example.com"),
		types.StringValue("/new"),
		types.StringNull(),
		types.StringNull(),
		types.StringNull(),
	)
	changedPlan := plan
	changedPlan.Actions = changedConfig.Actions

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, changedPlan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, changedConfig),
		Plan:   ctx.plan(t, changedPlan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var changedGot svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &changedGot); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	host, path, _, _, _ = albRuleTestRedirectLeaves(t, changedGot.Actions)
	if !host.Equal(types.StringValue("changed.example.com")) {
		t.Errorf("host = %v, want changed.example.com", host)
	}
	if !path.Equal(types.StringValue("/new")) {
		t.Errorf("path = %v, want the configured /new", path)
	}
}

// albRuleTestRewriteActions builds a Rewrite actions set with the given
// rewrite_config leaves (types.String value, null or unknown).
func albRuleTestRewriteActions(host, path, query types.String) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albRuleTestActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albRuleTestActionAttrTypes(), map[string]attr.Value{
			"order":                 types.Int64Value(albRuleTestActionOrder),
			"type":                  types.StringValue("Rewrite"),
			"fixed_response_config": types.ObjectNull(albRuleTestFixedResponseConfigAttrTypes()),
			"insert_header_config":  types.ObjectNull(albRuleTestInsertHeaderConfigAttrTypes()),
			"redirect_config":       types.ObjectNull(albRuleTestRedirectConfigAttrTypes()),
			"remove_header_config":  types.ObjectNull(albRuleTestRemoveHeaderConfigAttrTypes()),
			"target_group_config":   types.ObjectNull(albRuleTestTargetGroupConfigAttrTypes()),
			"rewrite_config": types.ObjectValueMust(albRuleTestRewriteConfigAttrTypes(), map[string]attr.Value{
				"host":  host,
				"path":  path,
				"query": query,
			}),
		}),
	})
}

// albRuleTestRewriteCloudItem builds a DescribeRules item whose action is a
// Rewrite with the cloud placeholder defaults for the omitted leaves.
func albRuleTestRewriteCloudItem() *albv20251030.RuleOutput {
	return &albv20251030.RuleOutput{
		RuleId:    albRuleStr(albRuleTestId),
		Priority:  albRuleInt64(albRuleTestPriority),
		Direction: albRuleStr("Request"),
		RuleName:  albRuleStr(albRuleTestRuleName),
		Actions: []*albv20251030.RuleAction{{
			Order: albRuleInt64(albRuleTestActionOrder),
			Type:  albRuleStr("Rewrite"),
			RewriteConfig: &albv20251030.HTTPRewriteInfo{
				Host:  albRuleStr("example.com"),
				Path:  albRuleStr("${path}"),
				Query: albRuleStr("${query}"),
			},
		}},
		Conditions: []*albv20251030.RuleCondition{{
			Type:       albRuleStr(albRuleTestConditionType),
			PathConfig: []*string{albRuleStr(albRuleTestPath)},
		}},
	}
}

// albRuleTestRewriteLeaves extracts the rewrite_config leaves from a Rewrite
// actions set.
func albRuleTestRewriteLeaves(t *testing.T, actions types.Set) (host, path, query types.String) {
	t.Helper()

	var actionsModel []svalb.AlbRuleActionModel
	if diags := actions.ElementsAs(context.Background(), &actionsModel, false); diags.HasError() {
		t.Fatalf("actions: %v", diags.Errors())
	}
	if len(actionsModel) != 1 {
		t.Fatalf("actions has %d element(s), want 1", len(actionsModel))
	}

	var cfg svalb.AlbRuleRewriteConfigModel
	if diags := actionsModel[0].RewriteConfig.As(context.Background(), &cfg, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("rewrite_config: %v", diags.Errors())
	}

	return cfg.Host, cfg.Path, cfg.Query
}

// TestAlbRuleCreateOmittedRewriteLeavesAdoptsCloud verifies that an omitted
// (planned unknown) rewrite leaf is not sent in the request and adopts the
// cloud answer, with the cloud placeholder defaults (${path}/${query})
// normalized to null.
func TestAlbRuleCreateOmittedRewriteLeavesAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateRulesRequest
	patches.ApplyMethodFunc(albClient, "CreateRulesWithContext", func(_ context.Context, req *albv20251030.CreateRulesRequest) (*albv20251030.CreateRulesResponse, error) {
		captured = req

		return &albv20251030.CreateRulesResponse{Response: &albv20251030.CreateRulesResponseParams{
			RuleIds:   []*string{albRuleStr(albRuleTestId)},
			RequestId: albRuleStr(albRuleTestRequestId),
		}}, nil
	})
	stubAlbRuleAsyncJob(patches, albClient, "Succeeded", nil)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestRewriteCloudItem()})

	model := albRuleTestModel()
	model.Actions = albRuleTestRewriteActions(
		types.StringValue("example.com"),
		types.StringUnknown(),
		types.StringUnknown(),
	)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || len(captured.Rules) != 1 || len(captured.Rules[0].Actions) != 1 {
		t.Fatal("CreateRules request is nil or has no action")
	}
	rw := captured.Rules[0].Actions[0].RewriteConfig
	if rw == nil {
		t.Fatal("create request rewrite_config is nil")
	}
	if rw.Host == nil || *rw.Host != "example.com" {
		t.Errorf("create request host = %v, want example.com", rw.Host)
	}
	if rw.Path != nil || rw.Query != nil {
		t.Errorf("create request omitted leaves = %v/%v, want both nil", rw.Path, rw.Query)
	}

	var got svalb.AlbRuleResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	host, path, query := albRuleTestRewriteLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !query.IsNull() {
		t.Errorf("omitted rewrite leaves = %v/%v, want both null (cloud placeholders normalized)", path, query)
	}
}

// TestAlbRuleReadRewriteConfig verifies Read keeps a config-omitted rewrite
// leaf null when the cloud returns its placeholder default, while a real cloud
// value still becomes visible in state.
func TestAlbRuleReadRewriteConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbRuleTestContext(t)
	albClient := patchAlbRuleSdkClient(patches, ctx.client)
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{albRuleTestRewriteCloudItem()})

	stateModel := albRuleTestModel()
	stateModel.Actions = albRuleTestRewriteActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
	)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	host, path, query := albRuleTestRewriteLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !query.IsNull() {
		t.Errorf("omitted rewrite leaves = %v/%v, want both null (cloud placeholders normalized)", path, query)
	}

	// A real cloud value still wins (drift stays visible).
	drifted := albRuleTestRewriteCloudItem()
	drifted.Actions[0].RewriteConfig.Path = albRuleStr("/drifted")
	stubAlbRuleDescribeRules(patches, albClient, []*albv20251030.RuleOutput{drifted})
	readResp = resource.ReadResponse{}
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	got = svalb.AlbRuleResourceModel{}
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	_, path, _ = albRuleTestRewriteLeaves(t, got.Actions)
	if !path.Equal(types.StringValue("/drifted")) {
		t.Errorf("path = %v, want the cloud value /drifted", path)
	}
}

// TestAlbRuleModifyPlanConvergesOmittedRewriteLeaves verifies that
// config-omitted rewrite_config leaves keep prior state (null) in the plan,
// while a configured value still produces a real diff.
func TestAlbRuleModifyPlanConvergesOmittedRewriteLeaves(t *testing.T) {
	ctx := newAlbRuleTestContext(t)

	state := albRuleTestModel()
	state.Actions = albRuleTestRewriteActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
	)
	state.Direction = types.StringValue("Request")
	state.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTestTagAttrTypes()})

	plan := state
	plan.RuleName = types.StringUnknown()
	plan.Actions = albRuleTestRewriteActions(
		types.StringValue("example.com"),
		types.StringUnknown(),
		types.StringUnknown(),
	)

	config := state
	config.RuleName = types.StringNull()
	config.Actions = albRuleTestRewriteActions(
		types.StringValue("example.com"),
		types.StringNull(),
		types.StringNull(),
	)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, config),
		Plan:   ctx.plan(t, plan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	host, path, query := albRuleTestRewriteLeaves(t, got.Actions)
	if !host.Equal(types.StringValue("example.com")) {
		t.Errorf("host = %v, want example.com", host)
	}
	if !path.IsNull() || !query.IsNull() {
		t.Errorf("omitted rewrite leaves = %v/%v, want prior state null (plan converged)", path, query)
	}
	if !reflect.DeepEqual(got.Actions, state.Actions) {
		t.Errorf("actions = %v, want the prior state actions %v (plan converged)", got.Actions, state.Actions)
	}

	// A configured change still produces a real diff.
	changedConfig := config
	changedConfig.Actions = albRuleTestRewriteActions(
		types.StringValue("changed.example.com"),
		types.StringValue("/new"),
		types.StringNull(),
	)
	changedPlan := plan
	changedPlan.Actions = changedConfig.Actions

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, changedPlan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, changedConfig),
		Plan:   ctx.plan(t, changedPlan),
		State:  ctx.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var changedGot svalb.AlbRuleResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &changedGot); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	host, path, _ = albRuleTestRewriteLeaves(t, changedGot.Actions)
	if !host.Equal(types.StringValue("changed.example.com")) {
		t.Errorf("host = %v, want changed.example.com", host)
	}
	if !path.Equal(types.StringValue("/new")) {
		t.Errorf("path = %v, want the configured /new", path)
	}
}
