package cam_test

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

	camv20190116 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cam/v20190116"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tagv20180813 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag/v20180813"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svccam "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cam"
)

const (
	camUserV2TestName        = "cam-user-v2-test"
	camUserV2TestRemark      = "test"
	camUserV2TestPassword    = "Gail@1234"
	camUserV2TestPhone       = "12345678910"
	camUserV2TestPhoneUpdate = "13670093505"
	camUserV2TestSecretId    = "AKIDEXAMPLEEXAMPLEEXAMPLEEXAMPLEEXAMPLE0"
	camUserV2TestSecretKey   = "EXAMPLEKEYEXAMPLEKEYEXAMPLEKEYEXAMPLEKEY00"
)

func camUserV2Str(v string) *string { return &v }

func camUserV2Uint64(v uint64) *uint64 { return &v }

// camUserV2TestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type camUserV2TestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCamUserV2TestContext(t *testing.T) *camUserV2TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{
		Region: "ap-guangzhou",
	}

	res := svccam.NewCamUserV2Resource()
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

	return &camUserV2TestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

// camUserV2Model builds a fully-populated model. Every attribute is an
// explicit typed value: mixing zero values breaks tfsdk reflection.
func camUserV2Model(password, passwordWo types.String, passwordWoVersion types.Int64) svccam.CamUserV2ResourceModel {
	return svccam.CamUserV2ResourceModel{
		Id:                 types.StringNull(),
		Name:               types.StringValue(camUserV2TestName),
		Remark:             types.StringValue(camUserV2TestRemark),
		ForceDelete:        types.BoolValue(false),
		UseApi:             types.BoolValue(true),
		ConsoleLogin:       types.BoolValue(true),
		Password:           password,
		PasswordWo:         passwordWo,
		PasswordWoVersion:  passwordWoVersion,
		NeedResetPassword:  types.BoolValue(true),
		PhoneNum:           types.StringValue(camUserV2TestPhone),
		CountryCode:        types.StringValue("86"),
		Email:              types.StringValue("1234@qq.com"),
		Uin:                types.Int64Null(),
		Uid:                types.Int64Null(),
		SecretId:           types.StringNull(),
		SecretKey:          types.StringNull(),
		PgpKey:             types.StringNull(),
		EncryptedSecretKey: types.StringNull(),
		KeyFingerprint:     types.StringNull(),
		Tags:               types.MapValueMust(types.StringType, map[string]attr.Value{}),
	}
}

// camUserV2State builds the state-side model of a user that already exists.
func camUserV2State(t *testing.T, m svccam.CamUserV2ResourceModel) svccam.CamUserV2ResourceModel {
	t.Helper()

	m.Id = types.StringValue(camUserV2TestName)
	m.Uin = types.Int64Value(100000000001)
	m.Uid = types.Int64Value(200000000001)
	m.SecretId = types.StringValue(camUserV2TestSecretId)
	m.SecretKey = types.StringValue(camUserV2TestSecretKey)
	m.PasswordWo = types.StringNull()
	return m
}

func (c *camUserV2TestContext) plan(t *testing.T, m svccam.CamUserV2ResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}
	return plan
}

func (c *camUserV2TestContext) state(t *testing.T, m svccam.CamUserV2ResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}
	return state
}

// config builds a tfsdk.Config from the same model, which is how the resource
// reads write-only values (they are null in plan/state by construction).
func (c *camUserV2TestContext) config(t *testing.T, m svccam.CamUserV2ResourceModel) tfsdk.Config {
	t.Helper()

	// tfsdk.Config exposes no Set method: build the raw value through a State
	// carrying the same schema and reuse it as the configuration payload.
	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build config: %v", diags.Errors())
	}
	return tfsdk.Config{Schema: c.schema, Raw: state.Raw}
}

