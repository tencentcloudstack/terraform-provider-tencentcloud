package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbHealthCheckTemplateResource{}
	_ resource.ResourceWithImportState = &AlbHealthCheckTemplateResource{}
)

// NewAlbHealthCheckTemplateResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbHealthCheckTemplateResource() resource.Resource {
	return &AlbHealthCheckTemplateResource{}
}

// AlbHealthCheckTemplateResource implements resource.Resource for
// tencentcloud_alb_health_check_template.
//
// Every health check template API (create / describe / modify / delete) is
// synchronous, so no `timeouts` block is declared and no wait helper is used.
type AlbHealthCheckTemplateResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbHealthCheckTemplateTagModel maps one element of the tags set.
type AlbHealthCheckTemplateTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbHealthCheckTemplateResourceModel maps the schema attributes; each
// attribute appears exactly once.
type AlbHealthCheckTemplateResourceModel struct {
	Id                            types.String `tfsdk:"id"`
	HealthCheckTemplateName       types.String `tfsdk:"health_check_template_name"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckCodes              types.Set    `tfsdk:"health_check_codes"`
	Tags                          types.Set    `tfsdk:"tags"`
}

func (r *AlbHealthCheckTemplateResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_health_check_template"
}

func (r *AlbHealthCheckTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB health check template.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"health_check_template_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check template name. It must be 1-255 characters long and can contain digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).",
			},
			"health_check_protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check protocol. Valid values: - **HTTP** (default): Check whether the server application is healthy by sending HEAD or GET requests to simulate browser access requests. - **HTTPS**: Check whether the server application is healthy by sending HEAD or GET requests to simulate browser access requests. (Data encryption, more secure compared with HTTP.) - **TCP**: Detect whether the server port is alive by sending SYN handshake messages. - **GRPC**: Check whether the server application is healthy by sending a POST or GET request. - **GRPCS**: Check whether the server application is healthy by sending a POST or GET request.",
			},
			"health_check_port": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check access to the backend server port. Value range: **0-65535**. Default value: **0**, which means the backend server port.",
			},
			"health_check_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The interval of health check. Unit: second. Value range: **2**-**300**. Default value: **5**.",
			},
			"health_check_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "timeout period for the health check. Unit: seconds. Valid values: **2**-**60**. Default value: **2**.",
			},
			"health_check_healthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold for determining backend service health. After the health check succeeds consecutively for this number of times, the backend service status changes from **unhealthy** to **healthy**. Value range: **2**-**10**. Default value: **2**.",
			},
			"health_check_unhealthy_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Threshold for determining an unhealthy backend service. The backend service status changes from healthy to unhealthy after the health check fails consecutively for this number of times. Value range: **2**-**10**. Default value: **2**.",
			},
			"health_check_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check method. Valid values: - **GET** - **HEAD** (default value) > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
			},
			"health_check_path": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Forwarding rule path for health check. Length: **1-80** characters. Only can use letters, numbers, characters `-/.%?#&=` as well as extended characters `_;~!()*[]@$^:',+`. The URL must start with a forward slash (/). > The forwarding rule path parameter takes effect only when **HealthCheckProtocol** is **HTTP/HTTPS/GRPC/GRPCS**.",
			},
			"health_check_host": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check domain name. Use 1-255 lowercase letters, digits, hyphens, or periods. This field applies to **HTTP**, **HTTPS**, **GRPC**, and **GRPCS**. When creating a template with the default **HTTP** protocol, set `health_check_host` explicitly. Otherwise, the API returns `MissingParameter` for `HealthCheckHost`.",
			},
			"health_check_http_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "HTTP version for health check. Value: - **HTTP1.1** (default) - **HTTP1.0** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
			},
			"health_check_codes": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Health check status code. Value: - When the health check protocol is **HTTP/HTTPS**: - **http_1xx** - **http_2xx** (default value) - **http_3xx** - **http_4xx** - **http_5xx** - When the health check protocol is **GRPC/GRPCS**: the default value is **12**, the value range is **0-99**, and the input value can be a numerical value, multiple values, a range, or a composite, for example: - **\"20\"** - **\"0-99\"**.",
			},
			// Tags are only accepted by CreateHealthCheckTemplate: no update API
			// covers them, so a user-configured change replaces the resource
			// (Optional+Computed takes RequiresReplaceIfConfigured WITH
			// UseStateForUnknown, conventions section 2 rule 9).
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.",
						},
					},
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *AlbHealthCheckTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createHealthCheckTemplateRequest := albv20251030.NewCreateHealthCheckTemplateRequest()
	createHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
	createHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
	createHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
	createHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
	createHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
	createHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
	createHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)
	createHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
	createHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
	createHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
	createHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
	createHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	createHealthCheckTemplateRequest.Tags = expandAlbHealthCheckTemplateTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	healthCheckTemplateId, err := service.CreateHealthCheckTemplate(ctx, createHealthCheckTemplateRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			fmt.Sprintf("CreateHealthCheckTemplate failed: %v", err),
		)

		return
	}

	if healthCheckTemplateId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB health check template",
			"CreateHealthCheckTemplate returned an empty health check template id.",
		)

		return
	}

	plan.Id = types.StringValue(healthCheckTemplateId)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable health check template in state. The persisted copy
	// has its unknown computed values normalized to null (state can never hold
	// an unknown); the plan itself keeps them unknown so the read-back below can
	// adopt the cloud answer for exactly those attributes.
	persisted := plan
	normalizeAlbHealthCheckTemplateComputedUnknowns(&persisted)

	resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after create", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)

	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after create",
			fmt.Sprintf("health check template %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	// The apply read-back keeps every value the plan already knows and only
	// adopts the cloud answer for the attributes that were unknown at plan
	// time, so the persisted state always matches the plan.
	applyAlbHealthCheckTemplateCloudValues(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbHealthCheckTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)

	// The describe API is list-shaped: "no match for the tracked id" is the
	// confirmed not-found signal, and the resource is dropped from state so
	// that Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB health check template %s not found, removing from state.", healthCheckTemplateId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbHealthCheckTemplateModel(ctx, &state, item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. ModifyHealthCheckTemplate covers
// every configurable attribute except tags (create-only, replace on change),
// so the write API is called only when one of the covered attributes changed;
// the read-back always runs.
func (r *AlbHealthCheckTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// A planned UNKNOWN value is not a change: the framework marks a
	// config-omitted Optional+Computed attribute unknown whenever the plan
	// changes, and unknown never Equal()s the known prior state.
	templateChanged := albHealthCheckTemplateAttrChanged(plan, state)

	if templateChanged {
		modifyHealthCheckTemplateRequest := albv20251030.NewModifyHealthCheckTemplateRequest()
		modifyHealthCheckTemplateRequest.HealthCheckTemplateId = fwHelper.String(healthCheckTemplateId)
		modifyHealthCheckTemplateRequest.HealthCheckTemplateName = fwHelper.StringPointerFromValue(plan.HealthCheckTemplateName)
		modifyHealthCheckTemplateRequest.HealthCheckProtocol = fwHelper.StringPointerFromValue(plan.HealthCheckProtocol)
		modifyHealthCheckTemplateRequest.HealthCheckPort = fwHelper.Uint64PointerFromValue(plan.HealthCheckPort)
		modifyHealthCheckTemplateRequest.HealthCheckInterval = fwHelper.Uint64PointerFromValue(plan.HealthCheckInterval)
		modifyHealthCheckTemplateRequest.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(plan.HealthCheckTimeout)
		modifyHealthCheckTemplateRequest.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckHealthyThreshold)
		modifyHealthCheckTemplateRequest.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(plan.HealthCheckUnhealthyThreshold)
		modifyHealthCheckTemplateRequest.HealthCheckMethod = fwHelper.StringPointerFromValue(plan.HealthCheckMethod)
		modifyHealthCheckTemplateRequest.HealthCheckPath = fwHelper.StringPointerFromValue(plan.HealthCheckPath)
		modifyHealthCheckTemplateRequest.HealthCheckHost = fwHelper.StringPointerFromValue(plan.HealthCheckHost)
		modifyHealthCheckTemplateRequest.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(plan.HealthCheckHttpVersion)
		modifyHealthCheckTemplateRequest.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, plan.HealthCheckCodes, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyHealthCheckTemplate(ctx, modifyHealthCheckTemplateRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB health check template",
				fmt.Sprintf("ModifyHealthCheckTemplate failed: %v", err),
			)

			return
		}
	}

	describeHealthCheckTemplatesRequest := albv20251030.NewDescribeHealthCheckTemplatesRequest()
	describeHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	healthCheckTemplates, err := service.DescribeHealthCheckTemplates(ctx, describeHealthCheckTemplatesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB health check template after update", err.Error())
		return
	}

	item := findAlbHealthCheckTemplate(healthCheckTemplates, healthCheckTemplateId)

	if item == nil {
		resp.Diagnostics.AddError(
			"ALB health check template not readable after update",
			fmt.Sprintf("health check template %s was updated but cannot be read back", healthCheckTemplateId),
		)

		return
	}

	plan.Id = state.Id
	applyAlbHealthCheckTemplateCloudValues(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbHealthCheckTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbHealthCheckTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	healthCheckTemplateId := state.Id.ValueString()

	deleteHealthCheckTemplatesRequest := albv20251030.NewDeleteHealthCheckTemplatesRequest()
	deleteHealthCheckTemplatesRequest.HealthCheckTemplateIds = []*string{fwHelper.String(healthCheckTemplateId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteHealthCheckTemplates(ctx, deleteHealthCheckTemplatesRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB health check template",
			fmt.Sprintf("DeleteHealthCheckTemplates failed: %v", err),
		)

		return
	}
}

// findAlbHealthCheckTemplate picks this resource's own item from a describe
// list: the describe API is list-shaped, so "no match for the tracked id" is
// the confirmed not-found signal judged by the caller.
func findAlbHealthCheckTemplate(templates []*albv20251030.HealthCheckTemplate, healthCheckTemplateId string) *albv20251030.HealthCheckTemplate {
	for _, template := range templates {
		if template.HealthCheckTemplateId != nil && *template.HealthCheckTemplateId == healthCheckTemplateId {
			return template
		}
	}

	return nil
}

// albHealthCheckTemplateAttrChanged reports whether any attribute covered by
// ModifyHealthCheckTemplate changed between the plan and the state.
func albHealthCheckTemplateAttrChanged(plan, state AlbHealthCheckTemplateResourceModel) bool {
	if !plan.HealthCheckTemplateName.IsUnknown() && !plan.HealthCheckTemplateName.Equal(state.HealthCheckTemplateName) {
		return true
	}

	if !plan.HealthCheckProtocol.IsUnknown() && !plan.HealthCheckProtocol.Equal(state.HealthCheckProtocol) {
		return true
	}

	if !plan.HealthCheckPort.IsUnknown() && !plan.HealthCheckPort.Equal(state.HealthCheckPort) {
		return true
	}

	if !plan.HealthCheckInterval.IsUnknown() && !plan.HealthCheckInterval.Equal(state.HealthCheckInterval) {
		return true
	}

	if !plan.HealthCheckTimeout.IsUnknown() && !plan.HealthCheckTimeout.Equal(state.HealthCheckTimeout) {
		return true
	}

	if !plan.HealthCheckHealthyThreshold.IsUnknown() && !plan.HealthCheckHealthyThreshold.Equal(state.HealthCheckHealthyThreshold) {
		return true
	}

	if !plan.HealthCheckUnhealthyThreshold.IsUnknown() && !plan.HealthCheckUnhealthyThreshold.Equal(state.HealthCheckUnhealthyThreshold) {
		return true
	}

	if !plan.HealthCheckMethod.IsUnknown() && !plan.HealthCheckMethod.Equal(state.HealthCheckMethod) {
		return true
	}

	if !plan.HealthCheckPath.IsUnknown() && !plan.HealthCheckPath.Equal(state.HealthCheckPath) {
		return true
	}

	if !plan.HealthCheckHost.IsUnknown() && !plan.HealthCheckHost.Equal(state.HealthCheckHost) {
		return true
	}

	if !plan.HealthCheckHttpVersion.IsUnknown() && !plan.HealthCheckHttpVersion.Equal(state.HealthCheckHttpVersion) {
		return true
	}

	if !plan.HealthCheckCodes.IsUnknown() && !plan.HealthCheckCodes.Equal(state.HealthCheckCodes) {
		return true
	}

	return false
}

// refreshAlbHealthCheckTemplateModel copies the cloud-side values into the
// model during a Read refresh. User-configurable attributes keep the previous
// value when the cloud omits them, so a refresh never fabricates a diff.
func refreshAlbHealthCheckTemplateModel(ctx context.Context, m *AlbHealthCheckTemplateResourceModel, item *albv20251030.HealthCheckTemplate) diag.Diagnostics {
	var diags diag.Diagnostics

	if item == nil {
		return diags
	}

	if item.HealthCheckTemplateId != nil && *item.HealthCheckTemplateId != "" {
		m.Id = types.StringValue(*item.HealthCheckTemplateId)
	}

	m.HealthCheckTemplateName = fwHelper.StringValueOrPrev(item.HealthCheckTemplateName, m.HealthCheckTemplateName)
	m.HealthCheckProtocol = fwHelper.StringValueOrPrev(item.HealthCheckProtocol, m.HealthCheckProtocol)
	m.HealthCheckPort = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckPort, m.HealthCheckPort)
	m.HealthCheckInterval = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckInterval, m.HealthCheckInterval)
	m.HealthCheckTimeout = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckTimeout, m.HealthCheckTimeout)
	m.HealthCheckHealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckHealthyThreshold, m.HealthCheckHealthyThreshold)
	m.HealthCheckUnhealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(item.HealthCheckUnhealthyThreshold, m.HealthCheckUnhealthyThreshold)
	m.HealthCheckMethod = fwHelper.StringValueOrPrev(item.HealthCheckMethod, m.HealthCheckMethod)
	m.HealthCheckPath = fwHelper.StringValueOrPrev(item.HealthCheckPath, m.HealthCheckPath)
	m.HealthCheckHost = fwHelper.StringValueOrPrev(item.HealthCheckHost, m.HealthCheckHost)
	m.HealthCheckHttpVersion = fwHelper.StringValueOrPrev(item.HealthCheckHttpVersion, m.HealthCheckHttpVersion)

	m.HealthCheckCodes = fwHelper.SetFromPointersOrPrev[string](ctx, types.StringType, item.HealthCheckCodes, m.HealthCheckCodes, &diags)
	m.Tags = flattenAlbHealthCheckTemplateTags(ctx, item.Tags, m.Tags, &diags)

	return diags
}

