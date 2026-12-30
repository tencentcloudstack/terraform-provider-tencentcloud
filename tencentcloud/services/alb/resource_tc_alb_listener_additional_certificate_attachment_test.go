package alb_test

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

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albListenerCertAttachmentTestLoadBalancerId = "alb-12345678"
	albListenerCertAttachmentTestListenerId     = "lst-12345678"
	albListenerCertAttachmentTestCertificateId  = "cert-12345678"
	albListenerCertAttachmentTestId             = "alb-12345678#lst-12345678#cert-12345678"
	albListenerCertAttachmentTestRequestId      = "fake-request-id"
	albListenerCertAttachmentTestStatus         = "Associated"
)

func albListenerCertAttachmentStr(v string) *string { return &v }

func albListenerCertAttachmentBool(v bool) *bool { return &v }

// albListenerCertAttachmentTestTimeoutsAttrTypes mirrors the timeouts block
// attributes declared by the resource schema.
func albListenerCertAttachmentTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	}
}

// albListenerCertAttachmentTestTimeouts builds a short user-supplied timeout
// value so the wait path finishes without waiting for the default duration.
func albListenerCertAttachmentTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerCertAttachmentTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}
}

// albListenerCertAttachmentTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func albListenerCertAttachmentTestModel() svallb.AlbListenerAdditionalCertificateAttachmentResourceModel {
	return svallb.AlbListenerAdditionalCertificateAttachmentResourceModel{
		Id:             types.StringValue(albListenerCertAttachmentTestId),
		Timeouts:       albListenerCertAttachmentTestTimeouts(),
		LoadBalancerId: types.StringValue(albListenerCertAttachmentTestLoadBalancerId),
		ListenerId:     types.StringValue(albListenerCertAttachmentTestListenerId),
		CertificateId:  types.StringValue(albListenerCertAttachmentTestCertificateId),
	}
}

// albListenerCertAttachmentTestCertificate builds the listener certificate
// list answer holding the additional certificate under test.
func albListenerCertAttachmentTestCertificate() *albv20251030.CertificateInfo {
	return &albv20251030.CertificateInfo{
		CertificateId:   albListenerCertAttachmentStr(albListenerCertAttachmentTestCertificateId),
		CertificateType: albListenerCertAttachmentStr("SVR"),
		IsDefault:       albListenerCertAttachmentBool(false),
		Status:          albListenerCertAttachmentStr(albListenerCertAttachmentTestStatus),
	}
}

// albListenerCertAttachmentTestContext wires the resource to a configured
// client; the SDK client methods are stubbed per test case.
type albListenerCertAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbListenerCertAttachmentTestContext(t *testing.T) *albListenerCertAttachmentTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svallb.NewAlbListenerAdditionalCertificateAttachmentResource()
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

	return &albListenerCertAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albListenerCertAttachmentTestContext) plan(t *testing.T, m svallb.AlbListenerAdditionalCertificateAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albListenerCertAttachmentTestContext) state(t *testing.T, m svallb.AlbListenerAdditionalCertificateAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func (c *albListenerCertAttachmentTestContext) config(t *testing.T, m svallb.AlbListenerAdditionalCertificateAttachmentResourceModel) tfsdk.Config {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build config: %v", diags.Errors())
	}

	return tfsdk.Config{Schema: c.schema, Raw: plan.Raw}
}

// patchAlbListenerCertAttachmentSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchAlbListenerCertAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbListenerCertAttachmentAsyncJob stubs DescribeAsyncJobs with a job
// already in the Succeeded terminal state for the fixture request id.
func stubAlbListenerCertAttachmentAsyncJob(patches *gomonkey.Patches, albClient *albv20251030.Client) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					RequestId: albListenerCertAttachmentStr(albListenerCertAttachmentTestRequestId),
					Status:    albListenerCertAttachmentStr("Succeeded"),
				},
			},
			RequestId: albListenerCertAttachmentStr("fake-job-request-id"),
		}}, nil
	})
}

