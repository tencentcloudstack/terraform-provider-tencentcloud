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
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svorganization "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/organization"
)

const (
	organizationAttachPolicyTestTargetId   = int64(1234567890)
	organizationAttachPolicyTestTargetType = "MEMBER"
	organizationAttachPolicyTestPolicyId   = int64(9876543210)
	organizationAttachPolicyTestType       = "SERVICE_CONTROL_POLICY"
	organizationAttachPolicyTestId         = "1234567890#MEMBER#9876543210"
)

func organizationAttachPolicyStr(v string) *string { return &v }

func organizationAttachPolicyUint64(v uint64) *uint64 { return &v }

// organizationAttachPolicyTestList builds the ListPoliciesForTarget answer
// carrying the binding under test.
func organizationAttachPolicyTestList() []*organizationv20210331.ListPoliciesForTarget {
	return []*organizationv20210331.ListPoliciesForTarget{
		{
			StrategyId: organizationAttachPolicyUint64(uint64(organizationAttachPolicyTestPolicyId)),
			Uin:        organizationAttachPolicyUint64(uint64(organizationAttachPolicyTestTargetId)),
			Type:       organizationAttachPolicyUint64(2),
		},
	}
}

func organizationAttachPolicyTestModel() svorganization.OrganizationAttachPolicyResourceModel {
	return svorganization.OrganizationAttachPolicyResourceModel{
		Id:         types.StringValue(organizationAttachPolicyTestId),
		TargetId:   types.Int64Value(organizationAttachPolicyTestTargetId),
		TargetType: types.StringValue(organizationAttachPolicyTestTargetType),
		PolicyId:   types.Int64Value(organizationAttachPolicyTestPolicyId),
		Type:       types.StringValue(organizationAttachPolicyTestType),
	}
}

// patchOrganizationAttachPolicySdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchOrganizationAttachPolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *organizationv20210331.Client {
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)

	return organizationClient
}

// stubOrganizationAttachPolicyList stubs ListPoliciesForTarget with the given
// policy list.
func stubOrganizationAttachPolicyList(patches *gomonkey.Patches, organizationClient *organizationv20210331.Client, list []*organizationv20210331.ListPoliciesForTarget) {
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
			TotalNum:  organizationAttachPolicyUint64(uint64(len(list))),
			List:      list,
			RequestId: organizationAttachPolicyStr("fake-request-id"),
		}}, nil
	})
}

// organizationAttachPolicyTestContext wires the resource to a configured
// client.
type organizationAttachPolicyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newOrganizationAttachPolicyTestContext(t *testing.T) *organizationAttachPolicyTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svorganization.NewOrganizationAttachPolicyResource()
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

	return &organizationAttachPolicyTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *organizationAttachPolicyTestContext) plan(t *testing.T, m svorganization.OrganizationAttachPolicyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *organizationAttachPolicyTestContext) state(t *testing.T, m svorganization.OrganizationAttachPolicyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestOrganizationAttachPolicyCreateSuccess verifies Create sends the bind
// request, composes the parent-first composite id and records the binding read
// back from ListPoliciesForTarget.
func TestOrganizationAttachPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.AttachPolicyRequest
	patches.ApplyMethodFunc(organizationClient, "AttachPolicy", func(request *organizationv20210331.AttachPolicyRequest) (*organizationv20210331.AttachPolicyResponse, error) {
		captured = request

		return &organizationv20210331.AttachPolicyResponse{Response: &organizationv20210331.AttachPolicyResponseParams{
			RequestId: organizationAttachPolicyStr("fake-request-id"),
		}}, nil
	})
	stubOrganizationAttachPolicyList(patches, organizationClient, organizationAttachPolicyTestList())

	model := organizationAttachPolicyTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AttachPolicy request is nil")
	}
	if captured.TargetId == nil || *captured.TargetId != uint64(organizationAttachPolicyTestTargetId) {
		t.Errorf("bind request target_id = %v, want %d", captured.TargetId, organizationAttachPolicyTestTargetId)
	}
	if captured.TargetType == nil || *captured.TargetType != organizationAttachPolicyTestTargetType {
		t.Errorf("bind request target_type = %v, want %q", captured.TargetType, organizationAttachPolicyTestTargetType)
	}
	if captured.PolicyId == nil || *captured.PolicyId != uint64(organizationAttachPolicyTestPolicyId) {
		t.Errorf("bind request policy_id = %v, want %d", captured.PolicyId, organizationAttachPolicyTestPolicyId)
	}
	if captured.Type == nil || *captured.Type != organizationAttachPolicyTestType {
		t.Errorf("bind request type = %v, want %q", captured.Type, organizationAttachPolicyTestType)
	}

	var got svorganization.OrganizationAttachPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationAttachPolicyTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), organizationAttachPolicyTestId)
	}
	if got.TargetId.ValueInt64() != organizationAttachPolicyTestTargetId || got.Type.ValueString() != organizationAttachPolicyTestType {
		t.Errorf("state = %v, want the planned values", got)
	}
}

// TestOrganizationAttachPolicyCreateApiError verifies a bind failure surfaces
// as an error diagnostic.
func TestOrganizationAttachPolicyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "AttachPolicy", func(request *organizationv20210331.AttachPolicyRequest) (*organizationv20210331.AttachPolicyResponse, error) {
		return nil, fmt.Errorf("attach failed")
	})

	model := organizationAttachPolicyTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestOrganizationAttachPolicyReadSuccess verifies Read splits the composite
