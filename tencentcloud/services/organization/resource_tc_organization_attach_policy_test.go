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
	organizationAttachPolicyTestPolicyId  = int64(100001)
	organizationAttachPolicyTestTargetId  = int64(100022242314)
	organizationAttachPolicyTestTagTypeId = "100001#MEMBER#100022242314#TAG_POLICY"
	organizationAttachPolicyTestId        = "100001#MEMBER#100022242314#SERVICE_CONTROL_POLICY"
	organizationAttachPolicyTestType      = "SERVICE_CONTROL_POLICY"
)

func organizationAttachPolicyTestStr(v string) *string { return &v }

func organizationAttachPolicyTestUint64(v uint64) *uint64 { return &v }

// organizationAttachPolicyTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func organizationAttachPolicyTestModel() svorganization.OrganizationAttachPolicyResourceModel {
	return svorganization.OrganizationAttachPolicyResourceModel{
		Id:         types.StringValue(organizationAttachPolicyTestId),
		PolicyId:   types.Int64Value(organizationAttachPolicyTestPolicyId),
		TargetType: types.StringValue("MEMBER"),
		TargetId:   types.Int64Value(organizationAttachPolicyTestTargetId),
		Type:       types.StringNull(),
	}
}

// organizationAttachPolicyTestTarget builds one binding entry of the policy
// target list answer.
func organizationAttachPolicyTestTarget() *organizationv20210331.ListTargetsForPolicyNode {
	return &organizationv20210331.ListTargetsForPolicyNode{
		Uin:         organizationAttachPolicyTestUint64(uint64(organizationAttachPolicyTestTargetId)),
		RelatedType: organizationAttachPolicyTestUint64(2),
		Name:        organizationAttachPolicyTestStr("member_name"),
		AddTime:     organizationAttachPolicyTestStr("2024-01-01T00:00:00Z"),
	}
}

// patchOrganizationAttachPolicySdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchOrganizationAttachPolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *organizationv20210331.Client {
	organizationClient := &organizationv20210331.Client{}
	patches.ApplyMethodReturn(client, "UseOrganizationV20210331Client", organizationClient)

	return organizationClient
}

func stubOrganizationAttachPolicyList(patches *gomonkey.Patches, client *organizationv20210331.Client, targets []*organizationv20210331.ListTargetsForPolicyNode) {
	patches.ApplyMethodFunc(client, "ListTargetsForPolicy", func(request *organizationv20210331.ListTargetsForPolicyRequest) (*organizationv20210331.ListTargetsForPolicyResponse, error) {
		return &organizationv20210331.ListTargetsForPolicyResponse{Response: &organizationv20210331.ListTargetsForPolicyResponseParams{
			List:      targets,
			RequestId: organizationAttachPolicyTestStr("fake-request-id"),
		}}, nil
	})
}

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

// TestOrganizationAttachPolicyCreateSuccess verifies Create sends the attach
// request, composes the parent-first composite id and records the binding read
// back from the policy target list.
func TestOrganizationAttachPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.AttachPolicyRequest
	patches.ApplyMethodFunc(organizationClient, "AttachPolicy", func(request *organizationv20210331.AttachPolicyRequest) (*organizationv20210331.AttachPolicyResponse, error) {
		captured = request

		return &organizationv20210331.AttachPolicyResponse{Response: &organizationv20210331.AttachPolicyResponseParams{
			RequestId: organizationAttachPolicyTestStr("fake-request-id"),
		}}, nil
	})
	stubOrganizationAttachPolicyList(patches, organizationClient, []*organizationv20210331.ListTargetsForPolicyNode{organizationAttachPolicyTestTarget()})

	model := organizationAttachPolicyTestModel()
	model.Id = types.StringUnknown()
	model.Type = types.StringValue(organizationAttachPolicyTestType)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AttachPolicy request is nil")
	}
	if captured.PolicyId == nil || *captured.PolicyId != uint64(organizationAttachPolicyTestPolicyId) {
		t.Errorf("attach request policy_id = %v, want %d", captured.PolicyId, organizationAttachPolicyTestPolicyId)
	}
	if captured.TargetId == nil || *captured.TargetId != uint64(organizationAttachPolicyTestTargetId) {
		t.Errorf("attach request target_id = %v, want %d", captured.TargetId, organizationAttachPolicyTestTargetId)
	}
	if captured.TargetType == nil || *captured.TargetType != "MEMBER" {
		t.Errorf("attach request target_type = %v, want %q", captured.TargetType, "MEMBER")
	}
	if captured.Type == nil || *captured.Type != organizationAttachPolicyTestType {
		t.Errorf("attach request type = %v, want %q", captured.Type, organizationAttachPolicyTestType)
	}

	var got svorganization.OrganizationAttachPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != organizationAttachPolicyTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), organizationAttachPolicyTestId)
	}
}

