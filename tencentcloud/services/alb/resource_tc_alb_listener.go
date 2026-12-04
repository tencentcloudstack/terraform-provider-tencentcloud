// Package alb contains the framework managed resources of the ALB
// (Application Load Balancer) product.
package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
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

// Compile-time interface assertions (repo convention: only assert the
// extension interfaces; the base resource.Resource interface is checked
// implicitly by the factory return value).
var (
	_ resource.ResourceWithConfigure = &AlbListenerResource{}
)

// NewAlbListenerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbListenerResource() resource.Resource {
	return &AlbListenerResource{}
}

// AlbListenerResource implements resource.Resource for
// tencentcloud_alb_listener.
type AlbListenerResource struct {
	fw.ResourceWithConfigure
}

// AlbListenerResourceModel maps the schema attributes.
type AlbListenerResourceModel struct {
	Id             types.String `tfsdk:"id"`
	LoadBalancerId types.String `tfsdk:"load_balancer_id"`

	ListenerName      types.String `tfsdk:"listener_name"`
	ListenerProtocol  types.String `tfsdk:"listener_protocol"`
	ListenerPort      types.Int64  `tfsdk:"listener_port"`
	DefaultActions    types.List   `tfsdk:"default_actions"`
	CertificateIds    types.List   `tfsdk:"certificate_ids"`
	CaCertificateIds  types.List   `tfsdk:"ca_certificate_ids"`
	CaEnabled         types.Bool   `tfsdk:"ca_enabled"`
	SecurityPolicyId  types.String `tfsdk:"security_policy_id"`
	GzipEnabled       types.Bool   `tfsdk:"gzip_enabled"`
	Http2Enabled      types.Bool   `tfsdk:"http2_enabled"`
	IdleTimeout       types.Int64  `tfsdk:"idle_timeout"`
	RequestTimeout    types.Int64  `tfsdk:"request_timeout"`
	XForwardedForConf types.Object `tfsdk:"x_forwarded_for_config"`
	Tags              types.Set    `tfsdk:"tags"`
}

// AlbListenerDefaultActionAttrTypes returns the attribute types of one
// default_actions entry. It is shared by every conversion so the
// schema-facing shape never drifts, and it is exported so the external
// test package can build the same object value.
func AlbListenerDefaultActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":                types.StringType,
		"target_group_config": types.ObjectType{AttrTypes: AlbListenerTargetGroupConfigAttrTypes()},
	}
}

// AlbListenerTargetGroupConfigAttrTypes returns the attribute types of the
// target_group_config object inside one default_actions entry.
func AlbListenerTargetGroupConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_groups":               types.ListType{ElemType: types.ObjectType{AttrTypes: AlbListenerTargetGroupAttrTypes()}},
		"target_group_sticky_session": types.ObjectType{AttrTypes: AlbListenerTargetGroupStickySessionAttrTypes()},
	}
}

// AlbListenerTargetGroupAttrTypes returns the attribute types of one
// target_groups entry.
func AlbListenerTargetGroupAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}
}

// AlbListenerTargetGroupStickySessionAttrTypes returns the attribute types of
// the target_group_sticky_session object.
func AlbListenerTargetGroupStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}
}

// AlbListenerXForwardedForConfigAttrTypes returns the attribute types of the
// x_forwarded_for_config object. It is shared by every conversion so the
// schema-facing shape never drifts, and it is exported so the external test
// package can build the same object value.
func AlbListenerXForwardedForConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"x_forwarded_for_mode":                    types.StringType,
		"x_forwarded_for_proto_enabled":           types.BoolType,
		"x_forwarded_for_port_enabled":            types.BoolType,
		"x_forwarded_for_host_enabled":            types.BoolType,
		"x_forwarded_for_alb_id_enabled":          types.BoolType,
		"x_forwarded_for_client_src_port_enabled": types.BoolType,
		"x_tencent_client_serial_enabled":         types.BoolType,
		"x_tencent_client_verify_enabled":         types.BoolType,
		"x_tencent_client_idn_enabled":            types.BoolType,
		"x_tencent_client_sdn_enabled":            types.BoolType,
	}
}

