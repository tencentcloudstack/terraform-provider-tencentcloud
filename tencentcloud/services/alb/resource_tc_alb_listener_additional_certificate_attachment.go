package alb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// albListenerAdditionalCertificateServerType is the certificate type passed to
// DescribeListenerCertificates when looking up a server certificate binding.
// Additional certificates (IsDefault = false) are server certificates; the
// describe API requires the certificate type as a mandatory filter.
const albListenerAdditionalCertificateServerType = "SVR"

// defaultAlbListenerAdditionalCertificateAsyncTimeout is the built-in maximum
// duration to wait for an asynchronous additional certificate task when the
// user does not override it through the `timeouts` block, e.g.
// `timeouts { create = "20m" }`.
const defaultAlbListenerAdditionalCertificateAsyncTimeout = 15 * time.Minute

// Compile-time interface assertions. Only assert the extension interfaces; the
// base resource.Resource interface is checked implicitly by the factory return
// value.
var (
	_ resource.ResourceWithConfigure   = &AlbListenerAdditionalCertificateAttachmentResource{}
	_ resource.ResourceWithImportState = &AlbListenerAdditionalCertificateAttachmentResource{}
	_ resource.ResourceWithModifyPlan  = &AlbListenerAdditionalCertificateAttachmentResource{}
)

// NewAlbListenerAdditionalCertificateAttachmentResource is the factory
// referenced by tencentcloud/framework/registry.go to register this resource.
func NewAlbListenerAdditionalCertificateAttachmentResource() resource.Resource {
	return &AlbListenerAdditionalCertificateAttachmentResource{}
}

// AlbListenerAdditionalCertificateAttachmentResource implements
// resource.Resource for tencentcloud_alb_listener_additional_certificate_attachment.
//
// The attachment binds one additional certificate to an ALB listener. Bind and
// unbind are both asynchronous: the write APIs return only a RequestId, which
// DescribeAsyncJobs polls until the job reaches a terminal state.
type AlbListenerAdditionalCertificateAttachmentResource struct {
	fw.ResourceWithConfigure
}

// AlbListenerAdditionalCertificateAttachmentResourceModel maps the schema
// attributes; each attribute appears exactly once.
type AlbListenerAdditionalCertificateAttachmentResourceModel struct {
	Id             types.String           `tfsdk:"id"`
	Timeouts       resourcetimeouts.Value `tfsdk:"timeouts"`
	LoadBalancerId types.String           `tfsdk:"load_balancer_id"`
	ListenerId     types.String           `tfsdk:"listener_id"`
	CertificateId  types.String           `tfsdk:"certificate_id"`
}

func (r *AlbListenerAdditionalCertificateAttachmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_listener_additional_certificate_attachment"
}

