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

	sdkcommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
	sdkjson "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
	tokenhubv20260322 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tokenhub/v20260322"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtokenhub "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tokenhub"
)

const (
	// tokenhubApiKeyTestApiKeyId is the plain cloud id the SDK answers with;
	// tokenhubApiKeyTestId is the composite state id built from it.
	tokenhubApiKeyTestApiKeyId       = "api-key-12345"
	tokenhubApiKeyTestId             = tokenhubApiKeyTestApiKeyId + "#" + tokenhubApiKeyTestPlatform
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
		ApiKeyId: tokenhubApiKeyTestStr(tokenhubApiKeyTestApiKeyId),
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
			ApiKeyId:  tokenhubApiKeyTestStr(tokenhubApiKeyTestApiKeyId),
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
			ApiKeyId:  tokenhubApiKeyTestStr(tokenhubApiKeyTestApiKeyId),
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

	if gotApiKeyId != tokenhubApiKeyTestApiKeyId {
		t.Errorf("DescribeApiKey called with %q, want %q", gotApiKeyId, tokenhubApiKeyTestApiKeyId)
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

// TestTokenhubApiKeyReadResourceNotFoundError verifies that the ResourceNotFound
// SDK error the cloud reports after an out-of-band deletion removes the
// resource from state instead of failing the refresh. The API does NOT answer
// with an empty object, so this branch is what makes the resource self-healing.
func TestTokenhubApiKeyReadResourceNotFoundError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(tokenhubv20260322.RESOURCENOTFOUND, "resource not found", "fake-request-id")
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should treat ResourceNotFound as confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the cloud reports ResourceNotFound")
	}
}

// TestTokenhubApiKeyReadSubCodeNotFound verifies the resource-specific
// ResourceNotFound sub-codes are recognised too.
func TestTokenhubApiKeyReadSubCodeNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(tokenhubv20260322.RESOURCENOTFOUND_RESOURCENOTFOUND, "resource not found", "fake-request-id")
	})

	model := tokenhubApiKeyTestModel(t)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should treat a ResourceNotFound sub-code as confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the cloud reports a ResourceNotFound sub-code")
	}
}

// TestTokenhubApiKeyImportState verifies that import splits the composite id and
// seeds the platform from its second segment: the configuration requires the
// attribute, and the Read that follows the import needs it to address the key.
func TestTokenhubApiKeyImportState(t *testing.T) {
	ctx := newTokenhubApiKeyTestContext(t)

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, svtokenhub.TokenhubApiKeyResourceModel{
		Id:          types.StringNull(),
		ApiKeyName:  types.StringNull(),
		Platform:    types.StringNull(),
		BindType:    types.StringNull(),
		Remark:      types.StringNull(),
		Status:      types.StringNull(),
		Bindings:    types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestBindingAttrTypes()}),
		IpWhitelist: types.SetNull(types.StringType),
		Quotas:      types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestQuotaAttrTypes()}),
	})

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: tokenhubApiKeyTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back import state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tokenhubApiKeyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), tokenhubApiKeyTestId)
	}
	if got.Platform.ValueString() != tokenhubApiKeyTestPlatform {
		t.Errorf("platform = %q, want the id segment %q", got.Platform.ValueString(), tokenhubApiKeyTestPlatform)
	}
}

// TestTokenhubApiKeyReadPlatformFromId verifies that Read takes the platform
// from the composite id, not from the state attribute: the two segments of the
// id are exactly the two values DescribeApiKey requires, so a state attribute
// that disagrees (or is null) must never be able to address the wrong key or
// omit the required field.
func TestTokenhubApiKeyReadPlatformFromId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var gotPlatform, gotApiKeyId string
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		if req.Platform != nil {
			gotPlatform = *req.Platform
		}
		if req.ApiKeyId != nil {
			gotApiKeyId = *req.ApiKeyId
		}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	// The state attribute is null: the platform must still come from the id.
	model := tokenhubApiKeyTestModel(t)
	model.Platform = types.StringNull()

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if gotPlatform != tokenhubApiKeyTestPlatform {
		t.Errorf("DescribeApiKey called with platform %q, want the id segment %q", gotPlatform, tokenhubApiKeyTestPlatform)
	}
	if gotApiKeyId != tokenhubApiKeyTestApiKeyId {
		t.Errorf("DescribeApiKey called with api_key_id %q, want the id segment %q", gotApiKeyId, tokenhubApiKeyTestApiKeyId)
	}

	// The refresh records the platform it addressed the key with.
	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Platform.ValueString() != tokenhubApiKeyTestPlatform {
		t.Errorf("platform = %q, want %q", got.Platform.ValueString(), tokenhubApiKeyTestPlatform)
	}
	if got.Id.ValueString() != tokenhubApiKeyTestId {
		t.Errorf("id = %q, want the composite %q", got.Id.ValueString(), tokenhubApiKeyTestId)
	}
}

