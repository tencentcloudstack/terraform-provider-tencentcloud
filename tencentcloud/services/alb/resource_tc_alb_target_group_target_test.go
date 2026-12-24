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

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albTargetGroupTargetTestTargetGroupId = "lbtg-12345678"
	albTargetGroupTargetTestTargetIp      = "10.0.1.10"
	albTargetGroupTargetTestTargetId      = "ins-12345678"
	albTargetGroupTargetTestPort          = uint64(80)
	albTargetGroupTargetTestWeight        = int64(30)
	albTargetGroupTargetTestNewWeight     = int64(50)
	albTargetGroupTargetTestId            = "lbtg-12345678#10.0.1.10#80"
	albTargetGroupTargetTestRequestId     = "fake-request-id"
)

// albTargetGroupTargetStr returns a pointer to the given string.
func albTargetGroupTargetStr(v string) *string { return &v }

// albTargetGroupTargetUint64 returns a pointer to the given uint64.
func albTargetGroupTargetUint64(v uint64) *uint64 { return &v }

// albTargetGroupTargetTestItem builds the DescribeTargetGroupTargets response
// item of the tracked target.
func albTargetGroupTargetTestItem(weight uint64) *albv20251030.TargetOutput {
	return &albv20251030.TargetOutput{
		Port:     albTargetGroupTargetUint64(albTargetGroupTargetTestPort),
		TargetId: albTargetGroupTargetStr(albTargetGroupTargetTestTargetId),
		TargetIp: albTargetGroupTargetStr(albTargetGroupTargetTestTargetIp),
		Weight:   albTargetGroupTargetUint64(weight),
	}
}

// albTargetGroupTargetTimeoutsAttrTypes mirrors the attribute types of the
// timeouts block declared by the resource schema.
func albTargetGroupTargetTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albTargetGroupTargetTestModel builds the terraform model used for
// plan/state. The wait-path cases pass second-scale short user values for the
// timeouts block.
func albTargetGroupTargetTestModel() svallb.AlbTargetGroupTargetResourceModel {
	return svallb.AlbTargetGroupTargetResourceModel{
		Id:            types.StringValue(albTargetGroupTargetTestId),
		TargetGroupId: types.StringValue(albTargetGroupTargetTestTargetGroupId),
		TargetIp:      types.StringValue(albTargetGroupTargetTestTargetIp),
		Port:          types.Int64Value(int64(albTargetGroupTargetTestPort)),
		Weight:        types.Int64Value(albTargetGroupTargetTestWeight),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			albTargetGroupTargetTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// assertAlbTargetGroupTargetModel asserts the identity and the configurable
// attributes of the tracked target.
func assertAlbTargetGroupTargetModel(t *testing.T, m svallb.AlbTargetGroupTargetResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albTargetGroupTargetTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albTargetGroupTargetTestId)
	}
	if m.TargetGroupId.ValueString() != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("target_group_id = %q, want %q", m.TargetGroupId.ValueString(), albTargetGroupTargetTestTargetGroupId)
	}
	if m.TargetIp.ValueString() != albTargetGroupTargetTestTargetIp {
		t.Errorf("target_ip = %q, want %q", m.TargetIp.ValueString(), albTargetGroupTargetTestTargetIp)
	}
	if m.Port.ValueInt64() != int64(albTargetGroupTargetTestPort) {
		t.Errorf("port = %d, want %d", m.Port.ValueInt64(), albTargetGroupTargetTestPort)
	}
}

// patchAlbTargetGroupTargetSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level mode).
func patchAlbTargetGroupTargetSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbTargetGroupTargetJobStatus stubs the DescribeAsyncJobs polling API
// with a fixed job status. A wait case whose stub reports the terminal state
// on the first call finishes immediately; a stub that never reports it ends at
// the short user timeout instead of the minute-scale default.
func stubAlbTargetGroupTargetJobStatus(patches *gomonkey.Patches, albClient *albv20251030.Client, status string) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{{
				ApiName:   albTargetGroupTargetStr("AddTargetsToTargetGroup"),
				RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
				Status:    albTargetGroupTargetStr(status),
			}},
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})
}

// stubAlbTargetGroupTargetTargets stubs the DescribeTargetGroupTargets list
// API with the given targets.
func stubAlbTargetGroupTargetTargets(patches *gomonkey.Patches, albClient *albv20251030.Client, targets ...*albv20251030.TargetOutput) {
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargetsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
			Targets:   targets,
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})
}

// stubAlbTargetGroupTargetAdd stubs the add API, capturing the request.
func stubAlbTargetGroupTargetAdd(patches *gomonkey.Patches, albClient *albv20251030.Client, captured **albv20251030.AddTargetsToTargetGroupRequest) {
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroupWithContext", func(_ context.Context, req *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		*captured = req

		return &albv20251030.AddTargetsToTargetGroupResponse{Response: &albv20251030.AddTargetsToTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})
}

