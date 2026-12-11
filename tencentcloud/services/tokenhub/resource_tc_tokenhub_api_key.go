package tokenhub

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

	tokenhubv20260322 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tokenhub/v20260322"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &TokenhubApiKeyResource{}
	_ resource.ResourceWithImportState = &TokenhubApiKeyResource{}
)

// NewTokenhubApiKeyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTokenhubApiKeyResource() resource.Resource {
	return &TokenhubApiKeyResource{}
}

// TokenhubApiKeyResource implements resource.Resource for
// tencentcloud_tokenhub_api_key.
type TokenhubApiKeyResource struct {
	fw.ResourceWithConfigure
}

// TokenhubApiKeyBindingModel maps one entry of the `bindings` set: a model or
// an endpoint bound to the API key.
type TokenhubApiKeyBindingModel struct {
	ResourceId   types.String `tfsdk:"resource_id"`
	ResourceType types.String `tfsdk:"resource_type"`
}

// TokenhubApiKeyQuotaModel maps one entry of the `quotas` set: one quota
// dimension of the API key.
type TokenhubApiKeyQuotaModel struct {
	CycleUnit     types.String `tfsdk:"cycle_unit"`
	CycleCredits  types.String `tfsdk:"cycle_credits"`
	MonthStartDay types.Int64  `tfsdk:"month_start_day"`
}

// TokenhubApiKeyResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the struct fields in the same order as the
// schema.
type TokenhubApiKeyResourceModel struct {
	Id          types.String `tfsdk:"id"`
	ApiKeyName  types.String `tfsdk:"api_key_name"`
	Platform    types.String `tfsdk:"platform"`
	BindType    types.String `tfsdk:"bind_type"`
	Remark      types.String `tfsdk:"remark"`
	Status      types.String `tfsdk:"status"`
	Bindings    types.Set    `tfsdk:"bindings"`
	IpWhitelist types.Set    `tfsdk:"ip_whitelist"`
	Quotas      types.Set    `tfsdk:"quotas"`
}

func (r *TokenhubApiKeyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tokenhub_api_key"
}

