package waf

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	wafv20180125 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/waf/v20180125"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces; the
// base resource.Resource interface is checked implicitly by the factory return
// value.
var (
	_ resource.ResourceWithConfigure   = &WafBlockPageResource{}
	_ resource.ResourceWithImportState = &WafBlockPageResource{}
)

// NewWafBlockPageResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewWafBlockPageResource() resource.Resource {
	return &WafBlockPageResource{}
}

// WafBlockPageResource implements resource.Resource for
// tencentcloud_waf_block_page.
type WafBlockPageResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// WafBlockPageCustomHeaderModel maps one element of the `custom_headers`
// attribute.
type WafBlockPageCustomHeaderModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
	Type  types.String `tfsdk:"type"`
}

// WafBlockPageTagModel maps one element of the `tags` attribute.
type WafBlockPageTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// WafBlockPageResourceModel maps the schema attributes; each attribute appears
// exactly once. Keep the struct fields in the same order as the schema.
type WafBlockPageResourceModel struct {
	Id            types.String `tfsdk:"id"`
	PageId        types.String `tfsdk:"page_id"`
	Name          types.String `tfsdk:"name"`
	Status        types.Int64  `tfsdk:"status"`
	ContentType   types.String `tfsdk:"content_type"`
	Html          types.String `tfsdk:"html"`
	CustomHeaders types.Set    `tfsdk:"custom_headers"`
	Desc          types.String `tfsdk:"desc"`
	Tags          types.Set    `tfsdk:"tags"`
}

func (r *WafBlockPageResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_waf_block_page"
}

func (r *WafBlockPageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a WAF custom block page.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the block page.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Displayed name, which can contain at most 30 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.Int64Attribute{
				Required:    true,
				Description: "HTTP status code. Valid values: 2XX, 4XX and 624 (domains of type CLB-WAF only allow a custom block page with status code 624).",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"content_type": schema.StringAttribute{
				Required:    true,
				Description: "Content-Type returned in the HTTP response. Valid values: application/json, application/html and text/html.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"html": schema.StringAttribute{
				Required:    true,
				Description: "The HTML code of the custom page, which can contain at most 10240 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"custom_headers": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Custom header information.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Optional:    true,
							Description: "Key information of the custom header.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "Value information of the custom header.",
						},
						"type": schema.StringAttribute{
							Optional:    true,
							Description: "Custom header type. Valid values: default (built-in) and custom (custom).",
						},
					},
				},
			},
			"desc": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Page description.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag information.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Optional:    true,
							Description: "Tag key.",
						},
						"tag_value": schema.StringAttribute{
							Optional:    true,
							Description: "Tag value.",
						},
					},
				},
			},
			// The attribute is named page_id instead of id because `id` is
			// reserved by Terraform for the resource identity itself; it holds
			// the same cloud-side custom page id as `id`.
			"page_id": schema.StringAttribute{
				Computed:    true,
				Description: "Custom page ID.",
			},
		},
	}
}

// wafBlockPageCustomHeaderAttrTypes mirrors the element type of the
// `custom_headers` attribute.
func wafBlockPageCustomHeaderAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
		"type":  types.StringType,
	}
}

