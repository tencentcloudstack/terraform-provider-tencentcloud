package tokenhub

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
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
	fw.WithImportByID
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
				Description: "ID of the API key.",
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
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Initial status. Valid values: `enable` (enabled), `disable` (disabled). If it is not specified, the default value is `enable`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"ip_whitelist": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "IP whitelist list. IPv4 (e.g. `1.2.3.4`) and CIDR (e.g. `10.0.0.0/24`) formats are supported; IPv6 is not supported yet. A maximum of 50 entries is allowed, and duplicates are not supported. If it is not specified or an empty array is passed, IPs are not restricted.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			// The quota dimensions are user-managed only: DescribeApiKey answers
			// with QuotaSet, whose fields do not line up with the write side
			// (no MonthStartDay, extra read-only accounting fields), so the
			// attribute is never refreshed from the cloud — see the
			// TODO(human) note in refreshTokenhubApiKeyModel.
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

	plan.Id = types.StringValue(apiKeyId)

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

	apiKeyId := state.Id.ValueString()

	describeApiKeyRequest := tokenhubv20260322.NewDescribeApiKeyRequest()
	describeApiKeyRequest.ApiKeyId = fwHelper.String(apiKeyId)
	describeApiKeyRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)

	service := NewTokenhubService(r.Client())

	item, err := service.DescribeApiKey(ctx, describeApiKeyRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TokenHub API key", err.Error())
		return
	}

	// DescribeApiKey is an exact lookup: the addressed object is answered
	// directly, so an answer without the object means the key is gone. The
	// not-found judgement stays INLINE in Read (RemoveResource followed by an
	// immediate return) so a later unconditional State.Set cannot overwrite
	// the removal.
	if item == nil || item.ApiKeyId == nil || *item.ApiKeyId == "" {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TokenHub API key %s not found, removing from state.", apiKeyId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTokenhubApiKeyModel(ctx, &state, item)...)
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

	apiKeyId := state.Id.ValueString()

	service := NewTokenhubService(r.Client())

	// ModifyApiKeyInfo owns the name, the remark, the IP whitelist and the
	// quota dimensions.
	infoChanged := tokenhubApiKeyStringChanged(plan.ApiKeyName, state.ApiKeyName) ||
		tokenhubApiKeyStringChanged(plan.Remark, state.Remark) ||
		tokenhubApiKeySetChanged(plan.Quotas, state.Quotas)
	// TODO(human): decide how `ip_whitelist = []` should behave. The SDK tags
	// IpWhitelist with `omitempty`, so an empty whitelist is dropped from the
	// request body and the "pass an empty array to clear the whitelist"
	// semantics documented by the API cannot be expressed; the change is
	// currently reported by the next refresh instead of being applied. Either
	// send a single-element workaround agreed with the service owner or reject
	// the empty list with a diagnostic.
	whitelistChanged := tokenhubApiKeySetChanged(plan.IpWhitelist, state.IpWhitelist)
	if infoChanged || whitelistChanged {
		modifyApiKeyInfoRequest := tokenhubv20260322.NewModifyApiKeyInfoRequest()
		modifyApiKeyInfoRequest.ApiKeyId = fwHelper.String(apiKeyId)
		modifyApiKeyInfoRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)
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

		if err := service.ModifyApiKeyInfo(ctx, modifyApiKeyInfoRequest); err != nil {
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
		modifyApiKeyStatusRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)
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
		modifyApiKeyBindingsRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)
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
	describeApiKeyRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)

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

	deleteApiKeyRequest := tokenhubv20260322.NewDeleteApiKeyRequest()
	deleteApiKeyRequest.ApiKeyId = fwHelper.String(state.Id.ValueString())
	deleteApiKeyRequest.Platform = fwHelper.StringPointerFromValue(state.Platform)

	service := NewTokenhubService(r.Client())

	if err := service.DeleteApiKey(ctx, deleteApiKeyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TokenHub API key",
			fmt.Sprintf("DeleteApiKey failed: %v", err),
		)

		return
	}
}

// refreshTokenhubApiKeyModel copies the cloud-side values into the model
// during a Read refresh: the cloud truth is recorded and drift becomes
// visible. User-configurable attributes keep the previous value when the cloud
// omits them.
func refreshTokenhubApiKeyModel(ctx context.Context, m *TokenhubApiKeyResourceModel, item *tokenhubv20260322.DescribeApiKeyResponseParams) diag.Diagnostics {
	var diags diag.Diagnostics

	if item == nil {
		return diags
	}

	if item.ApiKeyId != nil && *item.ApiKeyId != "" {
		m.Id = types.StringValue(*item.ApiKeyId)
	}

	// The write side calls the field ApiKeyName, the read side calls it Name.
	m.ApiKeyName = fwHelper.StringValueOrPrev(item.Name, m.ApiKeyName)
	m.Platform = fwHelper.StringValueOrPrev(item.Platform, m.Platform)
	m.BindType = fwHelper.StringValueOrPrev(item.BindType, m.BindType)
	m.Remark = fwHelper.StringValueOrPrev(item.Remark, m.Remark)
	m.Status = fwHelper.StringValueOrPrev(item.Status, m.Status)

	// The write side calls the list Bindings, the read side BindingItems.
	m.Bindings = flattenTokenhubApiKeyBindings(ctx, item.BindingItems, m.Bindings, &diags)
	m.IpWhitelist = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.IpWhitelist, m.IpWhitelist, &diags)

	// TODO(human): confirm whether `quotas` should be refreshed from the cloud.
	// DescribeApiKey answers with QuotaSet, which does not line up with the
	// write side (it has no MonthStartDay and carries read-only accounting
	// fields such as CycleUsed / PkgId / Status), so the attribute is left
	// untouched here and keeps whatever the practitioner configured. Map it
	// once the service owner confirms which QuotaSet field corresponds to the
	// configured monthly start day.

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
// set, keeping the previous value when the cloud omits the list.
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
