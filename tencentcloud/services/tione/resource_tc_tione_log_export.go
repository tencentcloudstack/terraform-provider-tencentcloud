package tione

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &TioneLogExportResource{}
	_ resource.ResourceWithImportState = &TioneLogExportResource{}
)

// NewTioneLogExportResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneLogExportResource() resource.Resource {
	return &TioneLogExportResource{}
}

// TioneLogExportResource implements resource.Resource for
// tencentcloud_tione_log_export.
type TioneLogExportResource struct {
	fw.ResourceWithConfigure
	// The state id is the single-value ExportId returned by CreateExport, so
	// the import id is passed straight into state "id".
	fw.WithImportByID
}

// TioneLogExportResourceModel maps the schema attributes; each attribute
// appears exactly once.
type TioneLogExportResourceModel struct {
	Id           types.String           `tfsdk:"id"`
	Service      types.String           `tfsdk:"service"`
	TiProjectId  types.String           `tfsdk:"ti_project_id"`
	ServiceId    types.String           `tfsdk:"service_id"`
	StartTime    types.String           `tfsdk:"start_time"`
	EndTime      types.String           `tfsdk:"end_time"`
	Format       types.String           `tfsdk:"format"`
	PodName      types.String           `tfsdk:"pod_name"`
	JobCategory  types.String           `tfsdk:"job_category"`
	InstanceType types.String           `tfsdk:"instance_type"`
	InstanceId   types.String           `tfsdk:"instance_id"`
	Type         types.String           `tfsdk:"type"`
	Timeouts     resourcetimeouts.Value `tfsdk:"timeouts"`
}

func (r *TioneLogExportResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_log_export"
}

