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
	cngwSecretKeyTestGatewayId   = "gateway-12345"
	cngwSecretKeyTestSecretKeyId = "secret-key-12345"
	cngwSecretKeyTestId          = cngwSecretKeyTestGatewayId + "#" + cngwSecretKeyTestSecretKeyId
	cngwSecretKeyTestName        = "tf-example-secret-key"
	cngwSecretKeyTestRenamedName = "tf-example-secret-key-renamed"
	cngwSecretKeyTestDescription = "created by terraform"
)

// cngwSecretKeyTestStr returns a pointer to the given string.
func cngwSecretKeyTestStr(v string) *string { return &v }

// cngwSecretKeyTestItem builds the Describe response item.
func cngwSecretKeyTestItem() *cngwv20230418.CNAPIGwSecretKey {
	return &cngwv20230418.CNAPIGwSecretKey{
		SecretKeyId:  cngwSecretKeyTestStr(cngwSecretKeyTestSecretKeyId),
		Name:         cngwSecretKeyTestStr(cngwSecretKeyTestName),
		GenerateType: cngwSecretKeyTestStr("System"),
		ResourceType: cngwSecretKeyTestStr("ModelService"),
		SecretType:   cngwSecretKeyTestStr("ApiKey"),
		Description:  cngwSecretKeyTestStr(cngwSecretKeyTestDescription),
	}
}

func cngwSecretKeyTestJWTCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"algorithm":      types.StringType,
		"key":            types.StringType,
		"rsa_public_key": types.StringType,
		"secret":         types.StringType,
	}
}

func cngwSecretKeyTestOAuthCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"client_id":     types.StringType,
		"client_secret": types.StringType,
		"redirect_uris": types.StringType,
	}
}

func cngwSecretKeyTestOIDCCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"client_id":            types.StringType,
		"client_secret":        types.StringType,
		"issuer_url":           types.StringType,
		"consumer_claim_value": types.StringType,
	}
}

func cngwSecretKeyTestAKSKCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"access_key_id":     types.StringType,
		"secret_access_key": types.StringType,
	}
}

func cngwSecretKeyTestCAMCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"secret_id":  types.StringType,
		"secret_key": types.StringType,
	}
}

func cngwSecretKeyTestBearerTokenCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"token": types.StringType,
	}
}

func cngwSecretKeyTestCustomHeaderCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"header_name":  types.StringType,
		"header_value": types.StringType,
	}
}

func cngwSecretKeyTestQueryParamCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"param_name":  types.StringType,
		"param_value": types.StringType,
	}
}

func cngwSecretKeyTestBasicCredentialConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"password": types.StringType,
		"username": types.StringType,
	}
}

func cngwSecretKeyTestValidityAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":             types.StringType,
		"date":             types.StringType,
		"amount":           types.Int64Type,
		"unit":             types.StringType,
		"time_zone":        types.StringType,
		"reminder_days":    types.ListType{ElemType: types.Int64Type},
		"disable_reminder": types.BoolType,
	}
}

// cngwSecretKeyTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func cngwSecretKeyTestModel() svcngw.CngwSecretKeyResourceModel {
	return svcngw.CngwSecretKeyResourceModel{
		Id:                           types.StringValue(cngwSecretKeyTestId),
		SecretKeyId:                  types.StringValue(cngwSecretKeyTestSecretKeyId),
		GatewayId:                    types.StringValue(cngwSecretKeyTestGatewayId),
		GenerateType:                 types.StringValue("System"),
		Name:                         types.StringValue(cngwSecretKeyTestName),
		ResourceType:                 types.StringValue("ModelService"),
		SecretType:                   types.StringValue("ApiKey"),
		Description:                  types.StringValue(cngwSecretKeyTestDescription),
		JwtCredentialConfig:          types.ObjectNull(cngwSecretKeyTestJWTCredentialConfigAttrTypes()),
		KmsKeyName:                   types.StringNull(),
		KmsKeyVersion:                types.StringNull(),
		OAuthCredentialConfig:        types.ObjectNull(cngwSecretKeyTestOAuthCredentialConfigAttrTypes()),
		OidcCredentialConfig:         types.ObjectNull(cngwSecretKeyTestOIDCCredentialConfigAttrTypes()),
		Provider:                     types.StringNull(),
		SecretValue:                  types.StringNull(),
		AkskCredentialConfig:         types.ObjectNull(cngwSecretKeyTestAKSKCredentialConfigAttrTypes()),
		CamCredentialConfig:          types.ObjectNull(cngwSecretKeyTestCAMCredentialConfigAttrTypes()),
		BearerTokenCredentialConfig:  types.ObjectNull(cngwSecretKeyTestBearerTokenCredentialConfigAttrTypes()),
		CustomHeaderCredentialConfig: types.ObjectNull(cngwSecretKeyTestCustomHeaderCredentialConfigAttrTypes()),
		QueryParamCredentialConfig:   types.ObjectNull(cngwSecretKeyTestQueryParamCredentialConfigAttrTypes()),
		BasicCredentialConfig:        types.ObjectNull(cngwSecretKeyTestBasicCredentialConfigAttrTypes()),
		Validity:                     types.ObjectNull(cngwSecretKeyTestValidityAttrTypes()),
	}
}

