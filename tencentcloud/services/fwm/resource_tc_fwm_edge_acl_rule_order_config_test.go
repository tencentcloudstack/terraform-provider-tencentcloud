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

// ---- gomonkey-based unit tests for tencentcloud_fwm_edge_acl_rule_order_config
// (framework reference resource) ----
// Run with: go test ./tencentcloud/services/fwm/ -run "TestFwmEdgeOrderConfig"
//   -v -count=1 -gcflags="all=-l"
//
// Stubbing mode (mandatory): the versioned client accessor + the SDK client
// method are stubbed in TWO levels; the service method itself is never
// patched (patching service methods SIGBUS-crashes on darwin/arm64).

const (
	fwmEdgeOrderConfigTestGroupId  = "cfwg-12345"
	fwmEdgeOrderConfigTestOutRule1 = "edge-rule-0001"
	fwmEdgeOrderConfigTestOutRule2 = "edge-rule-0002"
	fwmEdgeOrderConfigTestOutRule3 = "edge-rule-0003"
	fwmEdgeOrderConfigTestInRule1  = "edge-rule-1001"
)

func fwmEdgeOrderConfigStr(v string) *string { return &v }

func fwmEdgeOrderConfigInt64(v int64) *int64 { return &v }

// fwmEdgeOrderConfigTestOutIds returns the ordered outbound rule ids used
// across the tests.
func fwmEdgeOrderConfigTestOutIds() []string {
	return []string{
		fwmEdgeOrderConfigTestOutRule1,
		fwmEdgeOrderConfigTestOutRule2,
		fwmEdgeOrderConfigTestOutRule3,
	}
}

// fwmEdgeOrderConfigTestList builds a string list value from ids.
func fwmEdgeOrderConfigTestList(ids ...string) types.List {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}

	return types.ListValueMust(types.StringType, values)
}

// fwmEdgeOrderConfigTestRuleBody builds one cloud-side rule body with the
// fields the write path must carry over verbatim.
func fwmEdgeOrderConfigTestRuleBody(ruleId string, direction, sequence int64, withMember bool) *fwmv20250611.EdgeAclRuleResp {
	rule := &fwmv20250611.EdgeAclRuleResp{
		RuleId:          fwmEdgeOrderConfigStr(ruleId),
		Sequence:        fwmEdgeOrderConfigInt64(sequence),
		Direction:       fwmEdgeOrderConfigInt64(direction),
		SourceContent:   fwmEdgeOrderConfigStr(ruleId + "-source"),
		SourceType:      fwmEdgeOrderConfigStr("net"),
		TargetContent:   fwmEdgeOrderConfigStr(ruleId + "-target"),
		TargetType:      fwmEdgeOrderConfigStr("net"),
		Port:            fwmEdgeOrderConfigStr("443"),
		Protocol:        fwmEdgeOrderConfigStr("TCP"),
		RuleAction:      fwmEdgeOrderConfigStr("accept"),
		Description:     fwmEdgeOrderConfigStr("desc of " + ruleId),
		Scope:           fwmEdgeOrderConfigStr("scope of " + ruleId),
		ParamTemplateId: fwmEdgeOrderConfigStr("ppm-" + ruleId),
	}
	if withMember {
		rule.BelongMember = &fwmv20250611.MemberInfo{MemberId: fwmEdgeOrderConfigStr("member-" + ruleId)}
	}

	return rule
}

// fwmEdgeOrderConfigTestModel builds the terraform model used for plan/state:
// an out list with 3 entries and an in list with 1 entry.
func fwmEdgeOrderConfigTestModel() svfwm.FwmEdgeAclRuleOrderConfigResourceModel {
	return svfwm.FwmEdgeAclRuleOrderConfigResourceModel{
		Id:            types.StringNull(),
		GroupId:       types.StringValue(fwmEdgeOrderConfigTestGroupId),
		OutRuleIdList: fwmEdgeOrderConfigTestList(fwmEdgeOrderConfigTestOutIds()...),
		InRuleIdList:  fwmEdgeOrderConfigTestList(fwmEdgeOrderConfigTestInRule1),
	}
}

// patchFwmEdgeOrderConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchFwmEdgeOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmEdgeOrderConfigDescribe stubs DescribeEdgeAclRules with a
// per-direction answer. A request carrying the RuleId exact-match filter
// (the write path) only receives the matching rule; an unfiltered request
// (the read path) receives every rule of the direction. It also records the
// seen (direction, ruleId-filter) query pairs.
func stubFwmEdgeOrderConfigDescribe(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, rulesByDirection map[int64][]*fwmv20250611.EdgeAclRuleResp, seenQueries *[]string) {
	patches.ApplyMethodFunc(fwmClient, "DescribeEdgeAclRules", func(request *fwmv20250611.DescribeEdgeAclRulesRequest) (*fwmv20250611.DescribeEdgeAclRulesResponse, error) {
		direction := int64(-1)
		if request.Direction != nil {
			direction = *request.Direction
		}

		ruleIdFilter := ""
		if len(request.Filters) > 0 && request.Filters[0] != nil && len(request.Filters[0].Values) > 0 && request.Filters[0].Values[0] != nil {
			ruleIdFilter = *request.Filters[0].Values[0]
		}
		if seenQueries != nil {
			*seenQueries = append(*seenQueries, fmt.Sprintf("dir%d|%s", direction, ruleIdFilter))
		}

		matched := make([]*fwmv20250611.EdgeAclRuleResp, 0)
		for _, rule := range rulesByDirection[direction] {
			if ruleIdFilter == "" || (rule.RuleId != nil && *rule.RuleId == ruleIdFilter) {
				matched = append(matched, rule)
			}
		}

		return &fwmv20250611.DescribeEdgeAclRulesResponse{Response: &fwmv20250611.DescribeEdgeAclRulesResponseParams{
			TotalCount: fwmEdgeOrderConfigInt64(int64(len(matched))),
			Rules:      matched,
			RequestId:  fwmEdgeOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmEdgeOrderConfigDescribeApiError stubs the DescribeEdgeAclRules API
// with a transport error.
func stubFwmEdgeOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeEdgeAclRules", func(request *fwmv20250611.DescribeEdgeAclRulesRequest) (*fwmv20250611.DescribeEdgeAclRulesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmEdgeOrderConfigModify stubs the ModifyEdgeAclRule API and captures
// every request in order.
func stubFwmEdgeOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture *[]*fwmv20250611.ModifyEdgeAclRuleRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifyEdgeAclRule", func(request *fwmv20250611.ModifyEdgeAclRuleRequest) (*fwmv20250611.ModifyEdgeAclRuleResponse, error) {
		if capture != nil {
			*capture = append(*capture, request)
		}

		return &fwmv20250611.ModifyEdgeAclRuleResponse{Response: &fwmv20250611.ModifyEdgeAclRuleResponseParams{
			RequestId: fwmEdgeOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmEdgeOrderConfigModifyApiError stubs the ModifyEdgeAclRule API with
// a transport error (a plain fmt.Errorf is non-retryable: no waiting).
func stubFwmEdgeOrderConfigModifyApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "ModifyEdgeAclRule", func(request *fwmv20250611.ModifyEdgeAclRuleRequest) (*fwmv20250611.ModifyEdgeAclRuleResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})
}

// fwmEdgeOrderConfigTestContext wires the resource to a configured client.
type fwmEdgeOrderConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newFwmEdgeOrderConfigTestContext(t *testing.T) *fwmEdgeOrderConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svfwm.NewFwmEdgeAclRuleOrderConfigResource()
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

	return &fwmEdgeOrderConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *fwmEdgeOrderConfigTestContext) plan(t *testing.T, m svfwm.FwmEdgeAclRuleOrderConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *fwmEdgeOrderConfigTestContext) state(t *testing.T, m svfwm.FwmEdgeAclRuleOrderConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// assertFwmEdgeOrderConfigCapturedOrder checks the captured write requests
// cover the out list (OrderIndex 1..3, direction 0) followed by the in list
// (OrderIndex 1, direction 1), each carrying the group id and the full rule
// body fetched from the describe API.
func assertFwmEdgeOrderConfigCapturedOrder(t *testing.T, captured []*fwmv20250611.ModifyEdgeAclRuleRequest) {
	t.Helper()

	expectations := []struct {
		ruleId    string
		order     int64
		direction int64
		withBody  bool
	}{
		{fwmEdgeOrderConfigTestOutRule1, 1, 0, true},
		{fwmEdgeOrderConfigTestOutRule2, 2, 0, false},
		{fwmEdgeOrderConfigTestOutRule3, 3, 0, false},
		{fwmEdgeOrderConfigTestInRule1, 1, 1, false},
	}

	if !assert.Len(t, captured, len(expectations), "one ModifyEdgeAclRule call per list entry across both directions") {
		return
	}

	for i, expect := range expectations {
		request := captured[i]
		if !assert.NotNil(t, request, "ModifyEdgeAclRule request %d is nil", i) {
			continue
		}
		if !assert.NotNil(t, request.Rule, "request %d: Rule is nil", i) {
			continue
		}

		assert.Equal(t, fwmEdgeOrderConfigTestGroupId, *request.GroupId, "request %d: the group id must match the configuration", i)
		assert.Equal(t, expect.ruleId, *request.Rule.RuleId, "request %d: the rule id must match the list entry", i)
		assert.NotNil(t, request.Rule.OrderIndex, "request %d: OrderIndex is nil", i)
		if request.Rule.OrderIndex != nil {
			assert.Equal(t, expect.order, *request.Rule.OrderIndex, "request %d: the order index must follow the list position", i)
		}
		assert.NotNil(t, request.Rule.Direction, "request %d: Direction is nil", i)
		if request.Rule.Direction != nil {
			assert.Equal(t, expect.direction, *request.Rule.Direction, "request %d: the direction must match the list", i)
		}

		if expect.withBody {
			// The write API requires the complete rule info: every field
			// copied from the describe answer must be carried over.
			assert.Equal(t, fwmEdgeOrderConfigTestOutRule1+"-source", *request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
			assert.Equal(t, "net", *request.Rule.SourceType)
			assert.Equal(t, "443", *request.Rule.Port)
			assert.Equal(t, "TCP", *request.Rule.Protocol)
			assert.Equal(t, "accept", *request.Rule.RuleAction)
			assert.Equal(t, "desc of "+fwmEdgeOrderConfigTestOutRule1, *request.Rule.Description)
			assert.Equal(t, "member-"+fwmEdgeOrderConfigTestOutRule1, *request.Rule.BelongMemberId, "the BelongMember.MemberId must be carried over")
		} else {
			assert.NotNil(t, request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
		}
	}
}

// TestFwmEdgeOrderConfigCreateSuccess verifies Create resolves each rule id
// through DescribeEdgeAclRules (RuleId exact filter + direction), then calls
// ModifyEdgeAclRule once per entry across both directions with independent
// ordering, and records the group_id value as the state id.
func TestFwmEdgeOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{
		0: {
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule3, 0, 3, false),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule1, 0, 1, true),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule2, 0, 2, false),
		},
		1: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestInRule1, 1, 1, false)},
	}, &seenQueries)

	var captured []*fwmv20250611.ModifyEdgeAclRuleRequest
	stubFwmEdgeOrderConfigModify(patches, fwmClient, &captured)

	model := fwmEdgeOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assert.Equal(t, []string{"dir0|" + fwmEdgeOrderConfigTestOutRule1, "dir0|" + fwmEdgeOrderConfigTestOutRule2, "dir0|" + fwmEdgeOrderConfigTestOutRule3, "dir1|" + fwmEdgeOrderConfigTestInRule1}, seenQueries,
		"the write path must exact-lookup each rule in its own direction")
	assertFwmEdgeOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmEdgeAclRuleOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmEdgeOrderConfigTestGroupId, got.Id.ValueString(), "id must be the group_id value")
	assert.Equal(t, model.OutRuleIdList, got.OutRuleIdList, "the out list must be recorded verbatim")
	assert.Equal(t, model.InRuleIdList, got.InRuleIdList, "the in list must be recorded verbatim")
}

// TestFwmEdgeOrderConfigCreateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmEdgeOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{
		0: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule1, 0, 1, false)},
		1: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestInRule1, 1, 1, false)},
	}, nil)
	stubFwmEdgeOrderConfigModifyApiError(patches, fwmClient)

	model := fwmEdgeOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmEdgeOrderConfigCreateDescribeApiError verifies a describe failure
// during the pre-write exact-lookup surfaces as an error diagnostic.
func TestFwmEdgeOrderConfigCreateDescribeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmEdgeOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when the rule lookup fails")
}

// TestFwmEdgeOrderConfigCreateUnknownRule verifies a rule id the cloud does
// not know is an error instead of a blind modify call.
func TestFwmEdgeOrderConfigCreateUnknownRule(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	// Both directions answer empty: no rule can be resolved.
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{}, nil)

	var captured []*fwmv20250611.ModifyEdgeAclRuleRequest
	stubFwmEdgeOrderConfigModify(patches, fwmClient, &captured)

	model := fwmEdgeOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when a rule does not exist in the cloud")
	assert.Empty(t, captured, "no modify call may be issued for an unknown rule")
}

// TestFwmEdgeOrderConfigReadSuccess verifies Read queries each direction
// separately (Direction = 0 / 1), sorts the returned rules by Sequence and
// records the RuleId lists back into the matching attributes.
func TestFwmEdgeOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{
		0: {
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule3, 0, 3, false),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule1, 0, 1, false),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule2, 0, 2, false),
			{RuleId: fwmEdgeOrderConfigStr("edge-rule-no-seq")},
		},
		1: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestInRule1, 1, 1, false)},
	}, &seenQueries)

	model := fwmEdgeOrderConfigTestModel()
	model.OutRuleIdList = types.ListNull(types.StringType)
	model.InRuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())
	assert.Equal(t, []string{"dir0|", "dir1|"}, seenQueries,
		"Read must query each direction once without the RuleId filter")

	var got svfwm.FwmEdgeAclRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, model.Id, got.Id, "Read must keep the id verbatim")

	assertOutElements := func(list types.List, wantIds []string, label string) {
		t.Helper()

		elements := list.Elements()
		if !assert.Len(t, elements, len(wantIds), label) {
			return
		}
		for i, want := range wantIds {
			strValue, ok := elements[i].(types.String)
			if !ok {
				t.Fatalf("unexpected list element type %T", elements[i])
			}
			assert.Equal(t, want, strValue.ValueString(), "%s element %d must follow the Sequence order", label, i)
		}
	}

	assertOutElements(got.OutRuleIdList, fwmEdgeOrderConfigTestOutIds(), "out")
	assertOutElements(got.InRuleIdList, []string{fwmEdgeOrderConfigTestInRule1}, "in")
}

