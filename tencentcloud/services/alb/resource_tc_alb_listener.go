package alb

import (
	"context"
	"errors"
	"fmt"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbListenerResource{}
	_ resource.ResourceWithImportState = &AlbListenerResource{}
	_ resource.ResourceWithModifyPlan  = &AlbListenerResource{}
)

// defaultAlbListenerAsyncTimeout is the built-in maximum duration to wait
// for an asynchronous listener task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "20m" }`.
const defaultAlbListenerAsyncTimeout = 15 * time.Minute

// NewAlbListenerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbListenerResource() resource.Resource {
	return &AlbListenerResource{}
}

// AlbListenerResource implements resource.Resource for
// tencentcloud_alb_listener.
//
// Every listener write API (create / attributes / delete) is asynchronous
// and returns no task id: each write answer carries only a RequestId, and
// the completion is awaited by polling DescribeAsyncJobs with that request
// id.
type AlbListenerResource struct {
	fw.ResourceWithConfigure
}

// AlbListenerDefaultActionModel maps one element of the default_actions
// list.
type AlbListenerDefaultActionModel struct {
	TargetGroupConfig AlbListenerTargetGroupConfigModel `tfsdk:"target_group_config"`
	Type              types.String                      `tfsdk:"type"`
}

// AlbListenerTargetGroupConfigModel maps the target_group_config object of a
// default action.
type AlbListenerTargetGroupConfigModel struct {
	TargetGroups             types.List   `tfsdk:"target_groups"`
	TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
}

// AlbListenerTargetGroupTupleModel maps one element of the target_groups list.
type AlbListenerTargetGroupTupleModel struct {
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Weight        types.Int64  `tfsdk:"weight"`
}

// AlbListenerTargetGroupStickySessionModel maps the
// target_group_sticky_session object.
type AlbListenerTargetGroupStickySessionModel struct {
	Enabled types.Bool  `tfsdk:"enabled"`
	Timeout types.Int64 `tfsdk:"timeout"`
}

// AlbListenerTagModel maps one element of the tags set.
type AlbListenerTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbListenerXForwardedForConfigModel maps the x_forwarded_for_config object.
type AlbListenerXForwardedForConfigModel struct {
	XForwardedForAlbIdEnabled         types.Bool   `tfsdk:"x_forwarded_for_alb_id_enabled"`
	XForwardedForClientSrcPortEnabled types.Bool   `tfsdk:"x_forwarded_for_client_src_port_enabled"`
	XForwardedForHostEnabled          types.Bool   `tfsdk:"x_forwarded_for_host_enabled"`
	XForwardedForMode                 types.String `tfsdk:"x_forwarded_for_mode"`
	XForwardedForPortEnabled          types.Bool   `tfsdk:"x_forwarded_for_port_enabled"`
	XForwardedForProtoEnabled         types.Bool   `tfsdk:"x_forwarded_for_proto_enabled"`
	XTencentClientIDNEnabled          types.Bool   `tfsdk:"x_tencent_client_idn_enabled"`
	XTencentClientSDNEnabled          types.Bool   `tfsdk:"x_tencent_client_sdn_enabled"`
	XTencentClientSerialEnabled       types.Bool   `tfsdk:"x_tencent_client_serial_enabled"`
	XTencentClientVerifyEnabled       types.Bool   `tfsdk:"x_tencent_client_verify_enabled"`
}

// AlbListenerResourceModel maps the schema attributes; each attribute
// appears exactly once.
type AlbListenerResourceModel struct {
	Id                  types.String           `tfsdk:"id"`
	Timeouts            resourcetimeouts.Value `tfsdk:"timeouts"`
	LoadBalancerId      types.String           `tfsdk:"load_balancer_id"`
	ListenerPort        types.Int64            `tfsdk:"listener_port"`
	ListenerProtocol    types.String           `tfsdk:"listener_protocol"`
	DefaultActions      types.List             `tfsdk:"default_actions"`
	CaCertificateIds    types.List             `tfsdk:"ca_certificate_ids"`
	CaEnabled           types.Bool             `tfsdk:"ca_enabled"`
	CertificateIds      types.List             `tfsdk:"certificate_ids"`
	GzipEnabled         types.Bool             `tfsdk:"gzip_enabled"`
	Http2Enabled        types.Bool             `tfsdk:"http2_enabled"`
	IdleTimeout         types.Int64            `tfsdk:"idle_timeout"`
	ListenerName        types.String           `tfsdk:"listener_name"`
	RequestTimeout      types.Int64            `tfsdk:"request_timeout"`
	SecurityPolicyId    types.String           `tfsdk:"security_policy_id"`
	Tags                types.Set              `tfsdk:"tags"`
	XForwardedForConfig types.Object           `tfsdk:"x_forwarded_for_config"`
}

func (r *AlbListenerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_listener"
}

