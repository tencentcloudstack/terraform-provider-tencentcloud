package fwm_test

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
	"github.com/stretchr/testify/assert"
	fwmv20250611 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/fwm/v20250611"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svfwm "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/fwm"
)

// ---- gomonkey-based unit tests for
// tencentcloud_fwm_security_group_rule_order_config (framework reference
// resource) ----
// Run with: go test ./tencentcloud/services/fwm/ -run "TestFwmSgOrderConfig"
//   -v -count=1 -gcflags="all=-l"
//
// Stubbing mode (mandatory): the versioned client accessor + the SDK client
// method are stubbed in TWO levels; the service method itself is never
// patched (patching service methods SIGBUS-crashes on darwin/arm64).

const (
	fwmSgOrderConfigTestGroupId = "cfwg-sg-123"
	fwmSgOrderConfigTestRule1   = "sg-rule-0001"
	fwmSgOrderConfigTestRule2   = "sg-rule-0002"
	fwmSgOrderConfigTestRule3   = "sg-rule-0003"
)

func fwmSgOrderConfigStr(v string) *string { return &v }

func fwmSgOrderConfigInt64(v int64) *int64 { return &v }

// fwmSgOrderConfigTestIds returns the ordered rule ids used across the
// tests.
func fwmSgOrderConfigTestIds() []string {
	return []string{
		fwmSgOrderConfigTestRule1,
		fwmSgOrderConfigTestRule2,
		fwmSgOrderConfigTestRule3,
	}
}

// fwmSgOrderConfigTestList builds a string list value from ids.
func fwmSgOrderConfigTestList(ids ...string) types.List {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}

	return types.ListValueMust(types.StringType, values)
}

// fwmSgOrderConfigTestRuleBody builds one cloud-side rule body. The read
// model reports source/dest type and strategy as ints while the write model
// expects the string enums (the resource converts them).
func fwmSgOrderConfigTestRuleBody(ruleId string, orderIndex int64, withMember bool) *fwmv20250611.SecGroupRuleResp {
	rule := &fwmv20250611.SecGroupRuleResp{
		OrderIndex:        fwmSgOrderConfigInt64(orderIndex),
		RuleId:            fwmSgOrderConfigStr(ruleId),
		IpVersion:         fwmSgOrderConfigStr("IPv4"),
		SourceId:          fwmSgOrderConfigStr(ruleId + "-source"),
		SourceType:        fwmSgOrderConfigInt64(0),
		TargetId:          fwmSgOrderConfigStr(ruleId + "-target"),
		TargetType:        fwmSgOrderConfigInt64(3),
		Protocol:          fwmSgOrderConfigStr("TCP"),
		Port:              fwmSgOrderConfigStr("22"),
		Strategy:          fwmSgOrderConfigInt64(2),
		Detail:            fwmSgOrderConfigStr("desc of " + ruleId),
		ServiceTemplateId: fwmSgOrderConfigStr("ppm-" + ruleId),
		Scope:             fwmSgOrderConfigStr("scope of " + ruleId),
	}
	if withMember {
		rule.BelongMember = &fwmv20250611.MemberInfo{MemberId: fwmSgOrderConfigStr("member-" + ruleId)}
	}

	return rule
}

// fwmSgOrderConfigTestModel builds the terraform model used for plan/state:
// a list with 3 entries.
func fwmSgOrderConfigTestModel() svfwm.FwmSecurityGroupRuleOrderConfigResourceModel {
	return svfwm.FwmSecurityGroupRuleOrderConfigResourceModel{
		Id:         types.StringNull(),
		GroupId:    types.StringValue(fwmSgOrderConfigTestGroupId),
		RuleIdList: fwmSgOrderConfigTestList(fwmSgOrderConfigTestIds()...),
	}
}

// patchFwmSgOrderConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchFwmSgOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmSgOrderConfigDescribe stubs DescribeSecurityGroupRules. A request
// carrying the RuleId exact-match filter (the write path) only receives the
// matching rule; an unfiltered request (the read path) receives every rule.
// It also records the seen (ruleId-filter) query values.
func stubFwmSgOrderConfigDescribe(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, rules []*fwmv20250611.SecGroupRuleResp, seenQueries *[]string) {
	patches.ApplyMethodFunc(fwmClient, "DescribeSecurityGroupRules", func(request *fwmv20250611.DescribeSecurityGroupRulesRequest) (*fwmv20250611.DescribeSecurityGroupRulesResponse, error) {
		ruleIdFilter := ""
		if len(request.Filters) > 0 && request.Filters[0] != nil && len(request.Filters[0].Values) > 0 && request.Filters[0].Values[0] != nil {
			ruleIdFilter = *request.Filters[0].Values[0]
		}
		if seenQueries != nil {
			*seenQueries = append(*seenQueries, ruleIdFilter)
		}

		matched := make([]*fwmv20250611.SecGroupRuleResp, 0)
		for _, rule := range rules {
			if ruleIdFilter == "" || (rule.RuleId != nil && *rule.RuleId == ruleIdFilter) {
				matched = append(matched, rule)
			}
		}

		return &fwmv20250611.DescribeSecurityGroupRulesResponse{Response: &fwmv20250611.DescribeSecurityGroupRulesResponseParams{
			TotalCount: fwmSgOrderConfigInt64(int64(len(matched))),
			Rules:      matched,
			RequestId:  fwmSgOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmSgOrderConfigDescribeApiError stubs the DescribeSecurityGroupRules
// API with a transport error.
func stubFwmSgOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeSecurityGroupRules", func(request *fwmv20250611.DescribeSecurityGroupRulesRequest) (*fwmv20250611.DescribeSecurityGroupRulesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmSgOrderConfigModify stubs the ModifySecurityGroupRule API and
// captures every request in order.
func stubFwmSgOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture *[]*fwmv20250611.ModifySecurityGroupRuleRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifySecurityGroupRule", func(request *fwmv20250611.ModifySecurityGroupRuleRequest) (*fwmv20250611.ModifySecurityGroupRuleResponse, error) {
		if capture != nil {
			*capture = append(*capture, request)
		}

		return &fwmv20250611.ModifySecurityGroupRuleResponse{Response: &fwmv20250611.ModifySecurityGroupRuleResponseParams{
			RequestId: fwmSgOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmSgOrderConfigModifyApiError stubs the ModifySecurityGroupRule API
// with a transport error (a plain fmt.Errorf is non-retryable: no waiting).
func stubFwmSgOrderConfigModifyApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "ModifySecurityGroupRule", func(request *fwmv20250611.ModifySecurityGroupRuleRequest) (*fwmv20250611.ModifySecurityGroupRuleResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})
}

// fwmSgOrderConfigTestContext wires the resource to a configured client.
type fwmSgOrderConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newFwmSgOrderConfigTestContext(t *testing.T) *fwmSgOrderConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svfwm.NewFwmSecurityGroupRuleOrderConfigResource()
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

	return &fwmSgOrderConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *fwmSgOrderConfigTestContext) plan(t *testing.T, m svfwm.FwmSecurityGroupRuleOrderConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *fwmSgOrderConfigTestContext) state(t *testing.T, m svfwm.FwmSecurityGroupRuleOrderConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// assertFwmSgOrderConfigCapturedOrder checks the captured write requests
// cover the list (OrderIndex 1..3), each carrying the group id, the full
// rule body fetched from the describe API and the int → string enum
// conversions of the read model.
func assertFwmSgOrderConfigCapturedOrder(t *testing.T, captured []*fwmv20250611.ModifySecurityGroupRuleRequest) {
	t.Helper()

	if !assert.Len(t, captured, 3, "one ModifySecurityGroupRule call per list entry") {
		return
	}

	for i, ruleId := range fwmSgOrderConfigTestIds() {
		request := captured[i]
		if !assert.NotNil(t, request, "ModifySecurityGroupRule request %d is nil", i) {
			continue
		}
		if !assert.NotNil(t, request.Rule, "request %d: Rule is nil", i) {
			continue
		}

		assert.Equal(t, fwmSgOrderConfigTestGroupId, *request.GroupId, "request %d: the group id must match the configuration", i)
		assert.Equal(t, ruleId, *request.Rule.RuleId, "request %d: the rule id must match the list entry", i)
		assert.NotNil(t, request.Rule.OrderIndex, "request %d: OrderIndex is nil", i)
		if request.Rule.OrderIndex != nil {
			assert.Equal(t, int64(i+1), *request.Rule.OrderIndex, "request %d: the order index must follow the list position", i)
		}

		if i == 0 {
			// The write API requires the complete rule info: every field
			// copied from the describe answer must be carried over, with the
			// int enums converted to the string enums of the write model.
			assert.Equal(t, fwmSgOrderConfigTestRule1+"-source", *request.Rule.SourceContent, "request 0: SourceId must map to SourceContent")
			assert.Equal(t, "net", *request.Rule.SourceType, "SourceType 0 must convert to net")
			assert.Equal(t, fwmSgOrderConfigTestRule1+"-target", *request.Rule.DestContent, "TargetId must map to DestContent")
			assert.Equal(t, "cvm", *request.Rule.DestType, "TargetType 3 must convert to cvm")
			assert.Equal(t, "22", *request.Rule.Port)
			assert.Equal(t, "TCP", *request.Rule.Protocol)
			assert.Equal(t, "accept", *request.Rule.RuleAction, "Strategy 2 must convert to accept")
			assert.Equal(t, "desc of "+fwmSgOrderConfigTestRule1, *request.Rule.Description, "Detail must map to Description")
			assert.Equal(t, "member-"+fwmSgOrderConfigTestRule1, *request.Rule.BelongMemberId, "the BelongMember.MemberId must be carried over")
		} else {
			assert.NotNil(t, request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
		}
	}
}

// TestFwmSgOrderConfigCreateSuccess verifies Create resolves each rule id
// through DescribeSecurityGroupRules (RuleId exact filter), then calls
// ModifySecurityGroupRule once per entry with the list position as the order
// index, and records the group_id value as the state id.
func TestFwmSgOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmSgOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.SecGroupRuleResp{
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule3, 3, false),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule1, 1, true),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule2, 2, false),
	}, &seenQueries)

	var captured []*fwmv20250611.ModifySecurityGroupRuleRequest
	stubFwmSgOrderConfigModify(patches, fwmClient, &captured)

	model := fwmSgOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assert.Equal(t, fwmSgOrderConfigTestIds(), seenQueries,
		"the write path must exact-lookup each rule id")
	assertFwmSgOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmSecurityGroupRuleOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmSgOrderConfigTestGroupId, got.Id.ValueString(), "id must be the group_id value")
	assert.Equal(t, model.RuleIdList, got.RuleIdList, "the list must be recorded verbatim")
}

// TestFwmSgOrderConfigCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestFwmSgOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.SecGroupRuleResp{
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule1, 1, false),
	}, nil)
	stubFwmSgOrderConfigModifyApiError(patches, fwmClient)

	model := fwmSgOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmSgOrderConfigCreateDescribeApiError verifies a describe failure
// during the pre-write exact-lookup surfaces as an error diagnostic.
func TestFwmSgOrderConfigCreateDescribeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmSgOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when the rule lookup fails")
}

// TestFwmSgOrderConfigCreateUnknownRule verifies a rule id the cloud does
// not know is an error instead of a blind modify call.
func TestFwmSgOrderConfigCreateUnknownRule(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	// The describe answers empty: no rule can be resolved.
	stubFwmSgOrderConfigDescribe(patches, fwmClient, nil, nil)

	var captured []*fwmv20250611.ModifySecurityGroupRuleRequest
	stubFwmSgOrderConfigModify(patches, fwmClient, &captured)

	model := fwmSgOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when a rule does not exist in the cloud")
	assert.Empty(t, captured, "no modify call may be issued for an unknown rule")
}

// TestFwmSgOrderConfigReadSuccess verifies Read queries the rules once,
// sorts them by OrderIndex and records the RuleId list back into
// rule_id_list.
func TestFwmSgOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmSgOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.SecGroupRuleResp{
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule3, 3, false),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule1, 1, false),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule2, 2, false),
		{RuleId: fwmSgOrderConfigStr("sg-rule-no-order")},
	}, &seenQueries)

	model := fwmSgOrderConfigTestModel()
	model.RuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())
	assert.Equal(t, []string{""}, seenQueries, "Read must query once without the RuleId filter")

	var got svfwm.FwmSecurityGroupRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, model.Id, got.Id, "Read must keep the id verbatim")

	elements := got.RuleIdList.Elements()
	assert.Len(t, elements, 3, "the entry without OrderIndex must be skipped")
	for i, want := range fwmSgOrderConfigTestIds() {
		strValue, ok := elements[i].(types.String)
		if !ok {
			t.Fatalf("unexpected list element type %T", elements[i])
		}
		assert.Equal(t, want, strValue.ValueString(), "element %d must follow the OrderIndex order", i)
	}
}

