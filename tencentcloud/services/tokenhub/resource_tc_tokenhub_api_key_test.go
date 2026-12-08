package tokenhub_test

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

	tokenhubv20260322 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tokenhub/v20260322"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtokenhub "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tokenhub"
)

const (
	tokenhubApiKeyTestId             = "api-key-12345"
	tokenhubApiKeyTestName           = "tf-example-api-key"
	tokenhubApiKeyTestRenamedName    = "tf-example-api-key-renamed"
	tokenhubApiKeyTestNormalizedName = "tf-example-api-key-normalized"
	tokenhubApiKeyTestPlatform       = "maas"
	tokenhubApiKeyTestBindType       = "model_custom_endpoint_custom"
	tokenhubApiKeyTestEndpointId     = "endpoint-12345"
	tokenhubApiKeyTestEndpointIdNew  = "endpoint-67890"
	tokenhubApiKeyTestIpA            = "10.0.0.1"
	tokenhubApiKeyTestIpB            = "10.0.0.0/24"
	tokenhubApiKeyTestIpDrifted      = "10.0.1.0/24"
	tokenhubApiKeyTestCycleCredits   = "1000000"
	tokenhubApiKeyTestStatusEnabled  = "enable"
	tokenhubApiKeyTestStatusDisabled = "disable"
)

// tokenhubApiKeyTestStr returns a pointer to the given string.
func tokenhubApiKeyTestStr(v string) *string { return &v }

// tokenhubApiKeyTestBindingAttrTypes mirrors the element type of `bindings`.
func tokenhubApiKeyTestBindingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"resource_id":   types.StringType,
		"resource_type": types.StringType,
	}
}

// tokenhubApiKeyTestQuotaAttrTypes mirrors the element type of `quotas`.
func tokenhubApiKeyTestQuotaAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"cycle_unit":      types.StringType,
		"cycle_credits":   types.StringType,
		"month_start_day": types.Int64Type,
	}
}

// tokenhubApiKeyTestBindings builds the `bindings` set holding one endpoint.
func tokenhubApiKeyTestBindings(t *testing.T, endpointId string) types.Set {
	t.Helper()

	return types.SetValueMust(types.ObjectType{AttrTypes: tokenhubApiKeyTestBindingAttrTypes()}, []attr.Value{
		types.ObjectValueMust(tokenhubApiKeyTestBindingAttrTypes(), map[string]attr.Value{
			"resource_id":   types.StringValue(endpointId),
			"resource_type": types.StringValue("endpoint"),
		}),
	})
}

// tokenhubApiKeyTestQuotas builds the `quotas` set holding one daily quota.
func tokenhubApiKeyTestQuotas() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: tokenhubApiKeyTestQuotaAttrTypes()}, []attr.Value{
		types.ObjectValueMust(tokenhubApiKeyTestQuotaAttrTypes(), map[string]attr.Value{
			"cycle_unit":      types.StringValue("d"),
			"cycle_credits":   types.StringValue(tokenhubApiKeyTestCycleCredits),
			"month_start_day": types.Int64Value(1),
		}),
	})
}

// tokenhubApiKeyTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit typed value: the raw zero value breaks
// tfsdk Plan/State reflection with "Value Conversion Error".
func tokenhubApiKeyTestModel(t *testing.T) svtokenhub.TokenhubApiKeyResourceModel {
	t.Helper()

	return svtokenhub.TokenhubApiKeyResourceModel{
		Id:         types.StringValue(tokenhubApiKeyTestId),
		ApiKeyName: types.StringValue(tokenhubApiKeyTestName),
		Platform:   types.StringValue(tokenhubApiKeyTestPlatform),
		BindType:   types.StringValue(tokenhubApiKeyTestBindType),
		Remark:     types.StringValue("created by terraform"),
		Status:     types.StringValue(tokenhubApiKeyTestStatusEnabled),
		Bindings:   tokenhubApiKeyTestBindings(t, tokenhubApiKeyTestEndpointId),
		IpWhitelist: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(tokenhubApiKeyTestIpA),
			types.StringValue(tokenhubApiKeyTestIpB),
		}),
		Quotas: tokenhubApiKeyTestQuotas(),
	}
}

