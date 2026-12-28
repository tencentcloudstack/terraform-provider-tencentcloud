package alb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbRuleResource{}
	_ resource.ResourceWithImportState = &AlbRuleResource{}
	_ resource.ResourceWithModifyPlan  = &AlbRuleResource{}
)

// defaultAlbRuleAsyncTimeout is the built-in maximum duration to wait for an
// asynchronous forwarding rule task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "15m" }`.
const defaultAlbRuleAsyncTimeout = 15 * time.Minute

// albRuleImportedPrivateKey marks a resource whose state was seeded by
// `terraform import`. The cloud tags read during the post-import refresh are
// not managed by the configuration yet, so ModifyPlan must not treat the
// omitted `tags` block as a removed configuration and force replacement.
const albRuleImportedPrivateKey = "imported_without_config"

// NewAlbRuleResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbRuleResource() resource.Resource {
	return &AlbRuleResource{}
}

// AlbRuleResource implements resource.Resource for tencentcloud_alb_rule.
//
// Every forwarding rule write API (create / modify / delete) is asynchronous
// and returns no dedicated task id: the RequestId of the write call is the
// handle the async job poll (DescribeAsyncJobs) consumes. Every rule API
// addresses a rule by the load balancer, the listener and the rule id, so
// the state id is the composite `load_balancer_id#listener_id#rule_id`
// (parent first) and supports `terraform import`.
type AlbRuleResource struct {
	fw.ResourceWithConfigure
}

// AlbRuleTagModel maps one element of the tags set.
type AlbRuleTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbRuleFixedResponseConfigModel maps the fixed_response_config object of an
// action.
type AlbRuleFixedResponseConfigModel struct {
	HttpCode    types.Int64  `tfsdk:"http_code"`
	Content     types.String `tfsdk:"content"`
	ContentType types.String `tfsdk:"content_type"`
}

// AlbRuleInsertHeaderConfigModel maps the insert_header_config object of an
// action.
type AlbRuleInsertHeaderConfigModel struct {
	Key       types.String `tfsdk:"key"`
	Value     types.String `tfsdk:"value"`
	ValueType types.String `tfsdk:"value_type"`
}

// AlbRuleRedirectConfigModel maps the redirect_config object of an action.
type AlbRuleRedirectConfigModel struct {
	HttpCode types.Int64  `tfsdk:"http_code"`
	Host     types.String `tfsdk:"host"`
	Path     types.String `tfsdk:"path"`
	Port     types.String `tfsdk:"port"`
	Protocol types.String `tfsdk:"protocol"`
	Query    types.String `tfsdk:"query"`
}

// AlbRuleRemoveHeaderConfigModel maps the remove_header_config object of an
// action.
type AlbRuleRemoveHeaderConfigModel struct {
	Key types.String `tfsdk:"key"`
}

// AlbRuleRewriteConfigModel maps the rewrite_config object of an action.
type AlbRuleRewriteConfigModel struct {
	Host  types.String `tfsdk:"host"`
	Path  types.String `tfsdk:"path"`
	Query types.String `tfsdk:"query"`
}

// AlbRuleTargetGroupTupleModel maps one element of the target_groups set of
// the target_group_config object.
type AlbRuleTargetGroupTupleModel struct {
	TargetGroupId types.String `tfsdk:"target_group_id"`
	Weight        types.Int64  `tfsdk:"weight"`
}

// AlbRuleTargetGroupStickySessionModel maps the
// target_group_sticky_session object of the target_group_config object.
type AlbRuleTargetGroupStickySessionModel struct {
	Enabled types.Bool  `tfsdk:"enabled"`
	Timeout types.Int64 `tfsdk:"timeout"`
}

// AlbRuleTargetGroupConfigModel maps the target_group_config object of an
// action.
type AlbRuleTargetGroupConfigModel struct {
	TargetGroups             types.Set    `tfsdk:"target_groups"`
	TargetGroupStickySession types.Object `tfsdk:"target_group_sticky_session"`
}

// AlbRuleActionModel maps one element of the actions set.
type AlbRuleActionModel struct {
	Order               types.Int64  `tfsdk:"order"`
	Type                types.String `tfsdk:"type"`
	FixedResponseConfig types.Object `tfsdk:"fixed_response_config"`
	InsertHeaderConfig  types.Object `tfsdk:"insert_header_config"`
	RedirectConfig      types.Object `tfsdk:"redirect_config"`
	RemoveHeaderConfig  types.Object `tfsdk:"remove_header_config"`
	RewriteConfig       types.Object `tfsdk:"rewrite_config"`
	TargetGroupConfig   types.Object `tfsdk:"target_group_config"`
}

// AlbRuleCookieModel maps one element of the cookie_config set of a condition.
type AlbRuleCookieModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// AlbRuleHeaderConfigModel maps the header_config object of a condition.
type AlbRuleHeaderConfigModel struct {
	Key    types.String `tfsdk:"key"`
	Values types.Set    `tfsdk:"values"`
}

// AlbRuleQueryStringModel maps one element of the query_string_config set of a
// condition.
type AlbRuleQueryStringModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// AlbRuleConditionModel maps one element of the conditions set.
type AlbRuleConditionModel struct {
	Type              types.String `tfsdk:"type"`
	CookieConfig      types.Set    `tfsdk:"cookie_config"`
	HeaderConfig      types.Object `tfsdk:"header_config"`
	HostConfig        types.Set    `tfsdk:"host_config"`
	MethodConfig      types.Set    `tfsdk:"method_config"`
	PathConfig        types.Set    `tfsdk:"path_config"`
	QueryStringConfig types.Set    `tfsdk:"query_string_config"`
	SourceIpConfig    types.Set    `tfsdk:"source_ip_config"`
}

// AlbRuleResourceModel maps the schema attributes; each attribute appears
// exactly once.
type AlbRuleResourceModel struct {
	Id             types.String           `tfsdk:"id"`
	Timeouts       resourcetimeouts.Value `tfsdk:"timeouts"`
	LoadBalancerId types.String           `tfsdk:"load_balancer_id"`
	ListenerId     types.String           `tfsdk:"listener_id"`
	Actions        types.Set              `tfsdk:"actions"`
	Conditions     types.Set              `tfsdk:"conditions"`
	Priority       types.Int64            `tfsdk:"priority"`
	Direction      types.String           `tfsdk:"direction"`
	RuleName       types.String           `tfsdk:"rule_name"`
	Tags           types.Set              `tfsdk:"tags"`
}

func (r *AlbRuleResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_rule"
}

