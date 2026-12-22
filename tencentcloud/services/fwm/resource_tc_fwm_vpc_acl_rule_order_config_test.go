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
// tencentcloud_fwm_vpc_acl_rule_order_config (framework reference resource)
// ----
// Run with: go test ./tencentcloud/services/fwm/ -run "TestFwmVpcOrderConfig"
//   -v -count=1 -gcflags="all=-l"
//
// Stubbing mode (mandatory): the versioned client accessor + the SDK client
// method are stubbed in TWO levels; the service method itself is never
// patched (patching service methods SIGBUS-crashes on darwin/arm64).

const (
	fwmVpcOrderConfigTestGroupId = "cfwg-vpc-123"
	fwmVpcOrderConfigTestRule1   = "vpc-rule-0001"
	fwmVpcOrderConfigTestRule2   = "vpc-rule-0002"
	fwmVpcOrderConfigTestRule3   = "vpc-rule-0003"
)

func fwmVpcOrderConfigStr(v string) *string { return &v }

func fwmVpcOrderConfigInt64(v int64) *int64 { return &v }

// fwmVpcOrderConfigTestIds returns the ordered rule ids used across the
// tests.
func fwmVpcOrderConfigTestIds() []string {
	return []string{
		fwmVpcOrderConfigTestRule1,
		fwmVpcOrderConfigTestRule2,
		fwmVpcOrderConfigTestRule3,
	}
}

// fwmVpcOrderConfigTestList builds a string list value from ids.
func fwmVpcOrderConfigTestList(ids ...string) types.List {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}

	return types.ListValueMust(types.StringType, values)
}

// fwmVpcOrderConfigTestRuleBody builds one cloud-side rule body with the
// fields the write path must carry over verbatim.
func fwmVpcOrderConfigTestRuleBody(ruleId string, sequence int64, withMember bool) *fwmv20250611.VpcAclRuleResp {
	rule := &fwmv20250611.VpcAclRuleResp{
		RuleId:          fwmVpcOrderConfigStr(ruleId),
		Sequence:        fwmVpcOrderConfigInt64(sequence),
		SourceContent:   fwmVpcOrderConfigStr(ruleId + "-source"),
		SourceType:      fwmVpcOrderConfigStr("net"),
		DestContent:     fwmVpcOrderConfigStr(ruleId + "-dest"),
		DestType:        fwmVpcOrderConfigStr("subnet"),
		Protocol:        fwmVpcOrderConfigStr("UDP"),
		Port:            fwmVpcOrderConfigStr("53"),
		RuleAction:      fwmVpcOrderConfigStr("log"),
		Description:     fwmVpcOrderConfigStr("desc of " + ruleId),
		ParamTemplateId: fwmVpcOrderConfigStr("ppm-" + ruleId),
		EdgeId:          fwmVpcOrderConfigStr("edge-" + ruleId),
		FwGroupId:       fwmVpcOrderConfigStr(fwmVpcOrderConfigTestGroupId),
	}
	if withMember {
		rule.BelongMember = &fwmv20250611.MemberInfo{MemberId: fwmVpcOrderConfigStr("member-" + ruleId)}
	}

	return rule
}

// fwmVpcOrderConfigTestModel builds the terraform model used for plan/state:
// a list with 3 entries.
func fwmVpcOrderConfigTestModel() svfwm.FwmVpcAclRuleOrderConfigResourceModel {
	return svfwm.FwmVpcAclRuleOrderConfigResourceModel{
		Id:         types.StringNull(),
		GroupId:    types.StringValue(fwmVpcOrderConfigTestGroupId),
		RuleIdList: fwmVpcOrderConfigTestList(fwmVpcOrderConfigTestIds()...),
	}
}

// patchFwmVpcOrderConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchFwmVpcOrderConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *fwmv20250611.Client {
	fwmClient := &fwmv20250611.Client{}
	patches.ApplyMethodReturn(client, "UseFwmV20250611Client", fwmClient)

	return fwmClient
}

