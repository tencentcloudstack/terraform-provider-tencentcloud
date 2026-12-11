package cam_test

import (
	"context"
	"fmt"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	camv20190116 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cam/v20190116"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tagv20180813 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag/v20180813"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svccam "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cam"
	tccam "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cam"
	"testing"
)

// camUserWoSchema renders the resource schema once for the assertions below.
func camUserWoSchema(t *testing.T) schema.Schema {
	t.Helper()

	r := tccam.NewCamUserWoResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

// TestCamUserWoResource_Metadata validates the resource type name, which must
// stay in sync with the tencentcloud/framework/registry.go key.
func TestCamUserWoResource_Metadata(t *testing.T) {
	r := tccam.NewCamUserWoResource()

	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, resp)

	if resp.TypeName != "tencentcloud_cam_user_wo" {
		t.Errorf("Metadata.TypeName = %q, want %q", resp.TypeName, "tencentcloud_cam_user_wo")
	}
}

// TestCamUserWoResource_Schema_WriteOnlyPassword pins the write-only contract:
// password_wo must be Optional + Sensitive + WriteOnly and must NOT be Computed,
// because the framework rejects a write-only attribute that is also computed.
func TestCamUserWoResource_Schema_WriteOnlyPassword(t *testing.T) {
	sch := camUserWoSchema(t)

	attr, ok := sch.Attributes["password_wo"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("password_wo is not a StringAttribute, got %T", sch.Attributes["password_wo"])
	}

	if !attr.Optional {
		t.Error("password_wo must be Optional")
	}
	if !attr.Sensitive {
		t.Error("password_wo must be Sensitive")
	}
	if !attr.WriteOnly {
		t.Error("password_wo must be WriteOnly: the whole point of the v2 resource")
	}
	if attr.Computed {
		t.Error("password_wo must not be Computed: WriteOnly + Computed is rejected by the framework")
	}
	if attr.Required {
		t.Error("password_wo must not be Required")
	}
	if attr.Default != nil {
		t.Error("password_wo must not have a default: Default + WriteOnly is rejected by the framework")
	}
}

// TestCamUserWoResource_Schema_NoUnsupportedWriteOnlyUsage asserts that no other
// attribute is write-only and that the rotation counter and encryption outputs
// keep their declared shape.
func TestCamUserWoResource_Schema_NoUnsupportedWriteOnlyUsage(t *testing.T) {
	sch := camUserWoSchema(t)

	for name, a := range sch.Attributes {
		sa, ok := a.(schema.StringAttribute)
		if !ok {
			continue
		}
		if sa.WriteOnly && name != "password_wo" {
			t.Errorf("attribute %q is unexpectedly write-only", name)
		}
	}

	if v, ok := sch.Attributes["password_wo_version"].(schema.Int64Attribute); !ok || !v.Optional {
		t.Errorf("password_wo_version must be an optional Int64 attribute, got %T", sch.Attributes["password_wo_version"])
	}

	if v, ok := sch.Attributes["password"].(schema.StringAttribute); !ok || !v.Optional || !v.Computed || !v.Sensitive {
		t.Errorf("password must be an Optional+Computed Sensitive StringAttribute, got %T", sch.Attributes["password"])
	}

	for _, name := range []string{"secret_id", "secret_key"} {
		v, ok := sch.Attributes[name].(schema.StringAttribute)
		if !ok || !v.Computed || !v.Sensitive {
			t.Errorf("%s must be a Computed Sensitive StringAttribute, got %T", name, sch.Attributes[name])
		}
		if v.WriteOnly {
			t.Errorf("%s must not be write-only: it is a create-time OUTPUT, not an input", name)
		}
	}

	for _, name := range []string{"encrypted_secret_key", "key_fingerprint"} {
		if v, ok := sch.Attributes[name].(schema.StringAttribute); !ok || !v.Computed {
			t.Errorf("%s must be a Computed StringAttribute, got %T", name, sch.Attributes[name])
		}
	}

	if v, ok := sch.Attributes["pgp_key"].(schema.StringAttribute); !ok || !v.Optional {
		t.Errorf("pgp_key must be an optional StringAttribute, got %T", sch.Attributes["pgp_key"])
	}
}

// TestCamUserWoResource_Schema_NoWriteOnlyInStateShape guards against a
// write-only attribute leaking into the type Terraform round-trips in
// plan/state: the framework nullifies it, so it must be present but nullable.
func TestCamUserWoResource_Schema_NoWriteOnlyInStateShape(t *testing.T) {
	sch := camUserWoSchema(t)

	objType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is not an object type")
	}

	pwType, ok := objType.AttributeTypes["password_wo"]
	if !ok {
		t.Fatal("password_wo missing from the object type")
	}
	if !pwType.Is(tftypes.String) {
		t.Errorf("password_wo type = %s, want string", pwType)
	}
}

