package cetcd_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

const (
	cetcdEtcdSnapshotTestInstanceId        = "etcd-abcd1234"
	cetcdEtcdSnapshotTestName              = "tf-example-snapshot"
	cetcdEtcdSnapshotTestUser              = "backup-user"
	cetcdEtcdSnapshotTestPassword          = "backup-password"
	cetcdEtcdSnapshotTestSize       uint64 = 1024
	cetcdEtcdSnapshotTestDrift      uint64 = 2048
)

func cetcdEtcdSnapshotStr(v string) *string    { return &v }
func cetcdEtcdSnapshotUint64(v uint64) *uint64 { return &v }

// cetcdEtcdSnapshotTestItem builds a DescribeEtcdSnapshots response item.
func cetcdEtcdSnapshotTestItem() *cetcdv20220325.EtcdSnapshot {
	return &cetcdv20220325.EtcdSnapshot{
		Name: cetcdEtcdSnapshotStr(cetcdEtcdSnapshotTestName),
		Size: cetcdEtcdSnapshotUint64(cetcdEtcdSnapshotTestSize),
	}
}

// cetcdEtcdSnapshotTestModel builds the terraform model used for plan/state;
// every unset attribute carries an explicit typed null value.
func cetcdEtcdSnapshotTestModel() svcetcd.CetcdEtcdSnapshotResourceModel {
	return svcetcd.CetcdEtcdSnapshotResourceModel{
		Id:           types.StringValue(cetcdEtcdSnapshotTestInstanceId + "#" + cetcdEtcdSnapshotTestName),
		InstanceId:   types.StringValue(cetcdEtcdSnapshotTestInstanceId),
		SnapshotName: types.StringValue(cetcdEtcdSnapshotTestName),
		User:         types.StringValue(cetcdEtcdSnapshotTestUser),
		Password:     types.StringValue(cetcdEtcdSnapshotTestPassword),
		Size:         types.Int64Null(),
	}
}

// cetcdEtcdSnapshotTestUnknownComputed marks the Computed attribute the
// framework plans as unknown on create; the apply path must resolve it from
// the read-back.
func cetcdEtcdSnapshotTestUnknownComputed(m svcetcd.CetcdEtcdSnapshotResourceModel) svcetcd.CetcdEtcdSnapshotResourceModel {
	m.Size = types.Int64Unknown()

	return m
}

func patchCetcdEtcdSnapshotSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cetcdv20220325.Client {
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	return cetcdClient
}

// cetcdEtcdSnapshotTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type cetcdEtcdSnapshotTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCetcdEtcdSnapshotTestContext(t *testing.T) *cetcdEtcdSnapshotTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcetcd.NewCetcdEtcdSnapshotResource()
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

	return &cetcdEtcdSnapshotTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cetcdEtcdSnapshotTestContext) plan(t *testing.T, m svcetcd.CetcdEtcdSnapshotResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cetcdEtcdSnapshotTestContext) state(t *testing.T, m svcetcd.CetcdEtcdSnapshotResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCetcdEtcdSnapshotCreateSuccess verifies that Create sends every request
// field, builds the composite id and resolves the Computed size from the
// read-back.
func TestCetcdEtcdSnapshotCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdSnapshotRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshot", func(req *cetcdv20220325.CreateEtcdSnapshotRequest) (*cetcdv20220325.CreateEtcdSnapshotResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdSnapshotResponse{Response: &cetcdv20220325.CreateEtcdSnapshotResponseParams{
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})
	var gotInstanceId string
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		if req.InstanceId != nil {
			gotInstanceId = *req.InstanceId
		}

		return &cetcdv20220325.DescribeEtcdSnapshotsResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotsResponseParams{
			Snapshots: []*cetcdv20220325.EtcdSnapshot{cetcdEtcdSnapshotTestItem()},
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	model := cetcdEtcdSnapshotTestUnknownComputed(cetcdEtcdSnapshotTestModel())
	model.Id = types.StringUnknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdSnapshot request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdEtcdSnapshotTestInstanceId {
		t.Errorf("create request instance_id = %v, want %q", captured.InstanceId, cetcdEtcdSnapshotTestInstanceId)
	}
	if captured.SnapshotName == nil || *captured.SnapshotName != cetcdEtcdSnapshotTestName {
		t.Errorf("create request snapshot_name = %v, want %q", captured.SnapshotName, cetcdEtcdSnapshotTestName)
	}
	if captured.User == nil || *captured.User != cetcdEtcdSnapshotTestUser {
		t.Errorf("create request user = %v, want %q", captured.User, cetcdEtcdSnapshotTestUser)
	}
	if captured.Password == nil || *captured.Password != cetcdEtcdSnapshotTestPassword {
		t.Errorf("create request password = %v, want %q", captured.Password, cetcdEtcdSnapshotTestPassword)
	}
	if gotInstanceId != cetcdEtcdSnapshotTestInstanceId {
		t.Errorf("DescribeEtcdSnapshots called with %q, want %q", gotInstanceId, cetcdEtcdSnapshotTestInstanceId)
	}

	var got svcetcd.CetcdEtcdSnapshotResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdEtcdSnapshotTestInstanceId+"#"+cetcdEtcdSnapshotTestName {
		t.Errorf("id = %q, want the composite id", got.Id.ValueString())
	}
	if got.Size.ValueInt64() != int64(cetcdEtcdSnapshotTestSize) {
		t.Errorf("size = %d, want the read-back value %d", got.Size.ValueInt64(), cetcdEtcdSnapshotTestSize)
	}
}