// stubFwmVpcOrderConfigDescribe stubs DescribeVpcAclRules. A request
// carrying the RuleId exact-match filter (the write path) only receives the
// matching rule; an unfiltered request (the read path) receives every rule.
// It also records the seen (ruleId-filter) query values.
func stubFwmVpcOrderConfigDescribe(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, rules []*fwmv20250611.VpcAclRuleResp, seenQueries *[]string) {
	patches.ApplyMethodFunc(fwmClient, "DescribeVpcAclRules", func(request *fwmv20250611.DescribeVpcAclRulesRequest) (*fwmv20250611.DescribeVpcAclRulesResponse, error) {
		ruleIdFilter := ""
		if len(request.Filters) > 0 && request.Filters[0] != nil && len(request.Filters[0].Values) > 0 && request.Filters[0].Values[0] != nil {
			ruleIdFilter = *request.Filters[0].Values[0]
		}
		if seenQueries != nil {
			*seenQueries = append(*seenQueries, ruleIdFilter)
		}

		matched := make([]*fwmv20250611.VpcAclRuleResp, 0)
		for _, rule := range rules {
			if ruleIdFilter == "" || (rule.RuleId != nil && *rule.RuleId == ruleIdFilter) {
				matched = append(matched, rule)
			}
		}

		return &fwmv20250611.DescribeVpcAclRulesResponse{Response: &fwmv20250611.DescribeVpcAclRulesResponseParams{
			TotalCount: fwmVpcOrderConfigInt64(int64(len(matched))),
			Rules:      matched,
			RequestId:  fwmVpcOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmVpcOrderConfigDescribeApiError stubs the DescribeVpcAclRules API
// with a transport error.
func stubFwmVpcOrderConfigDescribeApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "DescribeVpcAclRules", func(request *fwmv20250611.DescribeVpcAclRulesRequest) (*fwmv20250611.DescribeVpcAclRulesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})
}

// stubFwmVpcOrderConfigModify stubs the ModifyVpcAclRule API and captures
// every request in order.
func stubFwmVpcOrderConfigModify(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client, capture *[]*fwmv20250611.ModifyVpcAclRuleRequest) {
	patches.ApplyMethodFunc(fwmClient, "ModifyVpcAclRule", func(request *fwmv20250611.ModifyVpcAclRuleRequest) (*fwmv20250611.ModifyVpcAclRuleResponse, error) {
		if capture != nil {
			*capture = append(*capture, request)
		}

		return &fwmv20250611.ModifyVpcAclRuleResponse{Response: &fwmv20250611.ModifyVpcAclRuleResponseParams{
			RequestId: fwmVpcOrderConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubFwmVpcOrderConfigModifyApiError stubs the ModifyVpcAclRule API with a
// transport error (a plain fmt.Errorf is non-retryable: no waiting).
func stubFwmVpcOrderConfigModifyApiError(patches *gomonkey.Patches, fwmClient *fwmv20250611.Client) {
	patches.ApplyMethodFunc(fwmClient, "ModifyVpcAclRule", func(request *fwmv20250611.ModifyVpcAclRuleRequest) (*fwmv20250611.ModifyVpcAclRuleResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})
}

// fwmVpcOrderConfigTestContext wires the resource to a configured client.
type fwmVpcOrderConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newFwmVpcOrderConfigTestContext(t *testing.T) *fwmVpcOrderConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svfwm.NewFwmVpcAclRuleOrderConfigResource()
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

	return &fwmVpcOrderConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *fwmVpcOrderConfigTestContext) plan(t *testing.T, m svfwm.FwmVpcAclRuleOrderConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *fwmVpcOrderConfigTestContext) state(t *testing.T, m svfwm.FwmVpcAclRuleOrderConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// assertFwmVpcOrderConfigCapturedOrder checks the captured write requests
// cover the list (OrderIndex 1..3), each carrying the group id and the full
// rule body fetched from the describe API.
func assertFwmVpcOrderConfigCapturedOrder(t *testing.T, captured []*fwmv20250611.ModifyVpcAclRuleRequest) {
	t.Helper()

	if !assert.Len(t, captured, 3, "one ModifyVpcAclRule call per list entry") {
		return
	}

	for i, ruleId := range fwmVpcOrderConfigTestIds() {
		request := captured[i]
		if !assert.NotNil(t, request, "ModifyVpcAclRule request %d is nil", i) {
			continue
		}
		if !assert.NotNil(t, request.Rule, "request %d: Rule is nil", i) {
			continue
		}

		assert.Equal(t, fwmVpcOrderConfigTestGroupId, *request.GroupId, "request %d: the group id must match the configuration", i)
		assert.Equal(t, ruleId, *request.Rule.RuleId, "request %d: the rule id must match the list entry", i)
		assert.NotNil(t, request.Rule.OrderIndex, "request %d: OrderIndex is nil", i)
		if request.Rule.OrderIndex != nil {
			assert.Equal(t, int64(i+1), *request.Rule.OrderIndex, "request %d: the order index must follow the list position", i)
		}

		if i == 0 {
			// The write API requires the complete rule info: every field
			// copied from the describe answer must be carried over.
			assert.Equal(t, fwmVpcOrderConfigTestRule1+"-source", *request.Rule.SourceContent, "request 0: the rule body must be carried over")
			assert.Equal(t, "net", *request.Rule.SourceType)
			assert.Equal(t, fwmVpcOrderConfigTestRule1+"-dest", *request.Rule.DestContent)
			assert.Equal(t, "subnet", *request.Rule.DestType)
			assert.Equal(t, "53", *request.Rule.Port)
			assert.Equal(t, "UDP", *request.Rule.Protocol)
			assert.Equal(t, "log", *request.Rule.RuleAction)
			assert.Equal(t, "desc of "+fwmVpcOrderConfigTestRule1, *request.Rule.Description)
			assert.Equal(t, "edge-"+fwmVpcOrderConfigTestRule1, *request.Rule.EdgeId, "EdgeId must be carried over")
			assert.Equal(t, fwmVpcOrderConfigTestGroupId, *request.Rule.FwGroupId, "FwGroupId must be carried over")
			assert.Equal(t, "member-"+fwmVpcOrderConfigTestRule1, *request.Rule.BelongMemberId, "the BelongMember.MemberId must be carried over")
		} else {
			assert.NotNil(t, request.Rule.SourceContent, "request %d: the rule body must be carried over", i)
		}
	}
}

// TestFwmVpcOrderConfigCreateSuccess verifies Create resolves each rule id
// through DescribeVpcAclRules (RuleId exact filter), then calls
// ModifyVpcAclRule once per entry with the list position as the order index,
// and records the group_id value as the state id.
func TestFwmVpcOrderConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.VpcAclRuleResp{
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule3, 3, false),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule1, 1, true),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule2, 2, false),
	}, &seenQueries)

	var captured []*fwmv20250611.ModifyVpcAclRuleRequest
	stubFwmVpcOrderConfigModify(patches, fwmClient, &captured)

	model := fwmVpcOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "Create failed: %v", createResp.Diagnostics.Errors())

	assert.Equal(t, fwmVpcOrderConfigTestIds(), seenQueries,
		"the write path must exact-lookup each rule id")
	assertFwmVpcOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmVpcAclRuleOrderConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmVpcOrderConfigTestGroupId, got.Id.ValueString(), "id must be the group_id value")
	assert.Equal(t, model.RuleIdList, got.RuleIdList, "the list must be recorded verbatim")
}

// TestFwmVpcOrderConfigCreateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmVpcOrderConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.VpcAclRuleResp{
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule1, 1, false),
	}, nil)
	stubFwmVpcOrderConfigModifyApiError(patches, fwmClient)

	model := fwmVpcOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail on an API error")
}

