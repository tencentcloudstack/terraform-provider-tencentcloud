package csip

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &CsipScanTaskResource{}
	_ resource.ResourceWithImportState = &CsipScanTaskResource{}
)

// NewCsipScanTaskResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCsipScanTaskResource() resource.Resource {
	return &CsipScanTaskResource{}
}

// CsipScanTaskResource implements resource.Resource for
// tencentcloud_csip_scan_task.
type CsipScanTaskResource struct {
	fw.ResourceWithConfigure
	// The scan task has a single-value id (the TaskID returned by
	// CreateScanTask), so the import id passes straight into state "id".
	fw.WithImportByID
}

// CsipScanTaskResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the struct fields in the same order as the
// schema.
type CsipScanTaskResourceModel struct {
	Id          types.String `tfsdk:"id"`
	MemberId    types.Set    `tfsdk:"member_id"`
	TaskMode    types.Int64  `tfsdk:"task_mode"`
	RuleIDs     types.Set    `tfsdk:"rule_ids"`
	StandardIDs types.Set    `tfsdk:"standard_ids"`
}

func (r *CsipScanTaskResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_scan_task"
}

func (r *CsipScanTaskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to create a CSIP scan task. The CSIP API set bound to this resource has no delete API for a scan task, so destroying the resource only removes it from the Terraform state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The scan task is created once and cannot be modified in place:
			// no update API covers this field, so a change forces recreation
			// (conventions section 2 rule 9: plain Optional takes
			// RequiresReplace()).
			"member_id": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Group account member id.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			// No update API covers this field: a change forces recreation.
			"task_mode": schema.Int64Attribute{
				Optional:    true,
				Description: "Detection mode.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			// No update API covers this field: a change forces recreation.
			"rule_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Rule collection.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			// No update API covers this field: a change forces recreation.
			"standard_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Specification ID.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CsipScanTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CsipScanTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createScanTaskRequest := csipv20221121.NewCreateScanTaskRequest()
	createScanTaskRequest.MemberId = fwHelper.PointersFromSet[string](ctx, plan.MemberId, &resp.Diagnostics)
	createScanTaskRequest.TaskMode = fwHelper.Uint64PointerFromValue(plan.TaskMode)
	createScanTaskRequest.RuleIDs = fwHelper.PointersFromSet[string](ctx, plan.RuleIDs, &resp.Diagnostics)
	createScanTaskRequest.StandardIDs = fwHelper.PointersFromSet[uint64](ctx, plan.StandardIDs, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(r.Client())

	taskId, err := service.CreateCsipScanTask(ctx, createScanTaskRequest)
	if err != nil {
		resp.Diagnostics.Append(fwHelper.WrapSDKError("CreateScanTask failed", err))

		return
	}

	// Never write an empty id into state.
	if taskId == "" {
		resp.Diagnostics.AddError(
			"Error creating CSIP scan task",
			"CreateScanTask returned an empty task id.",
		)

		return
	}

	plan.Id = types.StringValue(taskId)

	// The schema exposes no read-back attribute besides the id (conventions
	// section 2: Computed minimalism), so there is nothing to merge from a
	// post-create read-back.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CsipScanTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CsipScanTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	taskId := state.Id.ValueString()

	describeScanTaskStatusRequest := csipv20221121.NewDescribeScanTaskStatusRequest()
	describeScanTaskStatusRequest.TaskID = fwHelper.String(taskId)
	describeScanTaskStatusRequest.MemberId = fwHelper.PointersFromSet[string](ctx, state.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(r.Client())

	taskStatus, err := service.DescribeScanTaskStatus(ctx, describeScanTaskStatusRequest)
	if err != nil {
		resp.Diagnostics.Append(fwHelper.WrapSDKError("DescribeScanTaskStatus failed", err))

		return
	}

	// The describe API is exact-query shaped: an answer without a TaskID
	// means the scan task no longer exists on the cloud side. The not-found
	// judgement stays INLINE in Read (RemoveResource followed by an
	// immediate return), never in a shared refresh helper.
	if taskStatus == nil || taskStatus.TaskID == nil || *taskStatus.TaskID == "" {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			"CSIP scan task "+state.Id.ValueString()+" not found, removing from state.",
		)

		resp.State.RemoveResource(ctx)
		return
	}

	// No configurable attribute can be refreshed from the read response
	// (DescribeScanTaskStatus returns only the task status), and the
	// configurable attributes carry replace modifiers that forbid a Read
	// refresh anyway (conventions section 2 rule 6), so the state is written
	// back unchanged.
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update persists the plan unchanged: the CSIP API set bound to this
// resource has no update API, and every configurable attribute carries a
// replace modifier, so Terraform destroys and recreates the task instead of
// calling this. A plan that differs from the state in the timeouts block
// alone would also land here (this resource declares no timeouts block, so
// in practice the method is unreachable); no write API is invoked.
func (r *CsipScanTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CsipScanTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. The CSIP API set bound to this resource
// has no delete API for a scan task, so destroying only removes the resource
// from the Terraform state (see the schema Description).
func (r *CsipScanTaskResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
