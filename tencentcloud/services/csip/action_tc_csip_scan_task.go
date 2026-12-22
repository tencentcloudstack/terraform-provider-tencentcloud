package csip

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ action.ActionWithConfigure = &CsipScanTask{}

// NewCsipScanTask is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewCsipScanTask() action.Action {
	return &CsipScanTask{}
}

// CsipScanTask implements action.Action for tencentcloud_csip_scan_task.
type CsipScanTask struct {
	fw.ActionWithConfigure
}

// CsipScanTaskModel maps the schema attributes: INPUT attributes only
// (an action has no state, hence no id and no output attributes).
type CsipScanTaskModel struct {
	MemberId    types.List  `tfsdk:"member_id"`
	TaskMode    types.Int64 `tfsdk:"task_mode"`
	RuleIDs     types.List  `tfsdk:"rule_ids"`
	StandardIDs types.List  `tfsdk:"standard_ids"`
}

func (a *CsipScanTask) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_scan_task"
}

func (a *CsipScanTask) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to create a CSIP (Cloud Security Intelligence Platform) immediate scan task " +
			"via the CreateScanTask API. This is a one-time operation; no cloud-side state is persisted after the action completes.",
		Attributes: map[string]schema.Attribute{
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Group account member id.",
			},
			"task_mode": schema.Int64Attribute{
				Optional:    true,
				Description: "Detection mode.",
			},
			"rule_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Rule collection.",
			},
			"standard_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Specification ID.",
			},
		},
	}
}

// Invoke is called to run the logic of the action.
func (a *CsipScanTask) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data CsipScanTaskModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createScanTaskRequest := csipv20221121.NewCreateScanTaskRequest()
	createScanTaskRequest.MemberId = fwHelper.PointersFromList[string](ctx, data.MemberId, &resp.Diagnostics)
	createScanTaskRequest.RuleIDs = fwHelper.PointersFromList[string](ctx, data.RuleIDs, &resp.Diagnostics)
	createScanTaskRequest.StandardIDs = fwHelper.PointersFromList[uint64](ctx, data.StandardIDs, &resp.Diagnostics)
	createScanTaskRequest.TaskMode = fwHelper.Uint64PointerFromValue(data.TaskMode)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(a.Client())
	if err := service.CreateScanTask(ctx, createScanTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error creating CSIP scan task",
			fmt.Sprintf("CreateScanTask failed: %v", err),
		)

		return
	}
}
