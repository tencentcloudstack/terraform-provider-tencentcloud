package csip_test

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

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipClsDeliveryConfigTestMemberId   = "mem-cls-0001"
	csipClsDeliveryConfigTestAppId      = int64(1250000001)
	csipClsDeliveryConfigTestImportedId = "imported-id"
)

func csipClsDeliveryConfigStr(v string) *string { return &v }

// csipClsDeliveryConfigTestCategories builds the delivery_categories list the
// resource model carries in plan/state.
func csipClsDeliveryConfigTestCategories() types.List {
	ruleGroup := types.ObjectValueMust(svcsip.CsipLogAnalysisClsDeliveryConfigRuleGroupAttrTypes(), map[string]attr.Value{
		"log_sub_category":    types.ListValueMust(types.StringType, []attr.Value{types.StringValue("process_launch")}),
		"is_all_sub_category": types.Int64Value(1),
		"region":              types.StringValue("ap-guangzhou"),
		"logset_id":           types.StringValue("logset-12345"),
		"logset_name":         types.StringValue("tf-example-logset"),
		"topic_id":            types.StringValue("topic-12345"),
		"topic_name":          types.StringValue("tf-example-topic"),
		"instance_id":         types.StringNull(),
		"delivery_status":     types.Int64Null(),
		"error_info":          types.StringNull(),
		"update_time":         types.StringNull(),
	})

	category := types.ObjectValueMust(svcsip.CsipLogAnalysisClsDeliveryConfigDeliveryCategoryAttrTypes(), map[string]attr.Value{
		"product":         types.StringValue("cwp"),
		"log_category":    types.StringValue("process_log"),
		"switch":          types.Int64Value(1),
		"delivery_status": types.Int64Null(),
		"rule_groups":     types.ListValueMust(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisClsDeliveryConfigRuleGroupAttrTypes()}, []attr.Value{ruleGroup}),
	})

	return types.ListValueMust(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisClsDeliveryConfigDeliveryCategoryAttrTypes()}, []attr.Value{category})
}

// csipClsDeliveryConfigTestModel builds the terraform model used for
// plan/state: every unset attribute carries an EXPLICIT TYPED null value.
func csipClsDeliveryConfigTestModel() svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel {
	return svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel{
		Id:                 types.StringValue(csipClsDeliveryConfigTestImportedId),
		MemberId:           types.ListValueMust(types.StringType, []attr.Value{types.StringValue(csipClsDeliveryConfigTestMemberId)}),
		SourceAppIds:       types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(csipClsDeliveryConfigTestAppId)}),
		DeliveryCategories: csipClsDeliveryConfigTestCategories(),
	}
}