func (r *TokenhubApiKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TokenHub (tokenhub) API key.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the API key, in the format of `<ApiKeyId>#<Platform>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"api_key_name": schema.StringAttribute{
				Required:    true,
				Description: "API key name. Maximum 128 characters. If it is not specified, the name is not modified.",
			},
			// The platform cannot be changed in place: none of the update APIs
			// accepts a new platform, so a change forces recreation.
			"platform": schema.StringAttribute{
				Required:    true,
				Description: "Platform type. Valid value: `maas`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"bind_type": schema.StringAttribute{
				Required:    true,
				Description: "Binding type. Valid values: `all` (all models and endpoints), `model_custom_endpoint_custom` (custom model + custom endpoint).",
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Remark information.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Initial status. Valid values: `enable` (enabled), `disable` (disabled). If it is not specified, the default value is `enable`.",
			},
			"bindings": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Resource binding list (models and endpoints mixed). Each entry must specify `resource_type` explicitly. It is not required when `bind_type` is `all`; it is required when `bind_type` is `model_custom_endpoint_custom`.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"resource_id": schema.StringAttribute{
							Required:    true,
							Description: "Resource ID (model ID or service ID).",
						},
						"resource_type": schema.StringAttribute{
							Required:    true,
							Description: "Resource type. Valid values: `endpoint` (inference service), `model` (model). Binding an `endpoint` is recommended; binding a `model` is going offline. API keys that already bound a model can still be used, but the console will not display the model binding list.",
						},
					},
				},
			},
			"ip_whitelist": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "IP whitelist list. IPv4 (e.g. `1.2.3.4`) and CIDR (e.g. `10.0.0.0/24`) formats are supported; IPv6 is not supported yet. A maximum of 50 entries is allowed, and duplicates are not supported. If it is not specified or an empty array is passed, IPs are not restricted.",
			},
			// DescribeApiKey reports the quota as QuotaSet and modifies it in
			// place through ModifyApiKeyInfo / QuotasDesired, so the attribute is
			// refreshed from the cloud (out-of-band quota changes show up in the
			// next plan). QuotaSet does not carry the configured monthly start
			// day, which is therefore carried over from the previous state.
			"quotas": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Token quota configuration with multiple dimensions. It is optional; if it is not specified, the quota is not enabled.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"cycle_unit": schema.StringAttribute{
							Required:    true,
							Description: "Quota cycle. Valid values: `d` (daily), `m` (monthly), `lifetime` (total quota, never reset).",
						},
						"cycle_credits": schema.StringAttribute{
							Required:    true,
							Description: "Total quota of the current cycle of this dimension (number of tokens). It cannot be greater than 10 trillion. A string is used to avoid precision loss of large numbers.",
						},
						"month_start_day": schema.Int64Attribute{
							Optional:    true,
							Description: "Start day of the monthly quota. It is optional when `cycle_unit` is `m`, ranging from 1 to 31, and defaults to 1. For a month with fewer days (e.g. February), the last day of that month is used automatically.",
						},
					},
				},
			},
		},
	}
}

// tokenhubApiKeyBindingAttrTypes mirrors the element type of `bindings`.
func tokenhubApiKeyBindingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"resource_id":   types.StringType,
		"resource_type": types.StringType,
	}
}

// tokenhubApiKeyQuotaAttrTypes mirrors the element type of `quotas`.
func tokenhubApiKeyQuotaAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"cycle_unit":      types.StringType,
		"cycle_credits":   types.StringType,
		"month_start_day": types.Int64Type,
	}
}

// defaultTokenhubApiKeyMonthStartDay is the monthly quota start day the API
// documents as the default when the practitioner omits `month_start_day`. The
// schema cannot express it with `int64default.StaticInt64` (the framework
// rejects a default on a non-computed attribute), so the documented default is
// applied while flattening: QuotaSet does not report the field, so leaving it
// null would make an imported state (which has no value to carry over) plan a
// permanent diff against a configuration that omits it.
const defaultTokenhubApiKeyMonthStartDay = int64(1)

// tokenhubApiKeyIdFormat joins the two values every addressing API (describe /
// modify / delete) requires into the composite resource id. The order is
// <ApiKeyId>#<Platform> because the key id is the subject and the platform
// qualifies it.
func tokenhubApiKeyIdFormat(apiKeyId, platform string) string {
	return fwHelper.IdFormat(apiKeyId, platform)
}

// tokenhubApiKeyIdParse splits the composite resource id back into the two
// values the addressing APIs require.
//
// Carrying the platform inside the id is what makes the platform impossible to
// lose: an imported state only knows the id, and the API rejects a call without
// `Platform` with `MissingParameter`. With the composite id the platform is
// always available from the id itself, so no state-value fallback is needed.
func tokenhubApiKeyIdParse(id string) (apiKeyId string, platform string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	apiKeyId = parts[0]
	platform = parts[1]
	return
}

// tokenhubApiKeySetClears reports whether the planned set asks the cloud to
// CLEAR the corresponding list, which the API expresses with an explicit empty
// array. Two shapes clear a list:
//   - the attribute is KNOWN and holds no element (`attr = []`);
//   - the attribute is null in the plan while the state still holds elements,
//     i.e. the attribute was removed from the configuration.
//
// Both must travel through the explicit-empty-array request path: the typed
// SDK request drops an empty slice from the body, and a dropped field means
// "do not modify" on this API.
func tokenhubApiKeySetClears(plan, state types.Set) bool {
	if plan.IsUnknown() {
		return false
	}

	if plan.IsNull() {
		return !state.IsNull() && !state.IsUnknown() && len(state.Elements()) > 0
	}

	return len(plan.Elements()) == 0
}

// tokenhubApiKeyStringChanged reports whether a string attribute has a KNOWN
// plan value that differs from the state. An unknown plan value (an
// Optional+Computed attribute the framework could not resolve from state) is
// not a change: sending a write API for it would be a no-change request.
func tokenhubApiKeyStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// tokenhubApiKeySetChanged is tokenhubApiKeyStringChanged for set attributes.
func tokenhubApiKeySetChanged(plan, state types.Set) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// Create handles `terraform apply` for new resources.
func (r *TokenhubApiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TokenhubApiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createApiKeyRequest := tokenhubv20260322.NewCreateApiKeyRequest()
	createApiKeyRequest.ApiKeyName = fwHelper.StringPointerFromValue(plan.ApiKeyName)
	createApiKeyRequest.Platform = fwHelper.StringPointerFromValue(plan.Platform)
	createApiKeyRequest.BindType = fwHelper.StringPointerFromValue(plan.BindType)
	createApiKeyRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)
	createApiKeyRequest.Status = fwHelper.StringPointerFromValue(plan.Status)
	createApiKeyRequest.Bindings = expandTokenhubApiKeyBindings(ctx, plan.Bindings, &resp.Diagnostics)
	createApiKeyRequest.IpWhitelist = fwHelper.PointersFromSet[string](ctx, plan.IpWhitelist, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	createApiKeyRequest.Quotas = expandTokenhubApiKeyQuotas(ctx, plan.Quotas, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTokenhubService(r.Client())

	apiKeyId, err := service.CreateApiKey(ctx, createApiKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TokenHub API key",
			fmt.Sprintf("CreateApiKey failed: %v", err),
		)

		return
	}

	if apiKeyId == "" {
		resp.Diagnostics.AddError(
			"Error creating TokenHub API key",
			"CreateApiKey returned an empty API key id.",
		)

		return
	}

	// Every addressing API needs both the key id and the platform, so the
	// composite id carries both: <ApiKeyId>#<Platform>. The platform is a
	// Required attribute, so the plan always holds a known value here.
	plan.Id = types.StringValue(tokenhubApiKeyIdFormat(apiKeyId, plan.Platform.ValueString()))

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values. The defensive persist below stores a normalized COPY
	// (unknown -> null); the original `planned` model keeps its unknowns,
	// because the final merge must know which attributes were unknown.
	planned := plan
	normalizeTokenhubApiKeyComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeApiKeyRequest := tokenhubv20260322.NewDescribeApiKeyRequest()
	describeApiKeyRequest.ApiKeyId = fwHelper.String(apiKeyId)
	describeApiKeyRequest.Platform = fwHelper.StringPointerFromValue(planned.Platform)

	item, err := service.DescribeApiKey(ctx, describeApiKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TokenHub API key after create", err.Error())
		return
	}

	if item == nil || item.ApiKeyId == nil || *item.ApiKeyId == "" {
		resp.Diagnostics.AddError(
			"TokenHub API key not readable after create",
			fmt.Sprintf("API key %s was created but cannot be read back", apiKeyId),
		)

		return
	}

	// The apply path merges the read-back into the PLANNED model: known
	// planned values stay verbatim, only unknown ones adopt the cloud value.
	applyTokenhubApiKeyReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TokenhubApiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TokenhubApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKeyId, platform, err := tokenhubApiKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid TokenHub API key id",
			fmt.Sprintf("the id must be in the format `<ApiKeyId>#<Platform>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeApiKeyRequest := tokenhubv20260322.NewDescribeApiKeyRequest()
	describeApiKeyRequest.ApiKeyId = fwHelper.String(apiKeyId)
	describeApiKeyRequest.Platform = fwHelper.String(platform)

	service := NewTokenhubService(r.Client())

	item, err := service.DescribeApiKey(ctx, describeApiKeyRequest)
	if err != nil {
		// A confirmed absent key is dropped from state so that Terraform plans
		// a recreation. The describe API reports it as a ResourceNotFound SDK
		// error (translated into fwHelper.ErrNotFound by the service layer), not
		// as an empty object, so this branch is what makes a cloud-side deletion
		// self-healing. The judgement stays INLINE in Read (RemoveResource
		// followed by an immediate return) so a later unconditional State.Set
		// cannot overwrite the removal.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("TokenHub API key %s not found, removing from state.", apiKeyId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading TokenHub API key", err.Error())
		return
	}

	// DescribeApiKey is an exact lookup: an answer without the addressed object
	// also means the key is gone.
	if item == nil || item.ApiKeyId == nil || *item.ApiKeyId == "" {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TokenHub API key %s not found, removing from state.", apiKeyId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTokenhubApiKeyModel(ctx, &state, item, platform)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Three write APIs cover disjoint sets
// of attributes, so each one is called only when the attributes it owns
// changed; the read-back always runs.
func (r *TokenhubApiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TokenhubApiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TokenhubApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKeyId, platform, err := tokenhubApiKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid TokenHub API key id",
			fmt.Sprintf("the id must be in the format `<ApiKeyId>#<Platform>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewTokenhubService(r.Client())

	// ModifyApiKeyInfo owns the name, the remark, the IP whitelist and the
	// quota dimensions.
	infoChanged := tokenhubApiKeyStringChanged(plan.ApiKeyName, state.ApiKeyName) ||
		tokenhubApiKeyStringChanged(plan.Remark, state.Remark) ||
		tokenhubApiKeySetChanged(plan.Quotas, state.Quotas)
	whitelistChanged := tokenhubApiKeySetChanged(plan.IpWhitelist, state.IpWhitelist)
	if infoChanged || whitelistChanged {
		modifyApiKeyInfoRequest := tokenhubv20260322.NewModifyApiKeyInfoRequest()
		modifyApiKeyInfoRequest.ApiKeyId = fwHelper.String(apiKeyId)
		modifyApiKeyInfoRequest.Platform = fwHelper.String(platform)
		modifyApiKeyInfoRequest.ApiKeyName = fwHelper.StringPointerFromValue(plan.ApiKeyName)
		modifyApiKeyInfoRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)
		modifyApiKeyInfoRequest.IpWhitelist = fwHelper.PointersFromSet[string](ctx, plan.IpWhitelist, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyApiKeyInfoRequest.QuotasDesired = expandTokenhubApiKeyQuotasDesired(ctx, plan.Quotas, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		// A KNOWN-EMPTY list cannot travel through the typed request: the SDK
		// tags every field `omitnil,omitempty` and the provider runs the encoder
		// in OmitEmpty mode, so an empty slice is dropped from the body and the
		// cloud keeps the previous value (the "pass an empty array to clear"
		// semantics would silently do nothing). Such fields are sent through the
		// common-request path that encodes them as explicit empty arrays.
		emptyLists := make([]string, 0, 2)
		if tokenhubApiKeySetClears(plan.IpWhitelist, state.IpWhitelist) {
			emptyLists = append(emptyLists, tokenhubApiKeyParamIpWhitelist)
		}

		if tokenhubApiKeySetClears(plan.Quotas, state.Quotas) {
			emptyLists = append(emptyLists, tokenhubApiKeyParamQuotasDesired)
		}

		var err error
		if len(emptyLists) > 0 {
			err = service.ModifyApiKeyInfoWithEmptyLists(ctx, modifyApiKeyInfoRequest, emptyLists...)
		} else {
			err = service.ModifyApiKeyInfo(ctx, modifyApiKeyInfoRequest)
		}

		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating TokenHub API key",
				fmt.Sprintf("ModifyApiKeyInfo failed: %v", err),
			)

			return
		}
	}

	// ModifyApiKeyStatus owns the enabled / disabled state of the key.
	if tokenhubApiKeyStringChanged(plan.Status, state.Status) {
		modifyApiKeyStatusRequest := tokenhubv20260322.NewModifyApiKeyStatusRequest()
		modifyApiKeyStatusRequest.ApiKeyId = fwHelper.String(apiKeyId)
		modifyApiKeyStatusRequest.Platform = fwHelper.String(platform)
		modifyApiKeyStatusRequest.Status = fwHelper.StringPointerFromValue(plan.Status)

		if err := service.ModifyApiKeyStatus(ctx, modifyApiKeyStatusRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TokenHub API key status",
				fmt.Sprintf("ModifyApiKeyStatus failed: %v", err),
			)

			return
		}
	}

	// ModifyApiKeyBindings owns the binding type and the binding list.
	bindingsChanged := tokenhubApiKeyStringChanged(plan.BindType, state.BindType) ||
		tokenhubApiKeySetChanged(plan.Bindings, state.Bindings)
	if bindingsChanged {
		modifyApiKeyBindingsRequest := tokenhubv20260322.NewModifyApiKeyBindingsRequest()
		modifyApiKeyBindingsRequest.ApiKeyId = fwHelper.String(apiKeyId)
		modifyApiKeyBindingsRequest.Platform = fwHelper.String(platform)
		modifyApiKeyBindingsRequest.BindType = fwHelper.StringPointerFromValue(plan.BindType)
		modifyApiKeyBindingsRequest.Bindings = expandTokenhubApiKeyBindings(ctx, plan.Bindings, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyApiKeyBindings(ctx, modifyApiKeyBindingsRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TokenHub API key bindings",
				fmt.Sprintf("ModifyApiKeyBindings failed: %v", err),
			)

			return
		}
	}

	describeApiKeyRequest := tokenhubv20260322.NewDescribeApiKeyRequest()
	describeApiKeyRequest.ApiKeyId = fwHelper.String(apiKeyId)
	describeApiKeyRequest.Platform = fwHelper.String(platform)

	item, err := service.DescribeApiKey(ctx, describeApiKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TokenHub API key after update", err.Error())
		return
	}

	if item == nil || item.ApiKeyId == nil || *item.ApiKeyId == "" {
		resp.Diagnostics.AddError(
			"TokenHub API key not readable after update",
			fmt.Sprintf("API key %s was updated but cannot be read back", apiKeyId),
		)

		return
	}

	plan.Id = state.Id
	applyTokenhubApiKeyReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TokenhubApiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TokenhubApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKeyId, platform, err := tokenhubApiKeyIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid TokenHub API key id",
			fmt.Sprintf("the id must be in the format `<ApiKeyId>#<Platform>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteApiKeyRequest := tokenhubv20260322.NewDeleteApiKeyRequest()
	deleteApiKeyRequest.ApiKeyId = fwHelper.String(apiKeyId)
	deleteApiKeyRequest.Platform = fwHelper.String(platform)

	service := NewTokenhubService(r.Client())

	if err := service.DeleteApiKey(ctx, deleteApiKeyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TokenHub API key",
			fmt.Sprintf("DeleteApiKey failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite
// `<ApiKeyId>#<Platform>` id. Both segments are attributes the configuration
// requires, so the import state seeds both; the Read Terraform runs right after
// the import then refreshes every other attribute.
func (r *TokenhubApiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	apiKeyId, platform, err := tokenhubApiKeyIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid import id",
			fmt.Sprintf("the import id must be in the format `<ApiKeyId>#<Platform>`: %v", err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), tokenhubApiKeyIdFormat(apiKeyId, platform))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("platform"), platform)...)
}

// refreshTokenhubApiKeyModel copies the cloud-side values into the model
// during a Read refresh: the cloud truth is recorded and drift becomes
// visible. User-configurable attributes keep the previous value when the cloud
// omits them.
//
// The id is rebuilt from the addressing values instead of adopting the cloud id
// alone: the composite id carries both the key id and the platform, and a
// describe answer that omits one of them must not lose the other.
func refreshTokenhubApiKeyModel(ctx context.Context, m *TokenhubApiKeyResourceModel, item *tokenhubv20260322.DescribeApiKeyResponseParams, addressedPlatform string) diag.Diagnostics {
	var diags diag.Diagnostics

	if item == nil {
		return diags
	}

	apiKeyId := m.Id.ValueString()
	if parsedApiKeyId, _, err := tokenhubApiKeyIdParse(m.Id.ValueString()); err == nil {
		apiKeyId = parsedApiKeyId
	}

	platform := addressedPlatform
	if item.Platform != nil && *item.Platform != "" {
		platform = *item.Platform
	}

	m.Id = types.StringValue(tokenhubApiKeyIdFormat(apiKeyId, platform))

	// The write side calls the field ApiKeyName, the read side calls it Name.
	m.ApiKeyName = fwHelper.StringValueOrPrev(item.Name, m.ApiKeyName)
	m.Platform = types.StringValue(platform)
	m.BindType = fwHelper.StringValueOrPrev(item.BindType, m.BindType)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)
	m.Status = fwHelper.StringValueOrPrev(item.Status, m.Status)

	// The write side calls the list Bindings, the read side BindingItems.
	m.Bindings = flattenTokenhubApiKeyBindings(ctx, item.BindingItems, m.Bindings, &diags)
	m.IpWhitelist = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.IpWhitelist, m.IpWhitelist, &diags)

	// The read side answers quotas as QuotaSet, whose CycleUnit / CycleCredits
	// pair is the same dimension key the write side uses, so the configured
	// monthly start day is preserved per dimension from the previous value.
	m.Quotas = flattenTokenhubApiKeyQuotas(ctx, item.QuotaSet, m.Quotas, &diags)

	return diags
}

