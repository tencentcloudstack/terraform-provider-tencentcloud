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
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albListenerTestId            = "lst-12345678"
	albListenerTestLoadBalancer  = "alb-12345678"
	albListenerTestCompositeId   = "alb-12345678#lst-12345678"
	albListenerTestName          = "tf-example-listener"
	albListenerTestRenamedName   = "tf-example-listener-renamed"
	albListenerTestNormalized    = "tf-example-listener-normalized"
	albListenerTestProtocol      = "HTTP"
	albListenerTestPort          = int64(80)
	albListenerTestActionType    = "Forward"
	albListenerTestTargetGroupId = "lbtg-12345678"
	albListenerTestCertificateId = "cert-12345678"
	albListenerTestTagKey        = "createdBy"
	albListenerTestTagValue      = "terraform"
	albListenerTestXffMode       = "append"
	albListenerTestRequest       = "fake-request-id"
)

// albListenerTestWeight is a variable because the cloud stub takes its
// address.
var albListenerTestWeight int64 = 10

// albListenerStr returns a pointer to the given string.
func albListenerStr(v string) *string { return &v }

// albListenerUint returns a pointer to the given uint64.
func albListenerUint(v uint64) *uint64 { return &v }

// albListenerTestTagAttrTypes mirrors the tags element object type.
func albListenerTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albListenerTestTargetGroupTupleAttrTypes mirrors the target_groups element
// object type.
func albListenerTestTargetGroupTupleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}
}

// albListenerTestStickySessionAttrTypes mirrors the
// target_group_sticky_session object type.
func albListenerTestStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}
}

// albListenerTestTargetGroupConfigAttrTypes mirrors the target_group_config
// object type.
func albListenerTestTargetGroupConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_groups":               types.ListType{ElemType: types.ObjectType{AttrTypes: albListenerTestTargetGroupTupleAttrTypes()}},
		"target_group_sticky_session": types.ObjectType{AttrTypes: albListenerTestStickySessionAttrTypes()},
	}
}

// albListenerTestDefaultActionAttrTypes mirrors the default_actions element
// object type.
func albListenerTestDefaultActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_config": types.ObjectType{AttrTypes: albListenerTestTargetGroupConfigAttrTypes()},
		"type":                types.StringType,
	}
}

// albListenerTestXForwardedForConfigAttrTypes mirrors the
// x_forwarded_for_config object type.
func albListenerTestXForwardedForConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"x_forwarded_for_alb_id_enabled":          types.BoolType,
		"x_forwarded_for_client_src_port_enabled": types.BoolType,
		"x_forwarded_for_host_enabled":            types.BoolType,
		"x_forwarded_for_mode":                    types.StringType,
		"x_forwarded_for_port_enabled":            types.BoolType,
		"x_forwarded_for_proto_enabled":           types.BoolType,
		"x_tencent_client_idn_enabled":            types.BoolType,
		"x_tencent_client_sdn_enabled":            types.BoolType,
		"x_tencent_client_serial_enabled":         types.BoolType,
		"x_tencent_client_verify_enabled":         types.BoolType,
	}
}

// albListenerTestTimeoutsAttrTypes mirrors the timeouts block attributes
// declared by the resource schema.
func albListenerTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albListenerTestDefaultActions builds the default_actions list value. The
// weight leaf is unknown, mirroring what the framework plans for an omitted
// Optional+Computed leaf inside a configured object.
func albListenerTestDefaultActions() types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: albListenerTestDefaultActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albListenerTestDefaultActionAttrTypes(), map[string]attr.Value{
			"target_group_config": types.ObjectValueMust(albListenerTestTargetGroupConfigAttrTypes(), map[string]attr.Value{
				"target_groups": types.ListValueMust(types.ObjectType{AttrTypes: albListenerTestTargetGroupTupleAttrTypes()}, []attr.Value{
					types.ObjectValueMust(albListenerTestTargetGroupTupleAttrTypes(), map[string]attr.Value{
						"target_group_id": types.StringValue(albListenerTestTargetGroupId),
						"weight":          types.Int64Unknown(),
					}),
				}),
				"target_group_sticky_session": types.ObjectNull(albListenerTestStickySessionAttrTypes()),
			}),
			"type": types.StringValue(albListenerTestActionType),
		}),
	})
}

// albListenerTestDefaultActionsWithStickySession builds the default_actions
// list value with an explicitly configured target_group_sticky_session,
// mirroring a configuration that the DescribeListenerDetail API does not
// echo back.
func albListenerTestDefaultActionsWithStickySession() types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: albListenerTestDefaultActionAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albListenerTestDefaultActionAttrTypes(), map[string]attr.Value{
			"target_group_config": types.ObjectValueMust(albListenerTestTargetGroupConfigAttrTypes(), map[string]attr.Value{
				"target_groups": types.ListValueMust(types.ObjectType{AttrTypes: albListenerTestTargetGroupTupleAttrTypes()}, []attr.Value{
					types.ObjectValueMust(albListenerTestTargetGroupTupleAttrTypes(), map[string]attr.Value{
						"target_group_id": types.StringValue(albListenerTestTargetGroupId),
						"weight":          types.Int64Value(albListenerTestWeight),
					}),
				}),
				"target_group_sticky_session": types.ObjectValueMust(albListenerTestStickySessionAttrTypes(), map[string]attr.Value{
					"enabled": types.BoolValue(true),
					"timeout": types.Int64Value(1200),
				}),
			}),
			"type": types.StringValue(albListenerTestActionType),
		}),
	})
}

// albListenerTestTags builds the tags set value.
func albListenerTestTags() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albListenerTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albListenerTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(albListenerTestTagKey),
			"tag_value": types.StringValue(albListenerTestTagValue),
		}),
	})
}

