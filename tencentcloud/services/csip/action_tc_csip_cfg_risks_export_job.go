package csip

import (
	"context"
	"fmt"
	"time"

	actiontimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ action.ActionWithConfigure = &CsipCfgRisksExportJob{}

// NewCsipCfgRisksExportJob is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewCsipCfgRisksExportJob() action.Action {
	return &CsipCfgRisksExportJob{}
}

// CsipCfgRisksExportJob implements action.Action for
// tencentcloud_csip_cfg_risks_export_job.
type CsipCfgRisksExportJob struct {
	fw.ActionWithConfigure
}

// CsipCfgRisksExportJobModel maps the schema attributes: INPUT attributes
// only (an action has no state, hence no id and no output attributes).
type CsipCfgRisksExportJobModel struct {
	MemberId         types.List   `tfsdk:"member_id"`
	Filters          types.List   `tfsdk:"filters"`
	Limit            types.Int64  `tfsdk:"limit"`
	Offset           types.Int64  `tfsdk:"offset"`
	Order            types.String `tfsdk:"order"`
	By               types.String `tfsdk:"by"`
	StandardIDs      types.List   `tfsdk:"standard_ids"`
	AssetTagIDs      types.List   `tfsdk:"asset_tag_ids"`
	ResultOutputFile types.String `tfsdk:"result_output_file"`

	// Timeouts is the value type defined by the official
	// terraform-plugin-framework-timeouts module. Only the `invoke` stage
	// exists because an action has a single lifecycle stage.
	Timeouts actiontimeouts.Value `tfsdk:"timeouts"`
}

// CsipCfgRisksExportJobFilterModel maps the filters nested block.
type CsipCfgRisksExportJobFilterModel struct {
	Name       types.String `tfsdk:"name"`
	Values     types.List   `tfsdk:"values"`
	ExactMatch types.String `tfsdk:"exact_match"`
}

// csipCfgRisksExportJobResultFile is the JSON payload written to
// result_output_file after the export job reaches SUCCESS. download_url is the
// pre-signed DownloadURL returned by DescribeExportJobDownloadURL; it has
// limited validity and is intentionally not printed in progress output.
type csipCfgRisksExportJobResultFile struct {
	JobId        string `json:"job_id"`
	ExportStatus string `json:"export_status"`
	DownloadURL  string `json:"download_url"`
}

func (a *CsipCfgRisksExportJob) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_cfg_risks_export_job"
}

func (a *CsipCfgRisksExportJob) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to create an export job for the cloud asset configuration risks in the check view via the " +
			"CreateCFGRisksExportJob API, and waits for the export task to finish. " +
			"When result_output_file is set, the completed job metadata and the pre-signed download_url are written " +
			"to that local file as JSON; no file is written by default. Progress output reports the job id and " +
			"status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.",
		Attributes: map[string]schema.Attribute{
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Group account member id.",
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "Page size.",
			},
			"offset": schema.Int64Attribute{
				Optional:    true,
				Description: "Offset.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting type.",
			},
			"by": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting field.",
			},
			"standard_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Standard ID.",
			},
			"asset_tag_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Asset tag ID.",
			},
			"result_output_file": schema.StringAttribute{
				Optional: true,
				Description: "Path of a local file to write the completed export job result to as JSON. The payload contains " +
					"`job_id`, `export_status` and `download_url` (the pre-signed DownloadURL returned by " +
					"DescribeExportJobDownloadURL, which has limited validity). Progress output only reports the job id " +
					"and status, never the signed URL. When omitted or empty, no file is written.",
			},
		},
		Blocks: map[string]schema.Block{
			"filters": schema.ListNestedBlock{
				Description: "Filter content.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Filter condition name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "List of filter condition values.",
						},
						"exact_match": schema.StringAttribute{
							Optional:    true,
							Description: "Whether to perform exact match. 1: exact match. Default: fuzzy match.",
						},
					},
				},
			},
			"timeouts": csipCfgRisksExportJobTimeoutsBlock(ctx),
		},
	}
}

// defaultCsipCfgRisksExportJobInvokeTimeout is the built-in maximum duration
// to wait for the asynchronous export task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { invoke = "30m" }`.
const defaultCsipCfgRisksExportJobInvokeTimeout = 15 * time.Minute

// csipCfgRisksExportJobTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module, whose single optional
// `invoke` attribute is validated as a time.Duration at plan time. That
// module leaves the block itself undescribed (only the attribute carries a
// description), so the block description is restored here to keep the schema
// - and the documentation generated from it by gendoc - self-explanatory.
func csipCfgRisksExportJobTimeoutsBlock(ctx context.Context) schema.Block {
	block := actiontimeouts.BlockWithOpts(ctx, actiontimeouts.Opts{
		InvokeDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. " +
			"It limits how long the action waits for the asynchronous export task to complete. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the invoke operation."
		return nested
	}

	return block
}

// Invoke is called to run the logic of the action.
func (a *CsipCfgRisksExportJob) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data CsipCfgRisksExportJobModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unset/null timeouts block falls back to the built-in default, and a
	// malformed duration is reported as an error diagnostic. The schema
	// validator normally rejects malformed values at plan time; this is the
	// runtime safety net. The timeout is resolved BEFORE the write API so a
	// malformed duration fails the action without any cloud-side effect.
	timeout, timeoutDiags := data.Timeouts.Invoke(ctx, defaultCsipCfgRisksExportJobInvokeTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCfgRisksExportJobRequest := csipv20221121.NewCreateCFGRisksExportJobRequest()

	if !data.MemberId.IsNull() && !data.MemberId.IsUnknown() {
		createCfgRisksExportJobRequest.MemberId = fwHelper.PointersFromList[string](ctx, data.MemberId, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !data.Filters.IsNull() && !data.Filters.IsUnknown() {
		var filterModels []CsipCfgRisksExportJobFilterModel
		resp.Diagnostics.Append(data.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*csipv20221121.Filters, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &csipv20221121.Filters{
				Name: fm.Name.ValueStringPointer(),
			}
			if !fm.Values.IsNull() && !fm.Values.IsUnknown() {
				filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
				if resp.Diagnostics.HasError() {
					return
				}
			}
			if !fm.ExactMatch.IsNull() && !fm.ExactMatch.IsUnknown() {
				filter.ExactMatch = fm.ExactMatch.ValueStringPointer()
			}
			filters = append(filters, filter)
		}
		createCfgRisksExportJobRequest.Filters = filters
	}

	if !data.Limit.IsNull() && !data.Limit.IsUnknown() {
		createCfgRisksExportJobRequest.Limit = fwHelper.Uint64PointerFromValue(data.Limit)
	}
	if !data.Offset.IsNull() && !data.Offset.IsUnknown() {
		createCfgRisksExportJobRequest.Offset = fwHelper.Uint64PointerFromValue(data.Offset)
	}
	createCfgRisksExportJobRequest.Order = data.Order.ValueStringPointer()
	createCfgRisksExportJobRequest.By = data.By.ValueStringPointer()

	if !data.StandardIDs.IsNull() && !data.StandardIDs.IsUnknown() {
		createCfgRisksExportJobRequest.StandardIDs = fwHelper.PointersFromList[uint64](ctx, data.StandardIDs, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !data.AssetTagIDs.IsNull() && !data.AssetTagIDs.IsUnknown() {
		createCfgRisksExportJobRequest.AssetTagIDs = fwHelper.PointersFromList[uint64](ctx, data.AssetTagIDs, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	service := NewCsipService(a.Client())

	progress := func(msg string) {
		if resp.SendProgress != nil {
			resp.SendProgress(action.InvokeProgressEvent{Message: msg})
		}
	}

	// The export job id returned by the API is a LOCAL variable with exactly
	// one purpose — feeding the async task-query API below. It NEVER lands
	// in the schema or the model (an action has no state). It is also reported
	// in progress output, while the pre-signed DownloadURL is only written to
	// result_output_file (if set).
	jobId, err := service.CreateCFGRisksExportJob(ctx, createCfgRisksExportJobRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CSIP CFG risks export job",
			fmt.Sprintf("CreateCFGRisksExportJob failed: %v", err),
		)
		return
	}
	progress(fmt.Sprintf("created csip cfg risks export job: job_id=%s", jobId))

	waitResult, err := service.WaitCFGRisksExportJobResult(ctx, jobId, createCfgRisksExportJobRequest.MemberId, timeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for CSIP CFG risks export job",
			fmt.Sprintf("export job %s wait failed: %v", jobId, err),
		)
		return
	}
	progress(fmt.Sprintf("csip cfg risks export job completed: job_id=%s export_status=%s", waitResult.JobId, waitResult.ExportStatus))

	if !data.ResultOutputFile.IsNull() && !data.ResultOutputFile.IsUnknown() && data.ResultOutputFile.ValueString() != "" {
		resultFile := csipCfgRisksExportJobResultFile{
			JobId:        waitResult.JobId,
			ExportStatus: waitResult.ExportStatus,
			DownloadURL:  waitResult.DownloadURL,
		}
		if err := tccommon.WriteToFile(data.ResultOutputFile.ValueString(), resultFile); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("writing csip cfg risks export job result to %s", data.ResultOutputFile.ValueString()),
				fmt.Sprintf("the export job %s completed successfully, but writing the result file failed: %s", waitResult.JobId, err.Error()),
			)
			return
		}
		progress(fmt.Sprintf("wrote csip cfg risks export job result for job_id=%s to %s", waitResult.JobId, data.ResultOutputFile.ValueString()))
	}
}
