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
	cngwMcpServerAuthTestGatewayId = "gateway-12345"
	cngwMcpServerAuthTestServerId  = "server-12345"
	cngwMcpServerAuthTestId        = cngwMcpServerAuthTestGatewayId + "#" + cngwMcpServerAuthTestServerId
	cngwMcpServerAuthTestAuthType  = "ApiKey"
	cngwMcpServerAuthTestKeyClaim  = "sub"
)

func cngwMcpServerAuthTestStr(v string) *string { return &v }

func cngwMcpServerAuthTestInt64(v int64) *int64 { return &v }

func cngwMcpServerAuthTestUint64(v uint64) *uint64 { return &v }

func cngwMcpServerAuthTestBool(v bool) *bool { return &v }

// cngwMcpServerAuthTestStrSet builds a known string set.
func cngwMcpServerAuthTestStrSet(values ...string) types.Set {
	elems := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}

	return types.SetValueMust(types.StringType, elems)
}

// cngwMcpServerAuthTestJwtConfig builds the cloud-report JWT config.
func cngwMcpServerAuthTestJwtConfig() *cngwv20230418.AIGWJWTAuthPluginConfig {
	return &cngwv20230418.AIGWJWTAuthPluginConfig{
		HeaderNames:       []*string{cngwMcpServerAuthTestStr("Authorization")},
		CookieNames:       []*string{},
		URIParamNames:     []*string{},
		KeyClaimName:      cngwMcpServerAuthTestStr(cngwMcpServerAuthTestKeyClaim),
		ClaimsToVerify:    []*string{cngwMcpServerAuthTestStr("exp")},
		MaximumExpiration: cngwMcpServerAuthTestInt64(3600),
		SecretIsBase64:    cngwMcpServerAuthTestBool(false),
		RunOnPreFlight:    cngwMcpServerAuthTestBool(false),
	}
}

// cngwMcpServerAuthTestOidcConfig builds the cloud-report OIDC config.
func cngwMcpServerAuthTestOidcConfig() *cngwv20230418.AIGWOIDCAuthPluginConfig {
	return &cngwv20230418.AIGWOIDCAuthPluginConfig{
		Audience:                        cngwMcpServerAuthTestStr("mcp-server"),
		BearerOnly:                      cngwMcpServerAuthTestBool(true),
		Scopes:                          []*string{cngwMcpServerAuthTestStr("openid")},
		ConsumerClaim:                   cngwMcpServerAuthTestStr("sub"),
		Realm:                           cngwMcpServerAuthTestStr("example"),
		Timeout:                         cngwMcpServerAuthTestUint64(30),
		TokenEndpointAuthMethod:         cngwMcpServerAuthTestStr("client_secret_post"),
		IntrospectionEndpoint:           cngwMcpServerAuthTestStr("https://idp.example.com/introspect"),
		IntrospectionEndpointAuthMethod: cngwMcpServerAuthTestStr("client_secret_basic"),
		IssuerURL:                       cngwMcpServerAuthTestStr("https://idp.example.com"),
		ClientId:                        cngwMcpServerAuthTestStr("mcp-client"),
		ClientSecret:                    cngwMcpServerAuthTestStr("fake-client-secret"),
	}
}

// cngwMcpServerAuthTestAuthResult builds the Describe response Result.
func cngwMcpServerAuthTestAuthResult() *cngwv20230418.AIGWMCPServerAuthResult {
	return &cngwv20230418.AIGWMCPServerAuthResult{
		AuthType:       cngwMcpServerAuthTestStr(cngwMcpServerAuthTestAuthType),
		JWTAuthConfig:  cngwMcpServerAuthTestJwtConfig(),
		OIDCAuthConfig: cngwMcpServerAuthTestOidcConfig(),
	}
}

