package cngw

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + server id).
var (
	_ resource.ResourceWithConfigure   = &CngwMcpServerAuthResource{}
	_ resource.ResourceWithImportState = &CngwMcpServerAuthResource{}
)

// NewCngwMcpServerAuthResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwMcpServerAuthResource() resource.Resource {
	return &CngwMcpServerAuthResource{}
}

// CngwMcpServerAuthResource implements resource.Resource for
// tencentcloud_cngw_mcp_server_auth. It manages the authentication
// configuration of one MCP server: the locator is the composite
// gateway_id#server_id pair, Create and Update both call
// ModifyCloudNativeAPIGatewayMCPServerAuth, Read calls
// DescribeCloudNativeAPIGatewayMCPServerAuth, and Delete only removes the
// resource from state.
type CngwMcpServerAuthResource struct {
	fw.ResourceWithConfigure
}

// CngwMcpServerAuthJwtAuthConfigModel maps the jwt_auth_config object.
type CngwMcpServerAuthJwtAuthConfigModel struct {
	HeaderNames       types.Set    `tfsdk:"header_names"`
	CookieNames       types.Set    `tfsdk:"cookie_names"`
	URIParamNames     types.Set    `tfsdk:"uri_param_names"`
	KeyClaimName      types.String `tfsdk:"key_claim_name"`
	ClaimsToVerify    types.Set    `tfsdk:"claims_to_verify"`
	MaximumExpiration types.Int64  `tfsdk:"maximum_expiration"`
	SecretIsBase64    types.Bool   `tfsdk:"secret_is_base64"`
	RunOnPreFlight    types.Bool   `tfsdk:"run_on_pre_flight"`
}

// CngwMcpServerAuthOauthAuthConfigModel maps the oauth_auth_config object.
type CngwMcpServerAuthOauthAuthConfigModel struct {
	HeaderNames     types.Set   `tfsdk:"header_names"`
	TokenExpiration types.Int64 `tfsdk:"token_expiration"`
	Scopes          types.Set   `tfsdk:"scopes"`
	MandatoryScope  types.Bool  `tfsdk:"mandatory_scope"`
}

// CngwMcpServerAuthOidcAuthConfigModel maps the oidc_auth_config object.
type CngwMcpServerAuthOidcAuthConfigModel struct {
	Audience                        types.String `tfsdk:"audience"`
	BearerOnly                      types.Bool   `tfsdk:"bearer_only"`
	Scopes                          types.Set    `tfsdk:"scopes"`
	ConsumerClaim                   types.String `tfsdk:"consumer_claim"`
	Realm                           types.String `tfsdk:"realm"`
	Timeout                         types.Int64  `tfsdk:"timeout"`
	TokenEndpointAuthMethod         types.String `tfsdk:"token_endpoint_auth_method"`
	IntrospectionEndpoint           types.String `tfsdk:"introspection_endpoint"`
	IntrospectionEndpointAuthMethod types.String `tfsdk:"introspection_endpoint_auth_method"`
	IssuerUrl                       types.String `tfsdk:"issuer_url"`
	ClientId                        types.String `tfsdk:"client_id"`
	ClientSecret                    types.String `tfsdk:"client_secret"`
}

// CngwMcpServerAuthResourceModel maps every top-level schema attribute; each
// one appears here exactly once.
type CngwMcpServerAuthResourceModel struct {
	Id              types.String `tfsdk:"id"`
	GatewayId       types.String `tfsdk:"gateway_id"`
	ServerId        types.String `tfsdk:"server_id"`
	AuthType        types.String `tfsdk:"auth_type"`
	JwtAuthConfig   types.Object `tfsdk:"jwt_auth_config"`
	OauthAuthConfig types.Object `tfsdk:"oauth_auth_config"`
	OidcAuthConfig  types.Object `tfsdk:"oidc_auth_config"`
}

// CngwMcpServerAuthJwtAuthConfigAttrTypes returns the attribute types of the
// jwt_auth_config object.
func CngwMcpServerAuthJwtAuthConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"header_names":       types.SetType{ElemType: types.StringType},
		"cookie_names":       types.SetType{ElemType: types.StringType},
		"uri_param_names":    types.SetType{ElemType: types.StringType},
		"key_claim_name":     types.StringType,
		"claims_to_verify":   types.SetType{ElemType: types.StringType},
		"maximum_expiration": types.Int64Type,
		"secret_is_base64":   types.BoolType,
		"run_on_pre_flight":  types.BoolType,
	}
}

// CngwMcpServerAuthOauthAuthConfigAttrTypes returns the attribute types of
// the oauth_auth_config object.
func CngwMcpServerAuthOauthAuthConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"header_names":     types.SetType{ElemType: types.StringType},
		"token_expiration": types.Int64Type,
		"scopes":           types.SetType{ElemType: types.StringType},
		"mandatory_scope":  types.BoolType,
	}
}

