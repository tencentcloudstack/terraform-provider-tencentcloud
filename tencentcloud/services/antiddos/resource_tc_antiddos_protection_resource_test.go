package antiddos_test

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
	antiddosv20250903 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20250903"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

const (
	antiddosProtectionResourceTestProtectionId = "bgp-00000001"
	antiddosProtectionResourceTestResource     = "qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345"
	antiddosProtectionResourceTestId           = "bgp-00000001#qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345"
	antiddosProtectionResourceTestStatus       = "protecting"
)

func antiddosProtectionResourceStr(v string) *string { return &v }

// antiddosProtectionResourceTestInfo builds the describe answer entry of the
// binding under test.
func antiddosProtectionResourceTestInfo() *antiddosv20250903.ResourceInfo {
	return &antiddosv20250903.ResourceInfo{
		Resource:     antiddosProtectionResourceStr(antiddosProtectionResourceTestResource),
		ResourceType: antiddosProtectionResourceStr("cvm"),
		Status:       antiddosProtectionResourceStr(antiddosProtectionResourceTestStatus),
		Region:       antiddosProtectionResourceStr("ap-guangzhou"),
	}
}

// antiddosProtectionResourceTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func antiddosProtectionResourceTestModel() antiddos.AntiddosProtectionResourceResourceModel {
	return antiddos.AntiddosProtectionResourceResourceModel{
		Id:               types.StringValue(antiddosProtectionResourceTestId),
		ProtectionId:     types.StringValue(antiddosProtectionResourceTestProtectionId),
		Resource:         types.StringValue(antiddosProtectionResourceTestResource),
		ConflictStrategy: types.StringNull(),
	}
}

// antiddosProtectionResourceTestContext wires the resource to a configured
// client.
type antiddosProtectionResourceTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAntiddosProtectionResourceTestContext(t *testing.T) *antiddosProtectionResourceTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := antiddos.NewAntiddosProtectionResourceResource()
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

	return &antiddosProtectionResourceTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *antiddosProtectionResourceTestContext) plan(t *testing.T, m antiddos.AntiddosProtectionResourceResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *antiddosProtectionResourceTestContext) state(t *testing.T, m antiddos.AntiddosProtectionResourceResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAntiddosProtectionResourceSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchAntiddosProtectionResourceSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *antiddosv20250903.Client {
	antiddosClient := &antiddosv20250903.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20250903Client", antiddosClient)

	return antiddosClient
}

// stubAntiddosProtectionResourceDescribe stubs the protection-instance-level
// describe API with the given resource infos.
func stubAntiddosProtectionResourceDescribe(patches *gomonkey.Patches, antiddosClient *antiddosv20250903.Client, infos []*antiddosv20250903.ResourceInfo) {
	patches.ApplyMethodFunc(antiddosClient, "DescribeProtectionResources", func(request *antiddosv20250903.DescribeProtectionResourcesRequest) (*antiddosv20250903.DescribeProtectionResourcesResponse, error) {
		return &antiddosv20250903.DescribeProtectionResourcesResponse{Response: &antiddosv20250903.DescribeProtectionResourcesResponseParams{
			ResourceInfos: infos,
			RequestId:     antiddosProtectionResourceStr("fake-request-id"),
		}}, nil
	})
}

// TestAntiddosProtectionResourceCreateSuccess verifies Create sends the APPEND
// request, composes the parent-first composite id and records the read-back
// resource identifier.
func TestAntiddosProtectionResourceCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyProtectionResourceRequest
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtectionResource", func(request *antiddosv20250903.ModifyProtectionResourceRequest) (*antiddosv20250903.ModifyProtectionResourceResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyProtectionResourceResponse{Response: &antiddosv20250903.ModifyProtectionResourceResponseParams{
			RequestId: antiddosProtectionResourceStr("fake-request-id"),
		}}, nil
	})
	stubAntiddosProtectionResourceDescribe(patches, antiddosClient, []*antiddosv20250903.ResourceInfo{antiddosProtectionResourceTestInfo()})

	model := antiddosProtectionResourceTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyProtectionResource request is nil")
	}
	if captured.ProtectionId == nil || *captured.ProtectionId != antiddosProtectionResourceTestProtectionId {
		t.Errorf("bind request protection_id = %v, want %q", captured.ProtectionId, antiddosProtectionResourceTestProtectionId)
	}
	if captured.Mode == nil || *captured.Mode != "APPEND" {
		t.Errorf("bind request mode = %v, want %q", captured.Mode, "APPEND")
	}
	if len(captured.Resources) != 1 || captured.Resources[0] == nil || *captured.Resources[0] != antiddosProtectionResourceTestResource {
		t.Errorf("bind request resources = %v, want [%q]", captured.Resources, antiddosProtectionResourceTestResource)
	}

	var got antiddos.AntiddosProtectionResourceResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosProtectionResourceTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), antiddosProtectionResourceTestId)
	}
	if got.Resource.ValueString() != antiddosProtectionResourceTestResource {
		t.Errorf("resource = %q, want %q", got.Resource.ValueString(), antiddosProtectionResourceTestResource)
	}
}

// TestAntiddosProtectionResourceCreateConflictStrategy verifies the optional
// conflict_strategy is passed through to the bind request.
func TestAntiddosProtectionResourceCreateConflictStrategy(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyProtectionResourceRequest
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtectionResource", func(request *antiddosv20250903.ModifyProtectionResourceRequest) (*antiddosv20250903.ModifyProtectionResourceResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyProtectionResourceResponse{Response: &antiddosv20250903.ModifyProtectionResourceResponseParams{
			RequestId: antiddosProtectionResourceStr("fake-request-id"),
		}}, nil
	})
	stubAntiddosProtectionResourceDescribe(patches, antiddosClient, []*antiddosv20250903.ResourceInfo{antiddosProtectionResourceTestInfo()})

	model := antiddosProtectionResourceTestModel()
	model.ConflictStrategy = types.StringValue("FORCE")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil || captured.ConflictStrategy == nil || *captured.ConflictStrategy != "FORCE" {
		t.Errorf("bind request conflict_strategy = %v, want %q", captured.ConflictStrategy, "FORCE")
	}
}