func (r *AlbListenerResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an application load balancer listener.",
		Attributes: map[string]schema.Attribute{
			// desc-override: composite id of the listener and its parent load
			// balancer, required because the describe and delete APIs address
			// a listener by both ids.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `load_balancer_id#listener_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// LoadBalancerId is the addressing context of every listener API
			// (the parent instance), so changing it forces recreation.
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "Cloud Load Balancer instance ID. The format is alb- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// No update API can change the port or the protocol of an existing
			// listener, so both force recreation.
			"listener_port": schema.Int64Attribute{
				Required:    true,
				Description: "Port used by the load balancing instance frontend. Value: 1-65535.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"listener_protocol": schema.StringAttribute{
				Required:    true,
				Description: "Listening protocol. Parameter Value: HTTP, HTTPS, or QUIC.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// DefaultActions is covered by ModifyListenerAttributes, so it
			// carries no replace modifier.
			"default_actions": schema.ListNestedAttribute{
				Required:    true,
				Description: "Default forwarding rule action list. Currently, a listener supports adding only 1 default forwarding rule action.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"target_group_config": schema.SingleNestedAttribute{
							Required:    true,
							Description: "Forwarding target group configuration. When a listener is created, the target group configuration in the forwarding action enables only a single target group.",
							Attributes: map[string]schema.Attribute{
								"target_groups": schema.ListNestedAttribute{
									Required:    true,
									Description: "Target group list.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"target_group_id": schema.StringAttribute{
												Required:    true,
												Description: "Target group ID in the format of lbtg- followed by 8 alphanumeric characters.",
											},
											"weight": schema.Int64Attribute{
												Optional:    true,
												Computed:    true,
												Description: "Weight. Value range: [0, 100]. Default value: 10.",
											},
										},
									},
								},
								"target_group_sticky_session": schema.SingleNestedAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Session persistence between target groups.",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Required:    true,
											Description: "Whether to enable session persistence. Off by default.",
										},
										"timeout": schema.Int64Attribute{
											Optional:    true,
											Computed:    true,
											Description: "Timeout period in seconds. Value range: 1-86400. Default value: 1000.",
										},
									},
								},
							},
						},
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Forward action type. When a listener is created, the default forward action type only supports forwarding to a target group.",
						},
					},
				},
			},
			// The attributes below are all covered by ModifyListenerAttributes,
			// so none of them carries a replace modifier.
			"ca_certificate_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of CA certificate IDs configured for the listener. Currently, a listener supports adding only 1 CA certificate. This parameter is required when the CaEnabled parameter value is true.",
			},
			"ca_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether mutual authentication is enabled. Value: true: enabled. false (default value): not enabled.",
			},
			"certificate_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of server certificate IDs.",
			},
			"gzip_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether Gzip compression is enabled. Value: true (default): yes. false: no.",
			},
			"http2_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether HTTP/2 is enabled. Default value: false for HTTP and true for HTTPS. Only the HTTPS protocol supports this parameter.",
			},
			"idle_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Connection idle timeout, in seconds. Value range: 1-600. Default value: 15. If no access request is received within the timeout period, load balancing will disconnect the current connection and create a new connection when the next request arrives.",
			},
			"listener_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Custom listener name, containing 1-255 characters. It must contain Chinese and harmless string characters, and can contain Chinese, letters, digits, dashes (-), forward slashes (/), half-width periods (.), and underscores (_).",
			},
			"request_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Connection request timeout period. Unit: second. Value: 1-600. Default value: 60. If the real server does not return a response within the timeout period, load balancing will abandon waiting and return an HTTP 504 error code to the client.",
			},
			"security_policy_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Security policy ID, format: tls- followed by 8 alphanumeric characters.",
			},
			// ModifyListenerAttributes carries no tags, so a configured change
			// forces recreation (Optional+Computed takes
			// RequiresReplaceIfConfigured with UseStateForUnknown).
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag list. Supports up to 20.",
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
			"x_forwarded_for_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "X-Forwarded-For configuration.",
				Attributes: map[string]schema.Attribute{
					"x_forwarded_for_alb_id_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to get the CLB instance ID through the ALB-ID header field. - **true**: Yes. - **false**: No.",
					},
					"x_forwarded_for_client_src_port_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to obtain the port of the client accessing the load balancing instance through the X-Forwarded-Client-srcport header field. - **true**: Yes. - **false**: No.",
					},
					"x_forwarded_for_host_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to enable obtaining the client domain name that accesses the load balancing instance through the X-Forwarded-Host header field. - **true**: yes. - **false**: No.",
					},
					"x_forwarded_for_mode": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Specify how to handle the X-Forwarded-For (XFF) HTTP header field. - **append**: Append mode (default). Appends the real IP of the client to the end of the X-Forwarded-For header, retaining the original XFF link information. -**remove**: Deletion mode. Remove the X-Forwarded-For header field and do not pass this header to the real server. - **passthrough**: Passthrough mode. The X-Forwarded-For header remains unchanged and is directly passed through to the real server without any modification.",
					},
					"x_forwarded_for_port_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to obtain the listening port of the load balancing instance through the X-Forwarded-Port header field. - **true**: yes. - **false**: No.",
					},
					"x_forwarded_for_proto_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to obtain the listening protocol of the load balancing instance through the X-Forwarded-Proto header field. - **true**: yes. - **false**: No.",
					},
					"x_tencent_client_idn_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. - **true**: yes. - **false**: No.",
					},
					"x_tencent_client_sdn_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. - **true**: yes. - **false**: No.",
					},
					"x_tencent_client_serial_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to access the serial number $ssl_client_serial of the client certificate through the X-Tencent-Client-Serial header. - **true**: yes. - **false**: No.",
					},
					"x_tencent_client_verify_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Access the verification result $ssl_client_verify of the client certificate through the X-Tencent-Client-Verify header. - **true**: yes. - **false**: No.",
					},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albListenerTimeoutsBlock(ctx),
		},
	}
}

// albListenerTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. Every listener write API is
// asynchronous, so the create, update and delete stages are all configurable.
func albListenerTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous update task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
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
// It also restores the prior state value for every top-level
// Optional+Computed attribute the configuration leaves unset. The framework
// marks every config-null Computed attribute unknown whenever the proposed
// plan differs from the prior state (MarkComputedNilsAsUnknown). Right after
// `terraform import` the state has no prior `target_group_sticky_session` and
// the proposed plan differs from the prior state (the configured sticky
// session is planned), so every config-null Optional+Computed attribute -
// ca_enabled, gzip_enabled, http2_enabled, idle_timeout, listener_name,
// request_timeout, security_policy_id, ca_certificate_ids, certificate_ids
// and x_forwarded_for_config - is planned `-> (known after apply)` on every
// run. Restoring the state value when the configuration omits the attribute
// gives it plain Computed semantics: the cloud-populated value stays in
// state, and only a real configuration change produces a diff. Configured
// values (including partially configured nested objects) are left untouched,
// as are the create path (no prior state) and the destroy path (null plan).
func (r *AlbListenerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create (no prior state) and destroy (null plan): nothing to restore.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config AlbListenerResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read the plan from resp.Plan so the `timeouts` reconciliation done above
	// is preserved when the model is written back.
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(resp.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.CaCertificateIds.IsNull() && plan.CaCertificateIds.IsUnknown() && !state.CaCertificateIds.IsUnknown() {
		plan.CaCertificateIds = state.CaCertificateIds
	}
	if config.CaEnabled.IsNull() && plan.CaEnabled.IsUnknown() && !state.CaEnabled.IsUnknown() {
		plan.CaEnabled = state.CaEnabled
	}
	if config.CertificateIds.IsNull() && plan.CertificateIds.IsUnknown() && !state.CertificateIds.IsUnknown() {
		plan.CertificateIds = state.CertificateIds
	}
	if config.GzipEnabled.IsNull() && plan.GzipEnabled.IsUnknown() && !state.GzipEnabled.IsUnknown() {
		plan.GzipEnabled = state.GzipEnabled
	}
	if config.Http2Enabled.IsNull() && plan.Http2Enabled.IsUnknown() && !state.Http2Enabled.IsUnknown() {
		plan.Http2Enabled = state.Http2Enabled
	}
	if config.IdleTimeout.IsNull() && plan.IdleTimeout.IsUnknown() && !state.IdleTimeout.IsUnknown() {
		plan.IdleTimeout = state.IdleTimeout
	}
	if config.ListenerName.IsNull() && plan.ListenerName.IsUnknown() && !state.ListenerName.IsUnknown() {
		plan.ListenerName = state.ListenerName
	}
	if config.RequestTimeout.IsNull() && plan.RequestTimeout.IsUnknown() && !state.RequestTimeout.IsUnknown() {
		plan.RequestTimeout = state.RequestTimeout
	}
	if config.SecurityPolicyId.IsNull() && plan.SecurityPolicyId.IsUnknown() && !state.SecurityPolicyId.IsUnknown() {
		plan.SecurityPolicyId = state.SecurityPolicyId
	}

	plan.XForwardedForConfig = albListenerKeepPriorObject(ctx, plan.XForwardedForConfig, state.XForwardedForConfig, config.XForwardedForConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// albListenerKeepPriorObject restores prior state values into a planned nested
// object when the configuration omits the object or one of its leaves. An
// omitted object takes the whole prior state object; a configured object
// restores only the leaves the configuration leaves unset. Unknown
// configuration values and a null/unknown prior state are left untouched.
func albListenerKeepPriorObject(ctx context.Context, planVal, stateVal, configVal types.Object, diags *diag.Diagnostics) types.Object {
	if planVal.IsNull() {
		return planVal
	}

	if configVal.IsNull() {
		if planVal.IsUnknown() && !stateVal.IsUnknown() {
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

	value, d := types.ObjectValue(planVal.AttributeTypes(ctx), planAttrs)
	diags.Append(d...)
	if d.HasError() {
		return planVal
	}

	return value
}

// Create handles `terraform apply` for new resources.
func (r *AlbListenerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbListenerAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createListenerRequest := albv20251030.NewCreateListenerRequest()
	createListenerRequest.LoadBalancerId = fwHelper.StringPointerFromValue(plan.LoadBalancerId)
	createListenerRequest.ListenerPort = fwHelper.Uint64PointerFromValue(plan.ListenerPort)
	createListenerRequest.ListenerProtocol = fwHelper.StringPointerFromValue(plan.ListenerProtocol)
	createListenerRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	createListenerRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
	createListenerRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
	createListenerRequest.CaEnabled = fwHelper.BoolPointerFromValue(plan.CaEnabled)
	createListenerRequest.GzipEnabled = fwHelper.BoolPointerFromValue(plan.GzipEnabled)
	createListenerRequest.Http2Enabled = fwHelper.BoolPointerFromValue(plan.Http2Enabled)
	createListenerRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
	createListenerRequest.ListenerName = fwHelper.StringPointerFromValue(plan.ListenerName)
	createListenerRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
	createListenerRequest.SecurityPolicyId = fwHelper.StringPointerFromValue(plan.SecurityPolicyId)
	createListenerRequest.Tags = expandAlbListenerTags(ctx, plan.Tags, &resp.Diagnostics)
	createListenerRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// The idempotency token is generated internally: it is fixed once per
	// apply, so a retried CreateListener call inside the retry loop cannot
	// create the same listener twice.
	createListenerRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	listenerId, requestId, err := service.CreateListener(ctx, createListenerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			fmt.Sprintf("CreateListener failed: %v", err),
		)

		return
	}

	if listenerId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			"CreateListener returned an empty listener id.",
		)

		return
	}

	// The describe and delete APIs address a listener by both the listener id
	// and the parent load balancer id, so the state id is the composite
	// `load_balancer_id#listener_id` (parent first).
	loadBalancerId := plan.LoadBalancerId.ValueString()
	plan.Id = types.StringValue(fwHelper.IdFormat(loadBalancerId, listenerId))

	// Persist the identity before waiting so a failed or timed-out wait still
	// leaves a destroyable listener in state. The persisted copy has its
	// unknown computed values normalized to null (state can never hold an
	// unknown); the plan itself keeps them unknown so the read-back below can
	// adopt the cloud answer for exactly those attributes.
	persisted := plan
	normalizeAlbListenerComputedUnknowns(ctx, &persisted, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitListenerAsyncResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB listener creation",
			fmt.Sprintf("listener %s creation wait failed: %v", listenerId, err),
		)

		return
	}

	detail, err := service.DescribeListenerDetail(ctx, newAlbListenerDetailRequest(loadBalancerId, listenerId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener after create", err.Error())
		return
	}

	// The apply read-back keeps every value the plan already knows and only
	// adopts the cloud answer for the attributes that were unknown at plan
	// time, so the persisted state always matches the plan.
	resp.Diagnostics.Append(applyAlbListenerCloudValues(ctx, &plan, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbListenerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, err := albListenerParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener", err.Error())
		return
	}

	service := NewAlbService(r.Client())

	detail, err := service.DescribeListenerDetail(ctx, newAlbListenerDetailRequest(loadBalancerId, listenerId))
	if err != nil {
		// A confirmed absent listener is dropped from state so that
		// Terraform plans a recreation.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB listener %s not found, removing from state.", listenerId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB listener", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshAlbListenerModel(ctx, &state, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. ModifyListenerAttributes is the
// single update API; it is called only when an attribute it covers changed,
// and the read-back always runs.
func (r *AlbListenerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, err := albListenerParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating ALB listener", err.Error())
		return
	}

	service := NewAlbService(r.Client())

	caCertificateIdsChanged := !plan.CaCertificateIds.IsUnknown() && !plan.CaCertificateIds.Equal(state.CaCertificateIds)
	caEnabledChanged := !plan.CaEnabled.IsUnknown() && !plan.CaEnabled.Equal(state.CaEnabled)
	certificateIdsChanged := !plan.CertificateIds.IsUnknown() && !plan.CertificateIds.Equal(state.CertificateIds)
	gzipEnabledChanged := !plan.GzipEnabled.IsUnknown() && !plan.GzipEnabled.Equal(state.GzipEnabled)
	http2EnabledChanged := !plan.Http2Enabled.IsUnknown() && !plan.Http2Enabled.Equal(state.Http2Enabled)
	idleTimeoutChanged := !plan.IdleTimeout.IsUnknown() && !plan.IdleTimeout.Equal(state.IdleTimeout)
	listenerNameChanged := !plan.ListenerName.IsUnknown() && !plan.ListenerName.Equal(state.ListenerName)
	requestTimeoutChanged := !plan.RequestTimeout.IsUnknown() && !plan.RequestTimeout.Equal(state.RequestTimeout)
	securityPolicyIdChanged := !plan.SecurityPolicyId.IsUnknown() && !plan.SecurityPolicyId.Equal(state.SecurityPolicyId)
	xForwardedForConfigChanged := !plan.XForwardedForConfig.IsUnknown() && !plan.XForwardedForConfig.Equal(state.XForwardedForConfig)

	attributesChanged := !plan.DefaultActions.Equal(state.DefaultActions) ||
		caCertificateIdsChanged || caEnabledChanged || certificateIdsChanged ||
		gzipEnabledChanged || http2EnabledChanged || idleTimeoutChanged ||
		listenerNameChanged || requestTimeoutChanged || securityPolicyIdChanged ||
		xForwardedForConfigChanged
	if attributesChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbListenerAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyListenerAttributesRequest := albv20251030.NewModifyListenerAttributesRequest()
		modifyListenerAttributesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		modifyListenerAttributesRequest.ListenerId = fwHelper.String(listenerId)
		modifyListenerAttributesRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		// Only send the attributes that actually changed: an explicitly omitted
		// Optional+Computed attribute keeps its prior state value in the plan
		// (see ModifyPlan), and echoing it back unconditionally makes the API
		// reject protocol-incompatible fields (for example CaEnabled on HTTP).
		if caCertificateIdsChanged {
			modifyListenerAttributesRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
		}
		if certificateIdsChanged {
			modifyListenerAttributesRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
		}
		if caEnabledChanged {
			modifyListenerAttributesRequest.CaEnabled = fwHelper.BoolPointerFromValue(plan.CaEnabled)
		}
		if gzipEnabledChanged {
			modifyListenerAttributesRequest.GzipEnabled = fwHelper.BoolPointerFromValue(plan.GzipEnabled)
		}
		if http2EnabledChanged {
			modifyListenerAttributesRequest.Http2Enabled = fwHelper.BoolPointerFromValue(plan.Http2Enabled)
		}
		if idleTimeoutChanged {
			modifyListenerAttributesRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
		}
		if listenerNameChanged {
			modifyListenerAttributesRequest.ListenerName = fwHelper.StringPointerFromValue(plan.ListenerName)
		}
		if requestTimeoutChanged {
			modifyListenerAttributesRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
		}
		if securityPolicyIdChanged {
			modifyListenerAttributesRequest.SecurityPolicyId = fwHelper.StringPointerFromValue(plan.SecurityPolicyId)
		}
		if xForwardedForConfigChanged {
			modifyListenerAttributesRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConfig, &resp.Diagnostics)
		}
		if resp.Diagnostics.HasError() {
			return
		}

		// The idempotency token is generated internally for this write.
		modifyListenerAttributesRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

		requestId, err := service.ModifyListenerAttributes(ctx, modifyListenerAttributesRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB listener",
				fmt.Sprintf("ModifyListenerAttributes failed: %v", err),
			)

			return
		}

		if err := service.WaitListenerAsyncResult(ctx, requestId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB listener update",
				fmt.Sprintf("listener %s update wait failed: %v", listenerId, err),
			)

			return
		}
	}

	detail, err := service.DescribeListenerDetail(ctx, newAlbListenerDetailRequest(loadBalancerId, listenerId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener after update", err.Error())
		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(applyAlbListenerCloudValues(ctx, &plan, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbListenerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbListenerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, err := albListenerParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting ALB listener", err.Error())
		return
	}

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbListenerAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteListenerRequest := albv20251030.NewDeleteListenerRequest()
	deleteListenerRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	deleteListenerRequest.ListenerIds = []*string{fwHelper.String(listenerId)}
	deleteListenerRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	requestId, err := service.DeleteListener(ctx, deleteListenerRequest)
	if err != nil {
		// Deleting an already-absent listener succeeds idempotently.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB listener %s not found, skipping delete.", listenerId),
			)

			return
		}

		resp.Diagnostics.AddError(
			"Error deleting ALB listener",
			fmt.Sprintf("DeleteListener failed: %v", err),
		)

		return
	}

	if err := service.WaitListenerAsyncResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB listener deletion",
			fmt.Sprintf("listener %s deletion wait failed: %v", listenerId, err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `load_balancer_id#listener_id`.
func (r *AlbListenerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[0])...)
}

// albListenerParseId splits the composite state id into the load balancer id
// and the listener id.
func albListenerParseId(id string) (loadBalancerId string, listenerId string, err error) {
	parts, parseErr := fwHelper.IdParseErr(id, 2)
	if parseErr != nil {
		err = fmt.Errorf("invalid ALB listener id %q: %w", id, parseErr)
		return
	}

	return parts[0], parts[1], nil
}

// newAlbListenerDetailRequest builds the exact-lookup describe request.
func newAlbListenerDetailRequest(loadBalancerId, listenerId string) *albv20251030.DescribeListenerDetailRequest {
	request := albv20251030.NewDescribeListenerDetailRequest()
	request.LoadBalancerId = fwHelper.String(loadBalancerId)
	request.ListenerId = fwHelper.String(listenerId)

	return request
}

// applyAlbListenerCloudValues merges the cloud answer into a model that is
// about to be persisted after an apply. Attributes whose plan value is
// already known keep that value verbatim (the plan-equality invariant of the
// apply read-back); only attributes that were unknown at plan time adopt the
// cloud answer, so no unknown value can leak into the state. Drift is
// reported by Read instead.
func applyAlbListenerCloudValues(ctx context.Context, m *AlbListenerResourceModel, detail *albv20251030.DescribeListenerDetailResponseParams) diag.Diagnostics {
	var diags diag.Diagnostics

	if detail == nil {
		return diags
	}

	if m.CaCertificateIds.IsUnknown() {
		m.CaCertificateIds = fwHelper.ListFromPointers(ctx, types.StringType, detail.CaCertificateIds, &diags)
	}

	if m.CertificateIds.IsUnknown() {
		m.CertificateIds = fwHelper.ListFromPointers(ctx, types.StringType, detail.CertificateIds, &diags)
	}

	if m.CaEnabled.IsUnknown() {
		m.CaEnabled = fwHelper.BoolValueOrNull(detail.CaEnabled)
	}

	if m.GzipEnabled.IsUnknown() {
		m.GzipEnabled = fwHelper.BoolValueOrNull(detail.GzipEnabled)
	}

	if m.Http2Enabled.IsUnknown() {
		m.Http2Enabled = fwHelper.BoolValueOrNull(detail.Http2Enabled)
	}

	if m.IdleTimeout.IsUnknown() {
		m.IdleTimeout = fwHelper.Int64ValueFromUint(detail.IdleTimeout)
	}

	if m.ListenerName.IsUnknown() {
		m.ListenerName = fwHelper.StringPointerValueOrNull(detail.ListenerName)
	}

	if m.RequestTimeout.IsUnknown() {
		m.RequestTimeout = fwHelper.Int64ValueFromUint(detail.RequestTimeout)
	}

	if m.SecurityPolicyId.IsUnknown() {
		m.SecurityPolicyId = fwHelper.StringPointerValueOrNull(detail.SecurityPolicyId)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenAlbListenerTags(ctx, detail.Tags, types.SetNull(types.ObjectType{AttrTypes: albListenerTagAttrTypes()}), &diags)
	}

	m.DefaultActions = applyAlbListenerDefaultActions(ctx, m.DefaultActions, detail.DefaultActions, &diags)
	m.XForwardedForConfig = applyAlbListenerXForwardedForConfig(ctx, m.XForwardedForConfig, detail.XForwardedForConfig, &diags)

	return diags
}

// refreshAlbListenerModel copies the cloud-side values into the model during
// a Read refresh. User-configurable attributes keep the previous value when
// the cloud omits them, while the purely computed ones record the truthful
// cloud value.
func refreshAlbListenerModel(ctx context.Context, m *AlbListenerResourceModel, detail *albv20251030.DescribeListenerDetailResponseParams) diag.Diagnostics {
	var diags diag.Diagnostics

	if detail == nil {
		return diags
	}

	m.LoadBalancerId = fwHelper.StringValueOrPrev(detail.LoadBalancerId, m.LoadBalancerId)
	m.ListenerPort = fwHelper.Int64ValueFromUintOrPrev(detail.ListenerPort, m.ListenerPort)
	m.ListenerProtocol = fwHelper.StringValueOrPrev(detail.ListenerProtocol, m.ListenerProtocol)
	m.ListenerName = fwHelper.StringValueOrPrev(detail.ListenerName, m.ListenerName)
	m.SecurityPolicyId = fwHelper.StringValueOrPrev(detail.SecurityPolicyId, m.SecurityPolicyId)
	m.CaEnabled = fwHelper.BoolValueOrPrev(detail.CaEnabled, m.CaEnabled)
	m.GzipEnabled = fwHelper.BoolValueOrPrev(detail.GzipEnabled, m.GzipEnabled)
	m.Http2Enabled = fwHelper.BoolValueOrPrev(detail.Http2Enabled, m.Http2Enabled)
	m.IdleTimeout = fwHelper.Int64ValueFromUintOrPrev(detail.IdleTimeout, m.IdleTimeout)
	m.RequestTimeout = fwHelper.Int64ValueFromUintOrPrev(detail.RequestTimeout, m.RequestTimeout)

	m.CaCertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, detail.CaCertificateIds, m.CaCertificateIds, &diags)
	m.CertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, detail.CertificateIds, m.CertificateIds, &diags)
	m.Tags = flattenAlbListenerTags(ctx, detail.Tags, m.Tags, &diags)
	m.DefaultActions = flattenAlbListenerDefaultActions(ctx, detail.DefaultActions, m.DefaultActions, &diags)
	m.XForwardedForConfig = flattenAlbListenerXForwardedForConfig(detail.XForwardedForConfig, m.XForwardedForConfig, &diags)

	return diags
}