// CngwMcpServerAuthOidcAuthConfigAttrTypes returns the attribute types of
// the oidc_auth_config object.
func CngwMcpServerAuthOidcAuthConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"audience":                           types.StringType,
		"bearer_only":                        types.BoolType,
		"scopes":                             types.SetType{ElemType: types.StringType},
		"consumer_claim":                     types.StringType,
		"realm":                              types.StringType,
		"timeout":                            types.Int64Type,
		"token_endpoint_auth_method":         types.StringType,
		"introspection_endpoint":             types.StringType,
		"introspection_endpoint_auth_method": types.StringType,
		"issuer_url":                         types.StringType,
		"client_id":                          types.StringType,
		"client_secret":                      types.StringType,
	}
}

// Metadata reports the Terraform type name.
func (r *CngwMcpServerAuthResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_mcp_server_auth"
}

// Schema declares the MCP server authentication configuration.
func (r *CngwMcpServerAuthResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the authentication configuration of a CNGW MCP server. " +
			"Create and update both call the ModifyCloudNativeAPIGatewayMCPServerAuth API, read calls DescribeCloudNativeAPIGatewayMCPServerAuth. " +
			"Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the MCP server authentication configuration, in the format of `<GatewayId>#<ServerId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"server_id": schema.StringAttribute{
				Required:    true,
				Description: "MCP service ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"auth_type": schema.StringAttribute{
				Required:    true,
				Description: "Authentication type. Valid values: None: No authentication.; ApiKey: API Key authentication.",
			},
			"jwt_auth_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "JWT authentication configuration.",
				Attributes: map[string]schema.Attribute{
					"header_names": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "List of signed header names.",
					},
					"cookie_names": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "List of signed cookie names.",
					},
					"uri_param_names": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "List of signed URL parameter names.",
					},
					"key_claim_name": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Consumer identifier.",
					},
					"claims_to_verify": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "Standard consumer validation. Enumeration values: exp: exp; nbf: nbf.",
					},
					"maximum_expiration": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Maximum validity period.",
					},
					"secret_is_base64": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether Base64 encoding is used.",
					},
					"run_on_pre_flight": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "CORS preflight verification.",
					},
				},
			},
			"oauth_auth_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "OAuth authentication configuration.",
				Attributes: map[string]schema.Attribute{
					"header_names": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "Header name for obtaining the token.",
					},
					"token_expiration": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Expiration time.",
					},
					"scopes": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "Authorization scope.",
					},
					"mandatory_scope": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Indicates whether to forcibly determine the authorization scope.",
					},
				},
			},
			"oidc_auth_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "OIDC authentication configuration.",
				Attributes: map[string]schema.Attribute{
					"audience": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Target audience.",
					},
					"bearer_only": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether it is BearerOnly. Currently, it can only be true.",
					},
					"scopes": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "Authorization scope.",
					},
					"consumer_claim": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Consumer identifier.",
					},
					"realm": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Authentication realm.",
					},
					"timeout": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Timeout period.",
					},
					"token_endpoint_auth_method": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Token endpoint authentication method. Valid values: client_secret_post: client_secret_post; client_secret_basic: client_secret_basic; private_key_jwt: private_key_jwt.",
					},
					"introspection_endpoint": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Token introspection endpoint.",
					},
					"introspection_endpoint_auth_method": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Token introspection endpoint authentication method. Valid values: client_secret_basic: client_secret_basic; client_secret_post: client_secret_post.",
					},
					"issuer_url": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Issuer URL.",
					},
					"client_id": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Client ID.",
					},
					"client_secret": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Sensitive:   true,
						Description: "Client secret.",
					},
				},
			},
		},
	}
}

