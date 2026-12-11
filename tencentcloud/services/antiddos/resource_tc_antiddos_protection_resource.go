package antiddos

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	antiddosv20250903 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20250903"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Operation modes of the ModifyProtectionResource API. The mode is decided by
// the lifecycle verb (bind on create, unbind on delete), never by the user, so
// it is not exposed as a schema attribute.
const (
	antiddosProtectionResourceModeAppend = "APPEND"
	antiddosProtectionResourceModeRemove = "REMOVE"
)

// Compile-time interface assertions. Only assert the extension interfaces; the
// base resource.Resource interface is checked implicitly by the factory return
// value.
var (
	_ resource.ResourceWithConfigure   = &AntiddosProtectionResourceResource{}
	_ resource.ResourceWithImportState = &AntiddosProtectionResourceResource{}
)

// NewAntiddosProtectionResourceResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAntiddosProtectionResourceResource() resource.Resource {
	return &AntiddosProtectionResourceResource{}
}

// AntiddosProtectionResourceResource implements resource.Resource for
// tencentcloud_antiddos_protection_resource.
type AntiddosProtectionResourceResource struct {
	fw.ResourceWithConfigure
}

// AntiddosProtectionResourceResourceModel maps the schema attributes.
type AntiddosProtectionResourceResourceModel struct {
	Id               types.String `tfsdk:"id"`
	ProtectionId     types.String `tfsdk:"protection_id"`
	Resource         types.String `tfsdk:"resource"`
	ConflictStrategy types.String `tfsdk:"conflict_strategy"`
}

func (r *AntiddosProtectionResourceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_antiddos_protection_resource"
}