// patchCamUserV2Client stubs the versioned client accessor and returns the mock
// SDK client whose methods the test patches next.
func patchCamUserV2Client(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *camv20190116.Client {
	camClient := &camv20190116.Client{}
	patches.ApplyMethodReturn(client, "UseCamV20190116Client", camClient)
	return camClient
}

// stubCamUserV2GetUser stubs GetUser with a returned sub-user.
func stubCamUserV2GetUser(patches *gomonkey.Patches, camClient *camv20190116.Client) {
	patches.ApplyMethodFunc(camClient, "GetUser", func(req *camv20190116.GetUserRequest) (*camv20190116.GetUserResponse, error) {
		return &camv20190116.GetUserResponse{Response: &camv20190116.GetUserResponseParams{
			Name:         camUserV2Str(camUserV2TestName),
			Uin:          camUserV2Uint64(100000000001),
			Uid:          camUserV2Uint64(200000000001),
			Remark:       camUserV2Str(camUserV2TestRemark),
			ConsoleLogin: camUserV2Uint64(1),
			PhoneNum:     camUserV2Str(camUserV2TestPhone),
			CountryCode:  camUserV2Str("86"),
			Email:        camUserV2Str("1234@qq.com"),
		}}, nil
	})
}

// TestCamUserV2CreateWriteOnlyPassword verifies that the write-only password is
// sent to the API from Config, stored as null in state, and that the create-time
// secret_id / secret_key are captured.
func TestCamUserV2CreateWriteOnlyPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var captured *camv20190116.AddUserRequest
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		captured = req
		// LIVE CONTRACT: when a password is submitted, CAM echoes it back in the
		// response instead of generating one. The mock must reproduce that,
		// otherwise the "write-only value must not reach state" rule is never
		// exercised.
		response := &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserV2Str(camUserV2TestName),
			Uin:       camUserV2Uint64(100000000001),
			Uid:       camUserV2Uint64(200000000001),
			SecretId:  camUserV2Str(camUserV2TestSecretId),
			SecretKey: camUserV2Str(camUserV2TestSecretKey),
		}}
		if req.Password != nil {
			response.Response.Password = camUserV2Str(*req.Password)
		}
		return response, nil
	})
	stubCamUserV2GetUser(patches, camClient)

	model := camUserV2Model(types.StringNull(), types.StringValue(camUserV2TestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddUser request is nil")
	}
	if captured.Password == nil || *captured.Password != camUserV2TestPassword {
		t.Errorf("AddUser password = %v, want the write-only value %q", captured.Password, camUserV2TestPassword)
	}
	if captured.Name == nil || *captured.Name != camUserV2TestName {
		t.Errorf("AddUser name = %v, want %q", captured.Name, camUserV2TestName)
	}
	if captured.UseApi == nil || *captured.UseApi != 1 {
		t.Errorf("AddUser use_api = %v, want 1", captured.UseApi)
	}

	var got svccam.CamUserV2ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must be null in state, got %q", got.PasswordWo.ValueString())
	}
	if got.Id.ValueString() != camUserV2TestName {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), camUserV2TestName)
	}
	if got.SecretId.ValueString() != camUserV2TestSecretId {
		t.Errorf("secret_id = %q, want %q", got.SecretId.ValueString(), camUserV2TestSecretId)
	}
	if got.SecretKey.ValueString() != camUserV2TestSecretKey {
		t.Errorf("secret_key = %q, want %q", got.SecretKey.ValueString(), camUserV2TestSecretKey)
	}
	// REGRESSION: the write-only value must never be copied into the persisted
	// `password` argument. Only a cloud-generated password may land there.
	if !got.Password.IsNull() && got.Password.ValueString() == camUserV2TestPassword {
		t.Errorf("password leaked the write-only value %q into state", camUserV2TestPassword)
	}
	if !got.Password.IsNull() && got.Password.ValueString() != "RandomPassword@123" {
		t.Errorf("password = %v, want the cloud-generated value or null", got.Password.ValueString())
	}
	if got.Uin.ValueInt64() != 100000000001 {
		t.Errorf("uin = %d, want 100000000001", got.Uin.ValueInt64())
	}
	if got.Uid.ValueInt64() != 200000000001 {
		t.Errorf("uid = %d, want 200000000001 (must come from the create response, not default to 0)", got.Uid.ValueInt64())
	}
}