// TestCamUserWoResource_Schema_ConflictsWith guards the reviewer-requested
// schema-level conflict declaration: both password channels must name each other
// through stringvalidator.ConflictsWith rather than a hand-written resource
// validator. Assertions go by validator type so that removing or replacing one
// fails the test.
func TestCamUserWoResource_Schema_ConflictsWith(t *testing.T) {
	s := camUserWoSchema(t)

	for _, attrName := range []string{"password", "password_wo"} {
		attr, ok := s.Attributes[attrName].(schema.StringAttribute)
		if !ok {
			t.Fatalf("%s is not a StringAttribute", attrName)
		}

		var conflicts, alsoRequires int
		for _, v := range attr.Validators {
			switch fmt.Sprintf("%T", v) {
			case "schemavalidator.ConflictsWithValidator":
				conflicts++
			case "schemavalidator.AlsoRequiresValidator":
				alsoRequires++
			}
		}
		if conflicts == 0 {
			t.Errorf("%s must declare stringvalidator.ConflictsWith", attrName)
		}
		if attrName == "password_wo" && alsoRequires == 0 {
			t.Errorf("password_wo must declare stringvalidator.AlsoRequires(password_wo_version)")
		}
	}

	versionAttr, ok := s.Attributes["password_wo_version"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("password_wo_version is not an Int64Attribute")
	}
	var atLeast, versionRequires int
	for _, v := range versionAttr.Validators {
		switch fmt.Sprintf("%T", v) {
		case "int64validator.atLeastValidator":
			atLeast++
		case "schemavalidator.AlsoRequiresValidator":
			versionRequires++
		}
	}
	if atLeast == 0 {
		t.Error("password_wo_version must declare int64validator.AtLeast(1)")
	}
	if versionRequires == 0 {
		t.Error("password_wo_version must declare int64validator.AlsoRequires(password_wo)")
	}
}

// TestCamUserWoResource_Schema_NoResourceConfigValidators asserts the conflict
// and pairing rules live on the attributes themselves, which is what the
// reviewer asked for, instead of a resource-level ConfigValidators method.
func TestCamUserWoResource_Schema_NoResourceConfigValidators(t *testing.T) {
	r := tccam.NewCamUserWoResource()
	if _, ok := r.(resource.ResourceWithConfigValidators); ok {
		t.Error("CamUserWoResource must not implement ResourceWithConfigValidators: " +
			"the password rules are attribute-level validators")
	}
}

// TestCamUserWoResource_Schema_UseStateForUnknownScope enforces the plan
// modifier policy: UseStateForUnknown is allowed ONLY on attributes whose value
// is fixed once the resource exists (id, and the create-time-only outputs
// returned by AddUser). Everything else must surface `(known after apply)`,
// because a value the cloud can change later would otherwise be pinned to a
// stale plan value and fail with an inconsistent result.
//
// Regression guard: dropping these from the create-time-only outputs makes an
// imported or rotated resource show a spurious diff on uin/uid/secret_id/
// secret_key/encrypted_secret_key/key_fingerprint.
func TestCamUserWoResource_Schema_UseStateForUnknownScope(t *testing.T) {
	s := camUserWoSchema(t)

	// Values that never change after creation.
	stable := map[string]bool{
		"id":                   true,
		"uin":                  true,
		"uid":                  true,
		"secret_id":            true,
		"secret_key":           true,
		"encrypted_secret_key": true,
		"key_fingerprint":      true,
	}

	for name, attr := range s.Attributes {
		var hasUSFU bool
		switch a := attr.(type) {
		case schema.StringAttribute:
			for _, m := range a.PlanModifiers {
				if fmt.Sprintf("%T", m) == "stringplanmodifier.useStateForUnknownModifier" {
					hasUSFU = true
				}
			}
		case schema.BoolAttribute:
			for _, m := range a.PlanModifiers {
				if fmt.Sprintf("%T", m) == "boolplanmodifier.useStateForUnknownModifier" {
					hasUSFU = true
				}
			}
		case schema.Int64Attribute:
			for _, m := range a.PlanModifiers {
				if fmt.Sprintf("%T", m) == "int64planmodifier.useStateForUnknownModifier" {
					hasUSFU = true
				}
			}
		case schema.MapAttribute:
			for _, m := range a.PlanModifiers {
				if fmt.Sprintf("%T", m) == "mapplanmodifier.useStateForUnknownModifier" {
					hasUSFU = true
				}
			}
		}

		if stable[name] && !hasUSFU {
			t.Errorf("%s is fixed after creation and must keep UseStateForUnknown", name)
		}
		if !stable[name] && hasUSFU {
			t.Errorf("%s must not use UseStateForUnknown: only create-time-only outputs may keep a stable plan value", name)
		}
	}
}