// stubAlbListenerCertAttachmentDescribe stubs DescribeListenerCertificates with
// the given certificate list.
func stubAlbListenerCertAttachmentDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, certificates []*albv20251030.CertificateInfo) {
	patches.ApplyMethodFunc(albClient, "DescribeListenerCertificatesWithContext", func(_ context.Context, req *albv20251030.DescribeListenerCertificatesRequest) (*albv20251030.DescribeListenerCertificatesResponse, error) {
		return &albv20251030.DescribeListenerCertificatesResponse{Response: &albv20251030.DescribeListenerCertificatesResponseParams{
			Certificates: certificates,
			RequestId:    albListenerCertAttachmentStr("fake-request-id"),
		}}, nil
	})
}

// TestAlbListenerAdditionalCertificateAttachmentMetadata verifies the
// registered type name.
func TestAlbListenerAdditionalCertificateAttachmentMetadata(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_listener_additional_certificate_attachment" {
		t.Errorf("type name = %q, want tencentcloud_alb_listener_additional_certificate_attachment", metadataResp.TypeName)
	}
}

// TestAlbListenerAdditionalCertificateAttachmentCreateSuccess verifies Create
// sends the bind request, waits for the async job, composes the parent-first
// composite id and reads the binding back.
func TestAlbListenerAdditionalCertificateAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)

	var captured *albv20251030.AssociateListenerAdditionalCertificatesRequest
	patches.ApplyMethodFunc(albClient, "AssociateListenerAdditionalCertificatesWithContext", func(_ context.Context, req *albv20251030.AssociateListenerAdditionalCertificatesRequest) (*albv20251030.AssociateListenerAdditionalCertificatesResponse, error) {
		captured = req

		return &albv20251030.AssociateListenerAdditionalCertificatesResponse{Response: &albv20251030.AssociateListenerAdditionalCertificatesResponseParams{
			RequestId: albListenerCertAttachmentStr(albListenerCertAttachmentTestRequestId),
		}}, nil
	})
	stubAlbListenerCertAttachmentAsyncJob(patches, albClient)
	stubAlbListenerCertAttachmentDescribe(patches, albClient, []*albv20251030.CertificateInfo{albListenerCertAttachmentTestCertificate()})

	model := albListenerCertAttachmentTestModel()
	model.Id = types.StringValue(albListenerCertAttachmentTestId)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AssociateListenerAdditionalCertificates request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerCertAttachmentTestLoadBalancerId {
		t.Errorf("bind request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerCertAttachmentTestLoadBalancerId)
	}
	if captured.ListenerId == nil || *captured.ListenerId != albListenerCertAttachmentTestListenerId {
		t.Errorf("bind request listener_id = %v, want %q", captured.ListenerId, albListenerCertAttachmentTestListenerId)
	}
	if len(captured.CertificateIds) != 1 || captured.CertificateIds[0] == nil || *captured.CertificateIds[0] != albListenerCertAttachmentTestCertificateId {
		t.Errorf("bind request certificate_ids = %v, want [%q]", captured.CertificateIds, albListenerCertAttachmentTestCertificateId)
	}

	var got svallb.AlbListenerAdditionalCertificateAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albListenerCertAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), albListenerCertAttachmentTestId)
	}
}

// TestAlbListenerAdditionalCertificateAttachmentCreateApiError verifies a bind
// failure surfaces as an error diagnostic.
func TestAlbListenerAdditionalCertificateAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AssociateListenerAdditionalCertificatesWithContext", func(_ context.Context, req *albv20251030.AssociateListenerAdditionalCertificatesRequest) (*albv20251030.AssociateListenerAdditionalCertificatesResponse, error) {
		return nil, fmt.Errorf("associate failed")
	})

	model := albListenerCertAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbListenerAdditionalCertificateAttachmentReadSuccess verifies Read