// albListenerXForwardedForConfigAttributes declares the single
// x_forwarded_for_config nested attribute; create and update share the same
// XForwardedForConfig structure so the declaration is built once and reused.
func albListenerXForwardedForConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"x_forwarded_for_mode": schema.StringAttribute{
			Optional:    true,
			Description: "Specifies how to handle the X-Forwarded-For (XFF) HTTP header field. - **append**: append mode (default), appends the real client IP address to the end of the X-Forwarded-For header, preserving the original XFF chain information. - **remove**: remove mode, removes the X-Forwarded-For header field and does not pass it to backend servers. - **passthrough**: passthrough mode, keeps the X-Forwarded-For header unchanged and passes it directly to backend servers without any modification.",
		},
		"x_forwarded_for_proto_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to obtain the listener protocol of the load balancer instance through the X-Forwarded-Proto header field. - **true**: yes. - **false**: no.",
		},
		"x_forwarded_for_port_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to obtain the listening port of the load balancer instance through the X-Forwarded-Port header field. - **true**: yes. - **false**: no.",
		},
		"x_forwarded_for_host_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to enable obtaining the domain accessed by the client through the X-Forwarded-Host header field. - **true**: yes. - **false**: no.",
		},
		"x_forwarded_for_alb_id_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to obtain the load balancer instance ID through the ALB-ID header field. - **true**: yes. - **false**: no.",
		},
		"x_forwarded_for_client_src_port_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to obtain the port of the client accessing the load balancer instance through the X-Forwarded-Client-srcport header field. - **true**: yes. - **false**: no.",
		},
		"x_tencent_client_serial_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to access the serial number of the client certificate $ssl_client_serial through the X-Tencent-Client-Serial header. - **true**: yes. - **false**: no.",
		},
		"x_tencent_client_verify_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to access the verification result of the client certificate $ssl_client_verify through the X-Tencent-Client-Verify header. - **true**: yes. - **false**: no.",
		},
		"x_tencent_client_idn_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. - **true**: yes. - **false**: no.",
		},
		"x_tencent_client_sdn_enabled": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. - **true**: yes. - **false**: no.",
		},
	}
}

// Metadata reports the Terraform type name.
func (r *AlbListenerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_listener"
}

