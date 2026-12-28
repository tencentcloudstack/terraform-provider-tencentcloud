package cbs

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &CbsRemoteDiskResource{}
	_ resource.ResourceWithImportState = &CbsRemoteDiskResource{}
)

// NewCbsRemoteDiskResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCbsRemoteDiskResource() resource.Resource {
	return &CbsRemoteDiskResource{}
}

// CbsRemoteDiskResource implements resource.Resource for
// tencentcloud_cbs_remote_disk. One resource manages exactly one remote disk:
// the create request always asks for a single disk (DiskCount = 1) and the
// first id of the returned RemoteDiskIdSet becomes the resource id.
type CbsRemoteDiskResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// CbsRemoteDiskPlacementModel maps the placement object attribute.
type CbsRemoteDiskPlacementModel struct {
	Zone               types.String `tfsdk:"zone"`
	CageId             types.String `tfsdk:"cage_id"`
	CdcId              types.String `tfsdk:"cdc_id"`
	DedicatedClusterId types.String `tfsdk:"dedicated_cluster_id"`
	ProjectId          types.Int64  `tfsdk:"project_id"`
}

// CbsRemoteDiskChargePrepaidModel maps the disk_charge_prepaid object
// attribute.
type CbsRemoteDiskChargePrepaidModel struct {
	Period              types.Int64  `tfsdk:"period"`
	CurInstanceDeadline types.String `tfsdk:"cur_instance_deadline"`
	RenewFlag           types.String `tfsdk:"renew_flag"`
}

// CbsRemoteDiskResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CbsRemoteDiskResourceModel struct {
	Id                types.String `tfsdk:"id"`
	DiskChargeType    types.String `tfsdk:"disk_charge_type"`
	DiskSize          types.Int64  `tfsdk:"disk_size"`
	InstanceId        types.String `tfsdk:"instance_id"`
	Placement         types.Object `tfsdk:"placement"`
	DiskChargePrepaid types.Object `tfsdk:"disk_charge_prepaid"`
	DiskName          types.String `tfsdk:"disk_name"`
}

// cbsRemoteDiskPlacementAttrTypes returns the attribute types of the
// placement object.
func cbsRemoteDiskPlacementAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"zone":                 types.StringType,
		"cage_id":              types.StringType,
		"cdc_id":               types.StringType,
		"dedicated_cluster_id": types.StringType,
		"project_id":           types.Int64Type,
	}
}

// cbsRemoteDiskChargePrepaidAttrTypes returns the attribute types of the
// disk_charge_prepaid object.
func cbsRemoteDiskChargePrepaidAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"period":                types.Int64Type,
		"cur_instance_deadline": types.StringType,
		"renew_flag":            types.StringType,
	}
}

func (r *CbsRemoteDiskResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cbs_remote_disk"
}