// applyAlbHealthCheckTemplateCloudValues merges the cloud answer into a model
// that is about to be persisted after an apply. Attributes whose plan value is
// already known keep that value verbatim (the plan-equality invariant of the
// apply read-back); only attributes that were unknown at plan time adopt the
// cloud answer, so no unknown value can leak into the state. Drift is reported
// by Read instead.
func applyAlbHealthCheckTemplateCloudValues(ctx context.Context, m *AlbHealthCheckTemplateResourceModel, item *albv20251030.HealthCheckTemplate, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.HealthCheckTemplateName.IsUnknown() {
		m.HealthCheckTemplateName = fwHelper.StringPointerValueOrNull(item.HealthCheckTemplateName)
	}

	if m.HealthCheckProtocol.IsUnknown() {
		m.HealthCheckProtocol = fwHelper.StringPointerValueOrNull(item.HealthCheckProtocol)
	}

	if m.HealthCheckPort.IsUnknown() {
		m.HealthCheckPort = fwHelper.Int64ValueFromUint(item.HealthCheckPort)
	}

	if m.HealthCheckInterval.IsUnknown() {
		m.HealthCheckInterval = fwHelper.Int64ValueFromUint(item.HealthCheckInterval)
	}

	if m.HealthCheckTimeout.IsUnknown() {
		m.HealthCheckTimeout = fwHelper.Int64ValueFromUint(item.HealthCheckTimeout)
	}

	if m.HealthCheckHealthyThreshold.IsUnknown() {
		m.HealthCheckHealthyThreshold = fwHelper.Int64ValueFromUint(item.HealthCheckHealthyThreshold)
	}

	if m.HealthCheckUnhealthyThreshold.IsUnknown() {
		m.HealthCheckUnhealthyThreshold = fwHelper.Int64ValueFromUint(item.HealthCheckUnhealthyThreshold)
	}

	if m.HealthCheckMethod.IsUnknown() {
		m.HealthCheckMethod = fwHelper.StringPointerValueOrNull(item.HealthCheckMethod)
	}

	if m.HealthCheckPath.IsUnknown() {
		m.HealthCheckPath = fwHelper.StringPointerValueOrNull(item.HealthCheckPath)
	}

	if m.HealthCheckHost.IsUnknown() {
		m.HealthCheckHost = fwHelper.StringPointerValueOrNull(item.HealthCheckHost)
	}

	if m.HealthCheckHttpVersion.IsUnknown() {
		m.HealthCheckHttpVersion = fwHelper.StringPointerValueOrNull(item.HealthCheckHttpVersion)
	}

	if m.HealthCheckCodes.IsUnknown() {
		m.HealthCheckCodes = fwHelper.SetFromPointers[string](ctx, types.StringType, item.HealthCheckCodes, diags)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenAlbHealthCheckTemplateTags(ctx, item.Tags, types.SetNull(types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes()}), diags)
	}
}

// normalizeAlbHealthCheckTemplateComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeAlbHealthCheckTemplateComputedUnknowns(m *AlbHealthCheckTemplateResourceModel) {
	if m.HealthCheckTemplateName.IsUnknown() {
		m.HealthCheckTemplateName = types.StringNull()
	}

	if m.HealthCheckProtocol.IsUnknown() {
		m.HealthCheckProtocol = types.StringNull()
	}

	if m.HealthCheckPort.IsUnknown() {
		m.HealthCheckPort = types.Int64Null()
	}

	if m.HealthCheckInterval.IsUnknown() {
		m.HealthCheckInterval = types.Int64Null()
	}

	if m.HealthCheckTimeout.IsUnknown() {
		m.HealthCheckTimeout = types.Int64Null()
	}

	if m.HealthCheckHealthyThreshold.IsUnknown() {
		m.HealthCheckHealthyThreshold = types.Int64Null()
	}

	if m.HealthCheckUnhealthyThreshold.IsUnknown() {
		m.HealthCheckUnhealthyThreshold = types.Int64Null()
	}

	if m.HealthCheckMethod.IsUnknown() {
		m.HealthCheckMethod = types.StringNull()
	}

	if m.HealthCheckPath.IsUnknown() {
		m.HealthCheckPath = types.StringNull()
	}

	if m.HealthCheckHost.IsUnknown() {
		m.HealthCheckHost = types.StringNull()
	}

	if m.HealthCheckHttpVersion.IsUnknown() {
		m.HealthCheckHttpVersion = types.StringNull()
	}

	if m.HealthCheckCodes.IsUnknown() {
		m.HealthCheckCodes = types.SetNull(types.StringType)
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes()})
	}
}

// albHealthCheckTemplateTagAttrTypes mirrors the element type of the tags set.
func albHealthCheckTemplateTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// expandAlbHealthCheckTemplateTags converts the tag set into the SDK request
// list.
func expandAlbHealthCheckTemplateTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbHealthCheckTemplateTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.TagInfo, 0, len(models))
	for _, model := range models {
		item := &albv20251030.TagInfo{}
		if !model.TagKey.IsNull() && !model.TagKey.IsUnknown() {
			item.TagKey = model.TagKey.ValueStringPointer()
		}

		if !model.TagValue.IsNull() && !model.TagValue.IsUnknown() {
			item.TagValue = model.TagValue.ValueStringPointer()
		}

		items = append(items, item)
	}

	return items
}

// flattenAlbHealthCheckTemplateTags converts the cloud answer into the tags
// set, keeping the previous value when the cloud omits the list.
func flattenAlbHealthCheckTemplateTags(ctx context.Context, cloud []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.SetNull(types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes()})
		}

		return prev
	}

	models := make([]AlbHealthCheckTemplateTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbHealthCheckTemplateTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	elemType := types.ObjectType{AttrTypes: albHealthCheckTemplateTagAttrTypes()}
	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(elemType)
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}