// Create writes the authentication configuration for the first time. It
// shares the write path with Update.
func (r *CngwMcpServerAuthResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwMcpServerAuthResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	serverId := plan.ServerId.ValueString()
	plan.Id = types.StringValue(cngwMcpServerAuthIdFormat(gatewayId, serverId))

	service := NewCngwService(r.Client())

	describeCloudNativeAPIGatewayMCPServerAuthRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerAuthRequest()
	describeCloudNativeAPIGatewayMCPServerAuthRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerAuthRequest.ServerId = fwHelper.String(serverId)
	current, err := service.DescribeCloudNativeAPIGatewayMCPServerAuth(ctx, describeCloudNativeAPIGatewayMCPServerAuthRequest)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading CNGW MCP server auth before create", err.Error())

		return
	}

	if err == nil && cngwMcpServerAuthTouched(current) {
		resp.Diagnostics.AddWarning(
			"Existing CNGW MCP server auth detected",
			fmt.Sprintf("The MCP server auth configuration on MCP server %s (gateway %s) already exists and looks configured (auth type %q). "+
				"Applying this configuration will overwrite it. Run `terraform import tencentcloud_cngw_mcp_server_auth.example %s` "+
				"and inspect the plan first if the existing values should be kept.",
				serverId, gatewayId, fwHelper.StringOrEmpty(current.AuthType), plan.Id.ValueString()),
		)
	}

	r.applyCngwMcpServerAuth(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the authentication configuration from the cloud.
func (r *CngwMcpServerAuthResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwMcpServerAuthResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, serverId, err := cngwMcpServerAuthIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server auth id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	describeCloudNativeAPIGatewayMCPServerAuthRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerAuthRequest()
	describeCloudNativeAPIGatewayMCPServerAuthRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerAuthRequest.ServerId = fwHelper.String(serverId)
	item, err := service.DescribeCloudNativeAPIGatewayMCPServerAuth(ctx, describeCloudNativeAPIGatewayMCPServerAuthRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("CNGW MCP server auth %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading CNGW MCP server auth", err.Error())

		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ServerId = types.StringValue(serverId)
	state.AuthType = fwHelper.StringValueOrPrev(item.AuthType, state.AuthType)
	state.JwtAuthConfig = refreshCngwMcpServerAuthJwtAuthConfig(ctx, item.JWTAuthConfig, state.JwtAuthConfig, &resp.Diagnostics)
	state.OauthAuthConfig = refreshCngwMcpServerAuthOauthAuthConfig(ctx, item.OAuthAuthConfig, state.OauthAuthConfig, &resp.Diagnostics)
	state.OidcAuthConfig = refreshCngwMcpServerAuthOidcAuthConfig(ctx, item.OIDCAuthConfig, state.OidcAuthConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned authentication configuration. Shares the write
// path with Create.
func (r *CngwMcpServerAuthResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwMcpServerAuthResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwMcpServerAuthResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = state.Id

	service := NewCngwService(r.Client())

	r.applyCngwMcpServerAuth(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The configuration
// lives on its MCP server, so destroying the config resource only removes it
// from state.
func (r *CngwMcpServerAuthResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#server_id`, setting both segments.
func (r *CngwMcpServerAuthResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, serverId, err := cngwMcpServerAuthIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server auth id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_id"), serverId)...)
}

// applyCngwMcpServerAuth writes the planned configuration through the write
// API and then reads it back, preserving every known planned value verbatim.
func (r *CngwMcpServerAuthResource) applyCngwMcpServerAuth(ctx context.Context, service CngwService, plan *CngwMcpServerAuthResourceModel, diags *diag.Diagnostics) {
	jwtAuthConfig := expandCngwMcpServerAuthJwtAuthConfig(ctx, plan.JwtAuthConfig, diags)
	oauthAuthConfig := expandCngwMcpServerAuthOauthAuthConfig(ctx, plan.OauthAuthConfig, diags)
	oidcAuthConfig := expandCngwMcpServerAuthOidcAuthConfig(ctx, plan.OidcAuthConfig, diags)
	if diags.HasError() {
		return
	}

	modifyCloudNativeAPIGatewayMCPServerAuthRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayMCPServerAuthRequest()
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.ServerId = fwHelper.StringPointerFromValue(plan.ServerId)
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.AuthType = fwHelper.StringPointerFromValue(plan.AuthType)
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.JWTAuthConfig = jwtAuthConfig
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.OAuthAuthConfig = oauthAuthConfig
	modifyCloudNativeAPIGatewayMCPServerAuthRequest.OIDCAuthConfig = oidcAuthConfig
	if err := service.ModifyCloudNativeAPIGatewayMCPServerAuth(ctx, modifyCloudNativeAPIGatewayMCPServerAuthRequest); err != nil {
		diags.AddError("Error updating CNGW MCP server auth", err.Error())

		return
	}

	describeCloudNativeAPIGatewayMCPServerAuthRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerAuthRequest()
	describeCloudNativeAPIGatewayMCPServerAuthRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewayMCPServerAuthRequest.ServerId = fwHelper.StringPointerFromValue(plan.ServerId)
	item, err := service.DescribeCloudNativeAPIGatewayMCPServerAuth(ctx, describeCloudNativeAPIGatewayMCPServerAuthRequest)
	if err != nil {
		diags.AddError("Error reading CNGW MCP server auth after update", err.Error())

		return
	}

	plan.JwtAuthConfig = flattenCngwMcpServerAuthJwtAuthConfig(ctx, item.JWTAuthConfig, plan.JwtAuthConfig, diags)
	plan.OauthAuthConfig = flattenCngwMcpServerAuthOauthAuthConfig(ctx, item.OAuthAuthConfig, plan.OauthAuthConfig, diags)
	plan.OidcAuthConfig = flattenCngwMcpServerAuthOidcAuthConfig(ctx, item.OIDCAuthConfig, plan.OidcAuthConfig, diags)
}

// cngwMcpServerAuthTouched reports whether the cloud-side configuration looks
// configured already (non-empty auth type or any auth config present).
func cngwMcpServerAuthTouched(item *cngwv20230418.AIGWMCPServerAuthResult) bool {
	if item == nil {
		return false
	}

	if fwHelper.StringOrEmpty(item.AuthType) != "" {
		return true
	}

	return item.JWTAuthConfig != nil || item.OAuthAuthConfig != nil || item.OIDCAuthConfig != nil
}

// cngwMcpServerAuthIdFormat joins the two locator values every addressing API
// requires into the composite resource id. The order is <GatewayId>#<ServerId>:
// the gateway is the parent of the MCP server.
func cngwMcpServerAuthIdFormat(gatewayId, serverId string) string {
	return fwHelper.IdFormat(gatewayId, serverId)
}

// cngwMcpServerAuthIdParse splits the composite resource id back into the
// two locator values.
func cngwMcpServerAuthIdParse(id string) (gatewayId string, serverId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	serverId = parts[1]

	return
}

// expandCngwMcpServerAuthJwtAuthConfig converts jwt_auth_config into the SDK
// structure.
func expandCngwMcpServerAuthJwtAuthConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWJWTAuthPluginConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerAuthJwtAuthConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWJWTAuthPluginConfig{
		HeaderNames:       fwHelper.PointersFromSet[string](ctx, model.HeaderNames, diags),
		CookieNames:       fwHelper.PointersFromSet[string](ctx, model.CookieNames, diags),
		URIParamNames:     fwHelper.PointersFromSet[string](ctx, model.URIParamNames, diags),
		KeyClaimName:      fwHelper.StringPointerFromValue(model.KeyClaimName),
		ClaimsToVerify:    fwHelper.PointersFromSet[string](ctx, model.ClaimsToVerify, diags),
		MaximumExpiration: fwHelper.Int64PointerFromValue(model.MaximumExpiration),
		SecretIsBase64:    fwHelper.BoolPointerFromValue(model.SecretIsBase64),
		RunOnPreFlight:    fwHelper.BoolPointerFromValue(model.RunOnPreFlight),
	}
}

// expandCngwMcpServerAuthOauthAuthConfig converts oauth_auth_config into the
// SDK structure.
func expandCngwMcpServerAuthOauthAuthConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWOAuthAuthPluginConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerAuthOauthAuthConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWOAuthAuthPluginConfig{
		HeaderNames:     fwHelper.PointersFromSet[string](ctx, model.HeaderNames, diags),
		TokenExpiration: fwHelper.Int64PointerFromValue(model.TokenExpiration),
		Scopes:          fwHelper.PointersFromSet[string](ctx, model.Scopes, diags),
		MandatoryScope:  fwHelper.BoolPointerFromValue(model.MandatoryScope),
	}
}

// expandCngwMcpServerAuthOidcAuthConfig converts oidc_auth_config into the
// SDK structure.
func expandCngwMcpServerAuthOidcAuthConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWOIDCAuthPluginConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerAuthOidcAuthConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWOIDCAuthPluginConfig{
		Audience:                        fwHelper.StringPointerFromValue(model.Audience),
		BearerOnly:                      fwHelper.BoolPointerFromValue(model.BearerOnly),
		Scopes:                          fwHelper.PointersFromSet[string](ctx, model.Scopes, diags),
		ConsumerClaim:                   fwHelper.StringPointerFromValue(model.ConsumerClaim),
		Realm:                           fwHelper.StringPointerFromValue(model.Realm),
		Timeout:                         fwHelper.Uint64PointerFromValue(model.Timeout),
		TokenEndpointAuthMethod:         fwHelper.StringPointerFromValue(model.TokenEndpointAuthMethod),
		IntrospectionEndpoint:           fwHelper.StringPointerFromValue(model.IntrospectionEndpoint),
		IntrospectionEndpointAuthMethod: fwHelper.StringPointerFromValue(model.IntrospectionEndpointAuthMethod),
		IssuerURL:                       fwHelper.StringPointerFromValue(model.IssuerUrl),
		ClientId:                        fwHelper.StringPointerFromValue(model.ClientId),
		ClientSecret:                    fwHelper.StringPointerFromValue(model.ClientSecret),
	}
}

// flattenCngwMcpServerAuthJwtAuthConfig converts the cloud JWT config into the
// model object for the APPLY path (known planned values are kept verbatim).
func flattenCngwMcpServerAuthJwtAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWJWTAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthJwtAuthConfigAttrTypes()
	previous, ok := previousCngwMcpServerAuthJwtAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	if cloud == nil {
		cloud = &cngwv20230418.AIGWJWTAuthPluginConfig{}
	}

	merged := CngwMcpServerAuthJwtAuthConfigModel{}
	if previous.HeaderNames.IsUnknown() {
		merged.HeaderNames = fwHelper.SetFromPointers(ctx, types.StringType, cloud.HeaderNames, diags)
	} else if previous.HeaderNames.IsNull() {
		merged.HeaderNames = types.SetNull(types.StringType)
	} else {
		merged.HeaderNames = previous.HeaderNames
	}
	if previous.CookieNames.IsUnknown() {
		merged.CookieNames = fwHelper.SetFromPointers(ctx, types.StringType, cloud.CookieNames, diags)
	} else if previous.CookieNames.IsNull() {
		merged.CookieNames = types.SetNull(types.StringType)
	} else {
		merged.CookieNames = previous.CookieNames
	}
	if previous.URIParamNames.IsUnknown() {
		merged.URIParamNames = fwHelper.SetFromPointers(ctx, types.StringType, cloud.URIParamNames, diags)
	} else if previous.URIParamNames.IsNull() {
		merged.URIParamNames = types.SetNull(types.StringType)
	} else {
		merged.URIParamNames = previous.URIParamNames
	}
	if previous.KeyClaimName.IsUnknown() {
		merged.KeyClaimName = fwHelper.StringValueOrPrevEmptyAsNull(cloud.KeyClaimName, previous.KeyClaimName)
	} else if previous.KeyClaimName.IsNull() {
		merged.KeyClaimName = types.StringNull()
	} else {
		merged.KeyClaimName = previous.KeyClaimName
	}
	if previous.ClaimsToVerify.IsUnknown() {
		merged.ClaimsToVerify = fwHelper.SetFromPointers(ctx, types.StringType, cloud.ClaimsToVerify, diags)
	} else if previous.ClaimsToVerify.IsNull() {
		merged.ClaimsToVerify = types.SetNull(types.StringType)
	} else {
		merged.ClaimsToVerify = previous.ClaimsToVerify
	}
	if previous.MaximumExpiration.IsUnknown() {
		merged.MaximumExpiration = fwHelper.Int64ValueOrNull(cloud.MaximumExpiration)
	} else if previous.MaximumExpiration.IsNull() {
		merged.MaximumExpiration = types.Int64Null()
	} else {
		merged.MaximumExpiration = previous.MaximumExpiration
	}
	if previous.SecretIsBase64.IsUnknown() {
		merged.SecretIsBase64 = fwHelper.BoolValueOrNull(cloud.SecretIsBase64)
	} else if previous.SecretIsBase64.IsNull() {
		merged.SecretIsBase64 = types.BoolNull()
	} else {
		merged.SecretIsBase64 = previous.SecretIsBase64
	}
	if previous.RunOnPreFlight.IsUnknown() {
		merged.RunOnPreFlight = fwHelper.BoolValueOrNull(cloud.RunOnPreFlight)
	} else if previous.RunOnPreFlight.IsNull() {
		merged.RunOnPreFlight = types.BoolNull()
	} else {
		merged.RunOnPreFlight = previous.RunOnPreFlight
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, merged, diags)
}

// refreshCngwMcpServerAuthJwtAuthConfig converts the cloud JWT config for the
// READ path (cloud truth wins, omitted fields keep the previous value).
func refreshCngwMcpServerAuthJwtAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWJWTAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthJwtAuthConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	previous, ok := previousCngwMcpServerAuthJwtAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	refreshed := CngwMcpServerAuthJwtAuthConfigModel{
		HeaderNames:       fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.HeaderNames, previous.HeaderNames, diags),
		CookieNames:       fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.CookieNames, previous.CookieNames, diags),
		URIParamNames:     fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.URIParamNames, previous.URIParamNames, diags),
		KeyClaimName:      fwHelper.StringValueOrPrevEmptyAsNull(cloud.KeyClaimName, previous.KeyClaimName),
		ClaimsToVerify:    fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.ClaimsToVerify, previous.ClaimsToVerify, diags),
		MaximumExpiration: fwHelper.Int64ValueOrPrev(cloud.MaximumExpiration, previous.MaximumExpiration),
		SecretIsBase64:    fwHelper.BoolValueOrPrev(cloud.SecretIsBase64, previous.SecretIsBase64),
		RunOnPreFlight:    fwHelper.BoolValueOrPrev(cloud.RunOnPreFlight, previous.RunOnPreFlight),
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, refreshed, diags)
}

