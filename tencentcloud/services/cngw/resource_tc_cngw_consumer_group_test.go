package cngw_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwConsumerGroupTestGatewayId       = "gateway-12345"
	cngwConsumerGroupTestConsumerGroupId = "cg-12345"
	cngwConsumerGroupTestId              = cngwConsumerGroupTestGatewayId + "#" + cngwConsumerGroupTestConsumerGroupId
	cngwConsumerGroupTestName            = "tf-example-consumer-group"
	cngwConsumerGroupTestRenamedName     = "tf-example-consumer-group-renamed"
	cngwConsumerGroupTestNormalizedName  = "tf-example-consumer-group-normalized"
	cngwConsumerGroupTestDescription     = "created by terraform"
	cngwConsumerGroupTestStatus          = "Enable"
)

// cngwConsumerGroupTestStr returns a pointer to the given string.
func cngwConsumerGroupTestStr(v string) *string { return &v }

// cngwConsumerGroupTestBool returns a pointer to the given bool.
func cngwConsumerGroupTestBool(v bool) *bool { return &v }

// cngwConsumerGroupTestUint64 returns a pointer to the given uint64.
func cngwConsumerGroupTestUint64(v uint64) *uint64 { return &v }

// cngwConsumerGroupTestItem builds the Describe response item.
func cngwConsumerGroupTestItem() *cngwv20230418.CNAPIGwConsumerGroup {
	return &cngwv20230418.CNAPIGwConsumerGroup{
		ConsumerGroupId: cngwConsumerGroupTestStr(cngwConsumerGroupTestConsumerGroupId),
		Name:            cngwConsumerGroupTestStr(cngwConsumerGroupTestName),
		Status:          cngwConsumerGroupTestStr(cngwConsumerGroupTestStatus),
		Description:     cngwConsumerGroupTestStr(cngwConsumerGroupTestDescription),
		CreateTime:      cngwConsumerGroupTestStr("2025-01-01 00:00:00"),
		ModifyTime:      cngwConsumerGroupTestStr("2025-01-02 00:00:00"),
		BindCount:       cngwConsumerGroupTestUint64(3),
		SyncStatus:      cngwConsumerGroupTestStr("Succes"),
		SourceType:      cngwConsumerGroupTestStr("Private"),
		SyncedVersion:   cngwConsumerGroupTestStr("v1"),
		ExternalId:      cngwConsumerGroupTestStr("ext-12345"),
	}
}

// cngwConsumerGroupTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func cngwConsumerGroupTestModel() svcngw.CngwConsumerGroupResourceModel {
	return svcngw.CngwConsumerGroupResourceModel{
		Id:                     types.StringValue(cngwConsumerGroupTestId),
		ConsumerGroupId:        types.StringValue(cngwConsumerGroupTestConsumerGroupId),
		GatewayId:              types.StringValue(cngwConsumerGroupTestGatewayId),
		Name:                   types.StringValue(cngwConsumerGroupTestName),
		Status:                 types.StringValue(cngwConsumerGroupTestStatus),
		Description:            types.StringValue(cngwConsumerGroupTestDescription),
		OperationSource:        types.StringNull(),
		ParentConsumerGroupIds: types.ListNull(types.StringType),
		CreateTime:             types.StringValue("2025-01-01 00:00:00"),
		ModifyTime:             types.StringValue("2025-01-02 00:00:00"),
		BindCount:              types.Int64Value(3),
		SyncStatus:             types.StringValue("Succes"),
		SourceType:             types.StringValue("Private"),
		SyncedVersion:          types.StringValue("v1"),
		ExternalId:             types.StringValue("ext-12345"),
	}
}