// applyTokenhubApiKeyReadBack merges the post-write read-back into the PLANNED
// model for Create and Update. Terraform core requires the final state to
// equal the plan wherever the plan was KNOWN, so:
//   - a KNOWN planned value stays VERBATIM — never adopt a diverging cloud
//     value here, cloud drift surfaces through Read instead;
//   - an UNKNOWN planned value (Computed, or an Optional+Computed attribute the
//     user omitted at create) adopts the cloud value, resolved to a known
//     value or null — never persisted as unknown.
func applyTokenhubApiKeyReadBack(ctx context.Context, m *TokenhubApiKeyResourceModel, item *tokenhubv20260322.DescribeApiKeyResponseParams, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Remark.IsUnknown() {
		m.Remark = fwHelper.StringPointerValueOrNull(item.Remark)
	}

	if m.Status.IsUnknown() {
		m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	}

	if m.Bindings.IsUnknown() {
		m.Bindings = flattenTokenhubApiKeyBindings(ctx, item.BindingItems, m.Bindings, diags)
	}

	if m.IpWhitelist.IsUnknown() {
		m.IpWhitelist = fwHelper.SetFromPointers(ctx, types.StringType, item.IpWhitelist, diags)
	}

	if m.Quotas.IsUnknown() {
		m.Quotas = flattenTokenhubApiKeyQuotas(ctx, item.QuotaSet, m.Quotas, diags)
	}
}

// normalizeTokenhubApiKeyComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeTokenhubApiKeyComputedUnknowns(m *TokenhubApiKeyResourceModel) {
	if m.Remark.IsUnknown() {
		m.Remark = types.StringNull()
	}

	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}

	if m.Bindings.IsUnknown() {
		m.Bindings = types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyBindingAttrTypes()})
	}

	if m.IpWhitelist.IsUnknown() {
		m.IpWhitelist = types.SetNull(types.StringType)
	}

	if m.Quotas.IsUnknown() {
		m.Quotas = types.SetNull(types.ObjectType{AttrTypes: tokenhubApiKeyQuotaAttrTypes()})
	}
}

// expandTokenhubApiKeyBindings converts the `bindings` set into the binding
// list the create and binding-update APIs accept.
func expandTokenhubApiKeyBindings(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*tokenhubv20260322.BindingItem {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TokenhubApiKeyBindingModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*tokenhubv20260322.BindingItem, 0, len(models))
	for _, model := range models {
		item := &tokenhubv20260322.BindingItem{}
		item.ResourceId = fwHelper.StringPointerFromValue(model.ResourceId)
		item.ResourceType = fwHelper.StringPointerFromValue(model.ResourceType)

		items = append(items, item)
	}

	return items
}

// expandTokenhubApiKeyQuotas converts the `quotas` set into the quota list the
// create API accepts.
func expandTokenhubApiKeyQuotas(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*tokenhubv20260322.QuotaCreateItem {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TokenhubApiKeyQuotaModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*tokenhubv20260322.QuotaCreateItem, 0, len(models))
	for _, model := range models {
		item := &tokenhubv20260322.QuotaCreateItem{}
		item.CycleUnit = fwHelper.StringPointerFromValue(model.CycleUnit)
		item.CycleCredits = fwHelper.StringPointerFromValue(model.CycleCredits)
		item.MonthStartDay = fwHelper.Int64PointerFromValue(model.MonthStartDay)

		items = append(items, item)
	}

	return items
}