// stubAlbTargetGroupTargetModify stubs the modify API, capturing the request.
func stubAlbTargetGroupTargetModify(patches *gomonkey.Patches, albClient *albv20251030.Client, captured **albv20251030.ModifyTargetsInTargetGroupRequest) {
	patches.ApplyMethodFunc(albClient, "ModifyTargetsInTargetGroupWithContext", func(_ context.Context, req *albv20251030.ModifyTargetsInTargetGroupRequest) (*albv20251030.ModifyTargetsInTargetGroupResponse, error) {
		*captured = req

		return &albv20251030.ModifyTargetsInTargetGroupResponse{Response: &albv20251030.ModifyTargetsInTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})
}

// stubAlbTargetGroupTargetRemove stubs the remove API, capturing the request.
func stubAlbTargetGroupTargetRemove(patches *gomonkey.Patches, albClient *albv20251030.Client, captured **albv20251030.RemoveTargetsFromTargetGroupRequest) {
	patches.ApplyMethodFunc(albClient, "RemoveTargetsFromTargetGroupWithContext", func(_ context.Context, req *albv20251030.RemoveTargetsFromTargetGroupRequest) (*albv20251030.RemoveTargetsFromTargetGroupResponse, error) {
		*captured = req

		return &albv20251030.RemoveTargetsFromTargetGroupResponse{Response: &albv20251030.RemoveTargetsFromTargetGroupResponseParams{
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})
}

// albTargetGroupTargetTestContext wires the resource to a configured client;
// the SDK client methods are stubbed per test case.
type albTargetGroupTargetTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbTargetGroupTargetTestContext(t *testing.T) *albTargetGroupTargetTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svallb.NewAlbTargetGroupTargetResource()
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

	return &albTargetGroupTargetTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albTargetGroupTargetTestContext) plan(t *testing.T, m svallb.AlbTargetGroupTargetResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albTargetGroupTargetTestContext) state(t *testing.T, m svallb.AlbTargetGroupTargetResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestAlbTargetGroupTargetMetadata verifies the registered type name.
func TestAlbTargetGroupTargetMetadata(t *testing.T) {
	ctx := newAlbTargetGroupTargetTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_target_group_target" {
		t.Errorf("type name = %q, want tencentcloud_alb_target_group_target", metadataResp.TypeName)
	}
}

// TestAlbTargetGroupTargetCreateSuccess verifies that Create sends the
// addressing fields and the planned weight, waits for the async job and keeps
// the KNOWN planned weight verbatim (the cloud answers a different value).
func TestAlbTargetGroupTargetCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.AddTargetsToTargetGroupRequest
	stubAlbTargetGroupTargetAdd(patches, albClient, &captured)
	stubAlbTargetGroupTargetJobStatus(patches, albClient, "Succeeded")
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(70))

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddTargetsToTargetGroup request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("create request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}
	if len(captured.Targets) != 1 || captured.Targets[0] == nil {
		t.Fatalf("create request targets = %v, want exactly one", captured.Targets)
	}
	if captured.Targets[0].TargetIp == nil || *captured.Targets[0].TargetIp != albTargetGroupTargetTestTargetIp {
		t.Errorf("create request target_ip = %v, want %q", captured.Targets[0].TargetIp, albTargetGroupTargetTestTargetIp)
	}
	if captured.Targets[0].Port == nil || *captured.Targets[0].Port != albTargetGroupTargetTestPort {
		t.Errorf("create request port = %v, want %d", captured.Targets[0].Port, albTargetGroupTargetTestPort)
	}
	if captured.Targets[0].Weight == nil || *captured.Targets[0].Weight != uint64(albTargetGroupTargetTestWeight) {
		t.Errorf("create request weight = %v, want %d", captured.Targets[0].Weight, albTargetGroupTargetTestWeight)
	}
	if captured.DryRun != nil {
		t.Errorf("create request dry_run = %v, want not sent (preview flag)", captured.DryRun)
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupTargetModel(t, got)
	if got.Weight.ValueInt64() != albTargetGroupTargetTestWeight {
		t.Errorf("weight = %d, want the planned value %d (never the diverging cloud value)", got.Weight.ValueInt64(), albTargetGroupTargetTestWeight)
	}
}

// TestAlbTargetGroupTargetCreateOmittedWeightAdoptsCloud verifies the
// Optional+Computed shape of weight: when the config omits it the plan is
// unknown, the create request carries none, and the state adopts the cloud
// value — an unknown value never reaches the state.
func TestAlbTargetGroupTargetCreateOmittedWeightAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.AddTargetsToTargetGroupRequest
	stubAlbTargetGroupTargetAdd(patches, albClient, &captured)
	stubAlbTargetGroupTargetJobStatus(patches, albClient, "Succeeded")
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(70))

	model := albTargetGroupTargetTestModel()
	model.Weight = types.Int64Unknown()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddTargetsToTargetGroup request is nil")
	}
	if captured.Targets[0].Weight != nil {
		t.Errorf("create request weight = %v, want not sent (omitted from the config)", captured.Targets[0].Weight)
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Weight.ValueInt64() != 70 {
		t.Errorf("weight = %d, want the cloud value 70 (planned unknown)", got.Weight.ValueInt64())
	}
}