func (r *AlbRuleResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an ALB forwarding rule.",
		Attributes: map[string]schema.Attribute{
			// desc-override: composite id of the rule, its parent listener and
			// its parent load balancer, required because every rule API
			// addresses a rule by all three ids.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `load_balancer_id#listener_id#rule_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The load balancer and the listener are the addressing context of
			// every rule API: they appear in the modify request only as
			// locator fields, so a change of either replaces the rule.
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "ALB instance ID. The format is alb- followed by 8 alphanumeric characters.",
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
			// actions / conditions / priority / rule_name are covered by
			// ModifyRulesAttributes, so none of them carries a replace
			// modifier (conventions section 2 rule 9).
			"actions": schema.SetNestedAttribute{
				Required:    true,
				Description: "Action list of the forwarding rule.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"order": schema.Int64Attribute{
							Required:    true,
							Description: "Forward action execution sequence. Must be unique and in ascending order. Value range: 1-50000.",
						},
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Forwarding action type. Valid values: TargetGroup: Forward to a target group. Redirect: Redirection. FixedResponse: returns fixed content. Rewrite: Rewrite. InsertHeader: Write to HTTP Header. RemoveHeader: Delete HTTP Header. The forward action must include one of TargetGroup, Redirect, or FixedResponse, and the execution order must be placed last.",
						},
						"fixed_response_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Fixed response content configuration.",
							Attributes: map[string]schema.Attribute{
								"http_code": schema.Int64Attribute{
									Required:    true,
									Description: "HTTP response code returned. 2xx, 4xx, and 5xx are supported.",
								},
								// Optional+Computed: the API fills defaults when omitted;
								// Read records the cloud value and ModifyPlan keeps prior
								// state while config omits the leaf.
								"content": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Fixed content returned. Supports only ASCII characters, up to 1 KB.",
								},
								"content_type": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Format of the returned fixed content. Value: text/plain, text/css, text/html, application/javascript, or application/json.",
								},
							},
						},
						"insert_header_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Insert HTTP Header configuration.",
							Attributes: map[string]schema.Attribute{
								"key": schema.StringAttribute{
									Required:    true,
									Description: "Key of the inserted HTTP Header. Length: 1-40 characters. Supported character sets: a-z, a-z, 0-9, -, and _. Chinese characters are not allowed. No support for Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, and x-forwarded-port.",
								},
								"value": schema.StringAttribute{
									Required:    true,
									Description: "Type of the HTTP Header value. When ValueType is SystemDefined, the value range is as follows: ClientPort: client port, ClientIp: client IP address, Protocol: protocol of client requests, CLBPort: listening port of the load balancing instance. When ValueType is UserDefined, it is a printable character of 1 to 128 characters in length. It does not support \". It cannot be space at the beginning and ending, and cannot be \\ at the end. When ValueType is ReferenceHeader, refer to a header in the request header. It must be 1-128 printable characters. It does not support \". It cannot begin or end with a space, and cannot end with \\.",
								},
								"value_type": schema.StringAttribute{
									Required:    true,
									Description: "Type of the HTTP Header value. Value: SystemDefined: system defined header. UserDefined: user-defined header. ReferenceHeader: refers to one header in the request header.",
								},
							},
						},
						"redirect_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Redirection configuration. Except for HttpCode, other configuration cannot all use default values.",
							Attributes: map[string]schema.Attribute{
								"http_code": schema.Int64Attribute{
									Required:    true,
									Description: "HTTP code for redirection. Supports 301, 302, 303, 307, and 308.",
								},
								// Optional+Computed: the API fills the documented
								// ${host}/${path}/${port}/${protocol}/${query}
								// placeholders when the leaves are omitted; Read
								// normalizes those placeholders back to null for an
								// omitted prior leaf and ModifyPlan keeps prior state.
								"host": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Redirected host address. Default value: ${host}. Length: 3-128 characters. Supported character sets: a-z 0-9 _. -.",
								},
								"path": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Redirect path. Default value: ${path}. Length: 1-128 characters. Supported character sets: a-z A-Z 0-9? = _. - /:",
								},
								"port": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "The port for redirection. Default value: ${port}. Value range: 1-65535.",
								},
								"protocol": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Protocol for redirection. Valid values: HTTP and HTTPS. Default value: ${protocol}.",
								},
								"query": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Query string for redirect. Default value: ${query}. Length: 1-128 characters. Supports printable characters. Does not support #[]{}<>& and spaces.",
								},
							},
						},
						"remove_header_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Delete HTTP Header configuration.",
							Attributes: map[string]schema.Attribute{
								"key": schema.StringAttribute{
									Required:    true,
									Description: "Key of the HTTP Header to delete. Length: 1-40 characters. Supported character sets: a-z, a-z, 0-9, -, and _. No support for Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, x-forwarded-port, and server.",
								},
							},
						},
						"rewrite_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Rewrite the configuration. Host, Path and Query cannot all use default values (${host}, ${path}, ${query}); at least one field must be non-default.",
							Attributes: map[string]schema.Attribute{
								// Optional+Computed: the API fills the documented
								// ${host}/${path}/${query} placeholders when the
								// leaves are omitted; Read normalizes those
								// placeholders back to null for an omitted prior
								// leaf and ModifyPlan keeps prior state.
								"host": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Rewritten host address. Default value: ${host}. Length: 3-128 characters. Supported character sets: a-z 0-9 _. -.",
								},
								"path": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Rewrite path. Default value: ${path}. Length: 1-128 characters. Supported character sets: a-z A-Z 0-9? = _. - /:",
								},
								"query": schema.StringAttribute{
									Optional:    true,
									Computed:    true,
									Description: "Rewritten query string. Default value: ${query}. Length: 1-128 characters. Supports printable characters. Does not support #[]{}|<>& or spaces.",
								},
							},
						},
						"target_group_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Forwarding target group configuration.",
							Attributes: map[string]schema.Attribute{
								"target_groups": schema.SetNestedAttribute{
									Required:    true,
									Description: "Target group list.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"target_group_id": schema.StringAttribute{
												Required:    true,
												Description: "Target group ID in the format of lbtg- followed by 8 alphanumeric characters.",
											},
											// The cloud fills the documented default 10 when the
											// configuration omits weight, so the attribute is
											// Optional+Computed: Read records the cloud value and
											// ModifyPlan keeps it stable while the config omits it.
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
					},
				},
			},
			"conditions": schema.SetNestedAttribute{
				Required:    true,
				Description: "List of forward rule conditions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Forwarding condition type. Valid values: Host: host. Path: Path. Header: HTTP header field. QueryString: HTTP query string. Method: Request method. Cookie:Cookie. SourceIp: Source IP.",
						},
						"cookie_config": schema.SetNestedAttribute{
							Optional:    true,
							Description: "Cookie configuration.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Required:    true,
										Description: "Key of the Cookie, 1-64 characters, supporting letters, digits, and underscores.",
									},
									"value": schema.StringAttribute{
										Required:    true,
										Description: "Cookie value, 1-128 characters in length, supporting printable characters.",
									},
								},
							},
						},
						"header_config": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "HTTP Header configuration.",
							Attributes: map[string]schema.Attribute{
								"key": schema.StringAttribute{
									Required:    true,
									Description: "Key of the HTTP Header. Length: 1-40 characters. Supported character sets: a-z a-z 0-9 - _ Chinese characters are not allowed. No support for Host and Cookie.",
								},
								"values": schema.SetAttribute{
									Required:    true,
									ElementType: types.StringType,
									Description: "Value of the HTTP Header. Length: 1-128 characters. Printable characters supported. Unsupported. It cannot begin or end with a space, and cannot end with a backslash.",
								},
							},
						},
						"host_config": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Host name. The host configuration can only appear once in a rule, with a length of 3 to 128 characters. It supports exact match, regular expression matching, and wildcard matching. It cannot start or end with a half-width period (.) or underscore (_). Exact match. Supported character sets: a-z 0-9. - _. Regular expression matching. A value that begins with a tilde (~) indicates regular expression matching. Supported character sets: a-z 0-9. -? = ~ _ - + \\ ^ *! $ & | ( ) [ ]. Wildcard matching. An asterisk (*) matches multiple characters, and a half-width question mark (?) matches any single character. Supported character sets: a-z 0-9. - _ *?.",
						},
						"method_config": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Request method. Parameter values: HEAD, GET, POST, OPTIONS, PUT, PATCH, DELETE.",
						},
						"path_config": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Forwarding path. Length: 1-128 characters. Supports exact matching, regular expression matching, and wildcard matching. Exact match. Supported character sets: a-z A-Z 0-9. - _ / =:. For regular expression matching, it must start with `~`. A `~` at the beginning means case-sensitive, and `~*` at the beginning means case-insensitive. Supported character sets: a-z A-Z 0-9. - _ / =? ~ ^ * $: ( ) [ ] + |. Wildcard matching. * means multiple character wildcard, and? means any single character wildcard. Supported character sets: a-z A-Z 0-9. - _ / =:",
						},
						"query_string_config": schema.SetNestedAttribute{
							Optional:    true,
							Description: "Query string configuration.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Required:    true,
										Description: "Key of the query string. Length: 1-16 characters. Supports printable characters. Does not support spaces or #[]{}\\|<>&. Supports * as a multi-character wildcard and? as a single-character wildcard.",
									},
									"value": schema.StringAttribute{
										Required:    true,
										Description: "Value of the query string. Length: 1-128 characters. Supports printable characters. Does not support spaces or #[]{}\\|<>&. Supports * as a multi-character wildcard and? as a single-character wildcard.",
									},
								},
							},
						},
						"source_ip_config": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Source IP matching configuration. CIDR format, IP address x.x.x.x/32, IP range x.x.x.x/24.",
						},
					},
				},
			},
			"priority": schema.Int64Attribute{
				Required:    true,
				Description: "Priority. A smaller value indicates higher priority. Must be unique. Value range: 1-10000.",
			},
			// Direction and tags are create-only (ModifyRulesAttributes
			// carries neither), so both carry the Optional+Computed replace
			// modifier shape (RequiresReplaceIfConfigured WITH
			// UseStateForUnknown, conventions section 2 rules 6 and 9).
			// Removing a configured `tags` block is handled in ModifyPlan:
			// RequiresReplaceIfConfigured ignores a null config, so ModifyPlan
			// clears the planned set and marks `tags` for replacement.
			// `direction` is create-only: values are passed through as-is and
			// validated by the CreateRules API.
			"direction": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Direction of the forwarding rule. Request: request direction from the client to load balancing. Response: response direction from the real server to load balancing. Default: Request.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rule_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Forwarding rule name. It can contain 1-255 characters consisting of digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).",
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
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
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albRuleTimeoutsBlock(ctx),
		},
	}
}

// albRuleTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed (only the attributes carry descriptions), so the block
// description is restored here to keep the schema self-explanatory.
func albRuleTimeoutsBlock(ctx context.Context) schema.Block {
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

// ModifyPlan reconciles the plan of a configured rule.
//
//   - Optional+Computed attributes whose defaults the cloud fills
//     (`rule_name`, `weight`, `target_group_sticky_session.timeout`,
//     `fixed_response_config.content` / `content_type`, `redirect_config`
//     host/path/port/protocol/query and `rewrite_config` host/path/query)
//     keep prior state when the configuration omits them; Create/unknown
//     values stay untouched for the apply read-back to resolve.
//   - `tags` are create-only and Optional+Computed with
//     RequiresReplaceIfConfigured: a removed configuration is cleared from
//     the plan and requires replacement so the old tags do not survive.
//
// The `timeouts` block is reconciled by the shared fw.TimeoutsModifyPlan
// helper so equivalent duration spellings do not diff.
func (r *AlbRuleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create (no prior state) and destroy (null plan): nothing to restore.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config AlbRuleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan AlbRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The timeouts helper above already rewrote the plan's `timeouts` block;
	// read it back so the final resp.Plan.Set below persists the reconciled
	// spelling instead of overwriting it with req.Plan's literal.
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("timeouts"), &plan.Timeouts)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// rule_name is Optional+Computed without UseStateForUnknown (the schema
	// gate forbids it outside Optional+Computed+RequiresReplace /
	// identifiers): restore the prior state value when the configuration
	// omits it.
	if config.RuleName.IsNull() && (plan.RuleName.IsUnknown() || plan.RuleName.IsNull()) && !state.RuleName.IsUnknown() {
		plan.RuleName = state.RuleName
	}

	// weight and target_group_sticky_session.timeout are Optional+Computed
	// because the cloud fills documented defaults when they are omitted.
	// Restore the prior state value for config-omitted leaves that the plan
	// marks unknown; a configured value still produces a real diff.
	plan.Actions = albRuleKeepPriorActionLeaves(ctx, plan.Actions, state.Actions, config.Actions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// The private-state marker set by ImportState tells apart an imported rule
	// whose configuration never managed tags (tags only exist in state from
	// the cloud) from a rule where the user configured tags and then removed
	// them (which must still replace). Once the configuration writes
	// tags, the marker is cleared so a later removal triggers replacement.
	importedWithoutConfig := false
	if req.Private != nil {
		marker, markerDiags := req.Private.GetKey(ctx, albRuleImportedPrivateKey)
		resp.Diagnostics.Append(markerDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		importedWithoutConfig = string(marker) == "true"
	}

	if !config.Tags.IsNull() && req.Private != nil && resp.Private != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, albRuleImportedPrivateKey, nil)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Removing the tags configuration: RequiresReplaceIfConfigured ignores a
	// null config and UseStateForUnknown keeps the prior tags in the plan.
	// Clear the planned set and require replacement so the removed
	// configuration reaches the cloud as a tag-less rule. An imported rule
	// whose tags were never configured keeps the prior tags instead.
	if albRuleTagsRemovalShouldReplace(config.Tags, state.Tags, importedWithoutConfig) {
		plan.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTagAttrTypes()})
		resp.RequiresReplace.Append(path.Root("tags"))
	} else if importedWithoutConfig && config.Tags.IsNull() &&
		!state.Tags.IsNull() && !state.Tags.IsUnknown() && len(state.Tags.Elements()) > 0 {
		plan.Tags = state.Tags
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// albRuleTagsRemovalShouldReplace reports whether a null `tags` configuration
// over a non-empty prior state must clear the planned tags and replace the
// rule. An imported rule that never had tags configured (importedWithoutConfig)
// is exempt: the prior tags came from the cloud and are not a removed config.
func albRuleTagsRemovalShouldReplace(configTags, stateTags types.Set, importedWithoutConfig bool) bool {
	if !configTags.IsNull() {
		return false
	}

	if stateTags.IsNull() || stateTags.IsUnknown() || len(stateTags.Elements()) == 0 {
		return false
	}

	return !importedWithoutConfig
}

// Create handles `terraform apply` for new resources.
func (r *AlbRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One Terraform resource manages one forwarding rule, so the create
	// request carries a single-element rule list and the FIRST returned rule
	// id becomes the state id.
	createRulesRequest := albv20251030.NewCreateRulesRequest()
	createRulesRequest.LoadBalancerId = fwHelper.StringPointerFromValue(plan.LoadBalancerId)
	createRulesRequest.ListenerId = fwHelper.StringPointerFromValue(plan.ListenerId)
	createRulesRequest.Rules = []*albv20251030.RuleInput{{
		Actions:    expandAlbRuleActions(ctx, plan.Actions, &resp.Diagnostics),
		Conditions: expandAlbRuleConditions(ctx, plan.Conditions, &resp.Diagnostics),
		Priority:   fwHelper.Int64PointerFromValue(plan.Priority),
		Direction:  fwHelper.StringPointerFromValue(plan.Direction),
		RuleName:   fwHelper.StringPointerFromValue(plan.RuleName),
		Tags:       expandAlbRuleTags(ctx, plan.Tags, &resp.Diagnostics),
	}}
	if resp.Diagnostics.HasError() {
		return
	}

	// The idempotency token is generated internally: it is fixed once per
	// apply, so a retried CreateRules call inside the retry loop cannot create
	// the same rule twice.
	createRulesRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbRuleAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ruleId, requestId, err := service.CreateRules(ctx, createRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB forwarding rule",
			fmt.Sprintf("CreateRules failed: %v", err),
		)

		return
	}

	if ruleId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB forwarding rule",
			"CreateRules returned an empty rule id.",
		)

		return
	}

	// Every rule API addresses a rule by the load balancer, the listener and
	// the rule id, so the state id is the composite
	// `load_balancer_id#listener_id#rule_id` (parent first).
	plan.Id = types.StringValue(fwHelper.IdFormat(
		plan.LoadBalancerId.ValueString(),
		plan.ListenerId.ValueString(),
		ruleId,
	))

	// `plan` is normalized (unknown -> null) and persisted below ONLY to
	// leave a destroyable resource in state on a partial failure; the final
	// state is written from `planned` after the read-back fills the unknowns.
	planned := plan
	normalizeAlbRuleUnknowns(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitAlbRuleAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB forwarding rule creation task",
			fmt.Sprintf("rule creation task wait failed: %v", err),
		)

		return
	}

	describeRulesRequest := albv20251030.NewDescribeRulesRequest()
	describeRulesRequest.LoadBalancerId = fwHelper.StringPointerFromValue(planned.LoadBalancerId)
	describeRulesRequest.ListenerId = fwHelper.StringPointerFromValue(planned.ListenerId)
	describeRulesRequest.RuleIds = []*string{fwHelper.String(ruleId)}
	rules, err := service.DescribeRules(ctx, describeRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB forwarding rule after create", err.Error())
		return
	}

	item := findAlbRule(rules, ruleId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB forwarding rule not readable after create",
			fmt.Sprintf("rule %s was created but cannot be read back", ruleId),
		)

		return
	}

	applyAlbRuleReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, ruleId, err := albRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB forwarding rule", err.Error())
		return
	}

	describeRulesRequest := albv20251030.NewDescribeRulesRequest()
	describeRulesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	describeRulesRequest.ListenerId = fwHelper.String(listenerId)
	describeRulesRequest.RuleIds = []*string{fwHelper.String(ruleId)}

	service := NewAlbService(r.Client())

	rules, err := service.DescribeRules(ctx, describeRulesRequest)
	if err != nil {
		// A confirmed absent rule leaves state so Terraform recreates it.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB forwarding rule %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB forwarding rule", err.Error())
		return
	}

	item := findAlbRule(rules, ruleId)

	// A list answer without the tracked rule means it was removed outside
	// Terraform: drop it from state so the next plan recreates it.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB forwarding rule %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbRuleModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *AlbRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, ruleId, err := albRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating ALB forwarding rule", err.Error())
		return
	}

	service := NewAlbService(r.Client())

	// ModifyRulesAttributes covers actions, conditions, priority and rule_name;
	// direction and tags are create-only and carry replace modifiers instead.
	// A planned UNKNOWN value is NOT a change (config-omitted Optional+
	// Computed attribute), and a plan differing in the `timeouts` block alone
	// must not call the write API.
	ruleAttributesChanged := !plan.Actions.Equal(state.Actions) ||
		!plan.Conditions.Equal(state.Conditions) ||
		!plan.Priority.Equal(state.Priority) ||
		(!plan.RuleName.IsUnknown() && !plan.RuleName.Equal(state.RuleName))

	if ruleAttributesChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbRuleAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyRulesAttributesRequest := albv20251030.NewModifyRulesAttributesRequest()
		modifyRulesAttributesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		modifyRulesAttributesRequest.ListenerId = fwHelper.String(listenerId)
		modifyRulesAttributesRequest.Rules = []*albv20251030.RuleModify{{
			RuleId:     fwHelper.String(ruleId),
			Actions:    expandAlbRuleActions(ctx, plan.Actions, &resp.Diagnostics),
			Conditions: expandAlbRuleConditions(ctx, plan.Conditions, &resp.Diagnostics),
			Priority:   fwHelper.Int64PointerFromValue(plan.Priority),
			RuleName:   fwHelper.StringPointerFromValue(plan.RuleName),
		}}
		if resp.Diagnostics.HasError() {
			return
		}

		requestId, err := service.ModifyRulesAttributes(ctx, modifyRulesAttributesRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB forwarding rule",
				fmt.Sprintf("ModifyRulesAttributes failed: %v", err),
			)

			return
		}

		if err := service.WaitAlbRuleAsyncJobResult(ctx, requestId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB forwarding rule update task",
				fmt.Sprintf("rule update task wait failed: %v", err),
			)

			return
		}
	}

	describeRulesRequest := albv20251030.NewDescribeRulesRequest()
	describeRulesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	describeRulesRequest.ListenerId = fwHelper.String(listenerId)
	describeRulesRequest.RuleIds = []*string{fwHelper.String(ruleId)}
	rules, err := service.DescribeRules(ctx, describeRulesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB forwarding rule after update", err.Error())
		return
	}

	item := findAlbRule(rules, ruleId)
	if item == nil {
		resp.Diagnostics.AddError(
			"ALB forwarding rule not readable after update",
			fmt.Sprintf("rule %s was updated but cannot be read back", ruleId),
		)

		return
	}

	plan.Id = state.Id
	applyAlbRuleReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId, listenerId, ruleId, err := albRuleParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting ALB forwarding rule", err.Error())
		return
	}

	deleteRulesRequest := albv20251030.NewDeleteRulesRequest()
	deleteRulesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	deleteRulesRequest.ListenerId = fwHelper.String(listenerId)
	deleteRulesRequest.RuleIds = []*string{fwHelper.String(ruleId)}

	service := NewAlbService(r.Client())

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbRuleAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	requestId, err := service.DeleteRules(ctx, deleteRulesRequest)
	if err != nil {
		// Deleting an already-absent rule succeeds.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB forwarding rule %s not found, skipping delete.", state.Id.ValueString()),
			)

			return
		}

		resp.Diagnostics.AddError(
			"Error deleting ALB forwarding rule",
			fmt.Sprintf("DeleteRules failed: %v", err),
		)

		return
	}

	if err := service.WaitAlbRuleAsyncJobResult(ctx, requestId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB forwarding rule deletion task",
			fmt.Sprintf("rule deletion task wait failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `load_balancer_id#listener_id#rule_id`.
func (r *AlbRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid resource id",
			fmt.Sprintf("ALB rule id must be in the format `load_balancer_id#listener_id#rule_id`: %v", err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("listener_id"), parts[1])...)

	// Mark the freshly imported state so the first plan does not mistake the
	// cloud tags read back into state for a tags block removed from config.
	if resp.Private != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, albRuleImportedPrivateKey, []byte("true"))...)
	}
}

// albRuleParseId splits the composite state id into the load balancer id,
// the listener id and the rule id.
func albRuleParseId(id string) (loadBalancerId string, listenerId string, ruleId string, err error) {
	parts, parseErr := fwHelper.IdParseErr(id, 3)
	if parseErr != nil {
		err = fmt.Errorf("invalid ALB rule id %q: %w", id, parseErr)
		return
	}

	return parts[0], parts[1], parts[2], nil
}

// refreshAlbRuleModel copies cloud-owned fields into the model for READ
// (refresh): the cloud truth is recorded so drift becomes visible. Create and
// Update use applyAlbRuleReadBack instead (plan-equality merge). The load
// balancer and listener ids are not in the describe response, so the state
// values are kept as-is.
func refreshAlbRuleModel(ctx context.Context, m *AlbRuleResourceModel, item *albv20251030.RuleOutput) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Priority = fwHelper.Int64ValueOrPrev(item.Priority, m.Priority)
	m.Direction = fwHelper.StringValueOrPrev(item.Direction, m.Direction)
	m.RuleName = fwHelper.StringValueOrPrev(item.RuleName, m.RuleName)
	m.Actions = flattenAlbRuleActions(ctx, item.Actions, m.Actions, &diags)
	m.Conditions = flattenAlbRuleConditions(ctx, item.Conditions, m.Conditions, &diags)
	m.Tags = flattenAlbRuleTags(ctx, item.Tags, m.Tags, &diags)

	return diags
}

// applyAlbRuleReadBack merges the post-write read-back into the planned model
// for Create and Update. Terraform core requires the final state to equal the
// plan wherever the plan value was known, so a known planned value stays
// verbatim and only an unknown planned value (Optional+Computed on create or
// update) adopts the cloud value. Required attributes (actions, conditions,
// priority) are never unknown and are not touched here.
func applyAlbRuleReadBack(ctx context.Context, m *AlbRuleResourceModel, item *albv20251030.RuleOutput, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Direction.IsUnknown() {
		m.Direction = fwHelper.StringPointerValueOrNull(item.Direction)
	}

	if m.RuleName.IsUnknown() {
		m.RuleName = fwHelper.StringPointerValueOrNull(item.RuleName)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenAlbRuleTags(ctx, item.Tags, types.SetNull(types.ObjectType{AttrTypes: albRuleTagAttrTypes()}), diags)
	}

	m.Actions = applyAlbRuleActions(ctx, m.Actions, item.Actions, diags)
}

