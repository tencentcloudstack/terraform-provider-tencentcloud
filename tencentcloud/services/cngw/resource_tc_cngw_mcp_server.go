package cngw

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + server id).
var (
	_ resource.ResourceWithConfigure   = &CngwMcpServerResource{}
	_ resource.ResourceWithImportState = &CngwMcpServerResource{}
)

// NewCngwMcpServerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwMcpServerResource() resource.Resource {
	return &CngwMcpServerResource{}
}

// CngwMcpServerResource implements resource.Resource for
// tencentcloud_cngw_mcp_server.
type CngwMcpServerResource struct {
	fw.ResourceWithConfigure
}

// CngwMcpServerUpstreamTlsConfigModel maps the TLSConfig object.
type CngwMcpServerUpstreamTlsConfigModel struct {
	TlsVerify         types.Bool   `tfsdk:"tls_verify"`
	ClientCertId      types.String `tfsdk:"client_cert_id"`
	UpstreamCaCertIds types.Set    `tfsdk:"upstream_ca_cert_ids"`
}

// CngwMcpServerUpstreamInfoModel maps the UpstreamInfo object.
type CngwMcpServerUpstreamInfoModel struct {
	SourceId        types.String `tfsdk:"source_id"`
	Namespace       types.String `tfsdk:"namespace"`
	MCPServerId     types.String `tfsdk:"mcp_server_id"`
	Protocol        types.String `tfsdk:"protocol"`
	Host            types.String `tfsdk:"host"`
	Port            types.Int64  `tfsdk:"port"`
	ServiceId       types.String `tfsdk:"service_id"`
	ServiceGroup    types.String `tfsdk:"service_group"`
	MCPEndpoint     types.String `tfsdk:"mcp_endpoint"`
	MessageEndpoint types.String `tfsdk:"message_endpoint"`
	TlsConfig       types.Object `tfsdk:"tls_config"`
}

// CngwMcpServerRedisConfigModel maps the RedisConfig object.
type CngwMcpServerRedisConfigModel struct {
	Host          types.String `tfsdk:"host"`
	Port          types.Int64  `tfsdk:"port"`
	Username      types.String `tfsdk:"username"`
	Password      types.String `tfsdk:"password"`
	RedisConfigId types.String `tfsdk:"redis_config_id"`
	Type          types.String `tfsdk:"type"`
}

// CngwMcpServerSessionConfigModel maps the SessionConfig object.
type CngwMcpServerSessionConfigModel struct {
	SessionStorage types.String `tfsdk:"session_storage"`
	RedisConfig    types.Object `tfsdk:"redis_config"`
}

// CngwMcpServerHealthCheckModel maps the HealthCheck object.
type CngwMcpServerHealthCheckModel struct {
	HealthCheckType             types.String `tfsdk:"health_check_type"`
	HealthCheckIntervalSecond   types.Int64  `tfsdk:"health_check_interval_second"`
	HealthCheckTimeout          types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckFailThreshold    types.Int64  `tfsdk:"health_check_fail_threshold"`
	HealthCheckRecoverThreshold types.Int64  `tfsdk:"health_check_recover_threshold"`
	HealthCheckPath             types.String `tfsdk:"health_check_path"`
	HealthCheckMethod           types.String `tfsdk:"health_check_method"`
	HealthyHttpStatusRanges     types.Set    `tfsdk:"healthy_http_status_ranges"`
	HealthyHttpStatuses         types.Set    `tfsdk:"healthy_http_statuses"`
	HealthyStatusMode           types.String `tfsdk:"healthy_status_mode"`
}

// CngwMcpServerLogConfigModel maps the LogConfig object.
type CngwMcpServerLogConfigModel struct {
	EnableRequestLogPayloads           types.Bool   `tfsdk:"enable_request_log_payloads"`
	EnableResponseLogPayloads          types.Bool   `tfsdk:"enable_response_log_payloads"`
	RequestLogPayloadMaxSize           types.Int64  `tfsdk:"request_log_payload_max_size"`
	ResponseLogPayloadMaxSize          types.Int64  `tfsdk:"response_log_payload_max_size"`
	RequestLogPayloadMode              types.String `tfsdk:"request_log_payload_mode"`
	ResponseLogPayloadMode             types.String `tfsdk:"response_log_payload_mode"`
	RequestLogPayloadTruncationPolicy  types.String `tfsdk:"request_log_payload_truncation_policy"`
	ResponseLogPayloadTruncationPolicy types.String `tfsdk:"response_log_payload_truncation_policy"`
}

// CngwMcpServerParamRewriteHeaderModel maps one Headers element.
type CngwMcpServerParamRewriteHeaderModel struct {
	Operate types.String `tfsdk:"operate"`
	Key     types.String `tfsdk:"key"`
	Value   types.String `tfsdk:"value"`
}

// CngwMcpServerParamRewriteRequestModel maps the Request rewrite configuration.
type CngwMcpServerParamRewriteRequestModel struct {
	Headers types.List `tfsdk:"headers"`
}

// CngwMcpServerParamRewriteConfigModel maps the ParamRewriteConfig object.
type CngwMcpServerParamRewriteConfigModel struct {
	Enable  types.Bool   `tfsdk:"enable"`
	Request types.Object `tfsdk:"request"`
}

// CngwMcpServerMappingConfigModel maps the MappingConfig object.
type CngwMcpServerMappingConfigModel struct {
	Mode       types.String `tfsdk:"mode"`
	SourceId   types.String `tfsdk:"source_id"`
	Database   types.String `tfsdk:"database"`
	SourceName types.String `tfsdk:"source_name"`
}

// CngwMcpServerResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CngwMcpServerResourceModel struct {
	Id                  types.String `tfsdk:"id"`
	GatewayId           types.String `tfsdk:"gateway_id"`
	ServerId            types.String `tfsdk:"server_id"`
	Name                types.String `tfsdk:"name"`
	DisplayName         types.String `tfsdk:"display_name"`
	ServerType          types.String `tfsdk:"server_type"`
	Transport           types.String `tfsdk:"transport"`
	UpstreamType        types.String `tfsdk:"upstream_type"`
	UpstreamInfo        types.Object `tfsdk:"upstream_info"`
	SessionConfig       types.Object `tfsdk:"session_config"`
	Timeout             types.Int64  `tfsdk:"timeout"`
	RetryCount          types.Int64  `tfsdk:"retry_count"`
	Description         types.String `tfsdk:"description"`
	EnableHealthCheck   types.Bool   `tfsdk:"enable_health_check"`
	HealthCheck         types.Object `tfsdk:"health_check"`
	PreserveHost        types.Bool   `tfsdk:"preserve_host"`
	LogConfig           types.Object `tfsdk:"log_config"`
	ParamRewriteConfig  types.Object `tfsdk:"param_rewrite_config"`
	ResponseContentType types.String `tfsdk:"response_content_type"`
	MappingConfig       types.Object `tfsdk:"mapping_config"`
}

func (r *CngwMcpServerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_mcp_server"
}