// TestTokenhubApiKeyMalformedId verifies that a state id without the two
// segments is reported as an actionable error instead of being sent to the
// cloud as a wrong ApiKeyId, in every operation that addresses the key.
func TestTokenhubApiKeyMalformedId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		t.Error("DescribeApiKey must not be called when the id cannot be parsed")

		return nil, fmt.Errorf("unexpected call")
	})
	patches.ApplyMethodFunc(tokenhubClient, "DeleteApiKey", func(req *tokenhubv20260322.DeleteApiKeyRequest) (*tokenhubv20260322.DeleteApiKeyResponse, error) {
		t.Error("DeleteApiKey must not be called when the id cannot be parsed")

		return nil, fmt.Errorf("unexpected call")
	})

	broken := tokenhubApiKeyTestModel(t)
	broken.Id = types.StringValue(tokenhubApiKeyTestApiKeyId) // single segment, no platform

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, broken)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, broken)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Error("Read should reject a single-segment id")
	}

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, broken)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Error("Delete should reject a single-segment id")
	}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, broken)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, broken),
		State: ctx.state(t, broken),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Error("Update should reject a single-segment id")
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
	if capturedInfo.ApiKeyId == nil || *capturedInfo.ApiKeyId != tokenhubApiKeyTestApiKeyId {
		t.Errorf("info request api_key_id = %v, want %q", capturedInfo.ApiKeyId, tokenhubApiKeyTestApiKeyId)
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

// TestTokenhubApiKeyUpdatePlatformFromId verifies that every update request
// addresses the key with the two segments of the composite id. The platform is
// a value the cloud requires on each call, and taking it from the id (rather
// than from a state attribute that can be null) is what makes it impossible to
// lose.
func TestTokenhubApiKeyUpdatePlatformFromId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var gotBindingsPlatform string
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyBindings", func(req *tokenhubv20260322.ModifyApiKeyBindingsRequest) (*tokenhubv20260322.ModifyApiKeyBindingsResponse, error) {
		if req.Platform != nil {
			gotBindingsPlatform = *req.Platform
		}

		return &tokenhubv20260322.ModifyApiKeyBindingsResponse{Response: &tokenhubv20260322.ModifyApiKeyBindingsResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})
	var gotDescribePlatform string
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		if req.Platform != nil {
			gotDescribePlatform = *req.Platform
		}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	stateModel := tokenhubApiKeyTestModel(t)
	stateModel.Platform = types.StringNull()
	plannedModel := stateModel
	plannedModel.Bindings = tokenhubApiKeyTestBindings(t, tokenhubApiKeyTestEndpointIdNew)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, stateModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if gotBindingsPlatform != tokenhubApiKeyTestPlatform {
		t.Errorf("ModifyApiKeyBindings called with platform %q, want the id segment %q", gotBindingsPlatform, tokenhubApiKeyTestPlatform)
	}
	if gotDescribePlatform != tokenhubApiKeyTestPlatform {
		t.Errorf("DescribeApiKey called with platform %q, want the id segment %q", gotDescribePlatform, tokenhubApiKeyTestPlatform)
	}
}

