package cbs

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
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
	AutoRenewFlag     types.String `tfsdk:"auto_renew_flag"`
	ProjectId         types.Int64  `tfsdk:"project_id"`
}

// cbsRemoteDiskPlacementAttrTypes returns the attribute types of the
// placement object.
func cbsRemoteDiskPlacementAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"zone":                 types.StringType,
		"cage_id":              types.StringType,
		"cdc_id":               types.StringType,
		"dedicated_cluster_id": types.StringType,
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
			// update API covers any of its fields, so the parent object forces
			// replacement as a whole.
			"placement": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Location of the instance. This parameter can be used to specify the availability zone and project that the instance belongs to. If the project is not specified, the disk is created under the default project.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"zone": schema.StringAttribute{
						Required:    true,
						Description: "The ID of the Availability Zone to which the cloud disk belongs. This parameter can be obtained from the Zone field in the returned values of DescribeZones.",
					},
					"cage_id": schema.StringAttribute{
						Optional:    true,
						Description: "CageId, which can be obtained via DescribeDiskStoragePool. as an input parameter, it operates on resources of the specified cage Id and can be empty. as an output parameter, it indicates the cage Id to which the resource belongs and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"cdc_id": schema.StringAttribute{
						Optional:    true,
						Description: "The exclusive cluster ID of the instance. can be obtained via DescribeDiskStoragePool. as an input parameter, it indicates operations on resources belonging to the designated CdcId exclusive cluster and can be empty. as an output parameter, it indicates the exclusive cluster ID of the resource and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"dedicated_cluster_id": schema.StringAttribute{
						Optional:    true,
						Description: "Dedicated cluster ID.",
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
						Description: "Auto-renewal flag. Valid values: `NOTIFY_AND_AUTO_RENEW`: notify on expiration and renew automatically; `NOTIFY_AND_MANUAL_RENEW`: notify on expiration without automatic renewal; `DISABLE_NOTIFY_AND_MANUAL_RENEW`: no notification and no automatic renewal. Default value: `NOTIFY_AND_MANUAL_RENEW`.",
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
			// AutoRenewFlag is only accepted by ModifyRemoteDiskAttributes, so
			// it is applied right after the create call when configured.
			"auto_renew_flag": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Auto-renewal flag of the cloud disk. Valid values: `NOTIFY_AND_AUTO_RENEW`: notify on expiration and renew automatically; `NOTIFY_AND_MANUAL_RENEW`: notify on expiration without automatic renewal; `DISABLE_NOTIFY_AND_MANUAL_RENEW`: no notification and no automatic renewal.",
			},
			// ProjectId is accepted by the create API through the placement
			// object and by ModifyRemoteDiskAttributes, so it can be updated in
			// place.
			"project_id": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Instance'S project ID, which can be obtained by DescribeProject. by default if left blank, it is 0, indicating the default project.",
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
	if placement != nil {
		placement.ProjectId = fwHelper.Uint64PointerFromValue(plan.ProjectId)
		createRemoteDisksRequest.Placement = placement
	}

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
	normalizeCbsRemoteDiskComputedUnknowns(&plan)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// AutoRenewFlag is accepted only by ModifyRemoteDiskAttributes: apply it
	// right after the create call when the practitioner configured it.
	if !plan.AutoRenewFlag.IsNull() && !plan.AutoRenewFlag.IsUnknown() {
		modifyRemoteDiskAttributesRequest := cbsv20170312.NewModifyRemoteDiskAttributesRequest()
		modifyRemoteDiskAttributesRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}
		modifyRemoteDiskAttributesRequest.AutoRenewFlag = fwHelper.StringPointerFromValue(plan.AutoRenewFlag)
		if err := service.ModifyRemoteDiskAttributes(ctx, modifyRemoteDiskAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CBS remote disk attributes after create",
				fmt.Sprintf("ModifyRemoteDiskAttributes failed: %v", err),
			)

			return
		}
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk after create", err.Error())
		return
	}

	item := findCbsRemoteDisk(remoteDisks, remoteDiskId)
	if item == nil {
		resp.Diagnostics.AddError(
			"CBS remote disk not readable after create",
			fmt.Sprintf("remote disk %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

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

	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk", err.Error())
		return
	}

	item := findCbsRemoteDisk(remoteDisks, remoteDiskId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays inline in Read.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CBS remote disk %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshCbsRemoteDiskModel(ctx, &state, item)...)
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

	service := NewCbsService(r.Client())

	// ModifyRemoteDiskAttributes is responsible for disk_name, project_id and
	// auto_renew_flag. A planned UNKNOWN value is not a change.
	if (!plan.DiskName.IsUnknown() && !plan.DiskName.Equal(state.DiskName)) ||
		(!plan.ProjectId.IsUnknown() && !plan.ProjectId.Equal(state.ProjectId)) ||
		(!plan.AutoRenewFlag.IsUnknown() && !plan.AutoRenewFlag.Equal(state.AutoRenewFlag)) {
		modifyRemoteDiskAttributesRequest := cbsv20170312.NewModifyRemoteDiskAttributesRequest()
		modifyRemoteDiskAttributesRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}
		modifyRemoteDiskAttributesRequest.DiskName = fwHelper.StringPointerFromValue(plan.DiskName)
		modifyRemoteDiskAttributesRequest.ProjectId = fwHelper.Uint64PointerFromValue(plan.ProjectId)
		modifyRemoteDiskAttributesRequest.AutoRenewFlag = fwHelper.StringPointerFromValue(plan.AutoRenewFlag)

		if err := service.ModifyRemoteDiskAttributes(ctx, modifyRemoteDiskAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CBS remote disk attributes",
				fmt.Sprintf("ModifyRemoteDiskAttributes failed: %v", err),
			)

			return
		}
	}

	// RenewRemoteDisk is responsible for disk_charge_prepaid.
	if !plan.DiskChargePrepaid.Equal(state.DiskChargePrepaid) {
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
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()
	describeRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CBS remote disk after update", err.Error())
		return
	}

	item := findCbsRemoteDisk(remoteDisks, remoteDiskId)
	if item == nil {
		resp.Diagnostics.AddError(
			"CBS remote disk not readable after update",
			fmt.Sprintf("remote disk %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	applyCbsRemoteDiskReadBack(ctx, &plan, item, &resp.Diagnostics)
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

	terminateRemoteDisksRequest := cbsv20170312.NewTerminateRemoteDisksRequest()
	terminateRemoteDisksRequest.RemoteDiskIds = []*string{fwHelper.String(remoteDiskId)}

	service := NewCbsService(r.Client())

	if err := service.TerminateRemoteDisks(ctx, terminateRemoteDisksRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CBS remote disk",
			fmt.Sprintf("TerminateRemoteDisks failed: %v", err),
		)

		return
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
	})
}

