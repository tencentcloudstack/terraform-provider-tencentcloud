package alb

import (
	"context"
	"fmt"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbTargetGroupResource{}
	_ resource.ResourceWithImportState = &AlbTargetGroupResource{}
	_ resource.ResourceWithModifyPlan  = &AlbTargetGroupResource{}
)

// albTargetGroupHealthCheckHostRequired is the local version of the cloud
// validation that the ALB CreateTargetGroup / ModifyTargetGroupAttributes
// APIs enforce but never documented: with `health_check_enabled = true` the
// request MUST carry `health_check_host`, otherwise the asynchronous job is
// rejected with `MissingParameter: Lack of parameter HealthCheckHost` AFTER
// the target group itself has been created (a half-created resource that only
// a manual `terraform destroy` cleans up). Surfacing the rule as a config
// validator fails the plan before any write happens.
//
// Three shapes are handled:
//   - the whole `health_check_config` object omitted (null): the cloud default
//     creates the target group with health checks ENABLED and no host, which is
//     exactly the rejected request, so omitting the object is an error too —
//     the user must state `health_check_enabled = false` or pass a complete
//     block with `health_check_host`;
//   - `health_check_enabled = true` with `health_check_protocol = "TCP"`: the
//     cloud accepts it without a host (a TCP probe carries no HTTP Host
//     header), so the validator lets it through;
//   - `health_check_enabled = true` with any other protocol (the default HTTP
//     included) needs `health_check_host`.
//
// Unknown values (interpolated configuration) are deferred as usual: the
// validator cannot know the value yet and must not reject a valid config.
func NewAlbTargetGroupHealthCheckHostRequired() validator.Object {
	return albTargetGroupHealthCheckHostRequired{}
}

type albTargetGroupHealthCheckHostRequired struct{}

var _ validator.Object = albTargetGroupHealthCheckHostRequired{}

func (v albTargetGroupHealthCheckHostRequired) Description(_ context.Context) string {
	return "health_check_config must be set explicitly (health_check_enabled = false, or health_check_enabled = true with health_check_host unless health_check_protocol is TCP): the ALB API rejects an enabled health check without a health check domain."
}

func (v albTargetGroupHealthCheckHostRequired) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v albTargetGroupHealthCheckHostRequired) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	// An unknown object comes from an interpolated configuration: defer.
	if req.ConfigValue.IsUnknown() {
		return
	}

	// An omitted object leaves the cloud default in charge, and that default
	// enables the health check with no host: the create succeeds while the
	// async job is rejected afterwards. Fail the plan instead of leaking a
	// half-created target group.
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.Append(validatordiag.InvalidAttributeCombinationDiagnostic(
			req.Path,
			fmt.Sprintf("health_check_config must be set explicitly: the ALB API creates the target group with health checks enabled by default, and an enabled health check without health_check_host is rejected asynchronously (MissingParameter: Lack of parameter HealthCheckHost) after the target group has already been created. Add a health_check_config block with health_check_enabled = false, or with health_check_enabled = true and health_check_host = \"example.com\" (health_check_protocol = \"TCP\" needs no host)"),
		))

		return
	}

	var config AlbTargetGroupHealthCheckConfigModel
	resp.Diagnostics.Append(req.ConfigValue.As(context.Background(), &config, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.HealthCheckEnabled.IsUnknown() || !config.HealthCheckEnabled.ValueBool() {
		return
	}

	// The cloud accepts an enabled health check without a host when the health
	// check protocol is TCP: there is no HTTP Host header to send. An unknown
	// protocol is deferred (it may still resolve to TCP).
	if config.HealthCheckProtocol.IsUnknown() {
		return
	}
	if !config.HealthCheckProtocol.IsNull() && config.HealthCheckProtocol.ValueString() == "TCP" {
		return
	}

	if config.HealthCheckHost.IsNull() || config.HealthCheckHost.IsUnknown() {
		resp.Diagnostics.Append(validatordiag.InvalidAttributeCombinationDiagnostic(
			req.Path,
			fmt.Sprintf("health_check_host must be set when health_check_enabled is true: the ALB API rejects an enabled health check without a health check domain (MissingParameter: Lack of parameter HealthCheckHost); set %s.health_check_host in the configuration, or use health_check_protocol = \"TCP\" which needs no host", req.Path),
		))
	}
}

// defaultAlbTargetGroupAsyncTimeout is the built-in maximum duration to wait
// for an asynchronous target group task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "30m" }`.
const defaultAlbTargetGroupAsyncTimeout = 15 * time.Minute

// NewAlbTargetGroupResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbTargetGroupResource() resource.Resource {
	return &AlbTargetGroupResource{}
}

// AlbTargetGroupResource implements resource.Resource for
// tencentcloud_alb_target_group.
//
// Every target group write API (create / modify attributes / delete) is
// asynchronous: each write returns a RequestId that addresses a job reported
// by DescribeAsyncJobs, so every write is followed by a job-status wait.
type AlbTargetGroupResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbTargetGroupHealthCheckConfigModel maps the health_check_config object.
type AlbTargetGroupHealthCheckConfigModel struct {
	HealthCheckEnabled            types.Bool   `tfsdk:"health_check_enabled"`
	HealthCheckCodes              types.Set    `tfsdk:"health_check_codes"`
	HealthCheckHealthyThreshold   types.Int64  `tfsdk:"health_check_healthy_threshold"`
	HealthCheckHost               types.String `tfsdk:"health_check_host"`
	HealthCheckHttpVersion        types.String `tfsdk:"health_check_http_version"`
	HealthCheckInterval           types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckMethod             types.String `tfsdk:"health_check_method"`
	HealthCheckPath               types.String `tfsdk:"health_check_path"`
	HealthCheckPort               types.Int64  `tfsdk:"health_check_port"`
	HealthCheckProtocol           types.String `tfsdk:"health_check_protocol"`
	HealthCheckTimeout            types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckUnhealthyThreshold types.Int64  `tfsdk:"health_check_unhealthy_threshold"`
}

// AlbTargetGroupStickySessionConfigModel maps the sticky_session_config
// object.
type AlbTargetGroupStickySessionConfigModel struct {
	StickySessionEnabled types.Bool   `tfsdk:"sticky_session_enabled"`
	Cookie               types.String `tfsdk:"cookie"`
	CookieTimeout        types.Int64  `tfsdk:"cookie_timeout"`
	StickySessionType    types.String `tfsdk:"sticky_session_type"`
}

