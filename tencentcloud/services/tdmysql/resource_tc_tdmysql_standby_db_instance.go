// The framework managed resource tencentcloud_tdmysql_standby_db_instance
// manages a TDSQL Boundless (tdmysql) standby (disaster recovery) database
// instance, generated against the tdmysql v20211122 SDK.
package tdmysql

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tdmysqlv20211122 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tdmysql/v20211122"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &TdmysqlStandbyDbInstanceResource{}
	_ resource.ResourceWithImportState = &TdmysqlStandbyDbInstanceResource{}
)

// NewTdmysqlStandbyDbInstanceResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTdmysqlStandbyDbInstanceResource() resource.Resource {
	return &TdmysqlStandbyDbInstanceResource{}
}

// TdmysqlStandbyDbInstanceResource implements resource.Resource for
// tencentcloud_tdmysql_standby_db_instance.
type TdmysqlStandbyDbInstanceResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// TdmysqlStandbyDbInstanceResourceModel maps the schema attributes; each
// attribute appears exactly once.
type TdmysqlStandbyDbInstanceResourceModel struct {
	Id                    types.String           `tfsdk:"id"`
	Timeouts              resourcetimeouts.Value `tfsdk:"timeouts"`
	PrimaryInstanceId     types.String           `tfsdk:"primary_instance_id"`
	Zone                  types.String           `tfsdk:"zone"`
	VpcId                 types.String           `tfsdk:"vpc_id"`
	SubnetId              types.String           `tfsdk:"subnet_id"`
	SpecCode              types.String           `tfsdk:"spec_code"`
	Disk                  types.Int64            `tfsdk:"disk"`
	StorageNodeNum        types.Int64            `tfsdk:"storage_node_num"`
	Replications          types.Int64            `tfsdk:"replications"`
	FullReplications      types.Int64            `tfsdk:"full_replications"`
	InstanceName          types.String           `tfsdk:"instance_name"`
	TimeUnit              types.String           `tfsdk:"time_unit"`
	TimeSpan              types.Int64            `tfsdk:"time_span"`
	StorageNodeCpu        types.Int64            `tfsdk:"storage_node_cpu"`
	StorageNodeMem        types.Int64            `tfsdk:"storage_node_mem"`
	PayMode               types.String           `tfsdk:"pay_mode"`
	Vport                 types.Int64            `tfsdk:"vport"`
	Zones                 types.List             `tfsdk:"zones"`
	AutoVoucher           types.Bool             `tfsdk:"auto_voucher"`
	VoucherIds            types.List             `tfsdk:"voucher_ids"`
	InstanceType          types.String           `tfsdk:"instance_type"`
	StorageType           types.String           `tfsdk:"storage_type"`
	ResourceTags          types.List             `tfsdk:"resource_tags"`
	PrimaryInstanceRegion types.String           `tfsdk:"primary_instance_region"`
	InstanceMode          types.String           `tfsdk:"instance_mode"`
	Password              types.String           `tfsdk:"password"`
	SecurityGroupIds      types.Set              `tfsdk:"security_group_ids"`
	VipReleaseDelay       types.Int64            `tfsdk:"vip_release_delay"`
	Vip                   types.String           `tfsdk:"vip"`
	AZMode                types.Int64            `tfsdk:"az_mode"`
}

// TdmysqlStandbyResourceTagModel maps one element of resource_tags.
type TdmysqlStandbyResourceTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

func (r *TdmysqlStandbyDbInstanceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tdmysql_standby_db_instance"
}

func (r *TdmysqlStandbyDbInstanceResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TDSQL Boundless standby database instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"primary_instance_id": schema.StringAttribute{
				Required:    true,
				Description: "Primary instance id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"zone": schema.StringAttribute{
				Required:    true,
				Description: "Zone where the standby instance is created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "VPC id of the instance.",
			},
			"subnet_id": schema.StringAttribute{
				Required:    true,
				Description: "Subnet id of the instance.",
			},
			"spec_code": schema.StringAttribute{
				Required:    true,
				Description: "Purchase spec code. Updated in place through the ModifyDBInstance API.",
			},
			"disk": schema.Int64Attribute{
				Required:    true,
				Description: "Disk capacity of storage nodes, in GB. Updated in place through the ModifyDBInstance API.",
			},
			"storage_node_num": schema.Int64Attribute{
				Required:    true,
				Description: "Number of storage nodes. Updated in place through the ExpandInstance API.",
			},
			"replications": schema.Int64Attribute{
				Required:    true,
				Description: "Number of storage node replicas, up to 5, must be an odd number.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"full_replications": schema.Int64Attribute{
				Optional:    true,
				Description: "Number of full-featured replicas. Updated in place through the ExpandInstance API.",
			},
			"instance_name": schema.StringAttribute{
				Optional:    true,
				Description: "Instance name, 1-60 characters, Chinese/English letters, digits, - and _ allowed. Updated in place through the ModifyInstanceName API.",
			},
			"time_unit": schema.StringAttribute{
				Optional:    true,
				Description: "Time unit of the purchase period: y (year), m (month), d (day).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"time_span": schema.Int64Attribute{
				Optional:    true,
				Description: "Size of the purchase period.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"storage_node_cpu": schema.Int64Attribute{
				Optional:    true,
				Description: "CPU cores of storage nodes. Updated in place through the ModifyDBInstance API.",
			},
			"storage_node_mem": schema.Int64Attribute{
				Optional:    true,
				Description: "Memory size of storage nodes. Updated in place through the ModifyDBInstance API.",
			},
			"pay_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Payment mode: 0 for post-paid, 1 for pre-paid.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"vport": schema.Int64Attribute{
				Optional:    true,
				Description: "Custom port. Updated in place through the ModifyDBInstanceVPort API.",
			},
			"zones": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of availability zones for multi-AZ deployment, Zones[0] is the primary availability zone. Updated in place through the ExpandInstance API.",
			},
			"auto_voucher": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to use vouchers automatically.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"voucher_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of voucher ids.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"instance_type": schema.StringAttribute{
				Optional:    true,
				Description: "Instance architecture type, supported since 19.0.0, e.g. `hybrid`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"storage_type": schema.StringAttribute{
				Optional:    true,
				Description: "Disk type: CLOUD_HSSD (enhanced SSD), CLOUD_TCS (local SSD). Updated in place through the ModifyDBInstance API.",
			},
			"resource_tags": schema.ListNestedAttribute{
				Optional:    true,
				Description: "List of tag key-value pairs.",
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
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"primary_instance_region": schema.StringAttribute{
				Optional:    true,
				Description: "Region of the primary instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Instance mode: normal (standard) or enhanced.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Password of the dbaadmin account.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"security_group_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of security group ids to bind. Updated in place through the ModifyDBInstanceSecurityGroups API.",
			},
			// vip_release_delay / vip are update-only inputs of ModifyInstanceNetwork:
			// a change of either triggers the network API together with vpc_id / subnet_id.
			"vip_release_delay": schema.Int64Attribute{
				Optional:    true,
				Description: "VIP retention duration in hours, ranging from 0 to 168; 0 means immediate release with a one-minute release delay. If this parameter is not passed, the VIP is released by default after 24 hours.",
			},
			"vip": schema.StringAttribute{
				Optional:    true,
				Description: "Specify the vip to change; if left empty, a random vip is used.",
			},
			"az_mode": schema.Int64Attribute{
				Optional:    true,
				Description: "Availability zone mode, 1: single availability zone, 3: multi availability zone primary AZ mode. Updated in place through the ExpandInstance API.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tdmysqlStandbyDbInstanceTimeoutsBlock(ctx),
		},
	}
}

// defaultTdmysqlStandbyDbInstanceAsyncTimeout is the built-in maximum
// duration to wait for an async standby instance task when the user does
// not override it through the `timeouts` block.
const defaultTdmysqlStandbyDbInstanceAsyncTimeout = 30 * time.Minute

// tdmysqlStandbyDbInstanceTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module (create, update and
// delete all wait for async tasks; see extension_tdmysql.go status values).
func tdmysqlStandbyDbInstanceTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous update task. Default is `30m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous deletion task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
		return nested
	}

	return block
}

// expandTdmysqlStandbyResourceTags converts the planned resource_tags list
// into the SDK request slice.
func expandTdmysqlStandbyResourceTags(ctx context.Context, list types.List, diags *diag.Diagnostics) []*tdmysqlv20211122.ResourceTag {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}

	var models []TdmysqlStandbyResourceTagModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	tags := make([]*tdmysqlv20211122.ResourceTag, 0, len(models))
	for _, m := range models {
		tags = append(tags, &tdmysqlv20211122.ResourceTag{
			TagKey:   fwHelper.StringPointerFromValue(m.TagKey),
			TagValue: fwHelper.StringPointerFromValue(m.TagValue),
		})
	}

	return tags
}

// flattenTdmysqlStandbyResourceTags converts the cloud-side tag slice into
// the model list; a cloud-omitted value keeps the previous one (drift
// defence for a user-configurable collection).
func flattenTdmysqlStandbyResourceTags(ctx context.Context, tags []*tdmysqlv20211122.ResourceTag, prev types.List, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return prev
	}

	attrTypes := map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
	elems := make([]attr.Value, 0, len(tags))
	for _, tag := range tags {
		elems = append(elems, types.ObjectValueMust(attrTypes, map[string]attr.Value{
			"tag_key":   fwHelper.StringPointerValueOrNull(tag.TagKey),
			"tag_value": fwHelper.StringPointerValueOrNull(tag.TagValue),
		}))
	}

	return types.ListValueMust(types.ObjectType{AttrTypes: attrTypes}, elems)
}

// Create handles `terraform apply` for new resources.
func (r *TdmysqlStandbyDbInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TdmysqlStandbyDbInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createStandbyDbInstanceRequest := tdmysqlv20211122.NewCreateStandbyDBInstanceRequest()
	createStandbyDbInstanceRequest.PrimaryInstanceId = fwHelper.StringPointerFromValue(plan.PrimaryInstanceId)
	createStandbyDbInstanceRequest.Zone = fwHelper.StringPointerFromValue(plan.Zone)
	createStandbyDbInstanceRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	createStandbyDbInstanceRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	createStandbyDbInstanceRequest.SpecCode = fwHelper.StringPointerFromValue(plan.SpecCode)
	createStandbyDbInstanceRequest.Disk = fwHelper.Int64PointerFromValue(plan.Disk)
	createStandbyDbInstanceRequest.StorageNodeNum = fwHelper.Int64PointerFromValue(plan.StorageNodeNum)
	createStandbyDbInstanceRequest.Replications = fwHelper.Int64PointerFromValue(plan.Replications)
	createStandbyDbInstanceRequest.FullReplications = fwHelper.Int64PointerFromValue(plan.FullReplications)
	createStandbyDbInstanceRequest.InstanceName = fwHelper.StringPointerFromValue(plan.InstanceName)
	createStandbyDbInstanceRequest.TimeUnit = fwHelper.StringPointerFromValue(plan.TimeUnit)
	createStandbyDbInstanceRequest.TimeSpan = fwHelper.Int64PointerFromValue(plan.TimeSpan)
	createStandbyDbInstanceRequest.StorageNodeCpu = fwHelper.Int64PointerFromValue(plan.StorageNodeCpu)
	createStandbyDbInstanceRequest.StorageNodeMem = fwHelper.Int64PointerFromValue(plan.StorageNodeMem)
	createStandbyDbInstanceRequest.PayMode = fwHelper.StringPointerFromValue(plan.PayMode)
	createStandbyDbInstanceRequest.Vport = fwHelper.Int64PointerFromValue(plan.Vport)
	createStandbyDbInstanceRequest.Zones = fwHelper.PointersFromList[string](ctx, plan.Zones, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	createStandbyDbInstanceRequest.AutoVoucher = fwHelper.BoolPointerFromValue(plan.AutoVoucher)
	createStandbyDbInstanceRequest.VoucherIds = fwHelper.PointersFromList[string](ctx, plan.VoucherIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	createStandbyDbInstanceRequest.InstanceType = fwHelper.StringPointerFromValue(plan.InstanceType)
	createStandbyDbInstanceRequest.StorageType = fwHelper.StringPointerFromValue(plan.StorageType)
	createStandbyDbInstanceRequest.ResourceTags = expandTdmysqlStandbyResourceTags(ctx, plan.ResourceTags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	createStandbyDbInstanceRequest.PrimaryInstanceRegion = fwHelper.StringPointerFromValue(plan.PrimaryInstanceRegion)
	createStandbyDbInstanceRequest.InstanceMode = fwHelper.StringPointerFromValue(plan.InstanceMode)
	createStandbyDbInstanceRequest.Password = fwHelper.StringPointerFromValue(plan.Password)
	createStandbyDbInstanceRequest.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, plan.SecurityGroupIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTdmysqlService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTdmysqlStandbyDbInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, flowId, err := service.CreateStandbyDBInstance(ctx, createStandbyDbInstanceRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TDSQL Boundless standby db instance",
			fmt.Sprintf("CreateStandbyDBInstance failed: %v", err),
		)

		return
	}

	if instanceId == "" {
		resp.Diagnostics.AddError(
			"Error creating TDSQL Boundless standby db instance",
			"CreateStandbyDBInstance returned an empty instance id.",
		)

		return
	}

	// Persist the identity before waiting so a partial failure still leaves
	// a destroyable resource in state.
	plan.Id = types.StringValue(instanceId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitTdmysqlCloneInstanceFlowResult(ctx, flowId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TDSQL Boundless standby db instance task",
			fmt.Sprintf("standby instance creation task wait failed: %v", err),
		)

		return
	}

	// Read back once so a broken creation surfaces as an apply error.
	detail, err := service.DescribeTdmysqlDbInstanceById(ctx, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TDSQL Boundless standby db instance after create", err.Error())
		return
	}

	if detail == nil || detail.InstanceId == nil {
		resp.Diagnostics.AddError(
			"TDSQL Boundless standby db instance not readable after create",
			fmt.Sprintf("standby instance %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TdmysqlStandbyDbInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TdmysqlStandbyDbInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewTdmysqlService(r.Client())

	detail, err := service.DescribeTdmysqlDbInstanceById(ctx, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TDSQL Boundless standby db instance", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side (the exact-lookup response
	// carries no instance id) => drop it from state so Terraform plans a
	// recreation. The judgement stays INLINE in Read: a later unconditional
	// State.Set would overwrite the removal.
	if detail == nil || detail.InstanceId == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TDSQL Boundless standby db instance %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTdmysqlStandbyDbInstanceModel(ctx, &state, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	securityGroups, err := service.DescribeTdmysqlDBSecurityGroupsById(ctx, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TDSQL Boundless standby db instance security groups", err.Error())
		return
	}

	var securityGroupIds []*string
	if securityGroups != nil {
		for _, group := range securityGroups.Groups {
			if group != nil {
				securityGroupIds = append(securityGroupIds, group.SecurityGroupId)
			}
		}
	}
	state.SecurityGroupIds = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, securityGroupIds, state.SecurityGroupIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Each write API is only called when
// an attribute it covers changed; a plan that differs from the state in the
// `timeouts` block alone reaches Update but calls no write API. The
// read-back runs either way.
func (r *TdmysqlStandbyDbInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TdmysqlStandbyDbInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TdmysqlStandbyDbInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewTdmysqlService(r.Client())

	// The timeout is resolved BEFORE the write APIs (see the general
	// template): a malformed duration fails the apply without any
	// cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultTdmysqlStandbyDbInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A network relocation (vpc_id / subnet_id) and the VIP inputs share one
	// API: ModifyInstanceNetwork (async, waited through the instance status).
	if !plan.VpcId.Equal(state.VpcId) || !plan.SubnetId.Equal(state.SubnetId) ||
		!plan.VipReleaseDelay.Equal(state.VipReleaseDelay) || !plan.Vip.Equal(state.Vip) {
		modifyInstanceNetworkRequest := tdmysqlv20211122.NewModifyInstanceNetworkRequest()
		modifyInstanceNetworkRequest.InstanceId = fwHelper.String(instanceId)
		modifyInstanceNetworkRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
		modifyInstanceNetworkRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
		modifyInstanceNetworkRequest.VipReleaseDelay = fwHelper.Uint64PointerFromValue(plan.VipReleaseDelay)
		modifyInstanceNetworkRequest.Vip = fwHelper.StringPointerFromValue(plan.Vip)

		if err := service.ModifyInstanceNetwork(ctx, modifyInstanceNetworkRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TDSQL Boundless standby db instance network",
				fmt.Sprintf("ModifyInstanceNetwork failed: %v", err),
			)

			return
		}

		// ModifyInstanceNetwork answers no flow id: the instance status is the
		// only progress signal, so wait until the instance is running again
		// before any further write API.
		if err := service.WaitTdmysqlCloneInstanceRunning(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for TDSQL Boundless standby db instance network task",
				fmt.Sprintf("network switch wait failed: %v", err),
			)

			return
		}
	}

	// Spec change: ModifyDBInstance (async flow; DryRun is not exposed and
	// always false so the change actually executes). storage_node_cpu /
	// storage_node_mem go through the HybridNode* request fields.
	if !plan.SpecCode.Equal(state.SpecCode) || !plan.Disk.Equal(state.Disk) ||
		!plan.StorageType.Equal(state.StorageType) ||
		!plan.StorageNodeCpu.Equal(state.StorageNodeCpu) || !plan.StorageNodeMem.Equal(state.StorageNodeMem) {
		modifyDbInstanceRequest := tdmysqlv20211122.NewModifyDBInstanceRequest()
		modifyDbInstanceRequest.InstanceId = fwHelper.String(instanceId)
		modifyDbInstanceRequest.DryRun = fwHelper.Bool(false)
		modifyDbInstanceRequest.SpecCode = fwHelper.StringPointerFromValue(plan.SpecCode)
		modifyDbInstanceRequest.Disk = fwHelper.Int64PointerFromValue(plan.Disk)
		modifyDbInstanceRequest.StorageType = fwHelper.StringPointerFromValue(plan.StorageType)
		modifyDbInstanceRequest.HybridNodeCpu = fwHelper.Int64PointerFromValue(plan.StorageNodeCpu)
		modifyDbInstanceRequest.HybridNodeMem = fwHelper.Int64PointerFromValue(plan.StorageNodeMem)

		flowId, err := service.ModifyCloneDBInstance(ctx, modifyDbInstanceRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating TDSQL Boundless standby db instance",
				fmt.Sprintf("ModifyDBInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitTdmysqlCloneInstanceFlowResult(ctx, flowId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for TDSQL Boundless standby db instance update task",
				fmt.Sprintf("modify task wait failed: %v", err),
			)

			return
		}
	}

	// Scale-out: ExpandInstance (async flow; storage nodes, zones, az_mode and
	// full_replications).
	if !plan.StorageNodeNum.Equal(state.StorageNodeNum) || !plan.Zones.Equal(state.Zones) ||
		!plan.AZMode.Equal(state.AZMode) || !plan.FullReplications.Equal(state.FullReplications) {
		expandInstanceRequest := tdmysqlv20211122.NewExpandInstanceRequest()
		expandInstanceRequest.InstanceId = fwHelper.String(instanceId)
		expandInstanceRequest.StorageNodeNum = fwHelper.Int64PointerFromValue(plan.StorageNodeNum)
		expandInstanceRequest.Zones = fwHelper.PointersFromList[string](ctx, plan.Zones, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		expandInstanceRequest.AZMode = fwHelper.Int64PointerFromValue(plan.AZMode)
		expandInstanceRequest.FullReplications = fwHelper.Int64PointerFromValue(plan.FullReplications)

		flowId, err := service.ExpandCloneInstance(ctx, expandInstanceRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error expanding TDSQL Boundless standby db instance",
				fmt.Sprintf("ExpandInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitTdmysqlCloneInstanceFlowResult(ctx, flowId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for TDSQL Boundless standby db instance expand task",
				fmt.Sprintf("expand task wait failed: %v", err),
			)

			return
		}
	}

	// Port change: ModifyDBInstanceVPort (synchronous).
	if !plan.Vport.Equal(state.Vport) {
		modifyDbInstanceVPortRequest := tdmysqlv20211122.NewModifyDBInstanceVPortRequest()
		modifyDbInstanceVPortRequest.InstanceId = fwHelper.String(instanceId)
		modifyDbInstanceVPortRequest.Vport = fwHelper.Int64PointerFromValue(plan.Vport)

		if _, err := service.ModifyCloneDBInstanceVPort(ctx, modifyDbInstanceVPortRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TDSQL Boundless standby db instance port",
				fmt.Sprintf("ModifyDBInstanceVPort failed: %v", err),
			)

			return
		}
	}

	// Rename: ModifyInstanceName (synchronous).
	if !plan.InstanceName.Equal(state.InstanceName) && !plan.InstanceName.IsNull() && !plan.InstanceName.IsUnknown() {
		modifyInstanceNameRequest := tdmysqlv20211122.NewModifyInstanceNameRequest()
		modifyInstanceNameRequest.InstanceId = fwHelper.String(instanceId)
		modifyInstanceNameRequest.InstanceName = fwHelper.StringPointerFromValue(plan.InstanceName)

		if err := service.ModifyCloneInstanceName(ctx, modifyInstanceNameRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TDSQL Boundless standby db instance name",
				fmt.Sprintf("ModifyInstanceName failed: %v", err),
			)

			return
		}
	}

	// Security groups: ModifyDBInstanceSecurityGroups (synchronous).
	if !plan.SecurityGroupIds.Equal(state.SecurityGroupIds) {
		modifyDbInstanceSecurityGroupsRequest := tdmysqlv20211122.NewModifyDBInstanceSecurityGroupsRequest()
		modifyDbInstanceSecurityGroupsRequest.InstanceId = fwHelper.String(instanceId)
		modifyDbInstanceSecurityGroupsRequest.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, plan.SecurityGroupIds, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyCloneDBInstanceSecurityGroups(ctx, modifyDbInstanceSecurityGroupsRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TDSQL Boundless standby db instance security groups",
				fmt.Sprintf("ModifyDBInstanceSecurityGroups failed: %v", err),
			)

			return
		}
	}

	// Read back once so a failed change surfaces as an apply error.
	detail, err := service.DescribeTdmysqlDbInstanceById(ctx, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TDSQL Boundless standby db instance after update", err.Error())
		return
	}

	if detail == nil || detail.InstanceId == nil {
		resp.Diagnostics.AddError(
			"TDSQL Boundless standby db instance not readable after update",
			fmt.Sprintf("standby instance %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion: isolate first, wait for the isolated
// status, then destroy and wait until the instance is gone.
func (r *TdmysqlStandbyDbInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TdmysqlStandbyDbInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewTdmysqlService(r.Client())

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultTdmysqlStandbyDbInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	isolateDbInstanceRequest := tdmysqlv20211122.NewIsolateDBInstanceRequest()
	isolateDbInstanceRequest.InstanceIds = []*string{fwHelper.String(instanceId)}

	if err := service.IsolateCloneDBInstance(ctx, isolateDbInstanceRequest, instanceId); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TDSQL Boundless standby db instance",
			fmt.Sprintf("IsolateDBInstance failed: %v", err),
		)

		return
	}

	if err := service.WaitTdmysqlCloneInstanceIsolated(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TDSQL Boundless standby db instance isolation",
			fmt.Sprintf("isolation wait failed: %v", err),
		)

		return
	}

	destroyInstancesRequest := tdmysqlv20211122.NewDestroyInstancesRequest()
	destroyInstancesRequest.InstanceIds = []*string{fwHelper.String(instanceId)}

	if err := service.DestroyCloneDBInstance(ctx, destroyInstancesRequest, instanceId); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TDSQL Boundless standby db instance",
			fmt.Sprintf("DestroyInstances failed: %v", err),
		)

		return
	}

	if err := service.WaitTdmysqlCloneInstanceDestroyed(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TDSQL Boundless standby db instance deletion",
			fmt.Sprintf("destroy wait failed: %v", err),
		)

		return
	}
}

// refreshTdmysqlStandbyDbInstanceModel copies cloud-owned fields into the
// model for READ (refresh / import): the cloud truth is recorded, drift
// becomes visible. It is NEVER called from the apply path.
func refreshTdmysqlStandbyDbInstanceModel(ctx context.Context, m *TdmysqlStandbyDbInstanceResourceModel, item *tdmysqlv20211122.DescribeDBInstanceDetailResponseParams) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Zone = fwHelper.StringValueOrPrev(item.Zone, m.Zone)
	m.VpcId = fwHelper.StringValueOrPrev(item.VpcId, m.VpcId)
	m.SubnetId = fwHelper.StringValueOrPrev(item.SubnetId, m.SubnetId)
	m.SpecCode = fwHelper.StringValueOrPrev(item.SpecCode, m.SpecCode)
	m.Disk = fwHelper.Int64ValueOrPrev(item.Disk, m.Disk)
	m.StorageNodeNum = fwHelper.Int64ValueOrPrev(item.StorageNodeNum, m.StorageNodeNum)
	m.Replications = fwHelper.Int64ValueOrPrev(item.Replications, m.Replications)
	m.FullReplications = fwHelper.Int64ValueOrPrev(item.FullReplications, m.FullReplications)
	m.InstanceName = fwHelper.StringValueOrPrev(item.InstanceName, m.InstanceName)
	// storage_node_cpu / storage_node_mem are create-time inputs that Update
	// sends through ModifyDBInstance: Read never refreshes them, otherwise a
	// cloud value in state against a config-null plan would show a diff on
	// every plan and call ModifyDBInstance on every apply (same rule as the
	// clone instance resource).
	m.Vport = fwHelper.Int64ValueOrPrev(item.Vport, m.Vport)
	m.Zones = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.Zones, m.Zones, &diags)
	m.InstanceType = fwHelper.StringValueOrPrev(item.InstanceType, m.InstanceType)
	m.StorageType = fwHelper.StringValueOrPrev(item.StorageType, m.StorageType)
	m.ResourceTags = flattenTdmysqlStandbyResourceTags(ctx, item.ResourceTags, m.ResourceTags, &diags)
	m.InstanceMode = fwHelper.StringValueOrPrev(item.InstanceMode, m.InstanceMode)

	return diags
}
