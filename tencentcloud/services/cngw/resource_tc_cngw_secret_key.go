package cngw

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + secret key id).
var (
	_ resource.ResourceWithConfigure   = &CngwSecretKeyResource{}
	_ resource.ResourceWithImportState = &CngwSecretKeyResource{}
)

// NewCngwSecretKeyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwSecretKeyResource() resource.Resource {
	return &CngwSecretKeyResource{}
}

// CngwSecretKeyResource implements resource.Resource for
// tencentcloud_cngw_secret_key.
type CngwSecretKeyResource struct {
	fw.ResourceWithConfigure
}

// CngwSecretKeyJWTCredentialConfigModel maps the JWTCredentialConfig object.
type CngwSecretKeyJWTCredentialConfigModel struct {
	Algorithm    types.String `tfsdk:"algorithm"`
	Key          types.String `tfsdk:"key"`
	RsaPublicKey types.String `tfsdk:"rsa_public_key"`
	Secret       types.String `tfsdk:"secret"`
}

// CngwSecretKeyOAuthCredentialConfigModel maps the OAuthCredentialConfig object.
type CngwSecretKeyOAuthCredentialConfigModel struct {
	ClientId     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	RedirectUris types.String `tfsdk:"redirect_uris"`
}

// CngwSecretKeyOIDCCredentialConfigModel maps the OIDCCredentialConfig object.
type CngwSecretKeyOIDCCredentialConfigModel struct {
	ClientId           types.String `tfsdk:"client_id"`
	ClientSecret       types.String `tfsdk:"client_secret"`
	IssuerUrl          types.String `tfsdk:"issuer_url"`
	ConsumerClaimValue types.String `tfsdk:"consumer_claim_value"`
}

// CngwSecretKeyAKSKCredentialConfigModel maps the AKSKCredentialConfig object.
type CngwSecretKeyAKSKCredentialConfigModel struct {
	AccessKeyId     types.String `tfsdk:"access_key_id"`
	SecretAccessKey types.String `tfsdk:"secret_access_key"`
}

// CngwSecretKeyCAMCredentialConfigModel maps the CAMCredentialConfig object.
type CngwSecretKeyCAMCredentialConfigModel struct {
	SecretId  types.String `tfsdk:"secret_id"`
	SecretKey types.String `tfsdk:"secret_key"`
}

// CngwSecretKeyBearerTokenCredentialConfigModel maps the
// BearerTokenCredentialConfig object.
type CngwSecretKeyBearerTokenCredentialConfigModel struct {
	Token types.String `tfsdk:"token"`
}

// CngwSecretKeyCustomHeaderCredentialConfigModel maps the
// CustomHeaderCredentialConfig object.
type CngwSecretKeyCustomHeaderCredentialConfigModel struct {
	HeaderName  types.String `tfsdk:"header_name"`
	HeaderValue types.String `tfsdk:"header_value"`
}

// CngwSecretKeyQueryParamCredentialConfigModel maps the
// QueryParamCredentialConfig object.
type CngwSecretKeyQueryParamCredentialConfigModel struct {
	ParamName  types.String `tfsdk:"param_name"`
	ParamValue types.String `tfsdk:"param_value"`
}

// CngwSecretKeyBasicCredentialConfigModel maps the BasicCredentialConfig object.
type CngwSecretKeyBasicCredentialConfigModel struct {
	Password types.String `tfsdk:"password"`
	Username types.String `tfsdk:"username"`
}

// CngwSecretKeyValidityModel maps the Validity object.
type CngwSecretKeyValidityModel struct {
	Mode            types.String `tfsdk:"mode"`
	Date            types.String `tfsdk:"date"`
	Amount          types.Int64  `tfsdk:"amount"`
	Unit            types.String `tfsdk:"unit"`
	TimeZone        types.String `tfsdk:"time_zone"`
	ReminderDays    types.List   `tfsdk:"reminder_days"`
	DisableReminder types.Bool   `tfsdk:"disable_reminder"`
}

// CngwSecretKeyResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CngwSecretKeyResourceModel struct {
	Id                           types.String `tfsdk:"id"`
	SecretKeyId                  types.String `tfsdk:"secret_key_id"`
	GatewayId                    types.String `tfsdk:"gateway_id"`
	GenerateType                 types.String `tfsdk:"generate_type"`
	Name                         types.String `tfsdk:"name"`
	ResourceType                 types.String `tfsdk:"resource_type"`
	SecretType                   types.String `tfsdk:"secret_type"`
	Description                  types.String `tfsdk:"description"`
	JwtCredentialConfig          types.Object `tfsdk:"jwt_credential_config"`
	KmsKeyName                   types.String `tfsdk:"kms_key_name"`
	KmsKeyVersion                types.String `tfsdk:"kms_key_version"`
	OAuthCredentialConfig        types.Object `tfsdk:"oauth_credential_config"`
	OidcCredentialConfig         types.Object `tfsdk:"oidc_credential_config"`
	Provider                     types.String `tfsdk:"provider"`
	SecretValue                  types.String `tfsdk:"secret_value"`
	AkskCredentialConfig         types.Object `tfsdk:"aksk_credential_config"`
	CamCredentialConfig          types.Object `tfsdk:"cam_credential_config"`
	BearerTokenCredentialConfig  types.Object `tfsdk:"bearer_token_credential_config"`
	CustomHeaderCredentialConfig types.Object `tfsdk:"custom_header_credential_config"`
	QueryParamCredentialConfig   types.Object `tfsdk:"query_param_credential_config"`
	BasicCredentialConfig        types.Object `tfsdk:"basic_credential_config"`
	Validity                     types.Object `tfsdk:"validity"`
}

func (r *CngwSecretKeyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_secret_key"
}

func (r *CngwSecretKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW secret key.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + secret key
			// id), both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<SecretKeyId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"secret_key_id": schema.StringAttribute{
				Computed:    true,
				Description: "Key id.",
			},
			// The gateway id addresses every API (create / describe / modify /
			// delete) and none of the update APIs accepts a new gateway, so a
			// change forces recreation.
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"generate_type": schema.StringAttribute{
				Required:    true,
				Description: "Key generation method. Valid values: System: Automatically generated by the system; Custom: User-defined (SecretValue required); KMS: Uses a KMS key (KmsKeyName and KmsKeyVersion required).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Secret key name, 2-60 characters.",
			},
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "Resource type to which the key belongs. Enumeration values: Consumer: Consumer; ModelService: Model service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_type": schema.StringAttribute{
				Required:    true,
				Description: "Key protocol type. Enumeration values: ApiKey; Basic; Hmac; OAuth2; JWT.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Secret key description. Up to 200 characters.",
			},
			"jwt_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyJWTCredentialConfigAttributes,
				Description: "JWT credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"kms_key_name": schema.StringAttribute{
				Optional:    true,
				Description: "KMS key name. Required when GenerateType=KMS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"kms_key_version": schema.StringAttribute{
				Optional:    true,
				Description: "KMS key version. Required when GenerateType=KMS.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"oauth_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyOAuthCredentialConfigAttributes,
				Description: "OAuth2.0 credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"oidc_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyOIDCCredentialConfigAttributes,
				Description: "OIDC credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"provider": schema.StringAttribute{
				Optional:    true,
				Description: "Third-party platform type. Enumeration values: Dify: Dify platform.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret_value": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Secret key value, 8-256 characters in length. Required when GenerateType=Custom.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"aksk_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyAKSKCredentialConfigAttributes,
				Description: "AK/SK credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"cam_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyCAMCredentialConfigAttributes,
				Description: "CAM credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"bearer_token_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyBearerTokenCredentialConfigAttributes,
				Description: "Bearer Token credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"custom_header_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyCustomHeaderCredentialConfigAttributes,
				Description: "Custom Header credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"query_param_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyQueryParamCredentialConfigAttributes,
				Description: "Custom Query parameter credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"basic_credential_config": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyBasicCredentialConfigAttributes,
				Description: "Basic Auth credential configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"validity": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  cngwSecretKeyValidityAttributes,
				Description: "Validity configuration for consumer private API keys. Supported only when the gateway version is >= 3.9.9. If omitted, the default is 90 days in Asia/Shanghai (subject to server-side policy limits). For older versions, omission still means permanent, while explicitly passing this parameter is rejected. Cannot be null. Client-side expiration timestamps are not accepted. Configurable only when ResourceType=Consumer and SecretType=ApiKey. KMS validity is limited by server-side synchronization capabilities.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// cngwSecretKeyJWTCredentialConfigAttributes declares the schema of the
