package tione

import (
	"context"
	"errors"
	"fmt"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &TioneStartTrainingTaskResource{}
	_ resource.ResourceWithImportState = &TioneStartTrainingTaskResource{}
	_ resource.ResourceWithModifyPlan  = &TioneStartTrainingTaskResource{}
)

// NewTioneStartTrainingTaskResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneStartTrainingTaskResource() resource.Resource {
	return &TioneStartTrainingTaskResource{}
}

// TioneStartTrainingTaskResource implements resource.Resource for
// tencentcloud_tione_start_training_task.
type TioneStartTrainingTaskResource struct {
	fw.ResourceWithConfigure
	// The state id IS the single locator value (the training task id), so
	// `terraform import ... task-12345` is handled by WithImportByID.
	fw.WithImportByID
}

// TioneStartTrainingTaskResourceModel maps every top-level schema attribute;
// each one appears here exactly once.
type TioneStartTrainingTaskResourceModel struct {
	Id             types.String           `tfsdk:"id"`
	TrainingTaskId types.String           `tfsdk:"training_task_id"`
	TiProjectId    types.String           `tfsdk:"ti_project_id"`
	Enable         types.Bool             `tfsdk:"enable"`
	Status         types.String           `tfsdk:"status"`
	Timeouts       resourcetimeouts.Value `tfsdk:"timeouts"`
}

// Metadata reports the Terraform type name.
func (r *TioneStartTrainingTaskResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_start_training_task"
}

// Schema declares the start-training-task configuration.
func (r *TioneStartTrainingTaskResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to start or stop a TI-ONE training task. " +
			"The enable attribute selects the operation: true calls StartTrainingTask, false calls StopTrainingTask, and both wait for the task to reach the RUNNING / STOPPED status through DescribeTrainingTask. " +
			"When enable is not configured the task keeps its cloud-side status and no write API is called. " +
			"Destroying this resource only removes it from state; the cloud-side training task is not changed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, same as the training task id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The locator attribute named by the codegen JSON's resource_id
			// (Id): Required + RequiresReplace, since pointing this resource at
			// another training task means a new resource.
			"training_task_id": schema.StringAttribute{
				Required:    true,
				Description: "Training task ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// Plain Optional: the write request accepts it but the describe
			// response does not report it back, so Read never refreshes it (the
			// state always holds the configured value).
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. A non-default workspace requires the workspace ID, while the default workspace does not.",
			},
			// The start / stop control: true starts the task through
			// StartTrainingTask, false stops it through StopTrainingTask, and
			// an omitted value keeps the cloud-side status (no write API is
			// called). There is no cloud-side field behind it, so it is a plain
			// Optional attribute: Read never refreshes it and the state always
			// holds the configured value. Covered by the write APIs, so no
			// replace modifier.
			// desc-override: provider-specific control attribute without an
			// official API description.
			"enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Start or stop the training task: `true` calls StartTrainingTask and waits for the RUNNING status, `false` calls StopTrainingTask and waits for the STOPPED status. When omitted, the task keeps its current status.",
			},
			// Cloud-reported task status refreshed by Read (100% direct
			// conversion of the DescribeTrainingTask Status field).
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Task status. Valid values: `SUBMITTING` (submitting), `PENDING` (queued), `STARTING` (starting), `RUNNING` (running), `STOPPING` (stopping), `STOPPED` (stopped), `SUCCEED` (completed), `FAILED` (abnormal), `SUBMIT_FAILED` (submit failed).",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneStartTrainingTaskTimeoutsBlock(ctx),
		},
	}
}

// defaultTioneStartTrainingTaskTimeout is the built-in maximum duration to
// wait for StartTrainingTask (RUNNING) or StopTrainingTask (STOPPED) to reach
// the awaited status when the user does not override it through the
// `timeouts` block.
const defaultTioneStartTrainingTaskTimeout = 30 * time.Minute

// tioneStartTrainingTaskTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module.
func tioneStartTrainingTaskTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous start or stop task. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous start or stop task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update operations."
		return nested
	}

	return block
}