// wafBlockPageTagAttrTypes mirrors the element type of the `tags` attribute.
func wafBlockPageTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// Create handles `terraform apply` for new resources.
func (r *WafBlockPageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WafBlockPageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	addBlockPageRequest := wafv20180125.NewAddBlockPageRequest()
	addBlockPageRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	addBlockPageRequest.Status = fwHelper.Uint64PointerFromValue(plan.Status)
	addBlockPageRequest.ContentType = fwHelper.StringPointerFromValue(plan.ContentType)
	addBlockPageRequest.Html = fwHelper.StringPointerFromValue(plan.Html)
	addBlockPageRequest.CustomHeaders = expandWafBlockPageCustomHeaders(ctx, plan.CustomHeaders, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	addBlockPageRequest.Desc = fwHelper.StringPointerFromValue(plan.Desc)
	addBlockPageRequest.Tags = expandWafBlockPageTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewWafService(r.Client())

	pageId, err := service.AddBlockPage(ctx, addBlockPageRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating WAF block page",
			fmt.Sprintf("AddBlockPage failed: %v", err),
		)

		return
	}

	if pageId == 0 {
		resp.Diagnostics.AddError(
			"Error creating WAF block page",
			"AddBlockPage returned an empty page id.",
		)

		return
	}

	pageIdStr := strconv.FormatUint(pageId, 10)
	plan.Id = types.StringValue(pageIdStr)
	plan.PageId = types.StringValue(pageIdStr)

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values. The defensive persist below stores a normalized COPY
	// (unknown -> null); the original `planned` model keeps its unknowns,
	// because the final merge must know which attributes were unknown.
	planned := plan
	normalizeWafBlockPageComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomPageRequest := wafv20180125.NewDescribeCustomPageRequest()
	pages, err := service.DescribeCustomPage(ctx, describeCustomPageRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading WAF block page after create", err.Error())
		return
	}

	item := findWafBlockPage(pages, pageIdStr)
	if item == nil {
		resp.Diagnostics.AddError(
			"WAF block page not readable after create",
			fmt.Sprintf("block page %s was created but cannot be read back", pageIdStr),
		)

		return
	}

	// The apply path merges the read-back into the PLANNED model: known
	// planned values stay verbatim, only unknown ones adopt the cloud value.
	applyWafBlockPageReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *WafBlockPageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WafBlockPageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pageId := state.Id.ValueString()

	describeCustomPageRequest := wafv20180125.NewDescribeCustomPageRequest()

	service := NewWafService(r.Client())

	pages, err := service.DescribeCustomPage(ctx, describeCustomPageRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading WAF block page", err.Error())
		return
	}

	item := findWafBlockPage(pages, pageId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline so a later
	// unconditional State.Set cannot overwrite the removal.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("WAF block page %s not found, removing from state.", pageId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshWafBlockPageModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. The resource has no
// update API: every configurable attribute is RequiresReplace, so Terraform
// destroys and recreates the block page instead of calling this; the no-op
// body only persists the plan unchanged.
func (r *WafBlockPageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WafBlockPageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *WafBlockPageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WafBlockPageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pageId, err := strconv.ParseUint(state.Id.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid WAF block page id",
			fmt.Sprintf("the block page id must be a numeric value, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteBlockPageRequest := wafv20180125.NewDeleteBlockPageRequest()
	deleteBlockPageRequest.Id = fwHelper.Uint64(pageId)

	service := NewWafService(r.Client())

	if err := service.DeleteBlockPage(ctx, deleteBlockPageRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting WAF block page",
			fmt.Sprintf("DeleteBlockPage failed: %v", err),
		)

		return
	}
}

// refreshWafBlockPageModel copies the cloud-side values into the model during a
// Read refresh: the cloud truth is recorded and drift becomes visible.
// User-configurable attributes keep the previous value when the cloud omits
// them; the Computed-only page_id records the truthful refreshed value.
func refreshWafBlockPageModel(ctx context.Context, m *WafBlockPageResourceModel, item *wafv20180125.CustomPageItem) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.PageId = fwHelper.StringPointerValueOrNull(item.ID)
	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Status = fwHelper.Int64ValueFromUintOrPrev(item.Status, m.Status)
	m.ContentType = fwHelper.StringValueOrPrev(item.ContentType, m.ContentType)
	m.Html = fwHelper.StringValueOrPrev(item.Html, m.Html)
	m.Desc = fwHelper.StringValueOrPrevEmptyAsNull(item.Description, m.Desc)
	m.CustomHeaders = flattenWafBlockPageCustomHeaders(ctx, item.CustomHeaders, m.CustomHeaders, &diags)
	m.Tags = flattenWafBlockPageTags(ctx, item.TagInfos, m.Tags, &diags)

	return diags
}

// applyWafBlockPageReadBack merges the post-write read-back into the PLANNED
// model for Create. Terraform core requires the final state to equal the plan
// wherever the plan was KNOWN, so:
//   - a KNOWN planned value stays VERBATIM — never adopt a diverging cloud
//     value here, cloud drift surfaces through Read instead;
//   - an UNKNOWN planned value (Computed, or an Optional+Computed attribute the
//     user omitted at create) adopts the cloud value, resolved to a known
//     value or null — never persisted as unknown.
func applyWafBlockPageReadBack(ctx context.Context, m *WafBlockPageResourceModel, item *wafv20180125.CustomPageItem, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Desc.IsUnknown() {
		m.Desc = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.CustomHeaders.IsUnknown() {
		m.CustomHeaders = flattenWafBlockPageCustomHeaders(ctx, item.CustomHeaders, types.SetNull(types.ObjectType{AttrTypes: wafBlockPageCustomHeaderAttrTypes()}), diags)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenWafBlockPageTags(ctx, item.TagInfos, types.SetNull(types.ObjectType{AttrTypes: wafBlockPageTagAttrTypes()}), diags)
	}
}

// normalizeWafBlockPageComputedUnknowns rewrites unknown computed attributes to
// null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeWafBlockPageComputedUnknowns(m *WafBlockPageResourceModel) {
	if m.Desc.IsUnknown() {
		m.Desc = types.StringNull()
	}

	if m.CustomHeaders.IsUnknown() {
		m.CustomHeaders = types.SetNull(types.ObjectType{AttrTypes: wafBlockPageCustomHeaderAttrTypes()})
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: wafBlockPageTagAttrTypes()})
	}
}

