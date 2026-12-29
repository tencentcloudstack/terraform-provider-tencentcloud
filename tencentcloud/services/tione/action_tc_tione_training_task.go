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
// NewTioneTrainingTask returns action.Action, which already performs the
// implicit compile-time check at the return statement. Only the
// extended-interface assertion is kept here to verify the Configure method
// signature (promoted from fw.ActionWithConfigure) at compile time.
var _ action.ActionWithConfigure = &TioneTrainingTask{}

// NewTioneTrainingTask is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewTioneTrainingTask() action.Action {
	return &TioneTrainingTask{}
}

// defaultTioneTrainingTaskInvokeTimeout is the built-in maximum duration to
// wait for the asynchronous stop task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { invoke = "30m" }`.
const defaultTioneTrainingTaskInvokeTimeout = 30 * time.Minute

// TioneTrainingTask implements action.Action for
// tencentcloud_tione_training_task.
type TioneTrainingTask struct {
	fw.ActionWithConfigure
}

// TioneTrainingTaskModel maps the schema attributes: INPUT attributes only
// (an action has no state, hence no id and no output attributes).
type TioneTrainingTaskModel struct {
	Id          types.String `tfsdk:"id"`
	TiProjectId types.String `tfsdk:"ti_project_id"`

	// Timeouts is the value type defined by the official
	// terraform-plugin-framework-timeouts module. Only the `invoke` stage
	// exists because an action has a single lifecycle stage.
	Timeouts actiontimeouts.Value `tfsdk:"timeouts"`
}

func (a *TioneTrainingTask) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_training_task"
}

func (a *TioneTrainingTask) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to stop a TI-ONE training task via the StopTrainingTask API. " +
			"The action waits for the asynchronous stop to complete by polling DescribeTrainingTask until the task is stopped. " +
			"This is a one-time operation; no cloud-side state is persisted.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "Training task ID.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. It must be specified when using a non-default workspace, and is not required when using the default workspace.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneTrainingTaskActionTimeoutsBlock(ctx),
		},
	}
}

// tioneTrainingTaskActionTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module, whose single optional
// `invoke` attribute is validated as a time.Duration at plan time. That module
// leaves the block itself undescribed (only the attribute carries a
// description), so the block description is restored here to keep the schema
// - and the documentation generated from it by gendoc - self-explanatory.
func tioneTrainingTaskActionTimeoutsBlock(ctx context.Context) schema.Block {
	block := actiontimeouts.BlockWithOpts(ctx, actiontimeouts.Opts{
		InvokeDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. " +
			"It limits how long the action waits for the asynchronous training task stop to complete. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the invoke operation."
		return nested
	}

	return block
}

// Invoke is called to run the logic of the action.
func (a *TioneTrainingTask) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data TioneTrainingTaskModel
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

	// An unset/null timeouts block falls back to the default constant; the
	// resolve happens BEFORE the write API so a malformed duration fails the
	// action without any cloud-side effect.
	timeout, timeoutDiags := data.Timeouts.Invoke(ctx, defaultTioneTrainingTaskInvokeTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := data.Id.ValueString()
	tiProjectId := data.TiProjectId.ValueString()

	stopTrainingTaskRequest := tionev20211111.NewStopTrainingTaskRequest()
	stopTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	stopTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(data.TiProjectId)

	service := NewTioneService(a.Client())
	if err := service.StopTrainingTask(ctx, stopTrainingTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("stopping TI-ONE training task (%s)", trainingTaskId),
			fmt.Sprintf("StopTrainingTask failed: %v", err),
		)
		return
	}

	// The StopTrainingTask response carries no task id, so the wait polls the
	// task instance status through the async_info polling API
	// (DescribeTrainingTask) by the training task id.
	if err := service.WaitTioneTrainingTaskStoppedResult(ctx, trainingTaskId, tiProjectId, timeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("waiting for TI-ONE training task (%s) to stop", trainingTaskId),
			fmt.Sprintf("training task stop wait failed: %v", err),
		)
		return
	}
}