func (r *AlbListenerAdditionalCertificateAttachmentResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an additional certificate attached to an Application Load Balancer listener.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the attachment, formatted as `load_balancer_id#listener_id#certificate_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "CLB instance ID. The format is alb- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"listener_id": schema.StringAttribute{
				Required:    true,
				Description: "Listener ID, in the format of lst- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"certificate_id": schema.StringAttribute{
				Required:    true,
				Description: "Certificate ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albListenerAdditionalCertificateTimeoutsBlock(ctx),
		},
	}
}

// albListenerAdditionalCertificateTimeoutsBlock builds the `timeouts` block
// from the official terraform-plugin-framework-timeouts module. Both the bind
// and the unbind APIs are asynchronous, so the create and delete stages are
// configurable.
func albListenerAdditionalCertificateTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `15m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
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
func (r *AlbListenerAdditionalCertificateAttachmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
}

// Create binds the additional certificate to the listener.
func (r *AlbListenerAdditionalCertificateAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbListenerAdditionalCertificateAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := plan.LoadBalancerId.ValueString()
	listenerId := plan.ListenerId.ValueString()
	certificateId := plan.CertificateId.ValueString()
	if loadBalancerId == "" || listenerId == "" || certificateId == "" {
		resp.Diagnostics.AddError(
			"Missing attachment identifiers",
			"load_balancer_id, listener_id and certificate_id are all required.",
		)

		return
	}

	associateListenerAdditionalCertificatesRequest := albv20251030.NewAssociateListenerAdditionalCertificatesRequest()
	associateListenerAdditionalCertificatesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	associateListenerAdditionalCertificatesRequest.ListenerId = fwHelper.String(listenerId)
	associateListenerAdditionalCertificatesRequest.CertificateIds = []*string{fwHelper.String(certificateId)}
	associateListenerAdditionalCertificatesRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbListenerAdditionalCertificateAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	requestId, err := service.AssociateListenerAdditionalCertificates(ctx, associateListenerAdditionalCertificatesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error attaching ALB listener additional certificate",
			fmt.Sprintf("AssociateListenerAdditionalCertificates failed: %v", err),
		)

		return
	}

	// The composite id holds exactly the segments the describe/unbind APIs
	// address, joined parent-first: load_balancer_id#listener_id#certificate_id.
	plan.Id = types.StringValue(fwHelper.IdFormat(loadBalancerId, listenerId, certificateId))

	// Persist the identity before waiting and reading back so a partial
	// failure still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB listener additional certificate attach task",
			fmt.Sprintf("attachment task wait failed: %v", err),
		)

		return
	}

	describeListenerCertificatesRequest := newAlbListenerCertificatesRequest(loadBalancerId, listenerId)
	certificates, err := service.DescribeListenerCertificates(ctx, describeListenerCertificatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener additional certificate attachment after create", err.Error())
		return
	}

	item := findAlbListenerAdditionalCertificate(certificates, certificateId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB listener additional certificate attachment not readable after create",
			fmt.Sprintf("attachment %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the attachment from the listener certificate describe API.
func (r *AlbListenerAdditionalCertificateAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbListenerAdditionalCertificateAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	loadBalancerId := parts[0]
	listenerId := parts[1]
	certificateId := parts[2]

	describeListenerCertificatesRequest := newAlbListenerCertificatesRequest(loadBalancerId, listenerId)

	service := NewAlbService(r.Client())

	certificates, err := service.DescribeListenerCertificates(ctx, describeListenerCertificatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener additional certificate attachment", err.Error())
		return
	}

	item := findAlbListenerAdditionalCertificate(certificates, certificateId)

	// "Binding absent in the response" => not found => drop from state so
	// Terraform plans a recreation. Never error in this case.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB listener additional certificate attachment %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.LoadBalancerId = fwHelper.StringValueOrPrev(fwHelper.String(loadBalancerId), state.LoadBalancerId)
	state.ListenerId = fwHelper.StringValueOrPrev(fwHelper.String(listenerId), state.ListenerId)
	state.CertificateId = fwHelper.StringValueOrPrev(fwHelper.String(certificateId), state.CertificateId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. Every configurable
// attribute is RequiresReplace, so Terraform destroys and recreates the
// attachment instead of calling this; it only persists the plan unchanged.
func (r *AlbListenerAdditionalCertificateAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbListenerAdditionalCertificateAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete unbinds the additional certificate from the listener.
func (r *AlbListenerAdditionalCertificateAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbListenerAdditionalCertificateAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	loadBalancerId := parts[0]
	listenerId := parts[1]
	certificateId := parts[2]

	disassociateListenerAdditionalCertificatesRequest := albv20251030.NewDisassociateListenerAdditionalCertificatesRequest()
	disassociateListenerAdditionalCertificatesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	disassociateListenerAdditionalCertificatesRequest.ListenerId = fwHelper.String(listenerId)
	disassociateListenerAdditionalCertificatesRequest.CertificateIds = []*string{fwHelper.String(certificateId)}
	disassociateListenerAdditionalCertificatesRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbListenerAdditionalCertificateAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	requestId, err := service.DisassociateListenerAdditionalCertificates(ctx, disassociateListenerAdditionalCertificatesRequest)
	if err != nil {
		// Detaching an already-absent binding succeeds idempotently
		// (the cloud reports it as ResourceNotFound or
		// UnsupportedOperation.CertificateNotBound; both are translated
		// to the shared sentinel by the service layer).
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB listener additional certificate %s is not bound to listener %s, skipping detach.", certificateId, listenerId),
			)

			return
		}

		resp.Diagnostics.AddError(
			"Error detaching ALB listener additional certificate",
			fmt.Sprintf("DisassociateListenerAdditionalCertificates failed: %v", err),
		)

		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB listener additional certificate detach task",
			fmt.Sprintf("attachment task wait failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `load_balancer_id#listener_id#certificate_id`, setting each segment attribute.
func (r *AlbListenerAdditionalCertificateAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("listener_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("certificate_id"), parts[2])...)
}

// newAlbListenerCertificatesRequest builds the describe request addressing the
// certificates bound to one listener. Additional certificates are server
// certificates, so the mandatory CertificateType filter is fixed to SVR.
func newAlbListenerCertificatesRequest(loadBalancerId string, listenerId string) *albv20251030.DescribeListenerCertificatesRequest {
	describeListenerCertificatesRequest := albv20251030.NewDescribeListenerCertificatesRequest()
	describeListenerCertificatesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	describeListenerCertificatesRequest.ListenerId = fwHelper.String(listenerId)
	describeListenerCertificatesRequest.CertificateType = fwHelper.String(albListenerAdditionalCertificateServerType)
	describeListenerCertificatesRequest.MaxResults = fwHelper.Uint64(uint64(100))

	return describeListenerCertificatesRequest
}

// findAlbListenerAdditionalCertificate picks this attachment's own binding
// from the listener certificate list. Additional certificates are the entries
// flagged IsDefault = false; the default certificate of the listener is never
// an attachment.
func findAlbListenerAdditionalCertificate(certificates []*albv20251030.CertificateInfo, certificateId string) *albv20251030.CertificateInfo {
	for _, item := range certificates {
		if item == nil || item.CertificateId == nil || *item.CertificateId != certificateId {
			continue
		}

		if item.IsDefault != nil && *item.IsDefault {
			return nil
		}

		return item
	}

	return nil
}