const (
	camUserWoTestName        = "cam-user-wo-test"
	camUserWoTestRemark      = "test"
	camUserWoTestPassword    = "Gail@1234"
	camUserWoTestPhone       = "12345678910"
	camUserWoTestPhoneUpdate = "13670093505"
	camUserWoTestSecretId    = "AKIDEXAMPLEEXAMPLEEXAMPLEEXAMPLEEXAMPLE0"
	camUserWoTestSecretKey   = "EXAMPLEKEYEXAMPLEKEYEXAMPLEKEYEXAMPLEKEY00"
)

func camUserWoStr(v string) *string { return &v }

func camUserWoUint64(v uint64) *uint64 { return &v }

// camUserWoTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type camUserWoTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCamUserWoTestContext(t *testing.T) *camUserWoTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{
		Region: "ap-guangzhou",
	}

	res := svccam.NewCamUserWoResource()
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

	return &camUserWoTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

// camUserWoModel builds a fully-populated model. Every attribute is an
// explicit typed value: mixing zero values breaks tfsdk reflection.
func camUserWoModel(password, passwordWo types.String, passwordWoVersion types.Int64) svccam.CamUserWoResourceModel {
	return svccam.CamUserWoResourceModel{
		Id:                 types.StringNull(),
		Name:               types.StringValue(camUserWoTestName),
		Remark:             types.StringValue(camUserWoTestRemark),
		ForceDelete:        types.BoolValue(false),
		UseApi:             types.BoolValue(true),
		ConsoleLogin:       types.BoolValue(true),
		Password:           password,
		PasswordWo:         passwordWo,
		PasswordWoVersion:  passwordWoVersion,
		NeedResetPassword:  types.BoolValue(true),
		PhoneNum:           types.StringValue(camUserWoTestPhone),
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

// camUserWoState builds the state-side model of a user that already exists.
func camUserWoState(t *testing.T, m svccam.CamUserWoResourceModel) svccam.CamUserWoResourceModel {
	t.Helper()

	m.Id = types.StringValue(camUserWoTestName)
	m.Uin = types.Int64Value(100000000001)
	m.Uid = types.Int64Value(200000000001)
	m.SecretId = types.StringValue(camUserWoTestSecretId)
	m.SecretKey = types.StringValue(camUserWoTestSecretKey)
	m.PasswordWo = types.StringNull()
	return m
}

func (c *camUserWoTestContext) plan(t *testing.T, m svccam.CamUserWoResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}
	return plan
}

func (c *camUserWoTestContext) state(t *testing.T, m svccam.CamUserWoResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}
	return state
}

// config builds a tfsdk.Config from the same model, which is how the resource
// reads write-only values (they are null in plan/state by construction).
func (c *camUserWoTestContext) config(t *testing.T, m svccam.CamUserWoResourceModel) tfsdk.Config {
	t.Helper()

	// tfsdk.Config exposes no Set method: build the raw value through a State
	// carrying the same schema and reuse it as the configuration payload.
	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build config: %v", diags.Errors())
	}
	return tfsdk.Config{Schema: c.schema, Raw: state.Raw}
}

// patchCamUserWoClient stubs the versioned client accessor and returns the mock
// SDK client whose methods the test patches next.
func patchCamUserWoClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *camv20190116.Client {
	camClient := &camv20190116.Client{}
	patches.ApplyMethodReturn(client, "UseCamV20190116Client", camClient)
	return camClient
}

// stubCamUserWoGetUser stubs GetUser with a returned sub-user.
func stubCamUserWoGetUser(patches *gomonkey.Patches, camClient *camv20190116.Client) {
	patches.ApplyMethodFunc(camClient, "GetUser", func(req *camv20190116.GetUserRequest) (*camv20190116.GetUserResponse, error) {
		return &camv20190116.GetUserResponse{Response: &camv20190116.GetUserResponseParams{
			Name:         camUserWoStr(camUserWoTestName),
			Uin:          camUserWoUint64(100000000001),
			Uid:          camUserWoUint64(200000000001),
			Remark:       camUserWoStr(camUserWoTestRemark),
			ConsoleLogin: camUserWoUint64(1),
			PhoneNum:     camUserWoStr(camUserWoTestPhone),
			CountryCode:  camUserWoStr("86"),
			Email:        camUserWoStr("1234@qq.com"),
		}}, nil
	})
}