// TestCetcdEtcdSnapshotCreateOmittedOptional verifies that the Optional
// user / password attributes are not sent when omitted from the config.
func TestCetcdEtcdSnapshotCreateOmittedOptional(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdSnapshotRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshot", func(req *cetcdv20220325.CreateEtcdSnapshotRequest) (*cetcdv20220325.CreateEtcdSnapshotResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdSnapshotResponse{Response: &cetcdv20220325.CreateEtcdSnapshotResponseParams{
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		return &cetcdv20220325.DescribeEtcdSnapshotsResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotsResponseParams{
			Snapshots: []*cetcdv20220325.EtcdSnapshot{cetcdEtcdSnapshotTestItem()},
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	model := cetcdEtcdSnapshotTestUnknownComputed(cetcdEtcdSnapshotTestModel())
	model.Id = types.StringUnknown()
	model.User = types.StringNull()
	model.Password = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdSnapshot request is nil")
	}
	if captured.User != nil {
		t.Errorf("create request user = %v, want nil (omitted from the config)", captured.User)
	}
	if captured.Password != nil {
		t.Errorf("create request password = %v, want nil (omitted from the config)", captured.Password)
	}
}

// TestCetcdEtcdSnapshotCreateApiError verifies API failures surface as errors.
func TestCetcdEtcdSnapshotCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshot", func(req *cetcdv20220325.CreateEtcdSnapshotRequest) (*cetcdv20220325.CreateEtcdSnapshotResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cetcdEtcdSnapshotTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cetcdEtcdSnapshotTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCetcdEtcdSnapshotReadSuccess verifies Read refreshes the Computed size
// from the cloud and keeps the configured attributes untouched.
func TestCetcdEtcdSnapshotReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		if req.InstanceId != nil {
			gotInstanceId = *req.InstanceId
		}

		return &cetcdv20220325.DescribeEtcdSnapshotsResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotsResponseParams{
			Snapshots: []*cetcdv20220325.EtcdSnapshot{cetcdEtcdSnapshotTestItem()},
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdEtcdSnapshotTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdEtcdSnapshotTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != cetcdEtcdSnapshotTestInstanceId {
		t.Errorf("DescribeEtcdSnapshots called with %q, want %q", gotInstanceId, cetcdEtcdSnapshotTestInstanceId)
	}

	var got svcetcd.CetcdEtcdSnapshotResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdEtcdSnapshotTestInstanceId+"#"+cetcdEtcdSnapshotTestName {
		t.Errorf("id = %q, want the composite id", got.Id.ValueString())
	}
	if got.Size.ValueInt64() != int64(cetcdEtcdSnapshotTestSize) {
		t.Errorf("size = %d, want the cloud value %d", got.Size.ValueInt64(), cetcdEtcdSnapshotTestSize)
	}
}

// TestCetcdEtcdSnapshotReadDetectsSizeDrift verifies the Computed size is
// refreshed from the cloud: the state holds 1024, the cloud now answers 2048,
// and Read must record the cloud value.
func TestCetcdEtcdSnapshotReadDetectsSizeDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		drifted := cetcdEtcdSnapshotTestItem()
		drifted.Size = cetcdEtcdSnapshotUint64(cetcdEtcdSnapshotTestDrift)

		return &cetcdv20220325.DescribeEtcdSnapshotsResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotsResponseParams{
			Snapshots: []*cetcdv20220325.EtcdSnapshot{drifted},
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	stateModel := cetcdEtcdSnapshotTestModel()
	stateModel.Size = types.Int64Value(int64(cetcdEtcdSnapshotTestSize))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcetcd.CetcdEtcdSnapshotResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Size.ValueInt64() != int64(cetcdEtcdSnapshotTestDrift) {
		t.Errorf("size = %d, want the cloud value %d", got.Size.ValueInt64(), cetcdEtcdSnapshotTestDrift)
	}
}