// applyAlbRuleActions merges the cloud answer into the planned actions set on
// the Create/Update path: known planned leaves stay verbatim (Terraform
// requires the final state to equal the plan wherever it was known), while
// unknown computed leaves (weight, sticky session timeout, fixed response
// content / content_type, redirect host/path/port/protocol/query and rewrite
// host/path/query) adopt the cloud value (or null when omitted); the cloud
// placeholder defaults (${host}/${path}/${port}/${protocol}/${query}) are
// normalized to null for an omitted leaf.
func applyAlbRuleActions(ctx context.Context, plan types.Set, cloud []*albv20251030.RuleAction, diags *diag.Diagnostics) types.Set {
	if cloud == nil || plan.IsNull() || plan.IsUnknown() {
		return plan
	}

	var models []AlbRuleActionModel
	diags.Append(plan.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return plan
	}

	cloudByOrder := make(map[int64]*albv20251030.RuleAction, len(cloud))
	for _, item := range cloud {
		if item == nil || item.Order == nil {
			continue
		}

		cloudByOrder[*item.Order] = item
	}

	changed := false
	for i := range models {
		if models[i].Order.IsNull() || models[i].Order.IsUnknown() {
			continue
		}

		cloudAction, ok := cloudByOrder[models[i].Order.ValueInt64()]
		if !ok {
			continue
		}

		newConfig, actionChanged := applyAlbRuleTargetGroupConfig(ctx, models[i].TargetGroupConfig, cloudAction.TargetGroupConfig, diags)
		if diags.HasError() {
			return plan
		}

		if actionChanged {
			models[i].TargetGroupConfig = newConfig
			changed = true
		}

		newFixedResponse, fixedResponseChanged := applyAlbRuleFixedResponseConfig(ctx, models[i].FixedResponseConfig, cloudAction.FixedResponseConfig, diags)
		if diags.HasError() {
			return plan
		}

		if fixedResponseChanged {
			models[i].FixedResponseConfig = newFixedResponse
			changed = true
		}

		newRedirect, redirectChanged := applyAlbRuleRedirectConfig(ctx, models[i].RedirectConfig, cloudAction.RedirectConfig, diags)
		if diags.HasError() {
			return plan
		}

		if redirectChanged {
			models[i].RedirectConfig = newRedirect
			changed = true
		}

		newRewrite, rewriteChanged := applyAlbRuleRewriteConfig(ctx, models[i].RewriteConfig, cloudAction.RewriteConfig, diags)
		if diags.HasError() {
			return plan
		}

		if rewriteChanged {
			models[i].RewriteConfig = newRewrite
			changed = true
		}
	}

	if !changed {
		return plan
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleActionAttrTypes()}, models)
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// applyAlbRuleFixedResponseConfig resolves the unknown computed leaves of a
// planned fixed_response_config (content and content_type) from the cloud
// answer; known or null leaves are kept verbatim.
func applyAlbRuleFixedResponseConfig(ctx context.Context, plan types.Object, cloud *albv20251030.FixedResponseInfo, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() {
		return plan, false
	}

	var cfg AlbRuleFixedResponseConfigModel
	diags.Append(plan.As(ctx, &cfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := cfg
	changed := false

	if cfg.Content.IsUnknown() {
		newCfg.Content = types.StringNull()
		if cloud != nil {
			newCfg.Content = fwHelper.StringValueOrPrevEmptyAsNull(cloud.Content, types.StringNull())
		}
		changed = true
	}

	if cfg.ContentType.IsUnknown() {
		newCfg.ContentType = types.StringNull()
		if cloud != nil {
			newCfg.ContentType = fwHelper.StringValueOrPrevEmptyAsNull(cloud.ContentType, types.StringNull())
		}
		changed = true
	}

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleFixedResponseConfigAttrTypes(), map[string]attr.Value{
		"http_code":    newCfg.HttpCode,
		"content":      newCfg.Content,
		"content_type": newCfg.ContentType,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// albRuleRedirectPlaceholder and the other placeholder constants are the
// documented cloud defaults returned by DescribeRules when a redirect/rewrite
// leaf is omitted from the configuration. They are treated like an empty
// cloud value when the prior state is null, so an omitted leaf stays null in
// state instead of recording the placeholder and producing a permanent diff.
const (
	albRuleHostPlaceholder     = "${host}"
	albRulePathPlaceholder     = "${path}"
	albRulePortPlaceholder     = "${port}"
	albRuleProtocolPlaceholder = "${protocol}"
	albRuleQueryPlaceholder    = "${query}"
)

// albRulePlaceholderLeafValue resolves one Optional+Computed leaf of a
// redirect/rewrite config whose cloud answer may contain a documented
// placeholder default. An omitted prior leaf (null/unknown) plus a cloud
// placeholder normalizes to null; a real cloud value wins; a missing/empty
// cloud value keeps a known non-empty prior value.
func albRulePlaceholderLeafValue(cloud *string, placeholder string, prev types.String) types.String {
	if cloud == nil || *cloud == "" {
		if !prev.IsNull() && !prev.IsUnknown() && prev.ValueString() != "" {
			return prev
		}

		return types.StringNull()
	}

	if *cloud == placeholder && (prev.IsNull() || prev.IsUnknown()) {
		return types.StringNull()
	}

	return types.StringValue(*cloud)
}

// applyAlbRuleRedirectConfig resolves the unknown computed leaves of a
// planned redirect_config (host, path, port, protocol and query) from the
// cloud answer; known or null leaves are kept verbatim. Cloud placeholder
// defaults normalize to null.
func applyAlbRuleRedirectConfig(ctx context.Context, plan types.Object, cloud *albv20251030.HTTPRedirectInfo, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() {
		return plan, false
	}

	var cfg AlbRuleRedirectConfigModel
	diags.Append(plan.As(ctx, &cfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	var cloudHost, cloudPath, cloudPort, cloudProtocol, cloudQuery *string
	if cloud != nil {
		cloudHost = cloud.Host
		cloudPath = cloud.Path
		cloudPort = cloud.Port
		cloudProtocol = cloud.Protocol
		cloudQuery = cloud.Query
	}

	newCfg := cfg
	changed := false

	resolveLeaf := func(leaf types.String, placeholder string, cloudValue *string) types.String {
		if !leaf.IsUnknown() {
			return leaf
		}

		changed = true
		return albRulePlaceholderLeafValue(cloudValue, placeholder, types.StringNull())
	}

	newCfg.Host = resolveLeaf(cfg.Host, albRuleHostPlaceholder, cloudHost)
	newCfg.Path = resolveLeaf(cfg.Path, albRulePathPlaceholder, cloudPath)
	newCfg.Port = resolveLeaf(cfg.Port, albRulePortPlaceholder, cloudPort)
	newCfg.Protocol = resolveLeaf(cfg.Protocol, albRuleProtocolPlaceholder, cloudProtocol)
	newCfg.Query = resolveLeaf(cfg.Query, albRuleQueryPlaceholder, cloudQuery)

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleRedirectConfigAttrTypes(), map[string]attr.Value{
		"http_code": newCfg.HttpCode,
		"host":      newCfg.Host,
		"path":      newCfg.Path,
		"port":      newCfg.Port,
		"protocol":  newCfg.Protocol,
		"query":     newCfg.Query,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// applyAlbRuleRewriteConfig resolves the unknown computed leaves of a planned
// rewrite_config (host, path and query) from the cloud answer; known or null
// leaves are kept verbatim. Cloud placeholder defaults normalize to null.
func applyAlbRuleRewriteConfig(ctx context.Context, plan types.Object, cloud *albv20251030.HTTPRewriteInfo, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() {
		return plan, false
	}

	var cfg AlbRuleRewriteConfigModel
	diags.Append(plan.As(ctx, &cfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	var cloudHost, cloudPath, cloudQuery *string
	if cloud != nil {
		cloudHost = cloud.Host
		cloudPath = cloud.Path
		cloudQuery = cloud.Query
	}

	newCfg := cfg
	changed := false

	resolveLeaf := func(leaf types.String, placeholder string, cloudValue *string) types.String {
		if !leaf.IsUnknown() {
			return leaf
		}

		changed = true
		return albRulePlaceholderLeafValue(cloudValue, placeholder, types.StringNull())
	}

	newCfg.Host = resolveLeaf(cfg.Host, albRuleHostPlaceholder, cloudHost)
	newCfg.Path = resolveLeaf(cfg.Path, albRulePathPlaceholder, cloudPath)
	newCfg.Query = resolveLeaf(cfg.Query, albRuleQueryPlaceholder, cloudQuery)

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleRewriteConfigAttrTypes(), map[string]attr.Value{
		"host":  newCfg.Host,
		"path":  newCfg.Path,
		"query": newCfg.Query,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// applyAlbRuleTargetGroupConfig resolves the unknown computed leaves of a
// planned target_group_config from the cloud answer; known or null leaves are
// kept verbatim.
func applyAlbRuleTargetGroupConfig(ctx context.Context, plan types.Object, cloud *albv20251030.TargetGroupConfig, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() {
		return plan, false
	}

	var cfg AlbRuleTargetGroupConfigModel
	diags.Append(plan.As(ctx, &cfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := cfg
	changed := false

	if !cfg.TargetGroups.IsNull() && !cfg.TargetGroups.IsUnknown() {
		var tuples []AlbRuleTargetGroupTupleModel
		diags.Append(cfg.TargetGroups.ElementsAs(ctx, &tuples, false)...)
		if diags.HasError() {
			return plan, false
		}

		var cloudGroups []*albv20251030.TargetGroupTuple
		if cloud != nil {
			cloudGroups = cloud.TargetGroups
		}

		tgChanged := false
		for j := range tuples {
			if !tuples[j].Weight.IsUnknown() {
				continue
			}

			tuples[j].Weight = types.Int64Null()
			if !tuples[j].TargetGroupId.IsNull() && !tuples[j].TargetGroupId.IsUnknown() {
				for _, cg := range cloudGroups {
					if cg == nil || cg.TargetGroupId == nil {
						continue
					}

					if *cg.TargetGroupId == tuples[j].TargetGroupId.ValueString() {
						tuples[j].Weight = fwHelper.Int64ValueOrNull(cg.Weight)
						break
					}
				}
			}

			tgChanged = true
			changed = true
		}

		if tgChanged {
			val, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()}, tuples)
			diags.Append(d...)
			if d.HasError() {
				return plan, false
			}

			newCfg.TargetGroups = val
		}
	}

	if !cfg.TargetGroupStickySession.IsNull() && !cfg.TargetGroupStickySession.IsUnknown() {
		var sticky AlbRuleTargetGroupStickySessionModel
		diags.Append(cfg.TargetGroupStickySession.As(ctx, &sticky, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return plan, false
		}

		if sticky.Timeout.IsUnknown() {
			sticky.Timeout = types.Int64Null()
			if cloud != nil && cloud.TargetGroupStickySession != nil {
				sticky.Timeout = fwHelper.Int64ValueOrNull(cloud.TargetGroupStickySession.Timeout)
			}

			obj, d := types.ObjectValue(albRuleTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
				"enabled": sticky.Enabled,
				"timeout": sticky.Timeout,
			})
			diags.Append(d...)
			if d.HasError() {
				return plan, false
			}

			newCfg.TargetGroupStickySession = obj
			changed = true
		}
	}

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleTargetGroupConfigAttrTypes(), map[string]attr.Value{
		"target_groups":               newCfg.TargetGroups,
		"target_group_sticky_session": newCfg.TargetGroupStickySession,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// normalizeAlbRuleUnknowns rewrites unknown computed attributes (including the
// unknown computed leaves of the planned actions) to null so the model can be
// persisted into state before the read-back fills them with the cloud-side
// values.
func normalizeAlbRuleUnknowns(ctx context.Context, m *AlbRuleResourceModel, diags *diag.Diagnostics) {
	if m.Direction.IsUnknown() {
		m.Direction = types.StringNull()
	}

	if m.RuleName.IsUnknown() {
		m.RuleName = types.StringNull()
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(types.ObjectType{AttrTypes: albRuleTagAttrTypes()})
	}

	m.Actions = normalizeAlbRuleActionUnknowns(ctx, m.Actions, diags)
}

// normalizeAlbRuleActionUnknowns rewrites the unknown computed leaves of the
// planned actions (weight, sticky session timeout, fixed response content and
// content_type, redirect and rewrite leaves) to null.
func normalizeAlbRuleActionUnknowns(ctx context.Context, actions types.Set, diags *diag.Diagnostics) types.Set {
	if actions.IsNull() || actions.IsUnknown() {
		return actions
	}

	var models []AlbRuleActionModel
	diags.Append(actions.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return actions
	}

	changed := false
	for i := range models {
		frVal := models[i].FixedResponseConfig
		if !frVal.IsNull() && !frVal.IsUnknown() {
			var fr AlbRuleFixedResponseConfigModel
			diags.Append(frVal.As(ctx, &fr, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return actions
			}

			frChanged := false
			if fr.Content.IsUnknown() {
				fr.Content = types.StringNull()
				frChanged = true
			}
			if fr.ContentType.IsUnknown() {
				fr.ContentType = types.StringNull()
				frChanged = true
			}

			if frChanged {
				obj, d := types.ObjectValue(albRuleFixedResponseConfigAttrTypes(), map[string]attr.Value{
					"http_code":    fr.HttpCode,
					"content":      fr.Content,
					"content_type": fr.ContentType,
				})
				diags.Append(d...)
				if d.HasError() {
					return actions
				}

				models[i].FixedResponseConfig = obj
				changed = true
			}
		}

		rdVal := models[i].RedirectConfig
		if !rdVal.IsNull() && !rdVal.IsUnknown() {
			var rd AlbRuleRedirectConfigModel
			diags.Append(rdVal.As(ctx, &rd, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return actions
			}

			rdChanged := false
			if rd.Host.IsUnknown() {
				rd.Host = types.StringNull()
				rdChanged = true
			}
			if rd.Path.IsUnknown() {
				rd.Path = types.StringNull()
				rdChanged = true
			}
			if rd.Port.IsUnknown() {
				rd.Port = types.StringNull()
				rdChanged = true
			}
			if rd.Protocol.IsUnknown() {
				rd.Protocol = types.StringNull()
				rdChanged = true
			}
			if rd.Query.IsUnknown() {
				rd.Query = types.StringNull()
				rdChanged = true
			}

			if rdChanged {
				obj, d := types.ObjectValue(albRuleRedirectConfigAttrTypes(), map[string]attr.Value{
					"http_code": rd.HttpCode,
					"host":      rd.Host,
					"path":      rd.Path,
					"port":      rd.Port,
					"protocol":  rd.Protocol,
					"query":     rd.Query,
				})
				diags.Append(d...)
				if d.HasError() {
					return actions
				}

				models[i].RedirectConfig = obj
				changed = true
			}
		}

		rwVal := models[i].RewriteConfig
		if !rwVal.IsNull() && !rwVal.IsUnknown() {
			var rw AlbRuleRewriteConfigModel
			diags.Append(rwVal.As(ctx, &rw, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return actions
			}

			rwChanged := false
			if rw.Host.IsUnknown() {
				rw.Host = types.StringNull()
				rwChanged = true
			}
			if rw.Path.IsUnknown() {
				rw.Path = types.StringNull()
				rwChanged = true
			}
			if rw.Query.IsUnknown() {
				rw.Query = types.StringNull()
				rwChanged = true
			}

			if rwChanged {
				obj, d := types.ObjectValue(albRuleRewriteConfigAttrTypes(), map[string]attr.Value{
					"host":  rw.Host,
					"path":  rw.Path,
					"query": rw.Query,
				})
				diags.Append(d...)
				if d.HasError() {
					return actions
				}

				models[i].RewriteConfig = obj
				changed = true
			}
		}

		cfgVal := models[i].TargetGroupConfig
		if cfgVal.IsNull() || cfgVal.IsUnknown() {
			continue
		}

		var cfg AlbRuleTargetGroupConfigModel
		diags.Append(cfgVal.As(ctx, &cfg, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return actions
		}

		newCfg := cfg
		cfgChanged := false

		if !cfg.TargetGroups.IsNull() && !cfg.TargetGroups.IsUnknown() {
			var tuples []AlbRuleTargetGroupTupleModel
			diags.Append(cfg.TargetGroups.ElementsAs(ctx, &tuples, false)...)
			if diags.HasError() {
				return actions
			}

			tgChanged := false
			for j := range tuples {
				if tuples[j].Weight.IsUnknown() {
					tuples[j].Weight = types.Int64Null()
					tgChanged = true
				}
			}

			if tgChanged {
				val, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()}, tuples)
				diags.Append(d...)
				if d.HasError() {
					return actions
				}

				newCfg.TargetGroups = val
				cfgChanged = true
			}
		}

		if !cfg.TargetGroupStickySession.IsNull() && !cfg.TargetGroupStickySession.IsUnknown() {
			var sticky AlbRuleTargetGroupStickySessionModel
			diags.Append(cfg.TargetGroupStickySession.As(ctx, &sticky, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return actions
			}

			if sticky.Timeout.IsUnknown() {
				sticky.Timeout = types.Int64Null()
				obj, d := types.ObjectValue(albRuleTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
					"enabled": sticky.Enabled,
					"timeout": sticky.Timeout,
				})
				diags.Append(d...)
				if d.HasError() {
					return actions
				}

				newCfg.TargetGroupStickySession = obj
				cfgChanged = true
			}
		}

		if !cfgChanged {
			continue
		}

		obj, d := types.ObjectValue(albRuleTargetGroupConfigAttrTypes(), map[string]attr.Value{
			"target_groups":               newCfg.TargetGroups,
			"target_group_sticky_session": newCfg.TargetGroupStickySession,
		})
		diags.Append(d...)
		if d.HasError() {
			return actions
		}

		models[i].TargetGroupConfig = obj
		changed = true
	}

	if !changed {
		return actions
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleActionAttrTypes()}, models)
	diags.Append(d...)
	if d.HasError() {
		return actions
	}

	return value
}

// albRuleKeepPriorActionLeaves restores prior state values for the
// config-omitted Optional+Computed leaves of the configured actions set: a
// target group's `weight`, a sticky session's `timeout`, a fixed response
// config's `content` / `content_type`, a redirect config's
// `host`/`path`/`port`/`protocol`/`query` and a rewrite config's
// `host`/`path`/`query`. The plan leaf is matched to the configuration and
// prior state by the action `order` and the target group id. Unknown
// configuration values, create (no prior state) and leaves without a known
// prior value are left untouched for the apply read-back to resolve.
func albRuleKeepPriorActionLeaves(ctx context.Context, plan, state, config types.Set, diags *diag.Diagnostics) types.Set {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan
	}

	var planModels, stateModels, configModels []AlbRuleActionModel
	diags.Append(plan.ElementsAs(ctx, &planModels, false)...)
	diags.Append(state.ElementsAs(ctx, &stateModels, false)...)
	diags.Append(config.ElementsAs(ctx, &configModels, false)...)
	if diags.HasError() {
		return plan
	}

	stateByOrder := make(map[int64]AlbRuleActionModel, len(stateModels))
	for _, m := range stateModels {
		if !m.Order.IsNull() && !m.Order.IsUnknown() {
			stateByOrder[m.Order.ValueInt64()] = m
		}
	}

	configByOrder := make(map[int64]AlbRuleActionModel, len(configModels))
	for _, m := range configModels {
		if !m.Order.IsNull() && !m.Order.IsUnknown() {
			configByOrder[m.Order.ValueInt64()] = m
		}
	}

	changed := false
	for i := range planModels {
		if planModels[i].Order.IsNull() || planModels[i].Order.IsUnknown() {
			continue
		}

		stateAction, ok := stateByOrder[planModels[i].Order.ValueInt64()]
		if !ok {
			continue
		}

		configAction, ok := configByOrder[planModels[i].Order.ValueInt64()]
		if !ok {
			continue
		}

		newConfig, actionChanged := albRuleKeepPriorTargetGroupConfig(ctx, planModels[i].TargetGroupConfig, stateAction.TargetGroupConfig, configAction.TargetGroupConfig, diags)
		if diags.HasError() {
			return plan
		}

		if actionChanged {
			planModels[i].TargetGroupConfig = newConfig
			changed = true
		}

		newFixedResponse, fixedResponseChanged := albRuleKeepPriorFixedResponseConfig(ctx, planModels[i].FixedResponseConfig, stateAction.FixedResponseConfig, configAction.FixedResponseConfig, diags)
		if diags.HasError() {
			return plan
		}

		if fixedResponseChanged {
			planModels[i].FixedResponseConfig = newFixedResponse
			changed = true
		}

		newRedirect, redirectChanged := albRuleKeepPriorRedirectConfig(ctx, planModels[i].RedirectConfig, stateAction.RedirectConfig, configAction.RedirectConfig, diags)
		if diags.HasError() {
			return plan
		}

		if redirectChanged {
			planModels[i].RedirectConfig = newRedirect
			changed = true
		}

		newRewrite, rewriteChanged := albRuleKeepPriorRewriteConfig(ctx, planModels[i].RewriteConfig, stateAction.RewriteConfig, configAction.RewriteConfig, diags)
		if diags.HasError() {
			return plan
		}

		if rewriteChanged {
			planModels[i].RewriteConfig = newRewrite
			changed = true
		}
	}

	if !changed {
		return plan
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleActionAttrTypes()}, planModels)
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// albRuleKeepPriorFixedResponseConfig restores the prior state values of the
// config-omitted Optional+Computed fixed_response_config leaves (content and
// content_type), returning the updated object and whether anything changed.
// The cloud fills defaults for omitted leaves (for example content_type
// "text/html"), so prior state keeps the plan stable while config omits them.
func albRuleKeepPriorFixedResponseConfig(ctx context.Context, plan, state, config types.Object, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan, false
	}

	var planCfg, stateCfg, configCfg AlbRuleFixedResponseConfigModel
	diags.Append(plan.As(ctx, &planCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(state.As(ctx, &stateCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(config.As(ctx, &configCfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := planCfg
	changed := false

	if (planCfg.Content.IsUnknown() || planCfg.Content.IsNull()) && configCfg.Content.IsNull() && !stateCfg.Content.IsUnknown() {
		newCfg.Content = stateCfg.Content
		changed = !newCfg.Content.Equal(planCfg.Content)
	}

	if (planCfg.ContentType.IsUnknown() || planCfg.ContentType.IsNull()) && configCfg.ContentType.IsNull() && !stateCfg.ContentType.IsUnknown() {
		newCfg.ContentType = stateCfg.ContentType
		changed = changed || !newCfg.ContentType.Equal(planCfg.ContentType)
	}

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleFixedResponseConfigAttrTypes(), map[string]attr.Value{
		"http_code":    newCfg.HttpCode,
		"content":      newCfg.Content,
		"content_type": newCfg.ContentType,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// albRuleKeepPriorRedirectConfig restores the prior state values of the
// config-omitted Optional+Computed redirect_config leaves (host, path, port,
// protocol and query), returning the updated object and whether anything
// changed. Omitted leaves are null in prior state (Read normalizes cloud
// placeholder defaults), so restoring prior state keeps the plan stable.
func albRuleKeepPriorRedirectConfig(ctx context.Context, plan, state, config types.Object, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan, false
	}

	var planCfg, stateCfg, configCfg AlbRuleRedirectConfigModel
	diags.Append(plan.As(ctx, &planCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(state.As(ctx, &stateCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(config.As(ctx, &configCfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := planCfg
	changed := false

	keep := func(planLeaf, stateLeaf, configLeaf types.String) types.String {
		if (planLeaf.IsUnknown() || planLeaf.IsNull()) && configLeaf.IsNull() && !stateLeaf.IsUnknown() {
			changed = changed || !stateLeaf.Equal(planLeaf)
			return stateLeaf
		}

		return planLeaf
	}

	newCfg.Host = keep(planCfg.Host, stateCfg.Host, configCfg.Host)
	newCfg.Path = keep(planCfg.Path, stateCfg.Path, configCfg.Path)
	newCfg.Port = keep(planCfg.Port, stateCfg.Port, configCfg.Port)
	newCfg.Protocol = keep(planCfg.Protocol, stateCfg.Protocol, configCfg.Protocol)
	newCfg.Query = keep(planCfg.Query, stateCfg.Query, configCfg.Query)

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleRedirectConfigAttrTypes(), map[string]attr.Value{
		"http_code": newCfg.HttpCode,
		"host":      newCfg.Host,
		"path":      newCfg.Path,
		"port":      newCfg.Port,
		"protocol":  newCfg.Protocol,
		"query":     newCfg.Query,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// albRuleKeepPriorRewriteConfig restores the prior state values of the
// config-omitted Optional+Computed rewrite_config leaves (host, path and
// query), returning the updated object and whether anything changed.
func albRuleKeepPriorRewriteConfig(ctx context.Context, plan, state, config types.Object, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan, false
	}

	var planCfg, stateCfg, configCfg AlbRuleRewriteConfigModel
	diags.Append(plan.As(ctx, &planCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(state.As(ctx, &stateCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(config.As(ctx, &configCfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := planCfg
	changed := false

	keep := func(planLeaf, stateLeaf, configLeaf types.String) types.String {
		if (planLeaf.IsUnknown() || planLeaf.IsNull()) && configLeaf.IsNull() && !stateLeaf.IsUnknown() {
			changed = changed || !stateLeaf.Equal(planLeaf)
			return stateLeaf
		}

		return planLeaf
	}

	newCfg.Host = keep(planCfg.Host, stateCfg.Host, configCfg.Host)
	newCfg.Path = keep(planCfg.Path, stateCfg.Path, configCfg.Path)
	newCfg.Query = keep(planCfg.Query, stateCfg.Query, configCfg.Query)

	if !changed {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleRewriteConfigAttrTypes(), map[string]attr.Value{
		"host":  newCfg.Host,
		"path":  newCfg.Path,
		"query": newCfg.Query,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// albRuleKeepPriorTargetGroupConfig restores the prior state values of the
// config-omitted Optional+Computed target_group_config leaves (weight and
// sticky session timeout), returning the updated object and whether anything
// changed.
func albRuleKeepPriorTargetGroupConfig(ctx context.Context, plan, state, config types.Object, diags *diag.Diagnostics) (types.Object, bool) {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan, false
	}

	var planCfg, stateCfg, configCfg AlbRuleTargetGroupConfigModel
	diags.Append(plan.As(ctx, &planCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(state.As(ctx, &stateCfg, basetypes.ObjectAsOptions{})...)
	diags.Append(config.As(ctx, &configCfg, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan, false
	}

	newCfg := planCfg
	changed := false

	if !planCfg.TargetGroups.IsNull() && !planCfg.TargetGroups.IsUnknown() {
		var planTuples, stateTuples, configTuples []AlbRuleTargetGroupTupleModel
		diags.Append(planCfg.TargetGroups.ElementsAs(ctx, &planTuples, false)...)
		if diags.HasError() {
			return plan, false
		}

		if !stateCfg.TargetGroups.IsNull() && !stateCfg.TargetGroups.IsUnknown() {
			diags.Append(stateCfg.TargetGroups.ElementsAs(ctx, &stateTuples, false)...)
			if diags.HasError() {
				return plan, false
			}
		}

		if !configCfg.TargetGroups.IsNull() && !configCfg.TargetGroups.IsUnknown() {
			diags.Append(configCfg.TargetGroups.ElementsAs(ctx, &configTuples, false)...)
			if diags.HasError() {
				return plan, false
			}
		}

		stateById := make(map[string]types.Int64, len(stateTuples))
		for _, tuple := range stateTuples {
			if !tuple.TargetGroupId.IsNull() && !tuple.TargetGroupId.IsUnknown() {
				stateById[tuple.TargetGroupId.ValueString()] = tuple.Weight
			}
		}

		configById := make(map[string]types.Int64, len(configTuples))
		for _, tuple := range configTuples {
			if !tuple.TargetGroupId.IsNull() && !tuple.TargetGroupId.IsUnknown() {
				configById[tuple.TargetGroupId.ValueString()] = tuple.Weight
			}
		}

		tgChanged := false
		for j := range planTuples {
			if (!planTuples[j].Weight.IsUnknown() && !planTuples[j].Weight.IsNull()) || planTuples[j].TargetGroupId.IsNull() || planTuples[j].TargetGroupId.IsUnknown() {
				continue
			}

			id := planTuples[j].TargetGroupId.ValueString()
			configWeight, ok := configById[id]
			if !ok || !configWeight.IsNull() {
				continue
			}

			stateWeight, ok := stateById[id]
			if !ok || stateWeight.IsUnknown() {
				continue
			}

			planTuples[j].Weight = stateWeight
			tgChanged = true
			changed = true
		}

		if tgChanged {
			val, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()}, planTuples)
			diags.Append(d...)
			if d.HasError() {
				return plan, false
			}

			newCfg.TargetGroups = val
		}
	}

	if !planCfg.TargetGroupStickySession.IsNull() && !planCfg.TargetGroupStickySession.IsUnknown() &&
		!configCfg.TargetGroupStickySession.IsNull() && !configCfg.TargetGroupStickySession.IsUnknown() &&
		!stateCfg.TargetGroupStickySession.IsNull() && !stateCfg.TargetGroupStickySession.IsUnknown() {
		var planSticky, configSticky, stateSticky AlbRuleTargetGroupStickySessionModel
		diags.Append(planCfg.TargetGroupStickySession.As(ctx, &planSticky, basetypes.ObjectAsOptions{})...)
		diags.Append(configCfg.TargetGroupStickySession.As(ctx, &configSticky, basetypes.ObjectAsOptions{})...)
		diags.Append(stateCfg.TargetGroupStickySession.As(ctx, &stateSticky, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return plan, false
		}

		if (planSticky.Timeout.IsUnknown() || planSticky.Timeout.IsNull()) && configSticky.Timeout.IsNull() && !stateSticky.Timeout.IsUnknown() {
			planSticky.Timeout = stateSticky.Timeout
			obj, d := types.ObjectValue(albRuleTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
				"enabled": planSticky.Enabled,
				"timeout": planSticky.Timeout,
			})
			diags.Append(d...)
			if d.HasError() {
				return plan, false
			}

			newCfg.TargetGroupStickySession = obj
			changed = true
		}
	}

	if !changed || (newCfg.TargetGroups.Equal(planCfg.TargetGroups) && newCfg.TargetGroupStickySession.Equal(planCfg.TargetGroupStickySession)) {
		return plan, false
	}

	obj, d := types.ObjectValue(albRuleTargetGroupConfigAttrTypes(), map[string]attr.Value{
		"target_groups":               newCfg.TargetGroups,
		"target_group_sticky_session": newCfg.TargetGroupStickySession,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan, false
	}

	return obj, true
}

// findAlbRule picks this resource's own item from a describe list: the
// describe API is a LIST query, so the rule id is matched against the
// returned items.
func findAlbRule(rules []*albv20251030.RuleOutput, ruleId string) *albv20251030.RuleOutput {
	for _, rule := range rules {
		if rule != nil && rule.RuleId != nil && *rule.RuleId == ruleId {
			return rule
		}
	}

	return nil
}

// albRuleTagAttrTypes mirrors the tags element object type.
func albRuleTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albRuleFixedResponseConfigAttrTypes mirrors the fixed_response_config
// object type.
func albRuleFixedResponseConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http_code":    types.Int64Type,
		"content":      types.StringType,
		"content_type": types.StringType,
	}
}

// albRuleInsertHeaderConfigAttrTypes mirrors the insert_header_config object
// type.
func albRuleInsertHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":        types.StringType,
		"value":      types.StringType,
		"value_type": types.StringType,
	}
}

// albRuleRedirectConfigAttrTypes mirrors the redirect_config object type.
func albRuleRedirectConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http_code": types.Int64Type,
		"host":      types.StringType,
		"path":      types.StringType,
		"port":      types.StringType,
		"protocol":  types.StringType,
		"query":     types.StringType,
	}
}

// albRuleRemoveHeaderConfigAttrTypes mirrors the remove_header_config object
// type.
func albRuleRemoveHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key": types.StringType,
	}
}

// albRuleRewriteConfigAttrTypes mirrors the rewrite_config object type.
func albRuleRewriteConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host":  types.StringType,
		"path":  types.StringType,
		"query": types.StringType,
	}
}

// albRuleTargetGroupTupleAttrTypes mirrors the target_groups element object
// type.
func albRuleTargetGroupTupleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_group_id": types.StringType,
		"weight":          types.Int64Type,
	}
}

// albRuleTargetGroupStickySessionAttrTypes mirrors the
// target_group_sticky_session object type.
func albRuleTargetGroupStickySessionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"timeout": types.Int64Type,
	}
}

// albRuleTargetGroupConfigAttrTypes mirrors the target_group_config object
// type.
func albRuleTargetGroupConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target_groups":               types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()}},
		"target_group_sticky_session": types.ObjectType{AttrTypes: albRuleTargetGroupStickySessionAttrTypes()},
	}
}

// albRuleActionAttrTypes mirrors the actions element object type.
func albRuleActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"order":                 types.Int64Type,
		"type":                  types.StringType,
		"fixed_response_config": types.ObjectType{AttrTypes: albRuleFixedResponseConfigAttrTypes()},
		"insert_header_config":  types.ObjectType{AttrTypes: albRuleInsertHeaderConfigAttrTypes()},
		"redirect_config":       types.ObjectType{AttrTypes: albRuleRedirectConfigAttrTypes()},
		"remove_header_config":  types.ObjectType{AttrTypes: albRuleRemoveHeaderConfigAttrTypes()},
		"rewrite_config":        types.ObjectType{AttrTypes: albRuleRewriteConfigAttrTypes()},
		"target_group_config":   types.ObjectType{AttrTypes: albRuleTargetGroupConfigAttrTypes()},
	}
}

// albRuleCookieAttrTypes mirrors the cookie_config element object type.
func albRuleCookieAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
}

// albRuleHeaderConfigAttrTypes mirrors the header_config object type.
func albRuleHeaderConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":    types.StringType,
		"values": types.SetType{ElemType: types.StringType},
	}
}

// albRuleQueryStringAttrTypes mirrors the query_string_config element object
// type.
func albRuleQueryStringAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
}

// albRuleConditionAttrTypes mirrors the conditions element object type.
func albRuleConditionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":                types.StringType,
		"cookie_config":       types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleCookieAttrTypes()}},
		"header_config":       types.ObjectType{AttrTypes: albRuleHeaderConfigAttrTypes()},
		"host_config":         types.SetType{ElemType: types.StringType},
		"method_config":       types.SetType{ElemType: types.StringType},
		"path_config":         types.SetType{ElemType: types.StringType},
		"query_string_config": types.SetType{ElemType: types.ObjectType{AttrTypes: albRuleQueryStringAttrTypes()}},
		"source_ip_config":    types.SetType{ElemType: types.StringType},
	}
}

// expandAlbRuleTags converts the tags set into the SDK request list.
func expandAlbRuleTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbRuleTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.TagInfo, 0, len(models))
	for _, model := range models {
		items = append(items, &albv20251030.TagInfo{
			TagKey:   fwHelper.StringPointerFromValue(model.TagKey),
			TagValue: fwHelper.StringPointerFromValue(model.TagValue),
		})
	}

	return items
}

// expandAlbRuleFixedResponseConfig converts the fixed_response_config model
// into the SDK request object.
func expandAlbRuleFixedResponseConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.FixedResponseInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleFixedResponseConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.FixedResponseInfo{
		HttpCode:    fwHelper.Int64PointerFromValue(model.HttpCode),
		Content:     fwHelper.StringPointerFromValue(model.Content),
		ContentType: fwHelper.StringPointerFromValue(model.ContentType),
	}
}

// expandAlbRuleInsertHeaderConfig converts the insert_header_config model
// into the SDK request object.
func expandAlbRuleInsertHeaderConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.InsertHTTPHeaderInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleInsertHeaderConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.InsertHTTPHeaderInfo{
		Key:       fwHelper.StringPointerFromValue(model.Key),
		Value:     fwHelper.StringPointerFromValue(model.Value),
		ValueType: fwHelper.StringPointerFromValue(model.ValueType),
	}
}

// expandAlbRuleRedirectConfig converts the redirect_config model into the SDK
// request object.
func expandAlbRuleRedirectConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.HTTPRedirectInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleRedirectConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.HTTPRedirectInfo{
		HttpCode: fwHelper.Int64PointerFromValue(model.HttpCode),
		Host:     fwHelper.StringPointerFromValue(model.Host),
		Path:     fwHelper.StringPointerFromValue(model.Path),
		Port:     fwHelper.StringPointerFromValue(model.Port),
		Protocol: fwHelper.StringPointerFromValue(model.Protocol),
		Query:    fwHelper.StringPointerFromValue(model.Query),
	}
}

// expandAlbRuleRemoveHeaderConfig converts the remove_header_config model
// into the SDK request object.
func expandAlbRuleRemoveHeaderConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.RemoveHTTPHeaderInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleRemoveHeaderConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.RemoveHTTPHeaderInfo{
		Key: fwHelper.StringPointerFromValue(model.Key),
	}
}

// expandAlbRuleRewriteConfig converts the rewrite_config model into the SDK
// request object.
func expandAlbRuleRewriteConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.HTTPRewriteInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleRewriteConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.HTTPRewriteInfo{
		Host:  fwHelper.StringPointerFromValue(model.Host),
		Path:  fwHelper.StringPointerFromValue(model.Path),
		Query: fwHelper.StringPointerFromValue(model.Query),
	}
}

// expandAlbRuleTargetGroupConfig converts the target_group_config model into
// the SDK request object.
func expandAlbRuleTargetGroupConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.TargetGroupConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleTargetGroupConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	config := &albv20251030.TargetGroupConfig{}

	if !model.TargetGroups.IsNull() && !model.TargetGroups.IsUnknown() {
		var tuples []AlbRuleTargetGroupTupleModel
		diags.Append(model.TargetGroups.ElementsAs(ctx, &tuples, false)...)
		if diags.HasError() {
			return nil
		}

		groups := make([]*albv20251030.TargetGroupTuple, 0, len(tuples))
		for _, tuple := range tuples {
			groups = append(groups, &albv20251030.TargetGroupTuple{
				TargetGroupId: fwHelper.StringPointerFromValue(tuple.TargetGroupId),
				Weight:        fwHelper.Int64PointerFromValue(tuple.Weight),
			})
		}

		config.TargetGroups = groups
	}

	if !model.TargetGroupStickySession.IsNull() && !model.TargetGroupStickySession.IsUnknown() {
		var session AlbRuleTargetGroupStickySessionModel
		diags.Append(model.TargetGroupStickySession.As(ctx, &session, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		config.TargetGroupStickySession = &albv20251030.TargetGroupStickySession{
			Enabled: fwHelper.BoolPointerFromValue(session.Enabled),
			Timeout: fwHelper.Int64PointerFromValue(session.Timeout),
		}
	}

	return config
}

// expandAlbRuleActions converts the actions set into the SDK request list.
func expandAlbRuleActions(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.RuleAction {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbRuleActionModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.RuleAction, 0, len(models))
	for _, model := range models {
		items = append(items, &albv20251030.RuleAction{
			Order:               fwHelper.Int64PointerFromValue(model.Order),
			Type:                fwHelper.StringPointerFromValue(model.Type),
			FixedResponseConfig: expandAlbRuleFixedResponseConfig(ctx, model.FixedResponseConfig, diags),
			InsertHeaderConfig:  expandAlbRuleInsertHeaderConfig(ctx, model.InsertHeaderConfig, diags),
			RedirectConfig:      expandAlbRuleRedirectConfig(ctx, model.RedirectConfig, diags),
			RemoveHeaderConfig:  expandAlbRuleRemoveHeaderConfig(ctx, model.RemoveHeaderConfig, diags),
			RewriteConfig:       expandAlbRuleRewriteConfig(ctx, model.RewriteConfig, diags),
			TargetGroupConfig:   expandAlbRuleTargetGroupConfig(ctx, model.TargetGroupConfig, diags),
		})
	}

	return items
}

// expandAlbRuleHeaderConfig converts the header_config model into the SDK
// request object.
func expandAlbRuleHeaderConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.HTTPHeaderInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbRuleHeaderConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.HTTPHeaderInfo{
		Key:    fwHelper.StringPointerFromValue(model.Key),
		Values: fwHelper.PointersFromSet[string](ctx, model.Values, diags),
	}
}

// expandAlbRuleConditions converts the conditions set into the SDK request
// list.
func expandAlbRuleConditions(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.RuleCondition {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbRuleConditionModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.RuleCondition, 0, len(models))
	for _, model := range models {
		condition := &albv20251030.RuleCondition{
			Type: fwHelper.StringPointerFromValue(model.Type),
		}

		if !model.CookieConfig.IsNull() && !model.CookieConfig.IsUnknown() {
			var cookies []AlbRuleCookieModel
			diags.Append(model.CookieConfig.ElementsAs(ctx, &cookies, false)...)
			if diags.HasError() {
				return nil
			}

			cookieInfos := make([]*albv20251030.HTTPCookieInfo, 0, len(cookies))
			for _, cookie := range cookies {
				cookieInfos = append(cookieInfos, &albv20251030.HTTPCookieInfo{
					Key:   fwHelper.StringPointerFromValue(cookie.Key),
					Value: fwHelper.StringPointerFromValue(cookie.Value),
				})
			}

			condition.CookieConfig = cookieInfos
		}

		condition.HeaderConfig = expandAlbRuleHeaderConfig(ctx, model.HeaderConfig, diags)
		condition.HostConfig = fwHelper.PointersFromSet[string](ctx, model.HostConfig, diags)
		condition.MethodConfig = fwHelper.PointersFromSet[string](ctx, model.MethodConfig, diags)
		condition.PathConfig = fwHelper.PointersFromSet[string](ctx, model.PathConfig, diags)
		condition.SourceIpConfig = fwHelper.PointersFromSet[string](ctx, model.SourceIpConfig, diags)
		if diags.HasError() {
			return nil
		}

		if !model.QueryStringConfig.IsNull() && !model.QueryStringConfig.IsUnknown() {
			var queries []AlbRuleQueryStringModel
			diags.Append(model.QueryStringConfig.ElementsAs(ctx, &queries, false)...)
			if diags.HasError() {
				return nil
			}

			queryInfos := make([]*albv20251030.HTTPQueryStringInfo, 0, len(queries))
			for _, query := range queries {
				queryInfos = append(queryInfos, &albv20251030.HTTPQueryStringInfo{
					Key:   fwHelper.StringPointerFromValue(query.Key),
					Value: fwHelper.StringPointerFromValue(query.Value),
				})
			}

			condition.QueryStringConfig = queryInfos
		}

		items = append(items, condition)
	}

	return items
}

// flattenAlbRuleTags converts the cloud answer into the tags set, keeping the
// previous value when the cloud omits the list and recording null when both
// the cloud answer and the previous value are empty.
func flattenAlbRuleTags(ctx context.Context, cloud []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbRuleTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbRuleTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(types.ObjectType{AttrTypes: albRuleTagAttrTypes()})
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleTagAttrTypes()}, models)
	diags.Append(d...)

	return value
}

// albRuleFixedResponseLeafValue resolves one Optional+Computed leaf of the
// fixed_response_config. A non-empty cloud value always wins; an empty cloud
// string is kept as "" only when the prior state held a known value (for
// example the explicit `content = ""` configuration), while a null prior
// normalizes to null. A null cloud string keeps a known prior value and
// normalizes to null when the prior is null.
func albRuleFixedResponseLeafValue(cloud *string, prev types.String) types.String {
	if cloud != nil {
		if *cloud != "" {
			return types.StringValue(*cloud)
		}

		if !prev.IsNull() && !prev.IsUnknown() {
			return types.StringValue(*cloud)
		}

		return types.StringNull()
	}

	if !prev.IsNull() && !prev.IsUnknown() {
		return prev
	}

	return types.StringNull()
}

// flattenAlbRuleFixedResponseConfig converts the cloud answer into the
// fixed_response_config object; a cloud object whose leaves are all empty is
// normalized to null (conventions section 2 rule 10). The cloud returns ""
// both for an omitted leaf and for `content = ""`, so the matching prior state
// object supplies the context that lets Read preserve an explicit empty
// string.
func flattenAlbRuleFixedResponseConfig(ctx context.Context, cloud *albv20251030.FixedResponseInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleFixedResponseConfigAttrTypes())
	}

	prevContent := types.StringNull()
	prevContentType := types.StringNull()
	if !prev.IsNull() && !prev.IsUnknown() {
		var prevCfg AlbRuleFixedResponseConfigModel
		diags.Append(prev.As(ctx, &prevCfg, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albRuleFixedResponseConfigAttrTypes())
		}

		prevContent = prevCfg.Content
		prevContentType = prevCfg.ContentType
	}

	httpCode := fwHelper.Int64ValueOrNull(cloud.HttpCode)
	content := albRuleFixedResponseLeafValue(cloud.Content, prevContent)
	contentType := albRuleFixedResponseLeafValue(cloud.ContentType, prevContentType)

	if httpCode.IsNull() && content.IsNull() && contentType.IsNull() {
		return types.ObjectNull(albRuleFixedResponseConfigAttrTypes())
	}

	value, d := types.ObjectValue(albRuleFixedResponseConfigAttrTypes(), map[string]attr.Value{
		"http_code":    httpCode,
		"content":      content,
		"content_type": contentType,
	})
	diags.Append(d...)

	return value
}