// normalizeAlbListenerComputedUnknowns rewrites unknown computed attributes
// (including the unknown leaves of the configured nested objects) to null so
// the model can be persisted into state before the read-back fills them with
// the cloud-side values.
func normalizeAlbListenerComputedUnknowns(ctx context.Context, m *AlbListenerResourceModel, diags *diag.Diagnostics) {
	if m.CaCertificateIds.IsUnknown() {
		m.CaCertificateIds = types.ListNull(types.StringType)
	}

	if m.CertificateIds.IsUnknown() {
		m.CertificateIds = types.ListNull(types.StringType)
	}

	if m.CaEnabled.IsUnknown() {
		m.CaEnabled = types.BoolNull()
	}

	if m.GzipEnabled.IsUnknown() {
		m.GzipEnabled = types.BoolNull()
	}

	if m.Http2Enabled.IsUnknown() {
		m.Http2Enabled = types.BoolNull()
	}

	if m.IdleTimeout.IsUnknown() {
		m.IdleTimeout = types.Int64Null()
	}

	if m.ListenerName.IsUnknown() {
		m.ListenerName = types.StringNull()
	}

	if m.RequestTimeout.IsUnknown() {
		m.RequestTimeout = types.Int64Null()
	}

	if m.SecurityPolicyId.IsUnknown() {
		m.SecurityPolicyId = types.StringNull()
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: albListenerTagAttrTypes()})
	}

	if m.XForwardedForConfig.IsUnknown() {
		m.XForwardedForConfig = types.ObjectNull(albListenerXForwardedForConfigAttrTypes())
	}

	m.DefaultActions = normalizeAlbListenerDefaultActions(ctx, m.DefaultActions, diags)
}

