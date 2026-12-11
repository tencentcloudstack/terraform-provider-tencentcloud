package cam

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cam "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cam/v20190116"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	svctag "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tag"
)

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value.
var (
	_ resource.ResourceWithConfigure   = &CamUserWoResource{}
	_ resource.ResourceWithImportState = &CamUserWoResource{}
)

// NewCamUserWoResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
//
// tencentcloud_cam_user_wo manages a CAM sub-user through the
// terraform-plugin-framework. It supports the write-only attribute
// `password_wo`, which keeps the plaintext password out of the state file;
// that attribute requires a framework-based resource.
func NewCamUserWoResource() resource.Resource {
	return &CamUserWoResource{}
}

// camUserWoRetryTimeout bounds the eventual-consistency window that follows
// AddUser: the sub-user is readable a moment after creation, so the initial
// read is retried until it shows up.
const camUserWoRetryTimeout = 60 * time.Second

// CamUserWoResource implements resource.Resource for tencentcloud_cam_user_wo.
type CamUserWoResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// CamUserWoResourceModel maps every schema attribute; each one appears here
// exactly once, in schema order.
//
// PasswordWo is the write-only counterpart of Password. Terraform never
// persists a write-only attribute in plan or state, so this field only carries
// data during a single Create/Update operation (read from req.Config) and is
// always types.StringNull() in plan/state.
type CamUserWoResourceModel struct {
	Id                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Remark             types.String `tfsdk:"remark"`
	ForceDelete        types.Bool   `tfsdk:"force_delete"`
	UseApi             types.Bool   `tfsdk:"use_api"`
	ConsoleLogin       types.Bool   `tfsdk:"console_login"`
	Password           types.String `tfsdk:"password"`
	PasswordWo         types.String `tfsdk:"password_wo"`
	PasswordWoVersion  types.Int64  `tfsdk:"password_wo_version"`
	NeedResetPassword  types.Bool   `tfsdk:"need_reset_password"`
	PhoneNum           types.String `tfsdk:"phone_num"`
	CountryCode        types.String `tfsdk:"country_code"`
	Email              types.String `tfsdk:"email"`
	Uin                types.Int64  `tfsdk:"uin"`
	Uid                types.Int64  `tfsdk:"uid"`
	SecretId           types.String `tfsdk:"secret_id"`
	SecretKey          types.String `tfsdk:"secret_key"`
	PgpKey             types.String `tfsdk:"pgp_key"`
	EncryptedSecretKey types.String `tfsdk:"encrypted_secret_key"`
	KeyFingerprint     types.String `tfsdk:"key_fingerprint"`
	Tags               types.Map    `tfsdk:"tags"`
}

func (r *CamUserWoResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cam_user_wo"
}