// previousCngwMcpServerAuthJwtAuthConfig decodes the previous JWT config
// object, yielding typed null leaves when the object is absent.
func previousCngwMcpServerAuthJwtAuthConfig(ctx context.Context, prev types.Object, diags *diag.Diagnostics) (CngwMcpServerAuthJwtAuthConfigModel, bool) {
	if prev.IsNull() || prev.IsUnknown() {
		return CngwMcpServerAuthJwtAuthConfigModel{
			HeaderNames:       types.SetNull(types.StringType),
			CookieNames:       types.SetNull(types.StringType),
			URIParamNames:     types.SetNull(types.StringType),
			KeyClaimName:      types.StringNull(),
			ClaimsToVerify:    types.SetNull(types.StringType),
			MaximumExpiration: types.Int64Null(),
			SecretIsBase64:    types.BoolNull(),
			RunOnPreFlight:    types.BoolNull(),
		}, true
	}

	var previous CngwMcpServerAuthJwtAuthConfigModel
	decodeDiags := prev.As(ctx, &previous, basetypes.ObjectAsOptions{})
	diags.Append(decodeDiags...)

	return previous, !decodeDiags.HasError()
}

// flattenCngwMcpServerAuthOauthAuthConfig converts the cloud OAuth config into
// the model object for the APPLY path.
func flattenCngwMcpServerAuthOauthAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWOAuthAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthOauthAuthConfigAttrTypes()
	previous, ok := previousCngwMcpServerAuthOauthAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	if cloud == nil {
		cloud = &cngwv20230418.AIGWOAuthAuthPluginConfig{}
	}

	merged := CngwMcpServerAuthOauthAuthConfigModel{}
	if previous.HeaderNames.IsUnknown() {
		merged.HeaderNames = fwHelper.SetFromPointers(ctx, types.StringType, cloud.HeaderNames, diags)
	} else if previous.HeaderNames.IsNull() {
		merged.HeaderNames = types.SetNull(types.StringType)
	} else {
		merged.HeaderNames = previous.HeaderNames
	}
	if previous.TokenExpiration.IsUnknown() {
		merged.TokenExpiration = fwHelper.Int64ValueOrNull(cloud.TokenExpiration)
	} else if previous.TokenExpiration.IsNull() {
		merged.TokenExpiration = types.Int64Null()
	} else {
		merged.TokenExpiration = previous.TokenExpiration
	}
	if previous.Scopes.IsUnknown() {
		merged.Scopes = fwHelper.SetFromPointers(ctx, types.StringType, cloud.Scopes, diags)
	} else if previous.Scopes.IsNull() {
		merged.Scopes = types.SetNull(types.StringType)
	} else {
		merged.Scopes = previous.Scopes
	}
	if previous.MandatoryScope.IsUnknown() {
		merged.MandatoryScope = fwHelper.BoolValueOrNull(cloud.MandatoryScope)
	} else if previous.MandatoryScope.IsNull() {
		merged.MandatoryScope = types.BoolNull()
	} else {
		merged.MandatoryScope = previous.MandatoryScope
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, merged, diags)
}

