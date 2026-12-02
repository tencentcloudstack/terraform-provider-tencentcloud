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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albListenerTestId             = "lst-12345678"
	albListenerTestLoadBalancerId = "alb-12345678"
	albListenerTestCompositeId    = albListenerTestLoadBalancerId + "#" + albListenerTestId
	albListenerTestName           = "tf-example-listener"
	albListenerTestRenamedName    = "tf-example-listener-renamed"
	albListenerTestNormalizedName = "tf-example-listener-normalized"
	albListenerTestProtocol       = "HTTP"
	albListenerTestTargetGroupId  = "lbtg-12345678"
	albListenerTestTagKey         = "createdBy"
	albListenerTestTagValue       = "terraform"
	albListenerTestDriftedName    = "tf-example-listener-drifted"
)

func albListenerTestStr(v string) *string { return &v }

func albListenerTestInt64(v int64) *int64 { return &v }

func albListenerTestUint64(v uint64) *uint64 { return &v }

func albListenerTestBool(v bool) *bool { return &v }

// albListenerTestTargetGroupConfig builds the target_group_config object
// value used in plans and stub responses.
func albListenerTestTargetGroupConfig() types.Object {
	return types.ObjectValueMust(svalb.AlbListenerTargetGroupConfigAttrTypes(), map[string]attr.Value{
		"target_groups": types.ListValueMust(
			types.ObjectType{AttrTypes: svalb.AlbListenerTargetGroupAttrTypes()},
			[]attr.Value{
				types.ObjectValueMust(svalb.AlbListenerTargetGroupAttrTypes(), map[string]attr.Value{
					"target_group_id": types.StringValue(albListenerTestTargetGroupId),
					"weight":          types.Int64Value(10),
				}),
			},
		),
		"target_group_sticky_session": types.ObjectNull(svalb.AlbListenerTargetGroupStickySessionAttrTypes()),
	})
}

// albListenerTestItem builds the DescribeListenerDetail response item with
// the nominal (non-drifted) cloud values.
func albListenerTestItem() *albv20251030.DescribeListenerDetailResponseParams {
	return &albv20251030.DescribeListenerDetailResponseParams{
		LoadBalancerId:   albListenerTestStr(albListenerTestLoadBalancerId),
		ListenerId:       albListenerTestStr(albListenerTestId),
		ListenerName:     albListenerTestStr(albListenerTestName),
		ListenerProtocol: albListenerTestStr(albListenerTestProtocol),
		ListenerPort:     albListenerTestUint64(80),
		ListenerStatus:   albListenerTestStr("Active"),
		DefaultActions: []*albv20251030.DefaultAction{
			{
				Type: albListenerTestStr("FORWARD_TO_TARGET_GROUP"),
				TargetGroupConfig: &albv20251030.TargetGroupConfig{
					TargetGroups: []*albv20251030.TargetGroupTuple{
						{
							TargetGroupId: albListenerTestStr(albListenerTestTargetGroupId),
							Weight:        albListenerTestInt64(10),
						},
					},
					TargetGroupStickySession: &albv20251030.TargetGroupStickySession{
						Enabled: albListenerTestBool(false),
						Timeout: albListenerTestInt64(1000),
					},
				},
			},
		},
		GzipEnabled:    albListenerTestBool(true),
		Http2Enabled:   albListenerTestBool(false),
		IdleTimeout:    albListenerTestUint64(15),
		RequestTimeout: albListenerTestUint64(60),
		CaEnabled:      albListenerTestBool(false),
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albListenerTestStr(albListenerTestTagKey),
				TagValue: albListenerTestStr(albListenerTestTagValue),
			},
		},
	}
}

// albListenerTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an EXPLICIT typed null value — a raw zero value
// breaks tfsdk Plan/State reflection.
func albListenerTestModel() svalb.AlbListenerResourceModel {
	return svalb.AlbListenerResourceModel{
		Id:             types.StringValue(albListenerTestCompositeId),
		LoadBalancerId: types.StringValue(albListenerTestLoadBalancerId),

		ListenerName:     types.StringValue(albListenerTestName),
		ListenerProtocol: types.StringValue(albListenerTestProtocol),
		ListenerPort:     types.Int64Value(80),
		DefaultActions: types.ListValueMust(
			types.ObjectType{AttrTypes: svalb.AlbListenerDefaultActionAttrTypes()},
			[]attr.Value{
				types.ObjectValueMust(svalb.AlbListenerDefaultActionAttrTypes(), map[string]attr.Value{
					"type":                types.StringValue("FORWARD_TO_TARGET_GROUP"),
					"target_group_config": albListenerTestTargetGroupConfig(),
				}),
			},
		),
		CertificateIds:    types.ListNull(types.StringType),
		CaCertificateIds:  types.ListNull(types.StringType),
		CaEnabled:         types.BoolNull(),
		SecurityPolicyId:  types.StringNull(),
		GzipEnabled:       types.BoolValue(true),
		Http2Enabled:      types.BoolValue(false),
		IdleTimeout:       types.Int64Value(15),
		RequestTimeout:    types.Int64Value(60),
		XForwardedForConf: types.ObjectNull(svalb.AlbListenerXForwardedForConfigAttrTypes()),
		Tags: types.SetValueMust(
			types.ObjectType{AttrTypes: map[string]attr.Type{
				"tag_key":   types.StringType,
				"tag_value": types.StringType,
			}},
			[]attr.Value{
				types.ObjectValueMust(map[string]attr.Type{
					"tag_key":   types.StringType,
					"tag_value": types.StringType,
				}, map[string]attr.Value{
					"tag_key":   types.StringValue(albListenerTestTagKey),
					"tag_value": types.StringValue(albListenerTestTagValue),
				}),
			},
		),
	}
}