// TestOrganizationAttachPolicyCreateApiError verifies an attach failure
// surfaces as an error diagnostic.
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
// id into the policy query and picks the binding out of the target list.
func TestOrganizationAttachPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var gotPolicyId uint64
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organizationv20210331.ListTargetsForPolicyRequest) (*organizationv20210331.ListTargetsForPolicyResponse, error) {
		if request.PolicyId == nil {
			t.Errorf("expected the policy_id filter to be passed")
		} else {
			gotPolicyId = *request.PolicyId
		}

		return &organizationv20210331.ListTargetsForPolicyResponse{Response: &organizationv20210331.ListTargetsForPolicyResponseParams{
			List:      []*organizationv20210331.ListTargetsForPolicyNode{organizationAttachPolicyTestTarget()},
			RequestId: organizationAttachPolicyTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, organizationAttachPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotPolicyId != uint64(organizationAttachPolicyTestPolicyId) {
		t.Errorf("ListTargetsForPolicy called with policy_id %d, want %d", gotPolicyId, organizationAttachPolicyTestPolicyId)
	}

	var got svorganization.OrganizationAttachPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TargetId.ValueInt64() != organizationAttachPolicyTestTargetId {
		t.Errorf("target_id = %d, want %d", got.TargetId.ValueInt64(), organizationAttachPolicyTestTargetId)
	}
}

// TestOrganizationAttachPolicyReadNotFound verifies that a target list without
// the binding drops the resource from state.
func TestOrganizationAttachPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)
	stubOrganizationAttachPolicyList(patches, organizationClient, []*organizationv20210331.ListTargetsForPolicyNode{})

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
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organizationv20210331.ListTargetsForPolicyRequest) (*organizationv20210331.ListTargetsForPolicyResponse, error) {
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
// composite id into the detach request.
func TestOrganizationAttachPolicyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	var captured *organizationv20210331.DetachPolicyRequest
	patches.ApplyMethodFunc(organizationClient, "DetachPolicy", func(request *organizationv20210331.DetachPolicyRequest) (*organizationv20210331.DetachPolicyResponse, error) {
		captured = request

		return &organizationv20210331.DetachPolicyResponse{Response: &organizationv20210331.DetachPolicyResponseParams{
			RequestId: organizationAttachPolicyTestStr("fake-request-id"),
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
	if captured.PolicyId == nil || *captured.PolicyId != uint64(organizationAttachPolicyTestPolicyId) {
		t.Errorf("detach request policy_id = %v, want %d", captured.PolicyId, organizationAttachPolicyTestPolicyId)
	}
	if captured.TargetId == nil || *captured.TargetId != uint64(organizationAttachPolicyTestTargetId) {
		t.Errorf("detach request target_id = %v, want %d", captured.TargetId, organizationAttachPolicyTestTargetId)
	}
	if captured.TargetType == nil || *captured.TargetType != "MEMBER" {
		t.Errorf("detach request target_type = %v, want %q", captured.TargetType, "MEMBER")
	}
}

// TestOrganizationAttachPolicyImportState verifies the composite id is split
// into the id and every segment attribute.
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
	if got.PolicyId.ValueInt64() != organizationAttachPolicyTestPolicyId ||
		got.TargetType.ValueString() != "MEMBER" ||
		got.TargetId.ValueInt64() != organizationAttachPolicyTestTargetId {
		t.Errorf("segments = %d / %q / %d, want %d / %q / %d",
			got.PolicyId.ValueInt64(), got.TargetType.ValueString(), got.TargetId.ValueInt64(),
			organizationAttachPolicyTestPolicyId, "MEMBER", organizationAttachPolicyTestTargetId)
	}
	if got.Type.ValueString() != organizationAttachPolicyTestType {
		t.Errorf("type = %q, want %q", got.Type.ValueString(), organizationAttachPolicyTestType)
	}
}

// TestOrganizationAttachPolicyImportTagPolicyAndRead verifies a TAG_POLICY
// binding imported by its composite id keeps its policy type and is found by
// the read-back list query (the policy type is part of the id, so a binding
// that is not the default SERVICE_CONTROL_POLICY is not treated as missing).
func TestOrganizationAttachPolicyImportTagPolicyAndRead(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newOrganizationAttachPolicyTestContext(t)
	organizationClient := patchOrganizationAttachPolicySdkClient(patches, ctx.client)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: organizationAttachPolicyTestTagTypeId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var gotPolicyType string
	patches.ApplyMethodFunc(organizationClient, "ListTargetsForPolicy", func(request *organizationv20210331.ListTargetsForPolicyRequest) (*organizationv20210331.ListTargetsForPolicyResponse, error) {
		if request.PolicyType != nil {
			gotPolicyType = *request.PolicyType
		}

		return &organizationv20210331.ListTargetsForPolicyResponse{Response: &organizationv20210331.ListTargetsForPolicyResponseParams{
			List:      []*organizationv20210331.ListTargetsForPolicyNode{organizationAttachPolicyTestTarget()},
			RequestId: organizationAttachPolicyTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, organizationAttachPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: importResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if gotPolicyType != "TAG_POLICY" {
		t.Errorf("ListTargetsForPolicy policy_type = %q, want %q", gotPolicyType, "TAG_POLICY")
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("imported TAG_POLICY binding must not be removed from state")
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