// cngwMcpServerAuthTestModel builds the terraform model used for plan/state.
func cngwMcpServerAuthTestModel() svcngw.CngwMcpServerAuthResourceModel {
	return svcngw.CngwMcpServerAuthResourceModel{
		Id:        types.StringValue(cngwMcpServerAuthTestId),
		GatewayId: types.StringValue(cngwMcpServerAuthTestGatewayId),
		ServerId:  types.StringValue(cngwMcpServerAuthTestServerId),
		AuthType:  types.StringValue(cngwMcpServerAuthTestAuthType),
		JwtAuthConfig: types.ObjectValueMust(svcngw.CngwMcpServerAuthJwtAuthConfigAttrTypes(), map[string]attr.Value{
			"header_names":       cngwMcpServerAuthTestStrSet("Authorization"),
			"cookie_names":       cngwMcpServerAuthTestStrSet(),
			"uri_param_names":    cngwMcpServerAuthTestStrSet(),
			"key_claim_name":     types.StringValue(cngwMcpServerAuthTestKeyClaim),
			"claims_to_verify":   cngwMcpServerAuthTestStrSet("exp"),
			"maximum_expiration": types.Int64Value(3600),
			"secret_is_base64":   types.BoolValue(false),
			"run_on_pre_flight":  types.BoolValue(false),
		}),
		OauthAuthConfig: types.ObjectNull(svcngw.CngwMcpServerAuthOauthAuthConfigAttrTypes()),
		OidcAuthConfig: types.ObjectValueMust(svcngw.CngwMcpServerAuthOidcAuthConfigAttrTypes(), map[string]attr.Value{
			"audience":                           types.StringValue("mcp-server"),
			"bearer_only":                        types.BoolValue(true),
			"scopes":                             cngwMcpServerAuthTestStrSet("openid"),
			"consumer_claim":                     types.StringValue("sub"),
			"realm":                              types.StringValue("example"),
			"timeout":                            types.Int64Value(30),
			"token_endpoint_auth_method":         types.StringValue("client_secret_post"),
			"introspection_endpoint":             types.StringValue("https://idp.example.com/introspect"),
			"introspection_endpoint_auth_method": types.StringValue("client_secret_basic"),
			"issuer_url":                         types.StringValue("https://idp.example.com"),
			"client_id":                          types.StringValue("mcp-client"),
			"client_secret":                      types.StringValue("fake-client-secret"),
		}),
	}
}

// cngwMcpServerAuthTestCreatePlan marks the Computed id unknown.
func cngwMcpServerAuthTestCreatePlan() svcngw.CngwMcpServerAuthResourceModel {
	m := cngwMcpServerAuthTestModel()
	m.Id = types.StringUnknown()

	return m
}

// patchCngwMcpServerAuthSdkClient stubs the versioned client accessor.
func patchCngwMcpServerAuthSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// stubCngwMcpServerAuthDescribe stubs the describe API with the given result
// (nil = not found).
func stubCngwMcpServerAuthDescribe(patches *gomonkey.Patches, cngwClient *cngwv20230418.Client, result *cngwv20230418.AIGWMCPServerAuthResult) {
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams{
			Result:    result,
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})
}