// albListenerTestXForwardedForConfig builds the x_forwarded_for_config object
// value. Only the mode leaf is configured; the omitted Optional+Computed
// leaves are unknown, mirroring what the framework plans.
func albListenerTestXForwardedForConfig() types.Object {
	return types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolUnknown(),
		"x_forwarded_for_client_src_port_enabled": types.BoolUnknown(),
		"x_forwarded_for_host_enabled":            types.BoolUnknown(),
		"x_forwarded_for_mode":                    types.StringValue(albListenerTestXffMode),
		"x_forwarded_for_port_enabled":            types.BoolUnknown(),
		"x_forwarded_for_proto_enabled":           types.BoolUnknown(),
		"x_tencent_client_idn_enabled":            types.BoolUnknown(),
		"x_tencent_client_sdn_enabled":            types.BoolUnknown(),
		"x_tencent_client_serial_enabled":         types.BoolUnknown(),
		"x_tencent_client_verify_enabled":         types.BoolUnknown(),
	})
}

// albListenerTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an explicit typed null value, because the raw zero
// value breaks tfsdk Plan/State reflection.
func albListenerTestModel() svallb.AlbListenerResourceModel {
	return svallb.AlbListenerResourceModel{
		Id:                  types.StringValue(albListenerTestCompositeId),
		LoadBalancerId:      types.StringValue(albListenerTestLoadBalancer),
		ListenerPort:        types.Int64Value(albListenerTestPort),
		ListenerProtocol:    types.StringValue(albListenerTestProtocol),
		DefaultActions:      albListenerTestDefaultActions(),
		CaCertificateIds:    types.ListNull(types.StringType),
		CaEnabled:           types.BoolNull(),
		CertificateIds:      types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albListenerTestCertificateId)}),
		GzipEnabled:         types.BoolNull(),
		Http2Enabled:        types.BoolNull(),
		IdleTimeout:         types.Int64Null(),
		ListenerName:        types.StringValue(albListenerTestName),
		RequestTimeout:      types.Int64Null(),
		SecurityPolicyId:    types.StringNull(),
		Tags:                albListenerTestTags(),
		XForwardedForConfig: albListenerTestXForwardedForConfig(),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			albListenerTestTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// albListenerTestDetail builds the DescribeListenerDetail answer. The cloud
// values intentionally differ from the planned ones where the apply read-back
// must keep the plan value verbatim (listener_name, x_forwarded_for_mode).
func albListenerTestDetail() *albv20251030.DescribeListenerDetailResponseParams {
	return &albv20251030.DescribeListenerDetailResponseParams{
		ListenerId:       albListenerStr(albListenerTestId),
		LoadBalancerId:   albListenerStr(albListenerTestLoadBalancer),
		ListenerPort:     albListenerUint(uint64(albListenerTestPort)),
		ListenerProtocol: albListenerStr(albListenerTestProtocol),
		ListenerName:     albListenerStr(albListenerTestNormalized),
		ListenerStatus:   albListenerStr("Active"),
		CaEnabled:        nil,
		CertificateIds:   []*string{albListenerStr(albListenerTestCertificateId)},
		GzipEnabled:      nil,
		Http2Enabled:     nil,
		IdleTimeout:      nil,
		RequestTimeout:   nil,
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albListenerStr(albListenerTestTagKey),
				TagValue: albListenerStr(albListenerTestTagValue),
			},
		},
		DefaultActions: []*albv20251030.DefaultAction{
			{
				Type: albListenerStr(albListenerTestActionType),
				TargetGroupConfig: &albv20251030.TargetGroupConfig{
					TargetGroups: []*albv20251030.TargetGroupTuple{
						{
							TargetGroupId: albListenerStr(albListenerTestTargetGroupId),
							Weight:        &albListenerTestWeight,
						},
					},
				},
			},
		},
		XForwardedForConfig: &albv20251030.XForwardedForConfig{
			XForwardedForMode:         albListenerStr("passthrough"),
			XForwardedForPortEnabled:  func() *bool { v := true; return &v }(),
			XForwardedForProtoEnabled: func() *bool { v := false; return &v }(),
		},
	}
}

// assertAlbListenerState asserts the state fields refreshed from the cloud
// answer.
func assertAlbListenerState(t *testing.T, m svallb.AlbListenerResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albListenerTestCompositeId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albListenerTestCompositeId)
	}
	if m.ListenerName.ValueString() != albListenerTestName {
		t.Errorf("listener_name = %q, want %q", m.ListenerName.ValueString(), albListenerTestName)
	}

	var certificateIds []string
	if diags := m.CertificateIds.ElementsAs(context.Background(), &certificateIds, false); diags.HasError() {
		t.Fatalf("certificate_ids: %v", diags.Errors())
	}
	if len(certificateIds) != 1 || certificateIds[0] != albListenerTestCertificateId {
		t.Errorf("certificate_ids = %v, want [%q]", certificateIds, albListenerTestCertificateId)
	}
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

	res := svallb.NewAlbListenerResource()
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

func (c *albListenerTestContext) plan(t *testing.T, m svallb.AlbListenerResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albListenerTestContext) state(t *testing.T, m svallb.AlbListenerResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAlbListenerSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchAlbListenerSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbListenerAsyncJob stubs DescribeAsyncJobs with a single job whose
// status is the given one, keyed by the request id the write stubs answer.
func stubAlbListenerAsyncJob(patches *gomonkey.Patches, albClient *albv20251030.Client, status string) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					RequestId: albListenerStr(albListenerTestRequest),
					Status:    albListenerStr(status),
				},
			},
		}}, nil
	})
}

// stubAlbListenerDetail stubs DescribeListenerDetail with a fixed answer.
func stubAlbListenerDetail(patches *gomonkey.Patches, albClient *albv20251030.Client, detail *albv20251030.DescribeListenerDetailResponseParams) {
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return &albv20251030.DescribeListenerDetailResponse{Response: detail}, nil
	})
}