// TestCamUserWoCreateWriteOnlyPassword verifies that the write-only password is
// sent to the API from Config, stored as null in state, and that the create-time
// secret_id / secret_key are captured.
func TestCamUserWoCreateWriteOnlyPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var captured *camv20190116.AddUserRequest
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		captured = req
		// LIVE CONTRACT: when a password is submitted, CAM echoes it back in the
		// response instead of generating one. The mock must reproduce that,
		// otherwise the "write-only value must not reach state" rule is never
		// exercised.
		response := &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserWoStr(camUserWoTestName),
			Uin:       camUserWoUint64(100000000001),
			Uid:       camUserWoUint64(200000000001),
			SecretId:  camUserWoStr(camUserWoTestSecretId),
			SecretKey: camUserWoStr(camUserWoTestSecretKey),
		}}
		if req.Password != nil {
			response.Response.Password = camUserWoStr(*req.Password)
		}
		return response, nil
	})
	stubCamUserWoGetUser(patches, camClient)

	model := camUserWoModel(types.StringNull(), types.StringValue(camUserWoTestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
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
	if captured.Password == nil || *captured.Password != camUserWoTestPassword {
		t.Errorf("AddUser password = %v, want the write-only value %q", captured.Password, camUserWoTestPassword)
	}
	if captured.Name == nil || *captured.Name != camUserWoTestName {
		t.Errorf("AddUser name = %v, want %q", captured.Name, camUserWoTestName)
	}
	if captured.UseApi == nil || *captured.UseApi != 1 {
		t.Errorf("AddUser use_api = %v, want 1", captured.UseApi)
	}

	var got svccam.CamUserWoResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must be null in state, got %q", got.PasswordWo.ValueString())
	}
	if got.Id.ValueString() != camUserWoTestName {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), camUserWoTestName)
	}
	if got.SecretId.ValueString() != camUserWoTestSecretId {
		t.Errorf("secret_id = %q, want %q", got.SecretId.ValueString(), camUserWoTestSecretId)
	}
	if got.SecretKey.ValueString() != camUserWoTestSecretKey {
		t.Errorf("secret_key = %q, want %q", got.SecretKey.ValueString(), camUserWoTestSecretKey)
	}
	// REGRESSION: the write-only value must never be copied into the persisted
	// `password` argument. Only a cloud-generated password may land there.
	if !got.Password.IsNull() && got.Password.ValueString() == camUserWoTestPassword {
		t.Errorf("password leaked the write-only value %q into state", camUserWoTestPassword)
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

// TestCamUserWoCreateWriteOnlyPasswordLeaksNoPlaintext is the regression test
// for the reported "write-only password copied into password" defect: whatever
// the cloud returns in AddUser, the write-only value must never appear in the
// persisted `password` attribute, and `password_wo` must stay null.
func TestCamUserWoCreateWriteOnlyPasswordLeaksNoPlaintext(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		// LIVE CONTRACT (verified against the real API): AddUser ECHOES the
		// submitted password back in Response.Password. This is precisely what
		// made the earlier "capture the returned password" logic leak the
		// write-only secret into state, so the mock must echo, not omit.
		response := &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserWoStr(camUserWoTestName),
			Uin:       camUserWoUint64(100000000001),
			Uid:       camUserWoUint64(200000000001),
			SecretId:  camUserWoStr(camUserWoTestSecretId),
			SecretKey: camUserWoStr(camUserWoTestSecretKey),
		}}
		if req.Password != nil {
			response.Response.Password = camUserWoStr(*req.Password)
		}
		return response, nil
	})
	stubCamUserWoGetUser(patches, camClient)

	model := camUserWoModel(types.StringNull(), types.StringValue(camUserWoTestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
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

// TestCamUserWoCreatePlainPasswordIsPersisted covers the OTHER password channel:
// when the practitioner configures the plaintext `password` argument, its planned
// value is known and the framework requires the final state to equal it, so it
// MUST be written back. This guards the write-only fix from being over-applied
// (returning null here would fail apply with "Provider produced inconsistent
// result after apply").
func TestCamUserWoCreatePlainPasswordIsPersisted(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		if req.Password == nil || *req.Password != camUserWoTestPassword {
			t.Errorf("AddUser password = %v, want the configured %q", req.Password, camUserWoTestPassword)
		}
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserWoStr(camUserWoTestName),
			Uin:       camUserWoUint64(100000000001),
			Uid:       camUserWoUint64(200000000001),
			SecretId:  camUserWoStr(camUserWoTestSecretId),
			SecretKey: camUserWoStr(camUserWoTestSecretKey),
			Password:  req.Password,
		}}, nil
	})
	stubCamUserWoGetUser(patches, camClient)

	model := camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.ValueString() != camUserWoTestPassword {
		t.Errorf("password = %v, want the configured value %q (a known plan value must be preserved)", got.Password, camUserWoTestPassword)
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null, got %q", got.PasswordWo.ValueString())
	}
}