func (r *CamUserWoResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CAM sub-user (terraform-plugin-framework implementation). " +
			"Compared with tencentcloud_cam_user this resource additionally supports the write-only attribute " +
			"`password_wo`, whose value is never persisted in Terraform plan or state, and the `encrypted_secret_key` " +
			"output produced when `pgp_key` is configured.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the CAM user, which is the sub-user name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the CAM user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Remark of the CAM user.",
			},
			"force_delete": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicate whether to force delete the CAM user. If set false, the API secret key will be checked and deletion fails when one exists; otherwise the user is deleted directly. Default is false.",
			},
			"use_api": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Indicate whether to generate the API secret key or not.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"console_login": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicate whether the CAM user can log in to the web console or not.",
			},
			// `password` and `password_wo` stay nullable without any Default or
			// UseStateForUnknown plan modifier. `password` is Optional+Computed
			// because CAM generates a random password when it is omitted;
			// attaching a plan modifier would make the framework require the
			// unknown plan value, which fails with "Provider produced
			// inconsistent result after apply" because the configured value is
			// not copied into the computed plan value.
			"password": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Description: "The password of the CAM user. Only required when `console_login` is true. If neither `password` nor `password_wo` is set, a random password is generated by the cloud and stored in this argument. Conflicts with `password_wo`. Superseded by `password_wo` and ignored once `password_wo` is set.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("password_wo")),
				},
			},
			"password_wo": schema.StringAttribute{
				Optional:    true,
				WriteOnly:   true,
				Sensitive:   true,
				Description: "Write-only password of the CAM user. The value is sent to the API but never persisted in Terraform plan or state, so it is safe to feed from an external secret manager. Requires `password_wo_version` to be set alongside it, conflicts with `password`, and needs Terraform CLI 1.11 and later.",
				Validators: []validator.String{
					camUserWoPasswordValidator{},
					stringvalidator.ConflictsWith(path.MatchRoot("password")),
					stringvalidator.AlsoRequires(path.MatchRoot("password_wo_version")),
				},
			},
			// password_wo itself carries no diff (write-only values never enter
			// plan), so an integer counter is required to express "rotate the
			// password". Bump this value to trigger an Update.
			"password_wo_version": schema.Int64Attribute{
				Optional:    true,
				Description: "An integer value used to trigger an update for `password_wo`. Because a write-only value never produces a diff, incrementing this integer is the supported way to push a new `password_wo` value to CAM; it must be at least 1 and is required whenever `password_wo` is set. A resource imported with `terraform import` has no recorded value here, so setting it after an import also triggers a push; if that password equals the one already on the account, CAM rejects the change because of the account password reuse rule. Removing this argument stops Terraform from managing the password: no password is sent, and the resource falls back to the `password` argument when one is configured.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
					int64validator.AlsoRequires(path.MatchRoot("password_wo")),
				},
			},
			"need_reset_password": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Indicate whether the CAM user needs to reset the password at the first login.",
			},
			"phone_num": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Phone number of the CAM user.",
			},
			"country_code": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Country code of the phone number, for example: '86'.",
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Email of the CAM user.",
			},
			"uin": schema.Int64Attribute{
				Computed:    true,
				Description: "Uin of the CAM user.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"uid": schema.Int64Attribute{
				Computed:    true,
				Description: "Uid of the CAM user.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// secret_id / secret_key are returned exactly once by AddUser and
			// never again by GetUser, so they can only be captured on create.
			// They are NOT write-only: Terraform's write-only semantics apply to
			// inputs, and storing the API key in state is the only way to read it
			// back afterwards. Set `pgp_key` to keep the plaintext out of state
			// via `encrypted_secret_key` instead. See the resource description.
			"secret_id": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Secret ID of the CAM user, returned by the AddUser API at creation time only.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"secret_key": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Secret key of the CAM user, returned by the AddUser API at creation time only. Set `pgp_key` to obtain `encrypted_secret_key` and keep the plaintext out of state.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pgp_key": schema.StringAttribute{
				Optional:    true,
				Description: "Either a base64-encoded PGP public key, or a keybase username in the form `keybase:some_person_that_exists`, used to produce `encrypted_secret_key`. When set, prefer `encrypted_secret_key` over `secret_key` so the plaintext key never leaves the provider.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"encrypted_secret_key": schema.StringAttribute{
				Computed:    true,
				Description: "The `secret_key` encrypted with `pgp_key`, base64 encoded. This attribute is not available for imported resources. It may be decrypted with a command such as `terraform output -raw encrypted_secret_key | base64 --decode | keybase pgp decrypt`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"key_fingerprint": schema.StringAttribute{
				Computed:    true,
				Description: "Fingerprint of the PGP key used to encrypt `secret_key`. This attribute is not available for imported resources.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of tags used to associate different resources.",
			},
		},
	}
}