// TestAlbListenerMetadata verifies the registered type name.
func TestAlbListenerMetadata(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_listener" {
		t.Errorf("type name = %q, want tencentcloud_alb_listener", metadataResp.TypeName)
	}
}

// TestAlbListenerCreateSuccess verifies that Create sends the request fields,
// waits for the async job and refreshes the state from the read-back.
func TestAlbListenerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateListenerRequest
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(_ context.Context, req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		captured = req

		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			ListenerId: albListenerStr(albListenerTestId),
			RequestId:  albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Succeeded")
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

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
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancer {
		t.Errorf("create request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancer)
	}
	if captured.ListenerPort == nil || *captured.ListenerPort != uint64(albListenerTestPort) {
		t.Errorf("create request listener_port = %v, want %d", captured.ListenerPort, albListenerTestPort)
	}
	if captured.ListenerProtocol == nil || *captured.ListenerProtocol != albListenerTestProtocol {
		t.Errorf("create request listener_protocol = %v, want %q", captured.ListenerProtocol, albListenerTestProtocol)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestName {
		t.Errorf("create request listener_name = %v, want %q", captured.ListenerName, albListenerTestName)
	}
	if captured.CaEnabled != nil {
		t.Errorf("create request ca_enabled = %v, want nil", captured.CaEnabled)
	}
	if len(captured.CertificateIds) != 1 || captured.CertificateIds[0] == nil || *captured.CertificateIds[0] != albListenerTestCertificateId {
		t.Errorf("create request certificate_ids = %v, want [%q]", captured.CertificateIds, albListenerTestCertificateId)
	}
	if captured.ClientToken == nil || *captured.ClientToken == "" {
		t.Error("create request client_token should be generated internally")
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albListenerTestTagKey {
		t.Errorf("create request tags = %v, want tag key %q", captured.Tags, albListenerTestTagKey)
	}
	if len(captured.DefaultActions) != 1 {
		t.Fatalf("create request default_actions has %d element(s), want 1", len(captured.DefaultActions))
	}
	if captured.DefaultActions[0].Type == nil || *captured.DefaultActions[0].Type != albListenerTestActionType {
		t.Errorf("create request default action type = %v, want %q", captured.DefaultActions[0].Type, albListenerTestActionType)
	}
	if captured.DefaultActions[0].TargetGroupConfig == nil || len(captured.DefaultActions[0].TargetGroupConfig.TargetGroups) != 1 ||
		captured.DefaultActions[0].TargetGroupConfig.TargetGroups[0].TargetGroupId == nil ||
		*captured.DefaultActions[0].TargetGroupConfig.TargetGroups[0].TargetGroupId != albListenerTestTargetGroupId {
		t.Errorf("create request target group = %v, want id %q", captured.DefaultActions[0].TargetGroupConfig, albListenerTestTargetGroupId)
	}
	// The weight leaf was unknown at plan time, so it is not sent.
	if captured.DefaultActions[0].TargetGroupConfig.TargetGroups[0].Weight != nil {
		t.Errorf("create request weight = %v, want nil for an unknown plan value", captured.DefaultActions[0].TargetGroupConfig.TargetGroups[0].Weight)
	}
	if captured.XForwardedForConfig == nil || captured.XForwardedForConfig.XForwardedForMode == nil ||
		*captured.XForwardedForConfig.XForwardedForMode != albListenerTestXffMode {
		t.Errorf("create request x_forwarded_for_mode = %v, want %q", captured.XForwardedForConfig, albListenerTestXffMode)
	}
	if captured.XForwardedForConfig.XForwardedForPortEnabled != nil {
		t.Errorf("create request x_forwarded_for_port_enabled = %v, want nil for an unknown plan value", captured.XForwardedForConfig.XForwardedForPortEnabled)
	}

	var got svallb.AlbListenerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbListenerState(t, got)

	// The unknown Optional+Computed leaves adopt the cloud answer.
	var defaultActions []svallb.AlbListenerDefaultActionModel
	if diags := got.DefaultActions.ElementsAs(context.Background(), &defaultActions, false); diags.HasError() {
		t.Fatalf("default_actions: %v", diags.Errors())
	}
	if len(defaultActions) != 1 || defaultActions[0].TargetGroupConfig.TargetGroups.IsNull() {
		t.Fatalf("default_actions were not read back")
	}
	var tuples []svallb.AlbListenerTargetGroupTupleModel
	if diags := defaultActions[0].TargetGroupConfig.TargetGroups.ElementsAs(context.Background(), &tuples, false); diags.HasError() {
		t.Fatalf("target_groups: %v", diags.Errors())
	}
	if len(tuples) != 1 || tuples[0].Weight.ValueInt64() != albListenerTestWeight {
		t.Errorf("weight = %v, want the cloud value %d", tuples[0].Weight, albListenerTestWeight)
	}
}

// TestAlbListenerCreateEmptyId verifies that Create fails loudly when the API
// returns no listener id.
func TestAlbListenerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(_ context.Context, req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			RequestId: albListenerStr(albListenerTestRequest),
		}}, nil
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty listener id")
	}
}

