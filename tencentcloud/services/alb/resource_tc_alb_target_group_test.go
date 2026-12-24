package alb_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albTargetGroupTestId             = "lbtg-12345678"
	albTargetGroupTestTargetType     = "Instance"
	albTargetGroupTestVpcId          = "vpc-12345678"
	albTargetGroupTestProtocol       = "HTTP"
	albTargetGroupTestName           = "tf-example-target-group"
	albTargetGroupTestRenamedName    = "tf-example-target-group-renamed"
	albTargetGroupTestNormalizedName = "tf-example-target-group-normalized"
	albTargetGroupTestScheduler      = "wrr"
	albTargetGroupTestRequestId      = "req-12345"
	albTargetGroupTestHost           = "tf-example.example.com"
	albTargetGroupTestPath           = "/health"
	albTargetGroupTestCookie         = "tf-example-cookie"
	albTargetGroupTestTagKey         = "createdBy"
	albTargetGroupTestTagValue       = "terraform"
	albTargetGroupTestDriftedTagKey  = "driftedKey"
	albTargetGroupTestDriftedTagVal  = "driftedValue"
	albTargetGroupTestStatus         = "Active"
)

// albTargetGroupStr returns a pointer to the given string.
func albTargetGroupStr(v string) *string { return &v }

// albTargetGroupBool returns a pointer to the given bool.
func albTargetGroupBool(v bool) *bool { return &v }

// albTargetGroupUint returns a pointer to the given uint64.
func albTargetGroupUint(v uint64) *uint64 { return &v }

// albTargetGroupInt64 returns a pointer to the given int64.
func albTargetGroupInt64(v int64) *int64 { return &v }

// albTargetGroupTestHealthCheckAttrTypes mirrors the health_check_config
// object type.
func albTargetGroupTestHealthCheckAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"health_check_enabled":             types.BoolType,
		"health_check_codes":               types.SetType{ElemType: types.StringType},
		"health_check_healthy_threshold":   types.Int64Type,
		"health_check_host":                types.StringType,
		"health_check_http_version":        types.StringType,
		"health_check_interval":            types.Int64Type,
		"health_check_method":              types.StringType,
		"health_check_path":                types.StringType,
		"health_check_port":                types.Int64Type,
		"health_check_protocol":            types.StringType,
		"health_check_timeout":             types.Int64Type,
		"health_check_unhealthy_threshold": types.Int64Type,
	}
}

// albTargetGroupTestStickySessionAttrTypes mirrors the sticky_session_config
// object type.
func albTargetGroupTestStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"sticky_session_enabled": types.BoolType,
		"cookie":                 types.StringType,
		"cookie_timeout":         types.Int64Type,
		"sticky_session_type":    types.StringType,
	}
}

// albTargetGroupTestTagAttrTypes mirrors the tags element object type.
func albTargetGroupTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albTargetGroupTestTimeoutsAttrTypes mirrors the attribute types of the
// timeouts block declared by the resource schema.
func albTargetGroupTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albTargetGroupTestHealthCheckConfig builds the cloud-side health check
// configuration of the fixture.
func albTargetGroupTestHealthCheckConfig() *albv20251030.HealthCheckConfig {
	return &albv20251030.HealthCheckConfig{
		HealthCheckEnabled:            albTargetGroupBool(true),
		HealthCheckCodes:              []*string{albTargetGroupStr("http_2xx")},
		HealthCheckHealthyThreshold:   albTargetGroupUint(2),
		HealthCheckHost:               albTargetGroupStr(albTargetGroupTestHost),
		HealthCheckHttpVersion:        albTargetGroupStr("HTTP1.1"),
		HealthCheckInterval:           albTargetGroupUint(5),
		HealthCheckMethod:             albTargetGroupStr("HEAD"),
		HealthCheckPath:               albTargetGroupStr(albTargetGroupTestPath),
		HealthCheckPort:               albTargetGroupUint(80),
		HealthCheckProtocol:           albTargetGroupStr(albTargetGroupTestProtocol),
		HealthCheckTimeout:            albTargetGroupUint(2),
		HealthCheckUnhealthyThreshold: albTargetGroupUint(2),
	}
}

// albTargetGroupTestStickySessionConfig builds the cloud-side session
// persistence configuration of the fixture.
func albTargetGroupTestStickySessionConfig() *albv20251030.StickySessionConfig {
	return &albv20251030.StickySessionConfig{
		StickySessionEnabled: albTargetGroupBool(false),
		Cookie:               albTargetGroupStr(albTargetGroupTestCookie),
		CookieTimeout:        albTargetGroupInt64(1000),
		StickySessionType:    albTargetGroupStr("Insert"),
	}
}

// albTargetGroupTestItem builds the DescribeTargetGroups response item.
func albTargetGroupTestItem() *albv20251030.TargetGroupOutput {
	return &albv20251030.TargetGroupOutput{
		TargetGroupId:       albTargetGroupStr(albTargetGroupTestId),
		TargetType:          albTargetGroupStr(albTargetGroupTestTargetType),
		VpcId:               albTargetGroupStr(albTargetGroupTestVpcId),
		Protocol:            albTargetGroupStr(albTargetGroupTestProtocol),
		TargetGroupName:     albTargetGroupStr(albTargetGroupTestName),
		SchedulerAlgorithm:  albTargetGroupStr(albTargetGroupTestScheduler),
		KeepaliveEnabled:    albTargetGroupBool(false),
		HealthCheckConfig:   albTargetGroupTestHealthCheckConfig(),
		StickySessionConfig: albTargetGroupTestStickySessionConfig(),
		Tags: []*albv20251030.TagInfo{
			{TagKey: albTargetGroupStr(albTargetGroupTestTagKey), TagValue: albTargetGroupStr(albTargetGroupTestTagValue)},
		},
		TargetGroupStatus: albTargetGroupStr(albTargetGroupTestStatus),
		CreateTime:        albTargetGroupStr("2025-01-01T00:00:00+08:00"),
	}
}

// albTargetGroupTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value; the wait-path
// cases carry a second-scale short user timeout instead of the minute-scale
// default.
func albTargetGroupTestModel() svalb.AlbTargetGroupResourceModel {
	return svalb.AlbTargetGroupResourceModel{
		Id:                 types.StringValue(albTargetGroupTestId),
		TargetType:         types.StringValue(albTargetGroupTestTargetType),
		VpcId:              types.StringValue(albTargetGroupTestVpcId),
		Protocol:           types.StringValue(albTargetGroupTestProtocol),
		TargetGroupName:    types.StringValue(albTargetGroupTestName),
		SchedulerAlgorithm: types.StringValue(albTargetGroupTestScheduler),
		KeepaliveEnabled:   types.BoolValue(false),
		HealthCheckConfig: types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
			"health_check_enabled":             types.BoolValue(true),
			"health_check_codes":               types.SetValueMust(types.StringType, []attr.Value{types.StringValue("http_2xx")}),
			"health_check_healthy_threshold":   types.Int64Value(2),
			"health_check_host":                types.StringValue(albTargetGroupTestHost),
			"health_check_http_version":        types.StringValue("HTTP1.1"),
			"health_check_interval":            types.Int64Value(5),
			"health_check_method":              types.StringValue("HEAD"),
			"health_check_path":                types.StringValue(albTargetGroupTestPath),
			"health_check_port":                types.Int64Value(80),
			"health_check_protocol":            types.StringValue(albTargetGroupTestProtocol),
			"health_check_timeout":             types.Int64Value(2),
			"health_check_unhealthy_threshold": types.Int64Value(2),
		}),
		StickySessionConfig: types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
			"sticky_session_enabled": types.BoolValue(false),
			"cookie":                 types.StringValue(albTargetGroupTestCookie),
			"cookie_timeout":         types.Int64Value(1000),
			"sticky_session_type":    types.StringValue("Insert"),
		}),
		Tags: types.SetValueMust(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()}, []attr.Value{
			types.ObjectValueMust(albTargetGroupTestTagAttrTypes(), map[string]attr.Value{
				"tag_key":   types.StringValue(albTargetGroupTestTagKey),
				"tag_value": types.StringValue(albTargetGroupTestTagValue),
			}),
		}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			albTargetGroupTestTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// albTargetGroupTestUnknownComputed marks the attributes the framework plans
// as unknown on a create / update: here the user-omitted Optional+Computed
// protocol. The apply path must resolve it from the read-back.
func albTargetGroupTestUnknownComputed(m svalb.AlbTargetGroupResourceModel) svalb.AlbTargetGroupResourceModel {
	m.Protocol = types.StringUnknown()

	return m
}

// assertAlbTargetGroupModel asserts the identity, the configurable scalars
// and the read-back protocol of the model.
func assertAlbTargetGroupModel(t *testing.T, m svalb.AlbTargetGroupResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albTargetGroupTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albTargetGroupTestId)
	}
	if m.TargetType.ValueString() != albTargetGroupTestTargetType {
		t.Errorf("target_type = %q, want %q", m.TargetType.ValueString(), albTargetGroupTestTargetType)
	}
	if m.VpcId.ValueString() != albTargetGroupTestVpcId {
		t.Errorf("vpc_id = %q, want %q", m.VpcId.ValueString(), albTargetGroupTestVpcId)
	}
	if m.Protocol.ValueString() != albTargetGroupTestProtocol {
		t.Errorf("protocol = %q, want %q", m.Protocol.ValueString(), albTargetGroupTestProtocol)
	}
	if m.TargetGroupName.ValueString() != albTargetGroupTestName {
		t.Errorf("target_group_name = %q, want %q", m.TargetGroupName.ValueString(), albTargetGroupTestName)
	}
	if m.SchedulerAlgorithm.ValueString() != albTargetGroupTestScheduler {
		t.Errorf("scheduler_algorithm = %q, want %q", m.SchedulerAlgorithm.ValueString(), albTargetGroupTestScheduler)
	}

	var tags []svalb.AlbTargetGroupTagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albTargetGroupTestTagKey || tags[0].TagValue.ValueString() != albTargetGroupTestTagValue {
		t.Errorf("tags = %v, want [%q=%q]", tags, albTargetGroupTestTagKey, albTargetGroupTestTagValue)
	}

	var healthCheck svalb.AlbTargetGroupHealthCheckConfigModel
	if diags := m.HealthCheckConfig.As(context.Background(), &healthCheck, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("health_check_config: %v", diags.Errors())
	}
	if healthCheck.HealthCheckEnabled.ValueBool() != true {
		t.Errorf("health_check_enabled = %v, want true", healthCheck.HealthCheckEnabled.ValueBool())
	}
	if healthCheck.HealthCheckInterval.ValueInt64() != 5 {
		t.Errorf("health_check_interval = %v, want 5", healthCheck.HealthCheckInterval.ValueInt64())
	}
	if healthCheck.HealthCheckHost.ValueString() != albTargetGroupTestHost {
		t.Errorf("health_check_host = %q, want %q", healthCheck.HealthCheckHost.ValueString(), albTargetGroupTestHost)
	}

	var stickySession svalb.AlbTargetGroupStickySessionConfigModel
	if diags := m.StickySessionConfig.As(context.Background(), &stickySession, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("sticky_session_config: %v", diags.Errors())
	}
	if stickySession.Cookie.ValueString() != albTargetGroupTestCookie {
		t.Errorf("cookie = %q, want %q", stickySession.Cookie.ValueString(), albTargetGroupTestCookie)
	}
}

// patchAlbTargetGroupSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAlbTargetGroupSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbTargetGroupJobStatus stubs the async job query API with a fixed
// status for the fixture request id. A stub reporting the terminal state on
// the first call finishes immediately; a stub that never reports it ends at
// the short user timeout instead of the minute-scale default.
func stubAlbTargetGroupJobStatus(patches *gomonkey.Patches, albClient *albv20251030.Client, status string) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					ApiName:   albTargetGroupStr("CreateTargetGroup"),
					RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
					Status:    albTargetGroupStr(status),
				},
			},
			RequestId: albTargetGroupStr("fake-request-id"),
		}}, nil
	})
}

// stubAlbTargetGroupDescribe stubs the target group describe API with a
// fixed item list. An empty list simulates the confirmed "not found" answer.
func stubAlbTargetGroupDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, items []*albv20251030.TargetGroupOutput) {
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: items,
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})
}

// albTargetGroupTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type albTargetGroupTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbTargetGroupTestContext(t *testing.T) *albTargetGroupTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbTargetGroupResource()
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

	return &albTargetGroupTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albTargetGroupTestContext) plan(t *testing.T, m svalb.AlbTargetGroupResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albTargetGroupTestContext) state(t *testing.T, m svalb.AlbTargetGroupResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func (c *albTargetGroupTestContext) config(t *testing.T, m svalb.AlbTargetGroupResourceModel) tfsdk.Config {
	t.Helper()

	plan := c.plan(t, m)
	return tfsdk.Config{Schema: c.schema, Raw: plan.Raw}
}

// TestAlbTargetGroupMetadata verifies the registered type name.
func TestAlbTargetGroupMetadata(t *testing.T) {
	res := svalb.NewAlbTargetGroupResource()

	var metadataResp resource.MetadataResponse
	res.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_target_group" {
		t.Errorf("TypeName = %q, want %q", metadataResp.TypeName, "tencentcloud_alb_target_group")
	}
}

