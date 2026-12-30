package csip

import (
	"context"
	"fmt"
	"time"

	actiontimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csip "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// _ action.Action is intentionally omitted: the factory function
// NewCsipCfgRiskPDFReportExportJob returns action.Action, which already
// performs the implicit compile-time check at the return statement. Only the
// extended-interface assertion is kept here to verify the Configure method
// signature (promoted from fw.ActionWithConfigure) at compile time.
var _ action.ActionWithConfigure = &CsipCfgRiskPDFReportExportJob{}

// NewCsipCfgRiskPDFReportExportJob is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewCsipCfgRiskPDFReportExportJob() action.Action {
	return &CsipCfgRiskPDFReportExportJob{}
}

// defaultCsipCfgRiskPDFReportExportJobInvokeTimeout is the built-in maximum
// duration to wait for the asynchronous cfg risk PDF report export job to
// finish. Practitioners can override it through the `timeouts` block, e.g.
// `timeouts { invoke = "30m" }`.
const defaultCsipCfgRiskPDFReportExportJobInvokeTimeout = 15 * time.Minute

// CsipCfgRiskPDFReportExportJob implements action.Action for
// tencentcloud_csip_cfg_risk_pdf_report_export_job.
type CsipCfgRiskPDFReportExportJob struct {
	fw.ActionWithConfigure
}

// CsipCfgRiskPDFReportExportJobModel maps the schema attributes: INPUT
// attributes only (an action has no state, hence no id and no output
// attributes).
type CsipCfgRiskPDFReportExportJobModel struct {
	StandardId       types.Int64  `tfsdk:"standard_id"`
	MemberId         types.Set    `tfsdk:"member_id"`
	Filters          types.Set    `tfsdk:"filters"`
	Limit            types.Int64  `tfsdk:"limit"`
	Offset           types.Int64  `tfsdk:"offset"`
	Order            types.String `tfsdk:"order"`
	By               types.String `tfsdk:"by"`
	AssetTagId       types.Set    `tfsdk:"asset_tag_ids"`
	ResultOutputFile types.String `tfsdk:"result_output_file"`

	// Timeouts is the value type defined by the official
	// terraform-plugin-framework-timeouts module. Only the `invoke` stage
	// exists because an action has a single lifecycle stage.
	Timeouts actiontimeouts.Value `tfsdk:"timeouts"`
}

// CsipCfgRiskPDFReportExportJobFilterModel maps the filters nested elements.
type CsipCfgRiskPDFReportExportJobFilterModel struct {
	Name       types.String `tfsdk:"name"`
	Values     types.Set    `tfsdk:"values"`
	ExactMatch types.String `tfsdk:"exact_match"`
}

// csipCfgRiskPDFReportExportJobResultFile is the JSON payload written to
// result_output_file after the export job reaches SUCCESS. download_url is the
// pre-signed DownloadURL returned by DescribeExportJobDownloadURL; it has
// limited validity and is intentionally not printed in progress output.
type csipCfgRiskPDFReportExportJobResultFile struct {
	StandardId   int64  `json:"standard_id"`
	JobId        string `json:"job_id"`
	ExportStatus string `json:"export_status"`
	DownloadURL  string `json:"download_url"`
}

func (a *CsipCfgRiskPDFReportExportJob) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_cfg_risk_pdf_report_export_job"
}

func (a *CsipCfgRiskPDFReportExportJob) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to create a cloud asset configuration detection risk PDF report export job via the " +
			"CreateCFGRiskPDFReportExportJob API. The action waits for the asynchronous export job to complete. " +
			"When result_output_file is set, the completed job metadata and the pre-signed download_url are written " +
			"to that local file as JSON; no file is written by default. Progress output reports the job id and " +
			"status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.",
		Attributes: map[string]schema.Attribute{
			"standard_id": schema.Int64Attribute{
				Required:    true,
				Description: "Compliance standard ID.",
			},
			"member_id": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member IDs of the organization account.",
			},
			"filters": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Filter conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Filter name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).",
						},
						"values": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "List of filter values.",
						},
						"exact_match": schema.StringAttribute{
							Optional:    true,
							Description: "Whether to match exactly: 1 means exact match; fuzzy match by default.",
						},
					},
				},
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
				Description: "Sort type.",
			},
			"by": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field.",
			},
			"asset_tag_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Asset tag IDs.",
			},
			"result_output_file": schema.StringAttribute{
				Optional: true,
				Description: "Path of a local file to write the completed export job result to as JSON. The payload contains " +
					"`standard_id`, `job_id`, `export_status` and `download_url` (the pre-signed DownloadURL returned by " +
					"DescribeExportJobDownloadURL, which has limited validity). Progress output only reports the job id " +
					"and status, never the signed URL. When omitted or empty, no file is written.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": csipCfgRiskPDFReportExportJobTimeoutsBlock(ctx),
		},
	}
}

