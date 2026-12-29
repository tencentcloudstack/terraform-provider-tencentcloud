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

// ---- gomonkey-based unit tests for tencentcloud_fwm_nat_acl_rule_order_config
// (framework reference resource) ----
// Run with: go test ./tencentcloud/services/fwm/ -run "TestFwmNatOrderConfig"
//   -v -count=1 -gcflags="all=-l"
//
// Stubbing mode (mandatory): the versioned client accessor + the SDK client
// method are stubbed in TWO levels; the service method itself is never
// patched (patching service methods SIGBUS-crashes on darwin/arm64).

const (
	fwmNatOrderConfigTestGroupId  = "cfwg-nat-123"
	fwmNatOrderConfigTestOutRule1 = "nat-rule-0001"
	fwmNatOrderConfigTestOutRule2 = "nat-rule-0002"
	fwmNatOrderConfigTestOutRule3 = "nat-rule-0003"
	fwmNatOrderConfigTestInRule1  = "nat-rule-1001"
)

func fwmNatOrderConfigStr(v string) *string { return &v }

func fwmNatOrderConfigInt64(v int64) *int64 { return &v }

// fwmNatOrderConfigTestOutIds returns the ordered outbound rule ids used
// across the tests.
func fwmNatOrderConfigTestOutIds() []string {
	return []string{
		fwmNatOrderConfigTestOutRule1,
		fwmNatOrderConfigTestOutRule2,
		fwmNatOrderConfigTestOutRule3,
	}
}

// fwmNatOrderConfigTestList builds a string list value from ids.
func fwmNatOrderConfigTestList(ids ...string) types.List {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}

	return types.ListValueMust(types.StringType, values)
}

// fwmNatOrderConfigTestRuleBody builds one cloud-side rule body with the
// fields the write path must carry over verbatim.
func fwmNatOrderConfigTestRuleBody(ruleId string, direction, sequence int64, withMember bool) *fwmv20250611.NatAclRuleResp {
	rule := &fwmv20250611.NatAclRuleResp{
		RuleId:          fwmNatOrderConfigStr(ruleId),
		Sequence:        fwmNatOrderConfigInt64(sequence),
		Direction:       fwmNatOrderConfigInt64(direction),
		SourceContent:   fwmNatOrderConfigStr(ruleId + "-source"),
		SourceType:      fwmNatOrderConfigStr("net"),
		TargetContent:   fwmNatOrderConfigStr(ruleId + "-target"),
		TargetType:      fwmNatOrderConfigStr("net"),
		Port:            fwmNatOrderConfigStr("80"),
		Protocol:        fwmNatOrderConfigStr("HTTP"),
		RuleAction:      fwmNatOrderConfigStr("drop"),
		Description:     fwmNatOrderConfigStr("desc of " + ruleId),
		Scope:           fwmNatOrderConfigStr("scope of " + ruleId),
		ParamTemplateId: fwmNatOrderConfigStr("ppm-" + ruleId),
	}
	if withMember {
		rule.BelongMember = &fwmv20250611.MemberInfo{MemberId: fwmNatOrderConfigStr("member-" + ruleId)}
	}

	return rule
}

// fwmNatOrderConfigTestModel builds the terraform model used for plan/state:
// an out list with 3 entries and an in list with 1 entry.
func fwmNatOrderConfigTestModel() svfwm.FwmNatAclRuleOrderConfigResourceModel {
	return svfwm.FwmNatAclRuleOrderConfigResourceModel{
		Id:            types.StringNull(),
		GroupId:       types.StringValue(fwmNatOrderConfigTestGroupId),
		OutRuleIdList: fwmNatOrderConfigTestList(fwmNatOrderConfigTestOutIds()...),
		InRuleIdList:  fwmNatOrderConfigTestList(fwmNatOrderConfigTestInRule1),
	}
}

// patchFwmNatOrderConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchFwmNatOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmNatOrderConfigDescribe stubs DescribeNatAclRules with a
// per-direction answer. A request carrying the RuleId exact-match filter
// (the write path) only receives the matching rule; an unfiltered request
// (the read path) receives every rule of the direction. It also records the
// seen (direction, ruleId-filter) query pairs.
func stubFwmNatOrderConfigDescribe(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, rulesByDirection map[int64][]*fwmv20250611.NatAclRuleResp, seenQueries *[]string) {
	patches.ApplyMethodFunc(fwmClient, "DescribeNatAclRules", func(request *fwmv20250611.DescribeNatAclRulesRequest) (*fwmv20250611.DescribeNatAclRulesResponse, error) {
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

		matched := make([]*fwmv20250611.NatAclRuleResp, 0)
		for _, rule := range rulesByDirection[direction] {
			if ruleIdFilter == "" || (rule.RuleId != nil && *rule.RuleId == ruleIdFilter) {
				matched = append(matched, rule)
			}
		}

		return &fwmv20250611.DescribeNatAclRulesResponse{Response: &fwmv20250611.DescribeNatAclRulesResponseParams{
			TotalCount: fwmNatOrderConfigInt64(int64(len(matched))),
			Rules:      matched,
			RequestId:  fwmNatOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmNatOrderConfigDescribeApiError stubs the DescribeNatAclRules API
// with a transport error.
func stubFwmNatOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeNatAclRules", func(request *fwmv20250611.DescribeNatAclRulesRequest) (*fwmv20250611.DescribeNatAclRulesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmNatOrderConfigModify stubs the ModifyNatAclRule API and captures
// every request in order.
func stubFwmNatOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture *[]*fwmv20250611.ModifyNatAclRuleRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifyNatAclRule", func(request *fwmv20250611.ModifyNatAclRuleRequest) (*fwmv20250611.ModifyNatAclRuleResponse, error) {
		if capture != nil {
			*capture = append(*capture, request)
		}

		return &fwmv20250611.ModifyNatAclRuleResponse{Response: &fwmv20250611.ModifyNatAclRuleResponseParams{
			RequestId: fwmNatOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmNatOrderConfigModifyApiError stubs the ModifyNatAclRule API with a
// transport error (a plain fmt.Errorf is non-retryable: no waiting).
func stubFwmNatOrderConfigModifyApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "ModifyNatAclRule", func(request *fwmv20250611.ModifyNatAclRuleRequest) (*fwmv20250611.ModifyNatAclRuleResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})
}

// fwmNatOrderConfigTestContext wires the resource to a configured client.
type fwmNatOrderConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newFwmNatOrderConfigTestContext(t *testing.T) *fwmNatOrderConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svfwm.NewFwmNatAclRuleOrderConfigResource()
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

	return &fwmNatOrderConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *fwmNatOrderConfigTestContext) plan(t *testing.T, m svfwm.FwmNatAclRuleOrderConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *fwmNatOrderConfigTestContext) state(t *testing.T, m svfwm.FwmNatAclRuleOrderConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// assertFwmNatOrderConfigCapturedOrder checks the captured write requests
// cover the out list (OrderIndex 1..3, direction 0) followed by the in list
// (OrderIndex 1, direction 1), each carrying the group id and the full rule
// body fetched from the describe API.
func assertFwmNatOrderConfigCapturedOrder(t *testing.T, captured []*fwmv20250611.ModifyNatAclRuleRequest) {
	t.Helper()

	expectations := []struct {
		ruleId    string
		order     int64
		direction int64
		withBody  bool
	}{
		{fwmNatOrderConfigTestOutRule1, 1, 0, true},
		{fwmNatOrderConfigTestOutRule2, 2, 0, false},
		{fwmNatOrderConfigTestOutRule3, 3, 0, false},
		{fwmNatOrderConfigTestInRule1, 1, 1, false},
	}

	if !assert.Len(t, captured, len(expectations), "one ModifyNatAclRule call per list entry across both directions") {
		return
	}

	for i, expect := range expectations {
		request := captured[i]
		if !assert.NotNil(t, request, "ModifyNatAclRule request %d is nil", i) {
			continue
		}
		if !assert.NotNil(t, request.Rule, "request %d: Rule is nil", i) {
			continue
		}

		assert.Equal(t, fwmNatOrderConfigTestGroupId, *request.GroupId, "request %d: the group id must match the configuration", i)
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
			assert.Equal(t, fwmNatOrderConfigTestOutRule1+"-source", *request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
			assert.Equal(t, "net", *request.Rule.SourceType)
			assert.Equal(t, "80", *request.Rule.Port)
			assert.Equal(t, "HTTP", *request.Rule.Protocol)
			assert.Equal(t, "drop", *request.Rule.RuleAction)
			assert.Equal(t, "desc of "+fwmNatOrderConfigTestOutRule1, *request.Rule.Description)
			assert.Equal(t, "member-"+fwmNatOrderConfigTestOutRule1, *request.Rule.BelongMemberId, "the BelongMember.MemberId must be carried over")
		} else {
			assert.NotNil(t, request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
		}
	}
}

// TestFwmNatOrderConfigCreateSuccess verifies Create resolves each rule id
// through DescribeNatAclRules (RuleId exact filter + direction), then calls
// ModifyNatAclRule once per entry across both directions with independent
// ordering, and records the group_id value as the state id.
func TestFwmNatOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{
		0: {
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule3, 0, 3, false),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule1, 0, 1, true),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule2, 0, 2, false),
		},
		1: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestInRule1, 1, 1, false)},
	}, &seenQueries)

	var captured []*fwmv20250611.ModifyNatAclRuleRequest
	stubFwmNatOrderConfigModify(patches, fwmClient, &captured)

	model := fwmNatOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assert.Equal(t, []string{"dir0|" + fwmNatOrderConfigTestOutRule1, "dir0|" + fwmNatOrderConfigTestOutRule2, "dir0|" + fwmNatOrderConfigTestOutRule3, "dir1|" + fwmNatOrderConfigTestInRule1}, seenQueries,
		"the write path must exact-lookup each rule in its own direction")
	assertFwmNatOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmNatAclRuleOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmNatOrderConfigTestGroupId, got.Id.ValueString(), "id must be the group_id value")
	assert.Equal(t, model.OutRuleIdList, got.OutRuleIdList, "the out list must be recorded verbatim")
	assert.Equal(t, model.InRuleIdList, got.InRuleIdList, "the in list must be recorded verbatim")
}

// TestFwmNatOrderConfigCreateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmNatOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{
		0: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule1, 0, 1, false)},
		1: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestInRule1, 1, 1, false)},
	}, nil)
	stubFwmNatOrderConfigModifyApiError(patches, fwmClient)

	model := fwmNatOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmNatOrderConfigCreateDescribeApiError verifies a describe failure
// during the pre-write exact-lookup surfaces as an error diagnostic.
func TestFwmNatOrderConfigCreateDescribeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmNatOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when the rule lookup fails")
}

// TestFwmNatOrderConfigCreateUnknownRule verifies a rule id the cloud does
// not know is an error instead of a blind modify call.
func TestFwmNatOrderConfigCreateUnknownRule(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	// Both directions answer empty: no rule can be resolved.
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{}, nil)

	var captured []*fwmv20250611.ModifyNatAclRuleRequest
	stubFwmNatOrderConfigModify(patches, fwmClient, &captured)

	model := fwmNatOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when a rule does not exist in the cloud")
	assert.Empty(t, captured, "no modify call may be issued for an unknown rule")
}

// TestFwmNatOrderConfigReadSuccess verifies Read queries each direction
// separately (Direction = 0 / 1), sorts the returned rules by Sequence and
// records the RuleId lists back into the matching attributes.
func TestFwmNatOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{
		0: {
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule3, 0, 3, false),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule1, 0, 1, false),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule2, 0, 2, false),
			{RuleId: fwmNatOrderConfigStr("nat-rule-no-seq")},
		},
		1: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestInRule1, 1, 1, false)},
	}, &seenQueries)

	model := fwmNatOrderConfigTestModel()
	model.OutRuleIdList = types.ListNull(types.StringType)
	model.InRuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())
	assert.Equal(t, []string{"dir0|", "dir1|"}, seenQueries,
		"Read must query each direction once without the RuleId filter")

	var got svfwm.FwmNatAclRuleOrderConfigResourceModel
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

	assertOutElements(got.OutRuleIdList, fwmNatOrderConfigTestOutIds(), "out")
	assertOutElements(got.InRuleIdList, []string{fwmNatOrderConfigTestInRule1}, "in")
}