// TestAntiddosProtectionResourceCreateApiError verifies a bind failure surfaces
// as an error diagnostic (a plain fmt.Errorf is non-retryable: no waiting).
func TestAntiddosProtectionResourceCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtectionResource", func(request *antiddosv20250903.ModifyProtectionResourceRequest) (*antiddosv20250903.ModifyProtectionResourceResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := antiddosProtectionResourceTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAntiddosProtectionResourceReadSuccess verifies Read splits the composite
// id into the protection instance query and picks the binding out of the
// describe answer.
func TestAntiddosProtectionResourceReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)

	var gotProtectionId string
	patches.ApplyMethodFunc(antiddosClient, "DescribeProtectionResources", func(request *antiddosv20250903.DescribeProtectionResourcesRequest) (*antiddosv20250903.DescribeProtectionResourcesResponse, error) {
		if request.ProtectionId == nil {
			t.Errorf("expected the protection instance id to be passed")
		} else {
			gotProtectionId = *request.ProtectionId
		}

		return &antiddosv20250903.DescribeProtectionResourcesResponse{Response: &antiddosv20250903.DescribeProtectionResourcesResponseParams{
			ResourceInfos: []*antiddosv20250903.ResourceInfo{antiddosProtectionResourceTestInfo()},
			RequestId:     antiddosProtectionResourceStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, antiddosProtectionResourceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, antiddosProtectionResourceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotProtectionId != antiddosProtectionResourceTestProtectionId {
		t.Errorf("DescribeProtectionResources called with %q, want %q", gotProtectionId, antiddosProtectionResourceTestProtectionId)
	}

	var got antiddos.AntiddosProtectionResourceResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Resource.ValueString() != antiddosProtectionResourceTestResource {
		t.Errorf("resource = %q, want %q", got.Resource.ValueString(), antiddosProtectionResourceTestResource)
	}
}

// TestAntiddosProtectionResourceReadNotFound verifies that a describe answer
// without the binding drops the resource from state.
func TestAntiddosProtectionResourceReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)
	stubAntiddosProtectionResourceDescribe(patches, antiddosClient, []*antiddosv20250903.ResourceInfo{})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, antiddosProtectionResourceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, antiddosProtectionResourceTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestAntiddosProtectionResourceReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestAntiddosProtectionResourceReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "DescribeProtectionResources", func(request *antiddosv20250903.DescribeProtectionResourcesRequest) (*antiddosv20250903.DescribeProtectionResourcesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, antiddosProtectionResourceTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, antiddosProtectionResourceTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAntiddosProtectionResourceDeleteSuccess verifies Delete sends the REMOVE
// request built from the composite id.
func TestAntiddosProtectionResourceDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyProtectionResourceRequest
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtectionResource", func(request *antiddosv20250903.ModifyProtectionResourceRequest) (*antiddosv20250903.ModifyProtectionResourceResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyProtectionResourceResponse{Response: &antiddosv20250903.ModifyProtectionResourceResponseParams{
			RequestId: antiddosProtectionResourceStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, antiddosProtectionResourceTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyProtectionResource request is nil")
	}
	if captured.ProtectionId == nil || *captured.ProtectionId != antiddosProtectionResourceTestProtectionId {
		t.Errorf("unbind request protection_id = %v, want %q", captured.ProtectionId, antiddosProtectionResourceTestProtectionId)
	}
	if captured.Mode == nil || *captured.Mode != "REMOVE" {
		t.Errorf("unbind request mode = %v, want %q", captured.Mode, "REMOVE")
	}
	if len(captured.Resources) != 1 || captured.Resources[0] == nil || *captured.Resources[0] != antiddosProtectionResourceTestResource {
		t.Errorf("unbind request resources = %v, want [%q]", captured.Resources, antiddosProtectionResourceTestResource)
	}
}

// TestAntiddosProtectionResourceDeleteApiError verifies an unbind failure
// surfaces as an error diagnostic.
func TestAntiddosProtectionResourceDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionResourceTestContext(t)
	antiddosClient := patchAntiddosProtectionResourceSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtectionResource", func(request *antiddosv20250903.ModifyProtectionResourceRequest) (*antiddosv20250903.ModifyProtectionResourceResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, antiddosProtectionResourceTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAntiddosProtectionResourceImportState verifies the composite id is split
// into the id and both segment attributes.
func TestAntiddosProtectionResourceImportState(t *testing.T) {
	ctx := newAntiddosProtectionResourceTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: antiddosProtectionResourceTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got antiddos.AntiddosProtectionResourceResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ProtectionId.ValueString() != antiddosProtectionResourceTestProtectionId || got.Resource.ValueString() != antiddosProtectionResourceTestResource {
		t.Errorf("segments = %q / %q, want %q / %q", got.ProtectionId.ValueString(), got.Resource.ValueString(), antiddosProtectionResourceTestProtectionId, antiddosProtectionResourceTestResource)
	}
}

// TestAntiddosProtectionResourceImportStateInvalidId verifies a malformed id
// is rejected instead of producing a half-filled state.
func TestAntiddosProtectionResourceImportStateInvalidId(t *testing.T) {
	ctx := newAntiddosProtectionResourceTestContext(t)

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
		t.Fatal("ImportState should reject an id without both segments")
	}
}
