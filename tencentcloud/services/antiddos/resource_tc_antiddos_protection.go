package antiddos

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	antiddosv20250903 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20250903"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AntiddosProtectionResource{}
	_ resource.ResourceWithImportState = &AntiddosProtectionResource{}
)

// NewAntiddosProtectionResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAntiddosProtectionResource() resource.Resource {
	return &AntiddosProtectionResource{}
}

// AntiddosProtectionResource implements resource.Resource for
// tencentcloud_antiddos_protection.
type AntiddosProtectionResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AntiddosProtectionTagModel maps one element of the `tags` attribute.
type AntiddosProtectionTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AntiddosProtectionResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the struct fields in the same order as the schema.
type AntiddosProtectionResourceModel struct {
	Id              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	ProtectionLevel types.String `tfsdk:"protection_level"`
	Tags            types.List   `tfsdk:"tags"`
}

func (r *AntiddosProtectionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_antiddos_protection"
}

func (r *AntiddosProtectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an Anti-DDoS protection instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the protection instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Protection instance name. Input limit: The protection instance name can contain up to 60 characters and must be unique under the same root account.",
			},
			"protection_level": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Protection level of the protection instance. Valid values: `advanced`: Advanced protection; `ultimate`: Ultimate protection, available only when the current root account has subscribed to any protection capacity add-on. Available protection levels vary by subscription plan, and the types of protected resources and protection capacity that can be connected also vary accordingly. For details, see DDoS Protection Capacity Description.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Tag. It is used for permission control and cost allocation of protection instances. You need to first create the corresponding tag in the Tag Console before you can pass in the tag key and tag value here.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.",
						},
					},
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *AntiddosProtectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AntiddosProtectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createProtectionRequest := antiddosv20250903.NewCreateProtectionRequest()
	createProtectionRequest.Name = plan.Name.ValueStringPointer()

	if !plan.ProtectionLevel.IsNull() && !plan.ProtectionLevel.IsUnknown() {
		createProtectionRequest.ProtectionLevel = plan.ProtectionLevel.ValueStringPointer()
	}

	createProtectionRequest.Tags = expandAntiddosProtectionTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAntiddosService(r.Client())

	protectionId, err := service.CreateProtection(ctx, createProtectionRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating Anti-DDoS protection instance",
			fmt.Sprintf("CreateProtection failed: %v", err),
		)

		return
	}

	if protectionId == "" {
		resp.Diagnostics.AddError(
			"Error creating Anti-DDoS protection instance",
			"CreateProtection returned an empty protection id.",
		)

		return
	}

	plan.Id = types.StringValue(protectionId)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeProtectionsRequest := antiddosv20250903.NewDescribeProtectionsRequest()
	describeProtectionsRequest.Filters = []*antiddosv20250903.ProtectionFilter{
		{
			Name:   fwHelper.String("ProtectionId"),
			Values: []*string{fwHelper.String(protectionId)},
		},
	}

	// Asynchronous processing on the business side, with a 5-second wait.
	time.Sleep(5 * time.Second)
	protections, err := service.DescribeProtections(ctx, describeProtectionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Anti-DDoS protection instance after create", err.Error())
		return
	}

	item := findAntiddosProtection(protections, protectionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"Anti-DDoS protection instance not readable after create",
			fmt.Sprintf("protection instance %s was created but cannot be read back", protectionId),
		)

		return
	}

	resp.Diagnostics.Append(refreshAntiddosProtectionModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AntiddosProtectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AntiddosProtectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	protectionId := state.Id.ValueString()

	describeProtectionsRequest := antiddosv20250903.NewDescribeProtectionsRequest()
	describeProtectionsRequest.Filters = []*antiddosv20250903.ProtectionFilter{
		{
			Name:   fwHelper.String("ProtectionId"),
			Values: []*string{fwHelper.String(protectionId)},
		},
	}

	service := NewAntiddosService(r.Client())

	protections, err := service.DescribeProtections(ctx, describeProtectionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Anti-DDoS protection instance", err.Error())
		return
	}

	item := findAntiddosProtection(protections, protectionId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline: a shared
	// refresh helper would overwrite the removal with its later State.Set.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Anti-DDoS protection instance %s not found, removing from state.", protectionId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAntiddosProtectionModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Only `name` is covered by
// ModifyProtection; every other attribute is RequiresReplace.
func (r *AntiddosProtectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AntiddosProtectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AntiddosProtectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	protectionId := state.Id.ValueString()

	service := NewAntiddosService(r.Client())

	// A plan that differs from the state only in attributes covered by
	// replacement never reaches Update; the guard keeps the write API from
	// being called for a no-change request.
	if !plan.Name.Equal(state.Name) {
		modifyProtectionRequest := antiddosv20250903.NewModifyProtectionRequest()
		modifyProtectionRequest.ProtectionId = fwHelper.String(protectionId)

		if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
			modifyProtectionRequest.Name = plan.Name.ValueStringPointer()
		}

		if err := service.ModifyProtection(ctx, modifyProtectionRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating Anti-DDoS protection instance",
				fmt.Sprintf("ModifyProtection failed: %v", err),
			)

			return
		}
	}

	describeProtectionsRequest := antiddosv20250903.NewDescribeProtectionsRequest()
	describeProtectionsRequest.Filters = []*antiddosv20250903.ProtectionFilter{
		{
			Name:   fwHelper.String("ProtectionId"),
			Values: []*string{fwHelper.String(protectionId)},
		},
	}

	protections, err := service.DescribeProtections(ctx, describeProtectionsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Anti-DDoS protection instance after update", err.Error())
		return
	}

	item := findAntiddosProtection(protections, protectionId)
	if item == nil {
		resp.Diagnostics.AddError(
			"Anti-DDoS protection instance not readable after update",
			fmt.Sprintf("protection instance %s was updated but cannot be read back", protectionId),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(refreshAntiddosProtectionModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AntiddosProtectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AntiddosProtectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	protectionId := state.Id.ValueString()

	deleteProtectionRequest := antiddosv20250903.NewDeleteProtectionRequest()
	deleteProtectionRequest.ProtectionId = fwHelper.String(protectionId)

	service := NewAntiddosService(r.Client())

	if err := service.DeleteProtection(ctx, deleteProtectionRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting Anti-DDoS protection instance",
			fmt.Sprintf("DeleteProtection failed: %v", err),
		)

		return
	}
}

// refreshAntiddosProtectionModel copies cloud-owned fields into the model.
// User-configurable attributes keep their previous value when the cloud omits
// them, so the post-apply consistency check never sees "was <value>, but now
// null".
//
// `protection_level` is Optional + Computed precisely so it CAN be refreshed:
// recording the cloud value is what makes `terraform import` converge (without
// it the state holds null while the config holds e.g. `advanced`, and the
// RequiresReplace modifier then plans a destroy/recreate of a live instance).
// With Computed in place, a configuration that omits the attribute keeps the
// refreshed value instead of planning null.
func refreshAntiddosProtectionModel(ctx context.Context, m *AntiddosProtectionResourceModel, item *antiddosv20250903.ProtectionInfo) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.ProtectionLevel = fwHelper.StringValueOrPrev(item.ProtectionLevel, m.ProtectionLevel)
	m.Tags = flattenAntiddosProtectionTags(ctx, item.Tags, m.Tags, &diags)

	return diags
}

// antiddosProtectionTagAttrTypes mirrors the attribute types of one `tags`
// element.
func antiddosProtectionTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// expandAntiddosProtectionTags converts the `tags` attribute into the SDK
// representation; an unset attribute yields nil (do not send the field).
func expandAntiddosProtectionTags(ctx context.Context, tags types.List, diags *diag.Diagnostics) []*antiddosv20250903.TagInfo {
	if tags.IsNull() || tags.IsUnknown() {
		return nil
	}

	elements := make([]AntiddosProtectionTagModel, 0, len(tags.Elements()))
	diags.Append(tags.ElementsAs(ctx, &elements, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*antiddosv20250903.TagInfo, 0, len(elements))
	for i := range elements {
		result = append(result, &antiddosv20250903.TagInfo{
			TagKey:   elements[i].TagKey.ValueStringPointer(),
			TagValue: elements[i].TagValue.ValueStringPointer(),
		})
	}

	return result
}

// flattenAntiddosProtectionTags converts the cloud-side tag list back into the
// `tags` attribute. A cloud-omitted value keeps the previous one; an empty cloud
// list keeps null when the attribute was never configured, and is recorded as an
// empty list otherwise so the drift stays visible.
func flattenAntiddosProtectionTags(ctx context.Context, tags []*antiddosv20250903.TagInfo, prev types.List, diags *diag.Diagnostics) types.List {
	elementType := types.ObjectType{AttrTypes: antiddosProtectionTagAttrTypes()}

	if tags == nil {
		return prev
	}

	values := make([]attr.Value, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		tagKey := types.StringNull()
		if tag.TagKey != nil {
			tagKey = types.StringValue(*tag.TagKey)
		}

		tagValue := types.StringNull()
		if tag.TagValue != nil {
			tagValue = types.StringValue(*tag.TagValue)
		}

		objectValue, objectDiags := types.ObjectValue(antiddosProtectionTagAttrTypes(), map[string]attr.Value{
			"tag_key":   tagKey,
			"tag_value": tagValue,
		})
		diags.Append(objectDiags...)
		if diags.HasError() {
			return prev
		}

		values = append(values, objectValue)
	}

	if len(values) == 0 && prev.IsNull() {
		return types.ListNull(elementType)
	}

	listValue, listDiags := types.ListValue(elementType, values)
	diags.Append(listDiags...)
	if diags.HasError() {
		return prev
	}

	return listValue
}

// findAntiddosProtection picks this resource's own item from a describe list.
func findAntiddosProtection(protections []*antiddosv20250903.ProtectionInfo, protectionId string) *antiddosv20250903.ProtectionInfo {
	for _, protection := range protections {
		if protection != nil && protection.ProtectionId != nil && *protection.ProtectionId == protectionId {
			return protection
		}
	}

	return nil
}