// cngwMcpServerAuthTestContext wires the resource to a configured client.
type cngwMcpServerAuthTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwMcpServerAuthTestContext(t *testing.T) *cngwMcpServerAuthTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwMcpServerAuthResource()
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

	return &cngwMcpServerAuthTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwMcpServerAuthTestContext) plan(t *testing.T, m svcngw.CngwMcpServerAuthResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwMcpServerAuthTestContext) state(t *testing.T, m svcngw.CngwMcpServerAuthResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwMcpServerAuthCreateSuccess verifies Create takes the state id from
// the composite locator, sends every planned field, and records the state.
func TestCngwMcpServerAuthCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams{
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAuthDescribe(patches, cngwClient, cngwMcpServerAuthTestAuthResult())

	model := cngwMcpServerAuthTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerAuth request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwMcpServerAuthTestGatewayId {
		t.Errorf("request gateway_id = %v, want %q", captured.GatewayId, cngwMcpServerAuthTestGatewayId)
	}
	if captured.ServerId == nil || *captured.ServerId != cngwMcpServerAuthTestServerId {
		t.Errorf("request server_id = %v, want %q", captured.ServerId, cngwMcpServerAuthTestServerId)
	}
	if captured.AuthType == nil || *captured.AuthType != cngwMcpServerAuthTestAuthType {
		t.Errorf("request auth_type = %v, want %q", captured.AuthType, cngwMcpServerAuthTestAuthType)
	}
	if captured.JWTAuthConfig == nil || captured.JWTAuthConfig.KeyClaimName == nil || *captured.JWTAuthConfig.KeyClaimName != cngwMcpServerAuthTestKeyClaim {
		t.Errorf("request jwt_auth_config = %+v, want key_claim_name %q", captured.JWTAuthConfig, cngwMcpServerAuthTestKeyClaim)
	}
	if captured.OAuthAuthConfig != nil {
		t.Errorf("request oauth_auth_config = %+v, want it omitted (planned null)", captured.OAuthAuthConfig)
	}
	if captured.OIDCAuthConfig == nil || captured.OIDCAuthConfig.ClientId == nil || *captured.OIDCAuthConfig.ClientId != "mcp-client" {
		t.Errorf("request oidc_auth_config = %+v, want client_id mcp-client", captured.OIDCAuthConfig)
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwMcpServerAuthTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpServerAuthTestId)
	}
	if got.GatewayId.ValueString() != cngwMcpServerAuthTestGatewayId || got.ServerId.ValueString() != cngwMcpServerAuthTestServerId {
		t.Errorf("locator = %q#%q, want %q#%q", got.GatewayId.ValueString(), got.ServerId.ValueString(), cngwMcpServerAuthTestGatewayId, cngwMcpServerAuthTestServerId)
	}
}

// TestCngwMcpServerAuthCreateWarnsExisting verifies Create emits a warning
// when the MCP server already has a configured auth.
func TestCngwMcpServerAuthCreateWarnsExisting(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams{
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAuthDescribe(patches, cngwClient, cngwMcpServerAuthTestAuthResult())

	model := cngwMcpServerAuthTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if len(createResp.Diagnostics.Warnings()) == 0 {
		t.Fatal("Create should warn when the MCP server auth is already configured")
	}
}

// TestCngwMcpServerAuthCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestCngwMcpServerAuthCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)
	stubCngwMcpServerAuthDescribe(patches, cngwClient, nil)
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := cngwMcpServerAuthTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwMcpServerAuthReadSuccess verifies Read addresses the configuration
// by the composite id and refreshes every field.
func TestCngwMcpServerAuthReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	var gotGatewayId, gotServerId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		if request.GatewayId != nil {
			gotGatewayId = *request.GatewayId
		}
		if request.ServerId != nil {
			gotServerId = *request.ServerId
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams{
			Result:    cngwMcpServerAuthTestAuthResult(),
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAuthTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwMcpServerAuthTestGatewayId || gotServerId != cngwMcpServerAuthTestServerId {
		t.Errorf("Describe called with %q#%q, want %q#%q", gotGatewayId, gotServerId, cngwMcpServerAuthTestGatewayId, cngwMcpServerAuthTestServerId)
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AuthType.ValueString() != cngwMcpServerAuthTestAuthType {
		t.Errorf("auth_type = %q, want %q", got.AuthType.ValueString(), cngwMcpServerAuthTestAuthType)
	}
}

// TestCngwMcpServerAuthReadRecordsDrift verifies Read records the cloud value
// when it differs from the state.
func TestCngwMcpServerAuthReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	drifted := cngwMcpServerAuthTestAuthResult()
	drifted.AuthType = cngwMcpServerAuthTestStr("None")
	stubCngwMcpServerAuthDescribe(patches, cngwClient, drifted)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAuthTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AuthType.ValueString() != "None" {
		t.Errorf("auth_type = %q, want the drifted cloud value None", got.AuthType.ValueString())
	}
}

// TestCngwMcpServerAuthReadAfterImport verifies Read fills the state from the
// cloud when only the id is known.
func TestCngwMcpServerAuthReadAfterImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)
	stubCngwMcpServerAuthDescribe(patches, cngwClient, cngwMcpServerAuthTestAuthResult())

	imported := svcngw.CngwMcpServerAuthResourceModel{
		Id:              types.StringValue(cngwMcpServerAuthTestId),
		GatewayId:       types.StringNull(),
		ServerId:        types.StringNull(),
		AuthType:        types.StringNull(),
		JwtAuthConfig:   types.ObjectNull(svcngw.CngwMcpServerAuthJwtAuthConfigAttrTypes()),
		OauthAuthConfig: types.ObjectNull(svcngw.CngwMcpServerAuthOauthAuthConfigAttrTypes()),
		OidcAuthConfig:  types.ObjectNull(svcngw.CngwMcpServerAuthOidcAuthConfigAttrTypes()),
	}

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwMcpServerAuthTestGatewayId || got.ServerId.ValueString() != cngwMcpServerAuthTestServerId {
		t.Errorf("locator = %q#%q, want %q#%q (split back out of the id)", got.GatewayId.ValueString(), got.ServerId.ValueString(), cngwMcpServerAuthTestGatewayId, cngwMcpServerAuthTestServerId)
	}
	if got.AuthType.ValueString() != cngwMcpServerAuthTestAuthType {
		t.Errorf("auth_type = %q, want the cloud value %q", got.AuthType.ValueString(), cngwMcpServerAuthTestAuthType)
	}
	if got.JwtAuthConfig.IsNull() {
		t.Error("jwt_auth_config should be filled from the cloud")
	}
}