// JWTCredentialConfig object.
var cngwSecretKeyJWTCredentialConfigAttributes = map[string]schema.Attribute{
	"algorithm": schema.StringAttribute{
		Required:    true,
		Description: "Signature algorithm. Valid values: HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, and ES512.",
	},
	"key": schema.StringAttribute{
		Required:    true,
		Description: "JWT consumer identifier, iss claim.",
	},
	"rsa_public_key": schema.StringAttribute{
		Optional:    true,
		Description: "Public key in PEM format for RS/ES. Required only when Algorithm is RS256/RS384/RS512/ES256/ES384/ES512. Leave empty for HS*.",
	},
	"secret": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "HS symmetric key. Required only when Algorithm is HS256/HS384/HS512. Leave empty for RS/ES*.",
	},
}

// cngwSecretKeyOAuthCredentialConfigAttributes declares the schema of the
// OAuthCredentialConfig object.
var cngwSecretKeyOAuthCredentialConfigAttributes = map[string]schema.Attribute{
	"client_id": schema.StringAttribute{
		Required:    true,
		Description: "OAuth2 client_id.",
	},
	"client_secret": schema.StringAttribute{
		Required:    true,
		Sensitive:   true,
		Description: "OAuth2 client_secret.",
	},
	"redirect_uris": schema.StringAttribute{
		Optional:    true,
		Description: "OAuth2 authorization callback URL.",
	},
}

// cngwSecretKeyOIDCCredentialConfigAttributes declares the schema of the
// OIDCCredentialConfig object.
var cngwSecretKeyOIDCCredentialConfigAttributes = map[string]schema.Attribute{
	"client_id": schema.StringAttribute{
		Required:    true,
		Description: "client_id registered with the IdP.",
	},
	"client_secret": schema.StringAttribute{
		Required:    true,
		Sensitive:   true,
		Description: "client_secret registered with the IdP.",
	},
	"issuer_url": schema.StringAttribute{
		Required:    true,
		Description: "IdP Issuer URL.",
	},
	"consumer_claim_value": schema.StringAttribute{
		Optional:    true,
		Description: "claim value of the user in the IdP.",
	},
}

// cngwSecretKeyAKSKCredentialConfigAttributes declares the schema of the
// AKSKCredentialConfig object.
var cngwSecretKeyAKSKCredentialConfigAttributes = map[string]schema.Attribute{
	"access_key_id": schema.StringAttribute{
		Optional:    true,
		Description: "AccessKeyId.",
	},
	"secret_access_key": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "SecretAccessKey.",
	},
}

// cngwSecretKeyCAMCredentialConfigAttributes declares the schema of the
// CAMCredentialConfig object.
var cngwSecretKeyCAMCredentialConfigAttributes = map[string]schema.Attribute{
	"secret_id": schema.StringAttribute{
		Optional:    true,
		Description: "SecretId.",
	},
	"secret_key": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "SecretKey.",
	},
}

// cngwSecretKeyBearerTokenCredentialConfigAttributes declares the schema of the
// BearerTokenCredentialConfig object.
var cngwSecretKeyBearerTokenCredentialConfigAttributes = map[string]schema.Attribute{
	"token": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Token credential.",
	},
}

// cngwSecretKeyCustomHeaderCredentialConfigAttributes declares the schema of
// the CustomHeaderCredentialConfig object.
var cngwSecretKeyCustomHeaderCredentialConfigAttributes = map[string]schema.Attribute{
	"header_name": schema.StringAttribute{
		Optional:    true,
		Description: "Header name.",
	},
	"header_value": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Header value.",
	},
}

// cngwSecretKeyQueryParamCredentialConfigAttributes declares the schema of the
// QueryParamCredentialConfig object.
var cngwSecretKeyQueryParamCredentialConfigAttributes = map[string]schema.Attribute{
	"param_name": schema.StringAttribute{
		Optional:    true,
		Description: "Parameter name.",
	},
	"param_value": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Parameter value.",
	},
}

// cngwSecretKeyBasicCredentialConfigAttributes declares the schema of the
// BasicCredentialConfig object.
var cngwSecretKeyBasicCredentialConfigAttributes = map[string]schema.Attribute{
	"password": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Password.",
	},
	"username": schema.StringAttribute{
		Optional:    true,
		Description: "Username.",
	},
}