// refreshCngwMcpServerAuthOauthAuthConfig converts the cloud OAuth config for
// the READ path.
func refreshCngwMcpServerAuthOauthAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWOAuthAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthOauthAuthConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	previous, ok := previousCngwMcpServerAuthOauthAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	refreshed := CngwMcpServerAuthOauthAuthConfigModel{
		HeaderNames:     fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.HeaderNames, previous.HeaderNames, diags),
		TokenExpiration: fwHelper.Int64ValueOrPrev(cloud.TokenExpiration, previous.TokenExpiration),
		Scopes:          fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.Scopes, previous.Scopes, diags),
		MandatoryScope:  fwHelper.BoolValueOrPrev(cloud.MandatoryScope, previous.MandatoryScope),
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, refreshed, diags)
}

// previousCngwMcpServerAuthOauthAuthConfig decodes the previous OAuth config
// object, yielding typed null leaves when the object is absent.
func previousCngwMcpServerAuthOauthAuthConfig(ctx context.Context, prev types.Object, diags *diag.Diagnostics) (CngwMcpServerAuthOauthAuthConfigModel, bool) {
	if prev.IsNull() || prev.IsUnknown() {
		return CngwMcpServerAuthOauthAuthConfigModel{
			HeaderNames:     types.SetNull(types.StringType),
			TokenExpiration: types.Int64Null(),
			Scopes:          types.SetNull(types.StringType),
			MandatoryScope:  types.BoolNull(),
		}, true
	}

	var previous CngwMcpServerAuthOauthAuthConfigModel
	decodeDiags := prev.As(ctx, &previous, basetypes.ObjectAsOptions{})
	diags.Append(decodeDiags...)

	return previous, !decodeDiags.HasError()
}