// cngwSecretKeyTestUnknownComputed marks the config-omitted
// Optional+Computed attributes unknown, the way the framework plans them.
func cngwSecretKeyTestUnknownComputed(m svcngw.CngwSecretKeyResourceModel) svcngw.CngwSecretKeyResourceModel {
	m.Description = types.StringUnknown()
	return m
}

// patchCngwSecretKeySdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCngwSecretKeySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwSecretKeyTestContext wires the resource to a configured client.
type cngwSecretKeyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwSecretKeyTestContext(t *testing.T) *cngwSecretKeyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwSecretKeyResource()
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

	return &cngwSecretKeyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwSecretKeyTestContext) plan(t *testing.T, m svcngw.CngwSecretKeyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwSecretKeyTestContext) state(t *testing.T, m svcngw.CngwSecretKeyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwSecretKeyCreateSuccess verifies that Create sends all request
// fields, tracks the returned secret key id and refreshes the state.
func TestCngwSecretKeyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponseParams{
			Result: &cngwv20230418.CNAPIGwCreateCommonResult{
				ID:      cngwSecretKeyTestStr(cngwSecretKeyTestSecretKeyId),
				Success: cngwSecretKeyTestBool(true),
			},
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponseParams{
			Result:    cngwSecretKeyTestItem(),
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwSecretKeyTestModel()
	model.JwtCredentialConfig = types.ObjectValueMust(cngwSecretKeyTestJWTCredentialConfigAttrTypes(), map[string]attr.Value{
		"algorithm":      types.StringValue("HS256"),
		"key":            types.StringValue("jwt-issuer"),
		"rsa_public_key": types.StringNull(),
		"secret":         types.StringValue("jwt-secret"),
	})
	model.Validity = types.ObjectValueMust(cngwSecretKeyTestValidityAttrTypes(), map[string]attr.Value{
		"mode":             types.StringValue("Duration"),
		"date":             types.StringNull(),
		"amount":           types.Int64Value(30),
		"unit":             types.StringValue("Day"),
		"time_zone":        types.StringValue("Asia/Shanghai"),
		"reminder_days":    types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(7), types.Int64Value(1)}),
		"disable_reminder": types.BoolValue(false),
	})
	model = cngwSecretKeyTestUnknownComputed(model)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewaySecretKey request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwSecretKeyTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwSecretKeyTestGatewayId)
	}

	if captured.GenerateType == nil || *captured.GenerateType != "System" {
		t.Errorf("create request generate_type = %v, want System", captured.GenerateType)
	}

	if captured.Name == nil || *captured.Name != cngwSecretKeyTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwSecretKeyTestName)
	}

	if captured.ResourceType == nil || *captured.ResourceType != "ModelService" {
		t.Errorf("create request resource_type = %v, want ModelService", captured.ResourceType)
	}

	if captured.SecretType == nil || *captured.SecretType != "ApiKey" {
		t.Errorf("create request secret_type = %v, want ApiKey", captured.SecretType)
	}

	if captured.JWTCredentialConfig == nil || captured.JWTCredentialConfig.Algorithm == nil || *captured.JWTCredentialConfig.Algorithm != "HS256" {
		t.Errorf("create request jwt_credential_config = %v, want algorithm HS256", captured.JWTCredentialConfig)
	}

	if captured.Validity == nil || captured.Validity.Mode == nil || *captured.Validity.Mode != "Duration" {
		t.Errorf("create request validity = %v, want mode Duration", captured.Validity)
	}

	var got svcngw.CngwSecretKeyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwSecretKeyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwSecretKeyTestId)
	}

	if got.SecretKeyId.ValueString() != cngwSecretKeyTestSecretKeyId {
		t.Errorf("secret_key_id = %q, want %q", got.SecretKeyId.ValueString(), cngwSecretKeyTestSecretKeyId)
	}

	if got.Description.IsUnknown() {
		t.Error("description is still unknown after create")
	}

	if got.Description.ValueString() != cngwSecretKeyTestDescription {
		t.Errorf("description = %q, want %q", got.Description.ValueString(), cngwSecretKeyTestDescription)
	}
}

