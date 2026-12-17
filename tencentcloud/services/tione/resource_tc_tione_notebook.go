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

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value.
var (
	_ resource.ResourceWithConfigure   = &TioneNotebookResource{}
	_ resource.ResourceWithImportState = &TioneNotebookResource{}
)

// NewTioneNotebookResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneNotebookResource() resource.Resource {
	return &TioneNotebookResource{}
}

// TioneNotebookResource implements resource.Resource for
// tencentcloud_tione_notebook: the started state of a TI-ONE notebook,
// written through the StartNotebook API and addressed by the notebook id
// (the locator input, which is also the state id).
type TioneNotebookResource struct {
	fw.ResourceWithConfigure
	// fw.WithImportByID is right here because the state id IS the single
	// locator value — `terraform import ... nb-123456789`.
	fw.WithImportByID
}

// TioneNotebookResourceModel maps every top-level schema attribute; each one
// appears here exactly once. The `timeouts` block field follows the
// user-facing attributes.
type TioneNotebookResourceModel struct {
	Id          types.String           `tfsdk:"id"`
	TiProjectId types.String           `tfsdk:"ti_project_id"`
	Timeouts    resourcetimeouts.Value `tfsdk:"timeouts"`
}

// defaultTioneNotebookStartTimeout is the built-in maximum duration to wait
// for a notebook to reach the Running status after StartNotebook when the
// user does not override it through the `timeouts` block, e.g.
// `timeouts { create = "15m" }`.
const defaultTioneNotebookStartTimeout = 15 * time.Minute

// Metadata reports the Terraform type name.
func (r *TioneNotebookResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_notebook"
}

// Schema declares the notebook started-state configuration. The write
// request of StartNotebook carries only the locator (Id) and the workspace
// scoping parameter (TiProjectId), so the schema exposes exactly those.
func (r *TioneNotebookResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the started state of a TI-ONE notebook. " +
			"Create and update both call the StartNotebook API and wait for the notebook to reach the Running status, " +
			"read calls DescribeNotebook. Destroying this resource only removes it from state; the notebook itself is neither stopped nor deleted.",
		Attributes: map[string]schema.Attribute{
			// The locator attribute named by the codegen JSON's resource_id:
			// Id is the notebook id, which is also the state id. It is
			// Required + RequiresReplace: pointing this resource at another
			// notebook means a new resource.
			"id": schema.StringAttribute{
				Required:    true,
				Description: "Notebook ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. When using a non-default workspace, the workspace ID must be specified; when using the default workspace, there is no need to specify the workspace ID.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneNotebookTimeoutsBlock(ctx),
		},
	}
}

// tioneNotebookTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed (only the attributes carry descriptions), so the block
// description is restored here to keep the schema self-explanatory.
func tioneNotebookTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the notebook to reach the Running status after creation. Default is `15m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the notebook to reach the Running status after an update. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update operations."
		return nested
	}

	return block
}

// Create starts the notebook for the first time. It shares the write path
// with Update because the cloud API exposes a single write operation.
func (r *TioneNotebookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneNotebookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	// Warn instead of error when the notebook is already running: the
	// started state this resource manages is already in place (possibly
	// managed outside Terraform), and starting it again is pointless.
	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(plan.Id.ValueString())
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	current, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil && !errors.Is(err, fwHelper.ErrNotFound) {
		resp.Diagnostics.AddError("Error reading TIONE notebook before create", err.Error())

		return
	}

	if err == nil && notebookRunning(current) {
		resp.Diagnostics.AddWarning(
			"Existing running notebook detected",
			fmt.Sprintf("The TIONE notebook %s is already in the Running status. "+
				"Applying this resource will start it again (a no-op on the cloud side). "+
				"Run `terraform import tencentcloud_tione_notebook.example %s` "+
				"and inspect the plan first if the running state should only be adopted.",
				plan.Id.ValueString(), plan.Id.ValueString()),
		)
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneNotebookStartTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.startNotebook(ctx, service, &plan, timeout, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the notebook state from the cloud.
func (r *TioneNotebookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneNotebookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The state id IS the single locator value (the notebook id).
	service := NewTioneService(r.Client())

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(state.Id.ValueString())
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)
	detail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		// Notebook gone => drop from state so Terraform plans a recreation.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("TIONE notebook %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading TIONE notebook", err.Error())

		return
	}

	// The resource represents the notebook's started state: a notebook that
	// has been stopped (outside Terraform) is treated as "configuration
	// gone" — drop it from state so the next plan recreates the resource and
	// starts the notebook again.
	if notebookStopped(detail) {
		resp.Diagnostics.AddWarning(
			"Notebook stopped",
			fmt.Sprintf("TIONE notebook %s is in the Stopped status, removing from state so it can be started again.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned state. Shares the write path with Create.
func (r *TioneNotebookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneNotebookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TioneNotebookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locator (id) is RequiresReplace, so it can never change here.
	plan.Id = state.Id

	service := NewTioneService(r.Client())

	// Call the write API only when an attribute it covers changed: a plan
	// that differs from the state in the `timeouts` block alone also reaches
	// Update, and starting a notebook without any configuration change is a
	// pointless no-change request.
	if !plan.TiProjectId.Equal(state.TiProjectId) {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultTioneNotebookStartTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		r.startNotebook(ctx, service, &plan, timeout, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The started state
// lives on the notebook itself, so destroying this resource only removes it
// from state — the notebook is neither stopped nor deleted.
func (r *TioneNotebookResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// startNotebook writes the planned state through the StartNotebook API and
// waits for the notebook to reach the Running status, so the started state
// is confirmed on the cloud side before the state is saved. The final state
// carries no cloud-reported Computed value, so no apply-time flatten is
// needed; the id is set in Create and carried through Update from state —
// this apply helper never touches it.
func (r *TioneNotebookResource) startNotebook(ctx context.Context, service TioneService, plan *TioneNotebookResourceModel, timeout time.Duration, diags *diag.Diagnostics) {
	startNotebookRequest := tionev20211111.NewStartNotebookRequest()
	startNotebookRequest.Id = fwHelper.String(plan.Id.ValueString())
	startNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	if err := service.StartNotebook(ctx, startNotebookRequest); err != nil {
		diags.AddError("Error starting TIONE notebook", err.Error())

		return
	}

	if err := service.WaitNotebookRunning(ctx, plan.Id.ValueString(), plan.TiProjectId.ValueString(), timeout); err != nil {
		diags.AddError("Error waiting for TIONE notebook to start", err.Error())

		return
	}
}

// notebookRunning reports whether the notebook is in the Running status.
func notebookRunning(detail *tionev20211111.NotebookDetail) bool {
	return detail != nil && detail.Status != nil && *detail.Status == "Running"
}

// notebookStopped reports whether the notebook is in the Stopped status.
func notebookStopped(detail *tionev20211111.NotebookDetail) bool {
	return detail != nil && detail.Status != nil && *detail.Status == "Stopped"
}