// TestFwmEdgeOrderConfigReadEmpty verifies Read keeps a null state list
// untouched when the cloud reports an empty direction (no spurious diff).
func TestFwmEdgeOrderConfigReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{}, nil)

	model := fwmEdgeOrderConfigTestModel()
	model.OutRuleIdList = types.ListNull(types.StringType)
	model.InRuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	var got svfwm.FwmEdgeAclRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.True(t, got.OutRuleIdList.IsNull(), "a null list must stay null when the cloud direction is empty")
	assert.True(t, got.InRuleIdList.IsNull(), "a null list must stay null when the cloud direction is empty")
}

// TestFwmEdgeOrderConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestFwmEdgeOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmEdgeOrderConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmEdgeOrderConfigUpdateSuccess verifies Update shares the write path,
// keeps the id of the existing state, and applies the new order of both
// directions.
func TestFwmEdgeOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{
		0: {
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule1, 0, 1, true),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule2, 0, 2, false),
			fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule3, 0, 3, false),
		},
		1: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestInRule1, 1, 1, false)},
	}, nil)

	var captured []*fwmv20250611.ModifyEdgeAclRuleRequest
	stubFwmEdgeOrderConfigModify(patches, fwmClient, &captured)

	planModel := fwmEdgeOrderConfigTestModel()
	stateModel := fwmEdgeOrderConfigTestModel()
	stateModel.Id = types.StringValue(fwmEdgeOrderConfigTestGroupId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assertFwmEdgeOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmEdgeAclRuleOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmEdgeOrderConfigTestGroupId, got.Id.ValueString(), "the id must be carried over from the existing state")
	assert.Equal(t, planModel.OutRuleIdList, got.OutRuleIdList)
	assert.Equal(t, planModel.InRuleIdList, got.InRuleIdList)
}

// TestFwmEdgeOrderConfigUpdateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmEdgeOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.EdgeAclRuleResp{
		0: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestOutRule1, 0, 1, false)},
		1: {fwmEdgeOrderConfigTestRuleBody(fwmEdgeOrderConfigTestInRule1, 1, 1, false)},
	}, nil)
	stubFwmEdgeOrderConfigModifyApiError(patches, fwmClient)

	planModel := fwmEdgeOrderConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmEdgeOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, fwmEdgeOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmEdgeOrderConfigDeleteIsNoop verifies Delete calls no API: the
// resource only applies an ordering to rules it does not own.
func TestFwmEdgeOrderConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmEdgeOrderConfigTestContext(t)
	fwmClient := patchFwmEdgeOrderConfigSdkClient(patches, ctx.client)
	stubFwmEdgeOrderConfigModifyApiError(patches, fwmClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmEdgeOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmEdgeOrderConfigImportSuccess verifies the import addresses the
// resource by its group_id: the given string is stored verbatim in the id
// attribute; the lists stay null and are backfilled by the user
// configuration after the import.
func TestFwmEdgeOrderConfigImportSuccess(t *testing.T) {
	ctx := newFwmEdgeOrderConfigTestContext(t)

	res, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	// Pre-populate the state with the full schema shape: ImportStatePassthroughID
	// rewrites the `id` attribute in place, which requires a valid object value.
	baseModel := fwmEdgeOrderConfigTestModel()
	baseModel.Id = types.StringNull()
	baseModel.OutRuleIdList = types.ListNull(types.StringType)
	baseModel.InRuleIdList = types.ListNull(types.StringType)
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmEdgeOrderConfigTestGroupId}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmEdgeAclRuleOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmEdgeOrderConfigTestGroupId, got.Id.ValueString(), "the import must store the group_id verbatim")
		assert.Equal(t, fwmEdgeOrderConfigTestGroupId, got.GroupId.ValueString(), "the import must also fill the group_id attribute, otherwise the next apply forces a replacement")
		assert.True(t, got.OutRuleIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
		assert.True(t, got.InRuleIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
	}
}