// splits the composite id into the listener query and picks the additional
// certificate binding out of the describe answer.
func TestAlbListenerAdditionalCertificateAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)

	var gotLoadBalancerId, gotListenerId string
	patches.ApplyMethodFunc(albClient, "DescribeListenerCertificatesWithContext", func(_ context.Context, req *albv20251030.DescribeListenerCertificatesRequest) (*albv20251030.DescribeListenerCertificatesResponse, error) {
		if req.LoadBalancerId != nil {
			gotLoadBalancerId = *req.LoadBalancerId
		}
		if req.ListenerId != nil {
			gotListenerId = *req.ListenerId
		}

		return &albv20251030.DescribeListenerCertificatesResponse{Response: &albv20251030.DescribeListenerCertificatesResponseParams{
			Certificates: []*albv20251030.CertificateInfo{albListenerCertAttachmentTestCertificate()},
			RequestId:    albListenerCertAttachmentStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerCertAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerCertAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotLoadBalancerId != albListenerCertAttachmentTestLoadBalancerId {
		t.Errorf("DescribeListenerCertificates load_balancer_id = %q, want %q", gotLoadBalancerId, albListenerCertAttachmentTestLoadBalancerId)
	}
	if gotListenerId != albListenerCertAttachmentTestListenerId {
		t.Errorf("DescribeListenerCertificates listener_id = %q, want %q", gotListenerId, albListenerCertAttachmentTestListenerId)
	}

	var got svallb.AlbListenerAdditionalCertificateAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.CertificateId.ValueString() != albListenerCertAttachmentTestCertificateId {
		t.Errorf("certificate_id = %q, want %q", got.CertificateId.ValueString(), albListenerCertAttachmentTestCertificateId)
	}
}

// TestAlbListenerAdditionalCertificateAttachmentReadNotFound verifies that a
// describe answer without the binding drops the resource from state.
func TestAlbListenerAdditionalCertificateAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)
	stubAlbListenerCertAttachmentDescribe(patches, albClient, []*albv20251030.CertificateInfo{
		{
			CertificateId: albListenerCertAttachmentStr("cert-87654321"),
			IsDefault:     albListenerCertAttachmentBool(false),
		},
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerCertAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerCertAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestAlbListenerAdditionalCertificateAttachmentReadApiError verifies a
// describe failure surfaces as an error diagnostic.
func TestAlbListenerAdditionalCertificateAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerCertificatesWithContext", func(_ context.Context, req *albv20251030.DescribeListenerCertificatesRequest) (*albv20251030.DescribeListenerCertificatesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerCertAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerCertAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAlbListenerAdditionalCertificateAttachmentDeleteSuccess verifies Delete
// splits the composite id into the unbind request and waits for the async job.
func TestAlbListenerAdditionalCertificateAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)

	var captured *albv20251030.DisassociateListenerAdditionalCertificatesRequest
	patches.ApplyMethodFunc(albClient, "DisassociateListenerAdditionalCertificatesWithContext", func(_ context.Context, req *albv20251030.DisassociateListenerAdditionalCertificatesRequest) (*albv20251030.DisassociateListenerAdditionalCertificatesResponse, error) {
		captured = req

		return &albv20251030.DisassociateListenerAdditionalCertificatesResponse{Response: &albv20251030.DisassociateListenerAdditionalCertificatesResponseParams{
			RequestId: albListenerCertAttachmentStr(albListenerCertAttachmentTestRequestId),
		}}, nil
	})
	stubAlbListenerCertAttachmentAsyncJob(patches, albClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albListenerCertAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DisassociateListenerAdditionalCertificates request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerCertAttachmentTestLoadBalancerId {
		t.Errorf("unbind request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerCertAttachmentTestLoadBalancerId)
	}
	if captured.ListenerId == nil || *captured.ListenerId != albListenerCertAttachmentTestListenerId {
		t.Errorf("unbind request listener_id = %v, want %q", captured.ListenerId, albListenerCertAttachmentTestListenerId)
	}
	if len(captured.CertificateIds) != 1 || captured.CertificateIds[0] == nil || *captured.CertificateIds[0] != albListenerCertAttachmentTestCertificateId {
		t.Errorf("unbind request certificate_ids = %v, want [%q]", captured.CertificateIds, albListenerCertAttachmentTestCertificateId)
	}
}

// TestAlbListenerAdditionalCertificateAttachmentImportState verifies the
// composite id is split into the id and all three segment attributes.
func TestAlbListenerAdditionalCertificateAttachmentImportState(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: albListenerCertAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerAdditionalCertificateAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.LoadBalancerId.ValueString() != albListenerCertAttachmentTestLoadBalancerId ||
		got.ListenerId.ValueString() != albListenerCertAttachmentTestListenerId ||
		got.CertificateId.ValueString() != albListenerCertAttachmentTestCertificateId {
		t.Errorf("segments = %q / %q / %q, want %q / %q / %q",
			got.LoadBalancerId.ValueString(), got.ListenerId.ValueString(), got.CertificateId.ValueString(),
			albListenerCertAttachmentTestLoadBalancerId, albListenerCertAttachmentTestListenerId, albListenerCertAttachmentTestCertificateId)
	}
}

// TestAlbListenerAdditionalCertificateAttachmentImportStateInvalidId verifies
// a malformed id is rejected instead of producing a half-filled state.
func TestAlbListenerAdditionalCertificateAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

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
		t.Fatal("ImportState should reject an id without all three segments")
	}
}

// albListenerCertAttachmentTestTimeoutsValue builds a timeouts value from the
// create/delete stage spellings.
func albListenerCertAttachmentTestTimeoutsValue(create, delete string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerCertAttachmentTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(create),
			"delete": types.StringValue(delete),
		},
	)}
}

