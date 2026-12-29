package organization_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svorganization "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/organization"
)

const (
	organizationPolicyTestId          = "1001#SERVICE_CONTROL_POLICY"
	organizationPolicyTestNumericId   = uint64(1001)
	organizationPolicyTestName        = "tf-example-policy"
	organizationPolicyTestRenamedName = "tf-example-policy-renamed"
	organizationPolicyTestContent     = `{"version":"2.0","statement":[]}`
	organizationPolicyTestNewContent  = `{"version":"2.0","statement":[{"effect":"allow"}]}`
	organizationPolicyTestType        = "SERVICE_CONTROL_POLICY"
	organizationPolicyTestDescription = "created by terraform"
	organizationPolicyTestAddTime     = "2024-01-01 00:00:00"
	organizationPolicyTestUpdateTime  = "2024-01-02 00:00:00"
)

func organizationPolicyStr(v string) *string { return &v }

func organizationPolicyUint64(v uint64) *uint64 { return &v }

// organizationPolicyTestItem builds the DescribePolicy response object.
func organizationPolicyTestItem() *organizationv20210331.DescribePolicyResponseParams {
	return &organizationv20210331.DescribePolicyResponseParams{
		PolicyId:       organizationPolicyUint64(organizationPolicyTestNumericId),
		PolicyName:     organizationPolicyStr(organizationPolicyTestName),
		Type:           organizationPolicyUint64(1),
		Description:    organizationPolicyStr(organizationPolicyTestDescription),
		PolicyDocument: organizationPolicyStr(organizationPolicyTestContent),
		UpdateTime:     organizationPolicyStr(organizationPolicyTestUpdateTime),
		AddTime:        organizationPolicyStr(organizationPolicyTestAddTime),
		RequestId:      organizationPolicyStr("fake-request-id"),
	}
}

// organizationPolicyTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit typed value or null.
func organizationPolicyTestModel() svorganization.OrganizationPolicyResourceModel {
	return svorganization.OrganizationPolicyResourceModel{
		Id:          types.StringValue(organizationPolicyTestId),
		Name:        types.StringValue(organizationPolicyTestName),
		Content:     types.StringValue(organizationPolicyTestContent),
		Type:        types.StringValue(organizationPolicyTestType),
		Description: types.StringValue(organizationPolicyTestDescription),
	}
}

// organizationPolicyTestCreateModel mirrors the plan on create: the computed
// id is unknown and the omitted Optional+Computed description is unknown.
func organizationPolicyTestCreateModel() svorganization.OrganizationPolicyResourceModel {
	m := organizationPolicyTestModel()
	m.Id = types.StringUnknown()
	m.Description = types.StringUnknown()

	return m
}

// assertOrganizationPolicyModel asserts the identity and the read-back fields.
func assertOrganizationPolicyModel(t *testing.T, m svorganization.OrganizationPolicyResourceModel) {
	t.Helper()

	if m.Id.ValueString() != organizationPolicyTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), organizationPolicyTestId)
	}
	if m.Name.ValueString() != organizationPolicyTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), organizationPolicyTestName)
	}
	if m.Content.ValueString() != organizationPolicyTestContent {
		t.Errorf("content = %q, want %q", m.Content.ValueString(), organizationPolicyTestContent)
	}
	if m.Type.ValueString() != organizationPolicyTestType {
		t.Errorf("type = %q, want %q", m.Type.ValueString(), organizationPolicyTestType)
	}
	if m.Description.ValueString() != organizationPolicyTestDescription {
		t.Errorf("description = %q, want %q", m.Description.ValueString(), organizationPolicyTestDescription)
	}
}

// organizationPolicyTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type organizationPolicyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newOrganizationPolicyTestContext(t *testing.T) *organizationPolicyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svorganization.NewOrganizationPolicyResource()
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

	return &organizationPolicyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *organizationPolicyTestContext) plan(t *testing.T, m svorganization.OrganizationPolicyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *organizationPolicyTestContext) state(t *testing.T, m svorganization.OrganizationPolicyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchOrganizationPolicySdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchOrganizationPolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *organizationv20210331.Client {
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)

	return organizationClient
}