func (r *TioneLogExportResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE log export task.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the log export task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// There is no update API for a log export task, so every
			// configurable attribute below carries a replace modifier
			// (Required / plain Optional -> RequiresReplace(), conventions
			// section 2 rule 9): any change replaces the resource.
			"service": schema.StringAttribute{
				Required:    true,
				Description: "Service type. TRAIN is task-based modeling, NOTEBOOK is a Notebook, INFER is an online service, and BATCH is batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. The workspace ID must be filled in when using a non-default workspace, while it is not required when using the default workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service ID, corresponding to the Service parameter. The service ID is obtained in different ways depending on the Service type: for TRAIN, call the DescribeTrainingTask API (/document/product/851/75089) to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for NOTEBOOK, call the DescribeNotebook API (/document/product/851/95662) to query the Notebook details, and ServiceId is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelServiceGroup API (/document/product/851/82285) to query the service group details, and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for BATCH, call the DescribeBatchTask API (/document/product/851/80180) to query the batch task details, and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query start time (an RFC3339-format time string). The default value is one hour before the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query end time (an RFC3339-format time string). The start time and the end time must be filled in or left empty together. The default value is the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"format": schema.StringAttribute{
				Optional:    true,
				Description: "Log export data format. json or csv. Defaults to csv.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"pod_name": schema.StringAttribute{
				Optional:    true,
				Description: "Pod name, i.e. the Pod corresponding to the service to be queried, mapped to the Service parameter. PodName is obtained in different ways depending on the Service type: for TRAIN, call the DescribeTrainingTaskPods API (/document/product/851/75088) to query the training task Pod list, and PodName is Response.PodNames in the response; for NOTEBOOK, call the DescribeNotebook API (/document/product/851/95662) to query the Notebook details, and PodName is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelService API (/document/product/851/82287) to query the single service details, and PodName is Response.Service.ServiceInfo.PodInfos in the response; for BATCH, call the DescribeBatchTask API (/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList in the response. Note: a trailing wildcard * is supported.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"job_category": schema.StringAttribute{
				Optional:    true,
				Description: "Describes the type of the task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_type": schema.StringAttribute{
				Optional:    true,
				Description: "Type of the instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "Instance ID to query.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Log type: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		// The create API is asynchronous (the export file is generated in the
		// background and polled through DescribeExport), so the timeouts block
		// declares the create stage only: the read and delete APIs are
		// synchronous.
		Blocks: map[string]schema.Block{
			"timeouts": tioneLogExportTimeoutsBlock(ctx),
		},
	}
}

// defaultTioneLogExportCreateTimeout is the built-in maximum duration to
// wait for the log export task to complete when the user does not override
// it through the `timeouts` block, e.g. `timeouts { create = "30m" }`. The
// export task may queue before it runs, so a generous default is chosen.
const defaultTioneLogExportCreateTimeout = 30 * time.Minute

// tioneLogExportTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed (only the attributes carry descriptions), so the block
// description is restored here to keep the schema self-explanatory.
func tioneLogExportTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the log export task to complete. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create operation."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *TioneLogExportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneLogExportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createExportRequest := tionev20211111.NewCreateExportRequest()
	createExportRequest.Service = fwHelper.StringPointerFromValue(plan.Service)
	createExportRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createExportRequest.ServiceId = fwHelper.StringPointerFromValue(plan.ServiceId)
	createExportRequest.StartTime = fwHelper.StringPointerFromValue(plan.StartTime)
	createExportRequest.EndTime = fwHelper.StringPointerFromValue(plan.EndTime)
	createExportRequest.Format = fwHelper.StringPointerFromValue(plan.Format)
	createExportRequest.PodName = fwHelper.StringPointerFromValue(plan.PodName)
	createExportRequest.JobCategory = fwHelper.StringPointerFromValue(plan.JobCategory)
	createExportRequest.InstanceType = fwHelper.StringPointerFromValue(plan.InstanceType)
	createExportRequest.InstanceId = fwHelper.StringPointerFromValue(plan.InstanceId)
	createExportRequest.Type = fwHelper.StringPointerFromValue(plan.Type)

	service := NewTioneService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect. Timeouts.Create
	// resolves "user value wins, default fallback" in one call — the default
	// passed here MUST be the SAME constant the schema description mentions
	// (defaultTioneLogExportCreateTimeout, `30m`).
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneLogExportCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The create API is async but returns no task id: completion is polled by
	// the export id itself (instance-status wait, WaitExportCompleted).
	exportId, err := service.CreateExport(ctx, createExportRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE log export",
			fmt.Sprintf("CreateExport failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if exportId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE log export",
			"CreateExport returned an empty export id.",
		)

		return
	}

	plan.Id = types.StringValue(exportId)

	// Persist the identity before waiting so a failed or timed-out wait
	// still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitExportCompleted(ctx, exportId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE log export",
			fmt.Sprintf("log export wait failed: %v", err),
		)

		return
	}

	// Read-back: verify the export is readable after creation. The id is the
	// only Computed attribute and is already set, and every other attribute
	// is a known planned value kept verbatim, so nothing is merged here.
	describeExportRequest := tionev20211111.NewDescribeExportRequest()
	describeExportRequest.ExportId = fwHelper.String(exportId)
	describeExportRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	export, err := service.DescribeExport(ctx, describeExportRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE log export after create", err.Error())
		return
	}

	if export == nil || export.ExportId == nil {
		resp.Diagnostics.AddError(
			"TI-ONE log export not readable after create",
			fmt.Sprintf("log export %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TioneLogExportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneLogExportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	exportId := state.Id.ValueString()

	describeExportRequest := tionev20211111.NewDescribeExportRequest()
	describeExportRequest.ExportId = fwHelper.String(exportId)
	describeExportRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	export, err := service.DescribeExport(ctx, describeExportRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE log export", err.Error())
		return
	}

	// DescribeExport is an exact lookup: an empty answer item is the
	// confirmed "not found" signal. Confirmed not-found on the cloud side
	// drops the resource from state so Terraform plans a recreation.
	if export == nil || export.ExportId == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TI-ONE log export %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	// The id is the only Computed attribute and every configurable attribute
	// is a plain Optional with a replace modifier, so no cloud value is
	// refreshed into state: the state is written back unchanged.
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The cloud has no update API for a
// log export task and every configurable attribute carries a replace
// modifier, so Update only runs for a `timeouts`-only change and persists the
// planned values (the id keeps its state value through UseStateForUnknown).
func (r *TioneLogExportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneLogExportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. The delete API is synchronous, so no
// wait is needed.
func (r *TioneLogExportResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TioneLogExportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	exportId := state.Id.ValueString()

	deleteExportRequest := tionev20211111.NewDeleteExportRequest()
	deleteExportRequest.ExportId = fwHelper.String(exportId)
	deleteExportRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	if err := service.DeleteExport(ctx, deleteExportRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TI-ONE log export",
			fmt.Sprintf("DeleteExport failed: %v", err),
		)

		return
	}
}