// TestAlbListenerCreateApiError verifies that API failures surface as error
// diagnostics.
func TestAlbListenerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(_ context.Context, req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbListenerCreateWaitTimeout verifies that an async job that never
// reaches a terminal status ends the apply with an error once the short user
// timeout elapses, which exercises the `timeouts` block end to end.
func TestAlbListenerCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateListenerWithContext", func(_ context.Context, req *albv20251030.CreateListenerRequest) (*albv20251030.CreateListenerResponse, error) {
		return &albv20251030.CreateListenerResponse{Response: &albv20251030.CreateListenerResponseParams{
			ListenerId: albListenerStr(albListenerTestId),
			RequestId:  albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Processing")
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	model := albListenerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the async job never reaches a terminal status")
	}
}

// TestAlbListenerReadSuccess verifies that Read refreshes the cloud-side
// fields from DescribeListenerDetail.
func TestAlbListenerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var gotListenerId, gotLoadBalancerId string
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		if req.ListenerId != nil {
			gotListenerId = *req.ListenerId
		}
		if req.LoadBalancerId != nil {
			gotLoadBalancerId = *req.LoadBalancerId
		}

		return &albv20251030.DescribeListenerDetailResponse{Response: albListenerTestDetail()}, nil
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotListenerId != albListenerTestId || gotLoadBalancerId != albListenerTestLoadBalancer {
		t.Errorf("DescribeListenerDetail called with %s/%s, want %s/%s", gotLoadBalancerId, gotListenerId, albListenerTestLoadBalancer, albListenerTestId)
	}

	var got svallb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	// Read records the cloud truth: the drifted name wins over the stored
	// value so the next plan reports the drift.
	if got.ListenerName.ValueString() != albListenerTestNormalized {
		t.Errorf("listener_name = %q, want the cloud value %q", got.ListenerName.ValueString(), albListenerTestNormalized)
	}
}

// TestAlbListenerReadPreservesStickySession verifies that Read retains the
// previous target_group_sticky_session when DescribeListenerDetail omits the
// object, while an unconfigured sticky session stays null.
func TestAlbListenerReadPreservesStickySession(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	// A configured sticky session is kept even though the cloud answer does
	// not carry the object.
	configured := albListenerTestModel()
	configured.DefaultActions = albListenerTestDefaultActionsWithStickySession()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, configured)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, configured)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var actions []svallb.AlbListenerDefaultActionModel
	if diags := got.DefaultActions.ElementsAs(context.Background(), &actions, false); diags.HasError() {
		t.Fatalf("default_actions: %v", diags.Errors())
	}
	if len(actions) != 1 {
		t.Fatalf("default_actions has %d element(s), want 1", len(actions))
	}
	sticky := actions[0].TargetGroupConfig.TargetGroupStickySession
	if sticky.IsNull() || sticky.IsUnknown() {
		t.Fatalf("target_group_sticky_session = %v, want the previous value preserved", sticky)
	}
	stickyAttrs := sticky.Attributes()
	if enabled, ok := stickyAttrs["enabled"].(types.Bool); !ok || !enabled.ValueBool() {
		t.Errorf("target_group_sticky_session.enabled = %v, want true", stickyAttrs["enabled"])
	}
	if timeout, ok := stickyAttrs["timeout"].(types.Int64); !ok || timeout.ValueInt64() != 1200 {
		t.Errorf("target_group_sticky_session.timeout = %v, want 1200", stickyAttrs["timeout"])
	}

	// An unconfigured sticky session stays null, so no drift is reported.
	unconfigured := albListenerTestModel()

	var unconfiguredResp resource.ReadResponse
	unconfiguredResp.State = ctx.state(t, unconfigured)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, unconfigured)}, &unconfiguredResp)
	if unconfiguredResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", unconfiguredResp.Diagnostics.Errors())
	}

	var unconfiguredGot svallb.AlbListenerResourceModel
	if diags := unconfiguredResp.State.Get(context.Background(), &unconfiguredGot); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var unconfiguredActions []svallb.AlbListenerDefaultActionModel
	if diags := unconfiguredGot.DefaultActions.ElementsAs(context.Background(), &unconfiguredActions, false); diags.HasError() {
		t.Fatalf("default_actions: %v", diags.Errors())
	}
	if len(unconfiguredActions) != 1 {
		t.Fatalf("default_actions has %d element(s), want 1", len(unconfiguredActions))
	}
	if sticky := unconfiguredActions[0].TargetGroupConfig.TargetGroupStickySession; !sticky.IsNull() {
		t.Errorf("target_group_sticky_session = %v, want null for an unconfigured sticky session", sticky)
	}
}

// TestAlbListenerReadNotFound verifies that a confirmed absent listener is
// dropped from state.
func TestAlbListenerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND, "the listener does not exist", albListenerTestRequest)
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error when the listener is confirmed gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the listener is confirmed gone")
	}
}

