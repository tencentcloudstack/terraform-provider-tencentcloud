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

// Compile-time interface assertions.
var (
	_ resource.ResourceWithConfigure   = &WafResponsePageResource{}
	_ resource.ResourceWithImportState = &WafResponsePageResource{}
)

// NewWafResponsePageResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewWafResponsePageResource() resource.Resource {
	return &WafResponsePageResource{}
}

// WafResponsePageResource implements resource.Resource for
// tencentcloud_waf_response_page.
type WafResponsePageResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// WafResponsePageResourceModel maps the schema attributes.
type WafResponsePageResourceModel struct {
	Id            types.String `tfsdk:"id"`
	PageId        types.Int64  `tfsdk:"page_id"`
	Name          types.String `tfsdk:"name"`
	Status        types.Int64  `tfsdk:"status"`
	ContentType   types.String `tfsdk:"content_type"`
	Html          types.String `tfsdk:"html"`
	CustomHeaders types.Set    `tfsdk:"custom_headers"`
	Desc          types.String `tfsdk:"desc"`
	Tags          types.Set    `tfsdk:"tags"`
}

// WafResponsePageCustomHeaderModel maps one element of the `custom_headers`
// set, which mirrors the CustomHeader structure of the SDK.
type WafResponsePageCustomHeaderModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
	Type  types.String `tfsdk:"type"`
}

// WafResponsePageTagModel maps one element of the `tags` set, which mirrors
// the TagInfo structure of the SDK.
type WafResponsePageTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// wafResponsePageCustomHeaderAttributes declares the element fields of the
// `custom_headers` set.
var wafResponsePageCustomHeaderAttributes = map[string]schema.Attribute{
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
		Description: "Custom header type. Valid values: `default` (built-in), `custom` (custom).",
	},
}

// wafResponsePageTagAttributes declares the element fields of the `tags` set.
var wafResponsePageTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Optional:    true,
		Description: "Tag key.",
	},
	"tag_value": schema.StringAttribute{
		Optional:    true,
		Description: "Tag value.",
	},
}

// wafResponsePageCustomHeaderAttrTypes mirrors the value types of the
// `custom_headers` element object.
func wafResponsePageCustomHeaderAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
		"type":  types.StringType,
	}
}

// wafResponsePageTagAttrTypes mirrors the value types of the `tags` element
// object.
func wafResponsePageTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

func (r *WafResponsePageResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_waf_response_page"
}