// csipClsDeliveryConfigTestCreatePlan is the plan of a real CREATE: the
// provider-minted `id` is UNKNOWN there (Create mints it with
// fwHelper.BuildToken()).
func csipClsDeliveryConfigTestCreatePlan() svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel {
	m := csipClsDeliveryConfigTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCsipClsDeliveryConfigSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipClsDeliveryConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipClsDeliveryConfigDescribe stubs the describe API.
func stubCsipClsDeliveryConfigDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCLSDelivery", func(request *csipv20221121.DescribeLogAnalysisCLSDeliveryRequest) (*csipv20221121.DescribeLogAnalysisCLSDeliveryResponse, error) {
		return &csipv20221121.DescribeLogAnalysisCLSDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisCLSDeliveryResponseParams{
			RequestId: csipClsDeliveryConfigStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipClsDeliveryConfigWrites stubs both write APIs and captures their
// requests.
func stubCsipClsDeliveryConfigWrites(patches *gomonkey.Patches, csipClient *csipv20221121.Client, capturedConfig **csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest, capturedDetail **csipv20221121.ModifyLogAnalysisCLSDeliveryDetailRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisCLSDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisCLSDeliveryConfigResponse, error) {
		*capturedConfig = request

		return &csipv20221121.ModifyLogAnalysisCLSDeliveryConfigResponse{Response: &csipv20221121.ModifyLogAnalysisCLSDeliveryConfigResponseParams{
			RequestId: csipClsDeliveryConfigStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisCLSDeliveryDetail", func(request *csipv20221121.ModifyLogAnalysisCLSDeliveryDetailRequest) (*csipv20221121.ModifyLogAnalysisCLSDeliveryDetailResponse, error) {
		*capturedDetail = request

		return &csipv20221121.ModifyLogAnalysisCLSDeliveryDetailResponse{Response: &csipv20221121.ModifyLogAnalysisCLSDeliveryDetailResponseParams{
			RequestId: csipClsDeliveryConfigStr("fake-request-id"),
		}}, nil
	})
}

// csipClsDeliveryConfigTestContext wires the resource to a configured client.
type csipClsDeliveryConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipClsDeliveryConfigTestContext(t *testing.T) *csipClsDeliveryConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisClsDeliveryConfigResource()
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

	return &csipClsDeliveryConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipClsDeliveryConfigTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipClsDeliveryConfigTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipClsDeliveryConfigSchemaHasNoLocator verifies a form-B configuration
// exposes no locator attribute (its APIs take none).
func TestCsipClsDeliveryConfigSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipClsDeliveryConfigTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
}

// TestCsipClsDeliveryConfigCreateSuccess verifies Create mints the state id
// with fwHelper.BuildToken(), sends every configured field through both write
// APIs and keeps the known planned values verbatim.
func TestCsipClsDeliveryConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)

	var capturedConfig *csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest
	var capturedDetail *csipv20221121.ModifyLogAnalysisCLSDeliveryDetailRequest
	stubCsipClsDeliveryConfigWrites(patches, csipClient, &capturedConfig, &capturedDetail)
	stubCsipClsDeliveryConfigDescribe(patches, csipClient)

	model := csipClsDeliveryConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if capturedConfig == nil {
		t.Fatal("ModifyLogAnalysisCLSDeliveryConfig request is nil")
	}
	if len(capturedConfig.MemberId) != 1 || *capturedConfig.MemberId[0] != csipClsDeliveryConfigTestMemberId {
		t.Errorf("config request member_id = %v, want %q", capturedConfig.MemberId, csipClsDeliveryConfigTestMemberId)
	}
	if len(capturedConfig.SourceAppIds) != 1 || *capturedConfig.SourceAppIds[0] != csipClsDeliveryConfigTestAppId {
		t.Errorf("config request source_app_ids = %v, want %d", capturedConfig.SourceAppIds, csipClsDeliveryConfigTestAppId)
	}

	if capturedDetail == nil {
		t.Fatal("ModifyLogAnalysisCLSDeliveryDetail request is nil")
	}
	if len(capturedDetail.DeliveryCategories) != 1 {
		t.Fatalf("detail request delivery_categories = %d, want 1", len(capturedDetail.DeliveryCategories))
	}
	category := capturedDetail.DeliveryCategories[0]
	if category == nil || category.Product == nil || *category.Product != "cwp" {
		t.Errorf("detail request product = %+v, want cwp", category)
	}
	if category.LogCategory == nil || *category.LogCategory != "process_log" {
		t.Errorf("detail request log_category = %+v, want process_log", category)
	}
	if category.Switch == nil || *category.Switch != 1 {
		t.Errorf("detail request switch = %+v, want 1", category.Switch)
	}
	if len(category.RuleGroups) != 1 || category.RuleGroups[0] == nil {
		t.Fatalf("detail request rule_groups = %d, want 1", len(category.RuleGroups))
	}
	group := category.RuleGroups[0]
	if group.Region == nil || *group.Region != "ap-guangzhou" {
		t.Errorf("detail request rule group region = %+v, want ap-guangzhou", group.Region)
	}
	if len(group.LogSubCategory) != 1 || *group.LogSubCategory[0] != "process_launch" {
		t.Errorf("detail request rule group log_sub_category = %v, want process_launch", group.LogSubCategory)
	}

	var got svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// The id is an opaque provider-minted token (fwHelper.BuildToken encodes
	// 16 random bytes as base64 -> 24 characters): assert its shape, never its
	// value.
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipClsDeliveryConfigTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if got.SourceAppIds.IsNull() || len(got.SourceAppIds.Elements()) != 1 {
		t.Errorf("source_app_ids = %v, want the planned single element kept", got.SourceAppIds)
	}
}

// TestCsipClsDeliveryConfigCreateApiError verifies a write failure surfaces as
// an error diagnostic.
func TestCsipClsDeliveryConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipClsDeliveryConfigDescribe(patches, csipClient)
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisCLSDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisCLSDeliveryConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipClsDeliveryConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipClsDeliveryConfigReadSuccess verifies Read keeps the state id and
// the configured member filter (the describe request carries it) and does not
// error when the cloud answers without configuration fields.
func TestCsipClsDeliveryConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)

	var capturedDescribe *csipv20221121.DescribeLogAnalysisCLSDeliveryRequest
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCLSDelivery", func(request *csipv20221121.DescribeLogAnalysisCLSDeliveryRequest) (*csipv20221121.DescribeLogAnalysisCLSDeliveryResponse, error) {
		capturedDescribe = request

		return &csipv20221121.DescribeLogAnalysisCLSDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisCLSDeliveryResponseParams{
			RequestId: csipClsDeliveryConfigStr("fake-request-id"),
		}}, nil
	})

	model := csipClsDeliveryConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if capturedDescribe == nil {
		t.Fatal("DescribeLogAnalysisCLSDelivery request is nil")
	}
	if len(capturedDescribe.MemberId) != 1 || *capturedDescribe.MemberId[0] != csipClsDeliveryConfigTestMemberId {
		t.Errorf("describe request member_id = %v, want %q", capturedDescribe.MemberId, csipClsDeliveryConfigTestMemberId)
	}

	var got svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipClsDeliveryConfigTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipClsDeliveryConfigTestImportedId)
	}
	if got.MemberId.IsNull() || len(got.MemberId.Elements()) != 1 {
		t.Errorf("member_id = %v, want the prior state value kept", got.MemberId)
	}
}