// flattenAlbRuleInsertHeaderConfig converts the cloud answer into the
// insert_header_config object.
func flattenAlbRuleInsertHeaderConfig(cloud *albv20251030.InsertHTTPHeaderInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleInsertHeaderConfigAttrTypes())
	}

	key := fwHelper.StringValueOrPrevEmptyAsNull(cloud.Key, types.StringNull())
	value := fwHelper.StringValueOrPrevEmptyAsNull(cloud.Value, types.StringNull())
	valueType := fwHelper.StringValueOrPrevEmptyAsNull(cloud.ValueType, types.StringNull())

	if key.IsNull() && value.IsNull() && valueType.IsNull() {
		return types.ObjectNull(albRuleInsertHeaderConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleInsertHeaderConfigAttrTypes(), map[string]attr.Value{
		"key":        key,
		"value":      value,
		"value_type": valueType,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleRedirectConfig converts the cloud answer into the
// redirect_config object. The cloud fills documented placeholder defaults
// (${host}, ${path}, ${port}, ${protocol}, ${query}) for omitted leaves; when
// the matching prior state leaf is null (config omitted) those placeholders
// normalize to null so the state stays consistent with the configuration.
func flattenAlbRuleRedirectConfig(ctx context.Context, cloud *albv20251030.HTTPRedirectInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleRedirectConfigAttrTypes())
	}

	prevHost := types.StringNull()
	prevPath := types.StringNull()
	prevPort := types.StringNull()
	prevProtocol := types.StringNull()
	prevQuery := types.StringNull()
	if !prev.IsNull() && !prev.IsUnknown() {
		var prevCfg AlbRuleRedirectConfigModel
		diags.Append(prev.As(ctx, &prevCfg, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albRuleRedirectConfigAttrTypes())
		}

		prevHost = prevCfg.Host
		prevPath = prevCfg.Path
		prevPort = prevCfg.Port
		prevProtocol = prevCfg.Protocol
		prevQuery = prevCfg.Query
	}

	httpCode := fwHelper.Int64ValueOrNull(cloud.HttpCode)
	host := albRulePlaceholderLeafValue(cloud.Host, albRuleHostPlaceholder, prevHost)
	path := albRulePlaceholderLeafValue(cloud.Path, albRulePathPlaceholder, prevPath)
	port := albRulePlaceholderLeafValue(cloud.Port, albRulePortPlaceholder, prevPort)
	protocol := albRulePlaceholderLeafValue(cloud.Protocol, albRuleProtocolPlaceholder, prevProtocol)
	query := albRulePlaceholderLeafValue(cloud.Query, albRuleQueryPlaceholder, prevQuery)

	if httpCode.IsNull() && host.IsNull() && path.IsNull() && port.IsNull() && protocol.IsNull() && query.IsNull() {
		return types.ObjectNull(albRuleRedirectConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleRedirectConfigAttrTypes(), map[string]attr.Value{
		"http_code": httpCode,
		"host":      host,
		"path":      path,
		"port":      port,
		"protocol":  protocol,
		"query":     query,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleRemoveHeaderConfig converts the cloud answer into the
// remove_header_config object.
func flattenAlbRuleRemoveHeaderConfig(cloud *albv20251030.RemoveHTTPHeaderInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleRemoveHeaderConfigAttrTypes())
	}

	key := fwHelper.StringValueOrPrevEmptyAsNull(cloud.Key, types.StringNull())

	if key.IsNull() {
		return types.ObjectNull(albRuleRemoveHeaderConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleRemoveHeaderConfigAttrTypes(), map[string]attr.Value{
		"key": key,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleRewriteConfig converts the cloud answer into the
// rewrite_config object. The cloud fills documented placeholder defaults
// (${host}, ${path}, ${query}) for omitted leaves; when the matching prior
// state leaf is null (config omitted) those placeholders normalize to null so
// the state stays consistent with the configuration.
func flattenAlbRuleRewriteConfig(ctx context.Context, cloud *albv20251030.HTTPRewriteInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleRewriteConfigAttrTypes())
	}

	prevHost := types.StringNull()
	prevPath := types.StringNull()
	prevQuery := types.StringNull()
	if !prev.IsNull() && !prev.IsUnknown() {
		var prevCfg AlbRuleRewriteConfigModel
		diags.Append(prev.As(ctx, &prevCfg, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albRuleRewriteConfigAttrTypes())
		}

		prevHost = prevCfg.Host
		prevPath = prevCfg.Path
		prevQuery = prevCfg.Query
	}

	host := albRulePlaceholderLeafValue(cloud.Host, albRuleHostPlaceholder, prevHost)
	path := albRulePlaceholderLeafValue(cloud.Path, albRulePathPlaceholder, prevPath)
	query := albRulePlaceholderLeafValue(cloud.Query, albRuleQueryPlaceholder, prevQuery)

	if host.IsNull() && path.IsNull() && query.IsNull() {
		return types.ObjectNull(albRuleRewriteConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleRewriteConfigAttrTypes(), map[string]attr.Value{
		"host":  host,
		"path":  path,
		"query": query,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleTargetGroupStickySession converts the cloud answer into the
// target_group_sticky_session object.
func flattenAlbRuleTargetGroupStickySession(cloud *albv20251030.TargetGroupStickySession, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleTargetGroupStickySessionAttrTypes())
	}

	enabled := fwHelper.BoolValueOrNull(cloud.Enabled)
	timeout := fwHelper.Int64ValueOrNull(cloud.Timeout)

	if enabled.IsNull() && timeout.IsNull() {
		return types.ObjectNull(albRuleTargetGroupStickySessionAttrTypes())
	}

	object, d := types.ObjectValue(albRuleTargetGroupStickySessionAttrTypes(), map[string]attr.Value{
		"enabled": enabled,
		"timeout": timeout,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleTargetGroupTuple converts the cloud answer into the
// target_groups set.
func flattenAlbRuleTargetGroupTuple(ctx context.Context, cloud []*albv20251030.TargetGroupTuple, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return types.SetNull(types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()})
	}

	models := make([]AlbRuleTargetGroupTupleModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbRuleTargetGroupTupleModel{
			TargetGroupId: fwHelper.StringPointerValueOrNull(item.TargetGroupId),
			Weight:        fwHelper.Int64ValueOrNull(item.Weight),
		})
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleTargetGroupTupleAttrTypes()}, models)
	diags.Append(d...)

	return value
}

// flattenAlbRuleTargetGroupConfig converts the cloud answer into the
// target_group_config object.
func flattenAlbRuleTargetGroupConfig(ctx context.Context, cloud *albv20251030.TargetGroupConfig, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleTargetGroupConfigAttrTypes())
	}

	targetGroups := flattenAlbRuleTargetGroupTuple(ctx, cloud.TargetGroups, diags)
	stickySession := flattenAlbRuleTargetGroupStickySession(cloud.TargetGroupStickySession, diags)

	if targetGroups.IsNull() && stickySession.IsNull() {
		return types.ObjectNull(albRuleTargetGroupConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleTargetGroupConfigAttrTypes(), map[string]attr.Value{
		"target_groups":               targetGroups,
		"target_group_sticky_session": stickySession,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleActions converts the cloud answer into the actions set,
// keeping the previous value when the cloud omits the list. Read matches
// prior actions by order so an explicit empty content survives refresh.
func flattenAlbRuleActions(ctx context.Context, cloud []*albv20251030.RuleAction, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	prevByOrder := make(map[int64]AlbRuleActionModel)
	if !prev.IsNull() && !prev.IsUnknown() {
		var prevModels []AlbRuleActionModel
		diags.Append(prev.ElementsAs(ctx, &prevModels, false)...)
		if diags.HasError() {
			return prev
		}

		for _, model := range prevModels {
			if !model.Order.IsNull() && !model.Order.IsUnknown() {
				prevByOrder[model.Order.ValueInt64()] = model
			}
		}
	}

	models := make([]AlbRuleActionModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		prevFixedResponse := types.ObjectNull(albRuleFixedResponseConfigAttrTypes())
		prevRedirect := types.ObjectNull(albRuleRedirectConfigAttrTypes())
		prevRewrite := types.ObjectNull(albRuleRewriteConfigAttrTypes())
		if item.Order != nil {
			if prevAction, ok := prevByOrder[*item.Order]; ok {
				if !prevAction.FixedResponseConfig.IsNull() && !prevAction.FixedResponseConfig.IsUnknown() {
					prevFixedResponse = prevAction.FixedResponseConfig
				}
				if !prevAction.RedirectConfig.IsNull() && !prevAction.RedirectConfig.IsUnknown() {
					prevRedirect = prevAction.RedirectConfig
				}
				if !prevAction.RewriteConfig.IsNull() && !prevAction.RewriteConfig.IsUnknown() {
					prevRewrite = prevAction.RewriteConfig
				}
			}
		}

		models = append(models, AlbRuleActionModel{
			Order:               fwHelper.Int64ValueOrNull(item.Order),
			Type:                fwHelper.StringPointerValueOrNull(item.Type),
			FixedResponseConfig: flattenAlbRuleFixedResponseConfig(ctx, item.FixedResponseConfig, prevFixedResponse, diags),
			InsertHeaderConfig:  flattenAlbRuleInsertHeaderConfig(item.InsertHeaderConfig, diags),
			RedirectConfig:      flattenAlbRuleRedirectConfig(ctx, item.RedirectConfig, prevRedirect, diags),
			RemoveHeaderConfig:  flattenAlbRuleRemoveHeaderConfig(item.RemoveHeaderConfig, diags),
			RewriteConfig:       flattenAlbRuleRewriteConfig(ctx, item.RewriteConfig, prevRewrite, diags),
			TargetGroupConfig:   flattenAlbRuleTargetGroupConfig(ctx, item.TargetGroupConfig, diags),
		})
	}

	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(types.ObjectType{AttrTypes: albRuleActionAttrTypes()})
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleActionAttrTypes()}, models)
	diags.Append(d...)

	return value
}

// flattenAlbRuleHeaderConfig converts the cloud answer into the header_config
// object.
func flattenAlbRuleHeaderConfig(ctx context.Context, cloud *albv20251030.HTTPHeaderInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(albRuleHeaderConfigAttrTypes())
	}

	key := fwHelper.StringValueOrPrevEmptyAsNull(cloud.Key, types.StringNull())
	values := fwHelper.SetFromPointers[string](ctx, types.StringType, cloud.Values, diags)

	if key.IsNull() && values.IsNull() {
		return types.ObjectNull(albRuleHeaderConfigAttrTypes())
	}

	object, d := types.ObjectValue(albRuleHeaderConfigAttrTypes(), map[string]attr.Value{
		"key":    key,
		"values": values,
	})
	diags.Append(d...)

	return object
}

// flattenAlbRuleConditions converts the cloud answer into the conditions set,
// keeping the previous value when the cloud omits the list.
func flattenAlbRuleConditions(ctx context.Context, cloud []*albv20251030.RuleCondition, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbRuleConditionModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		condition := AlbRuleConditionModel{
			Type:              fwHelper.StringPointerValueOrNull(item.Type),
			CookieConfig:      types.SetNull(types.ObjectType{AttrTypes: albRuleCookieAttrTypes()}),
			HeaderConfig:      flattenAlbRuleHeaderConfig(ctx, item.HeaderConfig, diags),
			HostConfig:        fwHelper.SetFromPointers[string](ctx, types.StringType, item.HostConfig, diags),
			MethodConfig:      fwHelper.SetFromPointers[string](ctx, types.StringType, item.MethodConfig, diags),
			PathConfig:        fwHelper.SetFromPointers[string](ctx, types.StringType, item.PathConfig, diags),
			QueryStringConfig: types.SetNull(types.ObjectType{AttrTypes: albRuleQueryStringAttrTypes()}),
			SourceIpConfig:    fwHelper.SetFromPointers[string](ctx, types.StringType, item.SourceIpConfig, diags),
		}

		if item.CookieConfig != nil {
			cookies := make([]AlbRuleCookieModel, 0, len(item.CookieConfig))
			for _, cookie := range item.CookieConfig {
				if cookie == nil {
					continue
				}

				cookies = append(cookies, AlbRuleCookieModel{
					Key:   fwHelper.StringValueOrPrevEmptyAsNull(cookie.Key, types.StringNull()),
					Value: fwHelper.StringValueOrPrevEmptyAsNull(cookie.Value, types.StringNull()),
				})
			}

			cookieSet, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleCookieAttrTypes()}, cookies)
			diags.Append(d...)
			condition.CookieConfig = cookieSet
		}

		if item.QueryStringConfig != nil {
			queries := make([]AlbRuleQueryStringModel, 0, len(item.QueryStringConfig))
			for _, query := range item.QueryStringConfig {
				if query == nil {
					continue
				}

				queries = append(queries, AlbRuleQueryStringModel{
					Key:   fwHelper.StringValueOrPrevEmptyAsNull(query.Key, types.StringNull()),
					Value: fwHelper.StringValueOrPrevEmptyAsNull(query.Value, types.StringNull()),
				})
			}

			querySet, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleQueryStringAttrTypes()}, queries)
			diags.Append(d...)
			condition.QueryStringConfig = querySet
		}

		models = append(models, condition)
	}

	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(types.ObjectType{AttrTypes: albRuleConditionAttrTypes()})
	}

	value, d := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: albRuleConditionAttrTypes()}, models)
	diags.Append(d...)

	return value
}