func (r *WafResponsePageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a WAF response page.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, which is the string form of `page_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"page_id": schema.Int64Attribute{
				Computed:    true,
				Description: "ID of the response page assigned by the cloud on creation.",
			},
			// The create API has no companion modify API in scope, so every
			// configurable attribute carries a replace modifier: a change
			// replaces the page (delete then create).
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name to display. The length cannot exceed 30 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.Int64Attribute{
				Required:    true,
				Description: "HTTP status code. Valid values: 5XX.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"content_type": schema.StringAttribute{
				Required:    true,
				Description: "Content-Type returned by HTTP. Valid values: `application/json`, `application/html`, `text/html`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"html": schema.StringAttribute{
				Required:    true,
				Description: "HTML code of the custom page. The length cannot exceed 10240 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"custom_headers": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Custom header information.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: wafResponsePageCustomHeaderAttributes,
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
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
				NestedObject: schema.NestedAttributeObject{
					Attributes: wafResponsePageTagAttributes,
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *WafResponsePageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WafResponsePageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	addResponsePageRequest := wafv20180125.NewAddResponsePageRequest()
	addResponsePageRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	addResponsePageRequest.Status = fwHelper.Uint64PointerFromValue(plan.Status)
	addResponsePageRequest.ContentType = fwHelper.StringPointerFromValue(plan.ContentType)
	addResponsePageRequest.Html = fwHelper.StringPointerFromValue(plan.Html)
	addResponsePageRequest.CustomHeaders = expandWafResponsePageCustomHeaders(ctx, plan.CustomHeaders, &resp.Diagnostics)
	addResponsePageRequest.Desc = fwHelper.StringPointerFromValue(plan.Desc)
	addResponsePageRequest.Tags = expandWafResponsePageTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// The `Id` request field is left empty on purpose: the API documents it as
	// the record id used only when editing an existing page, and the page id
	// is generated by the cloud on creation.

	service := NewWafService(r.Client())

	pageId, err := service.AddResponsePage(ctx, addResponsePageRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating WAF response page",
			fmt.Sprintf("AddResponsePage failed: %v", err),
		)
		return
	}

	// Never write an empty id into state.
	if pageId == 0 {
		resp.Diagnostics.AddError(
			"Error creating WAF response page",
			"AddResponsePage returned an empty page id.",
		)
		return
	}

	plan.Id = types.StringValue(strconv.FormatUint(pageId, 10))
	plan.PageId = types.Int64Value(int64(pageId))

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	planned := plan
	normalizeWafResponsePageComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCustomPageRequest := wafv20180125.NewDescribeCustomPageRequest()
	pages, err := service.DescribeCustomPage(ctx, describeCustomPageRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading WAF response page after create",
			fmt.Sprintf("DescribeCustomPage failed: %v", err),
		)
		return
	}

	item := findWafResponsePage(pages, plan.Id.ValueString())
	if item == nil {
		resp.Diagnostics.AddError(
			"WAF response page not readable after create",
			fmt.Sprintf("response page %s was created but cannot be read back", plan.Id.ValueString()),
		)
		return
	}

	applyWafResponsePageReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and the post-apply state refresh.
func (r *WafResponsePageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WafResponsePageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pageId := state.Id.ValueString()

	describeCustomPageRequest := wafv20180125.NewDescribeCustomPageRequest()
	service := NewWafService(r.Client())

	pages, err := service.DescribeCustomPage(ctx, describeCustomPageRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading WAF response page",
			fmt.Sprintf("DescribeCustomPage failed: %v", err),
		)
		return
	}

	item := findWafResponsePage(pages, pageId)
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("WAF response page %s not found, removing from state.", pageId),
		)
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshWafResponsePageModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Every configurable attribute is
// RequiresReplace and the create API is the only write API in scope, so
// Terraform replaces the resource instead of calling this; it only persists
// the plan unchanged.
func (r *WafResponsePageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WafResponsePageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *WafResponsePageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WafResponsePageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pageId, err := strconv.ParseUint(state.Id.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid WAF response page id",
			fmt.Sprintf("expected a numeric page id: %v", err),
		)
		return
	}

	deleteResponsePageRequest := wafv20180125.NewDeleteResponsePageRequest()
	deleteResponsePageRequest.Id = &pageId

	service := NewWafService(r.Client())

	if err := service.DeleteResponsePage(ctx, deleteResponsePageRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting WAF response page",
			fmt.Sprintf("DeleteResponsePage failed: %v", err),
		)
		return
	}
}

// refreshWafResponsePageModel copies the cloud values into the model for READ
// (refresh / import). It is never called from the apply path.
func refreshWafResponsePageModel(ctx context.Context, m *WafResponsePageResourceModel, item *wafv20180125.CustomPageItem) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	if item.ID != nil && *item.ID != "" {
		m.Id = types.StringValue(*item.ID)
		if parsed, err := strconv.ParseInt(*item.ID, 10, 64); err == nil {
			m.PageId = types.Int64Value(parsed)
		}
	}

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Status = fwHelper.Int64ValueFromUintOrPrev(item.Status, m.Status)
	m.ContentType = fwHelper.StringValueOrPrev(item.ContentType, m.ContentType)
	m.Html = fwHelper.StringValueOrPrev(item.Html, m.Html)
	m.Desc = fwHelper.StringValueOrPrev(item.Description, m.Desc)
	m.CustomHeaders = flattenWafResponsePageCustomHeaders(ctx, item.CustomHeaders, m.CustomHeaders, &diags)
	m.Tags = flattenWafResponsePageTags(ctx, item.TagInfos, m.Tags, &diags)

	return diags
}

// applyWafResponsePageReadBack merges the post-write read-back into the
// planned model for Create. Known planned values stay verbatim; unknown
// planned values adopt the cloud value.
func applyWafResponsePageReadBack(ctx context.Context, m *WafResponsePageResourceModel, item *wafv20180125.CustomPageItem, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Desc.IsUnknown() {
		m.Desc = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.CustomHeaders.IsUnknown() {
		m.CustomHeaders = flattenWafResponsePageCustomHeaders(ctx, item.CustomHeaders, m.CustomHeaders, diags)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenWafResponsePageTags(ctx, item.TagInfos, m.Tags, diags)
	}
}

// normalizeWafResponsePageComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with cloud-side values.
func normalizeWafResponsePageComputedUnknowns(m *WafResponsePageResourceModel) {
	if m.Desc.IsUnknown() {
		m.Desc = types.StringNull()
	}

	if m.CustomHeaders.IsUnknown() {
		m.CustomHeaders = types.SetNull(types.ObjectType{AttrTypes: wafResponsePageCustomHeaderAttrTypes()})
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: wafResponsePageTagAttrTypes()})
	}
}

// expandWafResponsePageCustomHeaders converts the `custom_headers` set into
// the SDK custom header list.
func expandWafResponsePageCustomHeaders(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*wafv20180125.CustomHeader {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []WafResponsePageCustomHeaderModel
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

// expandWafResponsePageTags converts the `tags` set into the SDK tag list.
func expandWafResponsePageTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*wafv20180125.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []WafResponsePageTagModel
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

// flattenWafResponsePageCustomHeaders converts the cloud custom header list
// into the `custom_headers` set, keeping the previous value when the field is
// omitted and recording null when both sides are empty.
func flattenWafResponsePageCustomHeaders(ctx context.Context, cloud []*wafv20180125.CustomHeader, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: wafResponsePageCustomHeaderAttrTypes()}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if cloud == nil {
		if prevUnset {
			return types.SetNull(elemType)
		}
		return prev
	}

	models := make([]WafResponsePageCustomHeaderModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}
		models = append(models, WafResponsePageCustomHeaderModel{
			Key:   fwHelper.StringPointerValueOrNull(item.Key),
			Value: fwHelper.StringPointerValueOrNull(item.Value),
			Type:  fwHelper.StringPointerValueOrNull(item.Type),
		})
	}

	if len(models) == 0 && prevUnset {
		return types.SetNull(elemType)
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// flattenWafResponsePageTags converts the cloud tag list into the `tags` set,
// keeping the previous value when the field is omitted and recording null when
// both sides are empty.
func flattenWafResponsePageTags(ctx context.Context, cloud []*wafv20180125.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: wafResponsePageTagAttrTypes()}
	prevUnset := prev.IsNull() || prev.IsUnknown()

	if cloud == nil {
		if prevUnset {
			return types.SetNull(elemType)
		}
		return prev
	}

	models := make([]WafResponsePageTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}
		models = append(models, WafResponsePageTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	if len(models) == 0 && prevUnset {
		return types.SetNull(elemType)
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// findWafResponsePage picks this resource's own item from the describe list.
func findWafResponsePage(pages []*wafv20180125.CustomPageItem, pageId string) *wafv20180125.CustomPageItem {
	for _, page := range pages {
		if page != nil && page.ID != nil && *page.ID == pageId {
			return page
		}
	}

	return nil
}