// id into the ListPoliciesForTarget query and picks the binding out of the
// returned policy list.
func TestOrganizationAttachPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var gotTargetId uint64
	var gotPolicyType string
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		if request.TargetId == nil {
			t.Errorf("expected the target id filter to be passed")
		} else {
			gotTargetId = *request.TargetId
		}
		if request.PolicyType != nil {
			gotPolicyType = *request.PolicyType
		}

		return &organizationv20210331.ListPoliciesForTargetResponse{Response: &organizationv20210331.ListPoliciesForTargetResponseParams{
			TotalNum:  organizationAttachPolicyUint64(1),
			List:      organizationAttachPolicyTestList(),
			RequestId: organizationAttachPolicyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationAttachPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTargetId != uint64(organizationAttachPolicyTestTargetId) {
		t.Errorf("ListPoliciesForTarget called with target_id %d, want %d", gotTargetId, organizationAttachPolicyTestTargetId)
	}
	if gotPolicyType != organizationAttachPolicyTestType {
		t.Errorf("ListPoliciesForTarget called with policy type %q, want %q", gotPolicyType, organizationAttachPolicyTestType)
	}

	var got svorganization.OrganizationAttachPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.PolicyId.ValueInt64() != organizationAttachPolicyTestPolicyId {
		t.Errorf("policy_id = %d, want %d", got.PolicyId.ValueInt64(), organizationAttachPolicyTestPolicyId)
	}
}

// TestOrganizationAttachPolicyReadNotFound verifies that a policy list without
// the binding drops the resource from state.
func TestOrganizationAttachPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)
	stubOrganizationAttachPolicyList(patches, organizationClient, []*organizationv20210331.ListPoliciesForTarget{
		{
			StrategyId: organizationAttachPolicyUint64(1111111111),
			Uin:        organizationAttachPolicyUint64(uint64(organizationAttachPolicyTestTargetId)),
			Type:       organizationAttachPolicyUint64(2),
		},
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationAttachPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestOrganizationAttachPolicyReadApiError verifies a list failure surfaces as
// an error diagnostic.
func TestOrganizationAttachPolicyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(organizationClient, "ListPoliciesForTarget", func(request *organizationv20210331.ListPoliciesForTargetRequest) (*organizationv20210331.ListPoliciesForTargetResponse, error) {
		return nil, fmt.Errorf("list failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationAttachPolicyTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestOrganizationAttachPolicyDeleteSuccess verifies Delete splits the
// composite id into the unbind request.
func TestOrganizationAttachPolicyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.DetachPolicyRequest
	patches.ApplyMethodFunc(organizationClient, "DetachPolicy", func(request *organizationv20210331.DetachPolicyRequest) (*organizationv20210331.DetachPolicyResponse, error) {
		captured = request

		return &organizationv20210331.DetachPolicyResponse{Response: &organizationv20210331.DetachPolicyResponseParams{
			RequestId: organizationAttachPolicyStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, organizationAttachPolicyTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DetachPolicy request is nil")
	}
	if captured.TargetId == nil || *captured.TargetId != uint64(organizationAttachPolicyTestTargetId) {
		t.Errorf("unbind request target_id = %v, want %d", captured.TargetId, organizationAttachPolicyTestTargetId)
	}
	if captured.TargetType == nil || *captured.TargetType != organizationAttachPolicyTestTargetType {
		t.Errorf("unbind request target_type = %v, want %q", captured.TargetType, organizationAttachPolicyTestTargetType)
	}
	if captured.PolicyId == nil || *captured.PolicyId != uint64(organizationAttachPolicyTestPolicyId) {
		t.Errorf("unbind request policy_id = %v, want %d", captured.PolicyId, organizationAttachPolicyTestPolicyId)
	}
	if captured.Type == nil || *captured.Type != organizationAttachPolicyTestType {
		t.Errorf("unbind request type = %v, want %q", captured.Type, organizationAttachPolicyTestType)
	}
}

// TestOrganizationAttachPolicyImportState verifies the composite id is split
// into the id and all segment attributes.
func TestOrganizationAttachPolicyImportState(t *testing.T) {
	ctx := newOrganizationAttachPolicyTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: organizationAttachPolicyTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svorganization.OrganizationAttachPolicyResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TargetId.ValueInt64() != organizationAttachPolicyTestTargetId ||
		got.TargetType.ValueString() != organizationAttachPolicyTestTargetType ||
		got.PolicyId.ValueInt64() != organizationAttachPolicyTestPolicyId {
		t.Errorf("segments = %d / %q / %d, want %d / %q / %d",
			got.TargetId.ValueInt64(), got.TargetType.ValueString(), got.PolicyId.ValueInt64(),
			organizationAttachPolicyTestTargetId, organizationAttachPolicyTestTargetType, organizationAttachPolicyTestPolicyId)
	}
}

// TestOrganizationAttachPolicyImportStateInvalidId verifies a malformed id is
// rejected instead of producing a half-filled state.
func TestOrganizationAttachPolicyImportStateInvalidId(t *testing.T) {
	ctx := newOrganizationAttachPolicyTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "only-one-segment"}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an id without all segments")
	}
}