// AlbTargetGroupTagModel maps one element of the tags set.
type AlbTargetGroupTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbTargetGroupResourceModel maps the schema attributes; each attribute
// appears exactly once.
type AlbTargetGroupResourceModel struct {
	Id                  types.String           `tfsdk:"id"`
	Timeouts            resourcetimeouts.Value `tfsdk:"timeouts"`
	TargetType          types.String           `tfsdk:"target_type"`
	VpcId               types.String           `tfsdk:"vpc_id"`
	Protocol            types.String           `tfsdk:"protocol"`
	TargetGroupName     types.String           `tfsdk:"target_group_name"`
	SchedulerAlgorithm  types.String           `tfsdk:"scheduler_algorithm"`
	KeepaliveEnabled    types.Bool             `tfsdk:"keepalive_enabled"`
	HealthCheckConfig   types.Object           `tfsdk:"health_check_config"`
	StickySessionConfig types.Object           `tfsdk:"sticky_session_config"`
	Tags                types.Set              `tfsdk:"tags"`
}

func (r *AlbTargetGroupResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_target_group"
}

// ModifyPlan restores the prior state value for every attribute the
// configuration leaves unset.
//
// The framework marks every config-null Computed attribute unknown whenever
// the proposed plan differs from the prior state (MarkComputedNilsAsUnknown).
// For an Optional+Computed attribute that means an attribute the user never
// wrote — protocol, target_group_name, scheduler_algorithm,
// keepalive_enabled, health_check_config, sticky_session_config, tags — is
// planned `-> (known after apply)` on every run, so the plan shows a change
// forever and never converges (the resource is not actually modified, because
// Update skips unknown values, but the diff is permanent).
//
// Restoring the state value when the configuration omits the attribute gives
// it plain Computed semantics: the cloud-populated value stays in state, and
// only a real configuration change produces a diff. Unknown configuration
// values (interpolated expressions) and the create path (no prior state) are
// left untouched, as is the destroy path (null plan).
//
// The `timeouts` block is reconciled by the shared fw.TimeoutsModifyPlan
// helper, so equivalent duration spellings (`15m` vs `15m0s` vs `900s`)
// never diff either.
func (r *AlbTargetGroupResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// The shared helper first: it keeps the state spelling of a `timeouts`
	// stage whose configured duration equals the recorded one (`15m` vs
	// `15m0s`), so the attribute restoration below never has to look at the
	// block. It appends nothing when the block is absent or null, and it
	// covers the create (no prior state) and destroy (null plan) no-ops by
	// itself.
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create (no prior state) and destroy (null plan): nothing to restore.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The helper above already rewrote the plan's `timeouts` block; read it
	// back into the model so the final resp.Plan.Set below persists the
	// reconciled spelling instead of overwriting it with req.Plan's literal.
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("timeouts"), &plan.Timeouts)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.TargetGroupName.IsNull() && plan.TargetGroupName.IsUnknown() {
		plan.TargetGroupName = state.TargetGroupName
	}
	if config.SchedulerAlgorithm.IsNull() && plan.SchedulerAlgorithm.IsUnknown() {
		plan.SchedulerAlgorithm = state.SchedulerAlgorithm
	}
	if config.KeepaliveEnabled.IsNull() && plan.KeepaliveEnabled.IsUnknown() {
		plan.KeepaliveEnabled = state.KeepaliveEnabled
	}

	plan.HealthCheckConfig = albTargetGroupKeepPriorObject(plan.HealthCheckConfig, state.HealthCheckConfig, config.HealthCheckConfig, &resp.Diagnostics)
	plan.HealthCheckConfig = albTargetGroupClearHostForTCP(plan.HealthCheckConfig, config.HealthCheckConfig, &resp.Diagnostics)
	plan.StickySessionConfig = albTargetGroupKeepPriorObject(plan.StickySessionConfig, state.StickySessionConfig, config.StickySessionConfig, &resp.Diagnostics)
	plan.StickySessionConfig = albTargetGroupDropUnrestorableCookie(plan.StickySessionConfig, state.StickySessionConfig, config.StickySessionConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// albTargetGroupClearHostForTCP drops the health_check_host restored from the
// prior state when the planned health check protocol is TCP and the
// configuration omits the host.
//
// TCP probes carry no HTTP Host header, so the cloud rejects a request that
// carries one ("A parameter `HealthCheckHost` specified in a request is not
// valid"). Restoring the prior host in that case (see ModifyPlan) would make
// an HTTP -> TCP update fail forever, and it contradicts the config validator,
// which accepts an enabled TCP health check with no host. Only a host the
// configuration leaves unset is cleared: an explicitly configured host is
// forwarded as-is so the cloud can reject it.
func albTargetGroupClearHostForTCP(planVal, configVal types.Object, diags *diag.Diagnostics) types.Object {
	if planVal.IsNull() || planVal.IsUnknown() || configVal.IsNull() || configVal.IsUnknown() {
		return planVal
	}

	planAttrs := planVal.Attributes()
	configAttrs := configVal.Attributes()

	configHost, ok := configAttrs["health_check_host"]
	if !ok || !configHost.IsNull() {
		return planVal
	}

	planProtocol, ok := planAttrs["health_check_protocol"].(types.String)
	if !ok || planProtocol.IsUnknown() || planProtocol.IsNull() || planProtocol.ValueString() != "TCP" {
		return planVal
	}

	planHost, ok := planAttrs["health_check_host"]
	if !ok || planHost.IsNull() {
		return planVal
	}

	planAttrs["health_check_host"] = types.StringNull()

	value, d := types.ObjectValue(planVal.AttributeTypes(context.Background()), planAttrs)
	diags.Append(d...)
	if d.HasError() {
		return planVal
	}

	return value
}

// albTargetGroupDropUnrestorableCookie clears the planned cookie when the
// configuration sets one but the prior state has none. DescribeTargetGroups
// never echoes cookie back (in either session-persistence state), so this is
// exactly the import path: the state can never learn the configured value, and
// leaving it in the plan would make every plan after an import show a
// null -> "value" diff. Once the state holds a cookie (normal apply / update),
// the configured value keeps producing a real diff as usual.
func albTargetGroupDropUnrestorableCookie(planVal, stateVal, configVal types.Object, diags *diag.Diagnostics) types.Object {
	if planVal.IsNull() || planVal.IsUnknown() || configVal.IsNull() || configVal.IsUnknown() {
		return planVal
	}

	planAttrs := planVal.Attributes()
	configAttrs := configVal.Attributes()

	configCookie, ok := configAttrs["cookie"]
	if !ok || configCookie.IsNull() || configCookie.IsUnknown() {
		return planVal
	}

	// Only the import path (prior state has no cookie) is affected.
	priorCookie := types.StringNull()
	if !stateVal.IsNull() && !stateVal.IsUnknown() {
		if v, ok := stateVal.Attributes()["cookie"].(types.String); ok {
			priorCookie = v
		}
	}
	if !priorCookie.IsNull() {
		return planVal
	}

	planAttrs["cookie"] = types.StringNull()

	value, d := types.ObjectValue(planVal.AttributeTypes(context.Background()), planAttrs)
	diags.Append(d...)
	if d.HasError() {
		return planVal
	}

	return value
}

// albTargetGroupKeepPriorObject restores prior state values into a planned
// nested object when the configuration omits the object or one of its leaves
// (see ModifyPlan). An omitted object takes the whole prior state object; a
// configured object restores only the leaves the configuration leaves unset.
// Unknown configuration values, the create path and a null plan are returned
// unchanged.
func albTargetGroupKeepPriorObject(planVal, stateVal, configVal types.Object, diags *diag.Diagnostics) types.Object {
	if planVal.IsNull() {
		return planVal
	}

	// The whole object is omitted from the configuration.
	if configVal.IsNull() {
		if planVal.IsUnknown() && !stateVal.IsNull() && !stateVal.IsUnknown() {
			return stateVal
		}

		return planVal
	}

	if configVal.IsUnknown() || planVal.IsUnknown() {
		return planVal
	}

	if stateVal.IsNull() || stateVal.IsUnknown() {
		return planVal
	}

	planAttrs := planVal.Attributes()
	stateAttrs := stateVal.Attributes()
	configAttrs := configVal.Attributes()

	changed := false
	for name, planAttr := range planAttrs {
		if !planAttr.IsUnknown() {
			continue
		}

		configAttr, ok := configAttrs[name]
		if !ok || !configAttr.IsNull() {
			continue
		}

		stateAttr, ok := stateAttrs[name]
		if !ok || stateAttr.IsUnknown() {
			continue
		}

		planAttrs[name] = stateAttr
		changed = true
	}

	if !changed {
		return planVal
	}

	value, d := types.ObjectValue(planVal.AttributeTypes(context.Background()), planAttrs)
	diags.Append(d...)
	if d.HasError() {
		return planVal
	}

	return value
}

func (r *AlbTargetGroupResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB target group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Target group ID. The format is `lbtg-` followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// No update API covers the target group type, so a change forces
			// recreation.
			"target_type": schema.StringAttribute{
				Required:    true,
				Description: "Target Group Type. Value: Instance (default): Cvm server type or Eni type.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// No update API covers the VPC, so a change forces recreation.
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "VPC ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// No update API covers the backend service protocol, so a
			// user-configured change forces recreation.
			"protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Backend service protocol type. Values: HTTP (default): supports binding HTTP and HTTPS listeners; HTTPS: supports binding HTTPS listeners; GRPC: supports binding HTTPS listeners; GRPCS: supports binding HTTPS listeners.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// TargetGroupName is covered by ModifyTargetGroupAttributes, so it
			// carries no replace modifier.
			"target_group_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Target group name, defaulting to the target group ID. It is 1-255 characters long and can contain digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).",
			},
			"scheduler_algorithm": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Scheduling algorithm. Value: wrr (default): weighted polling. Backend servers are selected by weight. The higher the weight, the more likely the server is to be polled.; wlc: weighted least connections. When different backend servers have the same weight, the server with fewer current connections is more likely to be polled.",
			},
			"keepalive_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable long connections.",
			},
			"health_check_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Health check configuration. When `health_check_enabled` is set to `true` and the health check protocol is not `TCP`, `health_check_host` MUST also be set: the ALB API rejects an enabled health check without a health check domain, and a request missing it fails asynchronously AFTER the target group itself was created (MissingParameter: Lack of parameter HealthCheckHost). The whole object must be set explicitly: omitting it makes the cloud create the target group with health checks enabled by default, which is the same rejected request, so an omitted block fails the plan. Set `health_check_enabled = false` to turn health checks off, or pass a complete block with `health_check_host` (or `health_check_protocol = \"TCP\"`, which needs no host).",
				Validators: []validator.Object{
					albTargetGroupHealthCheckHostRequired{},
				},
				Attributes: map[string]schema.Attribute{
					"health_check_enabled": schema.BoolAttribute{
						Required:    true,
						Description: "Whether to enable the health check. - **true**: enable. - **false**: not enabled.",
					},
					"health_check_codes": schema.SetAttribute{
						Optional:    true,
						Computed:    true,
						ElementType: types.StringType,
						Description: "Health check status code. Value: - When the health check protocol is **HTTP/HTTPS**: - **http_1xx** - **http_2xx** (default value) - **http_3xx** - **http_4xx** - **http_5xx** - When the health check protocol is **gRPC**: default value: 12, value range: 0-99. The input value can be a numerical value, multiple values, a range, or a composite of these, for example: - **\"20\"** - **\"0-99\"** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.",
					},
					"health_check_healthy_threshold": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Threshold for determining backend service health. After the number of consecutive successful health checks reaches this value, the backend service status changes from **unhealthy** to **healthy**. Value range: **2**-**10**. Default value: **2**.",
					},
					"health_check_host": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Health check domain. If this parameter is not set, the intranet IP of the backend service is used as the health check address by default. Domain restriction: -Length limit: **1-255** characters. - It can contain lowercase letters, digits, hyphens (-), and half-width periods (.). -At least one half-width period (.) is required, and it cannot appear at the beginning or end. -The rightmost domain tag can only contain letters. It cannot contain digits or en dashes (-). -En dash (-) cannot appear at the beginning or end. >This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.",
					},
					"health_check_http_version": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "HTTP version for health check. - **HTTP1.1** (default) - **HTTP1.0** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
					},
					"health_check_interval": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Health check interval. Unit: second. Valid values: **2**-**300**. Default value: **5**.",
					},
					"health_check_method": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Health check method. Valid values: - **GET** - **HEAD** (default value) > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.",
					},
					"health_check_path": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Forwarding rule path for health check. Length: 1-80 characters. Only letters, digits, characters `-/.%?#&=` and extended characters `_;~!()*[]@$^:',+` can be used. The URL must start with a forward slash (/). > The forwarding rule path parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.",
					},
					"health_check_port": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Health check accesses the backend server port. Valid values: **0-65535**. Default value: **0**, which indicates the backend server port.",
					},
					"health_check_protocol": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Health check protocol. Valid values: - **HTTP** (default): Simulate browser access requests by sending HEAD or GET requests to check whether the server application is healthy. - **HTTPS**: Checks the health of a server application by sending HEAD or GET requests to simulate browser access requests. (Encrypts data and is more secure compared with HTTP.) - **TCP**: Detect whether the server port is alive by sending SYN handshake messages. - **GRPC**: Check whether the server application is healthy by sending a POST request. - **GRPCS**: Send a POST request to check whether the server application is healthy.",
					},
					"health_check_timeout": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "timeout period for health check. Unit: seconds. Valid values: **2**-**60**. Default value: **2**.",
					},
					"health_check_unhealthy_threshold": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Threshold for determining an unhealthy backend service. The backend service status changes from **healthy** to **unhealthy** after the health check fails this number of consecutive times. Value range: **2**-**10**. Default value: **2**.",
					},
				},
			},
			"sticky_session_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Session persistence configuration. Note: when `sticky_session_enabled` is set to `false`, the cloud only echoes `sticky_session_enabled` back from the API; the API still applies its documented defaults, which the provider records in state (`cookie_timeout` 1000, `sticky_session_type` Insert), so an import does not show a permanent null diff on these leaves. `cookie` is never echoed back: an imported resource keeps it null in state and in the plan until the next write sends the configured value.",
				Attributes: map[string]schema.Attribute{
					"sticky_session_enabled": schema.BoolAttribute{
						Required:    true,
						Description: "Whether to enable session persistence. - **true**: enabled. - **false**: not enabled.",
					},
					"cookie": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Custom Cookie name. Length: 1-255 characters. It can only contain English letters and digits, and cannot be `tgw_l7_tg_route`. This field is a reserved field for the session persistence Cookie between target groups. >This parameter takes effect only when **StickySessionEnabled** is **true**. Note: `DescribeTargetGroups` never echoes this field back (in either session-persistence state), so a refreshed state keeps the configured value and an imported resource cannot recover it: after `terraform import` the state holds no cookie and the plan is kept free of a diff, so the configured value is only sent on the next write. Once the state holds a cookie, a change to it shows up as a normal diff.",
					},
					"cookie_timeout": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Session hold time. Value range: **1-86400**. Unit: **seconds**. Default value: **1000**. >This parameter takes effect only when **StickySessionEnabled** is **true**.",
					},
					"sticky_session_type": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Session persistence type (the way cookies are handled). - **Insert** (default value): Embed a Cookie. When a client accesses the backend service for the first time, the application CLB will embed a Cookie in the Return Request. The next time the client carries this Cookie in a request, load balancing will forward the request to the same backend service as last time. - **Rewrite**: Rewrite the Cookie. Load balancing rewrites the user-defined Cookie. The next client request carries the Cookie, and load balancing forwards the request to the same backend service as the last request. >This parameter takes effect only when **StickySessionEnabled** is **true**.",
					},
				},
			},
			// No update API covers the tags, so a user-configured change forces
			// recreation.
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
		Blocks: map[string]schema.Block{
			"timeouts": albTargetGroupTimeoutsBlock(ctx),
		},
	}
}

// albTargetGroupTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. Every target group write API is
// asynchronous, so the create, update and delete stages are all configurable.
func albTargetGroupTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous update task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *AlbTargetGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The timeout is resolved before the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbTargetGroupAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTargetGroupRequest := albv20251030.NewCreateTargetGroupRequest()
	createTargetGroupRequest.TargetType = fwHelper.StringPointerFromValue(plan.TargetType)
	createTargetGroupRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	createTargetGroupRequest.Protocol = fwHelper.StringPointerFromValue(plan.Protocol)
	createTargetGroupRequest.TargetGroupName = fwHelper.StringPointerFromValue(plan.TargetGroupName)
	createTargetGroupRequest.SchedulerAlgorithm = fwHelper.StringPointerFromValue(plan.SchedulerAlgorithm)
	createTargetGroupRequest.KeepaliveEnabled = fwHelper.BoolPointerFromValue(plan.KeepaliveEnabled)
	createTargetGroupRequest.HealthCheckConfig = expandAlbTargetGroupHealthCheckConfig(ctx, plan.HealthCheckConfig, &resp.Diagnostics)
	createTargetGroupRequest.StickySessionConfig = expandAlbTargetGroupStickySessionConfig(ctx, plan.StickySessionConfig, &resp.Diagnostics)
	createTargetGroupRequest.Tags = expandAlbTargetGroupTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	targetGroupId, requestId, err := service.CreateTargetGroup(ctx, createTargetGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB target group",
			fmt.Sprintf("CreateTargetGroup failed: %v", err),
		)

		return
	}

	if targetGroupId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB target group",
			"CreateTargetGroup returned an empty target group id.",
		)

		return
	}

	plan.Id = types.StringValue(targetGroupId)

	// Persist the identity before waiting so a failed or timed-out wait still
	// leaves a destroyable target group in state. The persisted copy has its
	// unknown computed values normalized to null (state can never hold an
	// unknown); the plan itself keeps them unknown so the read-back below can
	// adopt the cloud answer for exactly those attributes.
	persisted := plan
	normalizeAlbTargetGroupComputedUnknowns(&persisted)

	resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitTargetGroupJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB target group creation",
			fmt.Sprintf("target group %s creation wait failed: %v", targetGroupId, err),
		)

		return
	}

	describeTargetGroupsRequest := albv20251030.NewDescribeTargetGroupsRequest()
	describeTargetGroupsRequest.TargetGroupIds = []*string{fwHelper.String(targetGroupId)}

	targetGroups, err := service.DescribeTargetGroups(ctx, describeTargetGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group after create", err.Error())
		return
	}

	item := findAlbTargetGroup(targetGroups, targetGroupId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB target group not readable after create",
			fmt.Sprintf("target group %s was created but cannot be read back", targetGroupId),
		)

		return
	}

	// The apply read-back keeps every value the plan already knows and only
	// adopts the cloud answer for the attributes that were unknown at plan
	// time, so the persisted state always matches the plan.
	applyAlbTargetGroupCloudValues(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbTargetGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targetGroupId := state.Id.ValueString()

	describeTargetGroupsRequest := albv20251030.NewDescribeTargetGroupsRequest()
	describeTargetGroupsRequest.TargetGroupIds = []*string{fwHelper.String(targetGroupId)}

	service := NewAlbService(r.Client())

	targetGroups, err := service.DescribeTargetGroups(ctx, describeTargetGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group", err.Error())
		return
	}

	item := findAlbTargetGroup(targetGroups, targetGroupId)

	// A describe list without the tracked target group is a confirmed
	// not-found: the resource is dropped from state so Terraform plans a
	// recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB target group %s not found, removing from state.", targetGroupId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbTargetGroupModel(ctx, &state, item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. ModifyTargetGroupAttributes is
// called only when an attribute it covers changed; the read-back always runs.
func (r *AlbTargetGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The configuration is always supplied by Terraform; guard the zero value
	// so a partially populated request (unit tests, direct callers) still
	// works and simply falls back to the planned value.
	var config AlbTargetGroupResourceModel
	if req.Config.Schema != nil {
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	targetGroupId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	// A planned UNKNOWN value is not a change: the framework marks a
	// config-omitted Optional+Computed attribute unknown whenever the plan
	// changes, and unknown never equals the known prior state.
	attributesChanged := (!plan.TargetGroupName.IsUnknown() && !plan.TargetGroupName.Equal(state.TargetGroupName)) ||
		(!plan.SchedulerAlgorithm.IsUnknown() && !plan.SchedulerAlgorithm.Equal(state.SchedulerAlgorithm)) ||
		(!plan.KeepaliveEnabled.IsUnknown() && !plan.KeepaliveEnabled.Equal(state.KeepaliveEnabled)) ||
		(!plan.HealthCheckConfig.IsUnknown() && !plan.HealthCheckConfig.Equal(state.HealthCheckConfig)) ||
		(!plan.StickySessionConfig.IsUnknown() && !plan.StickySessionConfig.Equal(state.StickySessionConfig))

	if attributesChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbTargetGroupAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyTargetGroupAttributesRequest := albv20251030.NewModifyTargetGroupAttributesRequest()
		modifyTargetGroupAttributesRequest.TargetGroupId = fwHelper.String(targetGroupId)
		modifyTargetGroupAttributesRequest.TargetGroupName = fwHelper.StringPointerFromValue(plan.TargetGroupName)
		modifyTargetGroupAttributesRequest.SchedulerAlgorithm = fwHelper.StringPointerFromValue(plan.SchedulerAlgorithm)
		modifyTargetGroupAttributesRequest.KeepaliveEnabled = fwHelper.BoolPointerFromValue(plan.KeepaliveEnabled)
		modifyTargetGroupAttributesRequest.HealthCheckConfig = expandAlbTargetGroupHealthCheckConfig(ctx, plan.HealthCheckConfig, &resp.Diagnostics)
		// ModifyPlan clears the planned cookie for a resource whose prior
		// state has none (the import path, where DescribeTargetGroups never
		// echoes cookie back). The write must still send the configured
		// cookie, otherwise a configured value would be silently dropped and
		// never reach the cloud.
		modifyTargetGroupAttributesRequest.StickySessionConfig = expandAlbTargetGroupStickySessionConfigWithCookie(ctx, plan.StickySessionConfig, config.StickySessionConfig, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		requestId, err := service.ModifyTargetGroupAttributes(ctx, modifyTargetGroupAttributesRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB target group",
				fmt.Sprintf("ModifyTargetGroupAttributes failed: %v", err),
			)

			return
		}

		if err := service.WaitTargetGroupJobResult(ctx, requestId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB target group update",
				fmt.Sprintf("target group %s update wait failed: %v", targetGroupId, err),
			)

			return
		}
	}

	describeTargetGroupsRequest := albv20251030.NewDescribeTargetGroupsRequest()
	describeTargetGroupsRequest.TargetGroupIds = []*string{fwHelper.String(targetGroupId)}

	targetGroups, err := service.DescribeTargetGroups(ctx, describeTargetGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group after update", err.Error())
		return
	}

	item := findAlbTargetGroup(targetGroups, targetGroupId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB target group not readable after update",
			fmt.Sprintf("target group %s was updated but cannot be read back", targetGroupId),
		)

		return
	}

	plan.Id = state.Id
	applyAlbTargetGroupCloudValues(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbTargetGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbTargetGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	targetGroupId := state.Id.ValueString()

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbTargetGroupAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTargetGroupsRequest := albv20251030.NewDeleteTargetGroupsRequest()
	deleteTargetGroupsRequest.TargetGroupIds = []*string{fwHelper.String(targetGroupId)}

	service := NewAlbService(r.Client())

	requestId, err := service.DeleteTargetGroups(ctx, deleteTargetGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB target group",
			fmt.Sprintf("DeleteTargetGroups failed: %v", err),
		)

		return
	}

	if err := service.WaitTargetGroupJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB target group deletion",
			fmt.Sprintf("target group %s deletion wait failed: %v", targetGroupId, err),
		)

		return
	}
}