// TestAlbTargetGroupCreateSuccess verifies that Create sends all request
// fields, tracks the returned target group id and refreshes the state.
func TestAlbTargetGroupCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		captured = req

		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			TargetGroupId: albTargetGroupStr(albTargetGroupTestId),
			RequestId:     albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Succeeded")
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()})

	model := albTargetGroupTestUnknownComputed(albTargetGroupTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateTargetGroup request is nil")
	}
	if captured.TargetType == nil || *captured.TargetType != albTargetGroupTestTargetType {
		t.Errorf("create request target_type = %v, want %q", captured.TargetType, albTargetGroupTestTargetType)
	}
	if captured.VpcId == nil || *captured.VpcId != albTargetGroupTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, albTargetGroupTestVpcId)
	}
	if captured.Protocol != nil {
		t.Errorf("create request protocol = %v, want nil (omitted from the config)", captured.Protocol)
	}
	if captured.TargetGroupName == nil || *captured.TargetGroupName != albTargetGroupTestName {
		t.Errorf("create request target_group_name = %v, want %q", captured.TargetGroupName, albTargetGroupTestName)
	}
	if captured.SchedulerAlgorithm == nil || *captured.SchedulerAlgorithm != albTargetGroupTestScheduler {
		t.Errorf("create request scheduler_algorithm = %v, want %q", captured.SchedulerAlgorithm, albTargetGroupTestScheduler)
	}
	if captured.KeepaliveEnabled == nil || *captured.KeepaliveEnabled != false {
		t.Errorf("create request keepalive_enabled = %v, want false", captured.KeepaliveEnabled)
	}
	if captured.HealthCheckConfig == nil {
		t.Fatal("create request health_check_config is nil")
	}
	if captured.HealthCheckConfig.HealthCheckEnabled == nil || *captured.HealthCheckConfig.HealthCheckEnabled != true {
		t.Errorf("create request health_check_enabled = %v, want true", captured.HealthCheckConfig.HealthCheckEnabled)
	}
	if captured.HealthCheckConfig.HealthCheckInterval == nil || *captured.HealthCheckConfig.HealthCheckInterval != 5 {
		t.Errorf("create request health_check_interval = %v, want 5", captured.HealthCheckConfig.HealthCheckInterval)
	}
	if captured.HealthCheckConfig.HealthCheckHost == nil || *captured.HealthCheckConfig.HealthCheckHost != albTargetGroupTestHost {
		t.Errorf("create request health_check_host = %v, want %q", captured.HealthCheckConfig.HealthCheckHost, albTargetGroupTestHost)
	}
	if len(captured.HealthCheckConfig.HealthCheckCodes) != 1 || captured.HealthCheckConfig.HealthCheckCodes[0] == nil || *captured.HealthCheckConfig.HealthCheckCodes[0] != "http_2xx" {
		t.Errorf("create request health_check_codes = %v, want [http_2xx]", captured.HealthCheckConfig.HealthCheckCodes)
	}
	if captured.StickySessionConfig == nil {
		t.Fatal("create request sticky_session_config is nil")
	}
	if captured.StickySessionConfig.StickySessionEnabled == nil || *captured.StickySessionConfig.StickySessionEnabled != false {
		t.Errorf("create request sticky_session_enabled = %v, want false", captured.StickySessionConfig.StickySessionEnabled)
	}
	if captured.StickySessionConfig.Cookie == nil || *captured.StickySessionConfig.Cookie != albTargetGroupTestCookie {
		t.Errorf("create request cookie = %v, want %q", captured.StickySessionConfig.Cookie, albTargetGroupTestCookie)
	}
	if captured.StickySessionConfig.CookieTimeout == nil || *captured.StickySessionConfig.CookieTimeout != 1000 {
		t.Errorf("create request cookie_timeout = %v, want 1000", captured.StickySessionConfig.CookieTimeout)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albTargetGroupTestTagKey {
		t.Errorf("create request tags = %v, want [%q]", captured.Tags, albTargetGroupTestTagKey)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupModel(t, got)
}

// TestAlbTargetGroupCreateOmittedHealthCheckAdoptsCloud verifies the
// Optional+Computed shape of health_check_config: when the config omits it
// the plan is unknown, the create request carries none, and the state adopts
// the cloud value — an unknown value never reaches the state.
func TestAlbTargetGroupCreateOmittedHealthCheckAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		captured = req

		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			TargetGroupId: albTargetGroupStr(albTargetGroupTestId),
			RequestId:     albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Succeeded")
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()})

	model := albTargetGroupTestUnknownComputed(albTargetGroupTestModel())
	model.HealthCheckConfig = types.ObjectUnknown(albTargetGroupTestHealthCheckAttrTypes())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateTargetGroup request is nil")
	}
	if captured.HealthCheckConfig != nil {
		t.Errorf("create request health_check_config = %v, want nil (omitted from the config)", captured.HealthCheckConfig)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var healthCheck svalb.AlbTargetGroupHealthCheckConfigModel
	if diags := got.HealthCheckConfig.As(context.Background(), &healthCheck, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("health_check_config: %v", diags.Errors())
	}
	if healthCheck.HealthCheckEnabled.ValueBool() != true {
		t.Errorf("health_check_enabled = %v, want the cloud value true (planned unknown)", healthCheck.HealthCheckEnabled.ValueBool())
	}
	if healthCheck.HealthCheckInterval.ValueInt64() != 5 {
		t.Errorf("health_check_interval = %v, want the cloud value 5 (planned unknown)", healthCheck.HealthCheckInterval.ValueInt64())
	}
}

// TestAlbTargetGroupCreateOmittedStickySessionAdoptsDefaults verifies the
// apply-side of the sticky_session_config shape: when the config omits the
// object the plan is unknown and the create request carries none; the read-back
// adopts the cloud answer, and when the cloud (session persistence disabled)
// only echoes StickySessionEnabled the API-documented defaults resolve the
// unknown cookie_timeout / sticky_session_type instead of null.
func TestAlbTargetGroupCreateOmittedStickySessionAdoptsDefaults(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		captured = req

		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			TargetGroupId: albTargetGroupStr(albTargetGroupTestId),
			RequestId:     albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Succeeded")

	// The cloud answers the read-back with the disabled echo-only shape.
	disabledEchoOnly := albTargetGroupTestItem()
	disabledEchoOnly.StickySessionConfig = &albv20251030.StickySessionConfig{
		StickySessionEnabled: albTargetGroupBool(false),
	}
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{disabledEchoOnly})

	model := albTargetGroupTestUnknownComputed(albTargetGroupTestModel())
	model.StickySessionConfig = types.ObjectUnknown(albTargetGroupTestStickySessionAttrTypes())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateTargetGroup request is nil")
	}
	if captured.StickySessionConfig != nil {
		t.Errorf("create request sticky_session_config = %v, want nil (omitted from the config)", captured.StickySessionConfig)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var stickySession svalb.AlbTargetGroupStickySessionConfigModel
	if diags := got.StickySessionConfig.As(context.Background(), &stickySession, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("sticky_session_config: %v", diags.Errors())
	}
	if stickySession.StickySessionEnabled.ValueBool() != false {
		t.Errorf("sticky_session_enabled = %v, want the cloud value false (planned unknown)", stickySession.StickySessionEnabled.ValueBool())
	}
	if stickySession.CookieTimeout.ValueInt64() != 1000 {
		t.Errorf("cookie_timeout = %v, want the API default 1000 (planned unknown, cloud omitted)", stickySession.CookieTimeout.ValueInt64())
	}
	if stickySession.StickySessionType.ValueString() != "Insert" {
		t.Errorf("sticky_session_type = %q, want the API default \"Insert\" (planned unknown, cloud omitted)", stickySession.StickySessionType.ValueString())
	}
}