// expandWafBlockPageCustomHeaders converts the `custom_headers` attribute into
// the SDK representation; an unset attribute yields nil (do not send the
// field).
func expandWafBlockPageCustomHeaders(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*wafv20180125.CustomHeader {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []WafBlockPageCustomHeaderModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*wafv20180125.CustomHeader, 0, len(models))
	for _, model := range models {
		item := &wafv20180125.CustomHeader{}
		item.Key = fwHelper.StringPointerFromValue(model.Key)
		item.Value = fwHelper.StringPointerFromValue(model.Value)
		item.Type = fwHelper.StringPointerFromValue(model.Type)

		items = append(items, item)
	}

	return items
}

// expandWafBlockPageTags converts the `tags` attribute into the SDK
// representation; an unset attribute yields nil (do not send the field).
func expandWafBlockPageTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*wafv20180125.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []WafBlockPageTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*wafv20180125.TagInfo, 0, len(models))
	for _, model := range models {
		item := &wafv20180125.TagInfo{}
		item.TagKey = fwHelper.StringPointerFromValue(model.TagKey)
		item.TagValue = fwHelper.StringPointerFromValue(model.TagValue)

		items = append(items, item)
	}

	return items
}

// flattenWafBlockPageCustomHeaders converts the cloud-side header list back
// into the `custom_headers` attribute. A cloud-omitted value keeps the previous
// one; an empty cloud list keeps null when the attribute was never configured,
// and is recorded as an empty set otherwise so drift stays visible.
func flattenWafBlockPageCustomHeaders(ctx context.Context, cloud []*wafv20180125.CustomHeader, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: wafBlockPageCustomHeaderAttrTypes()}

	if cloud == nil {
		return prev
	}

	models := make([]WafBlockPageCustomHeaderModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, WafBlockPageCustomHeaderModel{
			Key:   fwHelper.StringPointerValueOrNull(item.Key),
			Value: fwHelper.StringPointerValueOrNull(item.Value),
			Type:  fwHelper.StringPointerValueOrNull(item.Type),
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

// flattenWafBlockPageTags converts the cloud-side tag list back into the `tags`
// attribute. A cloud-omitted value keeps the previous one; an empty cloud list
// keeps null when the attribute was never configured, and is recorded as an
// empty set otherwise so drift stays visible.
func flattenWafBlockPageTags(ctx context.Context, cloud []*wafv20180125.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: wafBlockPageTagAttrTypes()}

	if cloud == nil {
		return prev
	}

	models := make([]WafBlockPageTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, WafBlockPageTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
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

// findWafBlockPage picks this resource's own item from the describe list by the
// custom page id.
func findWafBlockPage(pages []*wafv20180125.CustomPageItem, pageId string) *wafv20180125.CustomPageItem {
	for _, page := range pages {
		if page != nil && page.ID != nil && *page.ID == pageId {
			return page
		}
	}

	return nil
}
