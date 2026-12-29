package cetcd

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &CetcdEtcdSnapshotResource{}
	_ resource.ResourceWithImportState = &CetcdEtcdSnapshotResource{}
)

// NewCetcdEtcdSnapshotResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCetcdEtcdSnapshotResource() resource.Resource {
	return &CetcdEtcdSnapshotResource{}
}

// CetcdEtcdSnapshotResource implements resource.Resource for
// tencentcloud_cetcd_etcd_snapshot.
type CetcdEtcdSnapshotResource struct {
	fw.ResourceWithConfigure
}

// CetcdEtcdSnapshotResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CetcdEtcdSnapshotResourceModel struct {
	Id           types.String `tfsdk:"id"`
	InstanceId   types.String `tfsdk:"instance_id"`
	SnapshotName types.String `tfsdk:"snapshot_name"`
	User         types.String `tfsdk:"user"`
	Password     types.String `tfsdk:"password"`
	Size         types.Int64  `tfsdk:"size"`
}

func (r *CetcdEtcdSnapshotResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_etcd_snapshot"
}

func (r *CetcdEtcdSnapshotResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to create a snapshot of an etcd instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, composed of instance id and snapshot name in the format `instance_id#snapshot_name`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Etcd instance id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"snapshot_name": schema.StringAttribute{
				Required:    true,
				Description: "Etcd snapshot name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"user": schema.StringAttribute{
				Optional:    true,
				Description: "Backup user name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Backup password.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"size": schema.Int64Attribute{
				Computed:    true,
				Description: "Snapshot size.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CetcdEtcdSnapshotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CetcdEtcdSnapshotResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createEtcdSnapshotRequest := cetcdv20220325.NewCreateEtcdSnapshotRequest()
	createEtcdSnapshotRequest.InstanceId = fwHelper.StringPointerFromValue(plan.InstanceId)
	createEtcdSnapshotRequest.SnapshotName = fwHelper.StringPointerFromValue(plan.SnapshotName)
	createEtcdSnapshotRequest.User = fwHelper.StringPointerFromValue(plan.User)
	createEtcdSnapshotRequest.Password = fwHelper.StringPointerFromValue(plan.Password)

	service := NewCetcdService(r.Client())

	if err := service.CreateEtcdSnapshot(ctx, createEtcdSnapshotRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error creating etcd snapshot",
			fmt.Sprintf("CreateEtcdSnapshot failed: %v", err),
		)

		return
	}

	// The create API returns no id of its own: the snapshot is addressed by
	// the instance id together with the snapshot name (resource_id
	// InstanceId#SnapshotName, parent first).
	if plan.InstanceId.ValueString() == "" || plan.SnapshotName.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Error creating etcd snapshot",
			"CreateEtcdSnapshot requires both the instance id and the snapshot name to build the resource id.",
		)

		return
	}

	plan.Id = types.StringValue(fwHelper.IdFormat(plan.InstanceId.ValueString(), plan.SnapshotName.ValueString()))

	time.Sleep(3 * time.Second)
	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values. Two copies: `plan` is normalized (unknown -> null) and
	// persisted below ONLY to leave a destroyable resource in state on a
	// partial failure; the final state is written from `planned` after
	// applyCetcdEtcdSnapshotReadBack fills the unknowns from the read-back.
	planned := plan
	normalizeCetcdEtcdSnapshotComputedUnknowns(&plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEtcdSnapshotsRequest := cetcdv20220325.NewDescribeEtcdSnapshotsRequest()
	describeEtcdSnapshotsRequest.InstanceId = fwHelper.String(plan.InstanceId.ValueString())
	snapshots, err := service.DescribeEtcdSnapshots(ctx, describeEtcdSnapshotsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd snapshot after create", err.Error())
		return
	}

	item := findCetcdEtcdSnapshot(snapshots, plan.SnapshotName.ValueString())
	if item == nil {
		resp.Diagnostics.AddError(
			"Etcd snapshot not readable after create",
			fmt.Sprintf("snapshot %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyCetcdEtcdSnapshotReadBack(&planned, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CetcdEtcdSnapshotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CetcdEtcdSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, snapshotName, err := parseCetcdEtcdSnapshotId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	describeEtcdSnapshotsRequest := cetcdv20220325.NewDescribeEtcdSnapshotsRequest()
	describeEtcdSnapshotsRequest.InstanceId = fwHelper.String(instanceId)

	service := NewCetcdService(r.Client())

	snapshots, err := service.DescribeEtcdSnapshots(ctx, describeEtcdSnapshotsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd snapshot", err.Error())
		return
	}

	item := findCetcdEtcdSnapshot(snapshots, snapshotName)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays INLINE in Read: a
	// later unconditional State.Set would overwrite the removal.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Etcd snapshot %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshCetcdEtcdSnapshotModel(&state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The cloud exposes no update API for
// etcd snapshots, so every configurable attribute carries a replace plan
// modifier and this method never calls a write API.
func (r *CetcdEtcdSnapshotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CetcdEtcdSnapshotResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CetcdEtcdSnapshotResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CetcdEtcdSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, snapshotName, err := parseCetcdEtcdSnapshotId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	deleteEtcdSnapshotRequest := cetcdv20220325.NewDeleteEtcdSnapshotRequest()
	deleteEtcdSnapshotRequest.InstanceId = fwHelper.String(instanceId)
	deleteEtcdSnapshotRequest.SnapshotName = fwHelper.String(snapshotName)

	service := NewCetcdService(r.Client())

	if err := service.DeleteEtcdSnapshot(ctx, deleteEtcdSnapshotRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting etcd snapshot",
			fmt.Sprintf("DeleteEtcdSnapshot failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// instance_id#snapshot_name.
func (r *CetcdEtcdSnapshotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("instance_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("snapshot_name"), parts[1])...)
}

// parseCetcdEtcdSnapshotId splits the composite state id into the instance id
// and the snapshot name.
func parseCetcdEtcdSnapshotId(id string) (instanceId string, snapshotName string, err error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		return "", "", err
	}

	return parts[0], parts[1], nil
}

// refreshCetcdEtcdSnapshotModel copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes
// visible. It is NEVER called from the apply path — Create uses
// applyCetcdEtcdSnapshotReadBack.
//
// instance_id / snapshot_name / user / password are plain Optional or
// Required attributes with a replace modifier, so Read never refreshes them
// (a cloud value in state would replace the resource on every plan).
func refreshCetcdEtcdSnapshotModel(m *CetcdEtcdSnapshotResourceModel, item *cetcdv20220325.EtcdSnapshot) diag.Diagnostics {
	if item == nil {
		return nil
	}

	m.Size = fwHelper.Int64ValueFromUint(item.Size)

	return nil
}

// applyCetcdEtcdSnapshotReadBack merges the post-write read-back into the
// PLANNED model for Create. A KNOWN planned value stays VERBATIM; an UNKNOWN
// planned value (Computed) adopts the cloud value and is always resolved to a
// known value or null.
func applyCetcdEtcdSnapshotReadBack(m *CetcdEtcdSnapshotResourceModel, item *cetcdv20220325.EtcdSnapshot) {
	if item == nil {
		return
	}

	if m.Size.IsUnknown() {
		m.Size = fwHelper.Int64ValueFromUint(item.Size)
	}
}

// normalizeCetcdEtcdSnapshotComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeCetcdEtcdSnapshotComputedUnknowns(m *CetcdEtcdSnapshotResourceModel) {
	if m.Size.IsUnknown() {
		m.Size = types.Int64Null()
	}
}

// findCetcdEtcdSnapshot picks this resource's own item from the describe list
// of one instance (the describe API is addressed by instance id only).
func findCetcdEtcdSnapshot(snapshots []*cetcdv20220325.EtcdSnapshot, snapshotName string) *cetcdv20220325.EtcdSnapshot {
	for _, s := range snapshots {
		if s.Name != nil && *s.Name == snapshotName {
			return s
		}
	}

	return nil
}