// TestOrganizationPolicyCreateSuccess verifies that Create sends all request
// fields, tracks the returned policy id and resolves the unknown description
// from the read-back.
func TestOrganizationPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.CreatePolicyRequest
	patches.ApplyMethodFunc(organizationClient, "CreatePolicy", func(req *organizationv20210331.CreatePolicyRequest) (*organizationv20210331.CreatePolicyResponse, error) {
		captured = req

		return &organizationv20210331.CreatePolicyResponse{Response: &organizationv20210331.CreatePolicyResponseParams{
			PolicyId:  organizationPolicyUint64(organizationPolicyTestNumericId),
			RequestId: organizationPolicyStr("fake-request-id"),
		}}, nil
	})

	var describedPolicyId uint64
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		if req.PolicyId != nil {
			describedPolicyId = *req.PolicyId
		}

		return &organizationv20210331.DescribePolicyResponse{Response: organizationPolicyTestItem()}, nil
	})

	model := organizationPolicyTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreatePolicy request is nil")
	}
	if captured.Name == nil || *captured.Name != organizationPolicyTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, organizationPolicyTestName)
	}
	if captured.Content == nil || *captured.Content != organizationPolicyTestContent {
		t.Errorf("create request content = %v, want %q", captured.Content, organizationPolicyTestContent)
	}
	if captured.Type == nil || *captured.Type != organizationPolicyTestType {
		t.Errorf("create request type = %v, want %q", captured.Type, organizationPolicyTestType)
	}
	if describedPolicyId != organizationPolicyTestNumericId {
		t.Errorf("DescribePolicy called with policy id %d, want %d", describedPolicyId, organizationPolicyTestNumericId)
	}

	var got svorganization.OrganizationPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertOrganizationPolicyModel(t, got)
}

// TestOrganizationPolicyCreateEmptyId verifies that Create fails loudly when
// the API returns no policy id.
func TestOrganizationPolicyCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "CreatePolicy", func(req *organizationv20210331.CreatePolicyRequest) (*organizationv20210331.CreatePolicyResponse, error) {
		return &organizationv20210331.CreatePolicyResponse{Response: &organizationv20210331.CreatePolicyResponseParams{
			RequestId: organizationPolicyStr("fake-request-id"),
		}}, nil
	})

	model := organizationPolicyTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty policy id")
	}
}

// TestOrganizationPolicyCreateApiError verifies API failures surface as errors.
func TestOrganizationPolicyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "CreatePolicy", func(req *organizationv20210331.CreatePolicyRequest) (*organizationv20210331.CreatePolicyResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := organizationPolicyTestCreateModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestOrganizationPolicyReadSuccess verifies Read refreshes all configurable
// fields from the DescribePolicy answer.
func TestOrganizationPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)

	var describedPolicyId uint64
	var describedPolicyType string
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		if req.PolicyId != nil {
			describedPolicyId = *req.PolicyId
		}
		if req.PolicyType != nil {
			describedPolicyType = *req.PolicyType
		}

		return &organizationv20210331.DescribePolicyResponse{Response: organizationPolicyTestItem()}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if describedPolicyId != organizationPolicyTestNumericId {
		t.Errorf("DescribePolicy called with policy id %d, want %d", describedPolicyId, organizationPolicyTestNumericId)
	}
	if describedPolicyType != organizationPolicyTestType {
		t.Errorf("DescribePolicy called with policy type %q, want %q", describedPolicyType, organizationPolicyTestType)
	}

	var got svorganization.OrganizationPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertOrganizationPolicyModel(t, got)
}

// TestOrganizationPolicyReadDetectsDrift verifies Read records the cloud truth
// when the policy changed outside Terraform.
func TestOrganizationPolicyReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		drifted := organizationPolicyTestItem()
		drifted.PolicyName = organizationPolicyStr(organizationPolicyTestRenamedName)
		drifted.PolicyDocument = organizationPolicyStr(organizationPolicyTestNewContent)

		return &organizationv20210331.DescribePolicyResponse{Response: drifted}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svorganization.OrganizationPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != organizationPolicyTestRenamedName {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), organizationPolicyTestRenamedName)
	}
	if got.Content.ValueString() != organizationPolicyTestNewContent {
		t.Errorf("content = %q, want the cloud value %q", got.Content.ValueString(), organizationPolicyTestNewContent)
	}
}

// TestOrganizationPolicyReadNotFound verifies that a DescribePolicy answer
// without a policy object drops the resource from state.
func TestOrganizationPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		return &organizationv20210331.DescribePolicyResponse{Response: &organizationv20210331.DescribePolicyResponseParams{
			RequestId: organizationPolicyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the policy is confirmed gone")
	}
}

// TestOrganizationPolicyReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestOrganizationPolicyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationPolicyTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestOrganizationPolicyUpdateSuccess verifies Update sends the PLANNED values
// to the update request and keeps the known planned values verbatim.
func TestOrganizationPolicyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.UpdatePolicyRequest
	patches.ApplyMethodFunc(organizationClient, "UpdatePolicy", func(req *organizationv20210331.UpdatePolicyRequest) (*organizationv20210331.UpdatePolicyResponse, error) {
		captured = req

		return &organizationv20210331.UpdatePolicyResponse{Response: &organizationv20210331.UpdatePolicyResponseParams{
			RequestId: organizationPolicyStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(organizationClient, "DescribePolicy", func(req *organizationv20210331.DescribePolicyRequest) (*organizationv20210331.DescribePolicyResponse, error) {
		normalized := organizationPolicyTestItem()
		normalized.PolicyName = organizationPolicyStr(organizationPolicyTestRenamedName)
		normalized.Description = organizationPolicyStr("cloud-normalized-description")
		normalized.PolicyDocument = organizationPolicyStr(organizationPolicyTestNewContent)

		return &organizationv20210331.DescribePolicyResponse{Response: normalized}, nil
	})

	plannedModel := organizationPolicyTestModel()
	plannedModel.Name = types.StringValue(organizationPolicyTestRenamedName)
	plannedModel.Content = types.StringValue(organizationPolicyTestNewContent)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, organizationPolicyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, organizationPolicyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdatePolicy request is nil")
	}
	if captured.PolicyId == nil || *captured.PolicyId != int64(organizationPolicyTestNumericId) {
		t.Errorf("update request policy id = %v, want %d", captured.PolicyId, organizationPolicyTestNumericId)
	}
	if captured.Name == nil || *captured.Name != organizationPolicyTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, organizationPolicyTestRenamedName)
	}
	if captured.Content == nil || *captured.Content != organizationPolicyTestNewContent {
		t.Errorf("update request content = %v, want the planned %q", captured.Content, organizationPolicyTestNewContent)
	}
	if captured.Type == nil || *captured.Type != organizationPolicyTestType {
		t.Errorf("update request type = %v, want the planned %q", captured.Type, organizationPolicyTestType)
	}
	if captured.Description == nil || *captured.Description != organizationPolicyTestDescription {
		t.Errorf("update request description = %v, want the planned %q", captured.Description, organizationPolicyTestDescription)
	}

	var got svorganization.OrganizationPolicyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationPolicyTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), organizationPolicyTestId)
	}
	if got.Name.ValueString() != organizationPolicyTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), organizationPolicyTestRenamedName)
	}
	if got.Content.ValueString() != organizationPolicyTestNewContent {
		t.Errorf("content = %q, want the planned value %q (never the diverging cloud value)", got.Content.ValueString(), organizationPolicyTestNewContent)
	}
	if got.Description.ValueString() != organizationPolicyTestDescription {
		t.Errorf("description = %q, want the planned value %q (never the diverging cloud value)", got.Description.ValueString(), organizationPolicyTestDescription)
	}
}

// TestOrganizationPolicyDeleteSuccess verifies Delete sends the delete request
// with the tracked id and policy type.
func TestOrganizationPolicyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationPolicyTestContext(t)
	organizationClient := patchOrganizationPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.DeletePolicyRequest
	patches.ApplyMethodFunc(organizationClient, "DeletePolicy", func(req *organizationv20210331.DeletePolicyRequest) (*organizationv20210331.DeletePolicyResponse, error) {
		captured = req

		return &organizationv20210331.DeletePolicyResponse{Response: &organizationv20210331.DeletePolicyResponseParams{
			RequestId: organizationPolicyStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, organizationPolicyTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeletePolicy request is nil")
	}
	if captured.PolicyId == nil || *captured.PolicyId != organizationPolicyTestNumericId {
		t.Errorf("delete request policy id = %v, want %d", captured.PolicyId, organizationPolicyTestNumericId)
	}
	if captured.Type == nil || *captured.Type != organizationPolicyTestType {
		t.Errorf("delete request type = %v, want %q", captured.Type, organizationPolicyTestType)
	}
}

// TestOrganizationPolicyImportState verifies the composite id
// `policy_id#type` is split into the id and type attributes.
func TestOrganizationPolicyImportState(t *testing.T) {
	ctx := newOrganizationPolicyTestContext(t)
	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	importResp := resource.ImportStateResponse{State: ctx.state(t, organizationPolicyTestModel())}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: organizationPolicyTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svorganization.OrganizationPolicyResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationPolicyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), organizationPolicyTestId)
	}
	if got.Type.ValueString() != organizationPolicyTestType {
		t.Errorf("type = %q, want %q", got.Type.ValueString(), organizationPolicyTestType)
	}

	invalidResp := resource.ImportStateResponse{State: ctx.state(t, organizationPolicyTestModel())}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "1001"}, &invalidResp)
	if !invalidResp.Diagnostics.HasError() {
		t.Fatal("ImportState should fail on an id without the `policy_id#type` shape")
	}
}