// tokenhubApiKeyTestUnknownComputed marks the attributes the framework plans as
// unknown when the practitioner omits them: the Optional+Computed remark,
// status, bindings and ip_whitelist.
func tokenhubApiKeyTestUnknownComputed(t *testing.T, m svtokenhub.TokenhubApiKeyResourceModel) svtokenhub.TokenhubApiKeyResourceModel {
	t.Helper()

	m.Remark = types.StringUnknown()
	m.Status = types.StringUnknown()
	m.Bindings = types.SetUnknown(types.ObjectType{AttrTypes: tokenhubApiKeyTestBindingAttrTypes()})
	m.IpWhitelist = types.SetUnknown(types.StringType)

	return m
}

// tokenhubApiKeyTestItem builds the DescribeApiKey response.
func tokenhubApiKeyTestItem(t *testing.T) *tokenhubv20260322.DescribeApiKeyResponseParams {
	t.Helper()

	return &tokenhubv20260322.DescribeApiKeyResponseParams{
		ApiKeyId: tokenhubApiKeyTestStr(tokenhubApiKeyTestId),
		Name:     tokenhubApiKeyTestStr(tokenhubApiKeyTestName),
		Remark:   tokenhubApiKeyTestStr("created by terraform"),
		Platform: tokenhubApiKeyTestStr(tokenhubApiKeyTestPlatform),
		Status:   tokenhubApiKeyTestStr(tokenhubApiKeyTestStatusEnabled),
		BindType: tokenhubApiKeyTestStr(tokenhubApiKeyTestBindType),
		BindingItems: []*tokenhubv20260322.BindingItem{
			{
				ResourceId:   tokenhubApiKeyTestStr(tokenhubApiKeyTestEndpointId),
				ResourceType: tokenhubApiKeyTestStr("endpoint"),
			},
		},
		IpWhitelist: []*string{tokenhubApiKeyTestStr(tokenhubApiKeyTestIpA), tokenhubApiKeyTestStr(tokenhubApiKeyTestIpB)},
		RequestId:   tokenhubApiKeyTestStr("fake-request-id"),
	}
}

// tokenhubApiKeyTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type tokenhubApiKeyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTokenhubApiKeyTestContext(t *testing.T) *tokenhubApiKeyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtokenhub.NewTokenhubApiKeyResource()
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

	return &tokenhubApiKeyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tokenhubApiKeyTestContext) plan(t *testing.T, m svtokenhub.TokenhubApiKeyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tokenhubApiKeyTestContext) state(t *testing.T, m svtokenhub.TokenhubApiKeyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchTokenhubApiKeySdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchTokenhubApiKeySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tokenhubv20260322.Client {
	tokenhubClient := &tokenhubv20260322.Client{}
	patches.ApplyMethodReturn(client, "UseTokenhubV20260322Client", tokenhubClient)

	return tokenhubClient
}

// TestTokenhubApiKeyMetadata verifies the registered type name.
func TestTokenhubApiKeyMetadata(t *testing.T) {
	r := svtokenhub.NewTokenhubApiKeyResource()

	var resp resource.MetadataResponse
	r.Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_tokenhub_api_key" {
		t.Errorf("TypeName = %q, want tencentcloud_tokenhub_api_key", resp.TypeName)
	}
}