// TestAlbTargetGroupHealthCheckHostValidator verifies the local guard for the
// undocumented cloud rule: with health_check_enabled = true a missing
// health_check_host is a config-time error (the cloud would reject the async
// job with MissingParameter: Lack of parameter HealthCheckHost only AFTER the
// target group was created), a disabled health check needs no host, an omitted
// object is an error too (the cloud default enables the check with no host),
// and a TCP health check needs no host (the cloud accepts it).
func TestAlbTargetGroupHealthCheckHostValidator(t *testing.T) {
	ctx := newAlbTargetGroupTestContext(t)

	base := albTargetGroupTestModel()
	enabledNoHost := base
	enabledNoHost.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringNull(),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})

	config := ctx.config(t, enabledNoHost)
	validateReq := validator.ObjectRequest{
		Config:      config,
		ConfigValue: enabledNoHost.HealthCheckConfig,
		Path:        path.Root("health_check_config"),
	}
	validateResp := &validator.ObjectResponse{}
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("an enabled health check without health_check_host must fail config validation")
	}
	found := false
	for _, d := range validateResp.Diagnostics.Errors() {
		if strings.Contains(d.Summary(), "Invalid Attribute Combination") || strings.Contains(d.Detail(), "MissingParameter: Lack of parameter HealthCheckHost") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("diagnostics = %v, want the MissingParameter: Lack of parameter HealthCheckHost combination error", validateResp.Diagnostics.Errors())
	}

	// disabledNoHost: health_check_enabled = false needs no host.
	disabledNoHost := enabledNoHost
	disabledNoHost.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(false),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringNull(),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})

	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = disabledNoHost.HealthCheckConfig
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if validateResp.Diagnostics.HasError() {
		t.Errorf("a disabled health check without health_check_host must validate cleanly: %v", validateResp.Diagnostics.Errors())
	}

	// A null object is rejected too: the cloud default creates the target group
	// with health checks enabled and no host, which is the same rejected request.
	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = types.ObjectNull(albTargetGroupTestHealthCheckAttrTypes())
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("an omitted health_check_config must fail config validation: the cloud default enables health checks without a host")
	}
	if !strings.Contains(validateResp.Diagnostics.Errors()[0].Detail(), "health_check_enabled = false") {
		t.Errorf("diagnostics = %v, want a hint to set health_check_enabled = false explicitly", validateResp.Diagnostics.Errors())
	}

	// An unknown object is deferred, never failed.
	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = types.ObjectUnknown(albTargetGroupTestHealthCheckAttrTypes())
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if validateResp.Diagnostics.HasError() {
		t.Errorf("an unknown health_check_config must be deferred: %v", validateResp.Diagnostics.Errors())
	}

	// TCP needs no host: the cloud accepts an enabled TCP health check without
	// health_check_host (a TCP probe carries no HTTP Host header).
	tcpNoHost := types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringValue("TCP"),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})
	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = tcpNoHost
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if validateResp.Diagnostics.HasError() {
		t.Errorf("a TCP health check without health_check_host must validate cleanly: %v", validateResp.Diagnostics.Errors())
	}

	// An unknown protocol is deferred: it may still resolve to TCP.
	unknownProtocol := types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringUnknown(),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})
	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = unknownProtocol
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if validateResp.Diagnostics.HasError() {
		t.Errorf("an unknown health_check_protocol must be deferred: %v", validateResp.Diagnostics.Errors())
	}

	// HTTP (or the cloud default, an omitted protocol) still needs a host.
	httpNoHost := types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringValue("HTTP"),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})
	validateResp = &validator.ObjectResponse{}
	validateReq.ConfigValue = httpNoHost
	svalb.NewAlbTargetGroupHealthCheckHostRequired().ValidateObject(context.Background(), validateReq, validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("an HTTP health check without health_check_host must fail config validation")
	}
}

// TestAlbTargetGroupCreateEmptyId verifies that Create fails loudly when the
// API returns no target group id.
func TestAlbTargetGroupCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albTargetGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty target group id")
	}
}

// TestAlbTargetGroupCreateApiError verifies API failures surface as errors.
func TestAlbTargetGroupCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albTargetGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbTargetGroupCreateWaitTimeout verifies that a job which never
// reaches its terminal state ends the apply with an error once the (short)
// user timeout elapses — this exercises the `timeouts` block end to end.
func TestAlbTargetGroupCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateTargetGroupWithContext", func(_ context.Context, req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			TargetGroupId: albTargetGroupStr(albTargetGroupTestId),
			RequestId:     albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Processing")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albTargetGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the async job never reaches its terminal state")
	}
}

// TestAlbTargetGroupReadSuccess verifies Read refreshes the leaf fields.
func TestAlbTargetGroupReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var gotTargetGroupId string
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		if len(req.TargetGroupIds) != 1 || req.TargetGroupIds[0] == nil {
			t.Errorf("expected the target group id filter to be passed")
		} else {
			gotTargetGroupId = *req.TargetGroupIds[0]
		}

		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()},
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTargetGroupId != albTargetGroupTestId {
		t.Errorf("DescribeTargetGroups called with %q, want %q", gotTargetGroupId, albTargetGroupTestId)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupModel(t, got)
}

// TestAlbTargetGroupReadDetectsTagsDrift verifies a user-configurable
// collection is refreshed from the cloud: the state holds the fixture tag,
// the cloud now answers a drifted tag, and Read must record the cloud value,
// so a change made outside Terraform shows up in the next plan.
func TestAlbTargetGroupReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		drifted := albTargetGroupTestItem()
		drifted.Tags = []*albv20251030.TagInfo{
			{TagKey: albTargetGroupStr(albTargetGroupTestDriftedTagKey), TagValue: albTargetGroupStr(albTargetGroupTestDriftedTagVal)},
		}

		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: []*albv20251030.TargetGroupOutput{drifted},
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var tags []svalb.AlbTargetGroupTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != albTargetGroupTestDriftedTagKey {
		t.Errorf("tags = %v, want the cloud value [%q]", tags, albTargetGroupTestDriftedTagKey)
	}
}