// TestFwmNatOrderConfigReadEmpty verifies Read keeps a null state list
// untouched when the cloud reports an empty direction (no spurious diff).
func TestFwmNatOrderConfigReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{}, nil)

	model := fwmNatOrderConfigTestModel()
	model.OutRuleIdList = types.ListNull(types.StringType)
	model.InRuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	var got svfwm.FwmNatAclRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.True(t, got.OutRuleIdList.IsNull(), "a null list must stay null when the cloud direction is empty")
	assert.True(t, got.InRuleIdList.IsNull(), "a null list must stay null when the cloud direction is empty")
}

// TestFwmNatOrderConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestFwmNatOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmNatOrderConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmNatOrderConfigUpdateSuccess verifies Update shares the write path,
// keeps the id of the existing state, and applies the new order of both
// directions.
func TestFwmNatOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{
		0: {
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule1, 0, 1, true),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule2, 0, 2, false),
			fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule3, 0, 3, false),
		},
		1: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestInRule1, 1, 1, false)},
	}, nil)

	var captured []*fwmv20250611.ModifyNatAclRuleRequest
	stubFwmNatOrderConfigModify(patches, fwmClient, &captured)

	planModel := fwmNatOrderConfigTestModel()
	stateModel := fwmNatOrderConfigTestModel()
	stateModel.Id = types.StringValue(fwmNatOrderConfigTestGroupId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assertFwmNatOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmNatAclRuleOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmNatOrderConfigTestGroupId, got.Id.ValueString(), "the id must be carried over from the existing state")
	assert.Equal(t, planModel.OutRuleIdList, got.OutRuleIdList)
	assert.Equal(t, planModel.InRuleIdList, got.InRuleIdList)
}

// TestFwmNatOrderConfigUpdateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmNatOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigDescribe(patches, fwmClient, map[int64][]*fwmv20250611.NatAclRuleResp{
		0: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestOutRule1, 0, 1, false)},
		1: {fwmNatOrderConfigTestRuleBody(fwmNatOrderConfigTestInRule1, 1, 1, false)},
	}, nil)
	stubFwmNatOrderConfigModifyApiError(patches, fwmClient)

	planModel := fwmNatOrderConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmNatOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, fwmNatOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmNatOrderConfigDeleteIsNoop verifies Delete calls no API: the
// resource only applies an ordering to rules it does not own.
func TestFwmNatOrderConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmNatOrderConfigTestContext(t)
	fwmClient := patchFwmNatOrderConfigSdkClient(patches, ctx.client)
	stubFwmNatOrderConfigModifyApiError(patches, fwmClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmNatOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmNatOrderConfigImportSuccess verifies the import addresses the
// resource by its group_id: the given string is stored verbatim in the id
// attribute; the lists stay null and are backfilled by the user
// configuration after the import.
func TestFwmNatOrderConfigImportSuccess(t *testing.T) {
	ctx := newFwmNatOrderConfigTestContext(t)

	res, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	// Pre-populate the state with the full schema shape: ImportStatePassthroughID
	// rewrites the `id` attribute in place, which requires a valid object value.
	baseModel := fwmNatOrderConfigTestModel()
	baseModel.Id = types.StringNull()
	baseModel.OutRuleIdList = types.ListNull(types.StringType)
	baseModel.InRuleIdList = types.ListNull(types.StringType)
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmNatOrderConfigTestGroupId}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmNatAclRuleOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmNatOrderConfigTestGroupId, got.Id.ValueString(), "the import must store the group_id verbatim")
		assert.Equal(t, fwmNatOrderConfigTestGroupId, got.GroupId.ValueString(), "the import must also fill the group_id attribute, otherwise the next apply forces a replacement")
		assert.True(t, got.OutRuleIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
		assert.True(t, got.InRuleIdList.IsNull(), "the lists are backfilled by the user configuration after the import")
	}
}