// Create applies the requested start / stop for the first time (enable true
// starts the task, false stops it, omitted leaves the task untouched). It
// shares the write path with Update.
func (r *TioneStartTrainingTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneStartTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The state id comes straight from the locator input (the training
	// task id), never from a fixed constant.
	trainingTaskId := plan.TrainingTaskId.ValueString()
	plan.Id = types.StringValue(trainingTaskId)

	service := NewTioneService(r.Client())

	// Warn instead of error when the task already has the requested status:
	// two resource blocks pointing at the same task would keep toggling it.
	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	current, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading TI-ONE training task before create", err.Error())

		return
	}

	requested, requestedOk := tioneTrainingTaskRequestedStatus(&plan)
	if requestedOk && err == nil && tioneTrainingTaskHasStatus(current, requested) {
		resp.Diagnostics.AddWarning(
			"TI-ONE training task already at the requested status",
			fmt.Sprintf("The TI-ONE training task %s is already in status %q. "+
				"Applying this resource will call %s on it again. Run `terraform import tencentcloud_tione_start_training_task.example %s` "+
				"first if the existing task should be managed as-is.",
				trainingTaskId, fwHelper.StringOrEmpty(current.Status), tioneTrainingTaskWriteAction(requested), trainingTaskId),
		)
	}

	if !requestedOk {
		// status not configured: only read the task back so the Computed
		// values are known, no write API is called.
		r.refreshTioneStartTrainingTask(ctx, service, &plan, &resp.Diagnostics)
	} else {
		r.applyTrainingTaskStatus(ctx, service, &plan, &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// ModifyPlan reconciles the `timeouts` block by duration semantics through
// the shared fw.TimeoutsModifyPlan helper (same pattern as
// tencentcloud_alb_target_group).
//
// The `timeouts` stages are pure Optional and the built-in default is applied
// in code (`plan.Timeouts.Create(ctx, default)`), so it is never written into
// state: right after `terraform import` the block is null in state while the
// configuration spells a duration, and an equivalent spelling recorded in
// state (`15m` vs `15m0s` vs `900s`) would otherwise plan a permanent
// `~ timeouts` in-place diff. The helper keeps the state spelling for a stage
// whose configured duration equals the recorded one and leaves everything
// else (an absent block, a genuinely different duration, create and destroy)
// to the normal plan. No other attribute needs restoring here: `enable` and
// `ti_project_id` keep their configured values, `id` carries
// UseStateForUnknown, and `status` is a plain Computed value refreshed by Read.
func (r *TioneStartTrainingTaskResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
}

// Read refreshes the training task status from the cloud.
func (r *TioneStartTrainingTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneStartTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The state id IS the single locator value.
	trainingTaskId := state.Id.ValueString()

	service := NewTioneService(r.Client())

	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)
	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		// "Training task gone" => drop from state so Terraform plans a
		// recreation; transport errors still surface as errors.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("TI-ONE training task %s not found, removing from state.", trainingTaskId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading TI-ONE training task", err.Error())

		return
	}

	// Read uses the REFRESH semantics (cloud truth, drift visible, import
	// fills every leaf): the Computed-only status takes the cloud value
	// as-is; enable and ti_project_id are write-only on the cloud side and
	// keep their configured state values.
	state.TrainingTaskId = types.StringValue(trainingTaskId)
	if trainingTaskDetail != nil {
		state.Status = fwHelper.StringPointerValueOrNull(trainingTaskDetail.Status)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned configuration. Shares the write path with
// Create.
func (r *TioneStartTrainingTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneStartTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TioneStartTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locator is RequiresReplace, so the id can never change here.
	plan.Id = state.Id

	service := NewTioneService(r.Client())

	// Only call a write API when a field the write APIs cover changed; a plan
	// that differs from the state in the `timeouts` block alone must not send
	// a meaningless start or stop request to the cloud. When status is not
	// configured the task is only read back.
	if _, ok := tioneTrainingTaskRequestedStatus(&plan); !ok || (plan.TiProjectId.Equal(state.TiProjectId) && plan.Enable.Equal(state.Enable)) {
		r.refreshTioneStartTrainingTask(ctx, service, &plan, &resp.Diagnostics)
	} else {
		r.applyTrainingTaskStatus(ctx, service, &plan, &resp.Diagnostics)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. Start and stop are
// both driven by the status attribute through Update, so destroying this
// resource only removes it from state; the cloud-side training task keeps
// whatever status it has.
func (r *TioneStartTrainingTaskResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyTrainingTaskStatus calls the write API selected by the requested
// status (StartTrainingTask for RUNNING, StopTrainingTask for STOPPED), waits
// for that status and then reads the task back, so every Computed value is
// known when the state is saved. The id is set once in Create and carried
// through Update from state; this helper never touches it.
func (r *TioneStartTrainingTaskResource) applyTrainingTaskStatus(ctx context.Context, service TioneService, plan *TioneStartTrainingTaskResourceModel, diags *diag.Diagnostics) {
	requested, _ := tioneTrainingTaskRequestedStatus(plan)

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneStartTrainingTaskTimeout)
	diags.Append(timeoutDiags...)
	if diags.HasError() {
		return
	}

	switch requested {
	case TioneTrainingTaskStatusStopped:
		stopTrainingTaskRequest := tionev20211111.NewStopTrainingTaskRequest()
		stopTrainingTaskRequest.Id = fwHelper.String(plan.TrainingTaskId.ValueString())
		stopTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		if err := service.StopTrainingTask(ctx, stopTrainingTaskRequest); err != nil {
			diags.AddError("Error stopping TI-ONE training task", err.Error())

			return
		}
	default:
		startTrainingTaskRequest := tionev20211111.NewStartTrainingTaskRequest()
		startTrainingTaskRequest.Id = fwHelper.String(plan.TrainingTaskId.ValueString())
		startTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		if err := service.StartTrainingTask(ctx, startTrainingTaskRequest); err != nil {
			diags.AddError("Error starting TI-ONE training task", err.Error())

			return
		}
	}

	if err := service.WaitTioneTrainingTaskStatus(ctx, plan.TrainingTaskId.ValueString(), plan.TiProjectId.ValueString(), requested, timeout); err != nil {
		diags.AddError(fmt.Sprintf("Error waiting for TI-ONE training task to reach %s", requested), err.Error())

		return
	}

	r.refreshTioneStartTrainingTask(ctx, service, plan, diags)
}

// refreshTioneStartTrainingTask reads the task back so the Computed status in
// the final state is a known value. It is shared by the apply path (after the
// write) and the Update path that did not need to call the write API; the
// id and the configured ti_project_id are never touched here.
func (r *TioneStartTrainingTaskResource) refreshTioneStartTrainingTask(ctx context.Context, service TioneService, plan *TioneStartTrainingTaskResourceModel, diags *diag.Diagnostics) {
	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(plan.TrainingTaskId.ValueString())
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		diags.AddError("Error reading TI-ONE training task", err.Error())

		return
	}

	if trainingTaskDetail != nil {
		plan.Status = fwHelper.StringPointerValueOrNull(trainingTaskDetail.Status)
	}
}

// tioneTrainingTaskRequestedStatus returns the status the practitioner asked
// for through the enable attribute (true -> RUNNING, false -> STOPPED) and
// whether it was configured at all. A null or unknown plan value means "not
// configured": the task keeps its cloud-side status.
func tioneTrainingTaskRequestedStatus(plan *TioneStartTrainingTaskResourceModel) (string, bool) {
	if plan.Enable.IsNull() || plan.Enable.IsUnknown() {
		return "", false
	}

	if plan.Enable.ValueBool() {
		return TioneTrainingTaskStatusRunning, true
	}

	return TioneTrainingTaskStatusStopped, true
}

// tioneTrainingTaskWriteAction names the write API that applies the requested
// status, for diagnostics only.
func tioneTrainingTaskWriteAction(status string) string {
	if status == TioneTrainingTaskStatusStopped {
		return "StopTrainingTask"
	}

	return "StartTrainingTask"
}

// tioneTrainingTaskHasStatus reports whether the cloud-side training task
// already has the given status, using the value reported by
// DescribeTrainingTask.
func tioneTrainingTaskHasStatus(trainingTaskDetail *tionev20211111.TrainingTaskDetail, status string) bool {
	if trainingTaskDetail == nil {
		return false
	}

	return fwHelper.StringOrEmpty(trainingTaskDetail.Status) == status
}
