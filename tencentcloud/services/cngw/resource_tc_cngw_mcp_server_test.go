package cngw_test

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

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwMcpServerTestGatewayId      = "gateway-12345"
	cngwMcpServerTestServerId       = "mcp-server-12345"
	cngwMcpServerTestId             = cngwMcpServerTestGatewayId + "#" + cngwMcpServerTestServerId
	cngwMcpServerTestName           = "tf-example-mcp-server"
	cngwMcpServerTestDisplayName    = "tf-example-mcp-server-display"
	cngwMcpServerTestRenamedDisplay = "tf-example-mcp-server-renamed"
	cngwMcpServerTestCloudDisplay   = "tf-example-mcp-server-normalized"
	cngwMcpServerTestServerType     = "MCP"
	cngwMcpServerTestTransport      = "StreamableHttp"
	cngwMcpServerTestUpstreamType   = "HostIP"
	cngwMcpServerTestUpstreamHost   = "upstream.example.com"
	cngwMcpServerTestUpstreamPort   = 8080
	cngwMcpServerTestDescription    = "created by terraform"
	cngwMcpServerTestCloudDesc      = "normalized by the cloud"
)

// cngwMcpServerTestStr returns a pointer to the given string.
func cngwMcpServerTestStr(v string) *string { return &v }

// cngwMcpServerTestUint64 returns a pointer to the given uint64.
func cngwMcpServerTestUint64(v uint64) *uint64 { return &v }

// cngwMcpServerTestBool returns a pointer to the given bool.
func cngwMcpServerTestBool(v bool) *bool { return &v }

// cngwMcpServerTestItem builds the Describe response item.
func cngwMcpServerTestItem() *cngwv20230418.AIGWMCPServer {
	return &cngwv20230418.AIGWMCPServer{
		ServerId:          cngwMcpServerTestStr(cngwMcpServerTestServerId),
		Name:              cngwMcpServerTestStr(cngwMcpServerTestName),
		DisplayName:       cngwMcpServerTestStr(cngwMcpServerTestDisplayName),
		ServerType:        cngwMcpServerTestStr(cngwMcpServerTestServerType),
		Transport:         cngwMcpServerTestStr(cngwMcpServerTestTransport),
		UpstreamType:      cngwMcpServerTestStr(cngwMcpServerTestUpstreamType),
		Description:       cngwMcpServerTestStr(cngwMcpServerTestDescription),
		Timeout:           cngwMcpServerTestUint64(30000),
		RetryCount:        cngwMcpServerTestUint64(2),
		EnableHealthCheck: cngwMcpServerTestBool(true),
		PreserveHost:      cngwMcpServerTestBool(false),
		UpstreamInfo: &cngwv20230418.AIGWMCPUpstreamInfoDetail{
			Host: cngwMcpServerTestStr(cngwMcpServerTestUpstreamHost),
			Port: cngwMcpServerTestUint64(cngwMcpServerTestUpstreamPort),
		},
		SessionConfig: &cngwv20230418.AIGWMCPSessionConfig{
			SessionStorage: cngwMcpServerTestStr("memory"),
		},
		HealthCheck: &cngwv20230418.AIGWHealthCheckSetting{
			HealthCheckType:             cngwMcpServerTestStr("HTTP"),
			HealthCheckIntervalSecond:   cngwMcpServerTestUint64(10),
			HealthCheckTimeout:          cngwMcpServerTestUint64(5),
			HealthCheckFailThreshold:    cngwMcpServerTestUint64(3),
			HealthCheckRecoverThreshold: cngwMcpServerTestUint64(2),
		},
		LogConfig: &cngwv20230418.AIGWLogConfig{
			EnableRequestLogPayloads: cngwMcpServerTestBool(false),
		},
		ParamRewriteConfig: &cngwv20230418.AIGWMCPServerParamRewriteConfig{
			Enable: cngwMcpServerTestBool(false),
		},
		ResponseContentType: cngwMcpServerTestStr("application/json"),
		MappingConfig: &cngwv20230418.AIGWDBMappingConfig{
			Mode: cngwMcpServerTestStr("table"),
		},
	}
}