func (r *CngwMcpServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW MCP server.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + server id),
			// both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<ServerId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The gateway id addresses every API (create / describe / modify /
			// delete) and none of the update APIs accepts a new gateway, so a
			// change forces recreation.
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"server_id": schema.StringAttribute{
				Computed:    true,
				Description: "Service id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "Display name.",
			},
			"server_type": schema.StringAttribute{
				Required:    true,
				Description: "MCP service type. Enumeration values: MCP: MCP; Rest2MCP: Rest2MCP; Database: Database.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"transport": schema.StringAttribute{
				Required:    true,
				Description: "Transport protocol: StreamableHttp or SSE. Enumeration values: StreamableHttp: Streamable HTTP; SSE: Server-Sent Events.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"upstream_type": schema.StringAttribute{
				Required:    true,
				Description: "Backend type. Enumeration values: MCPRegistry: MCP registry; Registry: Common registry; HostIP: Domain name or ip; VirtualMCPServer: Virtual MCP server; DNS: Private domain name; Kubernetes: Kubernetes service; Database: Database.",
			},
			"upstream_info": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerUpstreamInfoAttributes,
				Description: "Registry source information.",
			},
			"session_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerSessionConfigAttributes,
				Description: "Session configuration.",
			},
			"timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Timeout period, in milliseconds. Maximum value: 60000.",
			},
			"retry_count": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Number of retries. Maximum value: 3.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description.",
			},
			"enable_health_check": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable health check.",
			},
			"health_check": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerHealthCheckAttributes,
				Description: "Health check configuration.",
			},
			"preserve_host": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable the feature of retaining the original Host.",
			},
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerLogConfigAttributes,
				Description: "Log collection configuration.",
			},
			"param_rewrite_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerParamRewriteConfigAttributes,
				Description: "Service-level parameter rewriting rule.",
			},
			"response_content_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Response format of the Rest2MCP service. Enumeration values: text/event-stream: Streaming transmission; application/json: json format.",
			},
			"mapping_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwMcpServerMappingConfigAttributes,
				Description: "Database mapping configuration.",
			},
		},
	}
}

// cngwMcpServerUpstreamTlsConfigAttributes declares the schema of TLSConfig.
var cngwMcpServerUpstreamTlsConfigAttributes = map[string]schema.Attribute{
	"tls_verify": schema.BoolAttribute{
		Optional:    true,
		Description: "Indicates whether to verify the upstream server certificate. Default value: false.",
	},
	"client_cert_id": schema.StringAttribute{
		Optional:    true,
		Description: "Client certificate ID (for mTLS).",
	},
	"upstream_ca_cert_ids": schema.SetAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: "List of trusted CA certificate IDs.",
	},
}

// cngwMcpServerUpstreamInfoAttributes declares the schema of UpstreamInfo.
var cngwMcpServerUpstreamInfoAttributes = map[string]schema.Attribute{
	"source_id": schema.StringAttribute{
		Optional:    true,
		Description: "Registry source ID.",
	},
	"namespace": schema.StringAttribute{
		Optional:    true,
		Description: "Namespace.",
	},
	"mcp_server_id": schema.StringAttribute{
		Optional:    true,
		Description: "MCP service id.",
	},
	"protocol": schema.StringAttribute{
		Optional:    true,
		Description: "Protocol. This parameter is required when UpstreamType is Registry.; http; https.",
	},
	"host": schema.StringAttribute{
		Optional:    true,
		Description: "Domain name or ip.",
	},
	"port": schema.Int64Attribute{
		Optional:    true,
		Description: "Port.",
	},
	"service_id": schema.StringAttribute{
		Optional:    true,
		Description: "Service id.",
	},
	"service_group": schema.StringAttribute{
		Optional:    true,
		Description: "Service group.",
	},
	"mcp_endpoint": schema.StringAttribute{
		Optional:    true,
		Description: "Endpoint provided by MCP to clients.",
	},
	"message_endpoint": schema.StringAttribute{
		Optional:    true,
		Description: "message endpoint path. Configured when the protocol is SSE.",
	},
	"tls_config": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  cngwMcpServerUpstreamTlsConfigAttributes,
		Description: "TLS authentication configuration.",
	},
}

// cngwMcpServerRedisConfigAttributes declares the schema of RedisConfig.
var cngwMcpServerRedisConfigAttributes = map[string]schema.Attribute{
	"host": schema.StringAttribute{
		Optional:    true,
		Description: "Domain name or ip.",
	},
	"port": schema.Int64Attribute{
		Optional:    true,
		Description: "Port.",
	},
	"username": schema.StringAttribute{
		Optional:    true,
		Description: "Username.",
	},
	"password": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Password.",
	},
	"redis_config_id": schema.StringAttribute{
		Optional:    true,
		Description: "Redis configuration ID.",
	},
	"type": schema.StringAttribute{
		Optional:    true,
		Description: "Redis deployment type, such as standalone or cluster.",
	},
}

// cngwMcpServerSessionConfigAttributes declares the schema of SessionConfig.
var cngwMcpServerSessionConfigAttributes = map[string]schema.Attribute{
	"session_storage": schema.StringAttribute{
		Optional:    true,
		Description: "Session storage type. Valid values: memory: memory; redis: redis.",
	},
	"redis_config": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  cngwMcpServerRedisConfigAttributes,
		Description: "Redis configuration.",
	},
}

// cngwMcpServerHealthCheckAttributes declares the schema of HealthCheck.
var cngwMcpServerHealthCheckAttributes = map[string]schema.Attribute{
	"health_check_type": schema.StringAttribute{
		Required:    true,
		Description: "Health check type. Valid values: MCP: Standard MCP.; HTTP: HTTP.",
	},
	"health_check_interval_second": schema.Int64Attribute{
		Required:    true,
		Description: "Health check interval.",
	},
	"health_check_timeout": schema.Int64Attribute{
		Required:    true,
		Description: "Health check timeout period.",
	},
	"health_check_fail_threshold": schema.Int64Attribute{
		Required:    true,
		Description: "Failure threshold for health checks.",
	},
	"health_check_recover_threshold": schema.Int64Attribute{
		Required:    true,
		Description: "Recovery threshold for health checks.",
	},
	"health_check_path": schema.StringAttribute{
		Optional:    true,
		Description: "Health check path.",
	},
	"health_check_method": schema.StringAttribute{
		Optional:    true,
		Description: "Health check method.",
	},
	"healthy_http_status_ranges": schema.SetAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: "Custom status code range for health checks. Format of each item: ^\\d{3}-\\d{3}$. 200 <= start <= end <= 599. Up to 10 items.",
	},
	"healthy_http_statuses": schema.SetAttribute{
		Optional:    true,
		ElementType: types.Int64Type,
		Description: "Custom status code array for health checks. 200 <= code <= 599. Up to 20 items.",
	},
	"healthy_status_mode": schema.StringAttribute{
		Optional:    true,
		Description: "Status code mode. Enumeration values: default: Built-in default determination (2xx). Non-empty sets are not accepted.; custom: Custom set. An empty set means no match. If not passed, the existing value is retained.",
	},
}

// cngwMcpServerLogConfigAttributes declares the schema of LogConfig.
var cngwMcpServerLogConfigAttributes = map[string]schema.Attribute{
	"enable_request_log_payloads": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable request payload logging.",
	},
	"enable_response_log_payloads": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable response payload logging.",
	},
	"request_log_payload_max_size": schema.Int64Attribute{
		Optional:    true,
		Description: "Maximum bytes of the request body to be logged. Value range: [512, 1048576]. It is required when EnableRequestLogPayloads is set to true.",
	},
	"response_log_payload_max_size": schema.Int64Attribute{
		Optional:    true,
		Description: "Maximum bytes of the response body to be logged. Value range: [512, 1048576]. It is required when EnableResponseLogPayloads is set to true.",
	},
	"request_log_payload_mode": schema.StringAttribute{
		Optional:    true,
		Description: "Request payload access log output mode. Valid values: raw: The body in the access log records the original client request.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.",
	},
	"response_log_payload_mode": schema.StringAttribute{
		Optional:    true,
		Description: "Upstream original payload access log output mode. Valid values: raw: The body in the access log records the original upstream response from the client.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.",
	},
	"request_log_payload_truncation_policy": schema.StringAttribute{
		Optional:    true,
		Description: "Request Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.",
	},
	"response_log_payload_truncation_policy": schema.StringAttribute{
		Optional:    true,
		Description: "Response Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.",
	},
}