// TestAlbListenerReadApiError verifies that describe failures surface as
// error diagnostics.
func TestAlbListenerReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeListenerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeListenerDetailRequest) (*albv20251030.DescribeListenerDetailResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := albListenerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbListenerUpdateAttributes verifies that the update API receives the
// planned values, waits for the async job and keeps the known plan values
// verbatim while the unknown computed attributes adopt the read-back.
func TestAlbListenerUpdateAttributes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyListenerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyListenerAttributesResponse{Response: &albv20251030.ModifyListenerAttributesResponseParams{
			RequestId: albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Succeeded")
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	plannedModel := albListenerTestModel()
	plannedModel.ListenerName = types.StringValue(albListenerTestRenamedName)
	// An omitted Optional+Computed attribute on a changing plan is unknown.
	plannedModel.Http2Enabled = types.BoolUnknown()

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
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancer {
		t.Errorf("update request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancer)
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestRenamedName {
		t.Errorf("update request listener_name = %v, want the planned %q", captured.ListenerName, albListenerTestRenamedName)
	}
	if captured.Http2Enabled != nil {
		t.Errorf("update request http2_enabled = %v, want nil for an unknown plan value", captured.Http2Enabled)
	}

	var got svallb.AlbListenerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	// The apply read-back keeps the known planned value verbatim: the state
	// must equal the plan even though the cloud reported a normalized name.
	// The normalized value is surfaced by the next Read refresh instead.
	if got.ListenerName.ValueString() != albListenerTestRenamedName {
		t.Errorf("listener_name = %q, want the planned %q", got.ListenerName.ValueString(), albListenerTestRenamedName)
	}
	if got.Http2Enabled.IsUnknown() {
		t.Error("http2_enabled must not stay unknown in the final state")
	}
}

// TestAlbListenerUpdateSendsOnlyChangedAttributes verifies D003: an omitted
// Optional+Computed attribute restored to its prior state value by ModifyPlan
// is not echoed back on update. Only the attributes whose plan differs from
// state are sent, so protocol-incompatible fields such as CaEnabled on an HTTP
// listener never reach ModifyListenerAttributes.
func TestAlbListenerUpdateSendsOnlyChangedAttributes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyListenerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyListenerAttributesResponse{Response: &albv20251030.ModifyListenerAttributesResponseParams{
			RequestId: albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Succeeded")
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	knownXff := func() types.Object {
		return types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
			"x_forwarded_for_alb_id_enabled":          types.BoolValue(false),
			"x_forwarded_for_client_src_port_enabled": types.BoolValue(false),
			"x_forwarded_for_host_enabled":            types.BoolValue(false),
			"x_forwarded_for_mode":                    types.StringValue(albListenerTestXffMode),
			"x_forwarded_for_port_enabled":            types.BoolValue(false),
			"x_forwarded_for_proto_enabled":           types.BoolValue(false),
			"x_tencent_client_idn_enabled":            types.BoolValue(false),
			"x_tencent_client_sdn_enabled":            types.BoolValue(false),
			"x_tencent_client_serial_enabled":         types.BoolValue(false),
			"x_tencent_client_verify_enabled":         types.BoolValue(false),
		})
	}

	stateModel := albListenerTestModel()
	stateModel.CaCertificateIds = types.ListNull(types.StringType)
	stateModel.CaEnabled = types.BoolValue(false)
	stateModel.GzipEnabled = types.BoolValue(true)
	stateModel.Http2Enabled = types.BoolValue(false)
	stateModel.IdleTimeout = types.Int64Value(15)
	stateModel.RequestTimeout = types.Int64Value(60)
	stateModel.SecurityPolicyId = types.StringNull()
	stateModel.XForwardedForConfig = knownXff()

	plannedModel := stateModel
	plannedModel.ListenerName = types.StringValue(albListenerTestRenamedName)
	plannedModel.IdleTimeout = types.Int64Value(30)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyListenerAttributes request is nil")
	}
	if captured.ListenerName == nil || *captured.ListenerName != albListenerTestRenamedName {
		t.Errorf("update request listener_name = %v, want the changed %q", captured.ListenerName, albListenerTestRenamedName)
	}
	if captured.IdleTimeout == nil || *captured.IdleTimeout != 30 {
		t.Errorf("update request idle_timeout = %v, want the changed 30", captured.IdleTimeout)
	}
	if len(captured.DefaultActions) == 0 {
		t.Error("update request default_actions must always be sent")
	}
	if captured.CaEnabled != nil {
		t.Errorf("update request ca_enabled = %v, want nil for an unchanged prior value", *captured.CaEnabled)
	}
	if captured.Http2Enabled != nil {
		t.Errorf("update request http2_enabled = %v, want nil for an unchanged prior value", *captured.Http2Enabled)
	}
	if captured.GzipEnabled != nil {
		t.Errorf("update request gzip_enabled = %v, want nil for an unchanged prior value", *captured.GzipEnabled)
	}
	if captured.SecurityPolicyId != nil {
		t.Errorf("update request security_policy_id = %v, want nil for an unchanged null", *captured.SecurityPolicyId)
	}
	if captured.CaCertificateIds != nil {
		t.Errorf("update request ca_certificate_ids = %v, want nil for an unchanged null", captured.CaCertificateIds)
	}
	if captured.CertificateIds != nil {
		t.Errorf("update request certificate_ids = %v, want nil for an unchanged prior value", captured.CertificateIds)
	}
	if captured.RequestTimeout != nil {
		t.Errorf("update request request_timeout = %v, want nil for an unchanged prior value", *captured.RequestTimeout)
	}
	if captured.XForwardedForConfig != nil {
		t.Errorf("update request x_forwarded_for_config = %v, want nil for an unchanged prior value", captured.XForwardedForConfig)
	}
}

// TestAlbListenerUpdateSendsChangedOptionalAttributes verifies that genuinely
// changed Optional+Computed attributes are still sent on update, including
// boolean, string and nested object fields.
func TestAlbListenerUpdateSendsChangedOptionalAttributes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyListenerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyListenerAttributesResponse{Response: &albv20251030.ModifyListenerAttributesResponseParams{
			RequestId: albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Succeeded")
	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	stateXff := types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolValue(false),
		"x_forwarded_for_client_src_port_enabled": types.BoolValue(false),
		"x_forwarded_for_host_enabled":            types.BoolValue(false),
		"x_forwarded_for_mode":                    types.StringValue(albListenerTestXffMode),
		"x_forwarded_for_port_enabled":            types.BoolValue(false),
		"x_forwarded_for_proto_enabled":           types.BoolValue(false),
		"x_tencent_client_idn_enabled":            types.BoolValue(false),
		"x_tencent_client_sdn_enabled":            types.BoolValue(false),
		"x_tencent_client_serial_enabled":         types.BoolValue(false),
		"x_tencent_client_verify_enabled":         types.BoolValue(false),
	})
	planXff := types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolValue(false),
		"x_forwarded_for_client_src_port_enabled": types.BoolValue(false),
		"x_forwarded_for_host_enabled":            types.BoolValue(false),
		"x_forwarded_for_mode":                    types.StringValue("passthrough"),
		"x_forwarded_for_port_enabled":            types.BoolValue(false),
		"x_forwarded_for_proto_enabled":           types.BoolValue(false),
		"x_tencent_client_idn_enabled":            types.BoolValue(false),
		"x_tencent_client_sdn_enabled":            types.BoolValue(false),
		"x_tencent_client_serial_enabled":         types.BoolValue(false),
		"x_tencent_client_verify_enabled":         types.BoolValue(false),
	})

	stateModel := albListenerTestModel()
	stateModel.CaEnabled = types.BoolValue(false)
	stateModel.Http2Enabled = types.BoolValue(false)
	stateModel.ListenerName = types.StringValue(albListenerTestName)
	stateModel.SecurityPolicyId = types.StringNull()
	stateModel.XForwardedForConfig = stateXff

	plannedModel := stateModel
	plannedModel.CaEnabled = types.BoolValue(true)
	plannedModel.Http2Enabled = types.BoolValue(true)
	plannedModel.SecurityPolicyId = types.StringValue("tls-abcdefgh")
	plannedModel.XForwardedForConfig = planXff

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyListenerAttributes request is nil")
	}
	if captured.CaEnabled == nil || !*captured.CaEnabled {
		t.Errorf("update request ca_enabled = %v, want the changed true", captured.CaEnabled)
	}
	if captured.Http2Enabled == nil || !*captured.Http2Enabled {
		t.Errorf("update request http2_enabled = %v, want the changed true", captured.Http2Enabled)
	}
	if captured.SecurityPolicyId == nil || *captured.SecurityPolicyId != "tls-abcdefgh" {
		t.Errorf("update request security_policy_id = %v, want the changed tls-abcdefgh", captured.SecurityPolicyId)
	}
	if captured.XForwardedForConfig == nil || captured.XForwardedForConfig.XForwardedForMode == nil || *captured.XForwardedForConfig.XForwardedForMode != "passthrough" {
		t.Errorf("update request x_forwarded_for_config mode = %v, want the changed passthrough", captured.XForwardedForConfig)
	}
	if captured.ListenerName != nil {
		t.Errorf("update request listener_name = %v, want nil for an unchanged prior value", *captured.ListenerName)
	}
	if captured.IdleTimeout != nil {
		t.Errorf("update request idle_timeout = %v, want nil for an unchanged prior value", *captured.IdleTimeout)
	}
	if captured.RequestTimeout != nil {
		t.Errorf("update request request_timeout = %v, want nil for an unchanged prior value", *captured.RequestTimeout)
	}
}