// cngwSecretKeyValidityAttributes declares the schema of the Validity object.
var cngwSecretKeyValidityAttributes = map[string]schema.Attribute{
	"mode": schema.StringAttribute{
		Required:    true,
		Description: "Validity period mode: Permanent, Date, or Duration. This parameter is required and case-sensitive.",
	},
	"date": schema.StringAttribute{
		Optional:    true,
		Description: "Required when Mode=Date, in the format YYYY-MM-DD. The expiration time is calculated as the last valid integer second of the day in the specified TimeZone. This parameter is not allowed for other modes. The final expiration time cannot exceed five calendar years.",
	},
	"amount": schema.Int64Attribute{
		Optional:    true,
		Description: "Required when Mode=Duration. It must be a positive integer. The maximum value is 1827 when Unit=Day, 60 when Unit=Month, and 5 when Unit=Year. The final expiration time cannot exceed five calendar years. This parameter is not allowed for other modes.",
	},
	"unit": schema.StringAttribute{
		Optional:    true,
		Description: "Required when Mode=Duration. Valid values: Day, Month, and Year. This parameter is not allowed for other modes.",
	},
	"time_zone": schema.StringAttribute{
		Optional:    true,
		Description: "Required when Mode=Date or Duration. It must be an IANA time zone, for example, Asia/Shanghai. Empty values or Local are not accepted. This parameter is not allowed in Permanent mode.",
	},
	"reminder_days": schema.ListAttribute{
		Optional:    true,
		ElementType: types.Int64Type,
		Description: "Days before expiration to send reminders. Defaults to [30,7,1] when omitted for limited validity periods. It supports up to 10 unique integers in the range of 1-1827, stored in descending order. To disable reminders, explicitly set DisableReminder=true. The backend supports an empty array to disable reminders, but TencentCloud API forwarding may omit empty arrays, so [] alone cannot be relied on to express the intent to disable reminders. In Permanent mode, only an empty reminder configuration is allowed.",
	},
	"disable_reminder": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to disable expiration reminders. When set to true, the reminder days are cleared. ReminderDays must be omitted or passed as an empty array, and cannot be set together with a non-empty ReminderDays. When set to false or omitted, the ReminderDays rules apply. For limited validity periods, if ReminderDays is not passed, it defaults to [30,7,1]. This field does not modify the key's validity period, enablement status, or plaintext display count.",
	},
}