// Create handles `terraform apply` for a new CAM sub-user.
func (r *CamUserWoResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CamUserWoResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	password, passwordSource, diags := resolveCamUserWoPasswordWrite(ctx, req.Config, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	addUserRequest := cam.NewAddUserRequest()
	addUserRequest.Name = camUserWoStringPtr(plan.Name.ValueString())

	if !plan.Remark.IsUnknown() && !plan.Remark.IsNull() {
		addUserRequest.Remark = camUserWoStringPtr(plan.Remark.ValueString())
	}
	if !plan.UseApi.IsUnknown() && !plan.UseApi.IsNull() {
		addUserRequest.UseApi = camUserWoBoolToUint64Ptr(plan.UseApi.ValueBool())
	}
	if !plan.ConsoleLogin.IsUnknown() && !plan.ConsoleLogin.IsNull() {
		addUserRequest.ConsoleLogin = camUserWoBoolToUint64Ptr(plan.ConsoleLogin.ValueBool())
	}
	if !plan.NeedResetPassword.IsUnknown() && !plan.NeedResetPassword.IsNull() {
		addUserRequest.NeedResetPassword = camUserWoBoolToUint64Ptr(plan.NeedResetPassword.ValueBool())
	}
	if !plan.PhoneNum.IsUnknown() && !plan.PhoneNum.IsNull() {
		addUserRequest.PhoneNum = camUserWoStringPtr(plan.PhoneNum.ValueString())
	}
	if !plan.CountryCode.IsUnknown() && !plan.CountryCode.IsNull() {
		addUserRequest.CountryCode = camUserWoStringPtr(plan.CountryCode.ValueString())
	}
	if !plan.Email.IsUnknown() && !plan.Email.IsNull() {
		addUserRequest.Email = camUserWoStringPtr(plan.Email.ValueString())
	}
	if passwordSource != camUserWoPasswordFromCloud {
		addUserRequest.Password = camUserWoStringPtr(password)
	}

	service := NewCamService(r.Client())
	userId, generatedPassword, secretId, secretKey, createdUin, createdUid, err := service.CreateCamUserSubUser(ctx, addUserRequest)
	if err != nil {
		resp.Diagnostics.Append(fwHelper.WrapSDKError(fmt.Sprintf("AddUser failed for %q", plan.Name.ValueString()), err))
		return
	}
	if userId == "" {
		resp.Diagnostics.AddError("Failed to create CAM user",
			"AddUser returned an empty response: the CAM user name is missing.")
		return
	}

	plan.Id = types.StringValue(userId)

	// secret_id / secret_key / password are only ever returned here; capture
	// them before the first read, because GetUser never returns them again.
	plan.SecretId = fwHelper.StringValueOrNull(secretId)
	plan.SecretKey = fwHelper.StringValueOrNull(secretKey)
	// HARD RULE: the value the practitioner submitted through `password_wo` must
	// never reach `password`. `password` is Optional+Computed (NOT write-only), so
	// the framework does not nullify it on the provider's behalf.
	//
	// The trap is the AddUser response: when a password is submitted, CAM ECHOES
	// IT BACK in Response.Password, so `generatedPassword` is literally the
	// write-only value. Trusting it would persist the "never persisted" secret in
	// plaintext state. Only the cloud-GENERATED case may be recorded.
	switch passwordSource {
	case camUserWoPasswordFromWriteOnly:
		plan.Password = types.StringNull()
	case camUserWoPasswordFromPlainAttribute:
		// A configured `password` is a known planned value; the framework requires
		// the final state to match it, so write it back verbatim.
		plan.Password = types.StringValue(password)
	default:
		// No channel configured: CAM generated the password and this is the only
		// place it is ever reported.
		plan.Password = fwHelper.StringValueOrNull(generatedPassword)
	}
	// write-only values must never be persisted in state.
	plan.PasswordWo = types.StringNull()

	resp.Diagnostics.Append(r.encryptSecretKey(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	uin, uid, err := r.waitUserReady(ctx, userId, createdUin, createdUid)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read CAM user after creation",
			fmt.Sprintf("The CAM user %q was created but could not be read back within %s: %v", userId, camUserWoRetryTimeout, err))
		return
	}
	plan.Uin = types.Int64Value(int64(uin))
	plan.Uid = types.Int64Value(int64(uid))

	if diags := r.applyTags(ctx, userId, uin, plan.Tags); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	// Settle every remaining Computed value: leaving an unknown in the final
	// state makes Terraform reject the apply with "Provider produced
	// inconsistent result after apply".
	plan.Password = camUserWoSettleString(plan.Password)
	if plan.ForceDelete.IsUnknown() || plan.ForceDelete.IsNull() {
		plan.ForceDelete = types.BoolValue(false)
	}
	if plan.UseApi.IsUnknown() || plan.UseApi.IsNull() {
		plan.UseApi = types.BoolValue(true)
	}
	if plan.NeedResetPassword.IsUnknown() || plan.NeedResetPassword.IsNull() {
		plan.NeedResetPassword = types.BoolValue(true)
	}
	// console_login has no Default either, so an omitted value arrives unknown.
	// CAM's own default is false, so record that instead of leaking the unknown.
	if plan.ConsoleLogin.IsUnknown() {
		plan.ConsoleLogin = types.BoolValue(false)
	}
	plan.Remark = camUserWoSettleString(plan.Remark)
	plan.PhoneNum = camUserWoSettleString(plan.PhoneNum)
	plan.CountryCode = camUserWoSettleString(plan.CountryCode)
	plan.Email = camUserWoSettleString(plan.Email)
	plan.SecretId = camUserWoSettleString(plan.SecretId)
	plan.SecretKey = camUserWoSettleString(plan.SecretKey)
	plan.PgpKey = camUserWoSettleString(plan.PgpKey)
	plan.EncryptedSecretKey = camUserWoSettleString(plan.EncryptedSecretKey)
	plan.KeyFingerprint = camUserWoSettleString(plan.KeyFingerprint)
	plan.PasswordWoVersion = camUserWoSettleInt64(plan.PasswordWoVersion)
	if plan.Tags.IsUnknown() || plan.Tags.IsNull() {
		plan.Tags = types.MapValueMust(types.StringType, map[string]attr.Value{})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CamUserWoResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CamUserWoResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userId := state.Id.ValueString()

	service := NewCamService(r.Client())
	getUserRequest := cam.NewGetUserRequest()
	getUserRequest.Name = fwHelper.StringPointerFromValue(state.Id)

	user, err := service.DescribeCamUserSubUser(ctx, getUserRequest)
	if err != nil {
		// "Confirmed absent" is the shared sentinel: drop the resource instead
		// of failing the refresh. The judgement stays inline here because a
		// shared refresh helper with an unconditional State.Set would overwrite
		// RemoveResource.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.Append(fwHelper.WrapSDKError(fmt.Sprintf("GetUser failed for %q", userId), err))
		return
	}

	state.Id = types.StringValue(userId)
	state.Name = types.StringValue(userId)
	state.Uin = fwHelper.Int64ValueFromUint(user.Uin)
	state.Uid = fwHelper.Int64ValueFromUint(user.Uid)
	state.Remark = camUserWoStringOrEmptyValue(user.Remark)
	state.PhoneNum = camUserWoStringOrEmptyValue(user.PhoneNum)
	state.CountryCode = camUserWoStringOrEmptyValue(user.CountryCode)
	state.Email = camUserWoStringOrEmptyValue(user.Email)
	if user.ConsoleLogin != nil {
		state.ConsoleLogin = types.BoolValue(*user.ConsoleLogin != 0)
	}

	// secret_id / secret_key / password / encrypted_secret_key / key_fingerprint
	// are create-time only outputs: the read API never returns them, so they are
	// intentionally left untouched here. They carry no UseStateForUnknown either,
	// so their plan value surfaces as "(known after apply)" until the create
	// response fills them - which is the intended trade-off.
	// password_wo is write-only and must stay null in state.
	state.PasswordWo = types.StringNull()

	// Settle the Optional+Computed booleans that the read API does not report, so
	// an import (or a state refreshed after a partial apply) never keeps an
	// unknown / null value in state.
	state.ForceDelete = camUserWoSettleBool(state.ForceDelete, false)
	state.UseApi = camUserWoSettleBool(state.UseApi, true)
	state.NeedResetPassword = camUserWoSettleBool(state.NeedResetPassword, true)
	state.ConsoleLogin = camUserWoSettleBool(state.ConsoleLogin, false)
	state.Password = camUserWoSettleString(state.Password)
	state.SecretId = camUserWoSettleString(state.SecretId)
	state.SecretKey = camUserWoSettleString(state.SecretKey)
	state.PgpKey = camUserWoSettleString(state.PgpKey)
	state.EncryptedSecretKey = camUserWoSettleString(state.EncryptedSecretKey)
	state.KeyFingerprint = camUserWoSettleString(state.KeyFingerprint)
	// password_wo_version is Optional-only (no Computed), so Terraform keeps the
	// configured value in the post-import plan. Recording the known value here
	// establishes the rotation baseline right after `terraform import`; Read never
	// invents a value when the counter is null.
	if !state.PasswordWoVersion.IsUnknown() {
		state.PasswordWoVersion = camUserWoSettleInt64(state.PasswordWoVersion)
	}

	if user.Uin != nil {
		tags, diags := r.readTags(ctx, userId, *user.Uin)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.Tags = tags
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CamUserWoResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CamUserWoResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CamUserWoResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userId := state.Id.ValueString()

	// The write-only password is only readable from Config: it is null in both
	// plan and state by construction.
	var configWo types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &configWo)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A write-only value never produces a diff, so `password_wo_version` is the
	// only signal that the practitioner wants the password pushed again. Pushing
	// it on every unrelated update would silently reset the password.
	//
	// A null counter in state means NO BASELINE has ever been recorded - the
	// resource was imported, or the state predates the counter. Treating
	// null -> 1 as a rotation would resend the password on the first apply after
	// `terraform import`, which either trips the account's reuse_password_limit
	// rule (and then never converges, because the failed apply does not record the
	// counter) or silently rewrites the same value. The configured value is
	// adopted as the baseline instead of being interpreted as intent.
	// Removing the counter is a different intent from bumping it: bumping asks
	// for the configured password to be pushed, removing means Terraform should
	// stop managing the password at all. Both look like "the counter changed", so
	// the removal has to be recognised first - otherwise the rotation branch
	// rejects an empty `password_wo` and the configuration can never converge.
	removingWoVersion := plan.PasswordWoVersion.IsNull() && !state.PasswordWoVersion.IsNull() && !state.PasswordWoVersion.IsUnknown()
	woRotation := !removingWoVersion &&
		camUserWoPasswordWoRotationRequested(plan.PasswordWoVersion, state.PasswordWoVersion)

	updateUserRequest := cam.NewUpdateUserRequest()
	updateUserRequest.Name = camUserWoStringPtr(userId)
	hasChange := false

	if !plan.Remark.Equal(state.Remark) && !plan.Remark.IsUnknown() {
		updateUserRequest.Remark = camUserWoStringPtr(plan.Remark.ValueString())
		hasChange = true
	}
	if !plan.ConsoleLogin.Equal(state.ConsoleLogin) && !plan.ConsoleLogin.IsUnknown() {
		updateUserRequest.ConsoleLogin = camUserWoBoolToUint64Ptr(plan.ConsoleLogin.ValueBool())
		hasChange = true
	}
	if !plan.NeedResetPassword.Equal(state.NeedResetPassword) && !plan.NeedResetPassword.IsUnknown() {
		updateUserRequest.NeedResetPassword = camUserWoBoolToUint64Ptr(plan.NeedResetPassword.ValueBool())
		hasChange = true
	}
	if !plan.PhoneNum.Equal(state.PhoneNum) && !plan.PhoneNum.IsUnknown() {
		updateUserRequest.PhoneNum = camUserWoStringPtr(plan.PhoneNum.ValueString())
		hasChange = true
	}
	if !plan.CountryCode.Equal(state.CountryCode) && !plan.CountryCode.IsUnknown() {
		updateUserRequest.CountryCode = camUserWoStringPtr(plan.CountryCode.ValueString())
		hasChange = true
	}
	if !plan.Email.Equal(state.Email) && !plan.Email.IsUnknown() {
		updateUserRequest.Email = camUserWoStringPtr(plan.Email.ValueString())
		hasChange = true
	}

	switch {
	case removingWoVersion:
		// Terraform stops managing the password, so nothing is pushed and the
		// counter is dropped from state (see the settle step below). A plaintext
		// `password` configured in the same apply still wins, which is what makes
		// switching from `password_wo` back to `password` work.
		if !plan.Password.IsUnknown() && !plan.Password.IsNull() && !plan.Password.Equal(state.Password) {
			updateUserRequest.Password = camUserWoStringPtr(plan.Password.ValueString())
			hasChange = true
		}
	case woRotation:
		if configWo.IsNull() || configWo.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("password_wo_version"),
				"password_wo is required when password_wo_version is bumped",
				"`password_wo_version` was changed but no `password_wo` value is present in the "+
					"configuration, so there is nothing to send to CAM. To stop managing the password "+
					"instead, remove `password_wo_version` from the configuration.",
			)
			return
		}
		updateUserRequest.Password = camUserWoStringPtr(configWo.ValueString())
		hasChange = true
	case !plan.Password.Equal(state.Password) && !plan.Password.IsUnknown() && !plan.Password.IsNull():
		updateUserRequest.Password = camUserWoStringPtr(plan.Password.ValueString())
		hasChange = true
	}

	service := NewCamService(r.Client())
	// Only call the write API when one of ITS OWN attributes changed. A
	// timeouts-only or tags-only update must not fire a no-op ModifyUser.
	if hasChange {
		if err := service.UpdateCamUserSubUser(ctx, updateUserRequest); err != nil {
			resp.Diagnostics.Append(fwHelper.WrapSDKError(fmt.Sprintf("UpdateUser failed for %q", userId), err))
			return
		}
	}

	if !plan.Tags.Equal(state.Tags) {
		var (
			prevUin *uint64
			prevUid *uint64
		)
		if !state.Uin.IsNull() && !state.Uin.IsUnknown() {
			v := uint64(state.Uin.ValueInt64())
			prevUin = &v
		}
		if !state.Uid.IsNull() && !state.Uid.IsUnknown() {
			v := uint64(state.Uid.ValueInt64())
			prevUid = &v
		}

		uin, _, err := r.waitUserReady(ctx, userId, prevUin, prevUid)
		if err != nil {
			resp.Diagnostics.AddError("Failed to read CAM user before updating tags", err.Error())
			return
		}
		replaceTags, deleteTags := svctag.DiffTags(
			camUserWoMapToInterfaceMap(state.Tags),
			camUserWoMapToInterfaceMap(plan.Tags),
		)
		tagService := svctag.NewTagService(r.Client())
		resourceName := tccommon.BuildTagResourceName("cam", "uin", r.Client().Region, strconv.FormatUint(uin, 10))
		if err := tagService.ModifyTags(ctx, resourceName, replaceTags, deleteTags); err != nil {
			resp.Diagnostics.AddError("Failed to update CAM user tags", err.Error())
			return
		}
	}

	// Carry over the create-time-only outputs and clear the write-only value.
	plan.Id = state.Id
	plan.Uin = state.Uin
	plan.Uid = state.Uid
	plan.SecretId = state.SecretId
	plan.SecretKey = state.SecretKey
	plan.EncryptedSecretKey = state.EncryptedSecretKey
	plan.KeyFingerprint = state.KeyFingerprint

	// Optional+Computed attributes carry no UseStateForUnknown, so a value the
	// configuration omits is UNKNOWN in the plan (not the previous state value).
	// Persisting it as-is would return an unknown from apply and Terraform would
	// reject the result, so fall back to the current state: the cloud value is
	// still refreshed by Read, and the next plan shows any real drift.
	plan.Remark = camUserWoOrState(plan.Remark, state.Remark)
	plan.PhoneNum = camUserWoOrState(plan.PhoneNum, state.PhoneNum)
	plan.CountryCode = camUserWoOrState(plan.CountryCode, state.CountryCode)
	plan.Email = camUserWoOrState(plan.Email, state.Email)
	plan.ConsoleLogin = camUserWoOrStateBool(plan.ConsoleLogin, state.ConsoleLogin)
	plan.NeedResetPassword = camUserWoOrStateBool(plan.NeedResetPassword, state.NeedResetPassword)
	plan.UseApi = camUserWoOrStateBool(plan.UseApi, state.UseApi)
	plan.ForceDelete = camUserWoOrStateBool(plan.ForceDelete, state.ForceDelete)
	if plan.Tags.IsUnknown() {
		plan.Tags = state.Tags
	}

	plan.PasswordWo = types.StringNull()
	// Record the rotation baseline so the next plan converges. Without this the
	// counter would stay null after every update and each subsequent plan would
	// keep re-deriving the same "rotation" decision.
	plan.PasswordWoVersion = camUserWoSettleInt64(plan.PasswordWoVersion)
	// Once `password_wo` takes over, `password` must not keep a plaintext value.
	// The earlier behaviour copied `state.Password` here, which assumed the state
	// value was already null (a resource managed through the write-only channel
	// from the start). Switching from `password` to `password_wo` breaks that
	// assumption: the old plaintext stays in state, readable through `state show`
	// and `output`, which is exactly what the practitioner moved away from.
	// Clearing it also keeps the `removingWoVersion` comparison against
	// `state.Password` meaningful instead of matching a stale secret.
	if woRotation || (!configWo.IsNull() && !configWo.IsUnknown()) {
		plan.Password = types.StringNull()
	}
	// The two conditions above miss every path where neither a rotation nor a
	// write-only value is configured - notably leaving the write-only channel by
	// removing `password_wo_version`. There `password` is an omitted
	// Optional+Computed attribute, so it is UNKNOWN in the plan and writing it
	// back verbatim makes Terraform fail the whole apply with "Provider returned
	// invalid result object after apply". Settle it to the previous value for
	// every remaining path. This must stay a fallback after the branch above, not
	// an extra `|| removingWoVersion` condition: that would clobber a plaintext
	// `password` configured in the same apply.
	plan.Password = camUserWoOrState(plan.Password, state.Password)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles `terraform destroy`.
func (r *CamUserWoResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CamUserWoResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userId := state.Id.ValueString()

	deleteUserRequest := cam.NewDeleteUserRequest()
	deleteUserRequest.Name = camUserWoStringPtr(userId)
	if !state.ForceDelete.IsNull() && !state.ForceDelete.IsUnknown() {
		deleteUserRequest.Force = camUserWoBoolToUint64Ptr(state.ForceDelete.ValueBool())
	}

	service := NewCamService(r.Client())
	if err := service.DeleteCamUserSubUser(ctx, deleteUserRequest); err != nil {
		resp.Diagnostics.Append(fwHelper.WrapSDKError(fmt.Sprintf("DeleteUser failed for %q", userId), err))
		return
	}

	// Wait until the sub-user is confirmed gone. The polling goes through the
	// service layer, so "confirmed absent" arrives as the shared
	// fwHelper.ErrNotFound sentinel rather than an empty response.
	_, err := fwHelper.RetryFramework(ctx, camUserWoRetryTimeout, func(error) bool { return true },
		func() (struct{}, error) {
			getUserRequest := cam.NewGetUserRequest()
			getUserRequest.Name = camUserWoStringPtr(userId)

			_, e := service.DescribeCamUserSubUser(ctx, getUserRequest)
			if e != nil {
				if errors.Is(e, fwHelper.ErrNotFound) {
					return struct{}{}, nil
				}
				return struct{}{}, e
			}
			return struct{}{}, fmt.Errorf("CAM user %q still exists after DeleteUser", userId)
		})
	if err != nil {
		resp.Diagnostics.AddError("Failed to confirm CAM user deletion", err.Error())
	}
}

// waitUserReady polls GetUser until the sub-user becomes readable and returns
// its Uin (needed as the tag resource identifier) and Uid.
//
// The AddUser response already carries both values, so they are used as the
// primary source: GetUser reports Uid, but relying on it alone leaves Uid at its
// zero value whenever the read is incomplete or the response omits the field.
func (r *CamUserWoResource) waitUserReady(ctx context.Context, userId string, createdUin, createdUid *uint64) (uint64, uint64, error) {
	service := NewCamService(r.Client())

	out, err := fwHelper.RetryFramework(ctx, camUserWoRetryTimeout, func(err error) bool {
		return err != nil
	}, func() (*cam.GetUserResponseParams, error) {
		getUserRequest := cam.NewGetUserRequest()
		getUserRequest.Name = camUserWoStringPtr(userId)

		user, e := service.DescribeCamUserSubUser(ctx, getUserRequest)
		if e != nil {
			if errors.Is(e, fwHelper.ErrNotFound) {
				return nil, fmt.Errorf("CAM user %q is not readable yet", userId)
			}
			return nil, e
		}
		if user.Uin == nil {
			return nil, fmt.Errorf("CAM user %q has no uin yet", userId)
		}
		return user, nil
	})
	if err != nil {
		return 0, 0, err
	}

	uin := *out.Uin
	uid := uint64(0)
	switch {
	case out.Uid != nil:
		uid = *out.Uid
	case createdUid != nil:
		uid = *createdUid
	}
	if createdUin != nil {
		uin = *createdUin
	}

	return uin, uid, nil
}

// encryptSecretKey fills encrypted_secret_key / key_fingerprint when pgp_key is
// configured, so the plaintext secret_key never has to leave the provider.
func (r *CamUserWoResource) encryptSecretKey(_ context.Context, plan *CamUserWoResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	if plan.PgpKey.IsNull() || plan.PgpKey.IsUnknown() || plan.PgpKey.ValueString() == "" {
		return diags
	}

	secretKey := plan.SecretKey.ValueString()
	if secretKey == "" {
		diags.AddAttributeError(
			path.Root("pgp_key"),
			"Nothing to encrypt",
			"`pgp_key` was set but AddUser returned no secret_key, so `encrypted_secret_key` cannot be produced. "+
				"Make sure `use_api` is true.",
		)
		return diags
	}

	encryptionKey, err := retrieveGPGKey(plan.PgpKey.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("pgp_key"), "Failed to resolve PGP key", err.Error())
		return diags
	}

	fingerprint, encrypted, err := encryptValue(encryptionKey, secretKey, "secret_key")
	if err != nil {
		diags.AddAttributeError(path.Root("pgp_key"), "Failed to encrypt secret_key", err.Error())
		return diags
	}

	plan.KeyFingerprint = types.StringValue(fingerprint)
	plan.EncryptedSecretKey = types.StringValue(encrypted)
	return diags
}