// Schema declares the ALB listener. Every attribute name is a mechanical
// snake_case conversion of a CreateListener / ModifyListenerAttributes
// request field key. Attributes the update API does not carry are marked
// RequiresReplace so Terraform recreates instead of silently dropping the
// change; the `tags` block is create-only.
func (r *AlbListenerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB (Application Load Balancer) listener.",
		Attributes: map[string]schema.Attribute{
			// The resource identity is the composite `load_balancer_id#listener_id`:
			// the read, modify and delete APIs all address the listener by this pair.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format `load_balancer_id#listener_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "Load balancer instance ID, in the format of `alb-` followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"listener_name": schema.StringAttribute{
				Optional:    true,
				Description: "Custom listener name. The length is 1 to 255 characters, which must be characters in Chinese and harmless strings; it can contain Chinese, letters, numbers, dashes (-), slashes (/), periods (.), and underscores (_).",
			},
			"listener_protocol": schema.StringAttribute{
				Required:    true,
				Description: "Listener protocol. Valid values: `HTTP`, `HTTPS`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"listener_port": schema.Int64Attribute{
				Required:    true,
				Description: "Port used by the front end of the load balancer instance. Valid values: 1 to 65535.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			// The update API carries DefaultActions, so the change is applied
			// in place. The element object carries no plan modifier of its own:
			// the outer RequiresReplace list modifier covers the whole value.
			"default_actions": schema.ListNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Forwarding action type. When creating a listener, the default forwarding action type only supports forwarding to a target group.",
						},
						"target_group_config": schema.SingleNestedAttribute{
							Required: true,
							Attributes: map[string]schema.Attribute{
								"target_groups": schema.ListNestedAttribute{
									Required:    true,
									Description: "Target group list.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"target_group_id": schema.StringAttribute{
												Required:    true,
												Description: "Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.",
											},
											"weight": schema.Int64Attribute{
												Optional:    true,
												Computed:    true,
												Description: "Weight, the value range is [0, 100], the default is 10.",
												PlanModifiers: []planmodifier.Int64{
													int64planmodifier.UseStateForUnknown(),
												},
											},
										},
									},
								},
								"target_group_sticky_session": schema.SingleNestedAttribute{
									Optional:    true,
									Description: "Session persistence between target groups.",
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Required:    true,
											Description: "Whether to enable session persistence, disabled by default.",
										},
										"timeout": schema.Int64Attribute{
											Optional:    true,
											Computed:    true,
											Description: "Timeout in seconds, the value range is 1 to 86400, the default is 1000.",
											PlanModifiers: []planmodifier.Int64{
												int64planmodifier.UseStateForUnknown(),
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"certificate_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Server certificate ID list.",
			},
			"ca_certificate_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "List of CA certificate IDs configured for the listener. Currently, only 1 CA certificate can be added to a listener. This parameter is required when the CaEnabled parameter is set to true.",
			},
			"ca_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable mutual authentication. Valid values: `true`: enable. `false` (default): disable.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"security_policy_id": schema.StringAttribute{
				Optional:    true,
				Description: "Security policy ID, in the format of `tls-` followed by 8 alphanumeric characters.",
			},
			"gzip_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable Gzip compression. Valid values: `true` (default): yes. `false`: no.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"http2_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable the HTTP/2 feature. The HTTP protocol defaults to false, and the HTTPS protocol defaults to true. Only the HTTPS protocol supports this parameter.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"idle_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Connection idle timeout time, in seconds. Valid values: 1 to 600. Default: 15. If there is no access request within the timeout period, the load balancer disconnects the current connection and creates a new connection when the next request arrives.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"request_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Connection request timeout, in seconds. Valid values: 1 to 600. Default: 60. If the backend server does not return a response within the timeout period, the load balancer stops waiting and returns an HTTP 504 error code to the client.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"x_forwarded_for_config": schema.SingleNestedAttribute{
				Optional:   true,
				Attributes: albListenerXForwardedForConfigAttributes(),
			},
			// Tags are create-only: the update API does not carry Tags, so the
			// change requires replacement.
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tag list. Up to 20 are supported.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Key of the tag.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Value of the tag.",
						},
					},
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *AlbListenerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbListenerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createListenerRequest := albv20251030.NewCreateListenerRequest()
	createListenerRequest.LoadBalancerId = plan.LoadBalancerId.ValueStringPointer()
	createListenerRequest.ListenerProtocol = plan.ListenerProtocol.ValueStringPointer()
	createListenerRequest.ListenerPort = fwHelper.Uint64PointerFromValue(plan.ListenerPort)
	createListenerRequest.ListenerName = plan.ListenerName.ValueStringPointer()
	createListenerRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
	createListenerRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
	createListenerRequest.CaEnabled = fwHelper.BoolPointerFromValue(plan.CaEnabled)
	createListenerRequest.SecurityPolicyId = plan.SecurityPolicyId.ValueStringPointer()
	createListenerRequest.GzipEnabled = fwHelper.BoolPointerFromValue(plan.GzipEnabled)
	createListenerRequest.Http2Enabled = fwHelper.BoolPointerFromValue(plan.Http2Enabled)
	createListenerRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
	createListenerRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
	createListenerRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConf, &resp.Diagnostics)
	createListenerRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
	createListenerRequest.Tags = expandAlbListenerTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	listenerId, err := service.CreateListener(ctx, createListenerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			fmt.Sprintf("CreateListener failed: %v", err),
		)

		return
	}

	// A nil id is an API failure, not an empty result. Never write an empty
	// id into state.
	if listenerId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB listener",
			"CreateListener returned an empty listener id.",
		)

		return
	}

	// The resource identity is the composite `load_balancer_id#listener_id`:
	// the read, modify and delete APIs all address the listener by this pair,
	// and the listener id alone is only unique within a load balancer.
	plan.Id = types.StringValue(fwHelper.IdFormat(plan.LoadBalancerId.ValueString(), listenerId))

	// Computed attributes are unknown at this point; a state cannot hold
	// unknown values, so they are normalized to null before the defensive
	// persist below. The read-back afterwards fills them with cloud values.
	normalizeAlbListenerComputedUnknowns(&plan)

	// Persist the identity before reading back so that a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := service.DescribeListenerDetail(ctx, plan.LoadBalancerId.ValueString(), listenerId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener after create", err.Error())
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB listener not readable after create",
			fmt.Sprintf("listener %s was created but cannot be read back", plan.Id.ValueString()),
		)
		return
	}
	resp.Diagnostics.Append(refreshAlbListenerModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbListenerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbListenerResourceModel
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
	listenerId := parts[1]

	service := NewAlbService(r.Client())
	item, err := service.DescribeListenerDetail(ctx, loadBalancerId, listenerId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB listener %s not found, removing from state.", state.Id.ValueString()),
		)
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbListenerModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The update API does not carry
// `tags`; that attribute is marked RequiresReplace in the schema.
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

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}
	loadBalancerId := parts[0]
	listenerId := parts[1]

	// Call the write API ONLY when an attribute it covers changed. A plan
	// that differs from the state in the `tags` attribute alone also reaches
	// Update (RequiresReplace makes Terraform recreate instead, but a plan
	// built directly against the provider still can), and sending the write
	// API then would clear fields the modification does not cover.
	attributesChanged := !plan.ListenerName.Equal(state.ListenerName) ||
		!plan.DefaultActions.Equal(state.DefaultActions) ||
		!plan.CertificateIds.Equal(state.CertificateIds) ||
		!plan.CaCertificateIds.Equal(state.CaCertificateIds) ||
		!plan.CaEnabled.Equal(state.CaEnabled) ||
		!plan.SecurityPolicyId.Equal(state.SecurityPolicyId) ||
		!plan.GzipEnabled.Equal(state.GzipEnabled) ||
		!plan.Http2Enabled.Equal(state.Http2Enabled) ||
		!plan.IdleTimeout.Equal(state.IdleTimeout) ||
		!plan.RequestTimeout.Equal(state.RequestTimeout) ||
		!plan.XForwardedForConf.Equal(state.XForwardedForConf)
	if attributesChanged {
		modifyListenerAttributesRequest := albv20251030.NewModifyListenerAttributesRequest()
		modifyListenerAttributesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		modifyListenerAttributesRequest.ListenerId = fwHelper.String(listenerId)
		modifyListenerAttributesRequest.ListenerName = plan.ListenerName.ValueStringPointer()
		if !plan.DefaultActions.IsNull() && !plan.DefaultActions.IsUnknown() {
			modifyListenerAttributesRequest.DefaultActions = expandAlbListenerDefaultActions(ctx, plan.DefaultActions, &resp.Diagnostics)
		}
		modifyListenerAttributesRequest.CertificateIds = fwHelper.PointersFromList[string](ctx, plan.CertificateIds, &resp.Diagnostics)
		modifyListenerAttributesRequest.CaCertificateIds = fwHelper.PointersFromList[string](ctx, plan.CaCertificateIds, &resp.Diagnostics)
		modifyListenerAttributesRequest.CaEnabled = fwHelper.BoolPointerFromValue(plan.CaEnabled)
		modifyListenerAttributesRequest.SecurityPolicyId = plan.SecurityPolicyId.ValueStringPointer()
		modifyListenerAttributesRequest.GzipEnabled = fwHelper.BoolPointerFromValue(plan.GzipEnabled)
		modifyListenerAttributesRequest.Http2Enabled = fwHelper.BoolPointerFromValue(plan.Http2Enabled)
		modifyListenerAttributesRequest.IdleTimeout = fwHelper.Uint64PointerFromValue(plan.IdleTimeout)
		modifyListenerAttributesRequest.RequestTimeout = fwHelper.Uint64PointerFromValue(plan.RequestTimeout)
		modifyListenerAttributesRequest.XForwardedForConfig = expandAlbListenerXForwardedForConfig(ctx, plan.XForwardedForConf, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		service := NewAlbService(r.Client())
		if err := service.ModifyListenerAttributes(ctx, modifyListenerAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB listener",
				fmt.Sprintf("ModifyListenerAttributes failed: %v", err),
			)

			return
		}
	}

	service := NewAlbService(r.Client())
	item, err := service.DescribeListenerDetail(ctx, loadBalancerId, listenerId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB listener after update", err.Error())
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB listener not readable after update",
			fmt.Sprintf("listener %s was updated but cannot be read back", state.Id.ValueString()),
		)
		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(refreshAlbListenerModel(ctx, &plan, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbListenerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbListenerResourceModel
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
	listenerId := parts[1]

	deleteListenerRequest := albv20251030.NewDeleteListenerRequest()
	deleteListenerRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	deleteListenerRequest.ListenerIds = []*string{fwHelper.String(listenerId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteListener(ctx, deleteListenerRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB listener",
			fmt.Sprintf("DeleteListener failed: %v", err),
		)

		return
	}
}

// refreshAlbListenerModel copies cloud-owned fields into the model.
//
// Two conversion families, chosen per attribute kind:
//   - USER-CONFIGURABLE attributes (Required, or Optional): a cloud-omitted
//     field keeps the previous value (fwHelper.*OrPrev), otherwise Terraform
//     fails the post-apply consistency check with "was <value>, but now null";
//   - COMPUTED-only attributes: they are never configured, so the truthful
//     refreshed value — including null — is recorded as-is.
func refreshAlbListenerModel(ctx context.Context, m *AlbListenerResourceModel, item *albv20251030.DescribeListenerDetailResponseParams) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	// The composite id is preserved as-is; load_balancer_id comes from the
	// read response and keeps the previous value when the cloud omits it.
	m.LoadBalancerId = fwHelper.StringValueOrPrev(item.LoadBalancerId, m.LoadBalancerId)

	// User-configurable attributes: cloud-omitted keeps prev.
	m.ListenerName = fwHelper.StringValueOrPrev(item.ListenerName, m.ListenerName)
	m.ListenerProtocol = fwHelper.StringValueOrPrev(item.ListenerProtocol, m.ListenerProtocol)
	m.ListenerPort = fwHelper.Int64ValueFromUintOrPrev(item.ListenerPort, m.ListenerPort)
	m.CertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.CertificateIds, m.CertificateIds, &diags)
	m.CaCertificateIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.CaCertificateIds, m.CaCertificateIds, &diags)
	m.CaEnabled = fwHelper.BoolValueOrPrev(item.CaEnabled, m.CaEnabled)
	m.SecurityPolicyId = fwHelper.StringValueOrPrev(item.SecurityPolicyId, m.SecurityPolicyId)
	m.GzipEnabled = fwHelper.BoolValueOrPrev(item.GzipEnabled, m.GzipEnabled)
	m.Http2Enabled = fwHelper.BoolValueOrPrev(item.Http2Enabled, m.Http2Enabled)
	m.IdleTimeout = fwHelper.Int64ValueFromUintOrPrev(item.IdleTimeout, m.IdleTimeout)
	m.RequestTimeout = fwHelper.Int64ValueFromUintOrPrev(item.RequestTimeout, m.RequestTimeout)

	// x_forwarded_for_config: the nested object carries no UseStateForUnknown
	// modifiers and is user-configurable, so keep prev when the cloud omits
	// the whole object; otherwise refresh it from the cloud value.
	m.XForwardedForConf = flattenAlbListenerXForwardedForConfig(ctx, item.XForwardedForConfig, m.XForwardedForConf, &diags)

	// default_actions: user-configurable; keep prev when the cloud omits the
	// whole list.
	if item.DefaultActions == nil {
		// keep prev
	} else {
		m.DefaultActions = flattenAlbListenerDefaultActions(ctx, item.DefaultActions, &diags)
	}

	// tags: user-configurable; keep prev when the cloud omits the list.
	if item.Tags == nil {
		// keep prev
	} else {
		m.Tags = flattenAlbListenerTags(ctx, item.Tags, &diags)
	}

	return diags
}

// normalizeAlbListenerComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back
// fills them with the cloud-side values.
func normalizeAlbListenerComputedUnknowns(m *AlbListenerResourceModel) {
	// weight and sticky session timeout are Optional+Computed inside
	// default_actions and unknown at create time until the read-back fills
	// them; default_actions is normalized as a whole below.
	if m.DefaultActions.IsUnknown() {
		m.DefaultActions = types.ListNull(types.ObjectType{AttrTypes: AlbListenerDefaultActionAttrTypes()})
	}
}

// expandAlbListenerDefaultActions converts the default_actions list into the
// SDK structure.
func expandAlbListenerDefaultActions(ctx context.Context, list types.List, diags *diag.Diagnostics) []*albv20251030.DefaultAction {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}

	elements := make([]*albv20251030.DefaultAction, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			diags.AddError(
				"Error converting default_actions",
				fmt.Sprintf("default_actions element is not an object: %s", element.Type(ctx)),
			)

			return nil
		}

		var model albListenerDefaultActionModel
		diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		action := &albv20251030.DefaultAction{
			Type: model.Type.ValueStringPointer(),
		}

		if !model.TargetGroupConfig.IsNull() && !model.TargetGroupConfig.IsUnknown() {
			var configModel albListenerTargetGroupConfigModel
			diags.Append(model.TargetGroupConfig.As(ctx, &configModel, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return nil
			}

			config := &albv20251030.TargetGroupConfig{
				TargetGroups: make([]*albv20251030.TargetGroupTuple, 0, len(configModel.TargetGroups.Elements())),
			}
			for _, groupElement := range configModel.TargetGroups.Elements() {
				groupObject, ok := groupElement.(types.Object)
				if !ok {
					diags.AddError(
						"Error converting target_groups",
						fmt.Sprintf("target_groups element is not an object: %s", groupElement.Type(ctx)),
					)

					return nil
				}

				var groupModel albListenerTargetGroupModel
				diags.Append(groupObject.As(ctx, &groupModel, basetypes.ObjectAsOptions{})...)
				if diags.HasError() {
					return nil
				}

				config.TargetGroups = append(config.TargetGroups, &albv20251030.TargetGroupTuple{
					TargetGroupId: groupModel.TargetGroupId.ValueStringPointer(),
					Weight:        groupModel.Weight.ValueInt64Pointer(),
				})
			}

			if !configModel.TargetGroupStickySession.IsNull() && !configModel.TargetGroupStickySession.IsUnknown() {
				var stickyModel albListenerTargetGroupStickySessionModel
				diags.Append(configModel.TargetGroupStickySession.As(ctx, &stickyModel, basetypes.ObjectAsOptions{})...)
				if diags.HasError() {
					return nil
				}

				config.TargetGroupStickySession = &albv20251030.TargetGroupStickySession{
					Enabled: fwHelper.BoolPointerFromValue(stickyModel.Enabled),
					Timeout: fwHelper.Int64PointerFromValue(stickyModel.Timeout),
				}
			}

			action.TargetGroupConfig = config
		}

		elements = append(elements, action)
	}

	return elements
}

