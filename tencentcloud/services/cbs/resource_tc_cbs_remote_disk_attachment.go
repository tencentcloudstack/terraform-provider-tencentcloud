package cbs

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value. ResourceWithImportState is kept: attachments import by their
// composite id.
var (
	_ resource.ResourceWithConfigure   = &CbsRemoteDiskAttachmentResource{}
	_ resource.ResourceWithImportState = &CbsRemoteDiskAttachmentResource{}
)

// NewCbsRemoteDiskAttachmentResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCbsRemoteDiskAttachmentResource() resource.Resource {
	return &CbsRemoteDiskAttachmentResource{}
}

// CbsRemoteDiskAttachmentResource implements resource.Resource for
// tencentcloud_cbs_remote_disk_attachment.
//
// The attachment binds one remote SSD disk to a CVM instance. Bind and unbind
// are both synchronous: the write APIs only return a RequestId.
type CbsRemoteDiskAttachmentResource struct {
	fw.ResourceWithConfigure
}

// CbsRemoteDiskAttachmentResourceModel maps the schema attributes.
type CbsRemoteDiskAttachmentResourceModel struct {
	Id           types.String `tfsdk:"id"`
	InstanceId   types.String `tfsdk:"instance_id"`
	RemoteDiskId types.String `tfsdk:"remote_disk_id"`
}

func (r *CbsRemoteDiskAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cbs_remote_disk_attachment"
}

func (r *CbsRemoteDiskAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to attach a remote disk to a CBS instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `instance_id#remote_disk_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "CVM instance to which the single-replica SSD disk is to be attached.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"remote_disk_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the single-replica SSD disk.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create attaches the remote disk to the CVM instance.
func (r *CbsRemoteDiskAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CbsRemoteDiskAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := plan.InstanceId.ValueString()
	remoteDiskId := plan.RemoteDiskId.ValueString()
	if instanceId == "" || remoteDiskId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"Both instance_id and remote_disk_id are required.",
		)

		return
	}

	attachRemoteDisksRequest := cbsv20170312.NewAttachRemoteDisksRequest()
	attachRemoteDisksRequest.InstanceId = fwHelper.String(instanceId)
	attachRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	service := NewCbsService(r.Client())

	if err := service.AttachRemoteDisks(ctx, attachRemoteDisksRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error attaching CBS remote disk",
			fmt.Sprintf("AttachRemoteDisks failed: %v", err),
		)

		return
	}

	// Composite id - exactly the segments the unbind/describe APIs address,
	// joined parent-first (largest to smallest, matching the JSON resource_id
	// order).
	plan.Id = types.StringValue(fwHelper.IdFormat(instanceId, remoteDiskId))

	planned := plan
	normalizeCbsRemoteDiskAttachmentComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}
	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk attachment after create", err.Error())
		return
	}

	item := findCbsRemoteDiskAttachmentBinding(remoteDisks, instanceId, remoteDiskId)
	if item == nil {
		resp.Diagnostics.AddError(
			"CBS remote disk attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyCbsRemoteDiskAttachmentReadBack(&planned, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read refreshes the binding from the remote disk describe API.
func (r *CbsRemoteDiskAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CbsRemoteDiskAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	instanceId := parts[0]
	remoteDiskId := parts[1]

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	service := NewCbsService(r.Client())

	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk attachment", err.Error())
		return
	}

	item := findCbsRemoteDiskAttachmentBinding(remoteDisks, instanceId, remoteDiskId)

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CBS remote disk attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	refreshCbsRemoteDiskAttachmentModel(&state, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; if it is ever reached, it persists a
// null-normalized copy of the plan (a state can never hold an unknown value).
func (r *CbsRemoteDiskAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CbsRemoteDiskAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	normalizeCbsRemoteDiskAttachmentComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete detaches the remote disk from the CVM instance.
func (r *CbsRemoteDiskAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CbsRemoteDiskAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	instanceId := parts[0]
	remoteDiskId := parts[1]

	detachRemoteDisksRequest := cbsv20170312.NewDetachRemoteDisksRequest()
	detachRemoteDisksRequest.InstanceId = fwHelper.String(instanceId)
	detachRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	service := NewCbsService(r.Client())

	if err := service.DetachRemoteDisks(ctx, detachRemoteDisksRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error detaching CBS remote disk",
			fmt.Sprintf("DetachRemoteDisks failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `instance_id#remote_disk_id`, setting each segment attribute.
func (r *CbsRemoteDiskAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("instance_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("remote_disk_id"), parts[1])...)
}

// refreshCbsRemoteDiskAttachmentModel copies cloud-owned fields into the model.
// The Required locators keep the previous value when the cloud omits them.
func refreshCbsRemoteDiskAttachmentModel(m *CbsRemoteDiskAttachmentResourceModel, item *cbsv20170312.RemoteDiskDetail) {
	m.InstanceId = fwHelper.StringValueOrPrev(item.InstanceId, m.InstanceId)
	m.RemoteDiskId = fwHelper.StringValueOrPrev(item.RemoteDiskId, m.RemoteDiskId)
}

// applyCbsRemoteDiskAttachmentReadBack merges the post-bind read-back into the
// PLANNED model. Terraform core requires the final state to equal the plan
// wherever the plan was KNOWN, so known values (ids) stay verbatim and only
// the UNKNOWN Computed id adopts the read-back value.
func applyCbsRemoteDiskAttachmentReadBack(m *CbsRemoteDiskAttachmentResourceModel, item *cbsv20170312.RemoteDiskDetail) {
	if m.Id.IsUnknown() {
		m.Id = types.StringValue(fwHelper.IdFormat(fwHelper.StringOrEmpty(item.InstanceId), fwHelper.StringOrEmpty(item.RemoteDiskId)))
	}
}

// normalizeCbsRemoteDiskAttachmentComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeCbsRemoteDiskAttachmentComputedUnknowns(m *CbsRemoteDiskAttachmentResourceModel) {
	if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
}

// findCbsRemoteDiskAttachmentBinding picks this attachment's own entry from
// the remote disk describe response: both composite id segments must match.
func findCbsRemoteDiskAttachmentBinding(remoteDisks []*cbsv20170312.RemoteDiskDetail, instanceId string, remoteDiskId string) *cbsv20170312.RemoteDiskDetail {
	for _, disk := range remoteDisks {
		if disk == nil || disk.RemoteDiskId == nil || disk.InstanceId == nil {
			continue
		}

		if *disk.RemoteDiskId == remoteDiskId && *disk.InstanceId == instanceId {
			return disk
		}
	}

	return nil
}