// findAlbTargetGroup picks this resource's own item from a describe list.
func findAlbTargetGroup(targetGroups []*albv20251030.TargetGroupOutput, targetGroupId string) *albv20251030.TargetGroupOutput {
	for _, item := range targetGroups {
		if item != nil && item.TargetGroupId != nil && *item.TargetGroupId == targetGroupId {
			return item
		}
	}

	return nil
}

// applyAlbTargetGroupCloudValues merges the cloud answer into a model that is
// about to be persisted after an apply. Attributes whose plan value is already
// known keep that value verbatim (the plan-equality invariant of the apply
// read-back); only attributes that were unknown at plan time adopt the cloud
// answer, so no unknown value can leak into the state. Drift is reported by
// Read instead.
func applyAlbTargetGroupCloudValues(ctx context.Context, m *AlbTargetGroupResourceModel, item *albv20251030.TargetGroupOutput, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if item.TargetGroupId != nil && *item.TargetGroupId != "" {
		m.Id = types.StringValue(*item.TargetGroupId)
	}

	if m.Protocol.IsUnknown() {
		m.Protocol = fwHelper.StringPointerValueOrNull(item.Protocol)
	}

	if m.TargetGroupName.IsUnknown() {
		m.TargetGroupName = fwHelper.StringPointerValueOrNull(item.TargetGroupName)
	}

	if m.SchedulerAlgorithm.IsUnknown() {
		m.SchedulerAlgorithm = fwHelper.StringPointerValueOrNull(item.SchedulerAlgorithm)
	}

	if m.KeepaliveEnabled.IsUnknown() {
		m.KeepaliveEnabled = fwHelper.BoolValueOrNull(item.KeepaliveEnabled)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenAlbTargetGroupTags(ctx, item.Tags, types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes()}), diags)
	}

	m.HealthCheckConfig = applyAlbTargetGroupHealthCheckConfig(ctx, m.HealthCheckConfig, item.HealthCheckConfig, diags)
	m.StickySessionConfig = applyAlbTargetGroupStickySessionConfig(ctx, m.StickySessionConfig, item.StickySessionConfig, diags)
}