// csipCfgRiskPDFReportExportJobTimeoutsBlock builds the `timeouts` block from
// the official terraform-plugin-framework-timeouts module, whose single optional
// `invoke` attribute is validated as a time.Duration at plan time. That module
// leaves the block itself undescribed (only the attribute carries a
// description), so the block description is restored here to keep the schema -
// and the documentation generated from it by gendoc - self-explanatory.
func csipCfgRiskPDFReportExportJobTimeoutsBlock(ctx context.Context) schema.Block {
	block := actiontimeouts.BlockWithOpts(ctx, actiontimeouts.Opts{
		InvokeDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. " +
			"It limits how long the action waits for the asynchronous export job to complete. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the invoke operation."
		return nested
	}

	return block
}

// Invoke is called to run the logic of the action.
func (a *CsipCfgRiskPDFReportExportJob) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data CsipCfgRiskPDFReportExportJobModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.StandardId.IsNull() || data.StandardId.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing standard_id",
			"standard_id is required and cannot be empty.",
		)
		return
	}

	if a.Client() == nil {
		resp.Diagnostics.AddError(
			"Provider not configured",
			"The provider client is not available. This is unexpected; please report it.",
		)
		return
	}

	// An unset/null timeouts block falls back to the built-in default, and a
	// malformed duration is reported as an error diagnostic. The schema
	// validator normally rejects malformed values at plan time; this is the
	// runtime safety net. The resolved timeout bounds the polling loop that
	// waits for the asynchronous export job to complete. It is resolved BEFORE
	// the write API so a malformed duration fails the action without any
	// cloud-side effect.
	timeout, timeoutDiags := data.Timeouts.Invoke(ctx, defaultCsipCfgRiskPDFReportExportJobInvokeTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCFGRiskPDFReportExportJobRequest := csip.NewCreateCFGRiskPDFReportExportJobRequest()
	createCFGRiskPDFReportExportJobRequest.StandardID = fwHelper.Uint64PointerFromValue(data.StandardId)

	var memberIds []*string
	if !data.MemberId.IsNull() && !data.MemberId.IsUnknown() {
		var memberDiags diag.Diagnostics
		memberIds = fwHelper.PointersFromSet[string](ctx, data.MemberId, &memberDiags)
		resp.Diagnostics.Append(memberDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		createCFGRiskPDFReportExportJobRequest.MemberId = memberIds
	}

	if !data.Filters.IsNull() && !data.Filters.IsUnknown() {
		var filterModels []CsipCfgRiskPDFReportExportJobFilterModel
		resp.Diagnostics.Append(data.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, item := range filterModels {
			filter := csip.Filters{}
			if !item.Name.IsNull() && !item.Name.IsUnknown() {
				filter.Name = fwHelper.StringPointerFromValue(item.Name)
			}
			if !item.Values.IsNull() && !item.Values.IsUnknown() {
				var valuesDiags diag.Diagnostics
				filter.Values = fwHelper.PointersFromSet[string](ctx, item.Values, &valuesDiags)
				resp.Diagnostics.Append(valuesDiags...)
				if resp.Diagnostics.HasError() {
					return
				}
			}
			if !item.ExactMatch.IsNull() && !item.ExactMatch.IsUnknown() {
				filter.ExactMatch = fwHelper.StringPointerFromValue(item.ExactMatch)
			}
			createCFGRiskPDFReportExportJobRequest.Filters = append(createCFGRiskPDFReportExportJobRequest.Filters, &filter)
		}
	}

	if !data.Limit.IsNull() && !data.Limit.IsUnknown() {
		createCFGRiskPDFReportExportJobRequest.Limit = fwHelper.Uint64PointerFromValue(data.Limit)
	}
	if !data.Offset.IsNull() && !data.Offset.IsUnknown() {
		createCFGRiskPDFReportExportJobRequest.Offset = fwHelper.Uint64PointerFromValue(data.Offset)
	}
	if !data.Order.IsNull() && !data.Order.IsUnknown() {
		createCFGRiskPDFReportExportJobRequest.Order = fwHelper.StringPointerFromValue(data.Order)
	}
	if !data.By.IsNull() && !data.By.IsUnknown() {
		createCFGRiskPDFReportExportJobRequest.By = fwHelper.StringPointerFromValue(data.By)
	}
	if !data.AssetTagId.IsNull() && !data.AssetTagId.IsUnknown() {
		var assetTagDiags diag.Diagnostics
		createCFGRiskPDFReportExportJobRequest.AssetTagIDs = fwHelper.PointersFromSet[uint64](ctx, data.AssetTagId, &assetTagDiags)
		resp.Diagnostics.Append(assetTagDiags...)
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

	// The job id returned by the API is a LOCAL variable with exactly one
	// purpose — feeding the async task-query API below. It NEVER lands in the
	// schema or the model. It is also reported in progress output, while the
	// pre-signed DownloadURL is only written to result_output_file (if set).
	jobId, err := service.CreateCFGRiskPDFReportExportJob(ctx, createCFGRiskPDFReportExportJobRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("creating csip cfg risk pdf report export job for standard (%d)", data.StandardId.ValueInt64()),
			err.Error(),
		)
		return
	}
	progress(fmt.Sprintf("created csip cfg risk pdf report export job: job_id=%s", jobId))

	waitResult, err := service.WaitCFGRiskPDFReportExportJobResult(ctx, jobId, memberIds, timeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("waiting for csip cfg risk pdf report export job (%s) to complete", jobId),
			err.Error(),
		)
		return
	}
	progress(fmt.Sprintf("csip cfg risk pdf report export job completed: job_id=%s export_status=%s", waitResult.JobId, waitResult.ExportStatus))

	if !data.ResultOutputFile.IsNull() && !data.ResultOutputFile.IsUnknown() && data.ResultOutputFile.ValueString() != "" {
		resultFile := csipCfgRiskPDFReportExportJobResultFile{
			StandardId:   data.StandardId.ValueInt64(),
			JobId:        waitResult.JobId,
			ExportStatus: waitResult.ExportStatus,
			DownloadURL:  waitResult.DownloadURL,
		}
		if err := tccommon.WriteToFile(data.ResultOutputFile.ValueString(), resultFile); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("writing csip cfg risk pdf report export job result to %s", data.ResultOutputFile.ValueString()),
				fmt.Sprintf("the export job %s completed successfully, but writing the result file failed: %s", waitResult.JobId, err.Error()),
			)
			return
		}
		progress(fmt.Sprintf("wrote csip cfg risk pdf report export job result for job_id=%s to %s", waitResult.JobId, data.ResultOutputFile.ValueString()))
	}
}