// cngwConsumerGroupTestUnknownComputed marks the read-only attributes unknown,
// the way the framework plans them on create.
func cngwConsumerGroupTestUnknownComputed(m svcngw.CngwConsumerGroupResourceModel) svcngw.CngwConsumerGroupResourceModel {
	m.ConsumerGroupId = types.StringUnknown()
	m.CreateTime = types.StringUnknown()
	m.ModifyTime = types.StringUnknown()
	m.BindCount = types.Int64Unknown()
	m.SyncStatus = types.StringUnknown()
	m.SourceType = types.StringUnknown()
	m.SyncedVersion = types.StringUnknown()
	m.ExternalId = types.StringUnknown()

	return m
}

// patchCngwConsumerGroupSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCngwConsumerGroupSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwConsumerGroupTestContext wires the resource to a configured client.
type cngwConsumerGroupTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwConsumerGroupTestContext(t *testing.T) *cngwConsumerGroupTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwConsumerGroupResource()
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

	return &cngwConsumerGroupTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwConsumerGroupTestContext) plan(t *testing.T, m svcngw.CngwConsumerGroupResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwConsumerGroupTestContext) state(t *testing.T, m svcngw.CngwConsumerGroupResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwConsumerGroupCreateSuccess verifies that Create sends all request
// fields, tracks the returned consumer group id and refreshes the state.
func TestCngwConsumerGroupCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponseParams{
			Result: &cngwv20230418.CNAPIGwCreateCommonResult{
				ID:      cngwConsumerGroupTestStr(cngwConsumerGroupTestConsumerGroupId),
				Success: cngwConsumerGroupTestBool(true),
			},
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponseParams{
			Result:    cngwConsumerGroupTestItem(),
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwConsumerGroupTestUnknownComputed(cngwConsumerGroupTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayConsumerGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwConsumerGroupTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwConsumerGroupTestGatewayId)
	}

	if captured.Name == nil || *captured.Name != cngwConsumerGroupTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwConsumerGroupTestName)
	}

	if captured.Status == nil || *captured.Status != cngwConsumerGroupTestStatus {
		t.Errorf("create request status = %v, want %q", captured.Status, cngwConsumerGroupTestStatus)
	}

	if captured.Description == nil || *captured.Description != cngwConsumerGroupTestDescription {
		t.Errorf("create request description = %v, want %q", captured.Description, cngwConsumerGroupTestDescription)
	}

	if captured.OperationSource != nil {
		t.Errorf("create request operation_source = %v, want nil", captured.OperationSource)
	}

	var got svcngw.CngwConsumerGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwConsumerGroupTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwConsumerGroupTestId)
	}

	if got.ConsumerGroupId.ValueString() != cngwConsumerGroupTestConsumerGroupId {
		t.Errorf("consumer_group_id = %q, want %q", got.ConsumerGroupId.ValueString(), cngwConsumerGroupTestConsumerGroupId)
	}

	if got.Name.ValueString() != cngwConsumerGroupTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwConsumerGroupTestName)
	}

	if got.CreateTime.IsUnknown() || got.SyncStatus.IsUnknown() || got.BindCount.IsUnknown() {
		t.Error("computed attributes are still unknown after create")
	}

	if got.BindCount.ValueInt64() != 3 {
		t.Errorf("bind_count = %d, want 3", got.BindCount.ValueInt64())
	}
}

// TestCngwConsumerGroupCreateEmptyId verifies that Create fails loudly when
// the API returns no consumer group id.
func TestCngwConsumerGroupCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponseParams{
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwConsumerGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty consumer group id")
	}
}

// TestCngwConsumerGroupCreateApiError verifies API failures surface as errors.
func TestCngwConsumerGroupCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwConsumerGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwConsumerGroupReadSuccess verifies Read refreshes the leaf fields.
func TestCngwConsumerGroupReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)

	var gotGatewayId string
	var gotConsumerGroupId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		gotGatewayId = *req.GatewayId
		gotConsumerGroupId = *req.ConsumerGroupId

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponseParams{
			Result:    cngwConsumerGroupTestItem(),
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwConsumerGroupTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwConsumerGroupTestGatewayId)
	}

	if gotConsumerGroupId != cngwConsumerGroupTestConsumerGroupId {
		t.Errorf("Describe called with consumer_group_id %q, want %q", gotConsumerGroupId, cngwConsumerGroupTestConsumerGroupId)
	}

	var got svcngw.CngwConsumerGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwConsumerGroupTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwConsumerGroupTestName)
	}
}