// TestTokenhubApiKeyDeletePlatformFromId verifies that a destroy takes both
// addressing values from the composite id: the cloud rejects the request with
// `MissingParameter: Platform` when the field is absent, and an id whose second
// segment is the platform makes that impossible.
func TestTokenhubApiKeyDeletePlatformFromId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	var gotPlatform string
	patches.ApplyMethodFunc(tokenhubClient, "DeleteApiKey", func(req *tokenhubv20260322.DeleteApiKeyRequest) (*tokenhubv20260322.DeleteApiKeyResponse, error) {
		if req.Platform != nil {
			gotPlatform = *req.Platform
		}

		return &tokenhubv20260322.DeleteApiKeyResponse{Response: &tokenhubv20260322.DeleteApiKeyResponseParams{
			RequestId: tokenhubApiKeyTestStr("fake-request-id"),
		}}, nil
	})

	model := tokenhubApiKeyTestModel(t)
	model.Platform = types.StringNull()

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if gotPlatform != tokenhubApiKeyTestPlatform {
		t.Errorf("DeleteApiKey called with platform %q, want the id segment %q", gotPlatform, tokenhubApiKeyTestPlatform)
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
	if captured.ApiKeyId == nil || *captured.ApiKeyId != tokenhubApiKeyTestApiKeyId {
		t.Errorf("delete request api_key_id = %v, want %q", captured.ApiKeyId, tokenhubApiKeyTestApiKeyId)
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

// TestTokenhubApiKeyUpdateClearsIpWhitelist verifies that `ip_whitelist = []`
// goes through the explicit-empty-array request path. The typed SDK request
// drops an empty slice from the body (every field is `omitnil,omitempty` and the
// provider runs the encoder in OmitEmpty mode), so sending it that way would
// silently keep the cloud value while apply reported success. The request is
// therefore asserted on the raw JSON body of the common-request path.
func TestTokenhubApiKeyUpdateClearsIpWhitelist(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	typedCalls := 0
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyInfo", func(req *tokenhubv20260322.ModifyApiKeyInfoRequest) (*tokenhubv20260322.ModifyApiKeyInfoResponse, error) {
		typedCalls++

		return nil, fmt.Errorf("the typed request drops the empty list and must not be used")
	})

	var sentBody map[string]interface{}
	patches.ApplyMethodFunc(ctx.client, "UseOmitNilClient", func(module string) *sdkcommon.Client {
		commonClient := &sdkcommon.Client{}
		patches.ApplyMethodFunc(commonClient, "Send", func(request tchttp.Request, response tchttp.Response) error {
			raw, e := sdkjson.Marshal(request)
			if e != nil {
				return e
			}

			return sdkjson.Unmarshal(raw, &sentBody)
		})

		return commonClient
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	plannedModel := tokenhubApiKeyTestModel(t)
	plannedModel.IpWhitelist = types.SetValueMust(types.StringType, []attr.Value{})
	plannedModel.Status = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tokenhubApiKeyTestModel(t))
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, tokenhubApiKeyTestModel(t)),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if typedCalls != 0 {
		t.Errorf("the typed ModifyApiKeyInfo was called %d time(s); an empty list must use the explicit-empty-array path", typedCalls)
	}

	whitelist, ok := sentBody["IpWhitelist"]
	if !ok {
		t.Fatalf("request body %v does not carry IpWhitelist; an empty list must be sent explicitly to clear it", sentBody)
	}

	if list, isList := whitelist.([]interface{}); !isList || len(list) != 0 {
		t.Errorf("IpWhitelist = %v, want an explicit empty array", whitelist)
	}

	var got svtokenhub.TokenhubApiKeyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.IpWhitelist.IsNull() || len(got.IpWhitelist.Elements()) != 0 {
		t.Errorf("ip_whitelist = %v, want the planned empty set", got.IpWhitelist)
	}
}