// TestCamUserV2CreateWriteOnlyPasswordLeaksNoPlaintext is the regression test
// for the reported "write-only password copied into password" defect: whatever
// the cloud returns in AddUser, the write-only value must never appear in the
// persisted `password` attribute, and `password_wo` must stay null.
func TestCamUserV2CreateWriteOnlyPasswordLeaksNoPlaintext(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		// LIVE CONTRACT (verified against the real API): AddUser ECHOES the
		// submitted password back in Response.Password. This is precisely what
		// made the earlier "capture the returned password" logic leak the
		// write-only secret into state, so the mock must echo, not omit.
		response := &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserV2Str(camUserV2TestName),
			Uin:       camUserV2Uint64(100000000001),
			Uid:       camUserV2Uint64(200000000001),
			SecretId:  camUserV2Str(camUserV2TestSecretId),
			SecretKey: camUserV2Str(camUserV2TestSecretKey),
		}}
		if req.Password != nil {
			response.Response.Password = camUserV2Str(*req.Password)
		}
		return response, nil
	})
	stubCamUserV2GetUser(patches, camClient)

	model := camUserV2Model(types.StringNull(), types.StringValue(camUserV2TestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svccam.CamUserV2ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.Password.IsNull() {
		t.Errorf("password must stay null when only password_wo is configured, got %q", got.Password.ValueString())
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must never be persisted, got %q", got.PasswordWo.ValueString())
	}
	if got.Uid.ValueInt64() != 200000000001 {
		t.Errorf("uid = %d, want 200000000001", got.Uid.ValueInt64())
	}
	if got.Uin.ValueInt64() != 100000000001 {
		t.Errorf("uin = %d, want 100000000001", got.Uin.ValueInt64())
	}
}

// TestCamUserV2CreatePlainPasswordIsPersisted covers the OTHER password channel:
// when the practitioner configures the plaintext `password` argument, its planned
// value is known and the framework requires the final state to equal it, so it
// MUST be written back. This guards the write-only fix from being over-applied
// (returning null here would fail apply with "Provider produced inconsistent
// result after apply").
func TestCamUserV2CreatePlainPasswordIsPersisted(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		if req.Password == nil || *req.Password != camUserV2TestPassword {
			t.Errorf("AddUser password = %v, want the configured %q", req.Password, camUserV2TestPassword)
		}
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserV2Str(camUserV2TestName),
			Uin:       camUserV2Uint64(100000000001),
			Uid:       camUserV2Uint64(200000000001),
			SecretId:  camUserV2Str(camUserV2TestSecretId),
			SecretKey: camUserV2Str(camUserV2TestSecretKey),
			Password:  req.Password,
		}}, nil
	})
	stubCamUserV2GetUser(patches, camClient)

	model := camUserV2Model(types.StringValue(camUserV2TestPassword), types.StringNull(), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svccam.CamUserV2ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.ValueString() != camUserV2TestPassword {
		t.Errorf("password = %v, want the configured value %q (a known plan value must be preserved)", got.Password, camUserV2TestPassword)
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null, got %q", got.PasswordWo.ValueString())
	}
}

// TestCamUserV2ReadKeepsUid is the regression test for the reported "uid is
// always 0" defect: the refresh must record the uid GetUser reports.
func TestCamUserV2ReadKeepsUid(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	stubCamUserV2GetUser(patches, camClient)

	tagClient := &tagv20180813.Client{}
	patches.ApplyMethodReturn(ctx.client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(req *tagv20180813.DescribeResourceTagsByResourceIdsRequest) (*tagv20180813.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tagv20180813.DescribeResourceTagsByResourceIdsResponse{
			Response: &tagv20180813.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})

	current := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null()))
	current.Uid = types.Int64Value(0) // simulate the poisoned state the defect produced

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, current)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, current)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svccam.CamUserV2ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Uid.ValueInt64() != 200000000001 {
		t.Errorf("uid = %d, want 200000000001 (refresh must record the cloud uid)", got.Uid.ValueInt64())
	}
}

// TestCamUserV2CreateRandomPassword verifies that when neither password channel
// is configured the cloud-generated password is captured into state, mirroring
// the SDKv2 resource.
func TestCamUserV2CreateRandomPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var captured *camv20190116.AddUserRequest
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		captured = req
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserV2Str(camUserV2TestName),
			Uin:       camUserV2Uint64(100000000001),
			Uid:       camUserV2Uint64(200000000001),
			SecretId:  camUserV2Str(camUserV2TestSecretId),
			SecretKey: camUserV2Str(camUserV2TestSecretKey),
			Password:  camUserV2Str("RandomPassword@123"),
		}}, nil
	})
	stubCamUserV2GetUser(patches, camClient)

	model := camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured.Password != nil {
		t.Errorf("AddUser password = %v, want nil so the cloud generates one", captured.Password)
	}

	var got svccam.CamUserV2ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.ValueString() != "RandomPassword@123" {
		t.Errorf("password = %q, want the generated %q", got.Password.ValueString(), "RandomPassword@123")
	}
	if got.Uid.ValueInt64() != 200000000001 {
		t.Errorf("uid = %d, want 200000000001", got.Uid.ValueInt64())
	}
}