// TestFwmVpcOrderConfigCreateDescribeApiError verifies a describe failure
// during the pre-write exact-lookup surfaces as an error diagnostic.
func TestFwmVpcOrderConfigCreateDescribeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmVpcOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when the rule lookup fails")
}

// TestFwmVpcOrderConfigCreateUnknownRule verifies a rule id the cloud does
// not know is an error instead of a blind modify call.
func TestFwmVpcOrderConfigCreateUnknownRule(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	// The describe answers empty: no rule can be resolved.
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, nil, nil)

	var captured []*fwmv20250611.ModifyVpcAclRuleRequest
	stubFwmVpcOrderConfigModify(patches, fwmClient, &captured)

	model := fwmVpcOrderConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	assert.True(t, createResp.Diagnostics.HasError(), "Create should fail when a rule does not exist in the cloud")
	assert.Empty(t, captured, "no modify call may be issued for an unknown rule")
}

// TestFwmVpcOrderConfigReadSuccess verifies Read queries the rules once,
// sorts them by Sequence and records the RuleId list back into rule_id_list.
func TestFwmVpcOrderConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)

	var seenQueries []string
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.VpcAclRuleResp{
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule3, 3, false),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule1, 1, false),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule2, 2, false),
		{RuleId: fwmVpcOrderConfigStr("vpc-rule-no-seq")},
	}, &seenQueries)

	model := fwmVpcOrderConfigTestModel()
	model.RuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())
	assert.Equal(t, []string{""}, seenQueries, "Read must query once without the RuleId filter")

	var got svfwm.FwmVpcAclRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, model.Id, got.Id, "Read must keep the id verbatim")

	elements := got.RuleIdList.Elements()
	assert.Len(t, elements, 3, "the entry without Sequence must be skipped")
	for i, want := range fwmVpcOrderConfigTestIds() {
		strValue, ok := elements[i].(types.String)
		if !ok {
			t.Fatalf("unexpected list element type %T", elements[i])
		}
		assert.Equal(t, want, strValue.ValueString(), "element %d must follow the Sequence order", i)
	}
}