// TestTokenhubApiKeyCreateSuccess verifies that Create sends every request
// field, tracks the returned API key id and merges the read-back into the
// state.
func TestTokenhubApiKeyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var captured *tokenhubv20260322.CreateApiKeyRequest
	patches.ApplyMethodFunc(tokenhubClient, "CreateApiKey", func(req *tokenhubv20260322.CreateApiKeyRequest) (*tokenhubv20260322.CreateApiKeyResponse, error) {
		captured = req

		return &tokenhubv20260322.CreateApiKeyResponse{Response: &tokenhubv20260322.CreateApiKeyResponseParams{
			ApiKeyId:  tokenhubApiKeyTestStr(tokenhubApiKeyTestId),
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	model.Remark = types.StringUnknown()
	model.Status = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateApiKey request is nil")
	}
	if captured.ApiKeyName == nil || *captured.ApiKeyName != tokenhubApiKeyTestName {
		t.Errorf("create request api_key_name = %v, want %q", captured.ApiKeyName, tokenhubApiKeyTestName)
	}
	if captured.Platform == nil || *captured.Platform != tokenhubApiKeyTestPlatform {
		t.Errorf("create request platform = %v, want %q", captured.Platform, tokenhubApiKeyTestPlatform)
	}
	if captured.BindType == nil || *captured.BindType != tokenhubApiKeyTestBindType {
		t.Errorf("create request bind_type = %v, want %q", captured.BindType, tokenhubApiKeyTestBindType)
	}
	if len(captured.Bindings) != 1 || captured.Bindings[0] == nil ||
		captured.Bindings[0].ResourceId == nil || *captured.Bindings[0].ResourceId != tokenhubApiKeyTestEndpointId {
		t.Errorf("create request bindings = %v, want the endpoint %q", captured.Bindings, tokenhubApiKeyTestEndpointId)
	}
	if len(captured.IpWhitelist) != 2 || captured.IpWhitelist[0] == nil || *captured.IpWhitelist[0] != tokenhubApiKeyTestIpA {
		t.Errorf("create request ip_whitelist = %v, want [%q %q]", captured.IpWhitelist, tokenhubApiKeyTestIpA, tokenhubApiKeyTestIpB)
	}
	if len(captured.Quotas) != 1 || captured.Quotas[0] == nil ||
		captured.Quotas[0].CycleCredits == nil || *captured.Quotas[0].CycleCredits != tokenhubApiKeyTestCycleCredits {
		t.Errorf("create request quotas = %v, want cycle_credits %q", captured.Quotas, tokenhubApiKeyTestCycleCredits)
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tokenhubApiKeyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tokenhubApiKeyTestId)
	}
	// remark and status were planned unknown, so the read-back value is taken.
	if got.Remark.ValueString() != "created by terraform" {
		t.Errorf("remark = %q, want the read-back value", got.Remark.ValueString())
	}
	if got.Status.ValueString() != tokenhubApiKeyTestStatusEnabled {
		t.Errorf("status = %q, want the read-back %q", got.Status.ValueString(), tokenhubApiKeyTestStatusEnabled)
	}
	// The known planned collections stay verbatim.
	if !got.IpWhitelist.Equal(model.IpWhitelist) {
		t.Errorf("ip_whitelist = %v, want the planned value", got.IpWhitelist)
	}
}

// TestTokenhubApiKeyCreateOmittedOptionals verifies that an apply which omitted
// every Optional+Computed attribute adopts the cloud answer for all of them.
func TestTokenhubApiKeyCreateOmittedOptionals(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tokenhubClient, "CreateApiKey", func(req *tokenhubv20260322.CreateApiKeyRequest) (*tokenhubv20260322.CreateApiKeyResponse, error) {
		// An omitted attribute must not be sent at all.
		if req.Remark != nil || req.Status != nil || req.Bindings != nil || req.IpWhitelist != nil {
			t.Errorf("omitted attributes must not be sent: %+v", req)
		}

		return &tokenhubv20260322.CreateApiKeyResponse{Response: &tokenhubv20260322.CreateApiKeyResponseParams{
			ApiKeyId:  tokenhubApiKeyTestStr(tokenhubApiKeyTestId),
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	model := tokenhubApiKeyTestUnknownComputed(t, tokenhubApiKeyTestModel(t))

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Bindings.IsUnknown() || got.Bindings.IsNull() || len(got.Bindings.Elements()) != 1 {
		t.Errorf("bindings = %v, want the single read-back binding", got.Bindings)
	}
	if got.IpWhitelist.IsUnknown() || got.IpWhitelist.IsNull() || len(got.IpWhitelist.Elements()) != 2 {
		t.Errorf("ip_whitelist = %v, want the two read-back entries", got.IpWhitelist)
	}
}

// TestTokenhubApiKeyCreateEmptyId verifies that Create fails loudly when the
// API returns no API key id.
func TestTokenhubApiKeyCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "CreateApiKey", func(req *tokenhubv20260322.CreateApiKeyRequest) (*tokenhubv20260322.CreateApiKeyResponse, error) {
		return &tokenhubv20260322.CreateApiKeyResponse{Response: &tokenhubv20260322.CreateApiKeyResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty API key id")
	}
}

// TestTokenhubApiKeyCreateApiError verifies API failures surface as errors.
func TestTokenhubApiKeyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "CreateApiKey", func(req *tokenhubv20260322.CreateApiKeyRequest) (*tokenhubv20260322.CreateApiKeyResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := tokenhubApiKeyTestModel(t)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTokenhubApiKeyReadSuccess verifies Read looks the key up by its id and
// refreshes every leaf field.
func TestTokenhubApiKeyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var gotApiKeyId string
	var gotPlatform string
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		if req.ApiKeyId != nil {
			gotApiKeyId = *req.ApiKeyId
		}
		if req.Platform != nil {
			gotPlatform = *req.Platform
		}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotApiKeyId != tokenhubApiKeyTestId {
		t.Errorf("DescribeApiKey called with %q, want %q", gotApiKeyId, tokenhubApiKeyTestId)
	}
	if gotPlatform != tokenhubApiKeyTestPlatform {
		t.Errorf("DescribeApiKey called with platform %q, want %q", gotPlatform, tokenhubApiKeyTestPlatform)
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ApiKeyName.ValueString() != tokenhubApiKeyTestName {
		t.Errorf("api_key_name = %q, want %q", got.ApiKeyName.ValueString(), tokenhubApiKeyTestName)
	}
}

// TestTokenhubApiKeyReadDetectsIpWhitelistDrift verifies a user-configurable
// collection records the cloud value: the state holds two entries, the cloud
// answers one different entry, and Read must record it (an implementation that
// only kept the previous value would pass a stubbed echo, not this one).
func TestTokenhubApiKeyReadDetectsIpWhitelistDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		drifted := tokenhubApiKeyTestItem(t)
		drifted.IpWhitelist = []*string{tokenhubApiKeyTestStr(tokenhubApiKeyTestIpDrifted)}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: drifted}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var whitelist []string
	if diags := got.IpWhitelist.ElementsAs(context.Background(), &whitelist, false); diags.HasError() {
		t.Fatalf("ip_whitelist: %v", diags.Errors())
	}
	if len(whitelist) != 1 || whitelist[0] != tokenhubApiKeyTestIpDrifted {
		t.Errorf("ip_whitelist = %v, want the cloud value [%q]", whitelist, tokenhubApiKeyTestIpDrifted)
	}
}

// TestTokenhubApiKeyReadNotFound verifies that a describe answer without the
// tracked key drops the resource from state.
func TestTokenhubApiKeyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return &tokenhubv20260322.DescribeApiKeyResponse{Response: &tokenhubv20260322.DescribeApiKeyResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the API key is confirmed gone")
	}
}

// TestTokenhubApiKeyReadApiError verifies describe failures surface as errors.
func TestTokenhubApiKeyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestTokenhubApiKeyUpdateSuccess verifies that each update API is called for
// the attributes it owns, that the request fields are forwarded, and that known
// planned values stay verbatim in the state while an unknown one adopts the
// read-back value.
func TestTokenhubApiKeyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var capturedInfo *tokenhubv20260322.ModifyApiKeyInfoRequest
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyInfo", func(req *tokenhubv20260322.ModifyApiKeyInfoRequest) (*tokenhubv20260322.ModifyApiKeyInfoResponse, error) {
		capturedInfo = req

		return &tokenhubv20260322.ModifyApiKeyInfoResponse{Response: &tokenhubv20260322.ModifyApiKeyInfoResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	var capturedStatus *tokenhubv20260322.ModifyApiKeyStatusRequest
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyStatus", func(req *tokenhubv20260322.ModifyApiKeyStatusRequest) (*tokenhubv20260322.ModifyApiKeyStatusResponse, error) {
		capturedStatus = req

		return &tokenhubv20260322.ModifyApiKeyStatusResponse{Response: &tokenhubv20260322.ModifyApiKeyStatusResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	var capturedBindings *tokenhubv20260322.ModifyApiKeyBindingsRequest
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyBindings", func(req *tokenhubv20260322.ModifyApiKeyBindingsRequest) (*tokenhubv20260322.ModifyApiKeyBindingsResponse, error) {
		capturedBindings = req

		return &tokenhubv20260322.ModifyApiKeyBindingsResponse{Response: &tokenhubv20260322.ModifyApiKeyBindingsResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		// The cloud reports a name the plan never asked for: the known planned
		// value must stay verbatim in the state.
		normalized := tokenhubApiKeyTestItem(t)
		normalized.Name = tokenhubApiKeyTestStr(tokenhubApiKeyTestNormalizedName)

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: normalized}, nil
	})

	plannedModel := tokenhubApiKeyTestModel(t)
	plannedModel.ApiKeyName = types.StringValue(tokenhubApiKeyTestRenamedName)
	plannedModel.Status = types.StringUnknown()
	plannedModel.Bindings = tokenhubApiKeyTestBindings(t, tokenhubApiKeyTestEndpointIdNew)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tokenhubApiKeyTestModel(t))
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, tokenhubApiKeyTestModel(t)),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedInfo == nil {
		t.Fatal("ModifyApiKeyInfo request is nil")
	}
	if capturedInfo.ApiKeyId == nil || *capturedInfo.ApiKeyId != tokenhubApiKeyTestId {
		t.Errorf("info request api_key_id = %v, want %q", capturedInfo.ApiKeyId, tokenhubApiKeyTestId)
	}
	if capturedInfo.ApiKeyName == nil || *capturedInfo.ApiKeyName != tokenhubApiKeyTestRenamedName {
		t.Errorf("info request api_key_name = %v, want the planned %q", capturedInfo.ApiKeyName, tokenhubApiKeyTestRenamedName)
	}
	if len(capturedInfo.QuotasDesired) != 1 || capturedInfo.QuotasDesired[0] == nil ||
		capturedInfo.QuotasDesired[0].CycleUnit == nil || *capturedInfo.QuotasDesired[0].CycleUnit != "d" {
		t.Errorf("info request quotas_desired = %v, want the planned daily quota", capturedInfo.QuotasDesired)
	}

	if capturedStatus != nil {
		t.Errorf("ModifyApiKeyStatus must not be called when only the status is unknown, got %v", capturedStatus)
	}

	if capturedBindings == nil {
		t.Fatal("ModifyApiKeyBindings request is nil")
	}
	if len(capturedBindings.Bindings) != 1 || capturedBindings.Bindings[0] == nil ||
		capturedBindings.Bindings[0].ResourceId == nil || *capturedBindings.Bindings[0].ResourceId != tokenhubApiKeyTestEndpointIdNew {
		t.Errorf("bindings request = %v, want the planned endpoint %q", capturedBindings.Bindings, tokenhubApiKeyTestEndpointIdNew)
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tokenhubApiKeyTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tokenhubApiKeyTestId)
	}
	if got.ApiKeyName.ValueString() != tokenhubApiKeyTestRenamedName {
		t.Errorf("api_key_name = %q, want the planned value %q (never the diverging cloud value)", got.ApiKeyName.ValueString(), tokenhubApiKeyTestRenamedName)
	}
	if got.Status.ValueString() != tokenhubApiKeyTestStatusEnabled {
		t.Errorf("status = %q, want the read-back value %q (planned unknown)", got.Status.ValueString(), tokenhubApiKeyTestStatusEnabled)
	}
}