// TestAlbTargetGroupTargetCreateEmptyRequestId verifies that Create fails
// loudly when the add API answers no RequestId (the async job cannot be
// tracked).
func TestAlbTargetGroupTargetCreateEmptyRequestId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroupWithContext", func(_ context.Context, req *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		return &albv20251030.AddTargetsToTargetGroupResponse{Response: &albv20251030.AddTargetsToTargetGroupResponseParams{}}, nil
	})

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the add API returns an empty request id")
	}
}

// TestAlbTargetGroupTargetCreateApiError verifies API failures surface as
// error diagnostics.
func TestAlbTargetGroupTargetCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AddTargetsToTargetGroupWithContext", func(_ context.Context, req *albv20251030.AddTargetsToTargetGroupRequest) (*albv20251030.AddTargetsToTargetGroupResponse, error) {
		return nil, fmt.Errorf("add failed")
	})

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbTargetGroupTargetCreateWaitTimeout verifies that a job which never
// reaches its terminal state ends the apply with an error once the short user
// timeout elapses.
func TestAlbTargetGroupTargetCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.AddTargetsToTargetGroupRequest
	stubAlbTargetGroupTargetAdd(patches, albClient, &captured)
	stubAlbTargetGroupTargetJobStatus(patches, albClient, "Processing")

	model := albTargetGroupTargetTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the job never reaches its terminal state")
	}
}

// TestAlbTargetGroupTargetReadSuccess verifies Read refreshes the model from
// the cloud answer.
func TestAlbTargetGroupTargetReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var gotTargetGroupId string
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargetsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		if req.TargetGroupId == nil || *req.TargetGroupId == "" {
			t.Errorf("expected the target group id to be passed")
		} else {
			gotTargetGroupId = *req.TargetGroupId
		}

		return &albv20251030.DescribeTargetGroupTargetsResponse{Response: &albv20251030.DescribeTargetGroupTargetsResponseParams{
			Targets:   []*albv20251030.TargetOutput{albTargetGroupTargetTestItem(70)},
			RequestId: albTargetGroupTargetStr(albTargetGroupTargetTestRequestId),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("DescribeTargetGroupTargets called with %q, want %q", gotTargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupTargetModel(t, got)
}

// TestAlbTargetGroupTargetReadDetectsWeightDrift verifies the weight is
// refreshed from the cloud: the state holds 30, the cloud now answers 70, and
// Read must record the cloud value so a change made outside Terraform shows
// up in the next plan.
func TestAlbTargetGroupTargetReadDetectsWeightDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(70))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Weight.ValueInt64() != 70 {
		t.Errorf("weight = %d, want the cloud value 70", got.Weight.ValueInt64())
	}
}

// TestAlbTargetGroupTargetReadMatchesTargetId verifies the id matching
// accepts the cloud-reported TargetId in the second segment (an import may
// use the instance id).
func TestAlbTargetGroupTargetReadMatchesTargetId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(uint64(albTargetGroupTargetTestWeight)))

	model := albTargetGroupTargetTestModel()
	model.Id = types.StringValue(albTargetGroupTargetTestTargetGroupId + "#" + albTargetGroupTargetTestTargetId + "#80")
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// target_ip is refreshed from the cloud answer so the state converges on
	// the registered IP even when the id carried the instance id.
	if got.TargetIp.ValueString() != albTargetGroupTargetTestTargetIp {
		t.Errorf("target_ip = %q, want the cloud value %q", got.TargetIp.ValueString(), albTargetGroupTargetTestTargetIp)
	}
}

// TestAlbTargetGroupTargetReadNotFound verifies that a describe list without
// the tracked target drops the resource from state (confirmed not-found).
func TestAlbTargetGroupTargetReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	stubAlbTargetGroupTargetTargets(patches, albClient)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the target is confirmed gone")
	}
}

