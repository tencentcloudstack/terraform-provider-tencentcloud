package tco_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organization "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtco "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tco"
)

const (
	organizationEnablePolicyTypeTestOrganizationId int64 = 12345
	organizationEnablePolicyTypeTestPolicyType           = "SERVICE_CONTROL_POLICY"
	organizationEnablePolicyTypeTestId                   = "12345#SERVICE_CONTROL_POLICY"
)

func organizationEnablePolicyTypeTestStr(v string) *string { return &v }

func organizationEnablePolicyTypeTestUint64(v uint64) *uint64 { return &v }

// organizationEnablePolicyTypeTestModel builds the terraform model used for
// plan/state. The Computed-only cloud-reported fields start as explicit typed
// null values.
func organizationEnablePolicyTypeTestModel() svtco.OrganizationEnablePolicyTypeResourceModel {
	return svtco.OrganizationEnablePolicyTypeResourceModel{
		Id:             types.StringValue(organizationEnablePolicyTypeTestId),
		OrganizationId: types.Int64Value(organizationEnablePolicyTypeTestOrganizationId),
		PolicyType:     types.StringValue(organizationEnablePolicyTypeTestPolicyType),
		Status:         types.Int64Null(),
		Type:           types.StringNull(),
	}
}

// organizationEnablePolicyTypeTestCreatePlan is the plan of a real CREATE:
// every Computed attribute (`id`, `status`, `type`) is UNKNOWN there.
func organizationEnablePolicyTypeTestCreatePlan() svtco.OrganizationEnablePolicyTypeResourceModel {
	m := organizationEnablePolicyTypeTestModel()
	m.Id = types.StringUnknown()
	m.Status = types.Int64Unknown()
	m.Type = types.StringUnknown()

	return m
}