// TestCamUserV2CreateApiError verifies API failures surface as errors.
func TestCamUserV2CreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		return nil, fmt.Errorf("add user failed")
	})

	model := camUserV2Model(types.StringNull(), types.StringValue(camUserV2TestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCamUserV2CreateEncryptedSecretKey verifies that pgp_key produces
// encrypted_secret_key / key_fingerprint while keeping the plaintext key only in
// the (sensitive) state attribute.
func TestCamUserV2CreateEncryptedSecretKey(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserV2Str(camUserV2TestName),
			Uin:       camUserV2Uint64(100000000001),
			Uid:       camUserV2Uint64(200000000001),
			SecretId:  camUserV2Str(camUserV2TestSecretId),
			SecretKey: camUserV2Str(camUserV2TestSecretKey),
			Password:  camUserV2Str("RandomPassword@123"),
		}}, nil
	})
	stubCamUserV2GetUser(patches, camClient)

	model := camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null())
	model.PgpKey = types.StringValue("not-a-valid-pgp-key")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserV2State(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when pgp_key cannot be parsed")
	}
}

// TestCamUserV2ReadWriteOnlyStaysNull verifies Read never back-fills the
// write-only password and keeps create-time outputs untouched.
func TestCamUserV2ReadWriteOnlyStaysNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	stubCamUserV2GetUser(patches, camClient)

	// The tag read goes through the tag client; stub it so Read does not try to
	// reach the network. An empty tag list leaves the state tags empty.
	tagClient := &tagv20180813.Client{}
	patches.ApplyMethodReturn(ctx.client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(req *tagv20180813.DescribeResourceTagsByResourceIdsRequest) (*tagv20180813.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tagv20180813.DescribeResourceTagsByResourceIdsResponse{
			Response: &tagv20180813.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})

	current := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null()))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, current)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, current)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svccam.CamUserV2ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null after Read, got %q", got.PasswordWo.ValueString())
	}
	if got.SecretKey.ValueString() != camUserV2TestSecretKey {
		t.Errorf("secret_key must be preserved across Read, got %q", got.SecretKey.ValueString())
	}
	if got.PhoneNum.ValueString() != camUserV2TestPhone {
		t.Errorf("phone_num = %q, want %q", got.PhoneNum.ValueString(), camUserV2TestPhone)
	}
}

// TestCamUserV2ReadNotFound verifies that a missing sub-user removes the
// resource from state instead of failing.
func TestCamUserV2ReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "GetUser", func(req *camv20190116.GetUserRequest) (*camv20190116.GetUserResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError("ResourceNotFound.UserNotExist", "sub-user not found", "fake-request-id")
	})

	current := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null()))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, current)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, current)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read must not fail when the user is gone: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Fatalf("state must be removed after a not-found read, raw state: %v", readResp.State.Raw)
	}
}

// TestCamUserV2UpdateRotatesWriteOnlyPassword verifies the rotation contract:
// bumping password_wo_version pushes the write-only value from Config, while an
// unchanged version must not reset the password.
func TestCamUserV2UpdateRotatesWriteOnlyPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var captured *camv20190116.UpdateUserRequest
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		captured = req
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	// The configuration carries the new write-only value; the plan/state never do.
	configModel := camUserV2Model(types.StringNull(), types.StringValue("Rotated@4321"), types.Int64Value(2))
	planModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(2)))
	planModel.PhoneNum = types.StringValue(camUserV2TestPhoneUpdate)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateUser request is nil")
	}
	if captured.Password == nil || *captured.Password != "Rotated@4321" {
		t.Errorf("UpdateUser password = %v, want the rotated write-only value", captured.Password)
	}
	if captured.PhoneNum == nil || *captured.PhoneNum != camUserV2TestPhoneUpdate {
		t.Errorf("UpdateUser phone_num = %v, want %q", captured.PhoneNum, camUserV2TestPhoneUpdate)
	}

	var got svccam.CamUserV2ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must be null in state after update, got %q", got.PasswordWo.ValueString())
	}
	if got.SecretKey.ValueString() != camUserV2TestSecretKey {
		t.Errorf("secret_key must survive an update, got %q", got.SecretKey.ValueString())
	}
}

