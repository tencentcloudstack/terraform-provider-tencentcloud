package teo_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svteo "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
)

const (
	teoLogStoreTestId                   = "06b54125-f624-421c-b577-dcf12fa077f8"
	teoLogStoreTestZoneId               = "zone-3qcox8or8ccl"
	teoLogStoreTestLogType              = "l7-access-logs"
	teoLogStoreTestArea                 = "mainland"
	teoLogStoreTestRetentionDays        = int64(31)
	teoLogStoreTestUpdatedRetentionDays = int64(365)
)

// teoLogStoreStr returns a pointer to the given string (stub fixture helper).
func teoLogStoreStr(v string) *string { return &v }

// teoLogStoreInt64Ptr returns a pointer to the given int64 (stub fixture helper).
func teoLogStoreInt64Ptr(v int64) *int64 { return &v }

// teoLogStoreTestItem builds the DescribeLogStores response item.
func teoLogStoreTestItem() *teov20220901.LogStore {
	return &teov20220901.LogStore{
		ZoneId:        teoLogStoreStr(teoLogStoreTestZoneId),
		LogStoreId:    teoLogStoreStr(teoLogStoreTestId),
		LogType:       teoLogStoreStr(teoLogStoreTestLogType),
		Area:          teoLogStoreStr(teoLogStoreTestArea),
		RetentionDays: teoLogStoreInt64Ptr(teoLogStoreTestRetentionDays),
	}
}

// teoLogStoreTestModel builds the terraform model used for plan/state. Every
// attribute carries an explicit typed value (no typed nulls needed here: all
// attributes are user-configured Required, and this resource declares no
// timeouts block because every CUD API is synchronous).
func teoLogStoreTestModel() svteo.TeoLogStoreResourceModel {
	return svteo.TeoLogStoreResourceModel{
		Id:            types.StringValue(teoLogStoreTestId),
		ZoneId:        types.StringValue(teoLogStoreTestZoneId),
		LogType:       types.StringValue(teoLogStoreTestLogType),
		Area:          types.StringValue(teoLogStoreTestArea),
		RetentionDays: types.Int64Value(teoLogStoreTestRetentionDays),
	}
}

// assertTeoLogStoreModel asserts every attribute of the model.
func assertTeoLogStoreModel(t *testing.T, m svteo.TeoLogStoreResourceModel) {
	t.Helper()

	if m.Id.ValueString() != teoLogStoreTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), teoLogStoreTestId)
	}
	if m.ZoneId.ValueString() != teoLogStoreTestZoneId {
		t.Errorf("zone_id = %q, want %q", m.ZoneId.ValueString(), teoLogStoreTestZoneId)
	}
	if m.LogType.ValueString() != teoLogStoreTestLogType {
		t.Errorf("log_type = %q, want %q", m.LogType.ValueString(), teoLogStoreTestLogType)
	}
	if m.Area.ValueString() != teoLogStoreTestArea {
		t.Errorf("area = %q, want %q", m.Area.ValueString(), teoLogStoreTestArea)
	}
	if m.RetentionDays.ValueInt64() != teoLogStoreTestRetentionDays {
		t.Errorf("retention_days = %d, want %d", m.RetentionDays.ValueInt64(), teoLogStoreTestRetentionDays)
	}
}

// stubTeoLogStoresDescribe stubs the DescribeLogStores SDK method to return
// the given log stores.
func stubTeoLogStoresDescribe(patches *gomonkey.Patches, teoClient *teov20220901.Client, logStores []*teov20220901.LogStore) {
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(req *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{
			LogStores: logStores,
			RequestId: teoLogStoreStr("fake-request-id"),
		}}, nil
	})
}

// teoLogStoreTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type teoLogStoreTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTeoLogStoreTestContext(t *testing.T) *teoLogStoreTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svteo.NewTeoLogStoreResource()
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

	return &teoLogStoreTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *teoLogStoreTestContext) plan(t *testing.T, m svteo.TeoLogStoreResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *teoLogStoreTestContext) state(t *testing.T, m svteo.TeoLogStoreResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchTeoLogStoreSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next (the two-level mode).
func patchTeoLogStoreSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *teov20220901.Client {
	teoClient := &teov20220901.Client{}
	patches.ApplyMethodReturn(client, "UseTeoV20220901Client", teoClient)

	return teoClient
}

// TestTeoLogStoreCreateSuccess verifies that Create sends all request fields,
// tracks the returned log store id and refreshes the state.
func TestTeoLogStoreCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	var captured *teov20220901.CreateLogStoreRequest
	patches.ApplyMethodFunc(teoClient, "CreateLogStore", func(req *teov20220901.CreateLogStoreRequest) (*teov20220901.CreateLogStoreResponse, error) {
		captured = req

		return &teov20220901.CreateLogStoreResponse{Response: &teov20220901.CreateLogStoreResponseParams{
			LogStoreId: teoLogStoreStr(teoLogStoreTestId),
			RequestId:  teoLogStoreStr("fake-request-id"),
		}}, nil
	})
	stubTeoLogStoresDescribe(patches, teoClient, []*teov20220901.LogStore{teoLogStoreTestItem()})

	model := teoLogStoreTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateLogStore request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoLogStoreTestZoneId {
		t.Errorf("create request zone_id = %v, want %q", captured.ZoneId, teoLogStoreTestZoneId)
	}
	if captured.LogType == nil || *captured.LogType != teoLogStoreTestLogType {
		t.Errorf("create request log_type = %v, want %q", captured.LogType, teoLogStoreTestLogType)
	}
	if captured.Area == nil || *captured.Area != teoLogStoreTestArea {
		t.Errorf("create request area = %v, want %q", captured.Area, teoLogStoreTestArea)
	}
	if captured.RetentionDays == nil || *captured.RetentionDays != teoLogStoreTestRetentionDays {
		t.Errorf("create request retention_days = %v, want %d", captured.RetentionDays, teoLogStoreTestRetentionDays)
	}

	var got svteo.TeoLogStoreResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTeoLogStoreModel(t, got)
}

// TestTeoLogStoreCreateEmptyId verifies that Create fails loudly when the API
// returns no log store id.
func TestTeoLogStoreCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateLogStore", func(req *teov20220901.CreateLogStoreRequest) (*teov20220901.CreateLogStoreResponse, error) {
		return &teov20220901.CreateLogStoreResponse{Response: &teov20220901.CreateLogStoreResponseParams{
			RequestId: teoLogStoreStr("fake-request-id"),
		}}, nil
	})

	model := teoLogStoreTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty log store id")
	}
}

// TestTeoLogStoreCreateApiError verifies API failures surface as errors.
func TestTeoLogStoreCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "CreateLogStore", func(req *teov20220901.CreateLogStoreRequest) (*teov20220901.CreateLogStoreResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := teoLogStoreTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTeoLogStoreReadSuccess verifies Read refreshes all leaf fields and that
// the describe request carries the zone scope and the log-store-id filter.
func TestTeoLogStoreReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(req *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		if len(req.ZoneIds) != 1 || req.ZoneIds[0] == nil || *req.ZoneIds[0] != teoLogStoreTestZoneId {
			t.Errorf("expected the zone id filter %q, got %v", teoLogStoreTestZoneId, req.ZoneIds)
		}
		if len(req.Filters) != 1 || req.Filters[0] == nil || req.Filters[0].Name == nil || *req.Filters[0].Name != "log-store-id" {
			t.Errorf("expected the log-store-id filter, got %v", req.Filters)
		} else if len(req.Filters[0].Values) != 1 || req.Filters[0].Values[0] == nil || *req.Filters[0].Values[0] != teoLogStoreTestId {
			t.Errorf("expected the log-store-id filter value %q, got %v", teoLogStoreTestId, req.Filters[0].Values)
		}

		return &teov20220901.DescribeLogStoresResponse{Response: &teov20220901.DescribeLogStoresResponseParams{
			LogStores: []*teov20220901.LogStore{teoLogStoreTestItem()},
			RequestId: teoLogStoreStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoLogStoreTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoLogStoreResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTeoLogStoreModel(t, got)
}

// TestTeoLogStoreReadDetectsDrift verifies a user-configurable attribute is
// refreshed from the cloud: the state holds retention_days=31, the cloud now
// answers 365, and Read must record the cloud value so a change made outside
// Terraform shows up in the next plan.
func TestTeoLogStoreReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	drifted := teoLogStoreTestItem()
	drifted.RetentionDays = teoLogStoreInt64Ptr(teoLogStoreTestUpdatedRetentionDays)
	stubTeoLogStoresDescribe(patches, teoClient, []*teov20220901.LogStore{drifted})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoLogStoreTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svteo.TeoLogStoreResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.RetentionDays.ValueInt64() != teoLogStoreTestUpdatedRetentionDays {
		t.Errorf("retention_days = %d, want the cloud value %d", got.RetentionDays.ValueInt64(), teoLogStoreTestUpdatedRetentionDays)
	}
}

// TestTeoLogStoreReadNotFound verifies that a describe list without the
// tracked log store drops the resource from state (confirmed not-found).
func TestTeoLogStoreReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)
	stubTeoLogStoresDescribe(patches, teoClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoLogStoreTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the log store is confirmed gone")
	}
}

// TestTeoLogStoreReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it). A plain fmt.Errorf is non-retryable, so the
// service retry returns at once.
func TestTeoLogStoreReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(teoClient, "DescribeLogStores", func(req *teov20220901.DescribeLogStoresRequest) (*teov20220901.DescribeLogStoresResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, teoLogStoreTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTeoLogStoreUpdateSuccess verifies Update sends the PLANNED retention
// days to the modify request and keeps every KNOWN planned value verbatim in
// the state (the describe stub answers a diverging cloud value — adopting it
// would fail the apply consistency check).
func TestTeoLogStoreUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	var captured *teov20220901.ModifyLogStoreRequest
	patches.ApplyMethodFunc(teoClient, "ModifyLogStore", func(req *teov20220901.ModifyLogStoreRequest) (*teov20220901.ModifyLogStoreResponse, error) {
		captured = req

		return &teov20220901.ModifyLogStoreResponse{Response: &teov20220901.ModifyLogStoreResponseParams{
			RequestId: teoLogStoreStr("fake-request-id"),
		}}, nil
	})
	// The cloud still answers the OLD retention days: a KNOWN planned value
	// must stay verbatim in the state.
	stubTeoLogStoresDescribe(patches, teoClient, []*teov20220901.LogStore{teoLogStoreTestItem()})

	plannedModel := teoLogStoreTestModel()
	plannedModel.RetentionDays = types.Int64Value(teoLogStoreTestUpdatedRetentionDays)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, teoLogStoreTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogStore request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoLogStoreTestZoneId {
		t.Errorf("update request zone_id = %v, want %q", captured.ZoneId, teoLogStoreTestZoneId)
	}
	if captured.LogStoreId == nil || *captured.LogStoreId != teoLogStoreTestId {
		t.Errorf("update request log_store_id = %v, want %q", captured.LogStoreId, teoLogStoreTestId)
	}
	if captured.RetentionDays == nil || *captured.RetentionDays != teoLogStoreTestUpdatedRetentionDays {
		t.Errorf("update request retention_days = %v, want the planned %d", captured.RetentionDays, teoLogStoreTestUpdatedRetentionDays)
	}

	var got svteo.TeoLogStoreResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != teoLogStoreTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), teoLogStoreTestId)
	}
	if got.RetentionDays.ValueInt64() != teoLogStoreTestUpdatedRetentionDays {
		t.Errorf("retention_days = %d, want the planned value %d (never the diverging cloud value)", got.RetentionDays.ValueInt64(), teoLogStoreTestUpdatedRetentionDays)
	}
}

// TestTeoLogStoreUpdateNoChange verifies that a plan identical to the state
// calls NO write API: no attribute ModifyLogStore covers changed, so the call
// would be a pointless no-change request. The read-back still runs.
func TestTeoLogStoreUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(teoClient, "ModifyLogStore", func(req *teov20220901.ModifyLogStoreRequest) (*teov20220901.ModifyLogStoreResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubTeoLogStoresDescribe(patches, teoClient, []*teov20220901.LogStore{teoLogStoreTestItem()})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, teoLogStoreTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, teoLogStoreTestModel()),
			State: ctx.state(t, teoLogStoreTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyLogStore was called %d time(s) for a no-change plan", modifyCalls)
	}

	var got svteo.TeoLogStoreResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTeoLogStoreModel(t, got)
}

// TestTeoLogStoreDeleteSuccess verifies Delete sends the delete request with
// the tracked zone id and log store id.
func TestTeoLogStoreDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTeoLogStoreTestContext(t)
	teoClient := patchTeoLogStoreSdkClient(patches, ctx.client)

	var captured *teov20220901.DeleteLogStoreRequest
	patches.ApplyMethodFunc(teoClient, "DeleteLogStore", func(req *teov20220901.DeleteLogStoreRequest) (*teov20220901.DeleteLogStoreResponse, error) {
		captured = req

		return &teov20220901.DeleteLogStoreResponse{Response: &teov20220901.DeleteLogStoreResponseParams{
			RequestId: teoLogStoreStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, teoLogStoreTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteLogStore request is nil")
	}
	if captured.ZoneId == nil || *captured.ZoneId != teoLogStoreTestZoneId {
		t.Errorf("delete request zone_id = %v, want %q", captured.ZoneId, teoLogStoreTestZoneId)
	}
	if captured.LogStoreId == nil || *captured.LogStoreId != teoLogStoreTestId {
		t.Errorf("delete request log_store_id = %v, want %q", captured.LogStoreId, teoLogStoreTestId)
	}
}