// organizationEnablePolicyTypeTestContext wires the resource to a configured
// client.
type organizationEnablePolicyTypeTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newOrganizationEnablePolicyTypeTestContext(t *testing.T) *organizationEnablePolicyTypeTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svtco.NewOrganizationEnablePolicyTypeResource()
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

	return &organizationEnablePolicyTypeTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *organizationEnablePolicyTypeTestContext) plan(t *testing.T, m svtco.OrganizationEnablePolicyTypeResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *organizationEnablePolicyTypeTestContext) state(t *testing.T, m svtco.OrganizationEnablePolicyTypeResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchOrganizationEnablePolicyTypeSdkClient stubs the organization client
// accessor and returns the mock SDK client.
func patchOrganizationEnablePolicyTypeSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *organization.Client {
	organizationClient := &organization.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationClient", organizationClient)

	return organizationClient
}

// stubOrganizationEnablePolicyTypeDescribe stubs DescribePolicyConfig with a
// per-call status sequence (the last value repeats): 0 = not enabled
// (fwHelper.ErrNotFound), 1 = enabled.
func stubOrganizationEnablePolicyTypeDescribe(patches *gomonkey.Patches, organizationClient *organization.Client, statuses ...uint64) {
	calls := 0
	patches.ApplyMethodFunc(organizationClient, "DescribePolicyConfig", func(request *organization.DescribePolicyConfigRequest) (*organization.DescribePolicyConfigResponse, error) {
		status := statuses[len(statuses)-1]
		if calls < len(statuses) {
			status = statuses[calls]
		}
		calls++

		return &organization.DescribePolicyConfigResponse{Response: &organization.DescribePolicyConfigResponseParams{
			Status:    organizationEnablePolicyTypeTestUint64(status),
			Type:      organizationEnablePolicyTypeTestStr(organizationEnablePolicyTypeTestPolicyType),
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})
}

// TestOrganizationEnablePolicyTypeCreateSuccess verifies Create takes the
// state id from the composite locator input, sends the EnablePolicyType
// request and records the planned values.
func TestOrganizationEnablePolicyTypeCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)

	// First describe (pre-check) reports not enabled, the read-back reports
	// enabled.
	stubOrganizationEnablePolicyTypeDescribe(patches, organizationClient, 0, 1)

	var captured *organization.EnablePolicyTypeRequest
	patches.ApplyMethodFunc(organizationClient, "EnablePolicyType", func(request *organization.EnablePolicyTypeRequest) (*organization.EnablePolicyTypeResponse, error) {
		captured = request

		return &organization.EnablePolicyTypeResponse{Response: &organization.EnablePolicyTypeResponseParams{
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})

	model := organizationEnablePolicyTypeTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Fatalf("Create should not warn for a fresh enablement, got: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("EnablePolicyType request is nil")
	}
	if captured.OrganizationId == nil || *captured.OrganizationId != uint64(organizationEnablePolicyTypeTestOrganizationId) {
		t.Errorf("request organization_id = %v, want %d", captured.OrganizationId, organizationEnablePolicyTypeTestOrganizationId)
	}
	if captured.PolicyType == nil || *captured.PolicyType != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("request policy_type = %v, want %q", captured.PolicyType, organizationEnablePolicyTypeTestPolicyType)
	}

	var got svtco.OrganizationEnablePolicyTypeResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationEnablePolicyTypeTestId {
		t.Errorf("id = %q, want the composite locator id %q", got.Id.ValueString(), organizationEnablePolicyTypeTestId)
	}
	if got.OrganizationId.ValueInt64() != organizationEnablePolicyTypeTestOrganizationId {
		t.Errorf("organization_id = %d, want %d", got.OrganizationId.ValueInt64(), organizationEnablePolicyTypeTestOrganizationId)
	}
	if got.PolicyType.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("policy_type = %q, want %q", got.PolicyType.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}
	if got.Status.ValueInt64() != 1 {
		t.Errorf("status = %d, want the cloud-reported value 1", got.Status.ValueInt64())
	}
	if got.Type.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("type = %q, want the cloud-reported value %q", got.Type.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}
}

// TestOrganizationEnablePolicyTypeCreateWarning verifies Create warns when
// the policy type is already enabled on the cloud before the write.
func TestOrganizationEnablePolicyTypeCreateWarning(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)
	stubOrganizationEnablePolicyTypeDescribe(patches, organizationClient, 1)

	patches.ApplyMethodFunc(organizationClient, "EnablePolicyType", func(request *organization.EnablePolicyTypeRequest) (*organization.EnablePolicyTypeResponse, error) {
		return &organization.EnablePolicyTypeResponse{Response: &organization.EnablePolicyTypeResponseParams{
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})

	model := organizationEnablePolicyTypeTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Fatal("Create should warn when the policy type is already enabled")
	}
}

// TestOrganizationEnablePolicyTypeCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestOrganizationEnablePolicyTypeCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)
	stubOrganizationEnablePolicyTypeDescribe(patches, organizationClient, 0)

	patches.ApplyMethodFunc(organizationClient, "EnablePolicyType", func(request *organization.EnablePolicyTypeRequest) (*organization.EnablePolicyTypeResponse, error) {
		return nil, fmt.Errorf("enable failed")
	})

	model := organizationEnablePolicyTypeTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestOrganizationEnablePolicyTypeReadSuccess verifies Read addresses the
// policy configuration by the composite id segments and keeps the locator
// values.
func TestOrganizationEnablePolicyTypeReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)

	var gotRequest *organization.DescribePolicyConfigRequest
	patches.ApplyMethodFunc(organizationClient, "DescribePolicyConfig", func(request *organization.DescribePolicyConfigRequest) (*organization.DescribePolicyConfigResponse, error) {
		gotRequest = request

		return &organization.DescribePolicyConfigResponse{Response: &organization.DescribePolicyConfigResponseParams{
			Status:    organizationEnablePolicyTypeTestUint64(1),
			Type:      organizationEnablePolicyTypeTestStr(organizationEnablePolicyTypeTestPolicyType),
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	stateModel := organizationEnablePolicyTypeTestModel()
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotRequest == nil {
		t.Fatal("DescribePolicyConfig request is nil")
	}
	if gotRequest.OrganizationId == nil || *gotRequest.OrganizationId != uint64(organizationEnablePolicyTypeTestOrganizationId) {
		t.Errorf("DescribePolicyConfig called with organization_id %v, want %d", gotRequest.OrganizationId, organizationEnablePolicyTypeTestOrganizationId)
	}
	if gotRequest.Type == nil || *gotRequest.Type != 0 {
		t.Errorf("DescribePolicyConfig called with type %v, want 0 (SERVICE_CONTROL_POLICY)", gotRequest.Type)
	}

	var got svtco.OrganizationEnablePolicyTypeResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.OrganizationId.ValueInt64() != organizationEnablePolicyTypeTestOrganizationId {
		t.Errorf("organization_id = %d, want %d", got.OrganizationId.ValueInt64(), organizationEnablePolicyTypeTestOrganizationId)
	}
	if got.PolicyType.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("policy_type = %q, want %q", got.PolicyType.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}
	if got.Status.ValueInt64() != 1 {
		t.Errorf("status = %d, want the cloud-reported value 1", got.Status.ValueInt64())
	}
	if got.Type.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("type = %q, want the cloud-reported value %q", got.Type.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}
}

// TestOrganizationEnablePolicyTypeReadTagPolicyType verifies the policy_type
// locator maps to the numeric Type code expected by DescribePolicyConfig.
func TestOrganizationEnablePolicyTypeReadTagPolicyType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)

	var gotRequest *organization.DescribePolicyConfigRequest
	patches.ApplyMethodFunc(organizationClient, "DescribePolicyConfig", func(request *organization.DescribePolicyConfigRequest) (*organization.DescribePolicyConfigResponse, error) {
		gotRequest = request

		return &organization.DescribePolicyConfigResponse{Response: &organization.DescribePolicyConfigResponseParams{
			Status:    organizationEnablePolicyTypeTestUint64(1),
			Type:      organizationEnablePolicyTypeTestStr("TAG_POLICY"),
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})

	stateModel := organizationEnablePolicyTypeTestModel()
	stateModel.PolicyType = types.StringValue("TAG_POLICY")
	stateModel.Id = types.StringValue("12345#TAG_POLICY")
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotRequest == nil || gotRequest.Type == nil || *gotRequest.Type != 1 {
		t.Errorf("DescribePolicyConfig called with type %v, want 1 (TAG_POLICY)", gotRequest)
	}
}

// TestOrganizationEnablePolicyTypeReadNotFound verifies that a not-enabled
// describe answer (Status != 1 -> fwHelper.ErrNotFound) drops the resource
// from state.
func TestOrganizationEnablePolicyTypeReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)
	stubOrganizationEnablePolicyTypeDescribe(patches, organizationClient, 0)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationEnablePolicyTypeTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the policy type is confirmed not enabled")
	}
}

// TestOrganizationEnablePolicyTypeReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestOrganizationEnablePolicyTypeReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "DescribePolicyConfig", func(request *organization.DescribePolicyConfigRequest) (*organization.DescribePolicyConfigResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationEnablePolicyTypeTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestOrganizationEnablePolicyTypeUpdateSuccess verifies Update shares the
// write path and keeps the id of the existing state.
func TestOrganizationEnablePolicyTypeUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	organizationClient := patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)
	stubOrganizationEnablePolicyTypeDescribe(patches, organizationClient, 1)

	var captured *organization.EnablePolicyTypeRequest
	patches.ApplyMethodFunc(organizationClient, "EnablePolicyType", func(request *organization.EnablePolicyTypeRequest) (*organization.EnablePolicyTypeResponse, error) {
		captured = request

		return &organization.EnablePolicyTypeResponse{Response: &organization.EnablePolicyTypeResponseParams{
			RequestId: organizationEnablePolicyTypeTestStr("fake-request-id"),
		}}, nil
	})

	updatePlan := organizationEnablePolicyTypeTestModel()
	updatePlan.Status = types.Int64Unknown()
	updatePlan.Type = types.StringUnknown()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, updatePlan),
			State: ctx.state(t, organizationEnablePolicyTypeTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("EnablePolicyType request is nil")
	}

	var got svtco.OrganizationEnablePolicyTypeResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationEnablePolicyTypeTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), organizationEnablePolicyTypeTestId)
	}
	if got.Status.ValueInt64() != 1 {
		t.Errorf("status = %d, want the cloud-reported value 1", got.Status.ValueInt64())
	}
	if got.Type.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("type = %q, want the cloud-reported value %q", got.Type.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}
}

