package cbs_test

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

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcbs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cbs"
)

const (
	cbsRemoteDiskAttachmentTestInstanceId   = "ins-12345"
	cbsRemoteDiskAttachmentTestRemoteDiskId = "rdisk-12345"
	cbsRemoteDiskAttachmentTestId           = "ins-12345#rdisk-12345"
)

func cbsRemoteDiskAttachmentStr(v string) *string { return &v }

// cbsRemoteDiskAttachmentTestDetail builds the describe answer carrying the
// remote disk bound to the instance under test.
func cbsRemoteDiskAttachmentTestDetail(instanceId string) *cbsv20170312.RemoteDiskDetail {
	return &cbsv20170312.RemoteDiskDetail{
		InstanceId:      cbsRemoteDiskAttachmentStr(instanceId),
		RemoteDiskId:    cbsRemoteDiskAttachmentStr(cbsRemoteDiskAttachmentTestRemoteDiskId),
		RemoteDiskState: cbsRemoteDiskAttachmentStr("ATTACHED"),
	}
}

// cbsRemoteDiskAttachmentTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func cbsRemoteDiskAttachmentTestModel() svcbs.CbsRemoteDiskAttachmentResourceModel {
	return svcbs.CbsRemoteDiskAttachmentResourceModel{
		Id:           types.StringValue(cbsRemoteDiskAttachmentTestId),
		InstanceId:   types.StringValue(cbsRemoteDiskAttachmentTestInstanceId),
		RemoteDiskId: types.StringValue(cbsRemoteDiskAttachmentTestRemoteDiskId),
	}
}

// patchCbsRemoteDiskAttachmentSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCbsRemoteDiskAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cbsv20170312.Client {
	cbsClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", cbsClient)

	return cbsClient
}

// stubCbsRemoteDiskAttachmentDescribe stubs the describe API with the given
// remote disks.
func stubCbsRemoteDiskAttachmentDescribe(patches *gomonkey.Patches, cbsClient *cbsv20170312.Client, remoteDisks []*cbsv20170312.RemoteDiskDetail) {
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: remoteDisks,
			RequestId:     cbsRemoteDiskAttachmentStr("fake-request-id"),
		}}, nil
	})
}

// cbsRemoteDiskAttachmentTestContext wires the resource to a configured client.
type cbsRemoteDiskAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCbsRemoteDiskAttachmentTestContext(t *testing.T) *cbsRemoteDiskAttachmentTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcbs.NewCbsRemoteDiskAttachmentResource()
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

	return &cbsRemoteDiskAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *cbsRemoteDiskAttachmentTestContext) plan(t *testing.T, m svcbs.CbsRemoteDiskAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cbsRemoteDiskAttachmentTestContext) state(t *testing.T, m svcbs.CbsRemoteDiskAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCbsRemoteDiskAttachmentCreateSuccess verifies Create sends the bind
// request, composes the parent-first composite id and keeps the known planned
// values verbatim after the read-back.
func TestCbsRemoteDiskAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)

	var captured *cbsv20170312.AttachRemoteDisksRequest
	patches.ApplyMethodFunc(cbsClient, "AttachRemoteDisks", func(request *cbsv20170312.AttachRemoteDisksRequest) (*cbsv20170312.AttachRemoteDisksResponse, error) {
		captured = request

		return &cbsv20170312.AttachRemoteDisksResponse{Response: &cbsv20170312.AttachRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskAttachmentStr("fake-request-id"),
		}}, nil
	})
	stubCbsRemoteDiskAttachmentDescribe(patches, cbsClient, []*cbsv20170312.RemoteDiskDetail{
		cbsRemoteDiskAttachmentTestDetail(cbsRemoteDiskAttachmentTestInstanceId),
	})

	model := cbsRemoteDiskAttachmentTestModel()
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AttachRemoteDisks request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cbsRemoteDiskAttachmentTestInstanceId {
		t.Errorf("bind request instance_id = %v, want %q", captured.InstanceId, cbsRemoteDiskAttachmentTestInstanceId)
	}
	if len(captured.RemoteDiskIds) != 1 || captured.RemoteDiskIds[0] == nil ||
		*captured.RemoteDiskIds[0] != cbsRemoteDiskAttachmentTestRemoteDiskId {
		t.Errorf("bind request remote_disk_ids = %v, want [%q]", captured.RemoteDiskIds, cbsRemoteDiskAttachmentTestRemoteDiskId)
	}

	var got svcbs.CbsRemoteDiskAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsRemoteDiskAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), cbsRemoteDiskAttachmentTestId)
	}
}

