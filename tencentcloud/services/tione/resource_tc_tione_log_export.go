package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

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
	// The id is the single ExportId returned by CreateExport, so import
	// passes the import id straight into state "id".
	fw.WithImportByID
}

// TioneLogExportResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the struct fields in the same order as the
// schema.
type TioneLogExportResourceModel struct {
	Id           types.String `tfsdk:"id"`
	Service      types.String `tfsdk:"service"`       // Required, RequiresReplace
	TiProjectId  types.String `tfsdk:"ti_project_id"` // Optional, RequiresReplace
	ServiceId    types.String `tfsdk:"service_id"`    // Optional, RequiresReplace
	StartTime    types.String `tfsdk:"start_time"`    // Optional, RequiresReplace
	EndTime      types.String `tfsdk:"end_time"`      // Optional, RequiresReplace
	Format       types.String `tfsdk:"format"`        // Optional, RequiresReplace
	PodName      types.String `tfsdk:"pod_name"`      // Optional, RequiresReplace
	JobCategory  types.String `tfsdk:"job_category"`  // Optional, RequiresReplace
	InstanceType types.String `tfsdk:"instance_type"` // Optional, RequiresReplace
	InstanceId   types.String `tfsdk:"instance_id"`   // Optional, RequiresReplace
	Type         types.String `tfsdk:"type"`          // Optional, RequiresReplace
}

func (r *TioneLogExportResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_log_export"
}

func (r *TioneLogExportResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE log export task.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the form of the log export task ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"service": schema.StringAttribute{
				Required:    true,
				Description: "Service type. TRAIN indicates a training task, NOTEBOOK indicates a Notebook, INFER indicates an online service, and BATCH indicates a batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. When a non-default workspace is used, the workspace ID must be specified; when the default workspace is used, it is not required.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_id": schema.StringAttribute{
				Optional: true,
				Description: "Service ID, corresponding to the Service parameter. The way to obtain the service ID differs by Service type, as follows: for Service type TRAIN, call the [DescribeTrainingTask API](/document/product/851/75089) to query the training task details, " +
					"and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for Service type NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, " +
					"and ServiceId is Response.NotebookDetail.PodName in the response; for Service type INFER, call the [DescribeModelServiceGroup API](/document/product/851/82285) to query the service group details, " +
					"and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for Service type BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, " +
					"and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query start time, an RFC3339-format time string. The default value is one hour before the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query end time, an RFC3339-format time string. The start time and the end time must be both specified or both omitted. The default value is the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"format": schema.StringAttribute{
				Optional:    true,
				Description: "Log export data format. Valid values: json, csv. The default value is csv.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"pod_name": schema.StringAttribute{
				Optional: true,
				Description: "Name of the Pod, i.e. the Pod of the service to query, corresponding to the Service parameter. The way to obtain PodName differs by Service type, as follows: for Service type TRAIN, call the [DescribeTrainingTaskPods API](/document/product/851/75088) to query the training task pod list, " +
					"and PodName is Response.PodNames in the response; for Service type NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, " +
					"and PodName is Response.NotebookDetail.PodName in the response; for Service type INFER, call the [DescribeModelService API](/document/product/851/82287) to query the details of a single service, " +
					"and PodName is Response.Service.ServiceInfo.PodInfos in the response; for Service type BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, " +
					"and PodName is Response.BatchTaskDetail.PodList in the response. Note: a trailing wildcard `*` is supported.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"job_category": schema.StringAttribute{
				Optional:    true,
				Description: "Type of the described task.",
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
				Description: "ID of the instance to query.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Log type. Valid values: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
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

	exportId, err := service.CreateExport(ctx, createExportRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating tione log export",
			fmt.Sprintf("CreateExport failed: %v", err),
		)

		return
	}

	if exportId == "" {
		resp.Diagnostics.AddError(
			"Error creating tione log export",
			"CreateExport returned an empty export id.",
		)

		return
	}

	plan.Id = types.StringValue(exportId)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state. CreateExport is synchronous,
	// so there is no async wait; every configurable attribute is known in
	// the plan and the id was just set, so no unknown normalization is
	// needed.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeExportRequest := tionev20211111.NewDescribeExportRequest()
	describeExportRequest.ExportId = fwHelper.String(exportId)
	describeExportRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	export, err := service.DescribeExport(ctx, describeExportRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading tione log export after create", err.Error())

		return
	}

	if export == nil || export.ExportId == nil || *export.ExportId == "" {
		resp.Diagnostics.AddError(
			"tione log export not readable after create",
			fmt.Sprintf("log export %s was created but cannot be read back", exportId),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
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
		resp.Diagnostics.AddError("Error reading tione log export", err.Error())

		return
	}

	// DescribeExport is an exact query: an empty answer item is the
	// structural not-found signal. The judgement stays INLINE in Read:
	// RemoveResource is followed by an immediate return. Every configurable
	// attribute carries a replace modifier, so Read never refreshes them
	// (conventions section 2 rule 6).
	if export == nil || export.ExportId == nil || *export.ExportId == "" {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("tione log export %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The cloud exposes no update API for
// a log export task: every configurable attribute carries a replace modifier,
// so a changed attribute recreates the resource and this method only copies
// the plan into state (no write API call, no read-back).
func (r *TioneLogExportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneLogExportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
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
			"Error deleting tione log export",
			fmt.Sprintf("DeleteExport failed: %v", err),
		)

		return
	}
}