// flattenAlbListenerDefaultActions converts the SDK structure into the
// default_actions list.
func flattenAlbListenerDefaultActions(ctx context.Context, actions []*albv20251030.DefaultAction, diags *diag.Diagnostics) types.List {
	actionValues := make([]attr.Value, 0, len(actions))
	for _, action := range actions {
		if action == nil {
			continue
		}

		configValue := types.ObjectNull(AlbListenerTargetGroupConfigAttrTypes())
		if action.TargetGroupConfig != nil {
			groupValues := make([]attr.Value, 0, len(action.TargetGroupConfig.TargetGroups))
			for _, group := range action.TargetGroupConfig.TargetGroups {
				if group == nil {
					continue
				}

				groupValue, groupDiags := types.ObjectValue(AlbListenerTargetGroupAttrTypes(), map[string]attr.Value{
					"target_group_id": fwHelper.StringPointerValueOrNull(group.TargetGroupId),
					"weight":          fwHelper.Int64ValueOrNull(group.Weight),
				})
				diags.Append(groupDiags...)
				groupValues = append(groupValues, groupValue)
			}

			groupsList, groupsDiags := types.ListValue(types.ObjectType{AttrTypes: AlbListenerTargetGroupAttrTypes()}, groupValues)
			diags.Append(groupsDiags...)

			stickyValue := types.ObjectNull(AlbListenerTargetGroupStickySessionAttrTypes())
			if action.TargetGroupConfig.TargetGroupStickySession != nil {
				value, stickyDiags := types.ObjectValue(AlbListenerTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
					"enabled": fwHelper.BoolValueOrNull(action.TargetGroupConfig.TargetGroupStickySession.Enabled),
					"timeout": fwHelper.Int64ValueOrNull(action.TargetGroupConfig.TargetGroupStickySession.Timeout),
				})
				diags.Append(stickyDiags...)
				stickyValue = value
			}

			value, configDiags := types.ObjectValue(AlbListenerTargetGroupConfigAttrTypes(), map[string]attr.Value{
				"target_groups":               groupsList,
				"target_group_sticky_session": stickyValue,
			})
			diags.Append(configDiags...)
			configValue = value
		}

		actionValue, actionDiags := types.ObjectValue(AlbListenerDefaultActionAttrTypes(), map[string]attr.Value{
			"type":                fwHelper.StringPointerValueOrNull(action.Type),
			"target_group_config": configValue,
		})
		diags.Append(actionDiags...)
		actionValues = append(actionValues, actionValue)
	}

	list, listDiags := types.ListValue(types.ObjectType{AttrTypes: AlbListenerDefaultActionAttrTypes()}, actionValues)
	diags.Append(listDiags...)

	return list
}