// TestAlbListenerUpdateTimeoutsOnly verifies that a plan differing from the
// state in the `timeouts` block alone calls no write API.
func TestAlbListenerUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyListenerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyListenerAttributesRequest) (*albv20251030.ModifyListenerAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})

	stubAlbListenerDetail(patches, albClient, albListenerTestDetail())

	plannedModel := albListenerTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("9s"),
			"delete": types.StringValue("5s"),
		},
	)}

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

	if modifyCalls != 0 {
		t.Errorf("ModifyListenerAttributes was called %d time(s) for a timeouts-only change", modifyCalls)
	}
}

// TestAlbListenerModifyPlanTimeoutsEquivalentDuration verifies that
// ModifyPlan reconciles the `timeouts` block by duration semantics: the same
// wait budget spelled differently in config (`900s` vs the `15m` in state)
// keeps the state spelling instead of planning a cosmetic in-place diff.
func TestAlbListenerModifyPlanTimeoutsEquivalentDuration(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := albListenerTestModel()
	stateModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("15m"),
			"update": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}

	configModel := albListenerTestModel()
	configModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("900s"),
			"update": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}

	plannedModel := albListenerTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	configPlan := ctx.plan(t, configModel)
	var modifyResp resource.ModifyPlanResponse
	modifyResp.Plan = ctx.plan(t, plannedModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: configPlan.Raw},
		State:  ctx.state(t, stateModel),
		Plan:   ctx.plan(t, plannedModel),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	create := got.Timeouts.Attributes()["create"].(types.String)
	if create.ValueString() != "15m" {
		t.Errorf("planned timeouts.create = %q, want the state spelling %q (no cosmetic diff)", create.ValueString(), "15m")
	}
}

// TestAlbListenerModifyPlanTimeoutsDifferentDuration verifies that a genuinely
// different duration in config is left untouched by ModifyPlan so Terraform
// still plans the in-place timeouts update.
func TestAlbListenerModifyPlanTimeoutsDifferentDuration(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	stateModel := albListenerTestModel()
	stateModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("15m"),
			"update": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}

	configModel := albListenerTestModel()
	configModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albListenerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("20m"),
			"update": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}

	plannedModel := albListenerTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	configPlan := ctx.plan(t, configModel)
	var modifyResp resource.ModifyPlanResponse
	modifyResp.Plan = ctx.plan(t, plannedModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: configPlan.Raw},
		State:  ctx.state(t, stateModel),
		Plan:   ctx.plan(t, plannedModel),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}
	create := got.Timeouts.Attributes()["create"].(types.String)
	if create.ValueString() != "20m" {
		t.Errorf("planned timeouts.create = %q, want the configured %q (diff preserved)", create.ValueString(), "20m")
	}
}

// runAlbListenerModifyPlan invokes ModifyPlan with the given state, config and
// plan models and returns the resulting plan model.
func runAlbListenerModifyPlan(t *testing.T, ctx *albListenerTestContext, stateModel, configModel, planModel svallb.AlbListenerResourceModel) (svallb.AlbListenerResourceModel, resource.ModifyPlanResponse) {
	t.Helper()

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	configPlan := ctx.plan(t, configModel)
	modifyResp := resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, planModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: configPlan.Raw},
		State:  ctx.state(t, stateModel),
		Plan:   ctx.plan(t, planModel),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbListenerResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}

	return got, modifyResp
}