// refreshCbsRemoteDiskModel copies cloud-side fields into the model during
// Read (refresh / import): the cloud truth is recorded, drift becomes visible.
// disk_charge_prepaid is a purchase parameter that the describe API does not
// echo, so it keeps its stored value.
func refreshCbsRemoteDiskModel(ctx context.Context, m *CbsRemoteDiskResourceModel, item *cbsv20170312.RemoteDiskDetail) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.DiskChargeType = fwHelper.StringValueOrPrev(item.DiskChargeType, m.DiskChargeType)
	m.DiskSize = fwHelper.Int64ValueFromUintOrPrev(item.DiskSize, m.DiskSize)
	m.InstanceId = fwHelper.StringValueOrPrev(item.InstanceId, m.InstanceId)
	m.DiskName = fwHelper.StringValueOrPrev(item.RemoteDiskName, m.DiskName)
	m.AutoRenewFlag = fwHelper.StringValueOrPrev(item.RenewFlag, m.AutoRenewFlag)

	placement, placementDiags := flattenCbsRemoteDiskPlacement(ctx, item.Placement, m.Placement)
	diags.Append(placementDiags...)
	if !diags.HasError() {
		m.Placement = placement
	}
	if item.Placement != nil {
		m.ProjectId = fwHelper.Int64ValueFromUintOrPrev(item.Placement.ProjectId, m.ProjectId)
	}

	return diags
}

// applyCbsRemoteDiskReadBack merges the post-write read-back into the PLANNED
// model for Create and Update. Known planned values stay verbatim; only
// unknown planned values adopt the cloud value.
func applyCbsRemoteDiskReadBack(ctx context.Context, m *CbsRemoteDiskResourceModel, item *cbsv20170312.RemoteDiskDetail, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.DiskName.IsUnknown() {
		m.DiskName = fwHelper.StringPointerValueOrNull(item.RemoteDiskName)
	}

	if m.AutoRenewFlag.IsUnknown() {
		m.AutoRenewFlag = fwHelper.StringPointerValueOrNull(item.RenewFlag)
	}

	if m.ProjectId.IsUnknown() {
		if item.Placement != nil {
			m.ProjectId = fwHelper.Int64ValueFromUint(item.Placement.ProjectId)
		} else {
			m.ProjectId = types.Int64Null()
		}
	}
}

// normalizeCbsRemoteDiskComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeCbsRemoteDiskComputedUnknowns(m *CbsRemoteDiskResourceModel) {
	if m.DiskName.IsUnknown() {
		m.DiskName = types.StringNull()
	}

	if m.AutoRenewFlag.IsUnknown() {
		m.AutoRenewFlag = types.StringNull()
	}

	if m.ProjectId.IsUnknown() {
		m.ProjectId = types.Int64Null()
	}

	if m.DiskChargePrepaid.IsUnknown() {
		m.DiskChargePrepaid = types.ObjectNull(cbsRemoteDiskChargePrepaidAttrTypes())
	}
}

// findCbsRemoteDisk picks this resource's own item from the describe list.
func findCbsRemoteDisk(remoteDisks []*cbsv20170312.RemoteDiskDetail, remoteDiskId string) *cbsv20170312.RemoteDiskDetail {
	for _, d := range remoteDisks {
		if d != nil && d.RemoteDiskId != nil && *d.RemoteDiskId == remoteDiskId {
			return d
		}
	}

	return nil
}
