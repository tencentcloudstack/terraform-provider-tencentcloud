package tione

import (
	"context"
	"fmt"
	"time"

	actiontimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// _ action.Action is intentionally omitted: the factory function
// NewTioneStopTrainingTask returns action.Action, which already performs the
// implicit compile-time check at the return statement. Only the
// extended-interface assertion is kept here to verify the Configure method
// signature (promoted from fw.ActionWithConfigure) at compile time.
var _ action.ActionWithConfigure = &TioneStopTrainingTask{}

// NewTioneStopTrainingTask is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewTioneStopTrainingTask() action.Action {
	return &TioneStopTrainingTask{}
}

// defaultTioneStopTrainingTaskInvokeTimeout is the built-in maximum duration
// to wait for the asynchronous stop task to finish. Practitioners can override
// it through the `timeouts` block, e.g. `timeouts { invoke = "15m" }`.
const defaultTioneStopTrainingTaskInvokeTimeout = 15 * time.Minute

// TioneStopTrainingTask implements action.Action for
// tencentcloud_tione_stop_training_task.
type TioneStopTrainingTask struct {
	fw.ActionWithConfigure
}

// TioneStopTrainingTaskModel maps the schema attributes: INPUT attributes
// only (an action has no state, hence no id and no output attributes).
type TioneStopTrainingTaskModel struct {
	Id          types.String `tfsdk:"id"`
	TiProjectId types.String `tfsdk:"ti_project_id"`

	// Timeouts is the value type defined by the official
	// terraform-plugin-framework-timeouts module. Only the `invoke` stage
	// exists because an action has a single lifecycle stage.
	Timeouts actiontimeouts.Value `tfsdk:"timeouts"`
}

func (a *TioneStopTrainingTask) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_stop_training_task"
}

func (a *TioneStopTrainingTask) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to stop a TI-ONE training task via the StopTrainingTask API. " +
			"The action waits for the asynchronous stop to complete. " +
			"This is a one-time operation; no cloud-side state is persisted.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "Training task ID.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. If you use a non-default workspace, you must specify the workspace ID; if you use the default workspace, you do not need to specify the workspace ID.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneStopTrainingTaskTimeoutsBlock(ctx),
		},
	}
}

// tioneStopTrainingTaskTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module, whose single optional
// `invoke` attribute is validated as a time.Duration at plan time. That module
// leaves the block itself undescribed (only the attribute carries a
// description), so the block description is restored here.
func tioneStopTrainingTaskTimeoutsBlock(ctx context.Context) schema.Block {
	block := actiontimeouts.BlockWithOpts(ctx, actiontimeouts.Opts{
		InvokeDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. " +
			"It limits how long the action waits for the asynchronous stop task to complete. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the invoke operation."
		return nested
	}

	return block
}

// Invoke is called to run the logic of the action.
func (a *TioneStopTrainingTask) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data TioneStopTrainingTaskModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Id.IsNull() || data.Id.IsUnknown() || data.Id.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Missing id",
			"id is required and cannot be empty.",
		)
		return
	}

	// An unset/null timeouts block falls back to the built-in default, and a
	// malformed duration is reported as an error diagnostic. The resolve
	// happens BEFORE the write API so a malformed duration fails the action
	// without any cloud-side effect.
	timeout, timeoutDiags := data.Timeouts.Invoke(ctx, defaultTioneStopTrainingTaskInvokeTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := data.Id.ValueString()
	tiProjectId := ""
	if !data.TiProjectId.IsNull() && !data.TiProjectId.IsUnknown() {
		tiProjectId = data.TiProjectId.ValueString()
	}

	stopTrainingTaskRequest := tionev20211111.NewStopTrainingTaskRequest()
	stopTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	if tiProjectId != "" {
		stopTrainingTaskRequest.TiProjectId = fwHelper.String(tiProjectId)
	}

	service := NewTioneService(a.Client())
	if err := service.StopTrainingTask(ctx, stopTrainingTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error stopping TI-ONE training task",
			fmt.Sprintf("StopTrainingTask failed: %v", err),
		)
		return
	}

	// StopTrainingTask returns no task id: the async wait polls the training
	// task status through DescribeTrainingTask until it settles.
	if err := service.WaitTioneTrainingTaskStopResult(ctx, trainingTaskId, tiProjectId, timeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error waiting for TI-ONE training task (%s) to stop", trainingTaskId),
			err.Error(),
		)
		return
	}
}