// normalizeAlbListenerDefaultActions rewrites the unknown computed leaves of
// the configured default_actions list to null.
func normalizeAlbListenerDefaultActions(ctx context.Context, v types.List, diags *diag.Diagnostics) types.List {
	if v.IsNull() || v.IsUnknown() {
		return v
	}

	var models []AlbListenerDefaultActionModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return v
	}

	for i := range models {
		var config AlbListenerTargetGroupConfigModel
		config = models[i].TargetGroupConfig

		var tuples []AlbListenerTargetGroupTupleModel
		diags.Append(config.TargetGroups.ElementsAs(ctx, &tuples, false)...)
		if diags.HasError() {
			return v
		}

		for j := range tuples {
			if tuples[j].Weight.IsUnknown() {
				tuples[j].Weight = types.Int64Null()
			}
		}

		config.TargetGroups = types.ListValueMust(types.ObjectType{AttrTypes: albListenerTargetGroupTupleAttrTypes()}, albListenerTupleValues(tuples))
		config.TargetGroupStickySession = normalizeAlbListenerStickySession(ctx, config.TargetGroupStickySession, diags)
		if diags.HasError() {
			return v
		}

		models[i].TargetGroupConfig = config
	}

	value, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: albListenerDefaultActionAttrTypes()}, models)
	diags.Append(d...)
	if d.HasError() {
		return v
	}

	return value
}

// normalizeAlbListenerStickySession rewrites the unknown computed values of
// the target_group_sticky_session object to null.
func normalizeAlbListenerStickySession(ctx context.Context, v types.Object, diags *diag.Diagnostics) types.Object {
	if v.IsNull() || v.IsUnknown() {
		return v
	}

	var model AlbListenerTargetGroupStickySessionModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return v
	}

	if model.Timeout.IsUnknown() {
		model.Timeout = types.Int64Null()
	}

	value, d := types.ObjectValue(albListenerTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
		"enabled": model.Enabled,
		"timeout": model.Timeout,
	})
	diags.Append(d...)
	if d.HasError() {
		return v
	}

	return value
}

