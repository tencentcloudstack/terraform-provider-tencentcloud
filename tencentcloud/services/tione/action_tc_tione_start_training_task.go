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

var _ action.ActionWithConfigure = &TioneStartTrainingTask{}

// NewTioneStartTrainingTask is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewTioneStartTrainingTask() action.Action {
	return &TioneStartTrainingTask{}
}

// defaultTioneStartTrainingTaskInvokeTimeout is the built-in maximum duration
// to wait for the asynchronous training task start to settle when the user
// does not override it through the `timeouts` block, e.g.
// `timeouts { invoke = "15m" }`.
const defaultTioneStartTrainingTaskInvokeTimeout = 15 * time.Minute

// TioneStartTrainingTask implements action.Action for
// tencentcloud_tione_start_training_task.
type TioneStartTrainingTask struct {
	fw.ActionWithConfigure
}

// TioneStartTrainingTaskModel maps the schema attributes: INPUT attributes
// only (an action has no state, hence no id and no output attributes).
type TioneStartTrainingTaskModel struct {
	Id          types.String `tfsdk:"id"`
	TiProjectId types.String `tfsdk:"ti_project_id"`

	// Timeouts is the value type defined by the official
	// terraform-plugin-framework-timeouts module. Only the `invoke` stage
	// exists because an action has a single lifecycle stage.
	Timeouts actiontimeouts.Value `tfsdk:"timeouts"`
}

func (a *TioneStartTrainingTask) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_start_training_task"
}

func (a *TioneStartTrainingTask) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to start a TI-ONE training task via the StartTrainingTask API. " +
			"The StartTrainingTask API is asynchronous and returns no task id, so the action polls " +
			"DescribeTrainingTask until the training task is started. " +
			"This is a one-time operation; no cloud-side state is persisted.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "Training task ID.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional: true,
				Description: "TI workspace ID. The workspace ID must be specified when using a non-default workspace, " +
					"and is not required when using the default workspace.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneStartTrainingTaskTimeoutsBlock(ctx),
		},
	}
}

// tioneStartTrainingTaskTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module, whose single optional
// `invoke` attribute is validated as a time.Duration at plan time. The module
// leaves the block itself undescribed (only the attribute carries a
// description), so the block description is restored here.
func tioneStartTrainingTaskTimeoutsBlock(ctx context.Context) schema.Block {
	block := actiontimeouts.BlockWithOpts(ctx, actiontimeouts.Opts{
		InvokeDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. " +
			"It limits how long the action waits for the asynchronous training task to start. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the invoke operation."
		return nested
	}

	return block
}

// Invoke is called to run the logic of the action.
func (a *TioneStartTrainingTask) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data TioneStartTrainingTaskModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Id.IsNull() || data.Id.IsUnknown() || data.Id.ValueString() == "" {
		resp.Diagnostics.AddError("Missing id", "id is required and cannot be empty.")
		return
	}

	// Resolve the timeout BEFORE the write API so a malformed duration fails
	// the action without any cloud-side effect.
	timeout, timeoutDiags := data.Timeouts.Invoke(ctx, defaultTioneStartTrainingTaskInvokeTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := data.Id.ValueString()
	tiProjectId := ""
	if !data.TiProjectId.IsNull() && !data.TiProjectId.IsUnknown() {
		tiProjectId = data.TiProjectId.ValueString()
	}

	startTrainingTaskRequest := tionev20211111.NewStartTrainingTaskRequest()
	startTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	startTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(data.TiProjectId)

	service := NewTioneService(a.Client())

	if err := service.StartTrainingTask(ctx, startTrainingTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error starting TI-ONE training task",
			fmt.Sprintf("StartTrainingTask failed: %v", err),
		)

		return
	}

	if err := service.WaitTioneTrainingTaskStartResult(ctx, trainingTaskId, tiProjectId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE training task to start",
			fmt.Sprintf("start training task wait failed: %v", err),
		)

		return
	}
}