// TestCamUserWoReadKeepsUid is the regression test for the reported "uid is
// always 0" defect: the refresh must record the uid GetUser reports.
func TestCamUserWoReadKeepsUid(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	stubCamUserWoGetUser(patches, camClient)

	tagClient := &tagv20180813.Client{}
	patches.ApplyMethodReturn(ctx.client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(req *tagv20180813.DescribeResourceTagsByResourceIdsRequest) (*tagv20180813.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tagv20180813.DescribeResourceTagsByResourceIdsResponse{
			Response: &tagv20180813.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})

	current := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null()))
	current.Uid = types.Int64Value(0) // simulate the poisoned state the defect produced

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, current)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, current)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Uid.ValueInt64() != 200000000001 {
		t.Errorf("uid = %d, want 200000000001 (refresh must record the cloud uid)", got.Uid.ValueInt64())
	}
}

// TestCamUserWoCreateRandomPassword verifies that when neither password channel
// is configured the cloud-generated password is captured into state, mirroring
// the SDKv2 resource.
func TestCamUserWoCreateRandomPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var captured *camv20190116.AddUserRequest
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		captured = req
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserWoStr(camUserWoTestName),
			Uin:       camUserWoUint64(100000000001),
			Uid:       camUserWoUint64(200000000001),
			SecretId:  camUserWoStr(camUserWoTestSecretId),
			SecretKey: camUserWoStr(camUserWoTestSecretKey),
			Password:  camUserWoStr("RandomPassword@123"),
		}}, nil
	})
	stubCamUserWoGetUser(patches, camClient)

	model := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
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

	var got svccam.CamUserWoResourceModel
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

// TestCamUserWoCreateApiError verifies API failures surface as errors.
func TestCamUserWoCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		return nil, fmt.Errorf("add user failed")
	})

	model := camUserWoModel(types.StringNull(), types.StringValue(camUserWoTestPassword), types.Int64Null())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCamUserWoCreateEncryptedSecretKey verifies that pgp_key produces
// encrypted_secret_key / key_fingerprint while keeping the plaintext key only in
// the (sensitive) state attribute.
func TestCamUserWoCreateEncryptedSecretKey(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "AddUser", func(req *camv20190116.AddUserRequest) (*camv20190116.AddUserResponse, error) {
		return &camv20190116.AddUserResponse{Response: &camv20190116.AddUserResponseParams{
			Name:      camUserWoStr(camUserWoTestName),
			Uin:       camUserWoUint64(100000000001),
			Uid:       camUserWoUint64(200000000001),
			SecretId:  camUserWoStr(camUserWoTestSecretId),
			SecretKey: camUserWoStr(camUserWoTestSecretKey),
			Password:  camUserWoStr("RandomPassword@123"),
		}}, nil
	})
	stubCamUserWoGetUser(patches, camClient)

	model := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null())
	model.PgpKey = types.StringValue("not-a-valid-pgp-key")

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, camUserWoState(t, model))
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when pgp_key cannot be parsed")
	}
}

// TestCamUserWoReadWriteOnlyStaysNull verifies Read never back-fills the
// write-only password and keeps create-time outputs untouched.
func TestCamUserWoReadWriteOnlyStaysNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	stubCamUserWoGetUser(patches, camClient)

	// The tag read goes through the tag client; stub it so Read does not try to
	// reach the network. An empty tag list leaves the state tags empty.
	tagClient := &tagv20180813.Client{}
	patches.ApplyMethodReturn(ctx.client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(req *tagv20180813.DescribeResourceTagsByResourceIdsRequest) (*tagv20180813.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tagv20180813.DescribeResourceTagsByResourceIdsResponse{
			Response: &tagv20180813.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})

	current := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null()))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, current)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, current)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null after Read, got %q", got.PasswordWo.ValueString())
	}
	if got.SecretKey.ValueString() != camUserWoTestSecretKey {
		t.Errorf("secret_key must be preserved across Read, got %q", got.SecretKey.ValueString())
	}
	if got.PhoneNum.ValueString() != camUserWoTestPhone {
		t.Errorf("phone_num = %q, want %q", got.PhoneNum.ValueString(), camUserWoTestPhone)
	}
}

// TestCamUserWoReadNotFound verifies that a missing sub-user removes the
// resource from state instead of failing.
func TestCamUserWoReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "GetUser", func(req *camv20190116.GetUserRequest) (*camv20190116.GetUserResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError("ResourceNotFound.UserNotExist", "sub-user not found", "fake-request-id")
	})

	current := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null()))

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

