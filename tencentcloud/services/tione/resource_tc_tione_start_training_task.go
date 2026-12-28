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
		Description: "Provides a resource to start a TI-ONE training task. " +
			"Create and update both call the StartTrainingTask API and wait for the task to reach the RUNNING status through DescribeTrainingTask, read calls DescribeTrainingTask. " +
			"Destroying this resource only removes it from state; the cloud-side training task is not stopped.",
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
			// Cloud-reported task status refreshed by Read (the RUNNING value
			// is the terminal state awaited after StartTrainingTask).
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
// wait for StartTrainingTask to reach the RUNNING status when the user does
// not override it through the `timeouts` block.
const defaultTioneStartTrainingTaskTimeout = 30 * time.Minute

// tioneStartTrainingTaskTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module.
func tioneStartTrainingTaskTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous start task. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous start task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update operations."
		return nested
	}

	return block
}

// Create starts the training task for the first time. It shares the write
// path with Update because the cloud API exposes a single start operation.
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

	// Warn instead of error when the task is already running: two resource
	// blocks pointing at the same task would keep re-starting it.
	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	current, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading TI-ONE training task before create", err.Error())

		return
	}

	if err == nil && tioneTrainingTaskRunning(current) {
		resp.Diagnostics.AddWarning(
			"Running TI-ONE training task detected",
			fmt.Sprintf("The TI-ONE training task %s is already in status %q. "+
				"Applying this resource will call StartTrainingTask on it again. Run `terraform import tencentcloud_tione_start_training_task.example %s` "+
				"first if the existing task should be managed as-is.",
				trainingTaskId, fwHelper.StringOrEmpty(current.Status), trainingTaskId),
		)
	}

	r.applyStartTrainingTask(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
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
	// fills every leaf): the Computed-only status takes the cloud value as-is;
	// ti_project_id is write-only on the cloud side and is not reported back,
	// so it keeps the configured state value.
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

	// Only call the write API when a field it covers changed; a plan that
	// differs from the state in the `timeouts` block alone must not send a
	// meaningless start request to the cloud.
	if !plan.TiProjectId.Equal(state.TiProjectId) {
		r.applyStartTrainingTask(ctx, service, &plan, &resp.Diagnostics)
	} else {
		r.refreshTioneStartTrainingTask(ctx, service, &plan, &resp.Diagnostics)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The start operation
// cannot be undone through this resource, so destroying it only removes it
// from state; the cloud-side training task keeps running.
func (r *TioneStartTrainingTaskResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyStartTrainingTask starts the training task through the write API,
// waits for the RUNNING status and then reads the task back, so every
// Computed value is known when the state is saved. The id is set once in
// Create and carried through Update from state; this helper never touches it.
func (r *TioneStartTrainingTaskResource) applyStartTrainingTask(ctx context.Context, service TioneService, plan *TioneStartTrainingTaskResourceModel, diags *diag.Diagnostics) {
	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneStartTrainingTaskTimeout)
	diags.Append(timeoutDiags...)
	if diags.HasError() {
		return
	}

	startTrainingTaskRequest := tionev20211111.NewStartTrainingTaskRequest()
	startTrainingTaskRequest.Id = fwHelper.String(plan.TrainingTaskId.ValueString())
	startTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	if err := service.StartTrainingTask(ctx, startTrainingTaskRequest); err != nil {
		diags.AddError("Error starting TI-ONE training task", err.Error())

		return
	}

	if err := service.WaitTioneTrainingTaskRunning(ctx, plan.TrainingTaskId.ValueString(), plan.TiProjectId.ValueString(), timeout); err != nil {
		diags.AddError("Error waiting for TI-ONE training task to run", err.Error())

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

	if plan.Status.IsUnknown() && trainingTaskDetail != nil {
		plan.Status = fwHelper.StringPointerValueOrNull(trainingTaskDetail.Status)
	}
}

// tioneTrainingTaskRunning reports whether the cloud-side training task is
// already running, using the status reported by DescribeTrainingTask.
func tioneTrainingTaskRunning(trainingTaskDetail *tionev20211111.TrainingTaskDetail) bool {
	if trainingTaskDetail == nil {
		return false
	}

	return fwHelper.StringOrEmpty(trainingTaskDetail.Status) == TioneTrainingTaskStatusRunning
}