// albListenerDefaultActionModel is the Go mirror of one default_actions
// entry for object decomposition.
type albListenerDefaultActionModel struct {
	Type              types.String `tfsdk:"type"`
	TargetGroupConfig types.Object `tfsdk:"target_group_config"`
}

// albListenerTargetGroupConfigModel is the Go mirror of the
// target_group_config object for object decomposition.
type albListenerTargetGroupConfigModel struct {
	TargetGroups             types.List   `tfsdk:"target_groups"`
	TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
}

// albListenerTargetGroupModel is the Go mirror of one target_groups entry
// for object decomposition.
type albListenerTargetGroupModel struct {
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Weight        types.Int64  `tfsdk:"weight"`
}

// albListenerTargetGroupStickySessionModel is the Go mirror of the
// target_group_sticky_session object for object decomposition.
type albListenerTargetGroupStickySessionModel struct {
	Enabled types.Bool  `tfsdk:"enabled"`
	Timeout types.Int64 `tfsdk:"timeout"`
}

// flattenAlbListenerTags converts the SDK TagInfo list into the tags set.
func flattenAlbListenerTags(ctx context.Context, tags []*albv20251030.TagInfo, diags *diag.Diagnostics) types.Set {
	tagValues := make([]attr.Value, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		tagValue, tagDiags := types.ObjectValue(albListenerTagAttrTypes(), map[string]attr.Value{
			"tag_key":   fwHelper.StringPointerValueOrNull(tag.TagKey),
			"tag_value": fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
		diags.Append(tagDiags...)
		tagValues = append(tagValues, tagValue)
	}

	set, setDiags := types.SetValue(types.ObjectType{AttrTypes: albListenerTagAttrTypes()}, tagValues)
	diags.Append(setDiags...)

	return set
}

// albListenerTagAttrTypes returns the attribute types of one tags entry.
func albListenerTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// expandAlbListenerTags converts the tags set into the SDK TagInfo list.
func expandAlbListenerTags(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	tags := make([]*albv20251030.TagInfo, 0, len(set.Elements()))
	for _, element := range set.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			diags.AddError(
				"Error converting tags",
				fmt.Sprintf("tags element is not an object: %s", element.Type(ctx)),
			)

			return nil
		}

		var model albListenerTagModel
		diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		tags = append(tags, &albv20251030.TagInfo{
			TagKey:   model.TagKey.ValueStringPointer(),
			TagValue: model.TagValue.ValueStringPointer(),
		})
	}

	return tags
}