// Create handles `terraform apply` for new resources.
func (r *CngwSecretKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwSecretKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewCreateCloudNativeAPIGatewaySecretKeyRequest()
	createCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	createCloudNativeAPIGatewaySecretKeyRequest.GenerateType = fwHelper.StringPointerFromValue(plan.GenerateType)
	createCloudNativeAPIGatewaySecretKeyRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewaySecretKeyRequest.ResourceType = fwHelper.StringPointerFromValue(plan.ResourceType)
	createCloudNativeAPIGatewaySecretKeyRequest.SecretType = fwHelper.StringPointerFromValue(plan.SecretType)
	createCloudNativeAPIGatewaySecretKeyRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewaySecretKeyRequest.JWTCredentialConfig = expandCngwSecretKeyJWTCredentialConfig(ctx, plan.JwtCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.KmsKeyName = fwHelper.StringPointerFromValue(plan.KmsKeyName)
	createCloudNativeAPIGatewaySecretKeyRequest.KmsKeyVersion = fwHelper.StringPointerFromValue(plan.KmsKeyVersion)
	createCloudNativeAPIGatewaySecretKeyRequest.OAuthCredentialConfig = expandCngwSecretKeyOAuthCredentialConfig(ctx, plan.OAuthCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.OIDCCredentialConfig = expandCngwSecretKeyOIDCCredentialConfig(ctx, plan.OidcCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.Provider = fwHelper.StringPointerFromValue(plan.Provider)
	createCloudNativeAPIGatewaySecretKeyRequest.SecretValue = fwHelper.StringPointerFromValue(plan.SecretValue)
	createCloudNativeAPIGatewaySecretKeyRequest.AKSKCredentialConfig = expandCngwSecretKeyAKSKCredentialConfig(ctx, plan.AkskCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.CAMCredentialConfig = expandCngwSecretKeyCAMCredentialConfig(ctx, plan.CamCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.BearerTokenCredentialConfig = expandCngwSecretKeyBearerTokenCredentialConfig(ctx, plan.BearerTokenCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.CustomHeaderCredentialConfig = expandCngwSecretKeyCustomHeaderCredentialConfig(ctx, plan.CustomHeaderCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.QueryParamCredentialConfig = expandCngwSecretKeyQueryParamCredentialConfig(ctx, plan.QueryParamCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.BasicCredentialConfig = expandCngwSecretKeyBasicCredentialConfig(ctx, plan.BasicCredentialConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewaySecretKeyRequest.Validity = expandCngwSecretKeyValidity(ctx, plan.Validity, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	secretKeyId, err := service.CreateCloudNativeAPIGatewaySecretKey(ctx, createCloudNativeAPIGatewaySecretKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW secret key",
			fmt.Sprintf("CreateCloudNativeAPIGatewaySecretKey failed: %v", err),
		)

		return
	}

	if secretKeyId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW secret key",
			"CreateCloudNativeAPIGatewaySecretKey returned an empty secret key id.",
		)

		return
	}

	// Every addressing API needs both the gateway id and the secret key id, so
	// the composite id carries both: <GatewayId>#<SecretKeyId>. The gateway id
	// is a Required attribute, so the plan always holds a known value here.
	plan.Id = types.StringValue(cngwSecretKeyIdFormat(plan.GatewayId.ValueString(), secretKeyId))
	plan.SecretKeyId = types.StringValue(secretKeyId)

	planned := plan
	normalizeCngwSecretKeyComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewaySecretKeyRequest()
	describeCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewaySecretKeyRequest.SecretKeyId = fwHelper.String(secretKeyId)

	item, err := service.DescribeCloudNativeAPIGatewaySecretKey(ctx, describeCloudNativeAPIGatewaySecretKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW secret key after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW secret key not readable after create",
			fmt.Sprintf("secret key %s was created but cannot be read back", secretKeyId),
		)

		return
	}

	applyCngwSecretKeyReadBack(&planned, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwSecretKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwSecretKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, secretKeyId, err := cngwSecretKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW secret key id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<SecretKeyId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewaySecretKeyRequest()
	describeCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewaySecretKeyRequest.SecretKeyId = fwHelper.String(secretKeyId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGatewaySecretKey(ctx, describeCloudNativeAPIGatewaySecretKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW secret key", err.Error())
		return
	}

	// DescribeCloudNativeAPIGatewaySecretKey is an exact lookup: a nil Result
	// means the secret key no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW secret key %s not found, removing from state.", secretKeyId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.SecretKeyId = fwHelper.StringPointerValueOrNull(item.SecretKeyId)
	if state.SecretKeyId.IsNull() {
		state.SecretKeyId = types.StringValue(secretKeyId)
	}
	resp.Diagnostics.Append(refreshCngwSecretKeyModel(&state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwSecretKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwSecretKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwSecretKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, secretKeyId, err := cngwSecretKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW secret key id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<SecretKeyId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	// ModifyCloudNativeAPIGatewaySecretKey only covers name and description;
	// every other configurable attribute carries a replace modifier.
	if cngwSecretKeyChanged(plan, state) {
		modifyCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewModifyCloudNativeAPIGatewaySecretKeyRequest()
		modifyCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewaySecretKeyRequest.SecretKeyId = fwHelper.String(secretKeyId)
		modifyCloudNativeAPIGatewaySecretKeyRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyCloudNativeAPIGatewaySecretKeyRequest.Description = fwHelper.StringPointerFromValue(plan.Description)

		if err := service.ModifyCloudNativeAPIGatewaySecretKey(ctx, modifyCloudNativeAPIGatewaySecretKeyRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW secret key",
				fmt.Sprintf("ModifyCloudNativeAPIGatewaySecretKey failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewaySecretKeyRequest()
	describeCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewaySecretKeyRequest.SecretKeyId = fwHelper.String(secretKeyId)

	item, err := service.DescribeCloudNativeAPIGatewaySecretKey(ctx, describeCloudNativeAPIGatewaySecretKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW secret key after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW secret key not readable after update",
			fmt.Sprintf("secret key %s was updated but cannot be read back", secretKeyId),
		)

		return
	}

	plan.Id = state.Id
	plan.SecretKeyId = state.SecretKeyId
	applyCngwSecretKeyReadBack(&plan, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwSecretKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwSecretKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, secretKeyId, err := cngwSecretKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW secret key id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<SecretKeyId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteCloudNativeAPIGatewaySecretKeyRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewaySecretKeyRequest()
	deleteCloudNativeAPIGatewaySecretKeyRequest.GatewayId = fwHelper.String(gatewayId)
	deleteCloudNativeAPIGatewaySecretKeyRequest.SecretKeyId = fwHelper.String(secretKeyId)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGatewaySecretKey(ctx, deleteCloudNativeAPIGatewaySecretKeyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW secret key",
			fmt.Sprintf("DeleteCloudNativeAPIGatewaySecretKey failed: %v", err),
		)

		return
	}
}

// cngwSecretKeyIdFormat joins the two values every addressing API
// (describe / modify / delete) requires into the composite resource id. The
// order is <GatewayId>#<SecretKeyId>: the gateway is the parent of the secret
// key.
func cngwSecretKeyIdFormat(gatewayId, secretKeyId string) string {
	return fwHelper.IdFormat(gatewayId, secretKeyId)
}

// cngwSecretKeyIdParse splits the composite resource id back into the two
// values the addressing APIs require.
func cngwSecretKeyIdParse(id string) (gatewayId string, secretKeyId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	secretKeyId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#secret_key_id`, setting both segments.
func (r *CngwSecretKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, secretKeyId, err := cngwSecretKeyIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW secret key id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<SecretKeyId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("secret_key_id"), secretKeyId)...)
}

// cngwSecretKeyChanged reports whether an attribute the modify API covers
// differs between the plan and the state. An unknown planned value is not a
// change: the framework marks a config-omitted Optional+Computed attribute
// unknown whenever the plan changes.
func cngwSecretKeyChanged(plan, state CngwSecretKeyResourceModel) bool {
	if !plan.Name.Equal(state.Name) {
		return true
	}

	if !plan.Description.IsUnknown() && !plan.Description.Equal(state.Description) {
		return true
	}

	return false
}

// refreshCngwSecretKeyModel copies cloud-owned fields into the model for READ
// (refresh / import). Create-only attributes declared as plain Optional with a
// replace modifier are never refreshed here: when the configuration omits them
// the state must stay equal to the configuration.
func refreshCngwSecretKeyModel(m *CngwSecretKeyResourceModel, item *cngwv20230418.CNAPIGwSecretKey) diag.Diagnostics {
	if item == nil {
		return nil
	}

	m.GenerateType = fwHelper.StringValueOrPrev(item.GenerateType, m.GenerateType)
	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.ResourceType = fwHelper.StringValueOrPrev(item.ResourceType, m.ResourceType)
	m.SecretType = fwHelper.StringValueOrPrev(item.SecretType, m.SecretType)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)

	return nil
}

// applyCngwSecretKeyReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a KNOWN planned value stays verbatim and an
// UNKNOWN planned value adopts the cloud value.
func applyCngwSecretKeyReadBack(m *CngwSecretKeyResourceModel, item *cngwv20230418.CNAPIGwSecretKey) {
	if item == nil {
		return
	}

	if m.SecretKeyId.IsUnknown() {
		m.SecretKeyId = fwHelper.StringPointerValueOrNull(item.SecretKeyId)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}
}

// normalizeCngwSecretKeyComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeCngwSecretKeyComputedUnknowns(m *CngwSecretKeyResourceModel) {
	if m.SecretKeyId.IsUnknown() {
		m.SecretKeyId = types.StringNull()
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
}

// expandCngwSecretKeyJWTCredentialConfig converts jwt_credential_config into
// the SDK structure.
func expandCngwSecretKeyJWTCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWJWTCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyJWTCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWJWTCredentialConfig{
		Algorithm:    fwHelper.StringPointerFromValue(model.Algorithm),
		Key:          fwHelper.StringPointerFromValue(model.Key),
		RSAPublicKey: fwHelper.StringPointerFromValue(model.RsaPublicKey),
		Secret:       fwHelper.StringPointerFromValue(model.Secret),
	}
}

// expandCngwSecretKeyOAuthCredentialConfig converts oauth_credential_config
// into the SDK structure.
func expandCngwSecretKeyOAuthCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWOAuthCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyOAuthCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWOAuthCredentialConfig{
		ClientId:     fwHelper.StringPointerFromValue(model.ClientId),
		ClientSecret: fwHelper.StringPointerFromValue(model.ClientSecret),
		RedirectURIs: fwHelper.StringPointerFromValue(model.RedirectUris),
	}
}

// expandCngwSecretKeyOIDCCredentialConfig converts oidc_credential_config into
// the SDK structure.
func expandCngwSecretKeyOIDCCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWOIDCCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyOIDCCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWOIDCCredentialConfig{
		ClientId:           fwHelper.StringPointerFromValue(model.ClientId),
		ClientSecret:       fwHelper.StringPointerFromValue(model.ClientSecret),
		IssuerURL:          fwHelper.StringPointerFromValue(model.IssuerUrl),
		ConsumerClaimValue: fwHelper.StringPointerFromValue(model.ConsumerClaimValue),
	}
}

// expandCngwSecretKeyAKSKCredentialConfig converts aksk_credential_config into
// the SDK structure.
func expandCngwSecretKeyAKSKCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWAKSKCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyAKSKCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWAKSKCredentialConfig{
		AccessKeyId:     fwHelper.StringPointerFromValue(model.AccessKeyId),
		SecretAccessKey: fwHelper.StringPointerFromValue(model.SecretAccessKey),
	}
}

// expandCngwSecretKeyCAMCredentialConfig converts cam_credential_config into
// the SDK structure.
func expandCngwSecretKeyCAMCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWCAMCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyCAMCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWCAMCredentialConfig{
		SecretId:  fwHelper.StringPointerFromValue(model.SecretId),
		SecretKey: fwHelper.StringPointerFromValue(model.SecretKey),
	}
}

// expandCngwSecretKeyBearerTokenCredentialConfig converts
// bearer_token_credential_config into the SDK structure.
func expandCngwSecretKeyBearerTokenCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWBearerTokenCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyBearerTokenCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWBearerTokenCredentialConfig{
		Token: fwHelper.StringPointerFromValue(model.Token),
	}
}

// expandCngwSecretKeyCustomHeaderCredentialConfig converts
// custom_header_credential_config into the SDK structure.
func expandCngwSecretKeyCustomHeaderCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWCustomHeaderCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyCustomHeaderCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWCustomHeaderCredentialConfig{
		HeaderName:  fwHelper.StringPointerFromValue(model.HeaderName),
		HeaderValue: fwHelper.StringPointerFromValue(model.HeaderValue),
	}
}

// expandCngwSecretKeyQueryParamCredentialConfig converts
// query_param_credential_config into the SDK structure.
func expandCngwSecretKeyQueryParamCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWQueryParamCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyQueryParamCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWQueryParamCredentialConfig{
		ParamName:  fwHelper.StringPointerFromValue(model.ParamName),
		ParamValue: fwHelper.StringPointerFromValue(model.ParamValue),
	}
}

// expandCngwSecretKeyBasicCredentialConfig converts basic_credential_config
// into the SDK structure.
func expandCngwSecretKeyBasicCredentialConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWBasicCredentialConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyBasicCredentialConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWBasicCredentialConfig{
		Password: fwHelper.StringPointerFromValue(model.Password),
		Username: fwHelper.StringPointerFromValue(model.Username),
	}
}

// expandCngwSecretKeyValidity converts validity into the SDK structure.
func expandCngwSecretKeyValidity(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.APIKeyValidity {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwSecretKeyValidityModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.APIKeyValidity{
		Mode:            fwHelper.StringPointerFromValue(model.Mode),
		Date:            fwHelper.StringPointerFromValue(model.Date),
		Amount:          fwHelper.Int64PointerFromValue(model.Amount),
		Unit:            fwHelper.StringPointerFromValue(model.Unit),
		TimeZone:        fwHelper.StringPointerFromValue(model.TimeZone),
		ReminderDays:    fwHelper.PointersFromList[int64](ctx, model.ReminderDays, diags),
		DisableReminder: fwHelper.BoolPointerFromValue(model.DisableReminder),
	}
}