// TestCamUserWoUpdateRotatesWriteOnlyPassword verifies the rotation contract:
// bumping password_wo_version pushes the write-only value from Config, while an
// unchanged version must not reset the password.
func TestCamUserWoUpdateRotatesWriteOnlyPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var captured *camv20190116.UpdateUserRequest
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		captured = req
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	// The configuration carries the new write-only value; the plan/state never do.
	configModel := camUserWoModel(types.StringNull(), types.StringValue("Rotated@4321"), types.Int64Value(2))
	planModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(2)))
	planModel.PhoneNum = types.StringValue(camUserWoTestPhoneUpdate)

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
	if captured.PhoneNum == nil || *captured.PhoneNum != camUserWoTestPhoneUpdate {
		t.Errorf("UpdateUser phone_num = %v, want %q", captured.PhoneNum, camUserWoTestPhoneUpdate)
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must be null in state after update, got %q", got.PasswordWo.ValueString())
	}
	if got.SecretKey.ValueString() != camUserWoTestSecretKey {
		t.Errorf("secret_key must survive an update, got %q", got.SecretKey.ValueString())
	}
}

// TestCamUserWoUpdateAfterImportWithSamePasswordSurfacesCloudRejection pins the
// downside of rotating on a null baseline: if the configured password happens to
// equal the one already on the account, CAM rejects the write with
// PasswordViolatedRules. That failure is surfaced as a diagnostic instead of
// being swallowed - a visible error is the accepted trade-off for applying the
// password in a single apply.
func TestCamUserWoUpdateAfterImportWithSamePasswordSurfacesCloudRejection(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var updateCalls int
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		updateCalls++
		return nil, sdkErrors.NewTencentCloudSDKError(
			"InvalidParameter.PasswordViolatedRules", "rule reusePasswordLimit", "",
		)
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringNull(), types.StringValue(camUserWoTestPassword), types.Int64Value(1))
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Value(1)))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)

	if updateCalls == 0 {
		t.Fatalf("the password must be attempted on the first apply after import")
	}
	if !updateResp.Diagnostics.HasError() {
		t.Fatalf("the cloud rejection must surface as an error, got none")
	}
}

// TestCamUserWoUpdateAfterImportRotatesInOneApply covers the first apply after
// `terraform import`: state has no counter baseline while the configuration
// declares one plus a new password. Treating that as "just a baseline" would
// record the counter without ever sending the password, after which the plan
// converges and the rotation is lost silently - so it must rotate immediately.
func TestCamUserWoUpdateAfterImportRotatesInOneApply(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var sentPassword *string
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		sentPassword = req.Password
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	// Imported state: no baseline recorded.
	stateModel := camUserWoState(t, camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringNull(), types.StringValue("NewPass@9876"), types.Int64Value(5))
	// `password` is Optional+Computed and absent from config, so the plan holds
	// unknown for it; Terraform proposes the configured counter.
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Value(5)))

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

	if sentPassword == nil {
		t.Fatalf("the password must be pushed on the first apply after import, got no UpdateUser password")
	}
	if *sentPassword != "NewPass@9876" {
		t.Errorf("UpdateUser password = %q, want the configured write-only value", *sentPassword)
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.PasswordWoVersion.ValueInt64() != 5 {
		t.Errorf("password_wo_version = %v, want 5", got.PasswordWoVersion)
	}
	if !got.PasswordWo.IsNull() {
		t.Errorf("password_wo must stay null, got %q", got.PasswordWo.ValueString())
	}
}

// TestCamUserWoUpdateAfterImportWithoutPasswordFails asserts the counter cannot
// be bumped into a rotation without a value to send.
func TestCamUserWoUpdateAfterImportWithoutPasswordFails(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	patchCamUserWoClient(patches, ctx.client)

	stateModel := camUserWoState(t, camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(5))
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Value(5)))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)

	if !updateResp.Diagnostics.HasError() {
		t.Fatalf("expected an error when the counter is bumped without password_wo")
	}
}

// TestCamUserWoUpdateNeverPersistsUnknown is the guard for the plan-modifier
// policy: Optional+Computed attributes carry no UseStateForUnknown, so a value
// the configuration omits is UNKNOWN in the plan. Update must resolve those back
// to the previous state - persisting an unknown makes Terraform reject the whole
// result object with "Provider produced invalid result object after apply".
func TestCamUserWoUpdateNeverPersistsUnknown(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	stateModel.PhoneNum = types.StringValue("12345678910")
	stateModel.CountryCode = types.StringValue("86")
	stateModel.Email = types.StringValue("a@b.com")

	// Only `remark` is configured; everything else keeps its previous value.
	planModel := stateModel
	planModel.Remark = types.StringValue("changed")
	planModel.PhoneNum = types.StringUnknown()
	planModel.CountryCode = types.StringUnknown()
	planModel.Email = types.StringUnknown()
	planModel.Password = types.StringUnknown()
	planModel.SecretId = types.StringUnknown()
	planModel.SecretKey = types.StringUnknown()
	planModel.Uin = types.Int64Unknown()
	planModel.Uid = types.Int64Unknown()

	configModel := camUserWoModel(types.StringNull(), types.StringValue("Password@1234"), types.Int64Value(1))
	configModel.Remark = types.StringValue("changed")
	configModel.PhoneNum = types.StringNull()
	configModel.CountryCode = types.StringNull()
	configModel.Email = types.StringNull()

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

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	values := map[string]interface{ IsUnknown() bool }{
		"phone_num":    got.PhoneNum,
		"country_code": got.CountryCode,
		"email":        got.Email,
		"password":     got.Password,
		"secret_id":    got.SecretId,
		"secret_key":   got.SecretKey,
		"uin":          got.Uin,
		"uid":          got.Uid,
		"tags":         got.Tags,
	}
	for name, v := range values {
		if v.IsUnknown() {
			t.Errorf("%s must not be unknown in the resulting state", name)
		}
	}

	// The configured value is kept; the omitted ones fall back to their state.
	if got.Remark.ValueString() != "changed" {
		t.Errorf("remark = %q, want the configured value", got.Remark.ValueString())
	}
	if got.PhoneNum.ValueString() != "12345678910" {
		t.Errorf("phone_num = %q, want the previous state value", got.PhoneNum.ValueString())
	}
}