// refreshAlbTargetGroupModel copies the cloud-side values into the model
// during a Read refresh. User-configurable attributes keep the previous value
// when the cloud omits them, so the refresh records the cloud truth without
// creating permanent diffs.
func refreshAlbTargetGroupModel(ctx context.Context, m *AlbTargetGroupResourceModel, item *albv20251030.TargetGroupOutput) diag.Diagnostics {
	var diags diag.Diagnostics

	if item == nil {
		return diags
	}

	if item.TargetGroupId != nil && *item.TargetGroupId != "" {
		m.Id = types.StringValue(*item.TargetGroupId)
	}

	m.TargetType = fwHelper.StringValueOrPrev(item.TargetType, m.TargetType)
	m.VpcId = fwHelper.StringValueOrPrev(item.VpcId, m.VpcId)
	m.Protocol = fwHelper.StringValueOrPrev(item.Protocol, m.Protocol)
	m.TargetGroupName = fwHelper.StringValueOrPrev(item.TargetGroupName, m.TargetGroupName)
	m.SchedulerAlgorithm = fwHelper.StringValueOrPrev(item.SchedulerAlgorithm, m.SchedulerAlgorithm)
	m.KeepaliveEnabled = fwHelper.BoolValueOrPrev(item.KeepaliveEnabled, m.KeepaliveEnabled)

	m.HealthCheckConfig = flattenAlbTargetGroupHealthCheckConfig(ctx, item.HealthCheckConfig, m.HealthCheckConfig, &diags)
	m.StickySessionConfig = flattenAlbTargetGroupStickySessionConfig(ctx, item.StickySessionConfig, m.StickySessionConfig, &diags)
	m.Tags = flattenAlbTargetGroupTags(ctx, item.Tags, m.Tags, &diags)

	return diags
}

// normalizeAlbTargetGroupComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeAlbTargetGroupComputedUnknowns(m *AlbTargetGroupResourceModel) {
	if m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}

	if m.TargetGroupName.IsUnknown() {
		m.TargetGroupName = types.StringNull()
	}

	if m.SchedulerAlgorithm.IsUnknown() {
		m.SchedulerAlgorithm = types.StringNull()
	}

	if m.KeepaliveEnabled.IsUnknown() {
		m.KeepaliveEnabled = types.BoolNull()
	}

	if m.HealthCheckConfig.IsUnknown() {
		m.HealthCheckConfig = types.ObjectNull(albTargetGroupHealthCheckConfigAttrTypes())
	}

	if m.StickySessionConfig.IsUnknown() {
		m.StickySessionConfig = types.ObjectNull(albTargetGroupStickySessionConfigAttrTypes())
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes()})
	}
}

// albTargetGroupHealthCheckConfigAttrTypes mirrors the health_check_config
// object type.
func albTargetGroupHealthCheckConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"health_check_enabled":             types.BoolType,
		"health_check_codes":               types.SetType{ElemType: types.StringType},
		"health_check_healthy_threshold":   types.Int64Type,
		"health_check_host":                types.StringType,
		"health_check_http_version":        types.StringType,
		"health_check_interval":            types.Int64Type,
		"health_check_method":              types.StringType,
		"health_check_path":                types.StringType,
		"health_check_port":                types.Int64Type,
		"health_check_protocol":            types.StringType,
		"health_check_timeout":             types.Int64Type,
		"health_check_unhealthy_threshold": types.Int64Type,
	}
}

// albTargetGroupStickySessionConfigAttrTypes mirrors the
// sticky_session_config object type.
func albTargetGroupStickySessionConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"sticky_session_enabled": types.BoolType,
		"cookie":                 types.StringType,
		"cookie_timeout":         types.Int64Type,
		"sticky_session_type":    types.StringType,
	}
}

// albTargetGroupTagAttrTypes mirrors the element type of tags.
func albTargetGroupTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// expandAlbTargetGroupHealthCheckConfig converts the health check
// configuration model into the SDK request object.
func expandAlbTargetGroupHealthCheckConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.HealthCheckConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbTargetGroupHealthCheckConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	healthCheckConfig := &albv20251030.HealthCheckConfig{}
	healthCheckConfig.HealthCheckEnabled = fwHelper.BoolPointerFromValue(model.HealthCheckEnabled)
	healthCheckConfig.HealthCheckCodes = fwHelper.PointersFromSet[string](ctx, model.HealthCheckCodes, diags)
	healthCheckConfig.HealthCheckHealthyThreshold = fwHelper.Uint64PointerFromValue(model.HealthCheckHealthyThreshold)
	healthCheckConfig.HealthCheckHost = fwHelper.StringPointerFromValue(model.HealthCheckHost)
	healthCheckConfig.HealthCheckHttpVersion = fwHelper.StringPointerFromValue(model.HealthCheckHttpVersion)
	healthCheckConfig.HealthCheckInterval = fwHelper.Uint64PointerFromValue(model.HealthCheckInterval)
	healthCheckConfig.HealthCheckMethod = fwHelper.StringPointerFromValue(model.HealthCheckMethod)
	healthCheckConfig.HealthCheckPath = fwHelper.StringPointerFromValue(model.HealthCheckPath)
	healthCheckConfig.HealthCheckPort = fwHelper.Uint64PointerFromValue(model.HealthCheckPort)
	healthCheckConfig.HealthCheckProtocol = fwHelper.StringPointerFromValue(model.HealthCheckProtocol)
	healthCheckConfig.HealthCheckTimeout = fwHelper.Uint64PointerFromValue(model.HealthCheckTimeout)
	healthCheckConfig.HealthCheckUnhealthyThreshold = fwHelper.Uint64PointerFromValue(model.HealthCheckUnhealthyThreshold)

	return healthCheckConfig
}

// expandAlbTargetGroupStickySessionConfig converts the session persistence
// configuration model into the SDK request object.
func expandAlbTargetGroupStickySessionConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.StickySessionConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbTargetGroupStickySessionConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	stickySessionConfig := &albv20251030.StickySessionConfig{}
	stickySessionConfig.StickySessionEnabled = fwHelper.BoolPointerFromValue(model.StickySessionEnabled)
	stickySessionConfig.Cookie = fwHelper.StringPointerFromValue(model.Cookie)
	stickySessionConfig.CookieTimeout = fwHelper.Int64PointerFromValue(model.CookieTimeout)
	stickySessionConfig.StickySessionType = fwHelper.StringPointerFromValue(model.StickySessionType)

	return stickySessionConfig
}

// expandAlbTargetGroupStickySessionConfigWithCookie is
// expandAlbTargetGroupStickySessionConfig with the cookie the configuration
// sets when the plan carries none.
//
// ModifyPlan suppresses the import-time cookie diff by clearing the planned
// cookie when the prior state has none (DescribeTargetGroups never echoes
// cookie back). Update reads the plan, so without this the configured cookie
// would never be sent and would be silently ignored forever. The plan value
// still wins whenever it is known, so a normal create / update / change is
// unchanged.
func expandAlbTargetGroupStickySessionConfigWithCookie(ctx context.Context, planVal, configVal types.Object, diags *diag.Diagnostics) *albv20251030.StickySessionConfig {
	planCookie := types.StringNull()
	if !planVal.IsNull() && !planVal.IsUnknown() {
		if v, ok := planVal.Attributes()["cookie"].(types.String); ok {
			planCookie = v
		}
	}

	if planCookie.IsNull() || planCookie.IsUnknown() {
		if !configVal.IsNull() && !configVal.IsUnknown() {
			if v, ok := configVal.Attributes()["cookie"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
				// Rebuild the planned object with the configured cookie so
				// expandAlbTargetGroupStickySessionConfig forwards it.
				planAttrs := planVal.Attributes()
				planAttrs["cookie"] = v
				value, d := types.ObjectValue(planVal.AttributeTypes(ctx), planAttrs)
				diags.Append(d...)
				if d.HasError() {
					return nil
				}

				return expandAlbTargetGroupStickySessionConfig(ctx, value, diags)
			}
		}
	}

	return expandAlbTargetGroupStickySessionConfig(ctx, planVal, diags)
}

// expandAlbTargetGroupTags converts the tag set into the SDK request list.
func expandAlbTargetGroupTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbTargetGroupTagModel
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