func (r *CbsRemoteDiskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a single CBS remote disk.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"disk_charge_type": schema.StringAttribute{
				Required:    true,
				Description: "Billing type of the remote disk. Valid values: `PREPAID`: prepaid, i.e. monthly or yearly subscription; `POSTPAID_BY_HOUR`: pay-as-you-go by hour.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"disk_size": schema.Int64Attribute{
				Required:    true,
				Description: "Size of the remote disk in GiB. Value range: [2000, 7000].",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the CVM instance to which the remote disk is to be attached.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The create API takes the placement as one required object and no
			// update API covers its location fields, so those leaves force
			// replacement individually. project_id is covered in place by
			// ModifyRemoteDiskAttributes, so it carries no replace modifier.
			"placement": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Location of the instance. This parameter can be used to specify the availability zone and project that the instance belongs to. If the project is not specified, the disk is created under the default project.",
				Attributes: map[string]schema.Attribute{
					"zone": schema.StringAttribute{
						Required:    true,
						Description: "The ID of the Availability Zone to which the cloud disk belongs. This parameter can be obtained from the Zone field in the returned values of DescribeZones.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"cage_id": schema.StringAttribute{
						Optional:    true,
						Description: "CageId, which can be obtained via DescribeDiskStoragePool. as an input parameter, it operates on resources of the specified cage Id and can be empty. as an output parameter, it indicates the cage Id to which the resource belongs and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"cdc_id": schema.StringAttribute{
						Optional:    true,
						Description: "The exclusive cluster ID of the instance. can be obtained via DescribeDiskStoragePool. as an input parameter, it indicates operations on resources belonging to the designated CdcId exclusive cluster and can be empty. as an output parameter, it indicates the exclusive cluster ID of the resource and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"dedicated_cluster_id": schema.StringAttribute{
						Optional:    true,
						Description: "Dedicated cluster ID.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"project_id": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Instance'S project ID, which can be obtained by DescribeProject. by default if left blank, it is 0, indicating the default project.",
					},
				},
			},
			// The prepaid purchase parameters are accepted by the create API
			// and by RenewRemoteDisk, so changes are applied in place through
			// RenewRemoteDisk instead of forcing replacement.
			"disk_charge_prepaid": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Prepaid mode, i.e. parameter settings for monthly or yearly subscription. This parameter specifies the purchase duration, whether to enable auto-renewal and other attributes of the remote disk. This parameter is required when creating a prepaid remote disk, and not required when creating a pay-as-you-go remote disk.",
				Attributes: map[string]schema.Attribute{
					"period": schema.Int64Attribute{
						Required:    true,
						Description: "Purchase duration of the remote disk, in months by default. Value range: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36.",
					},
					"cur_instance_deadline": schema.StringAttribute{
						Optional:    true,
						Description: "Specifies this parameter when the expiration time of the remote disk needs to be aligned with the attached instance. This parameter indicates the current expiration time of the instance. In this case, if Period is passed in, it indicates the renewal duration of the instance, and the remote disk is automatically renewed according to the expiration time aligned with the instance after renewal.",
					},
					"renew_flag": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Auto-renewal flag. Valid values: `NOTIFY_AND_AUTO_RENEW`: notify on expiration and renew automatically; `NOTIFY_AND_MANUAL_RENEW`: notify on expiration without automatic renewal; `DISABLE_NOTIFY_AND_MANUAL_RENEW`: no notification and no automatic renewal. Default value: `NOTIFY_AND_MANUAL_RENEW`.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			// DiskName is covered by ModifyRemoteDiskAttributes, so it carries
			// no replace modifier.
			"disk_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Display name of the remote disk.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CbsRemoteDiskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CbsRemoteDiskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createRemoteDisksRequest := cbsv20170312.NewCreateRemoteDisksRequest()
	createRemoteDisksRequest.DiskChargeType = fwHelper.StringPointerFromValue(plan.DiskChargeType)
	createRemoteDisksRequest.DiskSize = fwHelper.Uint64PointerFromValue(plan.DiskSize)
	createRemoteDisksRequest.InstanceId = fwHelper.StringPointerFromValue(plan.InstanceId)
	createRemoteDisksRequest.DiskName = fwHelper.StringPointerFromValue(plan.DiskName)
	// One resource manages exactly one remote disk.
	diskCount := uint64(1)
	createRemoteDisksRequest.DiskCount = &diskCount

	placement, placementDiags := expandCbsRemoteDiskPlacement(ctx, plan.Placement)
	resp.Diagnostics.Append(placementDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	createRemoteDisksRequest.Placement = placement

	chargePrepaid, chargePrepaidDiags := expandCbsRemoteDiskChargePrepaid(ctx, plan.DiskChargePrepaid)
	resp.Diagnostics.Append(chargePrepaidDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	createRemoteDisksRequest.DiskChargePrepaid = chargePrepaid

	service := NewCbsService(r.Client())

	remoteDiskId, err := service.CreateRemoteDisks(ctx, createRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CBS remote disk",
			fmt.Sprintf("CreateRemoteDisks failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if remoteDiskId == "" {
		resp.Diagnostics.AddError(
			"Error creating CBS remote disk",
			"CreateRemoteDisks returned an empty remote disk id.",
		)

		return
	}

	plan.Id = types.StringValue(remoteDiskId)

	planned := plan
	normalizeCbsRemoteDiskComputedUnknowns(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	remoteDisks, err := service.waitRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk after create", err.Error())
		return
	}

	if len(remoteDisks) == 0 || remoteDisks[0] == nil {
		resp.Diagnostics.AddError(
			"CBS remote disk not readable after create",
			fmt.Sprintf("remote disk %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	item := remoteDisks[0]
	applyCbsRemoteDiskReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CbsRemoteDiskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CbsRemoteDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	remoteDiskId := state.Id.ValueString()

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	service := NewCbsService(r.Client())

	remoteDisks, err := service.describeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline in Read.
	if len(remoteDisks) == 0 || remoteDisks[0] == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CBS remote disk %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshCbsRemoteDiskModel(ctx, &state, remoteDisks[0])...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CbsRemoteDiskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CbsRemoteDiskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CbsRemoteDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	remoteDiskId := state.Id.ValueString()
	plan.Id = state.Id

	if plan.DiskChargePrepaid.IsNull() && !state.DiskChargePrepaid.IsNull() {
		resp.Diagnostics.AddError(
			"Invalid CBS remote disk update",
			"disk_charge_prepaid cannot be removed after the resource has been created.",
		)

		return
	}

	service := NewCbsService(r.Client())

	planPlacement := cbsRemoteDiskPlacementModel(ctx, plan.Placement, &resp.Diagnostics)
	statePlacement := cbsRemoteDiskPlacementModel(ctx, state.Placement, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// ModifyRemoteDiskAttributes is responsible for disk_name and
	// placement.project_id. A planned UNKNOWN value is not a change.
	if (!plan.DiskName.IsUnknown() && !plan.DiskName.Equal(state.DiskName)) ||
		(!planPlacement.ProjectId.IsUnknown() && !planPlacement.ProjectId.Equal(statePlacement.ProjectId)) {
		modifyRemoteDiskAttributesRequest := cbsv20170312.NewModifyRemoteDiskAttributesRequest()
		modifyRemoteDiskAttributesRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}
		modifyRemoteDiskAttributesRequest.DiskName = fwHelper.StringPointerFromValue(plan.DiskName)
		modifyRemoteDiskAttributesRequest.ProjectId = fwHelper.Uint64PointerFromValue(planPlacement.ProjectId)

		if err := service.ModifyRemoteDiskAttributes(ctx, modifyRemoteDiskAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CBS remote disk attributes",
				fmt.Sprintf("ModifyRemoteDiskAttributes failed: %v", err),
			)

			return
		}
	}

	// RenewRemoteDisk is responsible for disk_charge_prepaid.
	renewed := false
	if cbsRemoteDiskChargePrepaidChanged(ctx, plan.DiskChargePrepaid, state.DiskChargePrepaid, &resp.Diagnostics) {
		chargePrepaid, chargePrepaidDiags := expandCbsRemoteDiskChargePrepaid(ctx, plan.DiskChargePrepaid)
		resp.Diagnostics.Append(chargePrepaidDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		renewRemoteDiskRequest := cbsv20170312.NewRenewRemoteDiskRequest()
		renewRemoteDiskRequest.RemoteDiskId = fwHelper.String(remoteDiskId)
		renewRemoteDiskRequest.DiskChargePrepaid = chargePrepaid

		if err := service.RenewRemoteDisk(ctx, renewRemoteDiskRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error renewing CBS remote disk",
				fmt.Sprintf("RenewRemoteDisk failed: %v", err),
			)

			return
		}

		renewed = true
	}

	if renewed {
		// Persist the renewed parameters before reading back so a failed read
		// does not make the next apply renew the disk a second time.
		persisted := plan
		normalizeCbsRemoteDiskComputedUnknowns(ctx, &persisted, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	remoteDisks, err := service.describeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk after update", err.Error())
		return
	}

	if len(remoteDisks) == 0 || remoteDisks[0] == nil {
		resp.Diagnostics.AddError(
			"CBS remote disk not readable after update",
			fmt.Sprintf("remote disk %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	applyCbsRemoteDiskReadBack(ctx, &plan, remoteDisks[0], &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CbsRemoteDiskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CbsRemoteDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	remoteDiskId := state.Id.ValueString()

	service := NewCbsService(r.Client())

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	remoteDisks, err := service.describeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk before delete", err.Error())
		return
	}

	// The disk is already gone: nothing left to delete.
	if len(remoteDisks) == 0 || remoteDisks[0] == nil {
		return
	}

	item := remoteDisks[0]
	remoteDiskState := ""
	if item.RemoteDiskState != nil {
		remoteDiskState = *item.RemoteDiskState
	}

	if remoteDiskState != CBS_STORAGE_STATUS_UNATTACHED && remoteDiskState != CBS_STORAGE_STATUS_TORECYCLE {
		instanceId := state.InstanceId
		if item.InstanceId != nil && *item.InstanceId != "" {
			instanceId = types.StringValue(*item.InstanceId)
		}

		if instanceId.IsNull() || instanceId.IsUnknown() || instanceId.ValueString() == "" {
			resp.Diagnostics.AddError(
				"Error detaching CBS remote disk",
				fmt.Sprintf("remote disk %s is attached but instance_id is empty", remoteDiskId),
			)

			return
		}

		detachRemoteDisksRequest := cbsv20170312.NewDetachRemoteDisksRequest()
		detachRemoteDisksRequest.InstanceId = fwHelper.StringPointerFromValue(instanceId)
		detachRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

		if err := service.DetachRemoteDisks(ctx, detachRemoteDisksRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error detaching CBS remote disk",
				fmt.Sprintf("DetachRemoteDisks failed: %v", err),
			)

			return
		}

		if err := service.waitRemoteDiskUnattached(ctx, describeRemoteDisksRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for CBS remote disk to detach",
				fmt.Sprintf("remote disk %s did not reach UNATTACHED state: %v", remoteDiskId, err),
			)

			return
		}
	}

	terminateRemoteDisk := func() bool {
		terminateRemoteDisksRequest := cbsv20170312.NewTerminateRemoteDisksRequest()
		terminateRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

		if err := service.TerminateRemoteDisks(ctx, terminateRemoteDisksRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error deleting CBS remote disk",
				fmt.Sprintf("TerminateRemoteDisks failed: %v", err),
			)

			return false
		}

		return true
	}

	if state.DiskChargeType.ValueString() == CBS_CHARGE_TYPE_PREPAID {
		if remoteDiskState != CBS_STORAGE_STATUS_TORECYCLE {
			if !terminateRemoteDisk() {
				return
			}

			if err := service.waitRemoteDiskRecycled(ctx, describeRemoteDisksRequest); err != nil {
				resp.Diagnostics.AddError(
					"Error waiting for CBS remote disk to recycle",
					fmt.Sprintf("remote disk %s did not reach TORECYCLE state: %v", remoteDiskId, err),
				)

				return
			}
		}

		if !terminateRemoteDisk() {
			return
		}
	} else {
		if !terminateRemoteDisk() {
			return
		}
	}
}

// expandCbsRemoteDiskPlacement converts the placement object into the SDK
// request form. A null/unknown object is transmitted as "absent".
func expandCbsRemoteDiskPlacement(ctx context.Context, object types.Object) (*cbsv20170312.Placement, diag.Diagnostics) {
	if object.IsNull() || object.IsUnknown() {
		return nil, nil
	}

	var model CbsRemoteDiskPlacementModel
	diags := object.As(ctx, &model, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, diags
	}

	return &cbsv20170312.Placement{
		Zone:               fwHelper.StringPointerFromValue(model.Zone),
		CageId:             fwHelper.StringPointerFromValue(model.CageId),
		CdcId:              fwHelper.StringPointerFromValue(model.CdcId),
		DedicatedClusterId: fwHelper.StringPointerFromValue(model.DedicatedClusterId),
		ProjectId:          fwHelper.Uint64PointerFromValue(model.ProjectId),
	}, diags
}

// expandCbsRemoteDiskChargePrepaid converts the disk_charge_prepaid object
// into the SDK request form. A null/unknown object is transmitted as "absent".
func expandCbsRemoteDiskChargePrepaid(ctx context.Context, object types.Object) (*cbsv20170312.RemoteDiskChargePrepaid, diag.Diagnostics) {
	if object.IsNull() || object.IsUnknown() {
		return nil, nil
	}

	var model CbsRemoteDiskChargePrepaidModel
	diags := object.As(ctx, &model, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, diags
	}

	return &cbsv20170312.RemoteDiskChargePrepaid{
		Period:              fwHelper.Uint64PointerFromValue(model.Period),
		CurInstanceDeadline: fwHelper.StringPointerFromValue(model.CurInstanceDeadline),
		RenewFlag:           fwHelper.StringPointerFromValue(model.RenewFlag),
	}, diags
}

// flattenCbsRemoteDiskPlacement converts the cloud-side placement into the
// framework object form during Read. Omitted configuration yields null leaves
// so an untouched configuration never triggers a replacement of the parent
// object.
func flattenCbsRemoteDiskPlacement(ctx context.Context, item *cbsv20170312.Placement, prev types.Object) (types.Object, diag.Diagnostics) {
	if item == nil {
		return prev, nil
	}

	var prevModel CbsRemoteDiskPlacementModel
	prevModel.Zone = types.StringNull()
	prevModel.CageId = types.StringNull()
	prevModel.CdcId = types.StringNull()
	prevModel.DedicatedClusterId = types.StringNull()
	prevModel.ProjectId = types.Int64Null()
	if !prev.IsNull() && !prev.IsUnknown() {
		diags := prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return prev, diags
		}
	}

	return types.ObjectValue(cbsRemoteDiskPlacementAttrTypes(), map[string]attr.Value{
		"zone":                 fwHelper.StringValueOrPrevEmptyAsNull(item.Zone, prevModel.Zone),
		"cage_id":              fwHelper.StringValueOrPrevEmptyAsNull(item.CageId, prevModel.CageId),
		"cdc_id":               fwHelper.StringValueOrPrevEmptyAsNull(item.CdcId, prevModel.CdcId),
		"dedicated_cluster_id": fwHelper.StringValueOrPrevEmptyAsNull(item.DedicatedClusterId, prevModel.DedicatedClusterId),
		"project_id":           fwHelper.Int64ValueFromUintOrPrev(item.ProjectId, prevModel.ProjectId),
	})
}

// refreshCbsRemoteDiskModel copies cloud-side fields into the model during
// Read (refresh / import): the cloud truth is recorded, drift becomes visible.
// disk_charge_prepaid is a purchase parameter that the describe API does not
// echo in full, so only renew_flag is refreshed from RemoteDiskDetail.RenewFlag
// while period and cur_instance_deadline keep their stored values (period
// defaults to 1 and cur_instance_deadline is null right after import).
func refreshCbsRemoteDiskModel(ctx context.Context, m *CbsRemoteDiskResourceModel, item *cbsv20170312.RemoteDiskDetail) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.DiskChargeType = fwHelper.StringValueOrPrev(item.DiskChargeType, m.DiskChargeType)
	m.DiskSize = fwHelper.Int64ValueFromUintOrPrev(item.DiskSize, m.DiskSize)
	m.InstanceId = fwHelper.StringValueOrPrevEmptyAsNull(item.InstanceId, m.InstanceId)
	m.DiskName = fwHelper.StringValueOrPrev(item.RemoteDiskName, m.DiskName)

	placement, placementDiags := flattenCbsRemoteDiskPlacement(ctx, item.Placement, m.Placement)
	diags.Append(placementDiags...)
	if !diags.HasError() {
		m.Placement = placement
	}

	m.DiskChargePrepaid = refreshCbsRemoteDiskChargePrepaid(ctx, item.DiskChargeType, item.RenewFlag, m.DiskChargePrepaid, &diags)

	return diags
}

// refreshCbsRemoteDiskChargePrepaid backfills renew_flag from the cloud while
// preserving the purchase-only fields (period, cur_instance_deadline). Right
// after import the previous object is absent, so period defaults to 1 and only
// renew_flag is taken from the cloud.
func refreshCbsRemoteDiskChargePrepaid(ctx context.Context, diskChargeType *string, renewFlag *string, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cbsRemoteDiskChargePrepaidAttrTypes()
	isPrepaid := diskChargeType != nil && *diskChargeType == CBS_CHARGE_TYPE_PREPAID
	if prev.IsNull() || prev.IsUnknown() {
		if !isPrepaid {
			return types.ObjectNull(attrTypes)
		}

		return types.ObjectValueMust(attrTypes, map[string]attr.Value{
			"period":                types.Int64Value(1),
			"cur_instance_deadline": types.StringNull(),
			"renew_flag":            fwHelper.StringPointerValueOrNull(renewFlag),
		})
	}

	var model CbsRemoteDiskChargePrepaidModel
	diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return prev
	}

	if isPrepaid && renewFlag != nil {
		model.RenewFlag = fwHelper.StringPointerValueOrNull(renewFlag)
	}

	if model.Period.IsNull() || model.Period.IsUnknown() {
		model.Period = types.Int64Value(1)
	}

	object, objectDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return prev
	}

	return object
}

// cbsRemoteDiskChargePrepaidChanged reports whether disk_charge_prepaid has a
// change that should call RenewRemoteDisk. A null state period (legacy state
// imported before the default period was backfilled) is hydrated by the first
// apply instead of triggering a renewal; later period changes renew the disk.
func cbsRemoteDiskChargePrepaidChanged(ctx context.Context, plan, state types.Object, diags *diag.Diagnostics) bool {
	if plan.IsNull() {
		return false
	}
	if state.IsNull() || state.IsUnknown() {
		return true
	}

	var planModel, stateModel CbsRemoteDiskChargePrepaidModel
	diags.Append(plan.As(ctx, &planModel, basetypes.ObjectAsOptions{})...)
	diags.Append(state.As(ctx, &stateModel, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return false
	}

	if !planModel.RenewFlag.IsUnknown() && !planModel.RenewFlag.Equal(stateModel.RenewFlag) {
		return true
	}

	if !planModel.CurInstanceDeadline.IsUnknown() && !planModel.CurInstanceDeadline.Equal(stateModel.CurInstanceDeadline) {
		return true
	}

	if planModel.Period.IsUnknown() || stateModel.Period.IsNull() || stateModel.Period.IsUnknown() {
		return false
	}

	return !planModel.Period.Equal(stateModel.Period)
}

// applyCbsRemoteDiskReadBack merges the post-write read-back into the PLANNED
// model for Create and Update. Known planned values stay verbatim; unknown
// planned values adopt the cloud value or are normalized to null.
func applyCbsRemoteDiskReadBack(ctx context.Context, m *CbsRemoteDiskResourceModel, item *cbsv20170312.RemoteDiskDetail, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.DiskName.IsUnknown() {
		m.DiskName = fwHelper.StringPointerValueOrNull(item.RemoteDiskName)
	}

	m.DiskChargePrepaid = normalizeCbsRemoteDiskChargePrepaidUnknowns(ctx, m.DiskChargePrepaid, fwHelper.StringPointerValueOrNull(item.RenewFlag), diags)

	placementProjectId := types.Int64Null()
	if item.Placement != nil {
		placementProjectId = fwHelper.Int64ValueFromUint(item.Placement.ProjectId)
	}
	m.Placement = normalizeCbsRemoteDiskPlacementProjectId(ctx, m.Placement, placementProjectId, diags)
}

// normalizeCbsRemoteDiskComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeCbsRemoteDiskComputedUnknowns(ctx context.Context, m *CbsRemoteDiskResourceModel, diags *diag.Diagnostics) {
	if m.DiskName.IsUnknown() {
		m.DiskName = types.StringNull()
	}

	m.DiskChargePrepaid = normalizeCbsRemoteDiskChargePrepaidUnknowns(ctx, m.DiskChargePrepaid, types.StringNull(), diags)
	m.Placement = normalizeCbsRemoteDiskPlacementProjectId(ctx, m.Placement, types.Int64Null(), diags)
}

// normalizeCbsRemoteDiskChargePrepaidUnknowns resolves unknown leaves of the
// disk_charge_prepaid object. An absent or wholly unknown object becomes null;
// renew_flag falls back to fallbackRenewFlag (the cloud value on read-back, or
// null before the read-back).
func normalizeCbsRemoteDiskChargePrepaidUnknowns(ctx context.Context, value types.Object, fallbackRenewFlag types.String, diags *diag.Diagnostics) types.Object {
	attrTypes := cbsRemoteDiskChargePrepaidAttrTypes()
	if value.IsNull() || value.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}

	var chargePrepaid CbsRemoteDiskChargePrepaidModel
	diags.Append(value.As(ctx, &chargePrepaid, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return value
	}

	changed := false
	if chargePrepaid.Period.IsUnknown() {
		chargePrepaid.Period = types.Int64Null()
		changed = true
	}
	if chargePrepaid.CurInstanceDeadline.IsUnknown() {
		chargePrepaid.CurInstanceDeadline = types.StringNull()
		changed = true
	}
	if chargePrepaid.RenewFlag.IsUnknown() {
		chargePrepaid.RenewFlag = fallbackRenewFlag
		changed = true
	}
	if !changed {
		return value
	}

	object, objectDiags := types.ObjectValueFrom(ctx, attrTypes, chargePrepaid)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return value
	}

	return object
}

// normalizeCbsRemoteDiskPlacementProjectId resolves an unknown project_id leaf
// in the placement object to fallbackProjectId, leaving other placements
// untouched.
func normalizeCbsRemoteDiskPlacementProjectId(ctx context.Context, value types.Object, fallbackProjectId types.Int64, diags *diag.Diagnostics) types.Object {
	if value.IsNull() || value.IsUnknown() {
		return value
	}

	placement := cbsRemoteDiskPlacementModel(ctx, value, diags)
	if diags.HasError() || !placement.ProjectId.IsUnknown() {
		return value
	}

	placement.ProjectId = fallbackProjectId
	object, objectDiags := types.ObjectValueFrom(ctx, cbsRemoteDiskPlacementAttrTypes(), placement)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return value
	}

	return object
}

// cbsRemoteDiskPlacementModel decodes the placement object into its model.
func cbsRemoteDiskPlacementModel(ctx context.Context, object types.Object, diags *diag.Diagnostics) CbsRemoteDiskPlacementModel {
	model := CbsRemoteDiskPlacementModel{
		Zone:               types.StringNull(),
		CageId:             types.StringNull(),
		CdcId:              types.StringNull(),
		DedicatedClusterId: types.StringNull(),
		ProjectId:          types.Int64Null(),
	}
	if object.IsNull() || object.IsUnknown() {
		return model
	}

	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)

	return model
}