// albListenerTupleValues converts the target group tuple models into
// framework attribute values.
func albListenerTupleValues(tuples []AlbListenerTargetGroupTupleModel) []attr.Value {
	values := make([]attr.Value, 0, len(tuples))
	for _, tuple := range tuples {
		values = append(values, types.ObjectValueMust(albListenerTargetGroupTupleAttrTypes(), map[string]attr.Value{
			"target_group_id": tuple.TargetGroupId,
			"weight":          tuple.Weight,
		}))
	}

	return values
}

// albListenerTagAttrTypes mirrors the element type of tags.
func albListenerTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albListenerTargetGroupTupleAttrTypes mirrors the element type of
// target_groups.
func albListenerTargetGroupTupleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}
}

// albListenerTargetGroupStickySessionAttrTypes mirrors the
// target_group_sticky_session object type.
func albListenerTargetGroupStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}
}

// albListenerTargetGroupConfigAttrTypes mirrors the target_group_config
// object type.
func albListenerTargetGroupConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_groups":               types.ListType{ElemType: types.ObjectType{AttrTypes: albListenerTargetGroupTupleAttrTypes()}},
		"target_group_sticky_session": types.ObjectType{AttrTypes: albListenerTargetGroupStickySessionAttrTypes()},
	}
}

// albListenerDefaultActionAttrTypes mirrors the element type of
// default_actions.
func albListenerDefaultActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_config": types.ObjectType{AttrTypes: albListenerTargetGroupConfigAttrTypes()},
		"type":                types.StringType,
	}
}

// albListenerXForwardedForConfigAttrTypes mirrors the x_forwarded_for_config
// object type.
func albListenerXForwardedForConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"x_forwarded_for_alb_id_enabled":          types.BoolType,
		"x_forwarded_for_client_src_port_enabled": types.BoolType,
		"x_forwarded_for_host_enabled":            types.BoolType,
		"x_forwarded_for_mode":                    types.StringType,
		"x_forwarded_for_port_enabled":            types.BoolType,
		"x_forwarded_for_proto_enabled":           types.BoolType,
		"x_tencent_client_idn_enabled":            types.BoolType,
		"x_tencent_client_sdn_enabled":            types.BoolType,
		"x_tencent_client_serial_enabled":         types.BoolType,
		"x_tencent_client_verify_enabled":         types.BoolType,
	}
}

// expandAlbListenerDefaultActions converts the default actions list into the
// SDK request list.
func expandAlbListenerDefaultActions(ctx context.Context, v types.List, diags *diag.Diagnostics) []*albv20251030.DefaultAction {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbListenerDefaultActionModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.DefaultAction, 0, len(models))
	for _, model := range models {
		item := &albv20251030.DefaultAction{}
		if !model.Type.IsNull() && !model.Type.IsUnknown() {
			item.Type = model.Type.ValueStringPointer()
		}

		var config AlbListenerTargetGroupConfigModel
		config = model.TargetGroupConfig

		item.TargetGroupConfig = expandAlbListenerTargetGroupConfig(ctx, config, diags)
		if diags.HasError() {
			return nil
		}

		items = append(items, item)
	}

	return items
}