// cngwMcpServerParamRewriteHeaderAttributes declares the schema of one
// Headers element.
var cngwMcpServerParamRewriteHeaderAttributes = map[string]schema.Attribute{
	"operate": schema.StringAttribute{
		Required:    true,
		Description: "Operation method.",
	},
	"key": schema.StringAttribute{
		Required:    true,
		Description: "Key.",
	},
	"value": schema.StringAttribute{
		Optional:    true,
		Description: "Value.",
	},
}

// cngwMcpServerParamRewriteRequestAttributes declares the schema of Request.
var cngwMcpServerParamRewriteRequestAttributes = map[string]schema.Attribute{
	"headers": schema.ListNestedAttribute{
		Optional: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: cngwMcpServerParamRewriteHeaderAttributes,
		},
		Description: "Header rewriting rule.",
	},
}

// cngwMcpServerParamRewriteConfigAttributes declares the schema of
// ParamRewriteConfig.
var cngwMcpServerParamRewriteConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable service-level parameter rewriting.",
	},
	"request": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  cngwMcpServerParamRewriteRequestAttributes,
		Description: "Service-level request parameter rewriting configuration.",
	},
}

// cngwMcpServerMappingConfigAttributes declares the schema of MappingConfig.
var cngwMcpServerMappingConfigAttributes = map[string]schema.Attribute{
	"mode": schema.StringAttribute{
		Optional:    true,
		Description: "Mapping mode. Enumeration values: table: table-level; database: database-level.",
	},
	"source_id": schema.StringAttribute{
		Optional:    true,
		Description: "Database service source ID.",
	},
	"database": schema.StringAttribute{
		Optional:    true,
		Description: "Bound database name.",
	},
	"source_name": schema.StringAttribute{
		Optional:    true,
		Description: "Source display name.",
	},
}

// cngwMcpServerUpstreamTlsConfigAttrTypes mirrors the TLSConfig element type.
func cngwMcpServerUpstreamTlsConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tls_verify":           types.BoolType,
		"client_cert_id":       types.StringType,
		"upstream_ca_cert_ids": types.SetType{ElemType: types.StringType},
	}
}

// cngwMcpServerUpstreamInfoAttrTypes mirrors the UpstreamInfo element type.
func cngwMcpServerUpstreamInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"source_id":        types.StringType,
		"namespace":        types.StringType,
		"mcp_server_id":    types.StringType,
		"protocol":         types.StringType,
		"host":             types.StringType,
		"port":             types.Int64Type,
		"service_id":       types.StringType,
		"service_group":    types.StringType,
		"mcp_endpoint":     types.StringType,
		"message_endpoint": types.StringType,
		"tls_config":       types.ObjectType{AttrTypes: cngwMcpServerUpstreamTlsConfigAttrTypes()},
	}
}

// cngwMcpServerRedisConfigAttrTypes mirrors the RedisConfig element type.
func cngwMcpServerRedisConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host":            types.StringType,
		"port":            types.Int64Type,
		"username":        types.StringType,
		"password":        types.StringType,
		"redis_config_id": types.StringType,
		"type":            types.StringType,
	}
}

// cngwMcpServerSessionConfigAttrTypes mirrors the SessionConfig element type.
func cngwMcpServerSessionConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"session_storage": types.StringType,
		"redis_config":    types.ObjectType{AttrTypes: cngwMcpServerRedisConfigAttrTypes()},
	}
}

// cngwMcpServerHealthCheckAttrTypes mirrors the HealthCheck element type.
func cngwMcpServerHealthCheckAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"health_check_type":              types.StringType,
		"health_check_interval_second":   types.Int64Type,
		"health_check_timeout":           types.Int64Type,
		"health_check_fail_threshold":    types.Int64Type,
		"health_check_recover_threshold": types.Int64Type,
		"health_check_path":              types.StringType,
		"health_check_method":            types.StringType,
		"healthy_http_status_ranges":     types.SetType{ElemType: types.StringType},
		"healthy_http_statuses":          types.SetType{ElemType: types.Int64Type},
		"healthy_status_mode":            types.StringType,
	}
}

// cngwMcpServerLogConfigAttrTypes mirrors the LogConfig element type.
func cngwMcpServerLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_request_log_payloads":            types.BoolType,
		"enable_response_log_payloads":           types.BoolType,
		"request_log_payload_max_size":           types.Int64Type,
		"response_log_payload_max_size":          types.Int64Type,
		"request_log_payload_mode":               types.StringType,
		"response_log_payload_mode":              types.StringType,
		"request_log_payload_truncation_policy":  types.StringType,
		"response_log_payload_truncation_policy": types.StringType,
	}
}

// cngwMcpServerParamRewriteHeaderAttrType is the framework type of one
// Headers element.
func cngwMcpServerParamRewriteHeaderAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"operate": types.StringType,
		"key":     types.StringType,
		"value":   types.StringType,
	}}
}

// cngwMcpServerParamRewriteRequestAttrTypes mirrors the Request element type.
func cngwMcpServerParamRewriteRequestAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"headers": types.ListType{ElemType: cngwMcpServerParamRewriteHeaderAttrType()},
	}
}

// cngwMcpServerParamRewriteConfigAttrTypes mirrors the ParamRewriteConfig
// element type.
func cngwMcpServerParamRewriteConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":  types.BoolType,
		"request": types.ObjectType{AttrTypes: cngwMcpServerParamRewriteRequestAttrTypes()},
	}
}

// cngwMcpServerMappingConfigAttrTypes mirrors the MappingConfig element type.
func cngwMcpServerMappingConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":        types.StringType,
		"source_id":   types.StringType,
		"database":    types.StringType,
		"source_name": types.StringType,
	}
}