// cngwMcpServerTestUpstreamTlsAttrTypes mirrors tls_config.
func cngwMcpServerTestUpstreamTlsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tls_verify":           types.BoolType,
		"client_cert_id":       types.StringType,
		"upstream_ca_cert_ids": types.SetType{ElemType: types.StringType},
	}
}

// cngwMcpServerTestUpstreamInfoAttrTypes mirrors upstream_info.
func cngwMcpServerTestUpstreamInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"source_id":        types.StringType,
		"namespace":        types.StringType,
		"mcp_server_id":    types.StringType,
		"protocol":         types.StringType,
		"host":             types.StringType,
		"port":             types.Int64Type,
		"service_id":       types.StringType,
		"service_group":    types.StringType,
		"mcp_endpoint":     types.StringType,
		"message_endpoint": types.StringType,
		"tls_config":       types.ObjectType{AttrTypes: cngwMcpServerTestUpstreamTlsAttrTypes()},
	}
}

// cngwMcpServerTestRedisConfigAttrTypes mirrors redis_config.
func cngwMcpServerTestRedisConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host":            types.StringType,
		"port":            types.Int64Type,
		"username":        types.StringType,
		"password":        types.StringType,
		"redis_config_id": types.StringType,
		"type":            types.StringType,
	}
}

// cngwMcpServerTestSessionConfigAttrTypes mirrors session_config.
func cngwMcpServerTestSessionConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"session_storage": types.StringType,
		"redis_config":    types.ObjectType{AttrTypes: cngwMcpServerTestRedisConfigAttrTypes()},
	}
}

// cngwMcpServerTestHealthCheckAttrTypes mirrors health_check.
func cngwMcpServerTestHealthCheckAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"health_check_type":              types.StringType,
		"health_check_interval_second":   types.Int64Type,
		"health_check_timeout":           types.Int64Type,
		"health_check_fail_threshold":    types.Int64Type,
		"health_check_recover_threshold": types.Int64Type,
		"health_check_path":              types.StringType,
		"health_check_method":            types.StringType,
		"healthy_http_status_ranges":     types.SetType{ElemType: types.StringType},
		"healthy_http_statuses":          types.SetType{ElemType: types.Int64Type},
		"healthy_status_mode":            types.StringType,
	}
}

// cngwMcpServerTestLogConfigAttrTypes mirrors log_config.
func cngwMcpServerTestLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_request_log_payloads":            types.BoolType,
		"enable_response_log_payloads":           types.BoolType,
		"request_log_payload_max_size":           types.Int64Type,
		"response_log_payload_max_size":          types.Int64Type,
		"request_log_payload_mode":               types.StringType,
		"response_log_payload_mode":              types.StringType,
		"request_log_payload_truncation_policy":  types.StringType,
		"response_log_payload_truncation_policy": types.StringType,
	}
}

// cngwMcpServerTestParamRewriteHeaderAttrType mirrors one headers element.
func cngwMcpServerTestParamRewriteHeaderAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"operate": types.StringType,
		"key":     types.StringType,
		"value":   types.StringType,
	}}
}

// cngwMcpServerTestParamRewriteRequestAttrTypes mirrors request.
func cngwMcpServerTestParamRewriteRequestAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"headers": types.ListType{ElemType: cngwMcpServerTestParamRewriteHeaderAttrType()},
	}
}

// cngwMcpServerTestParamRewriteConfigAttrTypes mirrors param_rewrite_config.
func cngwMcpServerTestParamRewriteConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":  types.BoolType,
		"request": types.ObjectType{AttrTypes: cngwMcpServerTestParamRewriteRequestAttrTypes()},
	}
}

// cngwMcpServerTestMappingConfigAttrTypes mirrors mapping_config.
func cngwMcpServerTestMappingConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":        types.StringType,
		"source_id":   types.StringType,
		"database":    types.StringType,
		"source_name": types.StringType,
	}
}

// cngwMcpServerTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func cngwMcpServerTestModel() svcngw.CngwMcpServerResourceModel {
	return svcngw.CngwMcpServerResourceModel{
		Id:                types.StringValue(cngwMcpServerTestId),
		GatewayId:         types.StringValue(cngwMcpServerTestGatewayId),
		ServerId:          types.StringValue(cngwMcpServerTestServerId),
		Name:              types.StringValue(cngwMcpServerTestName),
		DisplayName:       types.StringValue(cngwMcpServerTestDisplayName),
		ServerType:        types.StringValue(cngwMcpServerTestServerType),
		Transport:         types.StringValue(cngwMcpServerTestTransport),
		UpstreamType:      types.StringValue(cngwMcpServerTestUpstreamType),
		Timeout:           types.Int64Value(30000),
		RetryCount:        types.Int64Value(2),
		Description:       types.StringValue(cngwMcpServerTestDescription),
		EnableHealthCheck: types.BoolValue(true),
		PreserveHost:      types.BoolValue(false),
		UpstreamInfo: types.ObjectValueMust(cngwMcpServerTestUpstreamInfoAttrTypes(), map[string]attr.Value{
			"source_id":        types.StringNull(),
			"namespace":        types.StringNull(),
			"mcp_server_id":    types.StringNull(),
			"protocol":         types.StringNull(),
			"host":             types.StringValue(cngwMcpServerTestUpstreamHost),
			"port":             types.Int64Value(cngwMcpServerTestUpstreamPort),
			"service_id":       types.StringNull(),
			"service_group":    types.StringNull(),
			"mcp_endpoint":     types.StringNull(),
			"message_endpoint": types.StringNull(),
			"tls_config":       types.ObjectNull(cngwMcpServerTestUpstreamTlsAttrTypes()),
		}),
		SessionConfig:       types.ObjectNull(cngwMcpServerTestSessionConfigAttrTypes()),
		HealthCheck:         types.ObjectNull(cngwMcpServerTestHealthCheckAttrTypes()),
		LogConfig:           types.ObjectNull(cngwMcpServerTestLogConfigAttrTypes()),
		ParamRewriteConfig:  types.ObjectNull(cngwMcpServerTestParamRewriteConfigAttrTypes()),
		ResponseContentType: types.StringNull(),
		MappingConfig:       types.ObjectNull(cngwMcpServerTestMappingConfigAttrTypes()),
	}
}

// cngwMcpServerTestUnknownComputed marks the config-omitted Optional+Computed
// attributes unknown, the way the framework plans them. Attributes the fixture
// configures stay KNOWN and must be kept verbatim.
func cngwMcpServerTestUnknownComputed(m svcngw.CngwMcpServerResourceModel) svcngw.CngwMcpServerResourceModel {
	m.SessionConfig = types.ObjectUnknown(cngwMcpServerTestSessionConfigAttrTypes())
	m.HealthCheck = types.ObjectUnknown(cngwMcpServerTestHealthCheckAttrTypes())
	m.LogConfig = types.ObjectUnknown(cngwMcpServerTestLogConfigAttrTypes())
	m.ParamRewriteConfig = types.ObjectUnknown(cngwMcpServerTestParamRewriteConfigAttrTypes())
	m.ResponseContentType = types.StringUnknown()
	m.MappingConfig = types.ObjectUnknown(cngwMcpServerTestMappingConfigAttrTypes())

	return m
}

// patchCngwMcpServerSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchCngwMcpServerSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwMcpServerTestContext wires the resource to a configured client.
type cngwMcpServerTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwMcpServerTestContext(t *testing.T) *cngwMcpServerTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwMcpServerResource()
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

	return &cngwMcpServerTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwMcpServerTestContext) plan(t *testing.T, m svcngw.CngwMcpServerResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwMcpServerTestContext) state(t *testing.T, m svcngw.CngwMcpServerResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwMcpServerMetadata verifies the registered type name.
func TestCngwMcpServerMetadata(t *testing.T) {
	var metadataResp resource.MetadataResponse
	svcngw.NewCngwMcpServerResource().Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)

	if metadataResp.TypeName != "tencentcloud_cngw_mcp_server" {
		t.Fatalf("TypeName = %q, want tencentcloud_cngw_mcp_server", metadataResp.TypeName)
	}
}