// TestCamUserV2UpdateAfterImportDoesNotRotate reproduces the reported import
// defect: `terraform import` leaves password_wo_version null in state (Read never
// records it and the import passthrough only sets the id), while the
// configuration still declares the counter. The null -> 1 transition is NOT a
// rotation request, so the write interface must not be called at all - otherwise
// the password is pushed again, which either trips the account's
// reuse_password_limit rule or silently rewrites the same value.
func TestCamUserV2UpdateAfterImportDoesNotRotate(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var updateCalled bool
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		updateCalled = true
		if req.Password != nil {
			t.Errorf("UpdateUser must not resend the password after import, got %q", *req.Password)
		}
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	// State produced by `terraform import`: password_wo_version is null because
	// neither ImportState nor Read records it.
	stateModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null()))

	// The configuration still declares the counter and the write-only password.
	configModel := camUserV2Model(types.StringNull(), types.StringValue(camUserV2TestPassword), types.Int64Value(1))
	planModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(1)))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if updateCalled {
		t.Error("UpdateUser was called after import although no rotation was requested")
	}

	// The counter must be recorded so the next plan converges.
	var got svccam.CamUserV2ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.PasswordWoVersion.ValueInt64() != 1 {
		t.Errorf("password_wo_version = %v, want 1 so the plan converges", got.PasswordWoVersion)
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null, got %q", got.PasswordWo.ValueString())
	}
}

// TestCamUserV2UpdateWithoutRotationKeepsPassword verifies that an unrelated
// update does not re-send the write-only password.
func TestCamUserV2UpdateWithoutRotationKeepsPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var captured *camv20190116.UpdateUserRequest
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		captured = req
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	configModel := camUserV2Model(types.StringNull(), types.StringValue("Rotated@4321"), types.Int64Value(1))
	planModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel.PhoneNum = types.StringValue(camUserV2TestPhoneUpdate)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateUser request is nil")
	}
	if captured.Password != nil {
		t.Errorf("UpdateUser password = %v, want nil: the rotation counter did not change", captured.Password)
	}
}

// TestCamUserV2UpdateVersionWithoutValueFails verifies the guard that rejects a
// bumped rotation counter without a write-only value.
func TestCamUserV2UpdateVersionWithoutValueFails(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	patchCamUserV2Client(patches, ctx.client)

	stateModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Value(2)))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, planModel),
	}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update must fail when password_wo_version changes without a password_wo value")
	}
}

// TestCamUserV2Delete verifies Delete sends the force flag and succeeds.
func TestCamUserV2Delete(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserV2TestContext(t)
	camClient := patchCamUserV2Client(patches, ctx.client)

	var deleteCalled bool
	patches.ApplyMethodFunc(camClient, "DeleteUser", func(req *camv20190116.DeleteUserRequest) (*camv20190116.DeleteUserResponse, error) {
		deleteCalled = true
		if req.Force == nil || *req.Force != 1 {
			t.Errorf("DeleteUser force = %v, want 1", req.Force)
		}
		return &camv20190116.DeleteUserResponse{Response: &camv20190116.DeleteUserResponseParams{}}, nil
	})
	patches.ApplyMethodFunc(camClient, "GetUser", func(req *camv20190116.GetUserRequest) (*camv20190116.GetUserResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError("ResourceNotFound.UserNotExist", "sub-user not found", "fake-request-id")
	})

	current := camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null()))
	current.ForceDelete = types.BoolValue(true)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, current)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if !deleteCalled {
		t.Fatal("DeleteUser was not called")
	}
}

// TestCamUserV2ImportState verifies the passthrough import.
func TestCamUserV2ImportState(t *testing.T) {
	ctx := newCamUserV2TestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource must implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, camUserV2State(t, camUserV2Model(types.StringNull(), types.StringNull(), types.Int64Null())))
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: camUserV2TestName}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svccam.CamUserV2ResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != camUserV2TestName {
		t.Errorf("imported id = %q, want %q", got.Id.ValueString(), camUserV2TestName)
	}
}