// TestAlbTargetGroupModifyPlanKeepsUnsetAttributes verifies the D3 fix: the
// framework marks every config-null Computed attribute unknown whenever the
// proposed plan differs from the prior state, which made an omitted attribute
// plan `-> (known after apply)` on every run and never converge. ModifyPlan
// restores the prior state value for the attributes the configuration omits,
// so a plan over an unchanged configuration is a no-op, while a configured
// value still produces a real diff.
func TestAlbTargetGroupModifyPlanKeepsUnsetAttributes(t *testing.T) {
	ctxT := newAlbTargetGroupTestContext(t)

	state := svalb.AlbTargetGroupResourceModel{
		Id:                 types.StringValue(albTargetGroupTestId),
		TargetType:         types.StringValue(albTargetGroupTestTargetType),
		VpcId:              types.StringValue(albTargetGroupTestVpcId),
		Protocol:           types.StringValue(albTargetGroupTestProtocol),
		TargetGroupName:    types.StringValue(albTargetGroupTestName),
		SchedulerAlgorithm: types.StringValue(albTargetGroupTestScheduler),
		KeepaliveEnabled:   types.BoolValue(false),
		HealthCheckConfig: types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
			"health_check_enabled":             types.BoolValue(false),
			"health_check_codes":               types.SetNull(types.StringType),
			"health_check_healthy_threshold":   types.Int64Value(2),
			"health_check_host":                types.StringNull(),
			"health_check_http_version":        types.StringNull(),
			"health_check_interval":            types.Int64Value(5),
			"health_check_method":              types.StringNull(),
			"health_check_path":                types.StringNull(),
			"health_check_port":                types.Int64Value(0),
			"health_check_protocol":            types.StringNull(),
			"health_check_timeout":             types.Int64Value(2),
			"health_check_unhealthy_threshold": types.Int64Value(2),
		}),
		StickySessionConfig: types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
			"sticky_session_enabled": types.BoolValue(false),
			"cookie":                 types.StringNull(),
			"cookie_timeout":         types.Int64Value(1000),
			"sticky_session_type":    types.StringValue("Insert"),
		}),
		Tags:     types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectNull(albTargetGroupTestTimeoutsAttrTypes())},
	}

	// The plan after MarkComputedNilsAsUnknown: every attribute the config
	// omits is unknown, exactly what Terraform core proposes. protocol and
	// tags already carry a UseStateForUnknown plan modifier, so the framework
	// has restored the prior state value for them before ModifyPlan runs; the
	// other attributes have no modifier, which is what ModifyPlan repairs.
	plan := state
	plan.TargetGroupName = types.StringUnknown()
	plan.SchedulerAlgorithm = types.StringUnknown()
	plan.KeepaliveEnabled = types.BoolUnknown()
	plan.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(false),
		"health_check_codes":               types.SetUnknown(types.StringType),
		"health_check_healthy_threshold":   types.Int64Unknown(),
		"health_check_host":                types.StringUnknown(),
		"health_check_http_version":        types.StringUnknown(),
		"health_check_interval":            types.Int64Unknown(),
		"health_check_method":              types.StringUnknown(),
		"health_check_path":                types.StringUnknown(),
		"health_check_port":                types.Int64Unknown(),
		"health_check_protocol":            types.StringUnknown(),
		"health_check_timeout":             types.Int64Unknown(),
		"health_check_unhealthy_threshold": types.Int64Unknown(),
	})
	plan.StickySessionConfig = types.ObjectUnknown(albTargetGroupTestStickySessionAttrTypes())

	// The configuration only sets the two Required attributes and the required
	// health_check_enabled leaf: protocol / target_group_name /
	// scheduler_algorithm / keepalive_enabled / sticky_session_config / tags
	// and the eleven optional health check leaves are omitted.
	config := plan
	config.Protocol = types.StringNull()
	config.TargetGroupName = types.StringNull()
	config.SchedulerAlgorithm = types.StringNull()
	config.KeepaliveEnabled = types.BoolNull()
	config.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(false),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringNull(),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringNull(),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})
	config.StickySessionConfig = types.ObjectNull(albTargetGroupTestStickySessionAttrTypes())
	config.Tags = types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()})

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, config),
			Plan:   ctxT.plan(t, plan),
			State:  ctxT.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}

	if !got.TargetGroupName.Equal(state.TargetGroupName) {
		t.Errorf("target_group_name = %v, want the prior state value %v", got.TargetGroupName, state.TargetGroupName)
	}
	if !got.SchedulerAlgorithm.Equal(state.SchedulerAlgorithm) {
		t.Errorf("scheduler_algorithm = %v, want the prior state value %v", got.SchedulerAlgorithm, state.SchedulerAlgorithm)
	}
	if !got.KeepaliveEnabled.Equal(state.KeepaliveEnabled) {
		t.Errorf("keepalive_enabled = %v, want the prior state value %v", got.KeepaliveEnabled, state.KeepaliveEnabled)
	}
	if !got.StickySessionConfig.Equal(state.StickySessionConfig) {
		t.Errorf("sticky_session_config = %v, want the prior state value %v", got.StickySessionConfig, state.StickySessionConfig)
	}
	if !got.HealthCheckConfig.Equal(state.HealthCheckConfig) {
		t.Errorf("health_check_config = %v, want the prior state value %v", got.HealthCheckConfig, state.HealthCheckConfig)
	}
	if !got.Tags.Equal(state.Tags) {
		t.Errorf("tags = %v, want the prior state value %v", got.Tags, state.Tags)
	}

	// A configured value still produces a real diff: the plan value wins.
	changedPlan := plan
	changedPlan.TargetGroupName = types.StringValue(albTargetGroupTestRenamedName)
	changedConfig := config
	changedConfig.TargetGroupName = types.StringValue(albTargetGroupTestRenamedName)

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, changedPlan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, changedConfig),
			Plan:   ctxT.plan(t, changedPlan),
			State:  ctxT.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if got.TargetGroupName.ValueString() != albTargetGroupTestRenamedName {
		t.Errorf("target_group_name = %q, want the configured %q", got.TargetGroupName.ValueString(), albTargetGroupTestRenamedName)
	}

	// A partially configured nested object keeps the configured leaf and
	// restores the omitted ones from state.
	partialPlan := plan
	partialPlan.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetUnknown(types.StringType),
		"health_check_healthy_threshold":   types.Int64Unknown(),
		"health_check_host":                types.StringValue(albTargetGroupTestHost),
		"health_check_http_version":        types.StringUnknown(),
		"health_check_interval":            types.Int64Unknown(),
		"health_check_method":              types.StringUnknown(),
		"health_check_path":                types.StringUnknown(),
		"health_check_port":                types.Int64Unknown(),
		"health_check_protocol":            types.StringUnknown(),
		"health_check_timeout":             types.Int64Unknown(),
		"health_check_unhealthy_threshold": types.Int64Unknown(),
	})
	partialConfig := config
	partialConfig.HealthCheckConfig = types.ObjectValueMust(albTargetGroupTestHealthCheckAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             types.BoolValue(true),
		"health_check_codes":               types.SetNull(types.StringType),
		"health_check_healthy_threshold":   types.Int64Null(),
		"health_check_host":                types.StringValue(albTargetGroupTestHost),
		"health_check_http_version":        types.StringNull(),
		"health_check_interval":            types.Int64Null(),
		"health_check_method":              types.StringNull(),
		"health_check_path":                types.StringNull(),
		"health_check_port":                types.Int64Null(),
		"health_check_protocol":            types.StringNull(),
		"health_check_timeout":             types.Int64Null(),
		"health_check_unhealthy_threshold": types.Int64Null(),
	})

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, partialPlan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, partialConfig),
			Plan:   ctxT.plan(t, partialPlan),
			State:  ctxT.state(t, state),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	var gotPartial svalb.AlbTargetGroupResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &gotPartial); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	var hc svalb.AlbTargetGroupHealthCheckConfigModel
	if diags := gotPartial.HealthCheckConfig.As(context.Background(), &hc, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("health_check_config: %v", diags.Errors())
	}
	if hc.HealthCheckEnabled.ValueBool() != true || hc.HealthCheckHost.ValueString() != albTargetGroupTestHost {
		t.Errorf("configured leaves changed: enabled=%v host=%v", hc.HealthCheckEnabled, hc.HealthCheckHost)
	}
	if hc.HealthCheckInterval.IsUnknown() || hc.HealthCheckInterval.ValueInt64() != 5 {
		t.Errorf("health_check_interval = %v, want the prior state value 5 (omitted leaf)", hc.HealthCheckInterval)
	}
}