// TestFwmSgOrderConfigReadEmpty verifies Read keeps a null state list
// untouched when the cloud reports no rules (no spurious diff).
func TestFwmSgOrderConfigReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribe(patches, fwmClient, nil, nil)

	model := fwmSgOrderConfigTestModel()
	model.RuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	var got svfwm.FwmSecurityGroupRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.True(t, got.RuleIdList.IsNull(), "a null list must stay null when the cloud group is empty")
}

// TestFwmSgOrderConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestFwmSgOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmSgOrderConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmSgOrderConfigUpdateSuccess verifies Update shares the write path,
// keeps the id of the existing state, and applies the new order.
func TestFwmSgOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.SecGroupRuleResp{
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule1, 1, true),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule2, 2, false),
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule3, 3, false),
	}, nil)

	var captured []*fwmv20250611.ModifySecurityGroupRuleRequest
	stubFwmSgOrderConfigModify(patches, fwmClient, &captured)

	planModel := fwmSgOrderConfigTestModel()
	stateModel := fwmSgOrderConfigTestModel()
	stateModel.Id = types.StringValue(fwmSgOrderConfigTestGroupId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assertFwmSgOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmSecurityGroupRuleOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmSgOrderConfigTestGroupId, got.Id.ValueString(), "the id must be carried over from the existing state")
	assert.Equal(t, planModel.RuleIdList, got.RuleIdList)
}

// TestFwmSgOrderConfigUpdateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestFwmSgOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.SecGroupRuleResp{
		fwmSgOrderConfigTestRuleBody(fwmSgOrderConfigTestRule1, 1, false),
	}, nil)
	stubFwmSgOrderConfigModifyApiError(patches, fwmClient)

	planModel := fwmSgOrderConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmSgOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, fwmSgOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmSgOrderConfigDeleteIsNoop verifies Delete calls no API: the
// resource only applies an ordering to rules it does not own.
func TestFwmSgOrderConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmSgOrderConfigTestContext(t)
	fwmClient := patchFwmSgOrderConfigSdkClient(patches, ctx.client)
	stubFwmSgOrderConfigModifyApiError(patches, fwmClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmSgOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmSgOrderConfigImportSuccess verifies the import addresses the
// resource by its group_id: the given string is stored verbatim in the id
// attribute; the list stays null and is backfilled by the user
// configuration after the import.
func TestFwmSgOrderConfigImportSuccess(t *testing.T) {
	ctx := newFwmSgOrderConfigTestContext(t)

	res, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	// Pre-populate the state with the full schema shape: ImportStatePassthroughID
	// rewrites the `id` attribute in place, which requires a valid object value.
	baseModel := fwmSgOrderConfigTestModel()
	baseModel.Id = types.StringNull()
	baseModel.RuleIdList = types.ListNull(types.StringType)
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmSgOrderConfigTestGroupId}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmSecurityGroupRuleOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmSgOrderConfigTestGroupId, got.Id.ValueString(), "the import must store the group_id verbatim")
		assert.Equal(t, fwmSgOrderConfigTestGroupId, got.GroupId.ValueString(), "the import must also fill the group_id attribute, otherwise the next apply forces a replacement")
		assert.True(t, got.RuleIdList.IsNull(), "the list is backfilled by the user configuration after the import")
	}
}