// TestTokenhubApiKeyUpdateStatusOnly verifies that a status change calls only
// ModifyApiKeyStatus.
func TestTokenhubApiKeyUpdateStatusOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	infoCalls := 0
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyInfo", func(req *tokenhubv20260322.ModifyApiKeyInfoRequest) (*tokenhubv20260322.ModifyApiKeyInfoResponse, error) {
		infoCalls++

		return nil, fmt.Errorf("the info API must not be called")
	})
	bindingsCalls := 0
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyBindings", func(req *tokenhubv20260322.ModifyApiKeyBindingsRequest) (*tokenhubv20260322.ModifyApiKeyBindingsResponse, error) {
		bindingsCalls++

		return nil, fmt.Errorf("the bindings API must not be called")
	})
	var capturedStatus *tokenhubv20260322.ModifyApiKeyStatusRequest
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyStatus", func(req *tokenhubv20260322.ModifyApiKeyStatusRequest) (*tokenhubv20260322.ModifyApiKeyStatusResponse, error) {
		capturedStatus = req

		return &tokenhubv20260322.ModifyApiKeyStatusResponse{Response: &tokenhubv20260322.ModifyApiKeyStatusResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		disabled := tokenhubApiKeyTestItem(t)
		disabled.Status = tokenhubApiKeyTestStr(tokenhubApiKeyTestStatusDisabled)

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: disabled}, nil
	})

	plannedModel := tokenhubApiKeyTestModel(t)
	plannedModel.Status = types.StringValue(tokenhubApiKeyTestStatusDisabled)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tokenhubApiKeyTestModel(t))
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, tokenhubApiKeyTestModel(t)),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if infoCalls != 0 {
		t.Errorf("ModifyApiKeyInfo was called %d time(s) for a status-only change", infoCalls)
	}
	if bindingsCalls != 0 {
		t.Errorf("ModifyApiKeyBindings was called %d time(s) for a status-only change", bindingsCalls)
	}
	if capturedStatus == nil {
		t.Fatal("ModifyApiKeyStatus request is nil")
	}
	if capturedStatus.Status == nil || *capturedStatus.Status != tokenhubApiKeyTestStatusDisabled {
		t.Errorf("status request status = %v, want %q", capturedStatus.Status, tokenhubApiKeyTestStatusDisabled)
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Status.ValueString() != tokenhubApiKeyTestStatusDisabled {
		t.Errorf("status = %q, want the planned %q", got.Status.ValueString(), tokenhubApiKeyTestStatusDisabled)
	}
}