// TestAlbTargetGroupModifyPlanReconcilesTimeoutsSpelling verifies the shared
// fw.TimeoutsModifyPlan helper is wired into this resource's ModifyPlan: a
// `timeouts` stage whose configured duration equals the recorded one but is
// spelled differently (`15m` config vs `15m0s` state) keeps the state spelling,
// so the plan reports no change, while a genuinely different duration and a
// stage absent from state keep the normal plan.
func TestAlbTargetGroupModifyPlanReconcilesTimeoutsSpelling(t *testing.T) {
	ctxT := newAlbTargetGroupTestContext(t)

	base := svalb.AlbTargetGroupResourceModel{
		Id:                 types.StringValue(albTargetGroupTestId),
		TargetType:         types.StringValue(albTargetGroupTestTargetType),
		VpcId:              types.StringValue(albTargetGroupTestVpcId),
		Protocol:           types.StringValue(albTargetGroupTestProtocol),
		TargetGroupName:    types.StringValue(albTargetGroupTestName),
		SchedulerAlgorithm: types.StringValue(albTargetGroupTestScheduler),
		KeepaliveEnabled:   types.BoolValue(false),
		HealthCheckConfig:  types.ObjectNull(albTargetGroupTestHealthCheckAttrTypes()),
		StickySessionConfig: types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
			"sticky_session_enabled": types.BoolValue(false),
			"cookie":                 types.StringNull(),
			"cookie_timeout":         types.Int64Value(1000),
			"sticky_session_type":    types.StringValue("Insert"),
		}),
		Tags: types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(albTargetGroupTestTimeoutsAttrTypes(), map[string]attr.Value{
			"create": types.StringValue("15m0s"),
			"update": types.StringValue("15m0s"),
			"delete": types.StringNull(),
		})},
	}

	// The user re-spelled the same duration in the config (`15m`); Terraform
	// proposes the config spelling for create/update, and a `+ delete` line
	// for the stage state does not know.
	config := base
	config.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(albTargetGroupTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue("15m"),
		"update": types.StringValue("15m"),
		"delete": types.StringValue("15m"),
	})}
	plan := base
	plan.Timeouts = config.Timeouts

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, config),
			Plan:   ctxT.plan(t, plan),
			State:  ctxT.state(t, base),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if got.Timeouts.Object.Attributes()["create"].(types.String).ValueString() != "15m0s" {
		t.Errorf("timeouts.create = %v, want the state spelling 15m0s (same duration)", got.Timeouts.Object.Attributes()["create"])
	}
	if got.Timeouts.Object.Attributes()["update"].(types.String).ValueString() != "15m0s" {
		t.Errorf("timeouts.update = %v, want the state spelling 15m0s (same duration)", got.Timeouts.Object.Attributes()["update"])
	}
	// The delete stage is absent from state: nothing to reconcile.
	if !got.Timeouts.Object.Attributes()["delete"].(types.String).Equal(types.StringValue("15m")) {
		t.Errorf("timeouts.delete = %v, want the configured 15m (no state value)", got.Timeouts.Object.Attributes()["delete"])
	}

	// A genuinely different duration still produces the normal diff.
	changed := config
	changed.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(albTargetGroupTestTimeoutsAttrTypes(), map[string]attr.Value{
		"create": types.StringValue("20m"),
		"update": types.StringValue("15m"),
		"delete": types.StringValue("15m"),
	})}
	changedPlan := plan
	changedPlan.Timeouts = changed.Timeouts

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, changedPlan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, changed),
			Plan:   ctxT.plan(t, changedPlan),
			State:  ctxT.state(t, base),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if got.Timeouts.Object.Attributes()["create"].(types.String).ValueString() != "20m" {
		t.Errorf("timeouts.create = %v, want the configured 20m (genuinely different duration)", got.Timeouts.Object.Attributes()["create"])
	}
}