// runAlbListenerCertAttachmentModifyPlan invokes ModifyPlan with the given
// state, config and plan models and returns the reconciled plan model.
func runAlbListenerCertAttachmentModifyPlan(t *testing.T, ctx *albListenerCertAttachmentTestContext, stateModel, configModel, planModel svallb.AlbListenerAdditionalCertificateAttachmentResourceModel) svallb.AlbListenerAdditionalCertificateAttachmentResourceModel {
	t.Helper()

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, planModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctx.config(t, configModel),
		State:  ctx.state(t, stateModel),
		Plan:   ctx.plan(t, planModel),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerAdditionalCertificateAttachmentResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}

	return got
}

// TestAlbListenerAdditionalCertificateAttachmentModifyPlanTimeoutsEquivalentDuration
// verifies that ModifyPlan reconciles the `timeouts` block by duration
// semantics: the same wait budget spelled differently in config (`900s` or
// `15m0s` vs the `15m` in state) keeps the state spelling instead of planning
// a cosmetic in-place diff.
func TestAlbListenerAdditionalCertificateAttachmentModifyPlanTimeoutsEquivalentDuration(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

	stateModel := albListenerCertAttachmentTestModel()
	stateModel.Timeouts = albListenerCertAttachmentTestTimeoutsValue("15m", "15m")

	for _, spelling := range []string{"900s", "15m0s"} {
		t.Run(spelling, func(t *testing.T) {
			configModel := albListenerCertAttachmentTestModel()
			configModel.Timeouts = albListenerCertAttachmentTestTimeoutsValue(spelling, spelling)

			plannedModel := albListenerCertAttachmentTestModel()
			plannedModel.Timeouts = configModel.Timeouts

			got := runAlbListenerCertAttachmentModifyPlan(t, ctx, stateModel, configModel, plannedModel)

			for _, stage := range []string{"create", "delete"} {
				value := got.Timeouts.Attributes()[stage].(types.String)
				if value.ValueString() != "15m" {
					t.Errorf("planned timeouts.%s = %q, want the state spelling %q (no cosmetic diff)", stage, value.ValueString(), "15m")
				}
			}
		})
	}
}