// TestCngwConsumerGroupReadNotFound verifies that a nil describe result drops
// the resource from state (confirmed not-found).
func TestCngwConsumerGroupReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponseParams{
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the consumer group is confirmed gone")
	}
}

// TestCngwConsumerGroupReadApiError verifies a transport failure surfaces as
// an error diagnostic and keeps the resource in state.
func TestCngwConsumerGroupReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwConsumerGroupTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwConsumerGroupUpdateSuccess verifies Update sends the PLANNED value
// to the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN computed values from the read-back.
func TestCngwConsumerGroupUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupResponseParams{
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		normalized := cngwConsumerGroupTestItem()
		normalized.Name = cngwConsumerGroupTestStr(cngwConsumerGroupTestNormalizedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponseParams{
			Result:    normalized,
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwConsumerGroupTestModel()
	plannedModel.Name = types.StringValue(cngwConsumerGroupTestRenamedName)
	plannedModel.SyncStatus = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwConsumerGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayConsumerGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwConsumerGroupTestGatewayId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwConsumerGroupTestGatewayId)
	}

	if captured.ConsumerGroupId == nil || *captured.ConsumerGroupId != cngwConsumerGroupTestConsumerGroupId {
		t.Errorf("update request consumer_group_id = %v, want %q", captured.ConsumerGroupId, cngwConsumerGroupTestConsumerGroupId)
	}

	if captured.Name == nil || *captured.Name != cngwConsumerGroupTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, cngwConsumerGroupTestRenamedName)
	}

	if captured.Status == nil || *captured.Status != cngwConsumerGroupTestStatus {
		t.Errorf("update request status = %v, want %q", captured.Status, cngwConsumerGroupTestStatus)
	}

	if captured.Description == nil || *captured.Description != cngwConsumerGroupTestDescription {
		t.Errorf("update request description = %v, want %q", captured.Description, cngwConsumerGroupTestDescription)
	}

	var got svcngw.CngwConsumerGroupResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwConsumerGroupTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), cngwConsumerGroupTestRenamedName)
	}

	if got.SyncStatus.ValueString() != "Succes" {
		t.Errorf("sync_status = %q, want the cloud value %q", got.SyncStatus.ValueString(), "Succes")
	}
}

// TestCngwConsumerGroupUpdateNoChange verifies that a plan which differs from
// the state only in unknown computed values calls NO write API.
func TestCngwConsumerGroupUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayConsumerGroupResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayConsumerGroupResponseParams{
			Result:    cngwConsumerGroupTestItem(),
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwConsumerGroupTestModel()
	plannedModel.SyncStatus = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwConsumerGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwConsumerGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewayConsumerGroup was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwConsumerGroupDeleteSuccess verifies Delete sends the delete request
// with the tracked gateway id and consumer group id.
func TestCngwConsumerGroupDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwConsumerGroupTestContext(t)
	cngwClient := patchCngwConsumerGroupSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayConsumerGroupRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayConsumerGroup", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayConsumerGroupRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayConsumerGroupResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayConsumerGroupResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayConsumerGroupResponseParams{
			RequestId: cngwConsumerGroupTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwConsumerGroupTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayConsumerGroup request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwConsumerGroupTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwConsumerGroupTestGatewayId)
	}

	if captured.ConsumerGroupId == nil || *captured.ConsumerGroupId != cngwConsumerGroupTestConsumerGroupId {
		t.Errorf("delete request consumer_group_id = %v, want %q", captured.ConsumerGroupId, cngwConsumerGroupTestConsumerGroupId)
	}
}