// expandAlbListenerTargetGroupConfig converts the target group configuration
// model into the SDK request object.
func expandAlbListenerTargetGroupConfig(ctx context.Context, model AlbListenerTargetGroupConfigModel, diags *diag.Diagnostics) *albv20251030.TargetGroupConfig {
	config := &albv20251030.TargetGroupConfig{}

	if !model.TargetGroups.IsNull() && !model.TargetGroups.IsUnknown() {
		var tuples []AlbListenerTargetGroupTupleModel
		diags.Append(model.TargetGroups.ElementsAs(ctx, &tuples, false)...)
		if diags.HasError() {
			return nil
		}

		groups := make([]*albv20251030.TargetGroupTuple, 0, len(tuples))
		for _, tuple := range tuples {
			group := &albv20251030.TargetGroupTuple{}
			if !tuple.TargetGroupId.IsNull() && !tuple.TargetGroupId.IsUnknown() {
				group.TargetGroupId = tuple.TargetGroupId.ValueStringPointer()
			}

			if !tuple.Weight.IsNull() && !tuple.Weight.IsUnknown() {
				group.Weight = fwHelper.Int64PointerFromValue(tuple.Weight)
			}

			groups = append(groups, group)
		}

		config.TargetGroups = groups
	}

	if !model.TargetGroupStickySession.IsNull() && !model.TargetGroupStickySession.IsUnknown() {
		var sticky AlbListenerTargetGroupStickySessionModel
		diags.Append(model.TargetGroupStickySession.As(ctx, &sticky, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		stickySession := &albv20251030.TargetGroupStickySession{}
		if !sticky.Enabled.IsNull() && !sticky.Enabled.IsUnknown() {
			stickySession.Enabled = sticky.Enabled.ValueBoolPointer()
		}

		if !sticky.Timeout.IsNull() && !sticky.Timeout.IsUnknown() {
			stickySession.Timeout = fwHelper.Int64PointerFromValue(sticky.Timeout)
		}

		config.TargetGroupStickySession = stickySession
	}

	return config
}

// expandAlbListenerTags converts the tag set into the SDK request list.
func expandAlbListenerTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbListenerTagModel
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

// expandAlbListenerXForwardedForConfig converts the X-Forwarded-For
// configuration model into the SDK request object.
func expandAlbListenerXForwardedForConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.XForwardedForConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbListenerXForwardedForConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	config := &albv20251030.XForwardedForConfig{}
	config.XForwardedForAlbIdEnabled = fwHelper.BoolPointerFromValue(model.XForwardedForAlbIdEnabled)
	config.XForwardedForClientSrcPortEnabled = fwHelper.BoolPointerFromValue(model.XForwardedForClientSrcPortEnabled)
	config.XForwardedForHostEnabled = fwHelper.BoolPointerFromValue(model.XForwardedForHostEnabled)
	config.XForwardedForMode = fwHelper.StringPointerFromValue(model.XForwardedForMode)
	config.XForwardedForPortEnabled = fwHelper.BoolPointerFromValue(model.XForwardedForPortEnabled)
	config.XForwardedForProtoEnabled = fwHelper.BoolPointerFromValue(model.XForwardedForProtoEnabled)
	config.XTencentClientIDNEnabled = fwHelper.BoolPointerFromValue(model.XTencentClientIDNEnabled)
	config.XTencentClientSDNEnabled = fwHelper.BoolPointerFromValue(model.XTencentClientSDNEnabled)
	config.XTencentClientSerialEnabled = fwHelper.BoolPointerFromValue(model.XTencentClientSerialEnabled)
	config.XTencentClientVerifyEnabled = fwHelper.BoolPointerFromValue(model.XTencentClientVerifyEnabled)

	return config
}

// flattenAlbListenerTags converts the cloud answer into the tags set,
// keeping the previous value when the cloud omits the list.
func flattenAlbListenerTags(ctx context.Context, cloud []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbListenerTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbListenerTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	elemType := types.ObjectType{AttrTypes: albListenerTagAttrTypes()}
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

// flattenAlbListenerDefaultActions converts the cloud answer into the
// default_actions list, keeping the previous value when the cloud omits the
// list.
func flattenAlbListenerDefaultActions(ctx context.Context, cloud []*albv20251030.DefaultAction, prev types.List, diags *diag.Diagnostics) types.List {
	if cloud == nil {
		return prev
	}

	// The API does not return TargetGroupStickySession in the listener
	// detail response, so the previous entries are kept by position to
	// preserve a configured sticky session across refreshes.
	var prevModels []AlbListenerDefaultActionModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.ElementsAs(ctx, &prevModels, false)...)
		if diags.HasError() {
			return prev
		}
	}

	models := make([]AlbListenerDefaultActionModel, 0, len(cloud))
	for i, item := range cloud {
		if item == nil {
			continue
		}

		model := AlbListenerDefaultActionModel{
			Type: fwHelper.StringPointerValueOrNull(item.Type),
		}

		if item.TargetGroupConfig != nil {
			var tuples []AlbListenerTargetGroupTupleModel
			for _, group := range item.TargetGroupConfig.TargetGroups {
				if group == nil {
					continue
				}

				tuples = append(tuples, AlbListenerTargetGroupTupleModel{
					TargetGroupId: fwHelper.StringPointerValueOrNull(group.TargetGroupId),
					Weight:        fwHelper.Int64ValueOrNull(group.Weight),
				})
			}

			elemType := types.ObjectType{AttrTypes: albListenerTargetGroupTupleAttrTypes()}
			var groups types.List
			if len(tuples) == 0 {
				groups = types.ListNull(elemType)
			} else {
				value, d := types.ListValueFrom(ctx, elemType, tuples)
				diags.Append(d...)
				if d.HasError() {
					return prev
				}

				groups = value
			}

			stickySession := types.ObjectNull(albListenerTargetGroupStickySessionAttrTypes())
			if item.TargetGroupConfig.TargetGroupStickySession != nil {
				stickySession = flattenAlbListenerStickySession(item.TargetGroupConfig.TargetGroupStickySession, diags)
				if diags.HasError() {
					return prev
				}
			} else if i < len(prevModels) {
				priorStickySession := prevModels[i].TargetGroupConfig.TargetGroupStickySession
				if !priorStickySession.IsNull() && !priorStickySession.IsUnknown() {
					stickySession = priorStickySession
				}
			}

			model.TargetGroupConfig = AlbListenerTargetGroupConfigModel{
				TargetGroups:             groups,
				TargetGroupStickySession: stickySession,
			}
		}

		models = append(models, model)
	}

	elemType := types.ObjectType{AttrTypes: albListenerDefaultActionAttrTypes()}
	value, d := types.ListValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// flattenAlbListenerStickySession converts the cloud answer into the
// target_group_sticky_session object.
func flattenAlbListenerStickySession(cloud *albv20251030.TargetGroupStickySession, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albListenerTargetGroupStickySessionAttrTypes())
	}

	value, d := types.ObjectValue(albListenerTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
		"enabled": fwHelper.BoolValueOrNull(cloud.Enabled),
		"timeout": fwHelper.Int64ValueOrNull(cloud.Timeout),
	})
	diags.Append(d...)
	if d.HasError() {
		return types.ObjectNull(albListenerTargetGroupStickySessionAttrTypes())
	}

	return value
}

// flattenAlbListenerXForwardedForConfig converts the cloud answer into the
// x_forwarded_for_config object, keeping the previous value when the cloud
// omits the object. An object whose leaves are all null is normalized to
// null so a configuration that omits the object is not reported as drift.
func flattenAlbListenerXForwardedForConfig(cloud *albv20251030.XForwardedForConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	value, d := types.ObjectValue(albListenerXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          fwHelper.BoolValueOrNull(cloud.XForwardedForAlbIdEnabled),
		"x_forwarded_for_client_src_port_enabled": fwHelper.BoolValueOrNull(cloud.XForwardedForClientSrcPortEnabled),
		"x_forwarded_for_host_enabled":            fwHelper.BoolValueOrNull(cloud.XForwardedForHostEnabled),
		"x_forwarded_for_mode":                    fwHelper.StringPointerValueOrNull(cloud.XForwardedForMode),
		"x_forwarded_for_port_enabled":            fwHelper.BoolValueOrNull(cloud.XForwardedForPortEnabled),
		"x_forwarded_for_proto_enabled":           fwHelper.BoolValueOrNull(cloud.XForwardedForProtoEnabled),
		"x_tencent_client_idn_enabled":            fwHelper.BoolValueOrNull(cloud.XTencentClientIDNEnabled),
		"x_tencent_client_sdn_enabled":            fwHelper.BoolValueOrNull(cloud.XTencentClientSDNEnabled),
		"x_tencent_client_serial_enabled":         fwHelper.BoolValueOrNull(cloud.XTencentClientSerialEnabled),
		"x_tencent_client_verify_enabled":         fwHelper.BoolValueOrNull(cloud.XTencentClientVerifyEnabled),
	})
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	if albListenerObjectAllLeavesNull(value) {
		return types.ObjectNull(albListenerXForwardedForConfigAttrTypes())
	}

	return value
}

