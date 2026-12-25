package alb

import (
	"context"
	"errors"
	"fmt"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbLoadBalancerBandwidthPackageAttachmentResource{}
	_ resource.ResourceWithImportState = &AlbLoadBalancerBandwidthPackageAttachmentResource{}
	_ resource.ResourceWithModifyPlan  = &AlbLoadBalancerBandwidthPackageAttachmentResource{}
)

// defaultAlbLoadBalancerBandwidthPackageAttachmentTimeout is the built-in
// maximum duration to wait for an asynchronous bandwidth package attach or
// detach task when the user does not override it through the `timeouts` block,
// e.g. `timeouts { create = "20m" }`.
const defaultAlbLoadBalancerBandwidthPackageAttachmentTimeout = 15 * time.Minute

// NewAlbLoadBalancerBandwidthPackageAttachmentResource is the factory
// referenced by tencentcloud/framework/registry.go to register this resource.
func NewAlbLoadBalancerBandwidthPackageAttachmentResource() resource.Resource {
	return &AlbLoadBalancerBandwidthPackageAttachmentResource{}
}

// AlbLoadBalancerBandwidthPackageAttachmentResource implements
// resource.Resource for
// tencentcloud_alb_load_balancer_bandwidth_package_attachment.
//
// The attachment binds a bandwidth package to an application load balancer.
// Both the bind and the unbind API are asynchronous and answer with an empty
// response body: the task is tracked by the request id of the write call
// through DescribeAsyncJobs. The binding itself is read back from the parent
// load balancer detail (LoadBalancerBillingConfig.BandwidthPackageId).
type AlbLoadBalancerBandwidthPackageAttachmentResource struct {
	fw.ResourceWithConfigure
}

// AlbLoadBalancerBandwidthPackageAttachmentResourceModel maps the schema
// attributes; each attribute appears exactly once.
type AlbLoadBalancerBandwidthPackageAttachmentResourceModel struct {
	Id                 types.String           `tfsdk:"id"`
	LoadBalancerId     types.String           `tfsdk:"load_balancer_id"`
	BandwidthPackageId types.String           `tfsdk:"bandwidth_package_id"`
	Timeouts           resourcetimeouts.Value `tfsdk:"timeouts"`
}

func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_load_balancer_bandwidth_package_attachment"
}