// TestAlbListenerModifyPlanKeepsUnsetAttributes verifies the D002 fix: after
// `terraform import` the framework marks every config-null Optional+Computed
// attribute unknown whenever the proposed plan differs from the prior state
// (the one-off sticky session update). ModifyPlan restores the prior state
// value for every attribute the configuration omits, while a configured
// value still produces a real diff.
func TestAlbListenerModifyPlanKeepsUnsetAttributes(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	xff := func() types.Object {
		return types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
			"x_forwarded_for_alb_id_enabled":          types.BoolValue(true),
			"x_forwarded_for_client_src_port_enabled": types.BoolValue(false),
			"x_forwarded_for_host_enabled":            types.BoolValue(false),
			"x_forwarded_for_mode":                    types.StringValue(albListenerTestXffMode),
			"x_forwarded_for_port_enabled":            types.BoolValue(true),
			"x_forwarded_for_proto_enabled":           types.BoolValue(false),
			"x_tencent_client_idn_enabled":            types.BoolValue(false),
			"x_tencent_client_sdn_enabled":            types.BoolValue(false),
			"x_tencent_client_serial_enabled":         types.BoolValue(false),
			"x_tencent_client_verify_enabled":         types.BoolValue(false),
		})
	}

	// Prior state as refreshed right after ImportState: the cloud-populated
	// values are known, and `timeouts` / ca_certificate_ids are still null.
	state := albListenerTestModel()
	state.Timeouts = resourcetimeouts.Value{Object: types.ObjectNull(albListenerTestTimeoutsAttrTypes())}
	state.CaCertificateIds = types.ListNull(types.StringType)
	state.CaEnabled = types.BoolValue(false)
	state.CertificateIds = types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albListenerTestCertificateId)})
	state.GzipEnabled = types.BoolValue(true)
	state.Http2Enabled = types.BoolValue(false)
	state.IdleTimeout = types.Int64Value(15)
	state.ListenerName = types.StringValue(albListenerTestName)
	state.RequestTimeout = types.Int64Value(60)
	state.SecurityPolicyId = types.StringValue("tls-12345678")
	state.XForwardedForConfig = xff()

	// Configuration leaves every top-level Optional+Computed attribute unset.
	config := albListenerTestModel()
	config.CaCertificateIds = types.ListNull(types.StringType)
	config.CaEnabled = types.BoolNull()
	config.CertificateIds = types.ListNull(types.StringType)
	config.GzipEnabled = types.BoolNull()
	config.Http2Enabled = types.BoolNull()
	config.IdleTimeout = types.Int64Null()
	config.ListenerName = types.StringNull()
	config.RequestTimeout = types.Int64Null()
	config.SecurityPolicyId = types.StringNull()
	config.XForwardedForConfig = types.ObjectNull(albListenerTestXForwardedForConfigAttrTypes())

	// The proposed plan after MarkComputedNilsAsUnknown: every config-null
	// Optional+Computed attribute is unknown.
	plan := config
	plan.CaCertificateIds = types.ListUnknown(types.StringType)
	plan.CaEnabled = types.BoolUnknown()
	plan.CertificateIds = types.ListUnknown(types.StringType)
	plan.GzipEnabled = types.BoolUnknown()
	plan.Http2Enabled = types.BoolUnknown()
	plan.IdleTimeout = types.Int64Unknown()
	plan.ListenerName = types.StringUnknown()
	plan.RequestTimeout = types.Int64Unknown()
	plan.SecurityPolicyId = types.StringUnknown()
	plan.XForwardedForConfig = types.ObjectUnknown(albListenerTestXForwardedForConfigAttrTypes())

	got, _ := runAlbListenerModifyPlan(t, ctx, state, config, plan)

	asserts := []struct {
		name string
		got  attr.Value
		want attr.Value
	}{
		{"ca_certificate_ids", got.CaCertificateIds, state.CaCertificateIds},
		{"ca_enabled", got.CaEnabled, state.CaEnabled},
		{"certificate_ids", got.CertificateIds, state.CertificateIds},
		{"gzip_enabled", got.GzipEnabled, state.GzipEnabled},
		{"http2_enabled", got.Http2Enabled, state.Http2Enabled},
		{"idle_timeout", got.IdleTimeout, state.IdleTimeout},
		{"listener_name", got.ListenerName, state.ListenerName},
		{"request_timeout", got.RequestTimeout, state.RequestTimeout},
		{"security_policy_id", got.SecurityPolicyId, state.SecurityPolicyId},
		{"x_forwarded_for_config", got.XForwardedForConfig, state.XForwardedForConfig},
	}
	for _, tc := range asserts {
		if !tc.got.Equal(tc.want) {
			t.Errorf("%s = %v, want the prior state value %v", tc.name, tc.got, tc.want)
		}
	}

	// A configured value still produces a real diff: the plan value wins.
	changedConfig := config
	changedConfig.Http2Enabled = types.BoolValue(true)
	changedConfig.SecurityPolicyId = types.StringValue("tls-abcdefgh")
	changedPlan := plan
	changedPlan.Http2Enabled = types.BoolValue(true)
	changedPlan.SecurityPolicyId = types.StringValue("tls-abcdefgh")

	got, _ = runAlbListenerModifyPlan(t, ctx, state, changedConfig, changedPlan)
	if !got.Http2Enabled.Equal(types.BoolValue(true)) {
		t.Errorf("http2_enabled = %v, want the configured true", got.Http2Enabled)
	}
	if !got.SecurityPolicyId.Equal(types.StringValue("tls-abcdefgh")) {
		t.Errorf("security_policy_id = %v, want the configured tls-abcdefgh", got.SecurityPolicyId)
	}
	// The attributes the configuration still omits keep the prior state value.
	if !got.GzipEnabled.Equal(state.GzipEnabled) {
		t.Errorf("gzip_enabled = %v, want the prior state value %v", got.GzipEnabled, state.GzipEnabled)
	}
	if !got.XForwardedForConfig.Equal(state.XForwardedForConfig) {
		t.Errorf("x_forwarded_for_config = %v, want the prior state value %v", got.XForwardedForConfig, state.XForwardedForConfig)
	}

	// A partially configured nested object keeps the configured leaf and
	// restores the omitted ones from state.
	partialConfig := config
	partialConfig.XForwardedForConfig = types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolNull(),
		"x_forwarded_for_client_src_port_enabled": types.BoolNull(),
		"x_forwarded_for_host_enabled":            types.BoolNull(),
		"x_forwarded_for_mode":                    types.StringValue("passthrough"),
		"x_forwarded_for_port_enabled":            types.BoolNull(),
		"x_forwarded_for_proto_enabled":           types.BoolNull(),
		"x_tencent_client_idn_enabled":            types.BoolNull(),
		"x_tencent_client_sdn_enabled":            types.BoolNull(),
		"x_tencent_client_serial_enabled":         types.BoolNull(),
		"x_tencent_client_verify_enabled":         types.BoolNull(),
	})
	partialPlan := plan
	partialPlan.XForwardedForConfig = types.ObjectValueMust(albListenerTestXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          types.BoolUnknown(),
		"x_forwarded_for_client_src_port_enabled": types.BoolUnknown(),
		"x_forwarded_for_host_enabled":            types.BoolUnknown(),
		"x_forwarded_for_mode":                    types.StringValue("passthrough"),
		"x_forwarded_for_port_enabled":            types.BoolUnknown(),
		"x_forwarded_for_proto_enabled":           types.BoolUnknown(),
		"x_tencent_client_idn_enabled":            types.BoolUnknown(),
		"x_tencent_client_sdn_enabled":            types.BoolUnknown(),
		"x_tencent_client_serial_enabled":         types.BoolUnknown(),
		"x_tencent_client_verify_enabled":         types.BoolUnknown(),
	})

	got, _ = runAlbListenerModifyPlan(t, ctx, state, partialConfig, partialPlan)
	gotXffAttrs := got.XForwardedForConfig.Attributes()
	if mode, ok := gotXffAttrs["x_forwarded_for_mode"].(types.String); !ok || mode.ValueString() != "passthrough" {
		t.Errorf("x_forwarded_for_mode = %v, want the configured passthrough", gotXffAttrs["x_forwarded_for_mode"])
	}
	if idEnabled, ok := gotXffAttrs["x_forwarded_for_alb_id_enabled"].(types.Bool); !ok || !idEnabled.ValueBool() {
		t.Errorf("x_forwarded_for_alb_id_enabled = %v, want the prior state value true", gotXffAttrs["x_forwarded_for_alb_id_enabled"])
	}
	if portEnabled, ok := gotXffAttrs["x_forwarded_for_port_enabled"].(types.Bool); !ok || !portEnabled.ValueBool() {
		t.Errorf("x_forwarded_for_port_enabled = %v, want the prior state value true", gotXffAttrs["x_forwarded_for_port_enabled"])
	}
}