// TestOrganizationEnablePolicyTypeDeleteIsNoop verifies Delete calls no API:
// the enablement lives and dies with its organization.
func TestOrganizationEnablePolicyTypeDeleteIsNoop(t *testing.T) {
	ctx := newOrganizationEnablePolicyTypeTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, organizationEnablePolicyTypeTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// TestOrganizationEnablePolicyTypeImportState verifies the custom composite
// id ImportState splits organization_id#policy_type into both attributes.
func TestOrganizationEnablePolicyTypeImportState(t *testing.T) {
	ctx := newOrganizationEnablePolicyTypeTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	empty := svtco.OrganizationEnablePolicyTypeResourceModel{
		Id:             types.StringNull(),
		OrganizationId: types.Int64Null(),
		PolicyType:     types.StringNull(),
		Status:         types.Int64Null(),
		Type:           types.StringNull(),
	}
	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, empty)
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: organizationEnablePolicyTypeTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svtco.OrganizationEnablePolicyTypeResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back import state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationEnablePolicyTypeTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), organizationEnablePolicyTypeTestId)
	}
	if got.OrganizationId.ValueInt64() != organizationEnablePolicyTypeTestOrganizationId {
		t.Errorf("organization_id = %d, want %d", got.OrganizationId.ValueInt64(), organizationEnablePolicyTypeTestOrganizationId)
	}
	if got.PolicyType.ValueString() != organizationEnablePolicyTypeTestPolicyType {
		t.Errorf("policy_type = %q, want %q", got.PolicyType.ValueString(), organizationEnablePolicyTypeTestPolicyType)
	}

	var badResp resource.ImportStateResponse
	badResp.State = ctx.state(t, empty)
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "only-one-segment"}, &badResp)
	if !badResp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an invalid composite id")
	}
}

// TestOrganizationEnablePolicyTypeUnknownPolicyType verifies an unsupported
// policy_type is rejected instead of being silently mapped to the service
// control policy code.
func TestOrganizationEnablePolicyTypeUnknownPolicyType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationEnablePolicyTypeTestContext(t)
	_ = patchOrganizationEnablePolicyTypeSdkClient(patches, ctx.client)

	model := organizationEnablePolicyTypeTestCreatePlan()
	model.PolicyType = types.StringValue("UNKNOWN_POLICY")
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationEnablePolicyTypeTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should reject an unsupported policy_type")
	}

	readModel := organizationEnablePolicyTypeTestModel()
	readModel.Id = types.StringValue("12345#UNKNOWN_POLICY")
	readModel.PolicyType = types.StringValue("UNKNOWN_POLICY")
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, readModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, readModel)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should reject an unsupported policy_type")
	}
}