// TestTokenhubApiKeyUpdateApiError verifies write failures surface as errors.
func TestTokenhubApiKeyUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyInfo", func(req *tokenhubv20260322.ModifyApiKeyInfoRequest) (*tokenhubv20260322.ModifyApiKeyInfoResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := tokenhubApiKeyTestModel(t)
	plannedModel.ApiKeyName = types.StringValue(tokenhubApiKeyTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tokenhubApiKeyTestModel(t))
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, tokenhubApiKeyTestModel(t)),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestTokenhubApiKeyDeleteSuccess verifies Delete sends the delete request with
// the tracked id.
func TestTokenhubApiKeyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var captured *tokenhubv20260322.DeleteApiKeyRequest
	patches.ApplyMethodFunc(tokenhubClient, "DeleteApiKey", func(req *tokenhubv20260322.DeleteApiKeyRequest) (*tokenhubv20260322.DeleteApiKeyResponse, error) {
		captured = req

		return &tokenhubv20260322.DeleteApiKeyResponse{Response: &tokenhubv20260322.DeleteApiKeyResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteApiKey request is nil")
	}
	if captured.ApiKeyId == nil || *captured.ApiKeyId != tokenhubApiKeyTestId {
		t.Errorf("delete request api_key_id = %v, want %q", captured.ApiKeyId, tokenhubApiKeyTestId)
	}
	if captured.Platform == nil || *captured.Platform != tokenhubApiKeyTestPlatform {
		t.Errorf("delete request platform = %v, want %q", captured.Platform, tokenhubApiKeyTestPlatform)
	}
}

// TestTokenhubApiKeyDeleteApiError verifies delete failures surface as errors.
func TestTokenhubApiKeyDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DeleteApiKey", func(req *tokenhubv20260322.DeleteApiKeyRequest) (*tokenhubv20260322.DeleteApiKeyResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := tokenhubApiKeyTestModel(t)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