// TestCngwMcpServerAuthReadNotFound verifies a describe answer without Result
// (fwHelper.ErrNotFound) drops the resource from state.
func TestCngwMcpServerAuthReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)
	stubCngwMcpServerAuthDescribe(patches, cngwClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAuthTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCngwMcpServerAuthReadApiError verifies a describe failure surfaces as an
// error diagnostic and keeps the state.
func TestCngwMcpServerAuthReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwMcpServerAuthTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCngwMcpServerAuthUpdateSuccess verifies Update shares the write path and
// keeps the id of the existing state.
func TestCngwMcpServerAuthUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams{
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})
	stubCngwMcpServerAuthDescribe(patches, cngwClient, cngwMcpServerAuthTestAuthResult())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, cngwMcpServerAuthTestModel()),
		State: ctx.state(t, cngwMcpServerAuthTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerAuth request is nil")
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwMcpServerAuthTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwMcpServerAuthTestId)
	}
}

// TestCngwMcpServerAuthUpdateKeepsPlannedValues verifies the apply path keeps
// every KNOWN planned value verbatim even when the read-back reports a
// different one.
func TestCngwMcpServerAuthUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams{
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})

	normalized := cngwMcpServerAuthTestAuthResult()
	normalized.JWTAuthConfig.KeyClaimName = cngwMcpServerAuthTestStr("normalized-claim")
	stubCngwMcpServerAuthDescribe(patches, cngwClient, normalized)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, cngwMcpServerAuthTestModel()),
		State: ctx.state(t, cngwMcpServerAuthTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	keyClaim, _ := got.JwtAuthConfig.Attributes()["key_claim_name"].(types.String)
	if keyClaim.ValueString() != cngwMcpServerAuthTestKeyClaim {
		t.Errorf("key_claim_name = %q, want the planned value %q (never the diverging cloud value)", keyClaim.ValueString(), cngwMcpServerAuthTestKeyClaim)
	}
}