// TestCbsRemoteDiskAttachmentCreateApiError verifies a bind failure surfaces as
// an error diagnostic.
func TestCbsRemoteDiskAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "AttachRemoteDisks", func(request *cbsv20170312.AttachRemoteDisksRequest) (*cbsv20170312.AttachRemoteDisksResponse, error) {
		return nil, fmt.Errorf("attach failed")
	})

	model := cbsRemoteDiskAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCbsRemoteDiskAttachmentReadSuccess verifies Read splits the composite id
// into the remote disk query and picks the binding out of the describe answer.
func TestCbsRemoteDiskAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)

	var gotRemoteDiskId string
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		if len(request.RemoteDiskIds) != 1 || request.RemoteDiskIds[0] == nil {
			t.Errorf("expected the remote disk id filter to be passed")
		} else {
			gotRemoteDiskId = *request.RemoteDiskIds[0]
		}

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{
				cbsRemoteDiskAttachmentTestDetail(cbsRemoteDiskAttachmentTestInstanceId),
			},
			RequestId: cbsRemoteDiskAttachmentStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotRemoteDiskId != cbsRemoteDiskAttachmentTestRemoteDiskId {
		t.Errorf("DescribeRemoteDisks called with %q, want %q", gotRemoteDiskId, cbsRemoteDiskAttachmentTestRemoteDiskId)
	}

	var got svcbs.CbsRemoteDiskAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.InstanceId.ValueString() != cbsRemoteDiskAttachmentTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), cbsRemoteDiskAttachmentTestInstanceId)
	}
}

// TestCbsRemoteDiskAttachmentReadNotFound verifies that a describe answer
// without the binding drops the resource from state.
func TestCbsRemoteDiskAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)
	stubCbsRemoteDiskAttachmentDescribe(patches, cbsClient, []*cbsv20170312.RemoteDiskDetail{
		{
			InstanceId:   cbsRemoteDiskAttachmentStr(cbsRemoteDiskAttachmentTestInstanceId),
			RemoteDiskId: cbsRemoteDiskAttachmentStr("rdisk-other"),
		},
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestCbsRemoteDiskAttachmentReadApiError verifies a describe failure surfaces
// as an error diagnostic.
func TestCbsRemoteDiskAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCbsRemoteDiskAttachmentDeleteSuccess verifies Delete splits the composite
// id into the unbind request.
func TestCbsRemoteDiskAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskAttachmentTestContext(t)
	cbsClient := patchCbsRemoteDiskAttachmentSdkClient(patches, ctx.client)

	var captured *cbsv20170312.DetachRemoteDisksRequest
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(request *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		captured = request

		return &cbsv20170312.DetachRemoteDisksResponse{Response: &cbsv20170312.DetachRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskAttachmentStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsRemoteDiskAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DetachRemoteDisks request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cbsRemoteDiskAttachmentTestInstanceId {
		t.Errorf("unbind request instance_id = %v, want %q", captured.InstanceId, cbsRemoteDiskAttachmentTestInstanceId)
	}
	if len(captured.RemoteDiskIds) != 1 || captured.RemoteDiskIds[0] == nil ||
		*captured.RemoteDiskIds[0] != cbsRemoteDiskAttachmentTestRemoteDiskId {
		t.Errorf("unbind request remote_disk_ids = %v, want [%q]", captured.RemoteDiskIds, cbsRemoteDiskAttachmentTestRemoteDiskId)
	}
}

// TestCbsRemoteDiskAttachmentImportState verifies the composite id is split
// into the id and both segment attributes.
func TestCbsRemoteDiskAttachmentImportState(t *testing.T) {
	ctx := newCbsRemoteDiskAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: cbsRemoteDiskAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svcbs.CbsRemoteDiskAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.InstanceId.ValueString() != cbsRemoteDiskAttachmentTestInstanceId ||
		got.RemoteDiskId.ValueString() != cbsRemoteDiskAttachmentTestRemoteDiskId {
		t.Errorf("segments = %q / %q, want %q / %q",
			got.InstanceId.ValueString(), got.RemoteDiskId.ValueString(),
			cbsRemoteDiskAttachmentTestInstanceId, cbsRemoteDiskAttachmentTestRemoteDiskId)
	}
}

// TestCbsRemoteDiskAttachmentImportStateInvalidId verifies a malformed id is
// rejected instead of producing a half-filled state.
func TestCbsRemoteDiskAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newCbsRemoteDiskAttachmentTestContext(t)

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