func (r *AntiddosProtectionResourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the protection resource of an Anti-DDoS protection instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the protection resource, formatted as `protection_id#resource`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"protection_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the protection instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource": schema.StringAttribute{
				Required: true,
				Description: "Protection resource, which must use the six-part resource format. The formats are as follows: " +
					"Cloud Virtual Machine: `qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}`; " +
					"Lighthouse instance: `qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}`; " +
					"Load balancer: `qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}`; " +
					"Elastic IP: `qcs::cvm:${region}:uin/${uin}:eip/${AddressId}`; " +
					"Web Application Firewall: `qcs::waf:${region}:uin/${uin}:waf/${InstanceId}`; " +
					"EdgeOne domain: `qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}`; " +
					"EdgeOne Layer-4 proxy: `qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"conflict_strategy": schema.StringAttribute{
				Optional: true,
				Description: "Conflict strategy. Valid values: `REJECT` (reject this operation if any protection resource already belongs to another protection instance) " +
					"and `FORCE` (force adding a protection resource that already belongs to another protection instance to the current instance). Default value: `REJECT`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create binds the protection resource to the protection instance.
func (r *AntiddosProtectionResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AntiddosProtectionResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	protectionId := plan.ProtectionId.ValueString()
	protectionResource := plan.Resource.ValueString()
	if protectionId == "" || protectionResource == "" {
		resp.Diagnostics.AddError(
			"Missing protection resource identifiers",
			"Both protection_id and resource are required.",
		)

		return
	}

	modifyProtectionResourceRequest := antiddosv20250903.NewModifyProtectionResourceRequest()
	modifyProtectionResourceRequest.ProtectionId = fwHelper.String(protectionId)
	modifyProtectionResourceRequest.Mode = fwHelper.String(antiddosProtectionResourceModeAppend)
	modifyProtectionResourceRequest.Resources = []*string{fwHelper.String(protectionResource)}
	if !plan.ConflictStrategy.IsNull() && !plan.ConflictStrategy.IsUnknown() {
		modifyProtectionResourceRequest.ConflictStrategy = plan.ConflictStrategy.ValueStringPointer()
	}

	service := NewAntiddosService(r.Client())

	if err := service.ModifyProtectionResource(ctx, modifyProtectionResourceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error adding Anti-DDoS protection resource",
			fmt.Sprintf("ModifyProtectionResource failed: %v", err),
		)

		return
	}

	// The composite id holds exactly the segments the describe/unbind APIs
	// address, joined parent-first: protection_id#resource.
	plan.Id = types.StringValue(fwHelper.IdFormat(protectionId, protectionResource))

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeProtectionResourcesRequest := antiddosv20250903.NewDescribeProtectionResourcesRequest()
	describeProtectionResourcesRequest.ProtectionId = fwHelper.String(protectionId)

	resourceInfos, err := service.DescribeProtectionResources(ctx, describeProtectionResourcesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Anti-DDoS protection resource after create", err.Error())

		return
	}

	item := findAntiddosProtectionResource(resourceInfos, protectionResource)
	if item == nil {
		resp.Diagnostics.AddError(
			"Anti-DDoS protection resource not readable after create",
			fmt.Sprintf("protection resource %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	refreshAntiddosProtectionResourceModel(&plan, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Update is required by the resource.Resource interface. Every attribute is
// RequiresReplace, so Terraform destroys and recreates the binding instead of
// calling this; it only persists the plan unchanged. The no-op body is
// preferred over fw.WithNoUpdate so the doc generator resolves this file's
// Update (which calls no cloud API) instead of falling back to an unrelated
// resource's Update method.
func (r *AntiddosProtectionResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AntiddosProtectionResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the binding from the protection-instance-level describe API.
func (r *AntiddosProtectionResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AntiddosProtectionResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Anti-DDoS protection resource id",
			fmt.Sprintf("expected protection_id#resource: %v", err),
		)

		return
	}

	protectionId := parts[0]
	protectionResource := parts[1]

	state.ProtectionId = types.StringValue(protectionId)
	state.Resource = types.StringValue(protectionResource)

	describeProtectionResourcesRequest := antiddosv20250903.NewDescribeProtectionResourcesRequest()
	describeProtectionResourcesRequest.ProtectionId = fwHelper.String(protectionId)

	service := NewAntiddosService(r.Client())

	resourceInfos, err := service.DescribeProtectionResources(ctx, describeProtectionResourcesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Anti-DDoS protection resource", err.Error())

		return
	}

	item := findAntiddosProtectionResource(resourceInfos, protectionResource)

	// The protection resource is absent from the protection instance => the
	// binding is gone => drop it from state so Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Anti-DDoS protection resource %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)

		return
	}

	refreshAntiddosProtectionResourceModel(&state, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete unbinds the protection resource from the protection instance.
func (r *AntiddosProtectionResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AntiddosProtectionResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Anti-DDoS protection resource id",
			fmt.Sprintf("expected protection_id#resource: %v", err),
		)

		return
	}

	modifyProtectionResourceRequest := antiddosv20250903.NewModifyProtectionResourceRequest()
	modifyProtectionResourceRequest.ProtectionId = fwHelper.String(parts[0])
	modifyProtectionResourceRequest.Mode = fwHelper.String(antiddosProtectionResourceModeRemove)
	modifyProtectionResourceRequest.Resources = []*string{fwHelper.String(parts[1])}

	service := NewAntiddosService(r.Client())

	if err := service.ModifyProtectionResource(ctx, modifyProtectionResourceRequest); err != nil {
		// TODO(human): decide whether the API's "resource not bound" error code
		// should be treated as a successful delete (idempotent destroy). Generated
		// code surfaces every error code as-is.
		resp.Diagnostics.AddError(
			"Error removing Anti-DDoS protection resource",
			fmt.Sprintf("ModifyProtectionResource failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `protection_id#resource`, setting each segment attribute.
func (r *AntiddosProtectionResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Anti-DDoS protection resource id",
			fmt.Sprintf("expected protection_id#resource: %v", err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("protection_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource"), parts[1])...)
}

// refreshAntiddosProtectionResourceModel copies the cloud-owned resource
// identifier into the model. The user-configurable attributes keep their
// previous value when the cloud omits them.
func refreshAntiddosProtectionResourceModel(m *AntiddosProtectionResourceResourceModel, item *antiddosv20250903.ResourceInfo) {
	if item == nil {
		return
	}

	m.Resource = fwHelper.StringValueOrPrev(item.Resource, m.Resource)
}

// findAntiddosProtectionResource picks this binding out of the protection
// instance's resource list. The describe API is addressed by protection_id, so
// every returned entry already belongs to that instance: matching the resource
// identifier is enough (the API cannot filter by it).
func findAntiddosProtectionResource(resourceInfos []*antiddosv20250903.ResourceInfo, protectionResource string) *antiddosv20250903.ResourceInfo {
	for _, info := range resourceInfos {
		if info == nil || info.Resource == nil {
			continue
		}

		if *info.Resource == protectionResource {
			return info
		}
	}

	return nil
}