// albListenerTagModel is the Go mirror of one tags entry for object
// decomposition.
type albListenerTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// expandAlbListenerXForwardedForConfig converts the x_forwarded_for_config
// object into the SDK structure.
func expandAlbListenerXForwardedForConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *albv20251030.XForwardedForConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model albListenerXForwardedForConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.XForwardedForConfig{
		XForwardedForMode:                 model.XForwardedForMode.ValueStringPointer(),
		XForwardedForProtoEnabled:         fwHelper.BoolPointerFromValue(model.XForwardedForProtoEnabled),
		XForwardedForPortEnabled:          fwHelper.BoolPointerFromValue(model.XForwardedForPortEnabled),
		XForwardedForHostEnabled:          fwHelper.BoolPointerFromValue(model.XForwardedForHostEnabled),
		XForwardedForAlbIdEnabled:         fwHelper.BoolPointerFromValue(model.XForwardedForAlbIdEnabled),
		XForwardedForClientSrcPortEnabled: fwHelper.BoolPointerFromValue(model.XForwardedForClientSrcPortEnabled),
		XTencentClientSerialEnabled:       fwHelper.BoolPointerFromValue(model.XTencentClientSerialEnabled),
		XTencentClientVerifyEnabled:       fwHelper.BoolPointerFromValue(model.XTencentClientVerifyEnabled),
		XTencentClientIDNEnabled:          fwHelper.BoolPointerFromValue(model.XTencentClientIDNEnabled),
		XTencentClientSDNEnabled:          fwHelper.BoolPointerFromValue(model.XTencentClientSDNEnabled),
	}
}