// flattenCngwMcpServerAuthOidcAuthConfig converts the cloud OIDC config into
// the model object for the APPLY path.
func flattenCngwMcpServerAuthOidcAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWOIDCAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthOidcAuthConfigAttrTypes()
	previous, ok := previousCngwMcpServerAuthOidcAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	if cloud == nil {
		cloud = &cngwv20230418.AIGWOIDCAuthPluginConfig{}
	}

	merged := CngwMcpServerAuthOidcAuthConfigModel{}
	if previous.Audience.IsUnknown() {
		merged.Audience = fwHelper.StringValueOrPrevEmptyAsNull(cloud.Audience, previous.Audience)
	} else if previous.Audience.IsNull() {
		merged.Audience = types.StringNull()
	} else {
		merged.Audience = previous.Audience
	}
	if previous.BearerOnly.IsUnknown() {
		merged.BearerOnly = fwHelper.BoolValueOrNull(cloud.BearerOnly)
	} else if previous.BearerOnly.IsNull() {
		merged.BearerOnly = types.BoolNull()
	} else {
		merged.BearerOnly = previous.BearerOnly
	}
	if previous.Scopes.IsUnknown() {
		merged.Scopes = fwHelper.SetFromPointers(ctx, types.StringType, cloud.Scopes, diags)
	} else if previous.Scopes.IsNull() {
		merged.Scopes = types.SetNull(types.StringType)
	} else {
		merged.Scopes = previous.Scopes
	}
	if previous.ConsumerClaim.IsUnknown() {
		merged.ConsumerClaim = fwHelper.StringValueOrPrevEmptyAsNull(cloud.ConsumerClaim, previous.ConsumerClaim)
	} else if previous.ConsumerClaim.IsNull() {
		merged.ConsumerClaim = types.StringNull()
	} else {
		merged.ConsumerClaim = previous.ConsumerClaim
	}
	if previous.Realm.IsUnknown() {
		merged.Realm = fwHelper.StringValueOrPrevEmptyAsNull(cloud.Realm, previous.Realm)
	} else if previous.Realm.IsNull() {
		merged.Realm = types.StringNull()
	} else {
		merged.Realm = previous.Realm
	}
	if previous.Timeout.IsUnknown() {
		merged.Timeout = fwHelper.Int64ValueFromUint(cloud.Timeout)
	} else if previous.Timeout.IsNull() {
		merged.Timeout = types.Int64Null()
	} else {
		merged.Timeout = previous.Timeout
	}
	if previous.TokenEndpointAuthMethod.IsUnknown() {
		merged.TokenEndpointAuthMethod = fwHelper.StringValueOrPrevEmptyAsNull(cloud.TokenEndpointAuthMethod, previous.TokenEndpointAuthMethod)
	} else if previous.TokenEndpointAuthMethod.IsNull() {
		merged.TokenEndpointAuthMethod = types.StringNull()
	} else {
		merged.TokenEndpointAuthMethod = previous.TokenEndpointAuthMethod
	}
	if previous.IntrospectionEndpoint.IsUnknown() {
		merged.IntrospectionEndpoint = fwHelper.StringValueOrPrevEmptyAsNull(cloud.IntrospectionEndpoint, previous.IntrospectionEndpoint)
	} else if previous.IntrospectionEndpoint.IsNull() {
		merged.IntrospectionEndpoint = types.StringNull()
	} else {
		merged.IntrospectionEndpoint = previous.IntrospectionEndpoint
	}
	if previous.IntrospectionEndpointAuthMethod.IsUnknown() {
		merged.IntrospectionEndpointAuthMethod = fwHelper.StringValueOrPrevEmptyAsNull(cloud.IntrospectionEndpointAuthMethod, previous.IntrospectionEndpointAuthMethod)
	} else if previous.IntrospectionEndpointAuthMethod.IsNull() {
		merged.IntrospectionEndpointAuthMethod = types.StringNull()
	} else {
		merged.IntrospectionEndpointAuthMethod = previous.IntrospectionEndpointAuthMethod
	}
	if previous.IssuerUrl.IsUnknown() {
		merged.IssuerUrl = fwHelper.StringValueOrPrevEmptyAsNull(cloud.IssuerURL, previous.IssuerUrl)
	} else if previous.IssuerUrl.IsNull() {
		merged.IssuerUrl = types.StringNull()
	} else {
		merged.IssuerUrl = previous.IssuerUrl
	}
	if previous.ClientId.IsUnknown() {
		merged.ClientId = fwHelper.StringValueOrPrevEmptyAsNull(cloud.ClientId, previous.ClientId)
	} else if previous.ClientId.IsNull() {
		merged.ClientId = types.StringNull()
	} else {
		merged.ClientId = previous.ClientId
	}
	if previous.ClientSecret.IsUnknown() {
		merged.ClientSecret = fwHelper.StringValueOrPrevEmptyAsNull(cloud.ClientSecret, previous.ClientSecret)
	} else if previous.ClientSecret.IsNull() {
		merged.ClientSecret = types.StringNull()
	} else {
		merged.ClientSecret = previous.ClientSecret
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, merged, diags)
}