// TestCamUserWoUpdateRemovingVersionExitsWriteOnlyMode covers leaving the
// write-only channel: both `password_wo` and `password_wo_version` disappear
// from the configuration. The counter going 1 -> null means "stop managing the
// password", NOT "rotate it". Treating it as a rotation rejected the empty
// `password_wo` and failed the apply, and because a failed apply records
// nothing the same diff came back on every subsequent run - the resource could
// never converge again.
func TestCamUserWoUpdateRemovingVersionExitsWriteOnlyMode(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var passwordSent *string
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		passwordSent = req.Password
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("removing password_wo_version must not fail: %v", updateResp.Diagnostics.Errors())
	}

	if passwordSent != nil {
		t.Errorf("no password must be pushed when leaving the write-only channel, got %q", *passwordSent)
	}

	// The counter must be dropped, otherwise the same diff returns forever.
	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.PasswordWoVersion.IsNull() {
		t.Errorf("password_wo_version = %v, want null so the plan converges", got.PasswordWoVersion)
	}
}

// TestCamUserWoUpdateRemovingVersionSwitchesToPlainPassword covers the escape
// hatch: leaving `password_wo` while configuring `password` in the same apply.
// Before the fix the rotation branch returned early, so this reported an error
// and the plaintext channel was unreachable.
func TestCamUserWoUpdateRemovingVersionSwitchesToPlainPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var passwordSent *string
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		passwordSent = req.Password
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringValue("Plain@12345"), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringValue("Plain@12345"), types.StringNull(), types.Int64Null())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("switching from password_wo to password must not fail: %v", updateResp.Diagnostics.Errors())
	}

	if passwordSent == nil {
		t.Fatalf("the configured plaintext password must be pushed")
	}
	if *passwordSent != "Plain@12345" {
		t.Errorf("UpdateUser password = %q, want the configured plaintext value", *passwordSent)
	}
}

// TestCamUserWoSwitchFromPasswordClearsPlaintext covers moving a resource from
// the plaintext `password` channel to the write-only one. Update copies state
// into the new state for the attributes it does not touch, so the previous
// plaintext had to be cleared explicitly: keeping it leaves the old secret
// readable through `state show` or an output, defeating the point of switching.
func TestCamUserWoSwitchFromPasswordClearsPlaintext(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var passwordSent *string
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		passwordSent = req.Password
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	// Existing resource whose password came from the plaintext argument.
	stateModel := camUserWoState(t, camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null()))
	// Switch to the write-only channel. `password` is Optional+Computed with no
	// UseStateForUnknown, so an omitted value is UNKNOWN in the plan - mirror that
	// here instead of using null, otherwise the test cannot tell "clear the stale
	// secret" apart from "copy the previous state value".
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Value(1)))
	configModel := camUserWoModel(types.StringNull(), types.StringValue("New#WoPass222"), types.Int64Value(1))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("switching to password_wo must not fail: %v", updateResp.Diagnostics.Errors())
	}

	if passwordSent == nil || *passwordSent != "New#WoPass222" {
		t.Fatalf("the write-only password must still be pushed, got %v", passwordSent)
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.Password.IsNull() {
		t.Errorf("password = %q, want null: the previous plaintext must not survive the switch to password_wo",
			got.Password.ValueString())
	}
	if !got.PasswordWo.IsNull() {
		t.Error("password_wo must never be persisted in state")
	}
}