// flattenAlbTargetGroupHealthCheckConfig converts the cloud answer into the
// health_check_config object, keeping the previous value when the cloud omits
// the object. String leaves treat an empty cloud answer as "not set" so a
// configuration that omits the leaf is not reported as drift.
func flattenAlbTargetGroupHealthCheckConfig(ctx context.Context, cloud *albv20251030.HealthCheckConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	var prevModel AlbTargetGroupHealthCheckConfigModel
	hasPrev := false
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}

		hasPrev = true
	}

	prevCodes := types.SetNull(types.StringType)
	prevHost := types.StringNull()
	prevHttpVersion := types.StringNull()
	prevMethod := types.StringNull()
	prevPath := types.StringNull()
	prevProtocol := types.StringNull()
	if hasPrev {
		prevCodes = prevModel.HealthCheckCodes
		prevHost = prevModel.HealthCheckHost
		prevHttpVersion = prevModel.HealthCheckHttpVersion
		prevMethod = prevModel.HealthCheckMethod
		prevPath = prevModel.HealthCheckPath
		prevProtocol = prevModel.HealthCheckProtocol
	}

	enabled := types.BoolNull()
	if hasPrev {
		enabled = prevModel.HealthCheckEnabled
	}
	enabled = fwHelper.BoolValueOrPrev(cloud.HealthCheckEnabled, enabled)

	healthyThreshold := types.Int64Null()
	if hasPrev {
		healthyThreshold = prevModel.HealthCheckHealthyThreshold
	}
	healthyThreshold = fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckHealthyThreshold, healthyThreshold)

	interval := types.Int64Null()
	if hasPrev {
		interval = prevModel.HealthCheckInterval
	}
	interval = fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckInterval, interval)

	port := types.Int64Null()
	if hasPrev {
		port = prevModel.HealthCheckPort
	}
	port = fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckPort, port)

	timeout := types.Int64Null()
	if hasPrev {
		timeout = prevModel.HealthCheckTimeout
	}
	timeout = fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckTimeout, timeout)

	unhealthyThreshold := types.Int64Null()
	if hasPrev {
		unhealthyThreshold = prevModel.HealthCheckUnhealthyThreshold
	}
	unhealthyThreshold = fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckUnhealthyThreshold, unhealthyThreshold)

	value, d := types.ObjectValue(albTargetGroupHealthCheckConfigAttrTypes(), map[string]attr.Value{
		"health_check_enabled":             enabled,
		"health_check_codes":               fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.HealthCheckCodes, prevCodes, diags),
		"health_check_healthy_threshold":   healthyThreshold,
		"health_check_host":                fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckHost, prevHost),
		"health_check_http_version":        fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckHttpVersion, prevHttpVersion),
		"health_check_interval":            interval,
		"health_check_method":              fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckMethod, prevMethod),
		"health_check_path":                fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckPath, prevPath),
		"health_check_port":                port,
		"health_check_protocol":            fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckProtocol, prevProtocol),
		"health_check_timeout":             timeout,
		"health_check_unhealthy_threshold": unhealthyThreshold,
	})
	diags.Append(d...)

	return value
}

// albTargetGroupStickySessionCookieTimeoutDefault and
// albTargetGroupStickySessionTypeDefault are the API-documented defaults of
// the session persistence sub-fields. The cloud only echoes
// StickySessionEnabled when session persistence is disabled: CookieTimeout and
// StickySessionType are omitted from the describe answer even though the API
// still applies its defaults (1000 seconds, Insert). When the cloud omits a
// sub-field and the state has no previous value (the import path), the
// documented default is recorded instead of null, so the first plan after an
// import does not show a permanent null -> configured-value diff on the
// Optional+Computed leaves the user left unset.
const (
	albTargetGroupStickySessionCookieTimeoutDefault = int64(1000)
	albTargetGroupStickySessionTypeDefault          = "Insert"
)

// flattenAlbTargetGroupStickySessionConfig converts the cloud answer into the
// sticky_session_config object, keeping the previous value when the cloud
// omits the object or one of its sub-fields. String leaves treat an empty
// cloud answer as "not set" so a configuration that omits the leaf is not
// reported as drift; with no previous value (import) the documented API
// defaults take over.
func flattenAlbTargetGroupStickySessionConfig(ctx context.Context, cloud *albv20251030.StickySessionConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	var prevModel AlbTargetGroupStickySessionConfigModel
	hasPrev := false
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}

		hasPrev = true
	}

	enabled := types.BoolNull()
	if hasPrev {
		enabled = prevModel.StickySessionEnabled
	}
	enabled = fwHelper.BoolValueOrPrev(cloud.StickySessionEnabled, enabled)

	cookieTimeout := types.Int64Null()
	if hasPrev {
		cookieTimeout = prevModel.CookieTimeout
	}
	if cloud.CookieTimeout != nil {
		cookieTimeout = types.Int64Value(*cloud.CookieTimeout)
	} else if cookieTimeout.IsNull() || cookieTimeout.IsUnknown() {
		cookieTimeout = types.Int64Value(albTargetGroupStickySessionCookieTimeoutDefault)
	}

	prevCookie := types.StringNull()
	prevStickySessionType := types.StringNull()
	if hasPrev {
		prevCookie = prevModel.Cookie
		prevStickySessionType = prevModel.StickySessionType
	}

	stickySessionType := fwHelper.StringValueOrPrevEmptyAsNull(cloud.StickySessionType, prevStickySessionType)
	if (cloud.StickySessionType == nil || *cloud.StickySessionType == "") && (stickySessionType.IsNull() || stickySessionType.ValueString() == "") {
		stickySessionType = types.StringValue(albTargetGroupStickySessionTypeDefault)
	}

	value, d := types.ObjectValue(albTargetGroupStickySessionConfigAttrTypes(), map[string]attr.Value{
		"sticky_session_enabled": enabled,
		"cookie":                 fwHelper.StringValueOrPrevEmptyAsNull(cloud.Cookie, prevCookie),
		"cookie_timeout":         cookieTimeout,
		"sticky_session_type":    stickySessionType,
	})
	diags.Append(d...)

	return value
}