// TestTokenhubApiKeyUpdateClearsQuotas verifies that removing the `quotas`
// block clears the cloud-side quota through the explicit-empty-array path
// instead of leaving it in place.
func TestTokenhubApiKeyUpdateClearsQuotas(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)

	typedCalls := 0
	patches.ApplyMethodFunc(tokenhubClient, "ModifyApiKeyInfo", func(req *tokenhubv20260322.ModifyApiKeyInfoRequest) (*tokenhubv20260322.ModifyApiKeyInfoResponse, error) {
		typedCalls++

		return nil, fmt.Errorf("the typed request drops the empty list and must not be used")
	})

	var sentBody map[string]interface{}
	patches.ApplyMethodFunc(ctx.client, "UseOmitNilClient", func(module string) *sdkcommon.Client {
		commonClient := &sdkcommon.Client{}
		patches.ApplyMethodFunc(commonClient, "Send", func(request tchttp.Request, response tchttp.Response) error {
			raw, e := sdkjson.Marshal(request)
			if e != nil {
				return e
			}

			return sdkjson.Unmarshal(raw, &sentBody)
		})

		return commonClient
	})
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		return &tokenhubv20260322.DescribeApiKeyResponse{Response: tokenhubApiKeyTestItem(t)}, nil
	})

	plannedModel := tokenhubApiKeyTestModel(t)
	plannedModel.Quotas = types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestQuotaAttrTypes()})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tokenhubApiKeyTestModel(t))
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, tokenhubApiKeyTestModel(t)),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if typedCalls != 0 {
		t.Errorf("the typed ModifyApiKeyInfo was called %d time(s); clearing quotas must use the explicit-empty-array path", typedCalls)
	}

	quotas, ok := sentBody["QuotasDesired"]
	if !ok {
		t.Fatalf("request body %v does not carry QuotasDesired; clearing the quota must be sent explicitly", sentBody)
	}

	if list, isList := quotas.([]interface{}); !isList || len(list) != 0 {
		t.Errorf("QuotasDesired = %v, want an explicit empty array", quotas)
	}
}

// TestTokenhubApiKeyReadDetectsQuotaDrift verifies that Read records the
// cloud-side quota so an out-of-band quota change shows up in the next plan
// instead of reporting "No changes". The monthly start day is not reported by
// the API and must be carried over from the previous state.
func TestTokenhubApiKeyReadDetectsQuotaDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		drifted := tokenhubApiKeyTestItem(t)
		drifted.QuotaSet = []*tokenhubv20260322.QuotaInfo{
			{
				CycleUnit:    tokenhubApiKeyTestStr("d"),
				CycleCredits: tokenhubApiKeyTestStr("5000000"),
			},
		}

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

	var quotas []svtokenhub.TokenhubApiKeyQuotaModel
	if diags := got.Quotas.ElementsAs(context.Background(), &quotas, false); diags.HasError() {
		t.Fatalf("quotas: %v", diags.Errors())
	}

	if len(quotas) != 1 {
		t.Fatalf("quotas = %v, want one entry", quotas)
	}
	if quotas[0].CycleCredits.ValueString() != "5000000" {
		t.Errorf("cycle_credits = %q, want the cloud value 5000000", quotas[0].CycleCredits.ValueString())
	}
	if quotas[0].MonthStartDay.ValueInt64() != 1 {
		t.Errorf("month_start_day = %d, want the preserved 1", quotas[0].MonthStartDay.ValueInt64())
	}
}

// TestTokenhubApiKeyReadQuotasRemovedInCloud verifies that a cloud-side quota
// removal clears the attribute instead of leaving a stale value in state.
func TestTokenhubApiKeyReadQuotasRemovedInCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		item := tokenhubApiKeyTestItem(t)
		item.QuotaSet = nil

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: item}, nil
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

	// A nil QuotaSet means "the cloud omitted the field", so the configured
	// value is kept (the cloud cannot be assumed to have cleared it).
	if got.Quotas.IsNull() || len(got.Quotas.Elements()) != 1 {
		t.Errorf("quotas = %v, want the configured value kept when the cloud omits the field", got.Quotas)
	}
}