// TestAlbListenerModifyPlanCreateDestroyNoPanic verifies that ModifyPlan is a
// no-op on the create (null prior state) and destroy (null plan) paths.
func TestAlbListenerModifyPlanCreateDestroyNoPanic(t *testing.T) {
	ctx := newAlbListenerTestContext(t)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	model := albListenerTestModel()

	// Destroy: null proposed plan.
	var destroyResp resource.ModifyPlanResponse
	modifyPlan := ctx.plan(t, model)
	destroyResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: modifyPlan.Raw},
		State:  ctx.state(t, model),
		Plan:   tfsdk.Plan{Schema: ctx.schema},
	}, &destroyResp)
	if destroyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on destroy: %v", destroyResp.Diagnostics.Errors())
	}

	// Create: null prior state.
	var createResp resource.ModifyPlanResponse
	createResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: modifyPlan.Raw},
		State:  tfsdk.State{Schema: ctx.schema},
		Plan:   modifyPlan,
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on create: %v", createResp.Diagnostics.Errors())
	}
}

// TestAlbListenerDeleteSuccess verifies that Delete sends the delete request
// and waits for the async job.
func TestAlbListenerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteListenerRequest
	patches.ApplyMethodFunc(albClient, "DeleteListenerWithContext", func(_ context.Context, req *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		captured = req

		return &albv20251030.DeleteListenerResponse{Response: &albv20251030.DeleteListenerResponseParams{
			RequestId: albListenerStr(albListenerTestRequest),
		}}, nil
	})

	stubAlbListenerAsyncJob(patches, albClient, "Succeeded")

	model := albListenerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteListener request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albListenerTestLoadBalancer {
		t.Errorf("delete request load_balancer_id = %v, want %q", captured.LoadBalancerId, albListenerTestLoadBalancer)
	}
	if len(captured.ListenerIds) != 1 || captured.ListenerIds[0] == nil || *captured.ListenerIds[0] != albListenerTestId {
		t.Errorf("delete request listener_ids = %v, want [%q]", captured.ListenerIds, albListenerTestId)
	}
}

// TestAlbListenerDeleteApiError verifies that delete API failures surface as
// error diagnostics.
func TestAlbListenerDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteListenerWithContext", func(_ context.Context, req *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := albListenerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAlbListenerDeleteNotFound verifies that deleting an already-absent
// listener (the cloud answers ResourceNotFound, verified on the real cloud
// as `Resource `Listener` not found`) succeeds idempotently instead of
// surfacing the raw SDK error, and that no async job wait runs.
func TestAlbListenerDeleteNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbListenerTestContext(t)
	albClient := patchAlbListenerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteListenerWithContext", func(_ context.Context, req *albv20251030.DeleteListenerRequest) (*albv20251030.DeleteListenerResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND, "Resource `Listener` not found.", albListenerTestRequest)
	})

	jobCalls := 0
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		jobCalls++
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			RequestId: albListenerStr("fake-request-id"),
		}}, nil
	})

	model := albListenerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when the listener is already gone: %v", deleteResp.Diagnostics.Errors())
	}
	if jobCalls != 0 {
		t.Errorf("DescribeAsyncJobs was called %d time(s) for a not-found delete, want 0", jobCalls)
	}
}