// refreshCngwMcpServerAuthOidcAuthConfig converts the cloud OIDC config for
// the READ path.
func refreshCngwMcpServerAuthOidcAuthConfig(ctx context.Context, cloud *cngwv20230418.AIGWOIDCAuthPluginConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := CngwMcpServerAuthOidcAuthConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	previous, ok := previousCngwMcpServerAuthOidcAuthConfig(ctx, prev, diags)
	if !ok {
		return types.ObjectNull(attrTypes)
	}

	refreshed := CngwMcpServerAuthOidcAuthConfigModel{
		Audience:                        fwHelper.StringValueOrPrevEmptyAsNull(cloud.Audience, previous.Audience),
		BearerOnly:                      fwHelper.BoolValueOrPrev(cloud.BearerOnly, previous.BearerOnly),
		Scopes:                          fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.Scopes, previous.Scopes, diags),
		ConsumerClaim:                   fwHelper.StringValueOrPrevEmptyAsNull(cloud.ConsumerClaim, previous.ConsumerClaim),
		Realm:                           fwHelper.StringValueOrPrevEmptyAsNull(cloud.Realm, previous.Realm),
		Timeout:                         fwHelper.Int64ValueFromUintOrPrev(cloud.Timeout, previous.Timeout),
		TokenEndpointAuthMethod:         fwHelper.StringValueOrPrevEmptyAsNull(cloud.TokenEndpointAuthMethod, previous.TokenEndpointAuthMethod),
		IntrospectionEndpoint:           fwHelper.StringValueOrPrevEmptyAsNull(cloud.IntrospectionEndpoint, previous.IntrospectionEndpoint),
		IntrospectionEndpointAuthMethod: fwHelper.StringValueOrPrevEmptyAsNull(cloud.IntrospectionEndpointAuthMethod, previous.IntrospectionEndpointAuthMethod),
		IssuerUrl:                       fwHelper.StringValueOrPrevEmptyAsNull(cloud.IssuerURL, previous.IssuerUrl),
		ClientId:                        fwHelper.StringValueOrPrevEmptyAsNull(cloud.ClientId, previous.ClientId),
		ClientSecret:                    fwHelper.StringValueOrPrevEmptyAsNull(cloud.ClientSecret, previous.ClientSecret),
	}

	return cngwMcpServerAuthFlattenObject(ctx, attrTypes, refreshed, diags)
}

