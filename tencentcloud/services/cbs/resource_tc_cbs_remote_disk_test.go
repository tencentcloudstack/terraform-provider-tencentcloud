package cbs_test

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

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcbs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cbs"
)

const (
	cbsRemoteDiskTestId             = "disk-remote-12345"
	cbsRemoteDiskTestChargeType     = "PREPAID"
	cbsRemoteDiskTestSize           = int64(2000)
	cbsRemoteDiskTestInstanceId     = "ins-12345"
	cbsRemoteDiskTestZone           = "ap-guangzhou-3"
	cbsRemoteDiskTestDiskName       = "tf-example-remote-disk"
	cbsRemoteDiskTestRenamedName    = "tf-example-remote-disk-renamed"
	cbsRemoteDiskTestNormalizedName = "tf-example-remote-disk-normalized"
	cbsRemoteDiskTestAutoRenewFlag  = "NOTIFY_AND_AUTO_RENEW"
	cbsRemoteDiskTestProjectId      = int64(100)
	cbsRemoteDiskTestUpdatedProject = int64(200)
)

// cbsRemoteDiskStr is the string pointer helper for this resource's tests.
func cbsRemoteDiskStr(v string) *string { return &v }

// cbsRemoteDiskUint64 is the uint64 pointer helper for this resource's tests.
func cbsRemoteDiskUint64(v uint64) *uint64 { return &v }

// cbsRemoteDiskTestPlacementAttrTypes mirrors the attribute types of the
// placement object declared by the resource schema.
func cbsRemoteDiskTestPlacementAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"zone":                 types.StringType,
		"cage_id":              types.StringType,
		"cdc_id":               types.StringType,
		"dedicated_cluster_id": types.StringType,
		"project_id":           types.Int64Type,
	}
}

// cbsRemoteDiskTestChargePrepaidAttrTypes mirrors the attribute types of the
// disk_charge_prepaid object declared by the resource schema.
func cbsRemoteDiskTestChargePrepaidAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"period":                types.Int64Type,
		"cur_instance_deadline": types.StringType,
		"renew_flag":            types.StringType,
	}
}

// cbsRemoteDiskPlacementObject builds the placement object for the fixtures.
func cbsRemoteDiskPlacementObject(zone string, projectId types.Int64) types.Object {
	return types.ObjectValueMust(cbsRemoteDiskTestPlacementAttrTypes(), map[string]attr.Value{
		"zone":                 types.StringValue(zone),
		"cage_id":              types.StringNull(),
		"cdc_id":               types.StringNull(),
		"dedicated_cluster_id": types.StringNull(),
		"project_id":           projectId,
	})
}

// cbsRemoteDiskTestItem builds the DescribeRemoteDisks response item.
func cbsRemoteDiskTestItem() *cbsv20170312.RemoteDiskDetail {
	return &cbsv20170312.RemoteDiskDetail{
		CreateTime:     cbsRemoteDiskStr("2024-01-01T00:00:00Z"),
		DiskChargeType: cbsRemoteDiskStr(cbsRemoteDiskTestChargeType),
		DiskSize:       cbsRemoteDiskUint64(uint64(cbsRemoteDiskTestSize)),
		InstanceId:     cbsRemoteDiskStr(cbsRemoteDiskTestInstanceId),
		Placement: &cbsv20170312.Placement{
			Zone:      cbsRemoteDiskStr(cbsRemoteDiskTestZone),
			ProjectId: cbsRemoteDiskUint64(uint64(cbsRemoteDiskTestProjectId)),
		},
		RemoteDiskId:    cbsRemoteDiskStr(cbsRemoteDiskTestId),
		RemoteDiskName:  cbsRemoteDiskStr(cbsRemoteDiskTestDiskName),
		RemoteDiskState: cbsRemoteDiskStr("ATTACHED"),
		RemoteDiskType:  cbsRemoteDiskStr("ELASTIC_REMOTE_SSD"),
		RenewFlag:       cbsRemoteDiskStr(cbsRemoteDiskTestAutoRenewFlag),
	}
}

// cbsRemoteDiskTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value.
func cbsRemoteDiskTestModel() svcbs.CbsRemoteDiskResourceModel {
	return svcbs.CbsRemoteDiskResourceModel{
		Id:                types.StringValue(cbsRemoteDiskTestId),
		DiskChargeType:    types.StringValue(cbsRemoteDiskTestChargeType),
		DiskSize:          types.Int64Value(cbsRemoteDiskTestSize),
		InstanceId:        types.StringValue(cbsRemoteDiskTestInstanceId),
		Placement:         cbsRemoteDiskPlacementObject(cbsRemoteDiskTestZone, types.Int64Value(cbsRemoteDiskTestProjectId)),
		DiskChargePrepaid: types.ObjectNull(cbsRemoteDiskTestChargePrepaidAttrTypes()),
		DiskName:          types.StringValue(cbsRemoteDiskTestDiskName),
	}
}

// cbsRemoteDiskTestUnknownComputed marks the cloud-owned Optional+Computed
// attributes unknown, the shape the framework plans on create.
func cbsRemoteDiskTestUnknownComputed(m svcbs.CbsRemoteDiskResourceModel) svcbs.CbsRemoteDiskResourceModel {
	m.DiskName = types.StringUnknown()
	m.Placement = cbsRemoteDiskPlacementObject(cbsRemoteDiskTestZone, types.Int64Unknown())

	return m
}

// assertCbsRemoteDiskModel asserts the identity and the refreshed fields.
func assertCbsRemoteDiskModel(t *testing.T, m svcbs.CbsRemoteDiskResourceModel) {
	t.Helper()

	if m.Id.ValueString() != cbsRemoteDiskTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), cbsRemoteDiskTestId)
	}
	if m.DiskChargeType.ValueString() != cbsRemoteDiskTestChargeType {
		t.Errorf("disk_charge_type = %q, want %q", m.DiskChargeType.ValueString(), cbsRemoteDiskTestChargeType)
	}
	if m.DiskSize.ValueInt64() != cbsRemoteDiskTestSize {
		t.Errorf("disk_size = %d, want %d", m.DiskSize.ValueInt64(), cbsRemoteDiskTestSize)
	}
	if m.InstanceId.ValueString() != cbsRemoteDiskTestInstanceId {
		t.Errorf("instance_id = %q, want %q", m.InstanceId.ValueString(), cbsRemoteDiskTestInstanceId)
	}
	if m.DiskName.ValueString() != cbsRemoteDiskTestDiskName {
		t.Errorf("disk_name = %q, want %q", m.DiskName.ValueString(), cbsRemoteDiskTestDiskName)
	}
	projectId, ok := m.Placement.Attributes()["project_id"].(types.Int64)
	if !ok {
		t.Fatalf("placement.project_id has unexpected type %T", m.Placement.Attributes()["project_id"])
	}
	if projectId.ValueInt64() != cbsRemoteDiskTestProjectId {
		t.Errorf("placement.project_id = %d, want %d", projectId.ValueInt64(), cbsRemoteDiskTestProjectId)
	}
}

// patchCbsRemoteDiskSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchCbsRemoteDiskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cbsv20170312.Client {
	cbsClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", cbsClient)

	return cbsClient
}

// cbsRemoteDiskTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type cbsRemoteDiskTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCbsRemoteDiskTestContext(t *testing.T) *cbsRemoteDiskTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcbs.NewCbsRemoteDiskResource()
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

	return &cbsRemoteDiskTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cbsRemoteDiskTestContext) plan(t *testing.T, m svcbs.CbsRemoteDiskResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cbsRemoteDiskTestContext) state(t *testing.T, m svcbs.CbsRemoteDiskResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCbsRemoteDiskCreateSuccess verifies that Create sends all request
// fields, creates a single disk and refreshes the state.
func TestCbsRemoteDiskCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	var captured *cbsv20170312.CreateRemoteDisksRequest
	patches.ApplyMethodFunc(cbsClient, "CreateRemoteDisks", func(req *cbsv20170312.CreateRemoteDisksRequest) (*cbsv20170312.CreateRemoteDisksResponse, error) {
		captured = req

		return &cbsv20170312.CreateRemoteDisksResponse{Response: &cbsv20170312.CreateRemoteDisksResponseParams{
			RemoteDiskIdSet: []*string{cbsRemoteDiskStr(cbsRemoteDiskTestId)},
			RequestId:       cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	modifyCalls := 0
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called on create")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateRemoteDisks request is nil")
	}
	if captured.DiskChargeType == nil || *captured.DiskChargeType != cbsRemoteDiskTestChargeType {
		t.Errorf("create request disk_charge_type = %v, want %q", captured.DiskChargeType, cbsRemoteDiskTestChargeType)
	}
	if captured.DiskSize == nil || *captured.DiskSize != uint64(cbsRemoteDiskTestSize) {
		t.Errorf("create request disk_size = %v, want %d", captured.DiskSize, cbsRemoteDiskTestSize)
	}
	if captured.InstanceId == nil || *captured.InstanceId != cbsRemoteDiskTestInstanceId {
		t.Errorf("create request instance_id = %v, want %q", captured.InstanceId, cbsRemoteDiskTestInstanceId)
	}
	if captured.DiskName == nil || *captured.DiskName != cbsRemoteDiskTestDiskName {
		t.Errorf("create request disk_name = %v, want %q", captured.DiskName, cbsRemoteDiskTestDiskName)
	}
	if captured.DiskCount == nil || *captured.DiskCount != 1 {
		t.Errorf("create request disk_count = %v, want 1", captured.DiskCount)
	}
	if captured.Placement == nil || captured.Placement.Zone == nil || *captured.Placement.Zone != cbsRemoteDiskTestZone {
		t.Errorf("create request placement = %v, want zone %q", captured.Placement, cbsRemoteDiskTestZone)
	}
	if captured.Placement == nil || captured.Placement.ProjectId == nil || *captured.Placement.ProjectId != uint64(cbsRemoteDiskTestProjectId) {
		t.Errorf("create request placement project_id = %v, want %d", captured.Placement, cbsRemoteDiskTestProjectId)
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyRemoteDiskAttributes was called %d time(s) on create", modifyCalls)
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCbsRemoteDiskModel(t, got)
}

// TestCbsRemoteDiskCreateOmittedComputedAdoptsCloud verifies that an omitted
// Optional+Computed attribute (disk_name) is planned unknown, sent as absent
// and filled from the read-back.
func TestCbsRemoteDiskCreateOmittedComputedAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	var captured *cbsv20170312.CreateRemoteDisksRequest
	patches.ApplyMethodFunc(cbsClient, "CreateRemoteDisks", func(req *cbsv20170312.CreateRemoteDisksRequest) (*cbsv20170312.CreateRemoteDisksResponse, error) {
		captured = req

		return &cbsv20170312.CreateRemoteDisksResponse{Response: &cbsv20170312.CreateRemoteDisksResponseParams{
			RemoteDiskIdSet: []*string{cbsRemoteDiskStr(cbsRemoteDiskTestId)},
			RequestId:       cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	modifyCalls := 0
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called when project_id is omitted")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestUnknownComputed(cbsRemoteDiskTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateRemoteDisks request is nil")
	}
	if captured.DiskName != nil {
		t.Errorf("create request disk_name = %v, want none (omitted from the config)", captured.DiskName)
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyRemoteDiskAttributes was called %d time(s) when project_id was omitted", modifyCalls)
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DiskName.ValueString() != cbsRemoteDiskTestDiskName {
		t.Errorf("disk_name = %q, want the cloud value %q (planned unknown)", got.DiskName.ValueString(), cbsRemoteDiskTestDiskName)
	}
	projectId, ok := got.Placement.Attributes()["project_id"].(types.Int64)
	if !ok {
		t.Fatalf("placement.project_id has unexpected type %T", got.Placement.Attributes()["project_id"])
	}
	if projectId.ValueInt64() != cbsRemoteDiskTestProjectId {
		t.Errorf("placement.project_id = %d, want the cloud value %d (planned unknown)", projectId.ValueInt64(), cbsRemoteDiskTestProjectId)
	}
}

// TestCbsRemoteDiskCreateEmptyId verifies that Create fails loudly when the
// API returns no remote disk id.
func TestCbsRemoteDiskCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "CreateRemoteDisks", func(req *cbsv20170312.CreateRemoteDisksRequest) (*cbsv20170312.CreateRemoteDisksResponse, error) {
		return &cbsv20170312.CreateRemoteDisksResponse{Response: &cbsv20170312.CreateRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cbsRemoteDiskTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty remote disk id")
	}
}

// TestCbsRemoteDiskCreateApiError verifies API failures surface as errors.
func TestCbsRemoteDiskCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "CreateRemoteDisks", func(req *cbsv20170312.CreateRemoteDisksRequest) (*cbsv20170312.CreateRemoteDisksResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cbsRemoteDiskTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCbsRemoteDiskReadSuccess verifies Read refreshes all leaf fields.
func TestCbsRemoteDiskReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	var gotRemoteDiskId string
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		if len(req.RemoteDiskIds) != 1 || req.RemoteDiskIds[0] == nil {
			t.Errorf("expected the remote disk id filter to be passed")
		} else {
			gotRemoteDiskId = *req.RemoteDiskIds[0]
		}

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotRemoteDiskId != cbsRemoteDiskTestId {
		t.Errorf("DescribeRemoteDisks called with %q, want %q", gotRemoteDiskId, cbsRemoteDiskTestId)
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCbsRemoteDiskModel(t, got)
	if got.DiskChargePrepaid.IsNull() {
		t.Fatal("disk_charge_prepaid = null, want renew_flag backfilled from RemoteDiskDetail.RenewFlag")
	}
	renewFlagAttr, ok := got.DiskChargePrepaid.Attributes()["renew_flag"].(types.String)
	if !ok {
		t.Fatalf("disk_charge_prepaid.renew_flag has unexpected type %T", got.DiskChargePrepaid.Attributes()["renew_flag"])
	}
	if renewFlagAttr.ValueString() != cbsRemoteDiskTestAutoRenewFlag {
		t.Errorf("disk_charge_prepaid.renew_flag = %q, want %q", renewFlagAttr.ValueString(), cbsRemoteDiskTestAutoRenewFlag)
	}
	periodAttr, ok := got.DiskChargePrepaid.Attributes()["period"].(types.Int64)
	if !ok {
		t.Fatalf("disk_charge_prepaid.period has unexpected type %T", got.DiskChargePrepaid.Attributes()["period"])
	}
	if periodAttr.ValueInt64() != 1 {
		t.Errorf("disk_charge_prepaid.period = %d, want 1 (default backfilled on import)", periodAttr.ValueInt64())
	}
}

// TestCbsRemoteDiskReadDetectsDrift verifies Read records the cloud value of a
// user-configurable attribute, so a change made outside Terraform shows up in
// the next plan.
func TestCbsRemoteDiskReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		drifted := cbsRemoteDiskTestItem()
		drifted.RemoteDiskName = cbsRemoteDiskStr("drifted-name")

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{drifted},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DiskName.ValueString() != "drifted-name" {
		t.Errorf("disk_name = %q, want the cloud value %q", got.DiskName.ValueString(), "drifted-name")
	}
}

// TestCbsRemoteDiskReadNotFound verifies that a describe list without the
// tracked remote disk drops the resource from state.
func TestCbsRemoteDiskReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the remote disk is confirmed gone")
	}
}

// TestCbsRemoteDiskReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestCbsRemoteDiskReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCbsRemoteDiskUpdateSuccess verifies Update sends the PLANNED value to the
// modify request, keeps every KNOWN planned value verbatim and resolves the
// UNKNOWN Computed values from the read-back.
func TestCbsRemoteDiskUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyRemoteDiskAttributesRequest
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		captured = req

		return &cbsv20170312.ModifyRemoteDiskAttributesResponse{Response: &cbsv20170312.ModifyRemoteDiskAttributesResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	renewCalls := 0
	patches.ApplyMethodFunc(cbsClient, "RenewRemoteDisk", func(req *cbsv20170312.RenewRemoteDiskRequest) (*cbsv20170312.RenewRemoteDiskResponse, error) {
		renewCalls++

		return nil, fmt.Errorf("the renew API must not be called")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		normalized := cbsRemoteDiskTestItem()
		normalized.RemoteDiskName = cbsRemoteDiskStr(cbsRemoteDiskTestNormalizedName)

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{normalized},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cbsRemoteDiskTestModel()
	plannedModel.DiskName = types.StringValue(cbsRemoteDiskTestRenamedName)
	plannedModel.Placement = cbsRemoteDiskPlacementObject(cbsRemoteDiskTestZone, types.Int64Value(cbsRemoteDiskTestUpdatedProject))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cbsRemoteDiskTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyRemoteDiskAttributes request is nil")
	}
	if len(captured.RemoteDiskIds) != 1 || captured.RemoteDiskIds[0] == nil || *captured.RemoteDiskIds[0] != cbsRemoteDiskTestId {
		t.Errorf("modify request remote_disk_ids = %v, want [%q]", captured.RemoteDiskIds, cbsRemoteDiskTestId)
	}
	if captured.DiskName == nil || *captured.DiskName != cbsRemoteDiskTestRenamedName {
		t.Errorf("modify request disk_name = %v, want the planned %q", captured.DiskName, cbsRemoteDiskTestRenamedName)
	}
	if captured.ProjectId == nil || *captured.ProjectId != uint64(cbsRemoteDiskTestUpdatedProject) {
		t.Errorf("modify request project_id = %v, want the planned %d", captured.ProjectId, cbsRemoteDiskTestUpdatedProject)
	}
	if renewCalls != 0 {
		t.Errorf("RenewRemoteDisk was called %d time(s) without a prepaid change", renewCalls)
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.DiskName.ValueString() != cbsRemoteDiskTestRenamedName {
		t.Errorf("disk_name = %q, want the planned value %q (never the diverging cloud value)", got.DiskName.ValueString(), cbsRemoteDiskTestRenamedName)
	}
	projectId, ok := got.Placement.Attributes()["project_id"].(types.Int64)
	if !ok {
		t.Fatalf("placement.project_id has unexpected type %T", got.Placement.Attributes()["project_id"])
	}
	if projectId.ValueInt64() != cbsRemoteDiskTestUpdatedProject {
		t.Errorf("placement.project_id = %d, want the planned value %d", projectId.ValueInt64(), cbsRemoteDiskTestUpdatedProject)
	}
}

// TestCbsRemoteDiskUpdatePrepaidRenew verifies that a disk_charge_prepaid
// change calls RenewRemoteDisk and nothing else.
func TestCbsRemoteDiskUpdatePrepaidRenew(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	var captured *cbsv20170312.RenewRemoteDiskRequest
	patches.ApplyMethodFunc(cbsClient, "RenewRemoteDisk", func(req *cbsv20170312.RenewRemoteDiskRequest) (*cbsv20170312.RenewRemoteDiskResponse, error) {
		captured = req

		return &cbsv20170312.RenewRemoteDiskResponse{Response: &cbsv20170312.RenewRemoteDiskResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cbsRemoteDiskTestModel()
	plannedModel.DiskChargePrepaid = types.ObjectValueMust(cbsRemoteDiskTestChargePrepaidAttrTypes(), map[string]attr.Value{
		"period":                types.Int64Value(2),
		"cur_instance_deadline": types.StringNull(),
		"renew_flag":            types.StringValue(cbsRemoteDiskTestAutoRenewFlag),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cbsRemoteDiskTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyRemoteDiskAttributes was called %d time(s) for a prepaid-only change", modifyCalls)
	}
	if captured == nil {
		t.Fatal("RenewRemoteDisk request is nil")
	}
	if captured.RemoteDiskId == nil || *captured.RemoteDiskId != cbsRemoteDiskTestId {
		t.Errorf("renew request remote_disk_id = %v, want %q", captured.RemoteDiskId, cbsRemoteDiskTestId)
	}
	if captured.DiskChargePrepaid == nil || captured.DiskChargePrepaid.Period == nil || *captured.DiskChargePrepaid.Period != 2 {
		t.Errorf("renew request disk_charge_prepaid = %v, want period 2", captured.DiskChargePrepaid)
	}
}

// TestCbsRemoteDiskUpdateNoChangeCallsNoWriteApi verifies that a plan with no
// attribute change calls no write API at all.
func TestCbsRemoteDiskUpdateNoChangeCallsNoWriteApi(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	renewCalls := 0
	patches.ApplyMethodFunc(cbsClient, "RenewRemoteDisk", func(req *cbsv20170312.RenewRemoteDiskRequest) (*cbsv20170312.RenewRemoteDiskResponse, error) {
		renewCalls++

		return nil, fmt.Errorf("the renew API must not be called")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cbsRemoteDiskTestModel()
	plannedModel.Placement = cbsRemoteDiskPlacementObject(cbsRemoteDiskTestZone, types.Int64Unknown())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsRemoteDiskTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cbsRemoteDiskTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 || renewCalls != 0 {
		t.Errorf("write APIs were called (modify=%d renew=%d) without any attribute change", modifyCalls, renewCalls)
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCbsRemoteDiskModel(t, got)
}

// TestCbsRemoteDiskDeleteSuccess verifies Delete detaches the disk, waits for
// the UNATTACHED state and then sends the terminate request.
func TestCbsRemoteDiskDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)

	var capturedDetach *cbsv20170312.DetachRemoteDisksRequest
	detachedCalled := false
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		capturedDetach = req
		detachedCalled = true

		return &cbsv20170312.DetachRemoteDisksResponse{Response: &cbsv20170312.DetachRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	describeCalls := 0
	terminateCalls := 0
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		describeCalls++
		item := cbsRemoteDiskTestItem()
		state := "ATTACHED"
		if detachedCalled {
			state = "UNATTACHED"
		}
		if terminateCalls > 0 {
			state = "TORECYCLE"
		}
		item.RemoteDiskState = cbsRemoteDiskStr(state)

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	var captured *cbsv20170312.TerminateRemoteDisksRequest
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		captured = req
		terminateCalls++

		return &cbsv20170312.TerminateRemoteDisksResponse{Response: &cbsv20170312.TerminateRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if capturedDetach == nil {
		t.Fatal("DetachRemoteDisks request is nil")
	}
	if capturedDetach.InstanceId == nil || *capturedDetach.InstanceId != cbsRemoteDiskTestInstanceId {
		t.Errorf("detach request instance_id = %v, want %q", capturedDetach.InstanceId, cbsRemoteDiskTestInstanceId)
	}
	if len(capturedDetach.RemoteDiskIds) != 1 || capturedDetach.RemoteDiskIds[0] == nil || *capturedDetach.RemoteDiskIds[0] != cbsRemoteDiskTestId {
		t.Errorf("detach request remote_disk_ids = %v, want [%q]", capturedDetach.RemoteDiskIds, cbsRemoteDiskTestId)
	}
	if describeCalls != 3 {
		t.Errorf("DescribeRemoteDisks was called %d time(s), want 3 (pre-delete check, UNATTACHED wait and TORECYCLE wait)", describeCalls)
	}

	if captured == nil {
		t.Fatal("TerminateRemoteDisks request is nil")
	}
	if len(captured.RemoteDiskIds) != 1 || captured.RemoteDiskIds[0] == nil || *captured.RemoteDiskIds[0] != cbsRemoteDiskTestId {
		t.Errorf("terminate request remote_disk_ids = %v, want [%q]", captured.RemoteDiskIds, cbsRemoteDiskTestId)
	}
	if terminateCalls != 2 {
		t.Errorf("TerminateRemoteDisks was called %d time(s) for a PREPAID disk, want 2", terminateCalls)
	}
}

// TestCbsRemoteDiskDeletePostpaidCallsTerminateOnce verifies a non-prepaid
// remote disk only calls TerminateRemoteDisks once.
func TestCbsRemoteDiskDeletePostpaidCallsTerminateOnce(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	detachedCalled := false
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		detachedCalled = true

		return &cbsv20170312.DetachRemoteDisksResponse{Response: &cbsv20170312.DetachRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		item := cbsRemoteDiskTestItem()
		state := "ATTACHED"
		if detachedCalled {
			state = "UNATTACHED"
		}
		item.RemoteDiskState = cbsRemoteDiskStr(state)

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	terminateCalls := 0
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		terminateCalls++

		return &cbsv20170312.TerminateRemoteDisksResponse{Response: &cbsv20170312.TerminateRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestModel()
	model.DiskChargeType = types.StringValue("POSTPAID_BY_HOUR")

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if terminateCalls != 1 {
		t.Errorf("TerminateRemoteDisks was called %d time(s) for a non-PREPAID disk, want 1", terminateCalls)
	}
}

// TestCbsRemoteDiskDeleteDetachApiError verifies a DetachRemoteDisks failure
// surfaces as an error and skips termination.
func TestCbsRemoteDiskDeleteDetachApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		attached := cbsRemoteDiskTestItem()
		attached.RemoteDiskState = cbsRemoteDiskStr("ATTACHED")

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{attached},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		return nil, fmt.Errorf("detach failed")
	})
	terminateCalls := 0
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		terminateCalls++

		return nil, fmt.Errorf("the terminate API must not be called when detach fails")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on a DetachRemoteDisks error")
	}
	if terminateCalls != 0 {
		t.Errorf("TerminateRemoteDisks was called %d time(s) after detach failed", terminateCalls)
	}
}

// TestCbsRemoteDiskDeleteApiError verifies API failures surface as errors.
func TestCbsRemoteDiskDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	detachedCalled := false
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		detachedCalled = true

		return &cbsv20170312.DetachRemoteDisksResponse{Response: &cbsv20170312.DetachRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		item := cbsRemoteDiskTestItem()
		state := "ATTACHED"
		if detachedCalled {
			state = "UNATTACHED"
		}
		item.RemoteDiskState = cbsRemoteDiskStr(state)

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		return nil, fmt.Errorf("terminate failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestCbsRemoteDiskReadPostpaidDoesNotBackfillPrepaid verifies the prepaid
// block is not injected into state for a non-prepaid disk.
func TestCbsRemoteDiskReadPostpaidDoesNotBackfillPrepaid(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		item := cbsRemoteDiskTestItem()
		item.DiskChargeType = cbsRemoteDiskStr("POSTPAID_BY_HOUR")

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestModel()
	model.DiskChargeType = types.StringValue("POSTPAID_BY_HOUR")
	model.DiskChargePrepaid = types.ObjectNull(cbsRemoteDiskTestChargePrepaidAttrTypes())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.DiskChargePrepaid.IsNull() {
		t.Errorf("disk_charge_prepaid = %v, want null for a POSTPAID_BY_HOUR disk", got.DiskChargePrepaid)
	}
}

// TestCbsRemoteDiskDeleteAlreadyUnattachedSkipsDetach verifies Delete does not
// call DetachRemoteDisks when the disk is already UNATTACHED.
func TestCbsRemoteDiskDeleteAlreadyUnattachedSkipsDetach(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	detachCalls := 0
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		detachCalls++

		return nil, fmt.Errorf("the detach API must not be called for an UNATTACHED disk")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		item := cbsRemoteDiskTestItem()
		item.RemoteDiskState = cbsRemoteDiskStr("UNATTACHED")

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	terminateCalls := 0
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		terminateCalls++

		return &cbsv20170312.TerminateRemoteDisksResponse{Response: &cbsv20170312.TerminateRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestModel()
	model.DiskChargeType = types.StringValue("POSTPAID_BY_HOUR")
	model.InstanceId = types.StringNull()

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if detachCalls != 0 {
		t.Errorf("DetachRemoteDisks was called %d time(s) for an UNATTACHED disk", detachCalls)
	}
	if terminateCalls != 1 {
		t.Errorf("TerminateRemoteDisks was called %d time(s), want 1", terminateCalls)
	}
}

// TestCbsRemoteDiskDeleteFromRecycle verifies a retried Delete on a disk
// already in TORECYCLE skips detach and only performs the final terminate.
func TestCbsRemoteDiskDeleteFromRecycle(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	detachCalls := 0
	patches.ApplyMethodFunc(cbsClient, "DetachRemoteDisks", func(req *cbsv20170312.DetachRemoteDisksRequest) (*cbsv20170312.DetachRemoteDisksResponse, error) {
		detachCalls++

		return nil, fmt.Errorf("the detach API must not be called for a TORECYCLE disk")
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		item := cbsRemoteDiskTestItem()
		item.RemoteDiskState = cbsRemoteDiskStr("TORECYCLE")

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{item},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	terminateCalls := 0
	patches.ApplyMethodFunc(cbsClient, "TerminateRemoteDisks", func(req *cbsv20170312.TerminateRemoteDisksRequest) (*cbsv20170312.TerminateRemoteDisksResponse, error) {
		terminateCalls++

		return &cbsv20170312.TerminateRemoteDisksResponse{Response: &cbsv20170312.TerminateRemoteDisksResponseParams{
			RequestId: cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsRemoteDiskTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if detachCalls != 0 {
		t.Errorf("DetachRemoteDisks was called %d time(s) for a TORECYCLE disk", detachCalls)
	}
	if terminateCalls != 1 {
		t.Errorf("TerminateRemoteDisks was called %d time(s) for a TORECYCLE disk, want 1", terminateCalls)
	}
}

// TestCbsRemoteDiskUpdateRemovePrepaidBlockFails verifies removing the
// disk_charge_prepaid block produces a clear error instead of a nil renewal.
func TestCbsRemoteDiskUpdateRemovePrepaidBlockFails(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	modifyCalls := 0
	patches.ApplyMethodFunc(cbsClient, "ModifyRemoteDiskAttributes", func(req *cbsv20170312.ModifyRemoteDiskAttributesRequest) (*cbsv20170312.ModifyRemoteDiskAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called when disk_charge_prepaid is removed")
	})
	renewCalls := 0
	patches.ApplyMethodFunc(cbsClient, "RenewRemoteDisk", func(req *cbsv20170312.RenewRemoteDiskRequest) (*cbsv20170312.RenewRemoteDiskResponse, error) {
		renewCalls++

		return nil, fmt.Errorf("the renew API must not be called with a removed prepaid block")
	})

	stateModel := cbsRemoteDiskTestModel()
	stateModel.DiskChargePrepaid = types.ObjectValueMust(cbsRemoteDiskTestChargePrepaidAttrTypes(), map[string]attr.Value{
		"period":                types.Int64Value(1),
		"cur_instance_deadline": types.StringNull(),
		"renew_flag":            types.StringValue(cbsRemoteDiskTestAutoRenewFlag),
	})
	planModel := cbsRemoteDiskTestModel()
	planModel.DiskName = types.StringValue("new-name")
	planModel.DiskChargePrepaid = types.ObjectNull(cbsRemoteDiskTestChargePrepaidAttrTypes())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planModel),
		State: ctx.state(t, stateModel),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail when disk_charge_prepaid is removed")
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyRemoteDiskAttributes was called %d time(s)", modifyCalls)
	}
	if renewCalls != 0 {
		t.Errorf("RenewRemoteDisk was called %d time(s)", renewCalls)
	}
}

// TestCbsRemoteDiskCreateUnknownRenewFlagAdoptsCloud verifies that an omitted
// Optional+Computed renew_flag (planned unknown) is resolved to a known state
// value after create.
func TestCbsRemoteDiskCreateUnknownRenewFlagAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsRemoteDiskTestContext(t)
	cbsClient := patchCbsRemoteDiskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "CreateRemoteDisks", func(req *cbsv20170312.CreateRemoteDisksRequest) (*cbsv20170312.CreateRemoteDisksResponse, error) {
		return &cbsv20170312.CreateRemoteDisksResponse{Response: &cbsv20170312.CreateRemoteDisksResponseParams{
			RemoteDiskIdSet: []*string{cbsRemoteDiskStr(cbsRemoteDiskTestId)},
			RequestId:       cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cbsClient, "DescribeRemoteDisks", func(req *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{cbsRemoteDiskTestItem()},
			RequestId:     cbsRemoteDiskStr("fake-request-id"),
		}}, nil
	})

	model := cbsRemoteDiskTestModel()
	model.DiskChargePrepaid = types.ObjectValueMust(cbsRemoteDiskTestChargePrepaidAttrTypes(), map[string]attr.Value{
		"period":                types.Int64Value(1),
		"cur_instance_deadline": types.StringNull(),
		"renew_flag":            types.StringUnknown(),
	})
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcbs.CbsRemoteDiskResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	renewFlagAttr, ok := got.DiskChargePrepaid.Attributes()["renew_flag"].(types.String)
	if !ok {
		t.Fatalf("disk_charge_prepaid.renew_flag has unexpected type %T", got.DiskChargePrepaid.Attributes()["renew_flag"])
	}
	if renewFlagAttr.IsUnknown() {
		t.Fatal("disk_charge_prepaid.renew_flag is still unknown in state")
	}
	if renewFlagAttr.ValueString() != cbsRemoteDiskTestAutoRenewFlag {
		t.Errorf("disk_charge_prepaid.renew_flag = %q, want %q", renewFlagAttr.ValueString(), cbsRemoteDiskTestAutoRenewFlag)
	}
}

// TestCbsRemoteDiskMetadata verifies the registered type name.
func TestCbsRemoteDiskMetadata(t *testing.T) {
	ctx := newCbsRemoteDiskTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_cbs_remote_disk" {
		t.Errorf("type name = %q, want %q", metadataResp.TypeName, "tencentcloud_cbs_remote_disk")
	}
}