// TestCetcdEtcdSnapshotReadNotFound verifies that a describe list without the
// tracked snapshot drops the resource from state (confirmed not-found).
func TestCetcdEtcdSnapshotReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		return &cetcdv20220325.DescribeEtcdSnapshotsResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotsResponseParams{
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdEtcdSnapshotTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdEtcdSnapshotTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the snapshot is confirmed gone")
	}
}

// TestCetcdEtcdSnapshotReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestCetcdEtcdSnapshotReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshots", func(req *cetcdv20220325.DescribeEtcdSnapshotsRequest) (*cetcdv20220325.DescribeEtcdSnapshotsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdEtcdSnapshotTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdEtcdSnapshotTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCetcdEtcdSnapshotUpdateNoWrite verifies that Update persists the plan
// without calling any write API: the cloud exposes no update API for etcd
// snapshots, so every configurable attribute carries a replace modifier.
func TestCetcdEtcdSnapshotUpdateNoWrite(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)

	createCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshot", func(req *cetcdv20220325.CreateEtcdSnapshotRequest) (*cetcdv20220325.CreateEtcdSnapshotResponse, error) {
		createCalls++

		return nil, fmt.Errorf("the create API must not be called")
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cetcdEtcdSnapshotTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cetcdEtcdSnapshotTestModel()),
			State: ctx.state(t, cetcdEtcdSnapshotTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if createCalls != 0 {
		t.Errorf("CreateEtcdSnapshot was called %d time(s) during Update", createCalls)
	}

	var got svcetcd.CetcdEtcdSnapshotResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdEtcdSnapshotTestInstanceId+"#"+cetcdEtcdSnapshotTestName {
		t.Errorf("id = %q, want the composite id", got.Id.ValueString())
	}
}

// TestCetcdEtcdSnapshotDeleteSuccess verifies Delete sends the delete request
// with the instance id and snapshot name split from the composite id.
func TestCetcdEtcdSnapshotDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.DeleteEtcdSnapshotRequest
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdSnapshot", func(req *cetcdv20220325.DeleteEtcdSnapshotRequest) (*cetcdv20220325.DeleteEtcdSnapshotResponse, error) {
		captured = req

		return &cetcdv20220325.DeleteEtcdSnapshotResponse{Response: &cetcdv20220325.DeleteEtcdSnapshotResponseParams{
			RequestId: cetcdEtcdSnapshotStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cetcdEtcdSnapshotTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteEtcdSnapshot request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdEtcdSnapshotTestInstanceId {
		t.Errorf("delete request instance_id = %v, want %q", captured.InstanceId, cetcdEtcdSnapshotTestInstanceId)
	}
	if captured.SnapshotName == nil || *captured.SnapshotName != cetcdEtcdSnapshotTestName {
		t.Errorf("delete request snapshot_name = %v, want %q", captured.SnapshotName, cetcdEtcdSnapshotTestName)
	}
}

// TestCetcdEtcdSnapshotDeleteApiError verifies a delete API failure surfaces
// as an error diagnostic.
func TestCetcdEtcdSnapshotDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)
	cetcdClient := patchCetcdEtcdSnapshotSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdSnapshot", func(req *cetcdv20220325.DeleteEtcdSnapshotRequest) (*cetcdv20220325.DeleteEtcdSnapshotResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cetcdEtcdSnapshotTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestCetcdEtcdSnapshotImportState verifies the composite id is split into the
// instance id and snapshot name attributes.
func TestCetcdEtcdSnapshotImportState(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdEtcdSnapshotTestContext(t)

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, svcetcd.CetcdEtcdSnapshotResourceModel{
		Id:           types.StringNull(),
		InstanceId:   types.StringNull(),
		SnapshotName: types.StringNull(),
		User:         types.StringNull(),
		Password:     types.StringNull(),
		Size:         types.Int64Null(),
	})

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	importer.ImportState(context.Background(),
		resource.ImportStateRequest{ID: cetcdEtcdSnapshotTestInstanceId + "#" + cetcdEtcdSnapshotTestName}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svcetcd.CetcdEtcdSnapshotResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdEtcdSnapshotTestInstanceId+"#"+cetcdEtcdSnapshotTestName {
		t.Errorf("id = %q, want the imported composite id", got.Id.ValueString())
	}
	if got.InstanceId.ValueString() != cetcdEtcdSnapshotTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), cetcdEtcdSnapshotTestInstanceId)
	}
	if got.SnapshotName.ValueString() != cetcdEtcdSnapshotTestName {
		t.Errorf("snapshot_name = %q, want %q", got.SnapshotName.ValueString(), cetcdEtcdSnapshotTestName)
	}
}