// TestCngwMcpServerCreateSuccess verifies that Create sends all request
// fields, tracks the returned server id and refreshes the state.
func TestCngwMcpServerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponseParams{
			Result: &cngwv20230418.CNAPIGwCreateCommonResult{
				ID:      cngwMcpServerTestStr(cngwMcpServerTestServerId),
				Success: cngwMcpServerTestBool(true),
			},
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponseParams{
			Result:    cngwMcpServerTestItem(),
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwMcpServerTestUnknownComputed(cngwMcpServerTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayMCPServer request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpServerTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwMcpServerTestGatewayId)
	}

	if captured.Name == nil || *captured.Name != cngwMcpServerTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwMcpServerTestName)
	}

	if captured.DisplayName == nil || *captured.DisplayName != cngwMcpServerTestDisplayName {
		t.Errorf("create request display_name = %v, want %q", captured.DisplayName, cngwMcpServerTestDisplayName)
	}

	if captured.DisplayName != nil && *captured.DisplayName == "wrong" {
		t.Errorf("unexpected display_name")
	}

	if captured.ServerType == nil || *captured.ServerType != cngwMcpServerTestServerType {
		t.Errorf("create request server_type = %v, want %q", captured.ServerType, cngwMcpServerTestServerType)
	}

	if captured.Transport == nil || *captured.Transport != cngwMcpServerTestTransport {
		t.Errorf("create request transport = %v, want %q", captured.Transport, cngwMcpServerTestTransport)
	}

	if captured.UpstreamType == nil || *captured.UpstreamType != cngwMcpServerTestUpstreamType {
		t.Errorf("create request upstream_type = %v, want %q", captured.UpstreamType, cngwMcpServerTestUpstreamType)
	}

	if captured.UpstreamInfo == nil || captured.UpstreamInfo.Host == nil || *captured.UpstreamInfo.Host != cngwMcpServerTestUpstreamHost {
		t.Errorf("create request upstream_info = %v, want host %q", captured.UpstreamInfo, cngwMcpServerTestUpstreamHost)
	}

	if captured.UpstreamInfo == nil || captured.UpstreamInfo.Port == nil || *captured.UpstreamInfo.Port != cngwMcpServerTestUpstreamPort {
		t.Errorf("create request upstream_info = %v, want port %d", captured.UpstreamInfo, cngwMcpServerTestUpstreamPort)
	}

	if captured.Timeout == nil || *captured.Timeout != 30000 {
		t.Errorf("create request timeout = %v, want 30000", captured.Timeout)
	}

	if captured.RetryCount == nil || *captured.RetryCount != 2 {
		t.Errorf("create request retry_count = %v, want 2", captured.RetryCount)
	}

	if captured.Description == nil || *captured.Description != cngwMcpServerTestDescription {
		t.Errorf("create request description = %v, want %q", captured.Description, cngwMcpServerTestDescription)
	}

	if captured.EnableHealthCheck == nil || *captured.EnableHealthCheck != true {
		t.Errorf("create request enable_health_check = %v, want true", captured.EnableHealthCheck)
	}

	if captured.PreserveHost == nil || *captured.PreserveHost != false {
		t.Errorf("create request preserve_host = %v, want false", captured.PreserveHost)
	}

	var got svcngw.CngwMcpServerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwMcpServerTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpServerTestId)
	}

	if got.ServerId.ValueString() != cngwMcpServerTestServerId {
		t.Errorf("server_id = %q, want %q", got.ServerId.ValueString(), cngwMcpServerTestServerId)
	}

	if got.SessionConfig.IsUnknown() {
		t.Error("session_config is still unknown after create")
	}

	if got.ResponseContentType.IsUnknown() {
		t.Error("response_content_type is still unknown after create")
	}

	if got.MappingConfig.IsUnknown() {
		t.Error("mapping_config is still unknown after create")
	}
}

// TestCngwMcpServerCreateEmptyId verifies that Create fails loudly when the
// API returns no server id.
func TestCngwMcpServerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponseParams{
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwMcpServerTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty server id")
	}
}