func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to attach a bandwidth package to an application load balancer instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `load_balancer_id#bandwidth_package_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "ALB instance ID. The format is alb- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"bandwidth_package_id": schema.StringAttribute{
				Required:    true,
				Description: "Bandwidth package ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albLoadBalancerBandwidthPackageAttachmentTimeoutsBlock(ctx),
		},
	}
}

// albLoadBalancerBandwidthPackageAttachmentTimeoutsBlock builds the `timeouts`
// block from the official terraform-plugin-framework-timeouts module. Both the
// bind and the unbind API are asynchronous, so the create and delete stages
// are configurable.
func albLoadBalancerBandwidthPackageAttachmentTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/delete operations."
		return nested
	}

	return block
}

// ModifyPlan reconciles the `timeouts` plan by duration semantics (see
// fw.TimeoutsModifyPlan): `15m` / `15m0s` / `900s` against the same duration in
// state never diff, while a genuinely different duration - or a `timeouts`
// value absent from state (right after `terraform import`) - keeps the normal
// plan.
//
// Every other attribute of this resource is Required with RequiresReplace, so
// there is no Optional+Computed attribute whose prior state value would have
// to be restored, and the create (no prior state) and destroy (null plan)
// paths are no-ops inside the shared helper.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
}

// Create binds the bandwidth package to the load balancer.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := plan.LoadBalancerId.ValueString()
	bandwidthPackageId := plan.BandwidthPackageId.ValueString()
	if loadBalancerId == "" || bandwidthPackageId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"Both load_balancer_id and bandwidth_package_id are required.",
		)

		return
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbLoadBalancerBandwidthPackageAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	associateBandwidthPackageWithLoadBalancerRequest := albv20251030.NewAssociateBandwidthPackageWithLoadBalancerRequest()
	associateBandwidthPackageWithLoadBalancerRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	associateBandwidthPackageWithLoadBalancerRequest.BandwidthPackageId = fwHelper.String(bandwidthPackageId)
	associateBandwidthPackageWithLoadBalancerRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	requestId, err := service.AssociateBandwidthPackageWithLoadBalancer(ctx, associateBandwidthPackageWithLoadBalancerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error attaching ALB bandwidth package",
			fmt.Sprintf("AssociateBandwidthPackageWithLoadBalancer failed: %v", err),
		)

		return
	}

	plan.Id = types.StringValue(fwHelper.IdFormat(loadBalancerId, bandwidthPackageId))

	// Persist the identity before waiting and reading back so a partial
	// failure still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB bandwidth package attach task",
			fmt.Sprintf("attach task %s wait failed: %v", requestId, err),
		)

		return
	}

	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB load balancer after attaching bandwidth package", err.Error())
		return
	}

	if !albLoadBalancerBandwidthPackageBound(detail, bandwidthPackageId) {
		resp.Diagnostics.AddError(
			"ALB bandwidth package attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the binding from the parent load balancer detail.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	loadBalancerId := parts[0]
	bandwidthPackageId := parts[1]

	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)

	service := NewAlbService(r.Client())

	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB load balancer %s not found, removing bandwidth package attachment %s from state.", loadBalancerId, state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB load balancer bandwidth package attachment", err.Error())
		return
	}

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if !albLoadBalancerBandwidthPackageBound(detail, bandwidthPackageId) {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB bandwidth package attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete unbinds the bandwidth package from the load balancer.
//
// Delete is idempotent for an attachment that is already gone: when the parent
// load balancer no longer exists or its detail no longer carries this bandwidth
// package, the destroy succeeds without calling the unbind API. This mirrors
// the RemoveResource semantics Read uses, so a destroy after an out-of-band
// unbind (or after the parent instance was deleted) converges instead of
// failing on the "bandwidth package id is not valid" error the API answers for
// an attachment that is not there.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	loadBalancerId := parts[0]
	bandwidthPackageId := parts[1]

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbLoadBalancerBandwidthPackageAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	// Preflight the binding before issuing the unbind call. The unbind API is
	// not idempotent: unbinding a bandwidth package that is already detached -
	// or whose parent load balancer has been deleted - fails with a permanent
	// InvalidParameter error. Read already treats both situations as "the
	// attachment is gone", so Delete does the same and succeeds without
	// touching the API.
	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)

	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		// The parent load balancer is confirmed absent, so the binding cannot
		// exist: nothing to unbind and the destroy can complete.
		if errors.Is(err, fwHelper.ErrNotFound) {
			return
		}

		resp.Diagnostics.AddError(
			"Error reading ALB load balancer before detaching bandwidth package",
			fmt.Sprintf("DescribeLoadBalancerDetail failed: %v", err),
		)

		return
	}

	// The detail no longer carries this bandwidth package: it is already
	// detached, so the destroy succeeds and Terraform drops it from state.
	if !albLoadBalancerBandwidthPackageBound(detail, bandwidthPackageId) {
		return
	}

	disassociateBandwidthPackageFromLoadBalancerRequest := albv20251030.NewDisassociateBandwidthPackageFromLoadBalancerRequest()
	disassociateBandwidthPackageFromLoadBalancerRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	disassociateBandwidthPackageFromLoadBalancerRequest.BandwidthPackageId = fwHelper.String(bandwidthPackageId)
	disassociateBandwidthPackageFromLoadBalancerRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	requestId, err := service.DisassociateBandwidthPackageFromLoadBalancer(ctx, disassociateBandwidthPackageFromLoadBalancerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error detaching ALB bandwidth package",
			fmt.Sprintf("DisassociateBandwidthPackageFromLoadBalancer failed: %v", err),
		)

		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB bandwidth package detach task",
			fmt.Sprintf("detach task %s wait failed: %v", requestId, err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `load_balancer_id#bandwidth_package_id`, setting each segment attribute.
func (r *AlbLoadBalancerBandwidthPackageAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("bandwidth_package_id"), parts[1])...)
}

// albLoadBalancerBandwidthPackageBound reports whether the load balancer
// detail carries the given bandwidth package as its binding. The describe API
// is an exact lookup keyed by the instance id, so the binding is present
// exactly when the reported billing configuration names the package.
func albLoadBalancerBandwidthPackageBound(detail *albv20251030.LoadBalancerDetail, bandwidthPackageId string) bool {
	if detail == nil || detail.LoadBalancerBillingConfig == nil {
		return false
	}

	if detail.LoadBalancerBillingConfig.BandwidthPackageId == nil {
		return false
	}

	return *detail.LoadBalancerBillingConfig.BandwidthPackageId == bandwidthPackageId
}