// TestAlbListenerAdditionalCertificateAttachmentModifyPlanTimeoutsDifferentDuration
// verifies that a genuinely different duration in config is left untouched by
// ModifyPlan so Terraform still plans the in-place timeouts update.
func TestAlbListenerAdditionalCertificateAttachmentModifyPlanTimeoutsDifferentDuration(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

	stateModel := albListenerCertAttachmentTestModel()
	stateModel.Timeouts = albListenerCertAttachmentTestTimeoutsValue("15m", "15m")

	configModel := albListenerCertAttachmentTestModel()
	configModel.Timeouts = albListenerCertAttachmentTestTimeoutsValue("20m", "5s")

	plannedModel := albListenerCertAttachmentTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	got := runAlbListenerCertAttachmentModifyPlan(t, ctx, stateModel, configModel, plannedModel)

	create := got.Timeouts.Attributes()["create"].(types.String)
	if create.ValueString() != "20m" {
		t.Errorf("planned timeouts.create = %q, want the configured %q (diff preserved)", create.ValueString(), "20m")
	}
	deleted := got.Timeouts.Attributes()["delete"].(types.String)
	if deleted.ValueString() != "5s" {
		t.Errorf("planned timeouts.delete = %q, want the configured %q (diff preserved)", deleted.ValueString(), "5s")
	}
}

// TestAlbListenerAdditionalCertificateAttachmentModifyPlanImportedStateNoTimeouts
// verifies that a prior state without the `timeouts` block (right after
// `terraform import`) is left untouched by the helper: the plan keeps the
// configured timeouts as-is without error diagnostics.
func TestAlbListenerAdditionalCertificateAttachmentModifyPlanImportedStateNoTimeouts(t *testing.T) {
	ctx := newAlbListenerCertAttachmentTestContext(t)

	stateModel := albListenerCertAttachmentTestModel()
	stateModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectNull(albListenerCertAttachmentTestTimeoutsAttrTypes())}

	configModel := albListenerCertAttachmentTestModel()
	configModel.Timeouts = albListenerCertAttachmentTestTimeoutsValue("20m", "20m")

	plannedModel := albListenerCertAttachmentTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	got := runAlbListenerCertAttachmentModifyPlan(t, ctx, stateModel, configModel, plannedModel)

	for _, stage := range []string{"create", "delete"} {
		value := got.Timeouts.Attributes()[stage].(types.String)
		if value.ValueString() != "20m" {
			t.Errorf("planned timeouts.%s = %q, want the configured %q (imported state unchanged)", stage, value.ValueString(), "20m")
		}
	}
}

// TestAlbListenerAdditionalCertificateAttachmentDeleteNotBound verifies that
// deleting an already-detached attachment succeeds idempotently. The cloud
// reports the already-absent binding as UnsupportedOperation.CertificateNotBound
// (verified on the real cloud), which the service layer translates to the
// shared not-found sentinel.
func TestAlbListenerAdditionalCertificateAttachmentDeleteNotBound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerCertAttachmentTestContext(t)
	albClient := patchAlbListenerCertAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DisassociateListenerAdditionalCertificatesWithContext", func(_ context.Context, req *albv20251030.DisassociateListenerAdditionalCertificatesRequest) (*albv20251030.DisassociateListenerAdditionalCertificatesResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError("UnsupportedOperation.CertificateNotBound", "Certificate `cert-12345678` is not bound to listener.", albListenerCertAttachmentTestRequestId)
	})

	jobCalls := 0
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		jobCalls++
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			RequestId: albListenerCertAttachmentStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albListenerCertAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when the certificate is already detached: %v", deleteResp.Diagnostics.Errors())
	}
	if jobCalls != 0 {
		t.Errorf("DescribeAsyncJobs was called %d time(s) for a not-bound delete, want 0", jobCalls)
	}
}