// TestAlbTargetGroupModifyPlanDropsUnrestorableCookie verifies the D2 import
// fix: DescribeTargetGroups never echoes cookie back, so after an import the
// prior state holds no cookie while the configuration sets one. ModifyPlan
// clears the planned cookie in that case so the import does not show a
// permanent null -> value diff; once the state holds a cookie (normal
// apply/update), a changed value still produces a real diff.
func TestAlbTargetGroupModifyPlanDropsUnrestorableCookie(t *testing.T) {
	ctxT := newAlbTargetGroupTestContext(t)

	base := svalb.AlbTargetGroupResourceModel{
		Id:                 types.StringValue(albTargetGroupTestId),
		TargetType:         types.StringValue(albTargetGroupTestTargetType),
		VpcId:              types.StringValue(albTargetGroupTestVpcId),
		Protocol:           types.StringValue(albTargetGroupTestProtocol),
		TargetGroupName:    types.StringValue(albTargetGroupTestName),
		SchedulerAlgorithm: types.StringValue(albTargetGroupTestScheduler),
		KeepaliveEnabled:   types.BoolValue(false),
		HealthCheckConfig:  types.ObjectNull(albTargetGroupTestHealthCheckAttrTypes()),
		StickySessionConfig: types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
			"sticky_session_enabled": types.BoolValue(false),
			"cookie":                 types.StringNull(),
			"cookie_timeout":         types.Int64Value(1000),
			"sticky_session_type":    types.StringValue("Insert"),
		}),
		Tags:     types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectNull(albTargetGroupTestTimeoutsAttrTypes())},
	}

	// The import path: prior state has no cookie, the config sets one.
	config := base
	config.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringValue("tf-example-cookie"),
		"cookie_timeout":         types.Int64Null(),
		"sticky_session_type":    types.StringNull(),
	})
	plan := base
	plan.StickySessionConfig = config.StickySessionConfig

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, config),
			Plan:   ctxT.plan(t, plan),
			State:  ctxT.state(t, base),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	var sticky svalb.AlbTargetGroupStickySessionConfigModel
	if diags := got.StickySessionConfig.As(context.Background(), &sticky, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("sticky_session_config: %v", diags.Errors())
	}
	if !sticky.Cookie.IsNull() {
		t.Errorf("cookie = %v, want null (import path: state has no cookie, so the plan must not show a diff)", sticky.Cookie)
	}

	// Once the state holds a cookie, a changed value still produces a diff.
	stateWithCookie := base
	stateWithCookie.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringValue("old-cookie"),
		"cookie_timeout":         types.Int64Value(1000),
		"sticky_session_type":    types.StringValue("Insert"),
	})
	plan2 := stateWithCookie
	plan2.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringValue("new-cookie"),
		"cookie_timeout":         types.Int64Null(),
		"sticky_session_type":    types.StringNull(),
	})

	modifyResp = &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan2)
	svalb.NewAlbTargetGroupResource().(resource.ResourceWithModifyPlan).ModifyPlan(
		context.Background(),
		resource.ModifyPlanRequest{
			Config: ctxT.config(t, plan2),
			Plan:   ctxT.plan(t, plan2),
			State:  ctxT.state(t, stateWithCookie),
		},
		modifyResp,
	)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if diags := got.StickySessionConfig.As(context.Background(), &sticky, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("sticky_session_config: %v", diags.Errors())
	}
	if sticky.Cookie.ValueString() != "new-cookie" {
		t.Errorf("cookie = %v, want the configured %q (state already holds a cookie, so a change is a real diff)", sticky.Cookie, "new-cookie")
	}
}

// TestAlbTargetGroupImportStickySessionNoDiff verifies the import-path shape
// of the sticky_session_config bug: the cloud only echoes StickySessionEnabled
// when session persistence is disabled, so a Read over an import-only state
// (no previous values) must record the API-documented defaults for
// cookie_timeout (1000) and sticky_session_type (Insert) instead of null —
// otherwise every plan after an import shows a permanent null -> value diff
// on the Optional+Computed leaves.
func TestAlbTargetGroupImportStickySessionNoDiff(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	// The cloud answer of a session-persistence-disabled target group: only
	// StickySessionEnabled comes back, every other sub-field is omitted.
	disabledEchoOnly := albTargetGroupTestItem()
	disabledEchoOnly.StickySessionConfig = &albv20251030.StickySessionConfig{
		StickySessionEnabled: albTargetGroupBool(false),
	}
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{disabledEchoOnly})

	// The import-only state carries nothing but the id: every other attribute
	// is the typed null of its schema attribute.
	imported := albTargetGroupTestModel()
	imported.Protocol = types.StringNull()
	imported.TargetGroupName = types.StringNull()
	imported.SchedulerAlgorithm = types.StringNull()
	imported.KeepaliveEnabled = types.BoolNull()
	imported.HealthCheckConfig = types.ObjectNull(albTargetGroupTestHealthCheckAttrTypes())
	imported.StickySessionConfig = types.ObjectNull(albTargetGroupTestStickySessionAttrTypes())
	imported.Tags = types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTestTagAttrTypes()})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var stickySession svalb.AlbTargetGroupStickySessionConfigModel
	if diags := got.StickySessionConfig.As(context.Background(), &stickySession, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("sticky_session_config: %v", diags.Errors())
	}
	if stickySession.StickySessionEnabled.ValueBool() != false {
		t.Errorf("sticky_session_enabled = %v, want the cloud value false", stickySession.StickySessionEnabled.ValueBool())
	}
	if stickySession.CookieTimeout.ValueInt64() != 1000 {
		t.Errorf("cookie_timeout = %v, want the API default %d (no diff after an import)", stickySession.CookieTimeout.ValueInt64(), 1000)
	}
	if stickySession.StickySessionType.ValueString() != "Insert" {
		t.Errorf("sticky_session_type = %q, want the API default %q (no diff after an import)", stickySession.StickySessionType.ValueString(), "Insert")
	}

	// A subsequent Read over the refreshed state keeps the defaults stable:
	// the second refresh must not turn them back into nulls.
	var readResp2 resource.ReadResponse
	readResp2.State = readResp.State
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: readResp.State}, &readResp2)
	if readResp2.Diagnostics.HasError() {
		t.Fatalf("second Read failed: %v", readResp2.Diagnostics.Errors())
	}

	var got2 svalb.AlbTargetGroupResourceModel
	if diags := readResp2.State.Get(context.Background(), &got2); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got2.StickySessionConfig.Equal(got.StickySessionConfig) {
		t.Errorf("sticky_session_config = %v, want the unchanged %v", got2.StickySessionConfig, got.StickySessionConfig)
	}
}

// TestAlbTargetGroupReadNotFound verifies that a describe list without the
// tracked target group drops the resource from state (confirmed not-found).
func TestAlbTargetGroupReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	stubAlbTargetGroupDescribe(patches, albClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the target group is confirmed gone")
	}
}

// TestAlbTargetGroupReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it).
func TestAlbTargetGroupReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestAlbTargetGroupUpdateSuccess verifies Update sends the PLANNED value to
// the modify request, waits for the job, keeps every KNOWN planned value
// verbatim and resolves the UNKNOWN Computed values from the read-back.
func TestAlbTargetGroupUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyTargetGroupAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyTargetGroupAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyTargetGroupAttributesRequest) (*albv20251030.ModifyTargetGroupAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyTargetGroupAttributesResponse{Response: &albv20251030.ModifyTargetGroupAttributesResponseParams{
			RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Succeeded")
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		normalized := albTargetGroupTestItem()
		// The cloud echoes a name DIFFERENT from the plan: a KNOWN planned
		// value must still be written back verbatim.
		normalized.TargetGroupName = albTargetGroupStr(albTargetGroupTestNormalizedName)

		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: []*albv20251030.TargetGroupOutput{normalized},
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	plannedModel := albTargetGroupTestModel()
	plannedModel.TargetGroupName = types.StringValue(albTargetGroupTestRenamedName)
	plannedModel.Protocol = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albTargetGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyTargetGroupAttributes request is nil")
	}
	if captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTestId {
		t.Errorf("update request target_group_id = %v, want %q", captured.TargetGroupId, albTargetGroupTestId)
	}
	if captured.TargetGroupName == nil || *captured.TargetGroupName != albTargetGroupTestRenamedName {
		t.Errorf("update request target_group_name = %v, want the planned %q", captured.TargetGroupName, albTargetGroupTestRenamedName)
	}
	if captured.SchedulerAlgorithm == nil || *captured.SchedulerAlgorithm != albTargetGroupTestScheduler {
		t.Errorf("update request scheduler_algorithm = %v, want the planned %q", captured.SchedulerAlgorithm, albTargetGroupTestScheduler)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albTargetGroupTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albTargetGroupTestId)
	}
	if got.TargetGroupName.ValueString() != albTargetGroupTestRenamedName {
		t.Errorf("target_group_name = %q, want the planned value %q (never the diverging cloud value)", got.TargetGroupName.ValueString(), albTargetGroupTestRenamedName)
	}
	if got.Protocol.ValueString() != albTargetGroupTestProtocol {
		t.Errorf("protocol = %q, want the read-back value %q (planned unknown)", got.Protocol.ValueString(), albTargetGroupTestProtocol)
	}
}

// TestAlbTargetGroupUpdateTimeoutsOnly verifies that a plan differing from
// the state in the `timeouts` block alone calls NO write API: no attribute
// the modify API covers changed, so the call would be a pointless no-change
// request. The read-back still runs and the new timeouts are persisted.
// TestAlbTargetGroupUpdateSendsConfiguredCookieWhenPlanCookieIsNull covers
// D5: ModifyPlan clears the planned cookie on the import path (the prior
// state has none because DescribeTargetGroups never echoes cookie back), so
// Update must still send the cookie the configuration sets. Otherwise the
// configured value would never reach the cloud and would be silently
// ignored forever.
func TestAlbTargetGroupUpdateSendsConfiguredCookieWhenPlanCookieIsNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyTargetGroupAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyTargetGroupAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyTargetGroupAttributesRequest) (*albv20251030.ModifyTargetGroupAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyTargetGroupAttributesResponse{Response: &albv20251030.ModifyTargetGroupAttributesResponseParams{
			RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	stubAlbTargetGroupJobStatus(patches, albClient, "Succeeded")
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()})

	// The state after an import: no cookie recorded in state.
	stateModel := albTargetGroupTestModel()
	stateModel.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringNull(),
		"cookie_timeout":         types.Int64Value(1000),
		"sticky_session_type":    types.StringValue("Insert"),
	})

	// The plan after ModifyPlan: the cookie was cleared to null, and another
	// attribute (target_group_name) is the change that triggers the Update.
	plannedModel := stateModel
	plannedModel.TargetGroupName = types.StringValue(albTargetGroupTestRenamedName)
	plannedModel.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringNull(),
		"cookie_timeout":         types.Int64Value(1000),
		"sticky_session_type":    types.StringValue("Insert"),
	})

	// The configuration sets the cookie the state could not learn.
	configModel := plannedModel
	configModel.StickySessionConfig = types.ObjectValueMust(albTargetGroupTestStickySessionAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": types.BoolValue(false),
		"cookie":                 types.StringValue(albTargetGroupTestCookie),
		"cookie_timeout":         types.Int64Null(),
		"sticky_session_type":    types.StringNull(),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:   ctx.plan(t, plannedModel),
			State:  ctx.state(t, stateModel),
			Config: ctx.config(t, configModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyTargetGroupAttributes request is nil")
	}
	if captured.StickySessionConfig == nil {
		t.Fatal("update request sticky_session_config is nil")
	}
	if captured.StickySessionConfig.Cookie == nil || *captured.StickySessionConfig.Cookie != albTargetGroupTestCookie {
		t.Errorf("update request cookie = %v, want the configured %q", captured.StickySessionConfig.Cookie, albTargetGroupTestCookie)
	}
}

func TestAlbTargetGroupUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyTargetGroupAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyTargetGroupAttributesRequest) (*albv20251030.ModifyTargetGroupAttributesResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubAlbTargetGroupDescribe(patches, albClient, []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()})

	plannedModel := albTargetGroupTestModel()
	// Computed and config-omitted Optional+Computed values are planned
	// unknown whenever the plan changes. The unknown values are NOT changes:
	// they must not trigger the modify API, and the read-back resolves them.
	plannedModel.Protocol = types.StringUnknown()
	plannedModel.TargetGroupName = types.StringUnknown()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albTargetGroupTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("7s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albTargetGroupTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyTargetGroupAttributes was called %d time(s) for a timeouts-only change", modifyCalls)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupModel(t, got)
}

// TestAlbTargetGroupDeleteSuccess verifies Delete sends the delete request
// with the tracked id and then waits for the async job to succeed.
func TestAlbTargetGroupDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteTargetGroupsRequest
	patches.ApplyMethodFunc(albClient, "DeleteTargetGroupsWithContext", func(_ context.Context, req *albv20251030.DeleteTargetGroupsRequest) (*albv20251030.DeleteTargetGroupsResponse, error) {
		captured = req

		return &albv20251030.DeleteTargetGroupsResponse{Response: &albv20251030.DeleteTargetGroupsResponseParams{
			RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
		}}, nil
	})
	jobCalls := 0
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		jobCalls++

		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					ApiName:   albTargetGroupStr("DeleteTargetGroups"),
					RequestId: albTargetGroupStr(albTargetGroupTestRequestId),
					Status:    albTargetGroupStr("Succeeded"),
				},
			},
			RequestId: albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albTargetGroupTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteTargetGroups request is nil")
	}
	if len(captured.TargetGroupIds) != 1 || captured.TargetGroupIds[0] == nil || *captured.TargetGroupIds[0] != albTargetGroupTestId {
		t.Errorf("delete request target_group_ids = %v, want [%q]", captured.TargetGroupIds, albTargetGroupTestId)
	}
	if jobCalls < 1 {
		t.Error("the async job wait path was not exercised")
	}
}