// TestFwmVpcOrderConfigReadEmpty verifies Read keeps a null state list
// untouched when the cloud reports no rules (no spurious diff).
func TestFwmVpcOrderConfigReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, nil, nil)

	model := fwmVpcOrderConfigTestModel()
	model.RuleIdList = types.ListNull(types.StringType)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.False(t, readResp.Diagnostics.HasError(), "Read failed: %v", readResp.Diagnostics.Errors())

	var got svfwm.FwmVpcAclRuleOrderConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.True(t, got.RuleIdList.IsNull(), "a null list must stay null when the cloud group is empty")
}

// TestFwmVpcOrderConfigReadApiError verifies a describe failure surfaces as
// an error diagnostic.
func TestFwmVpcOrderConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribeApiError(patches, fwmClient)

	model := fwmVpcOrderConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	assert.True(t, readResp.Diagnostics.HasError(), "Read should fail on a transport error")
}

// TestFwmVpcOrderConfigUpdateSuccess verifies Update shares the write path,
// keeps the id of the existing state, and applies the new order.
func TestFwmVpcOrderConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.VpcAclRuleResp{
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule1, 1, true),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule2, 2, false),
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule3, 3, false),
	}, nil)

	var captured []*fwmv20250611.ModifyVpcAclRuleRequest
	stubFwmVpcOrderConfigModify(patches, fwmClient, &captured)

	planModel := fwmVpcOrderConfigTestModel()
	stateModel := fwmVpcOrderConfigTestModel()
	stateModel.Id = types.StringValue(fwmVpcOrderConfigTestGroupId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "Update failed: %v", updateResp.Diagnostics.Errors())

	assertFwmVpcOrderConfigCapturedOrder(t, captured)

	var got svfwm.FwmVpcAclRuleOrderConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assert.Equal(t, fwmVpcOrderConfigTestGroupId, got.Id.ValueString(), "the id must be carried over from the existing state")
	assert.Equal(t, planModel.RuleIdList, got.RuleIdList)
}

// TestFwmVpcOrderConfigUpdateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestFwmVpcOrderConfigUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigDescribe(patches, fwmClient, []*fwmv20250611.VpcAclRuleResp{
		fwmVpcOrderConfigTestRuleBody(fwmVpcOrderConfigTestRule1, 1, false),
	}, nil)
	stubFwmVpcOrderConfigModifyApiError(patches, fwmClient)

	planModel := fwmVpcOrderConfigTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, fwmVpcOrderConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, fwmVpcOrderConfigTestModel()),
		}, &updateResp)
	assert.True(t, updateResp.Diagnostics.HasError(), "Update should fail on an API error")
}

// TestFwmVpcOrderConfigDeleteIsNoop verifies Delete calls no API: the
// resource only applies an ordering to rules it does not own.
func TestFwmVpcOrderConfigDeleteIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newFwmVpcOrderConfigTestContext(t)
	fwmClient := patchFwmVpcOrderConfigSdkClient(patches, ctx.client)
	stubFwmVpcOrderConfigModifyApiError(patches, fwmClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, fwmVpcOrderConfigTestModel())}, &deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "Delete failed: %v", deleteResp.Diagnostics.Errors())
}

// TestFwmVpcOrderConfigImportSuccess verifies the import addresses the
// resource by its group_id: the given string is stored verbatim in the id
// attribute; the list stays null and is backfilled by the user
// configuration after the import.
func TestFwmVpcOrderConfigImportSuccess(t *testing.T) {
	ctx := newFwmVpcOrderConfigTestContext(t)

	res, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	// Pre-populate the state with the full schema shape: ImportStatePassthroughID
	// rewrites the `id` attribute in place, which requires a valid object value.
	baseModel := fwmVpcOrderConfigTestModel()
	baseModel.Id = types.StringNull()
	baseModel.RuleIdList = types.ListNull(types.StringType)
	importResp.State = ctx.state(t, baseModel)
	res.ImportState(context.Background(), resource.ImportStateRequest{ID: fwmVpcOrderConfigTestGroupId}, &importResp)
	if assert.False(t, importResp.Diagnostics.HasError(), "ImportState failed: %v", importResp.Diagnostics.Errors()) {
		var got svfwm.FwmVpcAclRuleOrderConfigResourceModel
		if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatalf("failed to read back state: %v", diags.Errors())
		}
		assert.Equal(t, fwmVpcOrderConfigTestGroupId, got.Id.ValueString(), "the import must store the group_id verbatim")
		assert.Equal(t, fwmVpcOrderConfigTestGroupId, got.GroupId.ValueString(), "the import must also fill the group_id attribute, otherwise the next apply forces a replacement")
		assert.True(t, got.RuleIdList.IsNull(), "the list is backfilled by the user configuration after the import")
	}
}