// applyTags creates the tag set on a freshly created sub-user.
func (r *CamUserWoResource) applyTags(ctx context.Context, userId string, uin uint64, tags types.Map) diag.Diagnostics {
	var diags diag.Diagnostics

	replaceTags, _ := svctag.DiffTags(map[string]interface{}{}, camUserWoMapToInterfaceMap(tags))
	if len(replaceTags) == 0 {
		return diags
	}

	tagService := svctag.NewTagService(r.Client())
	resourceName := tccommon.BuildTagResourceName("cam", "uin", r.Client().Region, strconv.FormatUint(uin, 10))
	if err := tagService.ModifyTags(ctx, resourceName, replaceTags, nil); err != nil {
		diags.AddError("Failed to set CAM user tags",
			fmt.Sprintf("ModifyTags failed for CAM user %q (uin %d): %v", userId, uin, err))
	}
	return diags
}

// readTags reads the current tag set of a sub-user and renders it as a Map.
func (r *CamUserWoResource) readTags(ctx context.Context, userId string, uin uint64) (types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics

	tagService := svctag.NewTagService(r.Client())
	resourceName := tccommon.BuildTagResourceName("cam", "uin", r.Client().Region, strconv.FormatUint(uin, 10))
	raw, err := tagService.DescribeResourceTags(ctx, "cam", "uin", r.Client().Region, strconv.FormatUint(uin, 10))
	if err != nil {
		diags.AddError("Failed to read CAM user tags",
			fmt.Sprintf("DescribeResourceTags failed for %q (%s): %v", userId, resourceName, err))
		return types.MapNull(types.StringType), diags
	}

	values := make(map[string]attr.Value, len(raw))
	for k, v := range raw {
		values[k] = types.StringValue(v)
	}
	out, d := types.MapValue(types.StringType, values)
	diags.Append(d...)
	return out, diags
}