// flattenAlbTargetGroupTags converts the cloud answer into the tags set,
// keeping the previous value when the cloud omits the list.
func flattenAlbTargetGroupTags(ctx context.Context, cloud []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbTargetGroupTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbTargetGroupTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	elemType := types.ObjectType{AttrTypes: albTargetGroupTagAttrTypes()}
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

// albTargetGroupUintHealthCheckValue resolves an unknown uint leaf of the
// planned health check object from the cloud answer: a missing cloud value
// becomes null, and an empty string answer is not a business value for these
// leaves.
func albTargetGroupUintHealthCheckValue(cloud *albv20251030.HealthCheckConfig, pick func(*albv20251030.HealthCheckConfig) *uint64) types.Int64 {
	if cloud == nil {
		return types.Int64Null()
	}

	return fwHelper.Int64ValueFromUint(pick(cloud))
}

// albTargetGroupStringHealthCheckValue resolves an unknown string leaf of the
// planned health check object from the cloud answer: a missing or empty
// cloud answer becomes null, exactly like the Read refresh normalizes it.
func albTargetGroupStringHealthCheckValue(cloud *albv20251030.HealthCheckConfig, pick func(*albv20251030.HealthCheckConfig) *string) types.String {
	if cloud == nil {
		return types.StringNull()
	}

	value := pick(cloud)
	if value == nil || *value == "" {
		return types.StringNull()
	}

	return types.StringValue(*value)
}

// applyAlbTargetGroupHealthCheckConfig merges the cloud health check
// configuration into the planned object: sub-fields the plan already knows
// are kept verbatim, unknown sub-fields adopt the cloud answer, and no
// unknown value can leak into the state.
func applyAlbTargetGroupHealthCheckConfig(ctx context.Context, plan types.Object, cloud *albv20251030.HealthCheckConfig, diags *diag.Diagnostics) types.Object {
	attrTypes := albTargetGroupHealthCheckConfigAttrTypes()

	if plan.IsNull() && !plan.IsUnknown() {
		return plan
	}

	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(attrTypes)
		}

		return flattenAlbTargetGroupHealthCheckConfig(ctx, cloud, types.ObjectNull(attrTypes), diags)
	}

	var model AlbTargetGroupHealthCheckConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	enabled := model.HealthCheckEnabled
	if enabled.IsUnknown() {
		if cloud != nil {
			enabled = fwHelper.BoolValueOrNull(cloud.HealthCheckEnabled)
		} else {
			enabled = types.BoolNull()
		}
	}

	codes := model.HealthCheckCodes
	if codes.IsUnknown() {
		if cloud != nil {
			codes = fwHelper.SetFromPointers(ctx, types.StringType, cloud.HealthCheckCodes, diags)
		} else {
			codes = types.SetNull(types.StringType)
		}
	}

	healthyThreshold := model.HealthCheckHealthyThreshold
	if healthyThreshold.IsUnknown() {
		healthyThreshold = albTargetGroupUintHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *uint64 {
			return c.HealthCheckHealthyThreshold
		})
	}

	host := model.HealthCheckHost
	if host.IsUnknown() {
		host = albTargetGroupStringHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *string {
			return c.HealthCheckHost
		})
	}

	httpVersion := model.HealthCheckHttpVersion
	if httpVersion.IsUnknown() {
		httpVersion = albTargetGroupStringHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *string {
			return c.HealthCheckHttpVersion
		})
	}

	interval := model.HealthCheckInterval
	if interval.IsUnknown() {
		interval = albTargetGroupUintHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *uint64 {
			return c.HealthCheckInterval
		})
	}

	method := model.HealthCheckMethod
	if method.IsUnknown() {
		method = albTargetGroupStringHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *string {
			return c.HealthCheckMethod
		})
	}

	path := model.HealthCheckPath
	if path.IsUnknown() {
		path = albTargetGroupStringHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *string {
			return c.HealthCheckPath
		})
	}

	port := model.HealthCheckPort
	if port.IsUnknown() {
		port = albTargetGroupUintHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *uint64 {
			return c.HealthCheckPort
		})
	}

	protocol := model.HealthCheckProtocol
	if protocol.IsUnknown() {
		protocol = albTargetGroupStringHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *string {
			return c.HealthCheckProtocol
		})
	}

	timeout := model.HealthCheckTimeout
	if timeout.IsUnknown() {
		timeout = albTargetGroupUintHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *uint64 {
			return c.HealthCheckTimeout
		})
	}

	unhealthyThreshold := model.HealthCheckUnhealthyThreshold
	if unhealthyThreshold.IsUnknown() {
		unhealthyThreshold = albTargetGroupUintHealthCheckValue(cloud, func(c *albv20251030.HealthCheckConfig) *uint64 {
			return c.HealthCheckUnhealthyThreshold
		})
	}

	value, d := types.ObjectValue(attrTypes, map[string]attr.Value{
		"health_check_enabled":             enabled,
		"health_check_codes":               codes,
		"health_check_healthy_threshold":   healthyThreshold,
		"health_check_host":                host,
		"health_check_http_version":        httpVersion,
		"health_check_interval":            interval,
		"health_check_method":              method,
		"health_check_path":                path,
		"health_check_port":                port,
		"health_check_protocol":            protocol,
		"health_check_timeout":             timeout,
		"health_check_unhealthy_threshold": unhealthyThreshold,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// applyAlbTargetGroupStickySessionConfig merges the cloud session persistence
// configuration into the planned object: sub-fields the plan already knows
// are kept verbatim, unknown sub-fields adopt the cloud answer, and no
// unknown value can leak into the state.
func applyAlbTargetGroupStickySessionConfig(ctx context.Context, plan types.Object, cloud *albv20251030.StickySessionConfig, diags *diag.Diagnostics) types.Object {
	attrTypes := albTargetGroupStickySessionConfigAttrTypes()

	if plan.IsNull() && !plan.IsUnknown() {
		return plan
	}

	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(attrTypes)
		}

		return flattenAlbTargetGroupStickySessionConfig(ctx, cloud, types.ObjectNull(attrTypes), diags)
	}

	var model AlbTargetGroupStickySessionConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	enabled := model.StickySessionEnabled
	if enabled.IsUnknown() {
		if cloud != nil {
			enabled = fwHelper.BoolValueOrNull(cloud.StickySessionEnabled)
		} else {
			enabled = types.BoolNull()
		}
	}

	cookie := model.Cookie
	if cookie.IsUnknown() {
		if cloud != nil && cloud.Cookie != nil && *cloud.Cookie != "" {
			cookie = types.StringValue(*cloud.Cookie)
		} else {
			cookie = types.StringNull()
		}
	}

	cookieTimeout := model.CookieTimeout
	if cookieTimeout.IsUnknown() {
		switch {
		case cloud != nil && cloud.CookieTimeout != nil:
			cookieTimeout = types.Int64Value(*cloud.CookieTimeout)
		default:
			// The cloud omits CookieTimeout when session persistence is
			// disabled while still applying its documented default, so the
			// same default resolves the planned unknown.
			cookieTimeout = types.Int64Value(albTargetGroupStickySessionCookieTimeoutDefault)
		}
	}

	stickySessionType := model.StickySessionType
	if stickySessionType.IsUnknown() {
		if cloud != nil && cloud.StickySessionType != nil && *cloud.StickySessionType != "" {
			stickySessionType = types.StringValue(*cloud.StickySessionType)
		} else {
			stickySessionType = types.StringValue(albTargetGroupStickySessionTypeDefault)
		}
	}

	value, d := types.ObjectValue(attrTypes, map[string]attr.Value{
		"sticky_session_enabled": enabled,
		"cookie":                 cookie,
		"cookie_timeout":         cookieTimeout,
		"sticky_session_type":    stickySessionType,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}