// albListenerXForwardedForConfigModel is the Go mirror of the
// x_forwarded_for_config object for object decomposition.
type albListenerXForwardedForConfigModel struct {
	XForwardedForMode                 types.String `tfsdk:"x_forwarded_for_mode"`
	XForwardedForProtoEnabled         types.Bool   `tfsdk:"x_forwarded_for_proto_enabled"`
	XForwardedForPortEnabled          types.Bool   `tfsdk:"x_forwarded_for_port_enabled"`
	XForwardedForHostEnabled          types.Bool   `tfsdk:"x_forwarded_for_host_enabled"`
	XForwardedForAlbIdEnabled         types.Bool   `tfsdk:"x_forwarded_for_alb_id_enabled"`
	XForwardedForClientSrcPortEnabled types.Bool   `tfsdk:"x_forwarded_for_client_src_port_enabled"`
	XTencentClientSerialEnabled       types.Bool   `tfsdk:"x_tencent_client_serial_enabled"`
	XTencentClientVerifyEnabled       types.Bool   `tfsdk:"x_tencent_client_verify_enabled"`
	XTencentClientIDNEnabled          types.Bool   `tfsdk:"x_tencent_client_idn_enabled"`
	XTencentClientSDNEnabled          types.Bool   `tfsdk:"x_tencent_client_sdn_enabled"`
}

// flattenAlbListenerXForwardedForConfig refreshes the x_forwarded_for_config
// object from the cloud value; when the cloud omits the whole object the
// previous value is kept (the attribute is user-configurable).
func flattenAlbListenerXForwardedForConfig(ctx context.Context, config *albv20251030.XForwardedForConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if config == nil {
		return prev
	}

	value, valueDiags := types.ObjectValue(AlbListenerXForwardedForConfigAttrTypes(), map[string]attr.Value{
		"x_forwarded_for_mode":                    fwHelper.StringPointerValueOrNull(config.XForwardedForMode),
		"x_forwarded_for_proto_enabled":           fwHelper.BoolValueOrNull(config.XForwardedForProtoEnabled),
		"x_forwarded_for_port_enabled":            fwHelper.BoolValueOrNull(config.XForwardedForPortEnabled),
		"x_forwarded_for_host_enabled":            fwHelper.BoolValueOrNull(config.XForwardedForHostEnabled),
		"x_forwarded_for_alb_id_enabled":          fwHelper.BoolValueOrNull(config.XForwardedForAlbIdEnabled),
		"x_forwarded_for_client_src_port_enabled": fwHelper.BoolValueOrNull(config.XForwardedForClientSrcPortEnabled),
		"x_tencent_client_serial_enabled":         fwHelper.BoolValueOrNull(config.XTencentClientSerialEnabled),
		"x_tencent_client_verify_enabled":         fwHelper.BoolValueOrNull(config.XTencentClientVerifyEnabled),
		"x_tencent_client_idn_enabled":            fwHelper.BoolValueOrNull(config.XTencentClientIDNEnabled),
		"x_tencent_client_sdn_enabled":            fwHelper.BoolValueOrNull(config.XTencentClientSDNEnabled),
	})
	diags.Append(valueDiags...)

	return value
}