// TestCngwMcpServerCreateApiError verifies API failures surface as errors.
func TestCngwMcpServerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.CreateCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayMCPServerResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwMcpServerTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwMcpServerReadSuccess verifies Read refreshes the leaf fields.
func TestCngwMcpServerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)

	var gotGatewayId string
	var gotServerId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		gotGatewayId = *req.GatewayId
		gotServerId = *req.ServerId

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponseParams{
			Result:    cngwMcpServerTestItem(),
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwMcpServerTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwMcpServerTestGatewayId)
	}

	if gotServerId != cngwMcpServerTestServerId {
		t.Errorf("Describe called with server_id %q, want %q", gotServerId, cngwMcpServerTestServerId)
	}

	var got svcngw.CngwMcpServerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwMcpServerTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwMcpServerTestName)
	}

	if got.ResponseContentType.ValueString() != "application/json" {
		t.Errorf("response_content_type = %q, want application/json", got.ResponseContentType.ValueString())
	}
}

// TestCngwMcpServerReadNotFound verifies that a nil describe result drops the
// resource from state (confirmed not-found).
func TestCngwMcpServerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponseParams{
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the MCP server is confirmed gone")
	}
}

// TestCngwMcpServerReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestCngwMcpServerReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwMcpServerUpdateSuccess verifies Update sends the PLANNED value to
// the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN computed values from the read-back.
func TestCngwMcpServerUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerResponseParams{
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		normalized := cngwMcpServerTestItem()
		normalized.DisplayName = cngwMcpServerTestStr(cngwMcpServerTestCloudDisplay)
		normalized.Description = cngwMcpServerTestStr(cngwMcpServerTestCloudDesc)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponseParams{
			Result:    normalized,
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwMcpServerTestUnknownComputed(cngwMcpServerTestModel())
	plannedModel.DisplayName = types.StringValue(cngwMcpServerTestRenamedDisplay)
	plannedModel.Description = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwMcpServerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServer request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpServerTestGatewayId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwMcpServerTestGatewayId)
	}

	if captured.ServerId == nil || *captured.ServerId != cngwMcpServerTestServerId {
		t.Errorf("update request server_id = %v, want %q", captured.ServerId, cngwMcpServerTestServerId)
	}

	if captured.DisplayName == nil || *captured.DisplayName != cngwMcpServerTestRenamedDisplay {
		t.Errorf("update request display_name = %v, want the planned %q", captured.DisplayName, cngwMcpServerTestRenamedDisplay)
	}

	var got svcngw.CngwMcpServerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.DisplayName.ValueString() != cngwMcpServerTestRenamedDisplay {
		t.Errorf("display_name = %q, want the planned value %q (never the diverging cloud value)", got.DisplayName.ValueString(), cngwMcpServerTestRenamedDisplay)
	}

	if got.Description.ValueString() != cngwMcpServerTestCloudDesc {
		t.Errorf("description = %q, want the read-back value %q", got.Description.ValueString(), cngwMcpServerTestCloudDesc)
	}
}

// TestCngwMcpServerUpdateNoChange verifies that a plan which differs from the
// state only in unknown computed values calls NO write API.
func TestCngwMcpServerUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerResponseParams{
			Result:    cngwMcpServerTestItem(),
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwMcpServerTestUnknownComputed(cngwMcpServerTestModel())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwMcpServerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewayMCPServer was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwMcpServerDeleteSuccess verifies Delete sends the delete request
// with the tracked gateway id and server id.
func TestCngwMcpServerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerTestContext(t)
	cngwClient := patchCngwMcpServerSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayMCPServer", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayMCPServerResponseParams{
			RequestId: cngwMcpServerTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpServerTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayMCPServer request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpServerTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwMcpServerTestGatewayId)
	}

	if captured.ServerId == nil || *captured.ServerId != cngwMcpServerTestServerId {
		t.Errorf("delete request server_id = %v, want %q", captured.ServerId, cngwMcpServerTestServerId)
	}
}