// Create handles `terraform apply` for new resources.
func (r *CngwMcpServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwMcpServerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewCreateCloudNativeAPIGatewayMCPServerRequest()
	createCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	createCloudNativeAPIGatewayMCPServerRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewayMCPServerRequest.DisplayName = fwHelper.StringPointerFromValue(plan.DisplayName)
	createCloudNativeAPIGatewayMCPServerRequest.ServerType = fwHelper.StringPointerFromValue(plan.ServerType)
	createCloudNativeAPIGatewayMCPServerRequest.Transport = fwHelper.StringPointerFromValue(plan.Transport)
	createCloudNativeAPIGatewayMCPServerRequest.UpstreamType = fwHelper.StringPointerFromValue(plan.UpstreamType)
	createCloudNativeAPIGatewayMCPServerRequest.UpstreamInfo = expandCngwMcpServerUpstreamInfo(ctx, plan.UpstreamInfo, &resp.Diagnostics)
	createCloudNativeAPIGatewayMCPServerRequest.SessionConfig = expandCngwMcpServerSessionConfig(ctx, plan.SessionConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayMCPServerRequest.Timeout = fwHelper.Uint64PointerFromValue(plan.Timeout)
	createCloudNativeAPIGatewayMCPServerRequest.RetryCount = fwHelper.Uint64PointerFromValue(plan.RetryCount)
	createCloudNativeAPIGatewayMCPServerRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewayMCPServerRequest.EnableHealthCheck = fwHelper.BoolPointerFromValue(plan.EnableHealthCheck)
	createCloudNativeAPIGatewayMCPServerRequest.HealthCheck = expandCngwMcpServerHealthCheck(ctx, plan.HealthCheck, &resp.Diagnostics)
	createCloudNativeAPIGatewayMCPServerRequest.PreserveHost = fwHelper.BoolPointerFromValue(plan.PreserveHost)
	createCloudNativeAPIGatewayMCPServerRequest.LogConfig = expandCngwMcpServerLogConfig(ctx, plan.LogConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayMCPServerRequest.ParamRewriteConfig = expandCngwMcpServerParamRewriteConfig(ctx, plan.ParamRewriteConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayMCPServerRequest.ResponseContentType = fwHelper.StringPointerFromValue(plan.ResponseContentType)
	createCloudNativeAPIGatewayMCPServerRequest.MappingConfig = expandCngwMcpServerMappingConfig(ctx, plan.MappingConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	serverId, err := service.CreateCloudNativeAPIGatewayMCPServer(ctx, createCloudNativeAPIGatewayMCPServerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW MCP server",
			fmt.Sprintf("CreateCloudNativeAPIGatewayMCPServer failed: %v", err),
		)

		return
	}

	if serverId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW MCP server",
			"CreateCloudNativeAPIGatewayMCPServer returned an empty server id.",
		)

		return
	}

	// Every addressing API needs both the gateway id and the server id, so the
	// composite id carries both: <GatewayId>#<ServerId>. The gateway id is a
	// Required attribute, so the plan always holds a known value here.
	plan.Id = types.StringValue(cngwMcpServerIdFormat(plan.GatewayId.ValueString(), serverId))
	plan.ServerId = types.StringValue(serverId)

	planned := plan
	normalizeCngwMcpServerComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerRequest()
	describeCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewayMCPServerRequest.ServerId = fwHelper.String(serverId)

	item, err := service.DescribeCloudNativeAPIGatewayMCPServer(ctx, describeCloudNativeAPIGatewayMCPServerRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP server after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW MCP server not readable after create",
			fmt.Sprintf("MCP server %s was created but cannot be read back", serverId),
		)

		return
	}

	applyCngwMcpServerReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwMcpServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwMcpServerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, serverId, err := cngwMcpServerIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerRequest()
	describeCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerRequest.ServerId = fwHelper.String(serverId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGatewayMCPServer(ctx, describeCloudNativeAPIGatewayMCPServerRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP server", err.Error())
		return
	}

	// DescribeCloudNativeAPIGatewayMCPServer is an exact lookup: a nil Result
	// means the MCP server no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW MCP server %s not found, removing from state.", serverId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ServerId = types.StringValue(serverId)
	resp.Diagnostics.Append(refreshCngwMcpServerModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwMcpServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwMcpServerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwMcpServerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, serverId, err := cngwMcpServerIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	if cngwMcpServerChanged(plan, state) {
		modifyCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayMCPServerRequest()
		modifyCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayMCPServerRequest.ServerId = fwHelper.String(serverId)
		modifyCloudNativeAPIGatewayMCPServerRequest.DisplayName = fwHelper.StringPointerFromValue(plan.DisplayName)
		modifyCloudNativeAPIGatewayMCPServerRequest.UpstreamType = fwHelper.StringPointerFromValue(plan.UpstreamType)
		modifyCloudNativeAPIGatewayMCPServerRequest.UpstreamInfo = expandCngwMcpServerUpstreamInfo(ctx, plan.UpstreamInfo, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayMCPServerRequest.SessionConfig = expandCngwMcpServerSessionConfig(ctx, plan.SessionConfig, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayMCPServerRequest.Timeout = fwHelper.Uint64PointerFromValue(plan.Timeout)
		modifyCloudNativeAPIGatewayMCPServerRequest.RetryCount = fwHelper.Uint64PointerFromValue(plan.RetryCount)
		modifyCloudNativeAPIGatewayMCPServerRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		modifyCloudNativeAPIGatewayMCPServerRequest.EnableHealthCheck = fwHelper.BoolPointerFromValue(plan.EnableHealthCheck)
		modifyCloudNativeAPIGatewayMCPServerRequest.HealthCheck = expandCngwMcpServerHealthCheck(ctx, plan.HealthCheck, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayMCPServerRequest.PreserveHost = fwHelper.BoolPointerFromValue(plan.PreserveHost)
		modifyCloudNativeAPIGatewayMCPServerRequest.LogConfig = expandCngwMcpServerLogConfig(ctx, plan.LogConfig, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayMCPServerRequest.ParamRewriteConfig = expandCngwMcpServerParamRewriteConfig(ctx, plan.ParamRewriteConfig, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayMCPServerRequest.ResponseContentType = fwHelper.StringPointerFromValue(plan.ResponseContentType)
		modifyCloudNativeAPIGatewayMCPServerRequest.MappingConfig = expandCngwMcpServerMappingConfig(ctx, plan.MappingConfig, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyCloudNativeAPIGatewayMCPServer(ctx, modifyCloudNativeAPIGatewayMCPServerRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW MCP server",
				fmt.Sprintf("ModifyCloudNativeAPIGatewayMCPServer failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayMCPServerRequest()
	describeCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayMCPServerRequest.ServerId = fwHelper.String(serverId)

	item, err := service.DescribeCloudNativeAPIGatewayMCPServer(ctx, describeCloudNativeAPIGatewayMCPServerRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW MCP server after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW MCP server not readable after update",
			fmt.Sprintf("MCP server %s was updated but cannot be read back", serverId),
		)

		return
	}

	plan.Id = state.Id
	plan.ServerId = types.StringValue(serverId)
	plan.GatewayId = types.StringValue(gatewayId)
	applyCngwMcpServerReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwMcpServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwMcpServerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, serverId, err := cngwMcpServerIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteCloudNativeAPIGatewayMCPServerRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewayMCPServerRequest()
	deleteCloudNativeAPIGatewayMCPServerRequest.GatewayId = fwHelper.String(gatewayId)
	deleteCloudNativeAPIGatewayMCPServerRequest.ServerId = fwHelper.String(serverId)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGatewayMCPServer(ctx, deleteCloudNativeAPIGatewayMCPServerRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW MCP server",
			fmt.Sprintf("DeleteCloudNativeAPIGatewayMCPServer failed: %v", err),
		)

		return
	}
}

// cngwMcpServerIdFormat joins the two values every addressing API
// (describe / modify / delete) requires into the composite resource id. The
// order is <GatewayId>#<ServerId>: the gateway is the parent of the server.
func cngwMcpServerIdFormat(gatewayId, serverId string) string {
	return fwHelper.IdFormat(gatewayId, serverId)
}

// cngwMcpServerIdParse splits the composite resource id back into the two
// values the addressing APIs require.
func cngwMcpServerIdParse(id string) (gatewayId string, serverId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	serverId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#server_id`, setting both segments.
func (r *CngwMcpServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, serverId, err := cngwMcpServerIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW MCP server id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ServerId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_id"), serverId)...)
}

// cngwMcpServerChanged reports whether any attribute the modify API covers
// differs between the plan and the state. An unknown planned value is not a
// change: the framework marks a config-omitted Optional+Computed attribute
// unknown whenever the plan changes.
func cngwMcpServerChanged(plan, state CngwMcpServerResourceModel) bool {
	if cngwMcpServerStringChanged(plan.DisplayName, state.DisplayName) ||
		cngwMcpServerStringChanged(plan.UpstreamType, state.UpstreamType) {
		return true
	}

	return cngwMcpServerOptionalChanged(plan, state)
}

// cngwMcpServerOptionalChanged covers the optional attributes the modify API
// accepts.
func cngwMcpServerOptionalChanged(plan, state CngwMcpServerResourceModel) bool {
	return cngwMcpServerObjectChanged(plan.UpstreamInfo, state.UpstreamInfo) ||
		cngwMcpServerObjectChanged(plan.SessionConfig, state.SessionConfig) ||
		cngwMcpServerInt64Changed(plan.Timeout, state.Timeout) ||
		cngwMcpServerInt64Changed(plan.RetryCount, state.RetryCount) ||
		cngwMcpServerStringChanged(plan.Description, state.Description) ||
		cngwMcpServerBoolChanged(plan.EnableHealthCheck, state.EnableHealthCheck) ||
		cngwMcpServerObjectChanged(plan.HealthCheck, state.HealthCheck) ||
		cngwMcpServerBoolChanged(plan.PreserveHost, state.PreserveHost) ||
		cngwMcpServerObjectChanged(plan.LogConfig, state.LogConfig) ||
		cngwMcpServerObjectChanged(plan.ParamRewriteConfig, state.ParamRewriteConfig) ||
		cngwMcpServerStringChanged(plan.ResponseContentType, state.ResponseContentType) ||
		cngwMcpServerObjectChanged(plan.MappingConfig, state.MappingConfig)
}

// cngwMcpServerStringChanged reports whether a string attribute has a KNOWN
// plan value that differs from the state.
func cngwMcpServerStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwMcpServerInt64Changed is cngwMcpServerStringChanged for int64.
func cngwMcpServerInt64Changed(plan, state types.Int64) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwMcpServerBoolChanged is cngwMcpServerStringChanged for bool.
func cngwMcpServerBoolChanged(plan, state types.Bool) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwMcpServerObjectChanged is cngwMcpServerStringChanged for nested objects.
func cngwMcpServerObjectChanged(plan, state types.Object) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// refreshCngwMcpServerModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded, drift becomes visible. It
// is never called from the apply path.
func refreshCngwMcpServerModel(ctx context.Context, m *CngwMcpServerResourceModel, item *cngwv20230418.AIGWMCPServer) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.DisplayName = fwHelper.StringValueOrPrev(item.DisplayName, m.DisplayName)
	m.ServerType = fwHelper.StringValueOrPrev(item.ServerType, m.ServerType)
	m.Transport = fwHelper.StringValueOrPrev(item.Transport, m.Transport)
	m.UpstreamType = fwHelper.StringValueOrPrev(item.UpstreamType, m.UpstreamType)
	m.UpstreamInfo = flattenCngwMcpServerUpstreamInfo(ctx, item.UpstreamInfo, m.UpstreamInfo, &diags)
	m.SessionConfig = flattenCngwMcpServerSessionConfig(ctx, item.SessionConfig, m.SessionConfig, &diags)
	m.Timeout = fwHelper.Int64ValueFromUintOrPrev(item.Timeout, m.Timeout)
	m.RetryCount = fwHelper.Int64ValueFromUintOrPrev(item.RetryCount, m.RetryCount)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.EnableHealthCheck = fwHelper.BoolValueOrPrev(item.EnableHealthCheck, m.EnableHealthCheck)
	m.HealthCheck = flattenCngwMcpServerHealthCheck(ctx, item.HealthCheck, m.HealthCheck, &diags)
	m.PreserveHost = fwHelper.BoolValueOrPrev(item.PreserveHost, m.PreserveHost)
	m.LogConfig = flattenCngwMcpServerLogConfig(ctx, item.LogConfig, m.LogConfig, &diags)
	m.ParamRewriteConfig = flattenCngwMcpServerParamRewriteConfig(ctx, item.ParamRewriteConfig, m.ParamRewriteConfig, &diags)
	m.ResponseContentType = fwHelper.StringValueOrPrev(item.ResponseContentType, m.ResponseContentType)
	m.MappingConfig = flattenCngwMcpServerMappingConfig(ctx, item.MappingConfig, m.MappingConfig, &diags)

	return diags
}

// applyCngwMcpServerReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a KNOWN planned value stays verbatim, and an
// UNKNOWN planned value adopts the cloud value.
func applyCngwMcpServerReadBack(ctx context.Context, m *CngwMcpServerResourceModel, item *cngwv20230418.AIGWMCPServer, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Name.IsUnknown() {
		m.Name = fwHelper.StringPointerValueOrNull(item.Name)
	}

	if m.DisplayName.IsUnknown() {
		m.DisplayName = fwHelper.StringPointerValueOrNull(item.DisplayName)
	}

	if m.ServerType.IsUnknown() {
		m.ServerType = fwHelper.StringPointerValueOrNull(item.ServerType)
	}

	if m.Transport.IsUnknown() {
		m.Transport = fwHelper.StringPointerValueOrNull(item.Transport)
	}

	if m.UpstreamType.IsUnknown() {
		m.UpstreamType = fwHelper.StringPointerValueOrNull(item.UpstreamType)
	}

	if m.UpstreamInfo.IsUnknown() {
		m.UpstreamInfo = flattenCngwMcpServerUpstreamInfo(ctx, item.UpstreamInfo, types.ObjectNull(cngwMcpServerUpstreamInfoAttrTypes()), diags)
	}

	if m.SessionConfig.IsUnknown() {
		m.SessionConfig = flattenCngwMcpServerSessionConfig(ctx, item.SessionConfig, types.ObjectNull(cngwMcpServerSessionConfigAttrTypes()), diags)
	}

	if m.Timeout.IsUnknown() {
		m.Timeout = fwHelper.Int64ValueFromUint(item.Timeout)
	}

	if m.RetryCount.IsUnknown() {
		m.RetryCount = fwHelper.Int64ValueFromUint(item.RetryCount)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.EnableHealthCheck.IsUnknown() {
		m.EnableHealthCheck = fwHelper.BoolValueOrNull(item.EnableHealthCheck)
	}

	if m.HealthCheck.IsUnknown() {
		m.HealthCheck = flattenCngwMcpServerHealthCheck(ctx, item.HealthCheck, types.ObjectNull(cngwMcpServerHealthCheckAttrTypes()), diags)
	}

	if m.PreserveHost.IsUnknown() {
		m.PreserveHost = fwHelper.BoolValueOrNull(item.PreserveHost)
	}

	if m.LogConfig.IsUnknown() {
		m.LogConfig = flattenCngwMcpServerLogConfig(ctx, item.LogConfig, types.ObjectNull(cngwMcpServerLogConfigAttrTypes()), diags)
	}

	if m.ParamRewriteConfig.IsUnknown() {
		m.ParamRewriteConfig = flattenCngwMcpServerParamRewriteConfig(ctx, item.ParamRewriteConfig, types.ObjectNull(cngwMcpServerParamRewriteConfigAttrTypes()), diags)
	}

	if m.ResponseContentType.IsUnknown() {
		m.ResponseContentType = fwHelper.StringPointerValueOrNull(item.ResponseContentType)
	}

	if m.MappingConfig.IsUnknown() {
		m.MappingConfig = flattenCngwMcpServerMappingConfig(ctx, item.MappingConfig, types.ObjectNull(cngwMcpServerMappingConfigAttrTypes()), diags)
	}
}

// normalizeCngwMcpServerComputedUnknowns rewrites unknown attributes to typed
// nulls so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeCngwMcpServerComputedUnknowns(m *CngwMcpServerResourceModel) {
	if m.UpstreamInfo.IsUnknown() {
		m.UpstreamInfo = types.ObjectNull(cngwMcpServerUpstreamInfoAttrTypes())
	}

	if m.SessionConfig.IsUnknown() {
		m.SessionConfig = types.ObjectNull(cngwMcpServerSessionConfigAttrTypes())
	}

	if m.Timeout.IsUnknown() {
		m.Timeout = types.Int64Null()
	}

	if m.RetryCount.IsUnknown() {
		m.RetryCount = types.Int64Null()
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.EnableHealthCheck.IsUnknown() {
		m.EnableHealthCheck = types.BoolNull()
	}

	if m.HealthCheck.IsUnknown() {
		m.HealthCheck = types.ObjectNull(cngwMcpServerHealthCheckAttrTypes())
	}

	if m.PreserveHost.IsUnknown() {
		m.PreserveHost = types.BoolNull()
	}

	if m.LogConfig.IsUnknown() {
		m.LogConfig = types.ObjectNull(cngwMcpServerLogConfigAttrTypes())
	}

	if m.ParamRewriteConfig.IsUnknown() {
		m.ParamRewriteConfig = types.ObjectNull(cngwMcpServerParamRewriteConfigAttrTypes())
	}

	if m.ResponseContentType.IsUnknown() {
		m.ResponseContentType = types.StringNull()
	}

	if m.MappingConfig.IsUnknown() {
		m.MappingConfig = types.ObjectNull(cngwMcpServerMappingConfigAttrTypes())
	}
}

// expandCngwMcpServerUpstreamInfo converts upstream_info into the SDK
// structure.
func expandCngwMcpServerUpstreamInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWMCPUpstreamInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerUpstreamInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWMCPUpstreamInfo{
		SourceId:        fwHelper.StringPointerFromValue(model.SourceId),
		Namespace:       fwHelper.StringPointerFromValue(model.Namespace),
		MCPServerId:     fwHelper.StringPointerFromValue(model.MCPServerId),
		Protocol:        fwHelper.StringPointerFromValue(model.Protocol),
		Host:            fwHelper.StringPointerFromValue(model.Host),
		Port:            fwHelper.Uint64PointerFromValue(model.Port),
		ServiceId:       fwHelper.StringPointerFromValue(model.ServiceId),
		ServiceGroup:    fwHelper.StringPointerFromValue(model.ServiceGroup),
		MCPEndpoint:     fwHelper.StringPointerFromValue(model.MCPEndpoint),
		MessageEndpoint: fwHelper.StringPointerFromValue(model.MessageEndpoint),
		TLSConfig:       expandCngwMcpServerUpstreamTlsConfig(ctx, model.TlsConfig, diags),
	}
}

// flattenCngwMcpServerUpstreamInfo converts the cloud UpstreamInfo into the
// model object.
func flattenCngwMcpServerUpstreamInfo(ctx context.Context, cloud *cngwv20230418.AIGWMCPUpstreamInfoDetail, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerUpstreamInfoAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerUpstreamInfoModel{
		SourceId:        types.StringNull(),
		Namespace:       types.StringNull(),
		MCPServerId:     types.StringNull(),
		Protocol:        types.StringNull(),
		Host:            types.StringNull(),
		Port:            types.Int64Null(),
		ServiceId:       types.StringNull(),
		ServiceGroup:    types.StringNull(),
		MCPEndpoint:     types.StringNull(),
		MessageEndpoint: types.StringNull(),
		TlsConfig:       types.ObjectNull(cngwMcpServerUpstreamTlsConfigAttrTypes()),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerUpstreamInfoModel{
		SourceId:        fwHelper.StringValueOrPrevEmptyAsNull(cloud.SourceId, model.SourceId),
		Namespace:       fwHelper.StringValueOrPrevEmptyAsNull(cloud.Namespace, model.Namespace),
		MCPServerId:     fwHelper.StringValueOrPrevEmptyAsNull(cloud.MCPServerId, model.MCPServerId),
		Protocol:        fwHelper.StringValueOrPrevEmptyAsNull(cloud.Protocol, model.Protocol),
		Host:            fwHelper.StringValueOrPrevEmptyAsNull(cloud.Host, model.Host),
		Port:            fwHelper.Int64ValueFromUintOrPrev(cloud.Port, model.Port),
		ServiceId:       fwHelper.StringValueOrPrevEmptyAsNull(cloud.ServiceId, model.ServiceId),
		ServiceGroup:    fwHelper.StringValueOrPrevEmptyAsNull(cloud.ServiceGroup, model.ServiceGroup),
		MCPEndpoint:     fwHelper.StringValueOrPrevEmptyAsNull(cloud.MCPEndpoint, model.MCPEndpoint),
		MessageEndpoint: fwHelper.StringValueOrPrevEmptyAsNull(cloud.MessageEndpoint, model.MessageEndpoint),
		TlsConfig:       flattenCngwMcpServerUpstreamTlsConfig(ctx, cloud.TLSConfig, model.TlsConfig, diags),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerUpstreamTlsConfig converts tls_config into the SDK
// structure.
func expandCngwMcpServerUpstreamTlsConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWUpstreamTLSConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerUpstreamTlsConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWUpstreamTLSConfig{
		TLSVerify:         fwHelper.BoolPointerFromValue(model.TlsVerify),
		ClientCertId:      fwHelper.StringPointerFromValue(model.ClientCertId),
		UpstreamCACertIds: fwHelper.PointersFromSet[string](ctx, model.UpstreamCaCertIds, diags),
	}
}

// flattenCngwMcpServerUpstreamTlsConfig converts the cloud TLSConfig into the
// model object.
func flattenCngwMcpServerUpstreamTlsConfig(ctx context.Context, cloud *cngwv20230418.AIGWUpstreamTLSConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerUpstreamTlsConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerUpstreamTlsConfigModel{
		TlsVerify:         types.BoolNull(),
		ClientCertId:      types.StringNull(),
		UpstreamCaCertIds: types.SetNull(types.StringType),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerUpstreamTlsConfigModel{
		TlsVerify:         fwHelper.BoolValueOrPrev(cloud.TLSVerify, model.TlsVerify),
		ClientCertId:      fwHelper.StringValueOrPrevEmptyAsNull(cloud.ClientCertId, model.ClientCertId),
		UpstreamCaCertIds: fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.UpstreamCACertIds, model.UpstreamCaCertIds, diags),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerSessionConfig converts session_config into the SDK
// structure.
func expandCngwMcpServerSessionConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWMCPSessionConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerSessionConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWMCPSessionConfig{
		SessionStorage: fwHelper.StringPointerFromValue(model.SessionStorage),
		RedisConfig:    expandCngwMcpServerRedisConfig(ctx, model.RedisConfig, diags),
	}
}

// flattenCngwMcpServerSessionConfig converts the cloud SessionConfig into the
// model object.
func flattenCngwMcpServerSessionConfig(ctx context.Context, cloud *cngwv20230418.AIGWMCPSessionConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerSessionConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerSessionConfigModel{
		SessionStorage: types.StringNull(),
		RedisConfig:    types.ObjectNull(cngwMcpServerRedisConfigAttrTypes()),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerSessionConfigModel{
		SessionStorage: fwHelper.StringValueOrPrevEmptyAsNull(cloud.SessionStorage, model.SessionStorage),
		RedisConfig:    flattenCngwMcpServerRedisConfig(ctx, cloud.RedisConfig, model.RedisConfig, diags),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerRedisConfig converts redis_config into the SDK structure.
func expandCngwMcpServerRedisConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWRedisConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerRedisConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWRedisConfig{
		Host:          fwHelper.StringPointerFromValue(model.Host),
		Port:          fwHelper.Int64PointerFromValue(model.Port),
		Username:      fwHelper.StringPointerFromValue(model.Username),
		Password:      fwHelper.StringPointerFromValue(model.Password),
		RedisConfigId: fwHelper.StringPointerFromValue(model.RedisConfigId),
		Type:          fwHelper.StringPointerFromValue(model.Type),
	}
}

// flattenCngwMcpServerRedisConfig converts the cloud RedisConfig into the
// model object.
func flattenCngwMcpServerRedisConfig(ctx context.Context, cloud *cngwv20230418.AIGWRedisConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerRedisConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerRedisConfigModel{
		Host:          types.StringNull(),
		Port:          types.Int64Null(),
		Username:      types.StringNull(),
		Password:      types.StringNull(),
		RedisConfigId: types.StringNull(),
		Type:          types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerRedisConfigModel{
		Host:          fwHelper.StringValueOrPrevEmptyAsNull(cloud.Host, model.Host),
		Port:          fwHelper.Int64ValueOrPrev(cloud.Port, model.Port),
		Username:      fwHelper.StringValueOrPrevEmptyAsNull(cloud.Username, model.Username),
		Password:      fwHelper.StringValueOrPrevEmptyAsNull(cloud.Password, model.Password),
		RedisConfigId: fwHelper.StringValueOrPrevEmptyAsNull(cloud.RedisConfigId, model.RedisConfigId),
		Type:          fwHelper.StringValueOrPrevEmptyAsNull(cloud.Type, model.Type),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerHealthCheck converts health_check into the SDK structure.
func expandCngwMcpServerHealthCheck(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWHealthCheckSetting {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerHealthCheckModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWHealthCheckSetting{
		HealthCheckType:             fwHelper.StringPointerFromValue(model.HealthCheckType),
		HealthCheckIntervalSecond:   fwHelper.Uint64PointerFromValue(model.HealthCheckIntervalSecond),
		HealthCheckTimeout:          fwHelper.Uint64PointerFromValue(model.HealthCheckTimeout),
		HealthCheckFailThreshold:    fwHelper.Uint64PointerFromValue(model.HealthCheckFailThreshold),
		HealthCheckRecoverThreshold: fwHelper.Uint64PointerFromValue(model.HealthCheckRecoverThreshold),
		HealthCheckPath:             fwHelper.StringPointerFromValue(model.HealthCheckPath),
		HealthCheckMethod:           fwHelper.StringPointerFromValue(model.HealthCheckMethod),
		HealthyHttpStatusRanges:     fwHelper.PointersFromSet[string](ctx, model.HealthyHttpStatusRanges, diags),
		HealthyHttpStatuses:         fwHelper.PointersFromSet[int64](ctx, model.HealthyHttpStatuses, diags),
		HealthyStatusMode:           fwHelper.StringPointerFromValue(model.HealthyStatusMode),
	}
}

// flattenCngwMcpServerHealthCheck converts the cloud HealthCheck into the
// model object.
func flattenCngwMcpServerHealthCheck(ctx context.Context, cloud *cngwv20230418.AIGWHealthCheckSetting, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerHealthCheckAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerHealthCheckModel{
		HealthCheckType:             types.StringNull(),
		HealthCheckIntervalSecond:   types.Int64Null(),
		HealthCheckTimeout:          types.Int64Null(),
		HealthCheckFailThreshold:    types.Int64Null(),
		HealthCheckRecoverThreshold: types.Int64Null(),
		HealthCheckPath:             types.StringNull(),
		HealthCheckMethod:           types.StringNull(),
		HealthyHttpStatusRanges:     types.SetNull(types.StringType),
		HealthyHttpStatuses:         types.SetNull(types.Int64Type),
		HealthyStatusMode:           types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerHealthCheckModel{
		HealthCheckType:             fwHelper.StringValueOrPrev(cloud.HealthCheckType, model.HealthCheckType),
		HealthCheckIntervalSecond:   fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckIntervalSecond, model.HealthCheckIntervalSecond),
		HealthCheckTimeout:          fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckTimeout, model.HealthCheckTimeout),
		HealthCheckFailThreshold:    fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckFailThreshold, model.HealthCheckFailThreshold),
		HealthCheckRecoverThreshold: fwHelper.Int64ValueFromUintOrPrev(cloud.HealthCheckRecoverThreshold, model.HealthCheckRecoverThreshold),
		HealthCheckPath:             fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckPath, model.HealthCheckPath),
		HealthCheckMethod:           fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthCheckMethod, model.HealthCheckMethod),
		HealthyHttpStatusRanges:     fwHelper.SetFromPointersOrPrev(ctx, types.StringType, cloud.HealthyHttpStatusRanges, model.HealthyHttpStatusRanges, diags),
		HealthyHttpStatuses:         fwHelper.SetFromPointersOrPrev(ctx, types.Int64Type, cloud.HealthyHttpStatuses, model.HealthyHttpStatuses, diags),
		HealthyStatusMode:           fwHelper.StringValueOrPrevEmptyAsNull(cloud.HealthyStatusMode, model.HealthyStatusMode),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerLogConfig converts log_config into the SDK structure.
func expandCngwMcpServerLogConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWLogConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerLogConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWLogConfig{
		EnableRequestLogPayloads:           fwHelper.BoolPointerFromValue(model.EnableRequestLogPayloads),
		EnableResponseLogPayloads:          fwHelper.BoolPointerFromValue(model.EnableResponseLogPayloads),
		RequestLogPayloadMaxSize:           fwHelper.Int64PointerFromValue(model.RequestLogPayloadMaxSize),
		ResponseLogPayloadMaxSize:          fwHelper.Int64PointerFromValue(model.ResponseLogPayloadMaxSize),
		RequestLogPayloadMode:              fwHelper.StringPointerFromValue(model.RequestLogPayloadMode),
		ResponseLogPayloadMode:             fwHelper.StringPointerFromValue(model.ResponseLogPayloadMode),
		RequestLogPayloadTruncationPolicy:  fwHelper.StringPointerFromValue(model.RequestLogPayloadTruncationPolicy),
		ResponseLogPayloadTruncationPolicy: fwHelper.StringPointerFromValue(model.ResponseLogPayloadTruncationPolicy),
	}
}

// flattenCngwMcpServerLogConfig converts the cloud LogConfig into the model
// object.
func flattenCngwMcpServerLogConfig(ctx context.Context, cloud *cngwv20230418.AIGWLogConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerLogConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerLogConfigModel{
		EnableRequestLogPayloads:           types.BoolNull(),
		EnableResponseLogPayloads:          types.BoolNull(),
		RequestLogPayloadMaxSize:           types.Int64Null(),
		ResponseLogPayloadMaxSize:          types.Int64Null(),
		RequestLogPayloadMode:              types.StringNull(),
		ResponseLogPayloadMode:             types.StringNull(),
		RequestLogPayloadTruncationPolicy:  types.StringNull(),
		ResponseLogPayloadTruncationPolicy: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerLogConfigModel{
		EnableRequestLogPayloads:           fwHelper.BoolValueOrPrev(cloud.EnableRequestLogPayloads, model.EnableRequestLogPayloads),
		EnableResponseLogPayloads:          fwHelper.BoolValueOrPrev(cloud.EnableResponseLogPayloads, model.EnableResponseLogPayloads),
		RequestLogPayloadMaxSize:           fwHelper.Int64ValueOrPrev(cloud.RequestLogPayloadMaxSize, model.RequestLogPayloadMaxSize),
		ResponseLogPayloadMaxSize:          fwHelper.Int64ValueOrPrev(cloud.ResponseLogPayloadMaxSize, model.ResponseLogPayloadMaxSize),
		RequestLogPayloadMode:              fwHelper.StringValueOrPrevEmptyAsNull(cloud.RequestLogPayloadMode, model.RequestLogPayloadMode),
		ResponseLogPayloadMode:             fwHelper.StringValueOrPrevEmptyAsNull(cloud.ResponseLogPayloadMode, model.ResponseLogPayloadMode),
		RequestLogPayloadTruncationPolicy:  fwHelper.StringValueOrPrevEmptyAsNull(cloud.RequestLogPayloadTruncationPolicy, model.RequestLogPayloadTruncationPolicy),
		ResponseLogPayloadTruncationPolicy: fwHelper.StringValueOrPrevEmptyAsNull(cloud.ResponseLogPayloadTruncationPolicy, model.ResponseLogPayloadTruncationPolicy),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerParamRewriteConfig converts param_rewrite_config into the
// SDK structure.
func expandCngwMcpServerParamRewriteConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWMCPServerParamRewriteConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerParamRewriteConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWMCPServerParamRewriteConfig{
		Enable:  fwHelper.BoolPointerFromValue(model.Enable),
		Request: expandCngwMcpServerParamRewriteRequest(ctx, model.Request, diags),
	}
}

// flattenCngwMcpServerParamRewriteConfig converts the cloud ParamRewriteConfig
// into the model object.
func flattenCngwMcpServerParamRewriteConfig(ctx context.Context, cloud *cngwv20230418.AIGWMCPServerParamRewriteConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerParamRewriteConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerParamRewriteConfigModel{
		Enable:  types.BoolNull(),
		Request: types.ObjectNull(cngwMcpServerParamRewriteRequestAttrTypes()),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerParamRewriteConfigModel{
		Enable:  fwHelper.BoolValueOrPrev(cloud.Enable, model.Enable),
		Request: flattenCngwMcpServerParamRewriteRequest(ctx, cloud.Request, model.Request, diags),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerParamRewriteRequest converts request into the SDK
// structure.
func expandCngwMcpServerParamRewriteRequest(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWMCPServerRequestRewriteConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerParamRewriteRequestModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWMCPServerRequestRewriteConfig{
		Headers: expandCngwMcpServerParamRewriteHeaders(ctx, model.Headers, diags),
	}
}

// flattenCngwMcpServerParamRewriteRequest converts the cloud request rewrite
// configuration into the model object.
func flattenCngwMcpServerParamRewriteRequest(ctx context.Context, cloud *cngwv20230418.AIGWMCPServerRequestRewriteConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerParamRewriteRequestAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerParamRewriteRequestModel{
		Headers: types.ListNull(cngwMcpServerParamRewriteHeaderAttrType()),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerParamRewriteRequestModel{
		Headers: flattenCngwMcpServerParamRewriteHeaders(ctx, cloud.Headers, model.Headers, diags),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwMcpServerParamRewriteHeaders converts headers into the SDK
// structure.
func expandCngwMcpServerParamRewriteHeaders(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWMCPServerParamRewriteRule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwMcpServerParamRewriteHeaderModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	rules := make([]*cngwv20230418.AIGWMCPServerParamRewriteRule, 0, len(items))
	for _, item := range items {
		rules = append(rules, &cngwv20230418.AIGWMCPServerParamRewriteRule{
			Operate: fwHelper.StringPointerFromValue(item.Operate),
			Key:     fwHelper.StringPointerFromValue(item.Key),
			Value:   fwHelper.StringPointerFromValue(item.Value),
		})
	}

	return rules
}

// flattenCngwMcpServerParamRewriteHeaders converts the cloud headers into the
// model list.
func flattenCngwMcpServerParamRewriteHeaders(ctx context.Context, cloud []*cngwv20230418.AIGWMCPServerParamRewriteRule, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := cngwMcpServerParamRewriteHeaderAttrType()
	if len(cloud) == 0 {
		return cngwMcpServerEmptyListOrPrev(prev, elemType)
	}

	values := make([]CngwMcpServerParamRewriteHeaderModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		values = append(values, CngwMcpServerParamRewriteHeaderModel{
			Operate: fwHelper.StringPointerValueOrNull(item.Operate),
			Key:     fwHelper.StringPointerValueOrNull(item.Key),
			Value:   fwHelper.StringPointerValueOrNull(item.Value),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, elemType, values)
	diags.Append(listDiags...)

	return list
}

// expandCngwMcpServerMappingConfig converts mapping_config into the SDK
// structure.
func expandCngwMcpServerMappingConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWDBMappingConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwMcpServerMappingConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWDBMappingConfig{
		Mode:       fwHelper.StringPointerFromValue(model.Mode),
		SourceId:   fwHelper.StringPointerFromValue(model.SourceId),
		Database:   fwHelper.StringPointerFromValue(model.Database),
		SourceName: fwHelper.StringPointerFromValue(model.SourceName),
	}
}

// flattenCngwMcpServerMappingConfig converts the cloud MappingConfig into the
// model object.
func flattenCngwMcpServerMappingConfig(ctx context.Context, cloud *cngwv20230418.AIGWDBMappingConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwMcpServerMappingConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwMcpServerMappingConfigModel{
		Mode:       types.StringNull(),
		SourceId:   types.StringNull(),
		Database:   types.StringNull(),
		SourceName: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwMcpServerMappingConfigModel{
		Mode:       fwHelper.StringValueOrPrevEmptyAsNull(cloud.Mode, model.Mode),
		SourceId:   fwHelper.StringValueOrPrevEmptyAsNull(cloud.SourceId, model.SourceId),
		Database:   fwHelper.StringValueOrPrevEmptyAsNull(cloud.Database, model.Database),
		SourceName: fwHelper.StringValueOrPrevEmptyAsNull(cloud.SourceName, model.SourceName),
	}

	return cngwMcpServerFlattenObject(ctx, attrTypes, merged, diags)
}

// cngwMcpServerEmptyListOrPrev normalizes the "cloud has no members" case of a
// user-configurable list: null/unknown previous values become null, an
// explicitly configured empty list is preserved, and a non-empty previous
// value the cloud cleared becomes null so the next plan refreshes it.
func cngwMcpServerEmptyListOrPrev(prev types.List, elemType attr.Type) types.List {
	if prev.IsNull() || prev.IsUnknown() {
		return types.ListNull(elemType)
	}

	if len(prev.Elements()) == 0 {
		return prev
	}

	return types.ListNull(elemType)
}

// cngwMcpServerFlattenObject builds a nested object and normalizes an all-null
// object to a typed null so the state matches a configuration that omits the
// object.
func cngwMcpServerFlattenObject(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(objectDiags...)
	if result.IsNull() || result.IsUnknown() {
		return result
	}

	for _, value := range result.Attributes() {
		if !value.IsNull() {
			return result
		}
	}

	return types.ObjectNull(attrTypes)
}