// camUserWoPasswordSource identifies WHICH channel supplied the password for the
// current operation. The distinction is required, not cosmetic: the two
// channels have opposite state contracts.
type camUserWoPasswordSource int

const (
	// camUserWoPasswordFromCloud: neither channel is configured, so CAM
	// generates a random password and returns it in the AddUser response. That
	// generated value may be recorded in the `password` argument, which is the
	// behaviour inherited from tencentcloud_cam_user.
	camUserWoPasswordFromCloud camUserWoPasswordSource = iota
	// camUserWoPasswordFromPlainAttribute: the practitioner set `password`
	// itself. The planned value is known and the framework requires the final
	// state to equal it, so it must be written back verbatim.
	camUserWoPasswordFromPlainAttribute
	// camUserWoPasswordFromWriteOnly: the practitioner set `password_wo`. The
	// value must never reach state - not even through the `password` argument.
	camUserWoPasswordFromWriteOnly
)

// resolveCamUserWoPasswordWrite decides which channel supplies the password for
// this operation. The write-only attribute always wins when present; it can only
// be read from Config because plan and state null it out.
func resolveCamUserWoPasswordWrite(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan) (string, camUserWoPasswordSource, diag.Diagnostics) {
	var diags diag.Diagnostics

	var configWo types.String
	diags.Append(config.GetAttribute(ctx, path.Root("password_wo"), &configWo)...)
	if diags.HasError() {
		return "", camUserWoPasswordFromCloud, diags
	}
	if !configWo.IsNull() && !configWo.IsUnknown() {
		return configWo.ValueString(), camUserWoPasswordFromWriteOnly, diags
	}

	var planPassword types.String
	diags.Append(plan.GetAttribute(ctx, path.Root("password"), &planPassword)...)
	if diags.HasError() {
		return "", camUserWoPasswordFromCloud, diags
	}
	if !planPassword.IsNull() && !planPassword.IsUnknown() {
		return planPassword.ValueString(), camUserWoPasswordFromPlainAttribute, diags
	}

	return "", camUserWoPasswordFromCloud, diags
}