// TestCngwMcpServerAuthApplyKeepsOmittedLeafNull verifies a nested leaf not
// configured is planned as NULL and stays NULL after apply, and stays out of
// the write request.
func TestCngwMcpServerAuthApplyKeepsOmittedLeafNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	cngwClient := patchCngwMcpServerAuthSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayMCPServerAuth", func(request *cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse, error) {
		captured = request

		return &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams{
			RequestId: cngwMcpServerAuthTestStr("fake-request-id"),
		}}, nil
	})

	cloud := cngwMcpServerAuthTestAuthResult()
	cloud.JWTAuthConfig.KeyClaimName = cngwMcpServerAuthTestStr("cloud-claim")
	stubCngwMcpServerAuthDescribe(patches, cngwClient, cloud)

	planned := cngwMcpServerAuthTestModel()
	planned.JwtAuthConfig = types.ObjectValueMust(svcngw.CngwMcpServerAuthJwtAuthConfigAttrTypes(), map[string]attr.Value{
		"header_names":       cngwMcpServerAuthTestStrSet("Authorization"),
		"cookie_names":       types.SetNull(types.StringType),
		"uri_param_names":    types.SetNull(types.StringType),
		"key_claim_name":     types.StringNull(),
		"claims_to_verify":   cngwMcpServerAuthTestStrSet("exp"),
		"maximum_expiration": types.Int64Value(3600),
		"secret_is_base64":   types.BoolValue(false),
		"run_on_pre_flight":  types.BoolValue(false),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwMcpServerAuthTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cngwMcpServerAuthTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil || captured.JWTAuthConfig == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayMCPServerAuth request is nil")
	}
	if captured.JWTAuthConfig.KeyClaimName != nil {
		t.Errorf("key_claim_name = %q, want it omitted from the request (planned null)", *captured.JWTAuthConfig.KeyClaimName)
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if v, ok := got.JwtAuthConfig.Attributes()["key_claim_name"]; !ok || !v.IsNull() {
		t.Errorf("key_claim_name = %v, want it to stay null (planned null, never the cloud value)", v)
	}
}

// TestCngwMcpServerAuthImportState verifies ImportState splits the composite
// id and rejects malformed ids.
func TestCngwMcpServerAuthImportState(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwMcpServerAuthTestContext(t)
	imported := svcngw.CngwMcpServerAuthResourceModel{
		Id:              types.StringNull(),
		GatewayId:       types.StringNull(),
		ServerId:        types.StringNull(),
		AuthType:        types.StringNull(),
		JwtAuthConfig:   types.ObjectNull(svcngw.CngwMcpServerAuthJwtAuthConfigAttrTypes()),
		OauthAuthConfig: types.ObjectNull(svcngw.CngwMcpServerAuthOauthAuthConfigAttrTypes()),
		OidcAuthConfig:  types.ObjectNull(svcngw.CngwMcpServerAuthOidcAuthConfigAttrTypes()),
	}

	importable, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, imported)
	importable.ImportState(context.Background(), resource.ImportStateRequest{ID: cngwMcpServerAuthTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svcngw.CngwMcpServerAuthResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.GatewayId.ValueString() != cngwMcpServerAuthTestGatewayId || got.ServerId.ValueString() != cngwMcpServerAuthTestServerId {
		t.Errorf("imported locator = %q#%q, want %q#%q", got.GatewayId.ValueString(), got.ServerId.ValueString(), cngwMcpServerAuthTestGatewayId, cngwMcpServerAuthTestServerId)
	}

	var badResp resource.ImportStateResponse
	badResp.State = ctx.state(t, imported)
	importable.ImportState(context.Background(), resource.ImportStateRequest{ID: "no-separator"}, &badResp)
	if !badResp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an id without the # separator")
	}
}

// TestCngwMcpServerAuthDeleteIsNoop verifies Delete calls no API.
func TestCngwMcpServerAuthDeleteIsNoop(t *testing.T) {
	ctx := newCngwMcpServerAuthTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwMcpServerAuthTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