// TestCsipClsDeliveryConfigReadApiError verifies a describe failure surfaces
// as an error diagnostic and keeps the state.
func TestCsipClsDeliveryConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisCLSDelivery", func(request *csipv20221121.DescribeLogAnalysisCLSDeliveryRequest) (*csipv20221121.DescribeLogAnalysisCLSDeliveryResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipClsDeliveryConfigTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipClsDeliveryConfigTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TODO(human): add a case for Read not-found (RemoveResource): the vendored
// DescribeLogAnalysisCLSDeliveryResponseParams carries only RequestId, so the
// service layer has no signal to turn into fwHelper.ErrNotFound yet.

// TestCsipClsDeliveryConfigUpdateSuccess verifies Update shares the write path
// and keeps the (imported) id of the existing state — never mints a new one.
func TestCsipClsDeliveryConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)

	var capturedConfig *csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest
	var capturedDetail *csipv20221121.ModifyLogAnalysisCLSDeliveryDetailRequest
	stubCsipClsDeliveryConfigWrites(patches, csipClient, &capturedConfig, &capturedDetail)
	stubCsipClsDeliveryConfigDescribe(patches, csipClient)

	planned := csipClsDeliveryConfigTestModel()
	planned.SourceAppIds = types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1250000002)})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipClsDeliveryConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipClsDeliveryConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedConfig == nil {
		t.Fatal("ModifyLogAnalysisCLSDeliveryConfig request is nil")
	}
	if len(capturedConfig.SourceAppIds) != 1 || *capturedConfig.SourceAppIds[0] != 1250000002 {
		t.Errorf("config request source_app_ids = %v, want 1250000002", capturedConfig.SourceAppIds)
	}
	if capturedDetail == nil {
		t.Fatal("ModifyLogAnalysisCLSDeliveryDetail request is nil")
	}

	var got svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipClsDeliveryConfigTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipClsDeliveryConfigTestImportedId)
	}
}

// TestCsipClsDeliveryConfigUpdateKeepsPlannedValues verifies the apply path
// keeps every KNOWN planned value verbatim (plan-equality invariant).
func TestCsipClsDeliveryConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipClsDeliveryConfigTestContext(t)
	csipClient := patchCsipClsDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipClsDeliveryConfigDescribe(patches, csipClient)

	var capturedConfig *csipv20221121.ModifyLogAnalysisCLSDeliveryConfigRequest
	var capturedDetail *csipv20221121.ModifyLogAnalysisCLSDeliveryDetailRequest
	stubCsipClsDeliveryConfigWrites(patches, csipClient, &capturedConfig, &capturedDetail)

	planned := csipClsDeliveryConfigTestModel()
	planned.SourceAppIds = types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1250000003)})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipClsDeliveryConfigTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, csipClsDeliveryConfigTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	elements := got.SourceAppIds.Elements()
	if len(elements) != 1 || elements[0].(types.Int64).ValueInt64() != 1250000003 {
		t.Errorf("source_app_ids = %v, want the planned value 1250000003 kept", got.SourceAppIds)
	}
}

// TestCsipClsDeliveryConfigDeleteIsNoop verifies Delete calls no API: the
// account-level configuration is not reset by destroying the resource.
func TestCsipClsDeliveryConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipClsDeliveryConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipClsDeliveryConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipClsDeliveryConfig drives ImportState with the given id and returns
// whether it failed plus the id written into state ("" when it failed).
func importCsipClsDeliveryConfig(t *testing.T, ctx *csipClsDeliveryConfigTestContext, id string) (bool, string) {
	t.Helper()

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)
	if resp.Diagnostics.HasError() {
		return true, ""
	}

	var got svcsip.CsipLogAnalysisClsDeliveryConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipClsDeliveryConfigImportAcceptsAnyNonEmptyId verifies the id of a
// form-B configuration carries no cloud meaning: any non-empty string is taken
// as-is.
func TestCsipClsDeliveryConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipClsDeliveryConfigTestContext(t)

	for _, id := range []string{csipClsDeliveryConfigTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipClsDeliveryConfig(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipClsDeliveryConfigImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipClsDeliveryConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipClsDeliveryConfigTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipClsDeliveryConfig(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