func cngwSecretKeyTestBool(v bool) *bool { return &v }

// TestCngwSecretKeyCreateEmptyId verifies that Create fails loudly when the
// API returns no secret key id.
func TestCngwSecretKeyCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponseParams{
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwSecretKeyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty secret key id")
	}
}

// TestCngwSecretKeyCreateApiError verifies API failures surface as errors.
func TestCngwSecretKeyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.CreateCloudNativeAPIGatewaySecretKeyResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwSecretKeyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwSecretKeyReadSuccess verifies Read refreshes the leaf fields.
func TestCngwSecretKeyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)

	var gotGatewayId string
	var gotSecretKeyId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		gotGatewayId = *req.GatewayId
		gotSecretKeyId = *req.SecretKeyId

		return &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponseParams{
			Result:    cngwSecretKeyTestItem(),
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwSecretKeyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwSecretKeyTestGatewayId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwSecretKeyTestGatewayId)
	}

	if gotSecretKeyId != cngwSecretKeyTestSecretKeyId {
		t.Errorf("Describe called with secret_key_id %q, want %q", gotSecretKeyId, cngwSecretKeyTestSecretKeyId)
	}

	var got svcngw.CngwSecretKeyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwSecretKeyTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), cngwSecretKeyTestName)
	}

	if got.SecretKeyId.ValueString() != cngwSecretKeyTestSecretKeyId {
		t.Errorf("secret_key_id = %q, want %q", got.SecretKeyId.ValueString(), cngwSecretKeyTestSecretKeyId)
	}
}

// TestCngwSecretKeyReadNotFound verifies that a nil describe result drops the
// resource from state (confirmed not-found).
func TestCngwSecretKeyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponseParams{
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwSecretKeyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the secret key is confirmed gone")
	}
}

// TestCngwSecretKeyReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestCngwSecretKeyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwSecretKeyTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwSecretKeyUpdateSuccess verifies Update sends the PLANNED value to
// the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN computed values from the read-back.
func TestCngwSecretKeyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyResponseParams{
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		normalized := cngwSecretKeyTestItem()
		normalized.Name = cngwSecretKeyTestStr(cngwSecretKeyTestRenamedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponseParams{
			Result:    normalized,
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwSecretKeyTestModel()
	plannedModel.Name = types.StringValue(cngwSecretKeyTestRenamedName)
	plannedModel.Description = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwSecretKeyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewaySecretKey request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwSecretKeyTestGatewayId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwSecretKeyTestGatewayId)
	}

	if captured.SecretKeyId == nil || *captured.SecretKeyId != cngwSecretKeyTestSecretKeyId {
		t.Errorf("update request secret_key_id = %v, want %q", captured.SecretKeyId, cngwSecretKeyTestSecretKeyId)
	}

	if captured.Name == nil || *captured.Name != cngwSecretKeyTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, cngwSecretKeyTestRenamedName)
	}

	var got svcngw.CngwSecretKeyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwSecretKeyTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), cngwSecretKeyTestRenamedName)
	}

	if got.Description.IsUnknown() {
		t.Error("description is still unknown after update")
	}
}

// TestCngwSecretKeyUpdateNoChange verifies that a plan which differs from the
// state only in unknown computed values calls NO write API.
func TestCngwSecretKeyUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewaySecretKeyResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewaySecretKeyResponseParams{
			Result:    cngwSecretKeyTestItem(),
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwSecretKeyTestModel()
	plannedModel.Description = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwSecretKeyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwSecretKeyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewaySecretKey was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwSecretKeyDeleteSuccess verifies Delete sends the delete request
// with the tracked gateway id and secret key id.
func TestCngwSecretKeyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwSecretKeyTestContext(t)
	cngwClient := patchCngwSecretKeySdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewaySecretKeyRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewaySecretKey", func(req *cngwv20230418.DeleteCloudNativeAPIGatewaySecretKeyRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewaySecretKeyResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewaySecretKeyResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewaySecretKeyResponseParams{
			RequestId: cngwSecretKeyTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwSecretKeyTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewaySecretKey request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwSecretKeyTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwSecretKeyTestGatewayId)
	}

	if captured.SecretKeyId == nil || *captured.SecretKeyId != cngwSecretKeyTestSecretKeyId {
		t.Errorf("delete request secret_key_id = %v, want %q", captured.SecretKeyId, cngwSecretKeyTestSecretKeyId)
	}
}