// previousCngwMcpServerAuthOidcAuthConfig decodes the previous OIDC config
// object, yielding typed null leaves when the object is absent.
func previousCngwMcpServerAuthOidcAuthConfig(ctx context.Context, prev types.Object, diags *diag.Diagnostics) (CngwMcpServerAuthOidcAuthConfigModel, bool) {
	if prev.IsNull() || prev.IsUnknown() {
		return CngwMcpServerAuthOidcAuthConfigModel{
			Audience:                        types.StringNull(),
			BearerOnly:                      types.BoolNull(),
			Scopes:                          types.SetNull(types.StringType),
			ConsumerClaim:                   types.StringNull(),
			Realm:                           types.StringNull(),
			Timeout:                         types.Int64Null(),
			TokenEndpointAuthMethod:         types.StringNull(),
			IntrospectionEndpoint:           types.StringNull(),
			IntrospectionEndpointAuthMethod: types.StringNull(),
			IssuerUrl:                       types.StringNull(),
			ClientId:                        types.StringNull(),
			ClientSecret:                    types.StringNull(),
		}, true
	}

	var previous CngwMcpServerAuthOidcAuthConfigModel
	decodeDiags := prev.As(ctx, &previous, basetypes.ObjectAsOptions{})
	diags.Append(decodeDiags...)

	return previous, !decodeDiags.HasError()
}

// cngwMcpServerAuthFlattenObject builds a nested object and normalizes an
// all-null object to a typed null so the state matches a configuration that
// omits the object.
func cngwMcpServerAuthFlattenObject(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(objectDiags...)
	if result.IsNull() || result.IsUnknown() {
		return result
	}

	for _, value := range result.Attributes() {
		if !value.IsNull() {
			return result
		}
	}

	return types.ObjectNull(attrTypes)
}