// expandTokenhubApiKeyQuotasDesired converts the `quotas` set into the quota
// expected-state list the info-update API accepts. The update API takes the
// same three fields under a different structure name.
func expandTokenhubApiKeyQuotasDesired(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*tokenhubv20260322.QuotasDesired {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TokenhubApiKeyQuotaModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*tokenhubv20260322.QuotasDesired, 0, len(models))
	for _, model := range models {
		item := &tokenhubv20260322.QuotasDesired{}
		item.CycleUnit = fwHelper.StringPointerFromValue(model.CycleUnit)
		item.CycleCredits = fwHelper.StringPointerFromValue(model.CycleCredits)
		item.MonthStartDay = fwHelper.Int64PointerFromValue(model.MonthStartDay)

		items = append(items, item)
	}

	return items
}

// flattenTokenhubApiKeyBindings converts the cloud answer into the `bindings`
// set.
//
// A nil cloud list means "the cloud omitted the field": the previous value is
// kept, because an omitted field must never be read as "cleared". A non-nil but
// empty list is the cloud stating "no bindings", and it is recorded as an EMPTY
// SET rather than null: the configuration expresses "no bindings" as `[]`, and
// Terraform treats null and [] as different values, so answering null would
// leave an imported (or otherwise null) state planning a permanent
// `+ bindings = []` diff. An empty answer must also overwrite a non-empty
// previous value, otherwise an out-of-band unbind would stay invisible.
func flattenTokenhubApiKeyBindings(ctx context.Context, cloud []*tokenhubv20260322.BindingItem, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: tokenhubApiKeyBindingAttrTypes()}

	if cloud == nil {
		return prev
	}

	models := make([]TokenhubApiKeyBindingModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, TokenhubApiKeyBindingModel{
			ResourceId:   fwHelper.StringPointerValueOrNull(item.ResourceId),
			ResourceType: fwHelper.StringPointerValueOrNull(item.ResourceType),
		})
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// flattenTokenhubApiKeyQuotas converts the cloud-side quota answer into the
// `quotas` set so out-of-band quota changes are visible in the next plan (and a
// removed `quotas` block shows the cloud value instead of a stale empty one).
//
// QuotaSet does not carry the configured monthly start day (it reports the
// quota package accounting instead), so that field is carried over from the
// previous value of the matching dimension: a dimension is identified by its
// CycleUnit on both the read and the write side. When there is no previous
// value to carry over (an imported state, which only knows the id) the
// documented default is recorded instead of null, so the state matches a
// configuration that omits the attribute.
func flattenTokenhubApiKeyQuotas(ctx context.Context, cloud []*tokenhubv20260322.QuotaInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: tokenhubApiKeyQuotaAttrTypes()}

	if cloud == nil {
		return prev
	}

	prevModels := make([]TokenhubApiKeyQuotaModel, 0)
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.ElementsAs(ctx, &prevModels, false)...)
		if diags.HasError() {
			return prev
		}
	}

	models := make([]TokenhubApiKeyQuotaModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		model := TokenhubApiKeyQuotaModel{
			CycleUnit:     fwHelper.StringPointerValueOrNull(item.CycleUnit),
			CycleCredits:  fwHelper.StringPointerValueOrNull(item.CycleCredits),
			MonthStartDay: types.Int64Null(),
		}

		// A quota dimension is identified by its cycle unit, so the configured
		// start day is carried over even when the credits drifted (that drift is
		// exactly what must become visible in the next plan).
		for _, prevModel := range prevModels {
			if prevModel.CycleUnit.Equal(model.CycleUnit) {
				model.MonthStartDay = prevModel.MonthStartDay
				break
			}
		}

		if model.MonthStartDay.IsNull() || model.MonthStartDay.IsUnknown() {
			model.MonthStartDay = types.Int64Value(defaultTokenhubApiKeyMonthStartDay)
		}

		models = append(models, model)
	}

	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(elemType)
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}