func camUserWoStringPtr(s string) *string { return &s }

func camUserWoBoolToUint64Ptr(b bool) *uint64 {
	v := uint64(0)
	if b {
		v = uint64(1)
	}
	return &v
}

// camUserWoStringOrEmptyValue renders a cloud string as its value, using "" for
// an omitted field. remark / phone_num / country_code / email are documented
// with an empty-string default, so an omitted value is rendered as "" rather
// than null to avoid a spurious diff against the default.
func camUserWoStringOrEmptyValue(p *string) types.String {
	if p == nil {
		return types.StringValue("")
	}
	return types.StringValue(*p)
}

// camUserWoOrState resolves an unknown planned string to the previous state
// value. It is the fallback for Optional+Computed attributes without
// UseStateForUnknown: an omitted configuration value is unknown in the plan, and
// an unknown must never reach state.
func camUserWoOrState(planned, previous types.String) types.String {
	if planned.IsUnknown() {
		return previous
	}
	return planned
}

// camUserWoOrStateBool is the Bool counterpart of camUserWoOrState.
func camUserWoOrStateBool(planned, previous types.Bool) types.Bool {
	if planned.IsUnknown() {
		return previous
	}
	return planned
}

// camUserWoSettleString replaces an unknown string with an empty value: a
// Computed attribute must never leave an unknown in the final state.
func camUserWoSettleString(v types.String) types.String {
	if v.IsUnknown() {
		return types.StringValue("")
	}
	return v
}

