package cam

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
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
	_ resource.ResourceWithConfigure        = &CamUserV2Resource{}
	_ resource.ResourceWithImportState      = &CamUserV2Resource{}
	_ resource.ResourceWithConfigValidators = &CamUserV2Resource{}
)

// NewCamUserV2Resource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
//
// tencentcloud_cam_user_v2 is the terraform-plugin-framework counterpart of
// the SDKv2 resource tencentcloud_cam_user. The two are independent resources
// (separate type names, separate state); the v2 implementation exists because
// the write-only attribute `password_wo` is only available through a
// framework-based resource. Moving an existing cam_user instance over is a
// state-only rename:
//
//	terraform state mv tencentcloud_cam_user.old tencentcloud_cam_user_v2.new
func NewCamUserV2Resource() resource.Resource {
	return &CamUserV2Resource{}
}

// camUserV2RetryTimeout bounds the eventual-consistency window that follows
// AddUser: the sub-user is readable a moment after creation, so the initial
// read is retried until it shows up.
const camUserV2RetryTimeout = 60 * time.Second

// CamUserV2Resource implements resource.Resource for tencentcloud_cam_user_v2.
type CamUserV2Resource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// CamUserV2ResourceModel maps every schema attribute; each one appears here
// exactly once, in schema order.
//
// PasswordWo is the write-only counterpart of Password. Terraform never
// persists a write-only attribute in plan or state, so this field only carries
// data during a single Create/Update operation (read from req.Config) and is
// always types.StringNull() in plan/state.
type CamUserV2ResourceModel struct {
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

func (r *CamUserV2Resource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cam_user_v2"
}

func (r *CamUserV2Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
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
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"force_delete": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicate whether to force delete the CAM user. If set false, the API secret key will be checked and deletion fails when one exists; otherwise the user is deleted directly. Default is false.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"use_api": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Indicate whether to generate the API secret key or not.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
					boolplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"console_login": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicate whether the CAM user can log in to the web console or not.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			// HARD RULE: `password` and `password_wo` stay nullable without any
			// Default / UseStateForUnknown plan modifier. `password` is
			// Optional+Computed because CAM generates a random password when it
			// is omitted; attaching a plan modifier would make the framework
			// require the unknown plan value, which fails with
			// "Provider produced inconsistent result after apply" because the
			// configured value is not copied into the computed plan value.
			"password": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Description: "The password of the CAM user. Only required when `console_login` is true. If neither `password` nor `password_wo` is set, a random password is generated by the cloud and stored in this argument. Conflicts with `password_wo`. Superseded by `password_wo` and ignored once `password_wo` is set.",
			},
			"password_wo": schema.StringAttribute{
				Optional:    true,
				WriteOnly:   true,
				Sensitive:   true,
				Description: "Write-only password of the CAM user. The value is sent to the API but never persisted in Terraform plan or state, so it is safe to feed from an external secret manager. Conflicts with `password`. Requires Terraform CLI 1.11+.",
				Validators: []validator.String{
					camUserV2PasswordValidator{},
				},
			},
			// password_wo itself carries no diff (write-only values never enter
			// plan), so an integer counter is required to express "rotate the
			// password". Bump this value to trigger an Update.
			"password_wo_version": schema.Int64Attribute{
				Optional:    true,
				Description: "Rotation trigger for `password_wo`. Because a write-only value never produces a diff, bumping this integer is the supported way to push a new `password_wo` value to CAM. Setting `password_wo` for the very first time does not require it.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"need_reset_password": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Indicate whether the CAM user needs to reset the password at the first login.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"phone_num": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Phone number of the CAM user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"country_code": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Country code of the phone number, for example: '86'.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Email of the CAM user.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// ConfigValidators rejects a configuration where both the plaintext and the
// write-only password channel are populated: they are two spellings of the same
// CAM field, and silently preferring one of them would be surprising.
func (r *CamUserV2Resource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{camUserV2PasswordConflictValidator{}}
}

// Create handles `terraform apply` for a new CAM sub-user.
func (r *CamUserV2Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CamUserV2ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	password, hasPassword, diags := resolveCamUserV2PasswordWrite(ctx, req.Config, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := cam.NewAddUserRequest()
	request.Name = camUserV2StringPtr(plan.Name.ValueString())

	if !plan.Remark.IsUnknown() && !plan.Remark.IsNull() {
		request.Remark = camUserV2StringPtr(plan.Remark.ValueString())
	}
	if !plan.UseApi.IsUnknown() && !plan.UseApi.IsNull() {
		request.UseApi = camUserV2BoolToUint64Ptr(plan.UseApi.ValueBool())
	}
	if !plan.ConsoleLogin.IsUnknown() && !plan.ConsoleLogin.IsNull() {
		request.ConsoleLogin = camUserV2BoolToUint64Ptr(plan.ConsoleLogin.ValueBool())
	}
	if !plan.NeedResetPassword.IsUnknown() && !plan.NeedResetPassword.IsNull() {
		request.NeedResetPassword = camUserV2BoolToUint64Ptr(plan.NeedResetPassword.ValueBool())
	}
	if !plan.PhoneNum.IsUnknown() && !plan.PhoneNum.IsNull() {
		request.PhoneNum = camUserV2StringPtr(plan.PhoneNum.ValueString())
	}
	if !plan.CountryCode.IsUnknown() && !plan.CountryCode.IsNull() {
		request.CountryCode = camUserV2StringPtr(plan.CountryCode.ValueString())
	}
	if !plan.Email.IsUnknown() && !plan.Email.IsNull() {
		request.Email = camUserV2StringPtr(plan.Email.ValueString())
	}
	if hasPassword {
		request.Password = camUserV2StringPtr(password)
	}

	client := r.Client()
	response, err := fwHelper.RetryFramework(ctx, camUserV2RetryTimeout, camUserV2IsRetryable,
		func() (*cam.AddUserResponse, error) {
			return client.UseCamClient().AddUser(request)
		})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create CAM user",
			fwHelper.WrapSDKError(fmt.Sprintf("AddUser failed for %q", plan.Name.ValueString()), err).Detail())
		return
	}
	if response == nil || response.Response == nil || response.Response.Name == nil {
		resp.Diagnostics.AddError("Failed to create CAM user",
			"AddUser returned an empty response: the CAM user name is missing.")
		return
	}

	userId := *response.Response.Name
	plan.Id = types.StringValue(userId)

	// secret_id / secret_key / password are only ever returned here; capture
	// them before the first read, because GetUser never returns them again.
	plan.SecretId = camUserV2StringOrNull(response.Response.SecretId)
	plan.SecretKey = camUserV2StringOrNull(response.Response.SecretKey)
	if !hasPassword {
		plan.Password = camUserV2StringOrNull(response.Response.Password)
	} else {
		// A password was supplied: the documented contract is that the
		// supplied value is what the cloud holds, and the framework requires
		// the final state to match the planned (configured) value.
		plan.Password = types.StringValue(password)
	}
	// write-only values must never be persisted in state.
	plan.PasswordWo = types.StringNull()

	resp.Diagnostics.Append(r.encryptSecretKey(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	uin, err := r.waitUserReady(ctx, userId)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read CAM user after creation",
			fmt.Sprintf("The CAM user %q was created but could not be read back within %s: %v", userId, camUserV2RetryTimeout, err))
		return
	}
	plan.Uin = types.Int64Value(int64(uin))

	if diags := r.applyTags(ctx, userId, uin, plan.Tags); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	// Settle every remaining Computed value: leaving an unknown in the final
	// state makes Terraform reject the apply with "Provider produced
	// inconsistent result after apply".
	plan.Password = camUserV2SettleString(plan.Password)
	if plan.ForceDelete.IsUnknown() || plan.ForceDelete.IsNull() {
		plan.ForceDelete = types.BoolValue(false)
	}
	if plan.UseApi.IsUnknown() || plan.UseApi.IsNull() {
		plan.UseApi = types.BoolValue(true)
	}
	if plan.NeedResetPassword.IsUnknown() || plan.NeedResetPassword.IsNull() {
		plan.NeedResetPassword = types.BoolValue(true)
	}
	plan.Remark = camUserV2SettleString(plan.Remark)
	plan.PhoneNum = camUserV2SettleString(plan.PhoneNum)
	plan.CountryCode = camUserV2SettleString(plan.CountryCode)
	plan.Email = camUserV2SettleString(plan.Email)
	plan.SecretId = camUserV2SettleString(plan.SecretId)
	plan.SecretKey = camUserV2SettleString(plan.SecretKey)
	plan.PgpKey = camUserV2SettleString(plan.PgpKey)
	plan.EncryptedSecretKey = camUserV2SettleString(plan.EncryptedSecretKey)
	plan.KeyFingerprint = camUserV2SettleString(plan.KeyFingerprint)
	if plan.Uid.IsUnknown() || plan.Uid.IsNull() {
		plan.Uid = types.Int64Value(0)
	}
	if plan.PasswordWoVersion.IsUnknown() {
		plan.PasswordWoVersion = types.Int64Null()
	}
	if plan.Tags.IsUnknown() || plan.Tags.IsNull() {
		plan.Tags = types.MapValueMust(types.StringType, map[string]attr.Value{})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CamUserV2Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CamUserV2ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userId := state.Id.ValueString()
	instance, err := r.describeUser(ctx, userId)
	if err != nil {
		if camUserV2IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read CAM user",
			fmt.Sprintf("GetUser failed for %q: %v", userId, err))
		return
	}
	if instance == nil || instance.Response == nil || instance.Response.Uid == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.Id = types.StringValue(userId)
	state.Name = types.StringValue(userId)
	state.Uin = camUserV2Uint64ToInt64OrNull(instance.Response.Uin)
	state.Uid = types.Int64Value(int64(*instance.Response.Uid))
	state.Remark = camUserV2StringOrNullDefault(instance.Response.Remark)
	state.PhoneNum = camUserV2StringOrNullDefault(instance.Response.PhoneNum)
	state.CountryCode = camUserV2StringOrNullDefault(instance.Response.CountryCode)
	state.Email = camUserV2StringOrNullDefault(instance.Response.Email)
	if instance.Response.ConsoleLogin != nil {
		state.ConsoleLogin = types.BoolValue(*instance.Response.ConsoleLogin != 0)
	}

	// secret_id / secret_key / password / encrypted_secret_key / key_fingerprint
	// are create-time only outputs: the read API never returns them, so they are
	// intentionally left untouched here (UseStateForUnknown keeps them stable).
	// password_wo is write-only and must stay null in state.
	state.PasswordWo = types.StringNull()

	// Settle the Optional+Computed booleans that the read API does not report, so
	// an import (or a state refreshed after a partial apply) never keeps an
	// unknown / null value in state.
	state.ForceDelete = camUserV2SettleBool(state.ForceDelete, false)
	state.UseApi = camUserV2SettleBool(state.UseApi, true)
	state.NeedResetPassword = camUserV2SettleBool(state.NeedResetPassword, true)
	state.ConsoleLogin = camUserV2SettleBool(state.ConsoleLogin, false)
	state.Password = camUserV2SettleString(state.Password)
	state.SecretId = camUserV2SettleString(state.SecretId)
	state.SecretKey = camUserV2SettleString(state.SecretKey)
	state.PgpKey = camUserV2SettleString(state.PgpKey)
	state.EncryptedSecretKey = camUserV2SettleString(state.EncryptedSecretKey)
	state.KeyFingerprint = camUserV2SettleString(state.KeyFingerprint)

	if instance.Response.Uin != nil {
		tags, diags := r.readTags(ctx, userId, *instance.Response.Uin)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.Tags = tags
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CamUserV2Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CamUserV2ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CamUserV2ResourceModel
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
	woRotation := !camUserV2PasswordWoVersionMatches(plan.PasswordWoVersion, state.PasswordWoVersion)

	request := cam.NewUpdateUserRequest()
	request.Name = camUserV2StringPtr(userId)
	hasChange := false

	if !plan.Remark.Equal(state.Remark) && !plan.Remark.IsUnknown() {
		request.Remark = camUserV2StringPtr(plan.Remark.ValueString())
		hasChange = true
	}
	if !plan.ConsoleLogin.Equal(state.ConsoleLogin) && !plan.ConsoleLogin.IsUnknown() {
		request.ConsoleLogin = camUserV2BoolToUint64Ptr(plan.ConsoleLogin.ValueBool())
		hasChange = true
	}
	if !plan.NeedResetPassword.Equal(state.NeedResetPassword) && !plan.NeedResetPassword.IsUnknown() {
		request.NeedResetPassword = camUserV2BoolToUint64Ptr(plan.NeedResetPassword.ValueBool())
		hasChange = true
	}
	if !plan.PhoneNum.Equal(state.PhoneNum) && !plan.PhoneNum.IsUnknown() {
		request.PhoneNum = camUserV2StringPtr(plan.PhoneNum.ValueString())
		hasChange = true
	}
	if !plan.CountryCode.Equal(state.CountryCode) && !plan.CountryCode.IsUnknown() {
		request.CountryCode = camUserV2StringPtr(plan.CountryCode.ValueString())
		hasChange = true
	}
	if !plan.Email.Equal(state.Email) && !plan.Email.IsUnknown() {
		request.Email = camUserV2StringPtr(plan.Email.ValueString())
		hasChange = true
	}

	switch {
	case woRotation:
		if configWo.IsNull() || configWo.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("password_wo_version"),
				"password_wo is required when password_wo_version changes",
				"`password_wo_version` was bumped but no `password_wo` value is present in the configuration, "+
					"so there is nothing to send to CAM.",
			)
			return
		}
		request.Password = camUserV2StringPtr(configWo.ValueString())
		hasChange = true
	case !plan.Password.Equal(state.Password) && !plan.Password.IsUnknown() && !plan.Password.IsNull():
		request.Password = camUserV2StringPtr(plan.Password.ValueString())
		hasChange = true
	}

	client := r.Client()
	if hasChange {
		_, err := fwHelper.RetryFramework(ctx, tccommon.WriteRetryTimeout, camUserV2IsRetryable,
			func() (*cam.UpdateUserResponse, error) {
				return client.UseCamClient().UpdateUser(request)
			})
		if err != nil {
			resp.Diagnostics.AddError("Failed to update CAM user",
				fwHelper.WrapSDKError(fmt.Sprintf("UpdateUser failed for %q", userId), err).Detail())
			return
		}
	}

	if !plan.Tags.Equal(state.Tags) {
		uin, err := r.waitUserReady(ctx, userId)
		if err != nil {
			resp.Diagnostics.AddError("Failed to read CAM user before updating tags", err.Error())
			return
		}
		replaceTags, deleteTags := svctag.DiffTags(
			camUserV2MapToInterfaceMap(state.Tags),
			camUserV2MapToInterfaceMap(plan.Tags),
		)
		tagService := svctag.NewTagService(client)
		resourceName := tccommon.BuildTagResourceName("cam", "uin", client.Region, camUserV2Uint64ToStr(uin))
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
	plan.PasswordWo = types.StringNull()
	// `password` is Optional+Computed: when the password is managed through
	// password_wo the plaintext argument keeps whatever state holds, so the
	// secret never has to be duplicated into a persisted argument.
	if woRotation || (!configWo.IsNull() && !configWo.IsUnknown()) {
		plan.Password = state.Password
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles `terraform destroy`.
func (r *CamUserV2Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CamUserV2ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userId := state.Id.ValueString()
	request := cam.NewDeleteUserRequest()
	request.Name = camUserV2StringPtr(userId)
	if !state.ForceDelete.IsNull() && !state.ForceDelete.IsUnknown() {
		request.Force = camUserV2BoolToUint64Ptr(state.ForceDelete.ValueBool())
	}

	client := r.Client()
	_, err := fwHelper.RetryFramework(ctx, tccommon.WriteRetryTimeout, camUserV2IsRetryable,
		func() (*cam.DeleteUserResponse, error) {
			return client.UseCamClient().DeleteUser(request)
		})
	if err != nil {
		if camUserV2IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete CAM user",
			fwHelper.WrapSDKError(fmt.Sprintf("DeleteUser failed for %q", userId), err).Detail())
		return
	}

	if _, err := fwHelper.RetryFramework(ctx, camUserV2RetryTimeout, func(error) bool { return true },
		func() (*cam.GetUserResponse, error) {
			out, e := r.describeUser(ctx, userId)
			if e != nil {
				if camUserV2IsNotFound(e) {
					return nil, nil
				}
				return nil, e
			}
			if out == nil || out.Response == nil || out.Response.Uid == nil {
				return nil, nil
			}
			return nil, fmt.Errorf("CAM user %q still exists after DeleteUser", userId)
		}); err != nil {
		resp.Diagnostics.AddError("Failed to confirm CAM user deletion", err.Error())
	}
}

// waitUserReady polls GetUser until the sub-user becomes readable and returns
// its Uin, which the tag APIs need as the resource identifier.
func (r *CamUserV2Resource) waitUserReady(ctx context.Context, userId string) (uint64, error) {
	out, err := fwHelper.RetryFramework(ctx, camUserV2RetryTimeout, func(err error) bool {
		return err != nil
	}, func() (*cam.GetUserResponse, error) {
		instance, e := r.describeUser(ctx, userId)
		if e != nil {
			if camUserV2IsNotFound(e) {
				return nil, fmt.Errorf("CAM user %q is not readable yet", userId)
			}
			return nil, e
		}
		if instance == nil || instance.Response == nil || instance.Response.Uin == nil {
			return nil, fmt.Errorf("CAM user %q is not readable yet", userId)
		}
		return instance, nil
	})
	if err != nil {
		return 0, err
	}
	return *out.Response.Uin, nil
}

// describeUser calls GetUser and distinguishes "confirmed absent" from
// transport failures with nil + nil.
func (r *CamUserV2Resource) describeUser(ctx context.Context, userId string) (*cam.GetUserResponse, error) {
	service := NewCamService(r.Client())
	instance, err := service.DescribeUserById(ctx, userId)
	if err != nil {
		return nil, err
	}
	return instance, nil
}

// encryptSecretKey fills encrypted_secret_key / key_fingerprint when pgp_key is
// configured, so the plaintext secret_key never has to leave the provider.
func (r *CamUserV2Resource) encryptSecretKey(_ context.Context, plan *CamUserV2ResourceModel) diag.Diagnostics {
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
func (r *CamUserV2Resource) applyTags(ctx context.Context, userId string, uin uint64, tags types.Map) diag.Diagnostics {
	var diags diag.Diagnostics

	replaceTags, _ := svctag.DiffTags(map[string]interface{}{}, camUserV2MapToInterfaceMap(tags))
	if len(replaceTags) == 0 {
		return diags
	}

	client := r.Client()
	tagService := svctag.NewTagService(client)
	resourceName := tccommon.BuildTagResourceName("cam", "uin", client.Region, camUserV2Uint64ToStr(uin))
	if err := tagService.ModifyTags(ctx, resourceName, replaceTags, nil); err != nil {
		diags.AddError("Failed to set CAM user tags",
			fmt.Sprintf("ModifyTags failed for CAM user %q (uin %d): %v", userId, uin, err))
	}
	return diags
}

// readTags reads the current tag set of a sub-user and renders it as a Map.
func (r *CamUserV2Resource) readTags(ctx context.Context, userId string, uin uint64) (types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics

	client := r.Client()
	tagService := svctag.NewTagService(client)
	resourceName := tccommon.BuildTagResourceName("cam", "uin", client.Region, camUserV2Uint64ToStr(uin))
	raw, err := tagService.DescribeResourceTags(ctx, "cam", "uin", client.Region, camUserV2Uint64ToStr(uin))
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

// resolveCamUserV2PasswordWrite decides which password channel supplies the
// value for this operation. The write-only attribute always wins when present;
// it can only be read from Config because plan and state null it out.
func resolveCamUserV2PasswordWrite(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan) (string, bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	var configWo types.String
	diags.Append(config.GetAttribute(ctx, path.Root("password_wo"), &configWo)...)
	if diags.HasError() {
		return "", false, diags
	}
	if !configWo.IsNull() && !configWo.IsUnknown() {
		return configWo.ValueString(), true, diags
	}

	var planPassword types.String
	diags.Append(plan.GetAttribute(ctx, path.Root("password"), &planPassword)...)
	if diags.HasError() {
		return "", false, diags
	}
	if !planPassword.IsNull() && !planPassword.IsUnknown() {
		return planPassword.ValueString(), true, diags
	}

	return "", false, diags
}

func camUserV2StringPtr(s string) *string { return &s }

func camUserV2BoolToUint64Ptr(b bool) *uint64 {
	v := uint64(0)
	if b {
		v = uint64(1)
	}
	return &v
}

func camUserV2StringOrNull(s *string) types.String {
	if s == nil {
		return types.StringNull()
	}
	return types.StringValue(*s)
}

// camUserV2StringOrNullDefault renders an empty cloud string as "" rather than
// null, matching the SDKv2 resource which declared these arguments with an
// empty-string default. This keeps `terraform state mv` from the SDKv2 resource
// diff-free.
func camUserV2StringOrNullDefault(s *string) types.String {
	if s == nil {
		return types.StringValue("")
	}
	return types.StringValue(*s)
}

func camUserV2Uint64ToInt64OrNull(v *uint64) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*v))
}

func camUserV2Uint64ToStr(v uint64) string {
	return fmt.Sprintf("%d", v)
}

// camUserV2SettleString replaces an unknown string with an empty value: a
// Computed attribute must never leave an unknown in the final state.
func camUserV2SettleString(v types.String) types.String {
	if v.IsUnknown() {
		return types.StringValue("")
	}
	return v
}

// camUserV2SettleBool resolves an unknown / null bool to its documented default.
func camUserV2SettleBool(v types.Bool, def bool) types.Bool {
	if v.IsUnknown() || v.IsNull() {
		return types.BoolValue(def)
	}
	return v
}

func camUserV2MapToInterfaceMap(v types.Map) map[string]interface{} {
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

// camUserV2IsRetryable treats TencentCloud throttling and transient server
// errors as retryable.
func camUserV2IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	return fwHelper.IsSDKErrorCode(err,
		"InternalError",
		"RequestLimitExceeded",
		"FailedOperation",
		"ResourceInUse",
	) || errors.Is(err, context.DeadlineExceeded)
}

// camUserV2IsNotFound reports whether CAM confirmed the sub-user does not exist.
func camUserV2IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if fwHelper.IsSDKErrorCode(err, "ResourceNotFound", "ResourceNotFound.UserNotExist", "InvalidParameter.UserNotExist") {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "UserNotExist") || strings.Contains(msg, "ResourceNotFound")
}