// TestAlbTargetGroupTargetReadApiError verifies a transport failure surfaces
// as an error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it).
func TestAlbTargetGroupTargetReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupTargetsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupTargetsRequest) (*albv20251030.DescribeTargetGroupTargetsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestAlbTargetGroupTargetUpdateSuccess verifies Update sends the planned
// weight to the modify request, waits for the job and keeps every KNOWN
// planned value verbatim.
func TestAlbTargetGroupTargetUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyTargetsInTargetGroupRequest
	stubAlbTargetGroupTargetModify(patches, albClient, &captured)
	stubAlbTargetGroupTargetJobStatus(patches, albClient, "Succeeded")
	// the cloud echoes a weight that differs from the plan: a KNOWN planned
	// value must still be written back verbatim
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(70))

	plannedModel := albTargetGroupTargetTestModel()
	plannedModel.Weight = types.Int64Value(albTargetGroupTargetTestNewWeight)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albTargetGroupTargetTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyTargetsInTargetGroup request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("update request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}
	if len(captured.Targets) != 1 || captured.Targets[0] == nil {
		t.Fatalf("update request targets = %v, want exactly one", captured.Targets)
	}
	if captured.Targets[0].TargetIp == nil || *captured.Targets[0].TargetIp != albTargetGroupTargetTestTargetIp {
		t.Errorf("update request target_ip = %v, want %q", captured.Targets[0].TargetIp, albTargetGroupTargetTestTargetIp)
	}
	if captured.Targets[0].Port == nil || *captured.Targets[0].Port != albTargetGroupTargetTestPort {
		t.Errorf("update request port = %v, want %d", captured.Targets[0].Port, albTargetGroupTargetTestPort)
	}
	if captured.Targets[0].Weight == nil || *captured.Targets[0].Weight != uint64(albTargetGroupTargetTestNewWeight) {
		t.Errorf("update request weight = %v, want the planned %d", captured.Targets[0].Weight, albTargetGroupTargetTestNewWeight)
	}
	if captured.DryRun != nil {
		t.Errorf("update request dry_run = %v, want not sent (preview flag)", captured.DryRun)
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albTargetGroupTargetTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albTargetGroupTargetTestId)
	}
	if got.Weight.ValueInt64() != albTargetGroupTargetTestNewWeight {
		t.Errorf("weight = %d, want the planned value %d (never the diverging cloud value)", got.Weight.ValueInt64(), albTargetGroupTargetTestNewWeight)
	}
}

// TestAlbTargetGroupTargetUpdateTimeoutsOnly verifies that a plan differing
// from the state in the `timeouts` block alone calls NO write API: no
// attribute the modify API covers changed. The read-back still runs and the
// new timeouts are persisted.
func TestAlbTargetGroupTargetUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyTargetsInTargetGroupWithContext", func(_ context.Context, req *albv20251030.ModifyTargetsInTargetGroupRequest) (*albv20251030.ModifyTargetsInTargetGroupResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubAlbTargetGroupTargetTargets(patches, albClient, albTargetGroupTargetTestItem(uint64(albTargetGroupTargetTestWeight)))

	plannedModel := albTargetGroupTargetTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albTargetGroupTargetTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albTargetGroupTargetTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albTargetGroupTargetTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyTargetsInTargetGroup was called %d time(s) for a timeouts-only change", modifyCalls)
	}

	var got svallb.AlbTargetGroupTargetResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupTargetModel(t, got)
}

// TestAlbTargetGroupTargetDeleteSuccess verifies Delete sends the remove
// request with the tracked addressing values and waits for the job.
func TestAlbTargetGroupTargetDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTargetTestContext(t)
	albClient := patchAlbTargetGroupTargetSdkClient(patches, ctx.client)

	var captured *albv20251030.RemoveTargetsFromTargetGroupRequest
	stubAlbTargetGroupTargetRemove(patches, albClient, &captured)
	stubAlbTargetGroupTargetJobStatus(patches, albClient, "Succeeded")

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albTargetGroupTargetTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("RemoveTargetsFromTargetGroup request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTargetTestTargetGroupId {
		t.Errorf("delete request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTargetTestTargetGroupId)
	}
	if len(captured.Targets) != 1 || captured.Targets[0] == nil {
		t.Fatalf("delete request targets = %v, want exactly one", captured.Targets)
	}
	if captured.Targets[0].TargetIp == nil || *captured.Targets[0].TargetIp != albTargetGroupTargetTestTargetIp {
		t.Errorf("delete request target_ip = %v, want %q", captured.Targets[0].TargetIp, albTargetGroupTargetTestTargetIp)
	}
	if captured.Targets[0].Port == nil || *captured.Targets[0].Port != albTargetGroupTargetTestPort {
		t.Errorf("delete request port = %v, want %d", captured.Targets[0].Port, albTargetGroupTargetTestPort)
	}
}