// camUserWoSettleInt64 replaces an unknown Int64 with null: a value that the
// plan never resolved must not be persisted as unknown.
func camUserWoSettleInt64(v types.Int64) types.Int64 {
	if v.IsUnknown() {
		return types.Int64Null()
	}
	return v
}

// camUserWoSettleBool resolves an unknown / null bool to its documented default.
func camUserWoSettleBool(v types.Bool, def bool) types.Bool {
	if v.IsUnknown() || v.IsNull() {
		return types.BoolValue(def)
	}
	return v
}

func camUserWoMapToInterfaceMap(v types.Map) map[string]interface{} {
	out := make(map[string]interface{})
	if v.IsNull() || v.IsUnknown() {
		return out
	}
	for k, elem := range v.Elements() {
		if s, ok := elem.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			out[k] = s.ValueString()
		}
	}
	return out
}

// camUserWoPasswordValidator reuses tccommon.ValidateAsConfigPassword so
// `password_wo` accepts exactly the password shape that CAM enforces.
type camUserWoPasswordValidator struct{}

func (v camUserWoPasswordValidator) Description(_ context.Context) string {
	return "The password must be 8-16 characters long and contain at least two of: numbers, letters, special characters."
}

func (v camUserWoPasswordValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v camUserWoPasswordValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	_, errs := tccommon.ValidateAsConfigPassword(req.ConfigValue.ValueString(), req.Path.String())
	for _, err := range errs {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid password", err.Error())
	}
}

// camUserWoPasswordWoRotationRequested reports whether the practitioner asked for
// a password rotation by changing password_wo_version.
//
// A null previous value counts as a rotation on purpose: it is what an imported
// resource (or a state that predates the counter) looks like, and treating it as
// "just a baseline" would let a bumped counter reach state without the password
// ever being sent - the apply succeeds, the next plan shows no changes, and the
// rotation is lost for good. Pushing in that case means the password is applied
// in a single apply; if the value happens to equal the current cloud password,
// CAM rejects it with InvalidParameter.PasswordViolatedRules, which is visible
// and actionable rather than silent.
//
// An unknown planned value is unresolved, so nothing can be decided yet.
func camUserWoPasswordWoRotationRequested(plan, state types.Int64) bool {
	if plan.IsUnknown() || state.IsUnknown() {
		return false
	}
	if plan.IsNull() && state.IsNull() {
		return false
	}
	return !plan.Equal(state)
}