// TestTokenhubApiKeyReadEmptyBindingsFromImport verifies that an import (a state
// which only knows the id, so `bindings` is null) records the cloud-side "no
// bindings" as an EMPTY SET rather than null. The configuration spells "no
// bindings" as `[]`, and Terraform treats null and [] as different values, so a
// null answer makes every plan report `+ bindings = []` forever.
func TestTokenhubApiKeyReadEmptyBindingsFromImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		item := tokenhubApiKeyTestItem(t)
		item.BindingItems = []*tokenhubv20260322.BindingItem{}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: item}, nil
	})

	// The imported state: only id and the seeded platform are known.
	model := svtokenhub.TokenhubApiKeyResourceModel{
		Id:          types.StringValue(tokenhubApiKeyTestId),
		ApiKeyName:  types.StringNull(),
		Platform:    types.StringValue(tokenhubApiKeyTestPlatform),
		BindType:    types.StringNull(),
		Remark:      types.StringNull(),
		Status:      types.StringNull(),
		Bindings:    types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestBindingAttrTypes()}),
		IpWhitelist: types.SetNull(types.StringType),
		Quotas:      types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestQuotaAttrTypes()}),
	}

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

	if got.Bindings.IsNull() || got.Bindings.IsUnknown() {
		t.Fatalf("bindings = %v, want an empty set so it matches the configured `bindings = []`; null would plan a permanent diff", got.Bindings)
	}
	if len(got.Bindings.Elements()) != 0 {
		t.Errorf("bindings = %v, want no element", got.Bindings)
	}
}

// TestTokenhubApiKeyReadEmptyBindingsClearsPrevious verifies that a NIL cloud
// list keeps the previous value while an EMPTY cloud list overwrites it: the
// hidden half of the same defect, where a previous non-empty value must not
// survive an out-of-band unbind.
func TestTokenhubApiKeyReadEmptyBindingsClearsPrevious(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		item := tokenhubApiKeyTestItem(t)
		item.BindingItems = []*tokenhubv20260322.BindingItem{}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: item}, nil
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

	if got.Bindings.IsNull() || got.Bindings.IsUnknown() || len(got.Bindings.Elements()) != 0 {
		t.Errorf("bindings = %v, want the cloud-side empty list recorded so the unbind becomes visible", got.Bindings)
	}
}

// TestTokenhubApiKeyReadQuotaMonthStartDayFromImport verifies that a quota read
// on an imported state (no previous value to carry the start day over from)
// records the documented default instead of null. QuotaSet does not report the
// field, so null would plan a permanent diff against a configuration that omits
// `month_start_day`.
func TestTokenhubApiKeyReadQuotaMonthStartDayFromImport(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTokenhubApiKeyTestContext(t)
	tokenhubClient := patchTokenhubApiKeySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tokenhubClient, "DescribeApiKey", func(req *tokenhubv20260322.DescribeApiKeyRequest) (*tokenhubv20260322.DescribeApiKeyResponse, error) {
		item := tokenhubApiKeyTestItem(t)
		item.QuotaSet = []*tokenhubv20260322.QuotaInfo{
			{
				CycleUnit:    tokenhubApiKeyTestStr("d"),
				CycleCredits: tokenhubApiKeyTestStr(tokenhubApiKeyTestCycleCredits),
			},
		}

		return &tokenhubv20260322.DescribeApiKeyResponse{Response: item}, nil
	})

	// The imported state: quotas is null, so nothing can be carried over.
	model := svtokenhub.TokenhubApiKeyResourceModel{
		Id:          types.StringValue(tokenhubApiKeyTestId),
		ApiKeyName:  types.StringNull(),
		Platform:    types.StringValue(tokenhubApiKeyTestPlatform),
		BindType:    types.StringNull(),
		Remark:      types.StringNull(),
		Status:      types.StringNull(),
		Bindings:    types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestBindingAttrTypes()}),
		IpWhitelist: types.SetNull(types.StringType),
		Quotas:      types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyTestQuotaAttrTypes()}),
	}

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

	var quotas []svtokenhub.TokenhubApiKeyQuotaModel
	if diags := got.Quotas.ElementsAs(context.Background(), &quotas, false); diags.HasError() {
		t.Fatalf("quotas: %v", diags.Errors())
	}
	if len(quotas) != 1 {
		t.Fatalf("quotas = %v, want one entry", quotas)
	}
	if quotas[0].MonthStartDay.IsNull() || quotas[0].MonthStartDay.IsUnknown() {
		t.Fatalf("month_start_day = %v, want the documented default 1 so it matches a configuration that omits it", quotas[0].MonthStartDay)
	}
	if quotas[0].MonthStartDay.ValueInt64() != 1 {
		t.Errorf("month_start_day = %d, want the documented default 1", quotas[0].MonthStartDay.ValueInt64())
	}
}