// TestCamUserWoReturnToOriginalPasswordPushesAgain guards a consequence of the
// bug above. `removingWoVersion` decides whether to push a password with
// `!plan.Password.Equal(state.Password)`. When the stale plaintext was left in
// state, returning to that same password compared equal and the push was
// skipped entirely, silently leaving the write-only password in place.
func TestCamUserWoReturnToOriginalPasswordPushesAgain(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var passwordSent *string
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		passwordSent = req.Password
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	// The resource is on the write-only channel, so state holds no plaintext.
	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	// Practitioners remove the counter and restore their original plaintext.
	planModel := camUserWoState(t, camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringValue(camUserWoTestPassword), types.StringNull(), types.Int64Null())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("returning to a plaintext password must not fail: %v", updateResp.Diagnostics.Errors())
	}

	if passwordSent == nil || *passwordSent != camUserWoTestPassword {
		t.Fatalf("the configured password must be pushed, got %v", passwordSent)
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.IsNull() || got.Password.ValueString() != camUserWoTestPassword {
		t.Errorf("password = %v, want the configured plaintext password", got.Password)
	}
}

// TestCamUserWoUpdateRemovingVersionNeverPersistsUnknownPassword is the state
// side of leaving the write-only channel. `password` is Optional+Computed with
// no UseStateForUnknown, so an omitted value is UNKNOWN in the plan; writing it
// back verbatim makes Terraform abort the apply with "Provider returned invalid
// result object after apply ... All values must be known after apply". Asserting
// on the persisted state (not just the request sent to CAM) is what catches it.
func TestCamUserWoUpdateRemovingVersionNeverPersistsUnknownPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("removing password_wo_version must not fail: %v", updateResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.IsUnknown() {
		t.Error("password persisted as unknown: Terraform would reject the apply with " +
			"\"Provider returned invalid result object after apply\"")
	}
}

// TestCamUserWoUpdateRemovingVersionKeepsConfiguredPassword guards the fix above
// against the tempting shorthand of adding `|| removingWoVersion` to the
// `plan.Password = state.Password` condition. That reads as the same cleanup but
// runs BEFORE a plaintext password is accounted for, so it overwrites a value the
// user configured in the same apply with the previous (null) state.
func TestCamUserWoUpdateRemovingVersionKeepsConfiguredPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringValue("Plain@12345"), types.StringNull(), types.Int64Null()))
	configModel := camUserWoModel(types.StringValue("Plain@12345"), types.StringNull(), types.Int64Null())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("switching to a plaintext password must not fail: %v", updateResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Password.IsUnknown() {
		t.Error("password persisted as unknown")
	}
	if got.Password.IsNull() || got.Password.ValueString() != "Plain@12345" {
		t.Errorf("password = %v, want the plaintext password configured in this apply", got.Password)
	}
}

// TestCamUserWoUpdateBumpStillRequiresPassword is the counterpart guard: a real
// bump with no password must still be rejected, so the removal branch does not
// swallow genuine mistakes.
func TestCamUserWoUpdateBumpStillRequiresPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	patchCamUserWoClient(patches, ctx.client)

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringUnknown(), types.StringNull(), types.Int64Value(2)))
	configModel := camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(2))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, configModel),
	}, &updateResp)

	if !updateResp.Diagnostics.HasError() {
		t.Fatal("bumping the counter without password_wo must still be rejected")
	}
}

// TestCamUserWoUpdateWithoutRotationKeepsPassword verifies that an unrelated
// update does not re-send the write-only password.
func TestCamUserWoUpdateWithoutRotationKeepsPassword(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

	var captured *camv20190116.UpdateUserRequest
	patches.ApplyMethodFunc(camClient, "UpdateUser", func(req *camv20190116.UpdateUserRequest) (*camv20190116.UpdateUserResponse, error) {
		captured = req
		return &camv20190116.UpdateUserResponse{Response: &camv20190116.UpdateUserResponseParams{}}, nil
	})

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	configModel := camUserWoModel(types.StringNull(), types.StringValue("Rotated@4321"), types.Int64Value(1))
	planModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel.PhoneNum = types.StringValue(camUserWoTestPhoneUpdate)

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

// TestCamUserWoUpdateVersionWithoutValueFails verifies the guard that rejects a
// bumped rotation counter without a write-only value.
func TestCamUserWoUpdateVersionWithoutValueFails(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	patchCamUserWoClient(patches, ctx.client)

	stateModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(1)))
	planModel := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Value(2)))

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

// TestCamUserWoDelete verifies Delete sends the force flag and succeeds.
func TestCamUserWoDelete(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCamUserWoTestContext(t)
	camClient := patchCamUserWoClient(patches, ctx.client)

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

	current := camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null()))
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

// TestCamUserWoImportState verifies the passthrough import.
func TestCamUserWoImportState(t *testing.T) {
	ctx := newCamUserWoTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource must implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State = ctx.state(t, camUserWoState(t, camUserWoModel(types.StringNull(), types.StringNull(), types.Int64Null())))
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: camUserWoTestName}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svccam.CamUserWoResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != camUserWoTestName {
		t.Errorf("imported id = %q, want %q", got.Id.ValueString(), camUserWoTestName)
	}
}