// applyAlbListenerDefaultActions merges the cloud answer into the configured
// default_actions list: leaves the plan already knows are kept verbatim,
// unknown computed leaves (weight, the whole sticky session object, its
// timeout) adopt the cloud answer (or a typed null).
func applyAlbListenerDefaultActions(ctx context.Context, plan types.List, cloud []*albv20251030.DefaultAction, diags *diag.Diagnostics) types.List {
	if plan.IsNull() || plan.IsUnknown() {
		return plan
	}

	var models []AlbListenerDefaultActionModel
	diags.Append(plan.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return plan
	}

	for i := range models {
		if i >= len(cloud) || cloud[i] == nil {
			continue
		}

		action := cloud[i]

		var config AlbListenerTargetGroupConfigModel
		config = models[i].TargetGroupConfig

		if action.TargetGroupConfig != nil {
			if !config.TargetGroups.IsNull() && !config.TargetGroups.IsUnknown() {
				var tuples []AlbListenerTargetGroupTupleModel
				diags.Append(config.TargetGroups.ElementsAs(ctx, &tuples, false)...)
				if diags.HasError() {
					return plan
				}

				for j := range tuples {
					if !tuples[j].Weight.IsUnknown() {
						continue
					}

					tuples[j].Weight = types.Int64Null()
					if j < len(action.TargetGroupConfig.TargetGroups) && action.TargetGroupConfig.TargetGroups[j] != nil &&
						action.TargetGroupConfig.TargetGroups[j].Weight != nil {
						tuples[j].Weight = fwHelper.Int64ValueOrNull(action.TargetGroupConfig.TargetGroups[j].Weight)
					}
				}

				value, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: albListenerTargetGroupTupleAttrTypes()}, tuples)
				diags.Append(d...)
				if d.HasError() {
					return plan
				}

				config.TargetGroups = value
			}

			config.TargetGroupStickySession = applyAlbListenerStickySession(ctx, config.TargetGroupStickySession, action.TargetGroupConfig.TargetGroupStickySession, diags)
			if diags.HasError() {
				return plan
			}
		}

		models[i].TargetGroupConfig = config
	}

	value, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: albListenerDefaultActionAttrTypes()}, models)
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// applyAlbListenerStickySession merges the cloud answer into the
// target_group_sticky_session object: a known object keeps its known leaves
// verbatim while its unknown leaves adopt the cloud answer; an unknown object
// adopts the whole cloud answer (or null).
func applyAlbListenerStickySession(ctx context.Context, plan types.Object, cloud *albv20251030.TargetGroupStickySession, diags *diag.Diagnostics) types.Object {
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(albListenerTargetGroupStickySessionAttrTypes())
		}

		return flattenAlbListenerStickySession(cloud, diags)
	}

	if plan.IsNull() {
		return plan
	}

	var model AlbListenerTargetGroupStickySessionModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	if model.Timeout.IsUnknown() && cloud != nil {
		model.Timeout = fwHelper.Int64ValueOrNull(cloud.Timeout)
	} else if model.Timeout.IsUnknown() {
		model.Timeout = types.Int64Null()
	}

	value, d := types.ObjectValue(albListenerTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
		"enabled": model.Enabled,
		"timeout": model.Timeout,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// applyAlbListenerXForwardedForConfig merges the cloud answer into the
// x_forwarded_for_config object: a known object keeps its known leaves
// verbatim while its unknown leaves adopt the cloud answer; an unknown
// object adopts the whole cloud answer (or null).
func applyAlbListenerXForwardedForConfig(ctx context.Context, plan types.Object, cloud *albv20251030.XForwardedForConfig, diags *diag.Diagnostics) types.Object {
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(albListenerXForwardedForConfigAttrTypes())
		}

		return flattenAlbListenerXForwardedForConfig(cloud, types.ObjectNull(albListenerXForwardedForConfigAttrTypes()), diags)
	}

	if plan.IsNull() {
		return plan
	}

	var model AlbListenerXForwardedForConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	if model.XForwardedForAlbIdEnabled.IsUnknown() {
		model.XForwardedForAlbIdEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XForwardedForAlbIdEnabled })
	}

	if model.XForwardedForClientSrcPortEnabled.IsUnknown() {
		model.XForwardedForClientSrcPortEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XForwardedForClientSrcPortEnabled })
	}

	if model.XForwardedForHostEnabled.IsUnknown() {
		model.XForwardedForHostEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XForwardedForHostEnabled })
	}

	if model.XForwardedForMode.IsUnknown() {
		if cloud != nil {
			model.XForwardedForMode = fwHelper.StringPointerValueOrNull(cloud.XForwardedForMode)
		} else {
			model.XForwardedForMode = types.StringNull()
		}
	}

	if model.XForwardedForPortEnabled.IsUnknown() {
		model.XForwardedForPortEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XForwardedForPortEnabled })
	}

	if model.XForwardedForProtoEnabled.IsUnknown() {
		model.XForwardedForProtoEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XForwardedForProtoEnabled })
	}

	if model.XTencentClientIDNEnabled.IsUnknown() {
		model.XTencentClientIDNEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XTencentClientIDNEnabled })
	}

	if model.XTencentClientSDNEnabled.IsUnknown() {
		model.XTencentClientSDNEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XTencentClientSDNEnabled })
	}

	if model.XTencentClientSerialEnabled.IsUnknown() {
		model.XTencentClientSerialEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XTencentClientSerialEnabled })
	}

	if model.XTencentClientVerifyEnabled.IsUnknown() {
		model.XTencentClientVerifyEnabled = albListenerBoolOrNull(cloud, func(c *albv20251030.XForwardedForConfig) *bool { return c.XTencentClientVerifyEnabled })
	}

	value, d := types.ObjectValue(albListenerXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_alb_id_enabled":          model.XForwardedForAlbIdEnabled,
		"x_forwarded_for_client_src_port_enabled": model.XForwardedForClientSrcPortEnabled,
		"x_forwarded_for_host_enabled":            model.XForwardedForHostEnabled,
		"x_forwarded_for_mode":                    model.XForwardedForMode,
		"x_forwarded_for_port_enabled":            model.XForwardedForPortEnabled,
		"x_forwarded_for_proto_enabled":           model.XForwardedForProtoEnabled,
		"x_tencent_client_idn_enabled":            model.XTencentClientIDNEnabled,
		"x_tencent_client_sdn_enabled":            model.XTencentClientSDNEnabled,
		"x_tencent_client_serial_enabled":         model.XTencentClientSerialEnabled,
		"x_tencent_client_verify_enabled":         model.XTencentClientVerifyEnabled,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// albListenerBoolOrNull reads one bool leaf of the X-Forwarded-For
// configuration, treating a missing cloud object as null.
func albListenerBoolOrNull(cloud *albv20251030.XForwardedForConfig, pick func(*albv20251030.XForwardedForConfig) *bool) types.Bool {
	if cloud == nil {
		return types.BoolNull()
	}

	return fwHelper.BoolValueOrNull(pick(cloud))
}

// albListenerObjectAllLeavesNull reports whether every attribute value of
// the object is null.
func albListenerObjectAllLeavesNull(v types.Object) bool {
	for _, value := range v.Attributes() {
		if !value.IsNull() {
			return false
		}
	}

	return true
}