// assertAlbListenerModel asserts every model field against the nominal
// (non-drifted) cloud values.
func assertAlbListenerModel(t *testing.T, m svalb.AlbListenerResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albListenerTestCompositeId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albListenerTestCompositeId)
	}
	if m.LoadBalancerId.ValueString() != albListenerTestLoadBalancerId {
		t.Errorf("load_balancer_id = %q, want %q", m.LoadBalancerId.ValueString(), albListenerTestLoadBalancerId)
	}
	if m.ListenerName.ValueString() != albListenerTestName {
		t.Errorf("listener_name = %q, want %q", m.ListenerName.ValueString(), albListenerTestName)
	}
	if m.ListenerPort.ValueInt64() != 80 {
		t.Errorf("listener_port = %d, want 80", m.ListenerPort.ValueInt64())
	}
	if m.IdleTimeout.ValueInt64() != 15 {
		t.Errorf("idle_timeout = %d, want 15", m.IdleTimeout.ValueInt64())
	}
	if m.RequestTimeout.ValueInt64() != 60 {
		t.Errorf("request_timeout = %d, want 60", m.RequestTimeout.ValueInt64())
	}
	if !m.GzipEnabled.ValueBool() {
		t.Error("gzip_enabled = false, want true")
	}

	if len(m.DefaultActions.Elements()) != 1 {
		t.Fatalf("default_actions has %d element(s), want 1", len(m.DefaultActions.Elements()))
	}
	action, ok := m.DefaultActions.Elements()[0].(types.Object)
	if !ok {
		t.Fatal("default_actions element is not an object")
	}
	var actionStruct struct {
		Type              types.String `tfsdk:"type"`
		TargetGroupConfig types.Object `tfsdk:"target_group_config"`
	}
	if diags := action.As(context.Background(), &actionStruct, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("default_actions element: %v", diags.Errors())
	}
	if actionStruct.Type.ValueString() != "FORWARD_TO_TARGET_GROUP" {
		t.Errorf("default_actions type = %q, want FORWARD_TO_TARGET_GROUP", actionStruct.Type.ValueString())
	}
	var configStruct struct {
		TargetGroups             types.List   `tfsdk:"target_groups"`
		TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
	}
	if diags := actionStruct.TargetGroupConfig.As(context.Background(), &configStruct, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("target_group_config: %v", diags.Errors())
	}
	if len(configStruct.TargetGroups.Elements()) != 1 {
		t.Fatalf("target_groups has %d element(s), want 1", len(configStruct.TargetGroups.Elements()))
	}

	if len(m.Tags.Elements()) != 1 {
		t.Fatalf("tags has %d element(s), want 1", len(m.Tags.Elements()))
	}
}

// patchAlbListenerSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next (two-level mode).
func patchAlbListenerSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// albListenerTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type albListenerTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbListenerTestContext(t *testing.T) *albListenerTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbListenerResource()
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

	return &albListenerTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albListenerTestContext) plan(t *testing.T, m svalb.AlbListenerResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albListenerTestContext) state(t *testing.T, m svalb.AlbListenerResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestAlbListenerCreateSuccess verifies that Create sends all request
// fields, records the composite id and refreshes the state from the read-back.
func TestAlbListenerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateListenerRequest
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(req context.Context, r *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		captured = r

		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			ListenerId: albListenerTestStr(albListenerTestId),
			RequestId:  albListenerTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		if r.ListenerId == nil || *r.ListenerId != albListenerTestId {
			t.Errorf("read request listener_id = %v, want %q", r.ListenerId, albListenerTestId)
		}
		if r.LoadBalancerId == nil || *r.LoadBalancerId != albListenerTestLoadBalancerId {
			t.Errorf("read request load_balancer_id = %v, want %q", r.LoadBalancerId, albListenerTestLoadBalancerId)
		}

		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateListener request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("create request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
	if captured.ListenerProtocol == nil || *captured.ListenerProtocol != albListenerTestProtocol {
		t.Errorf("create request listener_protocol = %v, want %q", captured.ListenerProtocol, albListenerTestProtocol)
	}
	if captured.ListenerPort == nil || *captured.ListenerPort != 80 {
		t.Errorf("create request listener_port = %v, want 80", captured.ListenerPort)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestName {
		t.Errorf("create request listener_name = %v, want %q", captured.ListenerName, albListenerTestName)
	}
	if captured.GzipEnabled == nil || !*captured.GzipEnabled {
		t.Error("create request gzip_enabled = nil/false, want true")
	}
	if captured.IdleTimeout == nil || *captured.IdleTimeout != 15 {
		t.Errorf("create request idle_timeout = %v, want 15", captured.IdleTimeout)
	}
	if len(captured.DefaultActions) != 1 || captured.DefaultActions[0].TargetGroupConfig == nil || len(captured.DefaultActions[0].TargetGroupConfig.TargetGroups) != 1 {
		t.Fatalf("create request default_actions = %+v, want one action with one target group", captured.DefaultActions)
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albListenerTestTagKey {
		t.Errorf("create request tags = %+v, want one %q tag", captured.Tags, albListenerTestTagKey)
	}

	var got svalb.AlbListenerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbListenerModel(t, got)
}

// TestAlbListenerCreateEmptyId verifies that Create fails loudly when the
// API returns no listener id.
func TestAlbListenerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(req context.Context, r *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			RequestId: albListenerTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albListenerTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty listener id")
	}
}

// TestAlbListenerCreateApiError verifies API failures surface as errors.
func TestAlbListenerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(req context.Context, r *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albListenerTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbListenerReadSuccess verifies Read refreshes all leaf fields.
func TestAlbListenerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbListenerModel(t, got)
}

// TestAlbListenerReadDetectsDrift verifies a user-configurable attribute is
// refreshed from the cloud: the state holds the nominal name, the cloud now
// answers the drifted name, and Read must record the cloud value.
func TestAlbListenerReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		drifted := albListenerTestItem()
		drifted.ListenerName = albListenerTestStr(albListenerTestDriftedName)

		return &albv20251030.DescribeListenerDetailResponse{Response: drifted}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ListenerName.ValueString() != albListenerTestDriftedName {
		t.Errorf("listener_name = %q, want the cloud value %q", got.ListenerName.ValueString(), albListenerTestDriftedName)
	}
}

// TestAlbListenerReadNotFound verifies that a confirmed not-found drops the
// resource from state.
func TestAlbListenerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: &albv20251030.DescribeListenerDetailResponseParams{
			RequestId: albListenerTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albListenerTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the listener is confirmed gone")
	}
}

// TestAlbListenerUpdateSuccess verifies Update sends the PLANNED values to
// the modify request and records the POST-update cloud state from the
// read-back — not the plan.
func TestAlbListenerUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyListenerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(req context.Context, r *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		captured = r

		return &albv20251030.ModifyListenerAttributesResponse{Response: &albv20251030.ModifyListenerAttributesResponseParams{
			RequestId: albListenerTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		normalized := albListenerTestItem()
		normalized.ListenerName = albListenerTestStr(albListenerTestNormalizedName)

		return &albv20251030.DescribeListenerDetailResponse{Response: normalized}, nil
	})

	plannedModel := albListenerTestModel()
	plannedModel.ListenerName = types.StringValue(albListenerTestRenamedName)
	plannedModel.IdleTimeout = types.Int64Value(30)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albListenerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyListenerAttributes request is nil")
	}
	if captured.ListenerId == nil || *captured.ListenerId != albListenerTestId {
		t.Errorf("update request listener_id = %v, want %q", captured.ListenerId, albListenerTestId)
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("update request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestRenamedName {
		t.Errorf("update request listener_name = %v, want the planned %q", captured.ListenerName, albListenerTestRenamedName)
	}
	if captured.IdleTimeout == nil || *captured.IdleTimeout != 30 {
		t.Errorf("update request idle_timeout = %v, want the planned 30", captured.IdleTimeout)
	}

	var got svalb.AlbListenerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albListenerTestCompositeId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albListenerTestCompositeId)
	}
	if got.ListenerName.ValueString() != albListenerTestNormalizedName {
		t.Errorf("listener_name = %q, want the read-back cloud value %q", got.ListenerName.ValueString(), albListenerTestNormalizedName)
	}
}

// TestAlbListenerUpdateNoAttributeChange verifies that a plan differing from
// the state in NO attribute the modify API covers calls NO write API. The
// read-back still runs.
func TestAlbListenerUpdateNoAttributeChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(req context.Context, r *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(req context.Context, r *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestItem()}, nil
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albListenerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, albListenerTestModel()),
			State: ctx.state(t, albListenerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyListenerAttributes was called %d time(s) with no attribute change", modifyCalls)
	}

	var got svalb.AlbListenerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbListenerModel(t, got)
}

// TestAlbListenerDeleteSuccess verifies Delete sends the delete request with
// the tracked ids.
func TestAlbListenerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteListenerRequest
	patches.ApplyMethodFunc(albClient, "DeleteListenerWithContext", func(req context.Context, r *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		captured = r

		return &albv20251030.DeleteListenerResponse{Response: &albv20251030.DeleteListenerResponseParams{
			RequestId: albListenerTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albListenerTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteListener request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancerId {
		t.Errorf("delete request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancerId)
	}
	if len(captured.ListenerIds) != 1 || captured.ListenerIds[0] == nil || *captured.ListenerIds[0] != albListenerTestId {
		t.Errorf("delete request listener_ids = %v, want [%q]", captured.ListenerIds, albListenerTestId)
	}
}
