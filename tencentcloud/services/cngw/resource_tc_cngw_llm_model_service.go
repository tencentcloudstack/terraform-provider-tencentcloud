package cngw

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. ResourceWithImportState is kept because
// the resource imports by its composite id (gateway id + model service id).
var (
	_ resource.ResourceWithConfigure   = &CngwLlmModelServiceResource{}
	_ resource.ResourceWithImportState = &CngwLlmModelServiceResource{}
)

// NewCngwLlmModelServiceResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwLlmModelServiceResource() resource.Resource {
	return &CngwLlmModelServiceResource{}
}

// CngwLlmModelServiceResource implements resource.Resource for
// tencentcloud_cngw_llm_model_service.
type CngwLlmModelServiceResource struct {
	fw.ResourceWithConfigure
}

// CngwLlmModelServiceModelFallbackRuleModel maps the ModelFallbackRule object.
type CngwLlmModelServiceModelFallbackRuleModel struct {
	FallbackModels types.List `tfsdk:"fallback_models"`
}

// CngwLlmModelServiceModelParamCheckRuleModel maps the ModelParamCheckRule object.
type CngwLlmModelServiceModelParamCheckRuleModel struct {
	AllowModelList                 types.List   `tfsdk:"allow_model_list"`
	ModelValidationFailureStrategy types.String `tfsdk:"model_validation_failure_strategy"`
}

// CngwLlmModelServiceQuotaLimitModel maps the QuotaLimit object.
type CngwLlmModelServiceQuotaLimitModel struct {
	RPMLimit             types.Int64 `tfsdk:"rpm_limit"`
	TPMLimit             types.Int64 `tfsdk:"tpm_limit"`
	ConcurrentCountLimit types.Int64 `tfsdk:"concurrent_count_limit"`
}

// CngwLlmModelServiceModelRewriteRuleModel maps one element of ModelRewriteRules.
type CngwLlmModelServiceModelRewriteRuleModel struct {
	SourceModel types.String `tfsdk:"source_model"`
	TargetModel types.String `tfsdk:"target_model"`
}

// CngwLlmModelServiceExtParamModel maps one element of ExtParams.
type CngwLlmModelServiceExtParamModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// CngwLlmModelServiceLoadBalanceConfigModel maps the LoadBalanceConfig object.
type CngwLlmModelServiceLoadBalanceConfigModel struct {
	Algorithm types.String `tfsdk:"algorithm"`
}

// CngwLlmModelServiceSmartBalanceModel maps the SmartBalance object.
type CngwLlmModelServiceSmartBalanceModel struct {
	Algorithm types.String `tfsdk:"algorithm"`
}

// CngwLlmModelServiceLengthLimitConfigModel maps the LengthLimitConfig object.
type CngwLlmModelServiceLengthLimitConfigModel struct {
	EnableInputLimit types.Bool  `tfsdk:"enable_input_limit"`
	MaxInputChars    types.Int64 `tfsdk:"max_input_chars"`
}

// CngwLlmModelServiceResourceModel maps the schema attributes; each attribute
// appears exactly once.
type CngwLlmModelServiceResourceModel struct {
	Id                    types.String `tfsdk:"id"`
	ModelServiceId        types.String `tfsdk:"model_service_id"`
	GatewayId             types.String `tfsdk:"gateway_id"`
	Name                  types.String `tfsdk:"name"`
	ServiceType           types.String `tfsdk:"service_type"`
	ModelProvider         types.String `tfsdk:"model_provider"`
	ModelProtocol         types.String `tfsdk:"model_protocol"`
	ModelSelector         types.String `tfsdk:"model_selector"`
	SecretKeyIds          types.List   `tfsdk:"secret_key_ids"`
	DefaultModel          types.String `tfsdk:"default_model"`
	EnableModelFallback   types.Bool   `tfsdk:"enable_model_fallback"`
	ModelFallbackRule     types.Object `tfsdk:"model_fallback_rule"`
	EnableModelParamCheck types.Bool   `tfsdk:"enable_model_param_check"`
	ModelParamCheckRule   types.Object `tfsdk:"model_param_check_rule"`
	Description           types.String `tfsdk:"description"`
	UpstreamUrl           types.String `tfsdk:"upstream_url"`
	ConnectTimeout        types.Int64  `tfsdk:"connect_timeout"`
	WriteTimeout          types.Int64  `tfsdk:"write_timeout"`
	ReadTimeout           types.Int64  `tfsdk:"read_timeout"`
	Retries               types.Int64  `tfsdk:"retries"`
	UpstreamUrlMode       types.String `tfsdk:"upstream_url_mode"`
	Sni                   types.String `tfsdk:"sni"`
	QuotaLimit            types.Object `tfsdk:"quota_limit"`
	Tags                  types.List   `tfsdk:"tags"`
	ModelRewriteRules     types.List   `tfsdk:"model_rewrite_rules"`
	CustomProviderName    types.String `tfsdk:"custom_provider_name"`
	CustomProviderId      types.String `tfsdk:"custom_provider_id"`
	ExternalInstanceId    types.String `tfsdk:"external_instance_id"`
	ExtParams             types.List   `tfsdk:"ext_params"`
	KeyRotationEnabled    types.Bool   `tfsdk:"key_rotation_enabled"`
	KeyRotationPeriodDays types.Int64  `tfsdk:"key_rotation_period_days"`
	SourceId              types.String `tfsdk:"source_id"`
	Namespace             types.String `tfsdk:"namespace"`
	ServiceName           types.String `tfsdk:"service_name"`
	Protocol              types.String `tfsdk:"protocol"`
	LoadBalanceConfig     types.Object `tfsdk:"load_balance_config"`
	SmartBalance          types.Object `tfsdk:"smart_balance"`
	LengthLimitConfig     types.Object `tfsdk:"length_limit_config"`
}

func (r *CngwLlmModelServiceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_llm_model_service"
}

func (r *CngwLlmModelServiceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW LLM model service.",
		Attributes: map[string]schema.Attribute{
			// desc-override: the state id is composite (gateway id + model service
			// id), both segments are required by every addressing API.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `<GatewayId>#<ModelServiceId>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"model_service_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the model service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The gateway id addresses every API (create / describe / modify /
			// delete) and none of the update APIs accepts a new gateway, so a
			// change forces recreation.
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "Gateway id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Service name, up to 60 characters. Chinese and English letters, digits and separators (`-`, `_`) are supported. It cannot start with a digit or a separator, and cannot end with a separator.",
			},
			"service_type": schema.StringAttribute{
				Required:    true,
				Description: "Service type. Currently only LLMService is supported. Valid values: `LLMService`: large language model service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_provider": schema.StringAttribute{
				Required:    true,
				Description: "Model provider, options: OpenAI, Anthropic, Azure OpenAI, and so on.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_protocol": schema.StringAttribute{
				Required:    true,
				Description: "API protocol standard, which varies with the provider: OpenAI to OpenAI/v1, Anthropic to Anthropic/v1, and so on.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_selector": schema.StringAttribute{
				Required:    true,
				Description: "Model selection mode, options: `Specify` (specified model), `PassThrough` (pass through the requested model).",
			},
			"secret_key_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Authentication token issued by the LLM provider.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplaceIfConfigured(),
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"default_model": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Default model. Required when the model selection mode is Specify.",
			},
			"enable_model_fallback": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable model fallback. Required when the model selection mode is Specify.",
			},
			"model_fallback_rule": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceModelFallbackRuleAttributes,
				Description: "Fallback model rule. Required when EnableSpecifyModelFallback is true.",
			},
			"enable_model_param_check": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable model parameter validation, that is, whether to validate the model parameter passed by the client. Required when the model selection mode is PassThrough.",
			},
			"model_param_check_rule": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceModelParamCheckRuleAttributes,
				Description: "Model validation information. Required when EnableModelParamCheck is true.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description.",
			},
			"upstream_url": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Custom URL of the service provider.",
			},
			"connect_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Connection timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 10000.",
			},
			"write_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Write timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 60000.",
			},
			"read_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Read timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 60000.",
			},
			"retries": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Retry count. Value range: [0, 5]. Unit: time. Default: 0.",
			},
			"upstream_url_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Path concatenation mode. Valid values: `FixedPath`: fixed path, `AutoConcat`: automatic concatenation.",
			},
			"sni": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "SNI.",
			},
			"quota_limit": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceQuotaLimitAttributes,
				Description: "Quota limit at the model service level (RPM/TPM). Requires gateway version >= 3.9.4.",
			},
			"tags": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Tags.",
			},
			"model_rewrite_rules": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: cngwLlmModelServiceModelRewriteRuleAttributes,
				},
				Description: "Parameter rewrite rules.",
			},
			"custom_provider_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Model custom provider name.",
			},
			"custom_provider_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Model custom provider ID.",
			},
			"external_instance_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "External service source ID.",
			},
			"ext_params": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: cngwLlmModelServiceExtParamAttributes,
				},
				Description: "Other parameters.",
			},
			"key_rotation_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Key rotation switch.",
			},
			"key_rotation_period_days": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Key rotation period. Unit: day.",
			},
			"source_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Source service ID.",
			},
			"namespace": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Namespace.",
			},
			"service_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Service name.",
			},
			"protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Protocol type, such as OpenAI and Custom.",
			},
			"load_balance_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceLoadBalanceConfigAttributes,
				Description: "Load balance configuration.",
			},
			"smart_balance": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceSmartBalanceAttributes,
				Description: "Smart load balance configuration.",
			},
			"length_limit_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwLlmModelServiceLengthLimitConfigAttributes,
				Description: "Content length limit configuration.",
			},
		},
	}
}

// cngwLlmModelServiceModelFallbackRuleAttributes declares the schema of the
// ModelFallbackRule object.
var cngwLlmModelServiceModelFallbackRuleAttributes = map[string]schema.Attribute{
	"fallback_models": schema.ListAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: "Fallback models, tried in order when the primary model is unavailable.",
	},
}

// cngwLlmModelServiceModelParamCheckRuleAttributes declares the schema of the
// ModelParamCheckRule object.
var cngwLlmModelServiceModelParamCheckRuleAttributes = map[string]schema.Attribute{
	"allow_model_list": schema.ListAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: "List of allowed models.",
	},
	"model_validation_failure_strategy": schema.StringAttribute{
		Optional:    true,
		Description: "Handling strategy when model parameter validation fails, options: `Return404` (return 404), `FallBackToDefaultModel` (fall back to the default model).",
	},
}

// cngwLlmModelServiceQuotaLimitAttributes declares the schema of the
// QuotaLimit object.
var cngwLlmModelServiceQuotaLimitAttributes = map[string]schema.Attribute{
	"rpm_limit": schema.Int64Attribute{
		Optional:    true,
		Description: "Maximum number of requests per minute for this model service. 0 means no limit on this dimension.",
	},
	"tpm_limit": schema.Int64Attribute{
		Optional:    true,
		Description: "Maximum number of tokens per minute for this model service. 0 means no limit on this dimension.",
	},
	"concurrent_count_limit": schema.Int64Attribute{
		Optional:    true,
		Description: "Concurrent request limit.",
	},
}

// cngwLlmModelServiceModelRewriteRuleAttributes declares the schema of one
// ModelRewriteRules element.
var cngwLlmModelServiceModelRewriteRuleAttributes = map[string]schema.Attribute{
	"source_model": schema.StringAttribute{
		Optional:    true,
		Description: "Source model.",
	},
	"target_model": schema.StringAttribute{
		Optional:    true,
		Description: "Target model.",
	},
}

// cngwLlmModelServiceExtParamAttributes declares the schema of one ExtParams
// element.
var cngwLlmModelServiceExtParamAttributes = map[string]schema.Attribute{
	"key": schema.StringAttribute{
		Optional:    true,
		Description: "Key of the parameter.",
	},
	"value": schema.StringAttribute{
		Optional:    true,
		Description: "Value of the parameter.",
	},
}

// cngwLlmModelServiceLoadBalanceConfigAttributes declares the schema of the
// LoadBalanceConfig object.
var cngwLlmModelServiceLoadBalanceConfigAttributes = map[string]schema.Attribute{
	"algorithm": schema.StringAttribute{
		Optional:    true,
		Description: "Load balance type. Valid values: `RoundRobin`: round robin, `WeightedRoundRobin`: weighted round robin, `LeastConnections`: least connections, `Random`: random. Default: RoundRobin.",
	},
}

// cngwLlmModelServiceSmartBalanceAttributes declares the schema of the
// SmartBalance object.
var cngwLlmModelServiceSmartBalanceAttributes = map[string]schema.Attribute{
	"algorithm": schema.StringAttribute{
		Optional:    true,
		Description: "Load balance type. Valid values: `LeastRequests`: least running requests, `LeastQueued`: least queued requests, `LeastTTFT`: least TTFT, `LeastTPOT`: least TPOT.",
	},
}

// cngwLlmModelServiceLengthLimitConfigAttributes declares the schema of the
// LengthLimitConfig object.
var cngwLlmModelServiceLengthLimitConfigAttributes = map[string]schema.Attribute{
	"enable_input_limit": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable the input length limit.",
	},
	"max_input_chars": schema.Int64Attribute{
		Optional:    true,
		Description: "Maximum number of input characters.",
	},
}

// cngwLlmModelServiceModelFallbackRuleAttrTypes mirrors the ModelFallbackRule
// element type.
func cngwLlmModelServiceModelFallbackRuleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"fallback_models": types.ListType{ElemType: types.StringType},
	}
}

// cngwLlmModelServiceModelParamCheckRuleAttrTypes mirrors the
// ModelParamCheckRule element type.
func cngwLlmModelServiceModelParamCheckRuleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"allow_model_list":                  types.ListType{ElemType: types.StringType},
		"model_validation_failure_strategy": types.StringType,
	}
}

// cngwLlmModelServiceQuotaLimitAttrTypes mirrors the QuotaLimit element type.
func cngwLlmModelServiceQuotaLimitAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"rpm_limit":              types.Int64Type,
		"tpm_limit":              types.Int64Type,
		"concurrent_count_limit": types.Int64Type,
	}
}

// cngwLlmModelServiceModelRewriteRuleAttrType is the framework type of one
// ModelRewriteRules element.
func cngwLlmModelServiceModelRewriteRuleAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"source_model": types.StringType,
		"target_model": types.StringType,
	}}
}

// cngwLlmModelServiceExtParamAttrType is the framework type of one ExtParams
// element.
func cngwLlmModelServiceExtParamAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}}
}

// cngwLlmModelServiceLoadBalanceConfigAttrTypes mirrors the LoadBalanceConfig
// element type.
func cngwLlmModelServiceLoadBalanceConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"algorithm": types.StringType,
	}
}

// cngwLlmModelServiceSmartBalanceAttrTypes mirrors the SmartBalance element
// type.
func cngwLlmModelServiceSmartBalanceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"algorithm": types.StringType,
	}
}

// cngwLlmModelServiceLengthLimitConfigAttrTypes mirrors the
// LengthLimitConfig element type.
func cngwLlmModelServiceLengthLimitConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_input_limit": types.BoolType,
		"max_input_chars":    types.Int64Type,
	}
}

// Create handles `terraform apply` for new resources.
func (r *CngwLlmModelServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwLlmModelServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewCreateCloudNativeAPIGatewayLLMModelServiceRequest()
	createCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ServiceType = fwHelper.StringPointerFromValue(plan.ServiceType)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelProvider = fwHelper.StringPointerFromValue(plan.ModelProvider)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelProtocol = fwHelper.StringPointerFromValue(plan.ModelProtocol)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelSelector = fwHelper.StringPointerFromValue(plan.ModelSelector)
	createCloudNativeAPIGatewayLLMModelServiceRequest.SecretKeyIds = fwHelper.PointersFromList[string](ctx, plan.SecretKeyIds, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.DefaultModel = fwHelper.StringPointerFromValue(plan.DefaultModel)
	createCloudNativeAPIGatewayLLMModelServiceRequest.EnableModelFallback = fwHelper.BoolPointerFromValue(plan.EnableModelFallback)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelFallbackRule = expandCngwLlmModelServiceModelFallbackRule(ctx, plan.ModelFallbackRule, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.EnableModelParamCheck = fwHelper.BoolPointerFromValue(plan.EnableModelParamCheck)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelParamCheckRule = expandCngwLlmModelServiceModelParamCheckRule(ctx, plan.ModelParamCheckRule, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewayLLMModelServiceRequest.UpstreamURL = fwHelper.StringPointerFromValue(plan.UpstreamUrl)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ConnectTimeout = fwHelper.Int64PointerFromValue(plan.ConnectTimeout)
	createCloudNativeAPIGatewayLLMModelServiceRequest.WriteTimeout = fwHelper.Int64PointerFromValue(plan.WriteTimeout)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ReadTimeout = fwHelper.Int64PointerFromValue(plan.ReadTimeout)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Retries = fwHelper.Int64PointerFromValue(plan.Retries)
	createCloudNativeAPIGatewayLLMModelServiceRequest.UpstreamUrlMode = fwHelper.StringPointerFromValue(plan.UpstreamUrlMode)
	createCloudNativeAPIGatewayLLMModelServiceRequest.SNI = fwHelper.StringPointerFromValue(plan.Sni)
	createCloudNativeAPIGatewayLLMModelServiceRequest.QuotaLimit = expandCngwLlmModelServiceQuotaLimit(ctx, plan.QuotaLimit, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Tags = fwHelper.PointersFromList[string](ctx, plan.Tags, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ModelRewriteRules = expandCngwLlmModelServiceModelRewriteRules(ctx, plan.ModelRewriteRules, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.CustomProviderName = fwHelper.StringPointerFromValue(plan.CustomProviderName)
	createCloudNativeAPIGatewayLLMModelServiceRequest.CustomProviderId = fwHelper.StringPointerFromValue(plan.CustomProviderId)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ExternalInstanceId = fwHelper.StringPointerFromValue(plan.ExternalInstanceId)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ExtParams = expandCngwLlmModelServiceExtParams(ctx, plan.ExtParams, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.KeyRotationEnabled = fwHelper.BoolPointerFromValue(plan.KeyRotationEnabled)
	createCloudNativeAPIGatewayLLMModelServiceRequest.KeyRotationPeriodDays = fwHelper.Uint64PointerFromValue(plan.KeyRotationPeriodDays)
	createCloudNativeAPIGatewayLLMModelServiceRequest.SourceId = fwHelper.StringPointerFromValue(plan.SourceId)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Namespace = fwHelper.StringPointerFromValue(plan.Namespace)
	createCloudNativeAPIGatewayLLMModelServiceRequest.ServiceName = fwHelper.StringPointerFromValue(plan.ServiceName)
	createCloudNativeAPIGatewayLLMModelServiceRequest.Protocol = fwHelper.StringPointerFromValue(plan.Protocol)
	createCloudNativeAPIGatewayLLMModelServiceRequest.LoadBalanceConfig = expandCngwLlmModelServiceLoadBalanceConfig(ctx, plan.LoadBalanceConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.SmartBalance = expandCngwLlmModelServiceSmartBalance(ctx, plan.SmartBalance, &resp.Diagnostics)
	createCloudNativeAPIGatewayLLMModelServiceRequest.LengthLimitConfig = expandCngwLlmModelServiceLengthLimitConfig(ctx, plan.LengthLimitConfig, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	modelServiceId, err := service.CreateCloudNativeAPIGatewayLLMModelService(ctx, createCloudNativeAPIGatewayLLMModelServiceRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW LLM model service",
			fmt.Sprintf("CreateCloudNativeAPIGatewayLLMModelService failed: %v", err),
		)

		return
	}

	if modelServiceId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW LLM model service",
			"CreateCloudNativeAPIGatewayLLMModelService returned an empty model service id.",
		)

		return
	}

	// Every addressing API needs both the gateway id and the model service id,
	// so the composite id carries both: <GatewayId>#<ModelServiceId>. The
	// gateway id is a Required attribute, so the plan always holds a known
	// value here.
	plan.Id = types.StringValue(cngwLlmModelServiceIdFormat(plan.GatewayId.ValueString(), modelServiceId))
	plan.ModelServiceId = types.StringValue(modelServiceId)

	planned := plan
	normalizeCngwLlmModelServiceComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMModelServiceRequest()
	describeCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.StringPointerFromValue(plan.GatewayId)
	describeCloudNativeAPIGatewayLLMModelServiceRequest.ModelServiceId = fwHelper.String(modelServiceId)

	item, err := service.DescribeCloudNativeAPIGatewayLLMModelService(ctx, describeCloudNativeAPIGatewayLLMModelServiceRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW LLM model service after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW LLM model service not readable after create",
			fmt.Sprintf("model service %s was created but cannot be read back", modelServiceId),
		)

		return
	}

	applyCngwLlmModelServiceReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwLlmModelServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwLlmModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, modelServiceId, err := cngwLlmModelServiceIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM model service id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ModelServiceId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	describeCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMModelServiceRequest()
	describeCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayLLMModelServiceRequest.ModelServiceId = fwHelper.String(modelServiceId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGatewayLLMModelService(ctx, describeCloudNativeAPIGatewayLLMModelServiceRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW LLM model service", err.Error())
		return
	}

	// DescribeCloudNativeAPIGatewayLLMModelService is an exact lookup: a nil
	// Result means the model service no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW LLM model service %s not found, removing from state.", modelServiceId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	state.GatewayId = types.StringValue(gatewayId)
	state.ModelServiceId = types.StringValue(modelServiceId)
	resp.Diagnostics.Append(refreshCngwLlmModelServiceModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwLlmModelServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwLlmModelServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwLlmModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, modelServiceId, err := cngwLlmModelServiceIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM model service id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ModelServiceId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	service := NewCngwService(r.Client())

	if cngwLlmModelServiceChanged(plan, state) {
		modifyCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayLLMModelServiceRequest()
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ModelServiceId = fwHelper.String(modelServiceId)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.DefaultModel = fwHelper.StringPointerFromValue(plan.DefaultModel)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ModelSelector = fwHelper.StringPointerFromValue(plan.ModelSelector)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.EnableModelFallback = fwHelper.BoolPointerFromValue(plan.EnableModelFallback)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ModelFallbackRule = expandCngwLlmModelServiceModelFallbackRule(ctx, plan.ModelFallbackRule, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.EnableModelParamCheck = fwHelper.BoolPointerFromValue(plan.EnableModelParamCheck)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ModelParamCheckRule = expandCngwLlmModelServiceModelParamCheckRule(ctx, plan.ModelParamCheckRule, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.UpstreamURL = fwHelper.StringPointerFromValue(plan.UpstreamUrl)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ConnectTimeout = fwHelper.Int64PointerFromValue(plan.ConnectTimeout)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.WriteTimeout = fwHelper.Int64PointerFromValue(plan.WriteTimeout)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ReadTimeout = fwHelper.Int64PointerFromValue(plan.ReadTimeout)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Retries = fwHelper.Int64PointerFromValue(plan.Retries)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.UpstreamUrlMode = fwHelper.StringPointerFromValue(plan.UpstreamUrlMode)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.SNI = fwHelper.StringPointerFromValue(plan.Sni)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.QuotaLimit = expandCngwLlmModelServiceQuotaLimit(ctx, plan.QuotaLimit, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Tags = fwHelper.PointersFromList[string](ctx, plan.Tags, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ModelRewriteRules = expandCngwLlmModelServiceModelRewriteRules(ctx, plan.ModelRewriteRules, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ExternalInstanceId = fwHelper.StringPointerFromValue(plan.ExternalInstanceId)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ExtParams = expandCngwLlmModelServiceExtParams(ctx, plan.ExtParams, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.KeyRotationEnabled = fwHelper.BoolPointerFromValue(plan.KeyRotationEnabled)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.KeyRotationPeriodDays = fwHelper.Uint64PointerFromValue(plan.KeyRotationPeriodDays)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.SourceId = fwHelper.StringPointerFromValue(plan.SourceId)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Namespace = fwHelper.StringPointerFromValue(plan.Namespace)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.ServiceName = fwHelper.StringPointerFromValue(plan.ServiceName)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.Protocol = fwHelper.StringPointerFromValue(plan.Protocol)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.CustomProviderName = fwHelper.StringPointerFromValue(plan.CustomProviderName)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.CustomProviderId = fwHelper.StringPointerFromValue(plan.CustomProviderId)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.LoadBalanceConfig = expandCngwLlmModelServiceLoadBalanceConfig(ctx, plan.LoadBalanceConfig, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.SmartBalance = expandCngwLlmModelServiceSmartBalance(ctx, plan.SmartBalance, &resp.Diagnostics)
		modifyCloudNativeAPIGatewayLLMModelServiceRequest.LengthLimitConfig = expandCngwLlmModelServiceLengthLimitConfig(ctx, plan.LengthLimitConfig, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyCloudNativeAPIGatewayLLMModelService(ctx, modifyCloudNativeAPIGatewayLLMModelServiceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW LLM model service",
				fmt.Sprintf("ModifyCloudNativeAPIGatewayLLMModelService failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayLLMModelServiceRequest()
	describeCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.String(gatewayId)
	describeCloudNativeAPIGatewayLLMModelServiceRequest.ModelServiceId = fwHelper.String(modelServiceId)

	item, err := service.DescribeCloudNativeAPIGatewayLLMModelService(ctx, describeCloudNativeAPIGatewayLLMModelServiceRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW LLM model service after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW LLM model service not readable after update",
			fmt.Sprintf("model service %s was updated but cannot be read back", modelServiceId),
		)

		return
	}

	plan.Id = state.Id
	plan.ModelServiceId = types.StringValue(modelServiceId)
	applyCngwLlmModelServiceReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwLlmModelServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwLlmModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, modelServiceId, err := cngwLlmModelServiceIdParse(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM model service id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ModelServiceId>`, got %q: %v", state.Id.ValueString(), err),
		)

		return
	}

	deleteCloudNativeAPIGatewayLLMModelServiceRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewayLLMModelServiceRequest()
	deleteCloudNativeAPIGatewayLLMModelServiceRequest.GatewayId = fwHelper.String(gatewayId)
	deleteCloudNativeAPIGatewayLLMModelServiceRequest.ModelServiceId = fwHelper.String(modelServiceId)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGatewayLLMModelService(ctx, deleteCloudNativeAPIGatewayLLMModelServiceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW LLM model service",
			fmt.Sprintf("DeleteCloudNativeAPIGatewayLLMModelService failed: %v", err),
		)

		return
	}
}

// cngwLlmModelServiceIdFormat joins the two values every addressing API
// (describe / modify / delete) requires into the composite resource id. The
// order is <GatewayId>#<ModelServiceId>: the gateway is the parent of the
// model service.
func cngwLlmModelServiceIdFormat(gatewayId, modelServiceId string) string {
	return fwHelper.IdFormat(gatewayId, modelServiceId)
}

// cngwLlmModelServiceIdParse splits the composite resource id back into the
// two values the addressing APIs require.
func cngwLlmModelServiceIdParse(id string) (gatewayId string, modelServiceId string, errRet error) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		errRet = err
		return
	}

	gatewayId = parts[0]
	modelServiceId = parts[1]

	return
}

// ImportState supports `terraform import` with the composite id
// `gateway_id#model_service_id`, setting both segments.
func (r *CngwLlmModelServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, modelServiceId, err := cngwLlmModelServiceIdParse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid CNGW LLM model service id",
			fmt.Sprintf("the id must be in the format `<GatewayId>#<ModelServiceId>`, got %q: %v", req.ID, err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), gatewayId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("model_service_id"), modelServiceId)...)
}

// cngwLlmModelServiceChanged reports whether any attribute the modify API
// covers differs between the plan and the state. An unknown planned value is
// not a change: the framework marks a config-omitted Optional+Computed
// attribute unknown whenever the plan changes.
func cngwLlmModelServiceChanged(plan, state CngwLlmModelServiceResourceModel) bool {
	if !plan.Name.Equal(state.Name) || !plan.ModelSelector.Equal(state.ModelSelector) {
		return true
	}

	if cngwLlmModelServiceStringChanged(plan.Description, state.Description) {
		return true
	}

	return cngwLlmModelServiceOptionalChanged(plan, state)
}

// cngwLlmModelServiceOptionalChanged covers the optional attributes the modify
// API accepts.
func cngwLlmModelServiceOptionalChanged(plan, state CngwLlmModelServiceResourceModel) bool {
	return cngwLlmModelServiceStringChanged(plan.DefaultModel, state.DefaultModel) ||
		cngwLlmModelServiceBoolChanged(plan.EnableModelFallback, state.EnableModelFallback) ||
		cngwLlmModelServiceObjectChanged(plan.ModelFallbackRule, state.ModelFallbackRule) ||
		cngwLlmModelServiceBoolChanged(plan.EnableModelParamCheck, state.EnableModelParamCheck) ||
		cngwLlmModelServiceObjectChanged(plan.ModelParamCheckRule, state.ModelParamCheckRule) ||
		cngwLlmModelServiceStringChanged(plan.UpstreamUrl, state.UpstreamUrl) ||
		cngwLlmModelServiceInt64Changed(plan.ConnectTimeout, state.ConnectTimeout) ||
		cngwLlmModelServiceInt64Changed(plan.WriteTimeout, state.WriteTimeout) ||
		cngwLlmModelServiceInt64Changed(plan.ReadTimeout, state.ReadTimeout) ||
		cngwLlmModelServiceInt64Changed(plan.Retries, state.Retries) ||
		cngwLlmModelServiceStringChanged(plan.UpstreamUrlMode, state.UpstreamUrlMode) ||
		cngwLlmModelServiceStringChanged(plan.Sni, state.Sni) ||
		cngwLlmModelServiceObjectChanged(plan.QuotaLimit, state.QuotaLimit) ||
		cngwLlmModelServiceListChanged(plan.Tags, state.Tags) ||
		cngwLlmModelServiceListChanged(plan.ModelRewriteRules, state.ModelRewriteRules) ||
		cngwLlmModelServiceStringChanged(plan.ExternalInstanceId, state.ExternalInstanceId) ||
		cngwLlmModelServiceListChanged(plan.ExtParams, state.ExtParams) ||
		cngwLlmModelServiceBoolChanged(plan.KeyRotationEnabled, state.KeyRotationEnabled) ||
		cngwLlmModelServiceInt64Changed(plan.KeyRotationPeriodDays, state.KeyRotationPeriodDays) ||
		cngwLlmModelServiceStringChanged(plan.SourceId, state.SourceId) ||
		cngwLlmModelServiceStringChanged(plan.Namespace, state.Namespace) ||
		cngwLlmModelServiceStringChanged(plan.ServiceName, state.ServiceName) ||
		cngwLlmModelServiceStringChanged(plan.Protocol, state.Protocol) ||
		cngwLlmModelServiceStringChanged(plan.CustomProviderName, state.CustomProviderName) ||
		cngwLlmModelServiceStringChanged(plan.CustomProviderId, state.CustomProviderId) ||
		cngwLlmModelServiceObjectChanged(plan.LoadBalanceConfig, state.LoadBalanceConfig) ||
		cngwLlmModelServiceObjectChanged(plan.SmartBalance, state.SmartBalance) ||
		cngwLlmModelServiceObjectChanged(plan.LengthLimitConfig, state.LengthLimitConfig)
}

// cngwLlmModelServiceStringChanged reports whether a string attribute has a
// KNOWN plan value that differs from the state.
func cngwLlmModelServiceStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwLlmModelServiceBoolChanged is cngwLlmModelServiceStringChanged for bool.
func cngwLlmModelServiceBoolChanged(plan, state types.Bool) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwLlmModelServiceInt64Changed is cngwLlmModelServiceStringChanged for int64.
func cngwLlmModelServiceInt64Changed(plan, state types.Int64) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwLlmModelServiceObjectChanged is cngwLlmModelServiceStringChanged for
// nested objects.
func cngwLlmModelServiceObjectChanged(plan, state types.Object) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwLlmModelServiceListChanged is cngwLlmModelServiceStringChanged for lists.
func cngwLlmModelServiceListChanged(plan, state types.List) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// refreshCngwLlmModelServiceModel copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is never called from the apply path.
func refreshCngwLlmModelServiceModel(ctx context.Context, m *CngwLlmModelServiceResourceModel, item *cngwv20230418.CloudNativeAPIGatewayLLMModelService) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.ServiceType = fwHelper.StringValueOrPrev(item.ServiceType, m.ServiceType)
	m.ModelProvider = fwHelper.StringValueOrPrev(item.ModelProvider, m.ModelProvider)
	m.ModelProtocol = fwHelper.StringValueOrPrev(item.ModelProtocol, m.ModelProtocol)
	m.ModelSelector = fwHelper.StringValueOrPrev(item.ModelSelector, m.ModelSelector)
	m.SecretKeyIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.SecretKeyIds, m.SecretKeyIds, &diags)
	m.DefaultModel = fwHelper.StringValueOrPrev(item.DefaultModel, m.DefaultModel)
	m.EnableModelFallback = fwHelper.BoolValueOrPrev(item.EnableModelFallback, m.EnableModelFallback)
	m.ModelFallbackRule = flattenCngwLlmModelServiceModelFallbackRule(ctx, item.ModelFallbackRule, m.ModelFallbackRule, &diags)
	m.EnableModelParamCheck = fwHelper.BoolValueOrPrev(item.EnableModelParamCheck, m.EnableModelParamCheck)
	m.ModelParamCheckRule = flattenCngwLlmModelServiceModelParamCheckRule(ctx, item.ModelParamCheckRule, m.ModelParamCheckRule, &diags)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.UpstreamUrl = fwHelper.StringValueOrPrev(item.UpstreamURL, m.UpstreamUrl)
	m.ConnectTimeout = fwHelper.Int64ValueOrPrev(item.ConnectTimeout, m.ConnectTimeout)
	m.WriteTimeout = fwHelper.Int64ValueOrPrev(item.WriteTimeout, m.WriteTimeout)
	m.ReadTimeout = fwHelper.Int64ValueOrPrev(item.ReadTimeout, m.ReadTimeout)
	m.Retries = fwHelper.Int64ValueOrPrev(item.Retries, m.Retries)
	m.UpstreamUrlMode = fwHelper.StringValueOrPrev(item.UpstreamUrlMode, m.UpstreamUrlMode)
	m.Sni = fwHelper.StringValueOrPrev(item.SNI, m.Sni)
	m.QuotaLimit = flattenCngwLlmModelServiceQuotaLimit(ctx, item.QuotaLimit, m.QuotaLimit, &diags)
	// TODO(human): DescribeCloudNativeAPIGatewayLLMModelService reports Tags as a
	// single string while the create / modify APIs accept a string list; the
	// mapping between the two shapes is undocumented, so tags is kept from the
	// previous state instead of being refreshed from the cloud.
	m.ModelRewriteRules = flattenCngwLlmModelServiceModelRewriteRules(ctx, item.ModelRewriteRules, m.ModelRewriteRules, &diags)
	m.CustomProviderName = fwHelper.StringValueOrPrev(item.CustomProviderName, m.CustomProviderName)
	m.CustomProviderId = fwHelper.StringValueOrPrev(item.CustomProviderId, m.CustomProviderId)
	m.ExternalInstanceId = fwHelper.StringValueOrPrev(item.ExternalInstanceId, m.ExternalInstanceId)
	m.ExtParams = flattenCngwLlmModelServiceExtParams(ctx, item.ExtParams, m.ExtParams, &diags)
	m.KeyRotationEnabled = fwHelper.BoolValueOrPrev(item.KeyRotationEnabled, m.KeyRotationEnabled)
	m.KeyRotationPeriodDays = fwHelper.Int64ValueFromUintOrPrev(item.KeyRotationPeriodDays, m.KeyRotationPeriodDays)
	m.SourceId = fwHelper.StringValueOrPrev(item.SourceId, m.SourceId)
	m.Namespace = fwHelper.StringValueOrPrev(item.Namespace, m.Namespace)
	m.ServiceName = fwHelper.StringValueOrPrev(item.ServiceName, m.ServiceName)
	m.Protocol = fwHelper.StringValueOrPrev(item.Protocol, m.Protocol)
	m.LoadBalanceConfig = flattenCngwLlmModelServiceLoadBalanceConfig(ctx, item.LoadBalanceConfig, m.LoadBalanceConfig, &diags)
	m.SmartBalance = flattenCngwLlmModelServiceSmartBalance(ctx, item.SmartBalance, m.SmartBalance, &diags)
	m.LengthLimitConfig = flattenCngwLlmModelServiceLengthLimitConfig(ctx, item.LengthLimitConfig, m.LengthLimitConfig, &diags)

	return diags
}

// applyCngwLlmModelServiceReadBack merges the post-write read-back into the
// PLANNED model for Create and Update: a KNOWN planned value stays verbatim,
// and an UNKNOWN planned value adopts the cloud value.
func applyCngwLlmModelServiceReadBack(ctx context.Context, m *CngwLlmModelServiceResourceModel, item *cngwv20230418.CloudNativeAPIGatewayLLMModelService, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Name.IsUnknown() {
		m.Name = fwHelper.StringPointerValueOrNull(item.Name)
	}

	if m.ServiceType.IsUnknown() {
		m.ServiceType = fwHelper.StringPointerValueOrNull(item.ServiceType)
	}

	if m.ModelProvider.IsUnknown() {
		m.ModelProvider = fwHelper.StringPointerValueOrNull(item.ModelProvider)
	}

	if m.ModelProtocol.IsUnknown() {
		m.ModelProtocol = fwHelper.StringPointerValueOrNull(item.ModelProtocol)
	}

	if m.ModelSelector.IsUnknown() {
		m.ModelSelector = fwHelper.StringPointerValueOrNull(item.ModelSelector)
	}

	if m.SecretKeyIds.IsUnknown() {
		m.SecretKeyIds = fwHelper.ListFromPointers[string](ctx, types.StringType, item.SecretKeyIds, diags)
	}

	if m.DefaultModel.IsUnknown() {
		m.DefaultModel = fwHelper.StringPointerValueOrNull(item.DefaultModel)
	}

	if m.EnableModelFallback.IsUnknown() {
		m.EnableModelFallback = fwHelper.BoolValueOrNull(item.EnableModelFallback)
	}

	if m.ModelFallbackRule.IsUnknown() {
		m.ModelFallbackRule = flattenCngwLlmModelServiceModelFallbackRule(ctx, item.ModelFallbackRule, types.ObjectNull(cngwLlmModelServiceModelFallbackRuleAttrTypes()), diags)
	}

	if m.EnableModelParamCheck.IsUnknown() {
		m.EnableModelParamCheck = fwHelper.BoolValueOrNull(item.EnableModelParamCheck)
	}

	if m.ModelParamCheckRule.IsUnknown() {
		m.ModelParamCheckRule = flattenCngwLlmModelServiceModelParamCheckRule(ctx, item.ModelParamCheckRule, types.ObjectNull(cngwLlmModelServiceModelParamCheckRuleAttrTypes()), diags)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.UpstreamUrl.IsUnknown() {
		m.UpstreamUrl = fwHelper.StringPointerValueOrNull(item.UpstreamURL)
	}

	if m.ConnectTimeout.IsUnknown() {
		m.ConnectTimeout = fwHelper.Int64ValueOrNull(item.ConnectTimeout)
	}

	if m.WriteTimeout.IsUnknown() {
		m.WriteTimeout = fwHelper.Int64ValueOrNull(item.WriteTimeout)
	}

	if m.ReadTimeout.IsUnknown() {
		m.ReadTimeout = fwHelper.Int64ValueOrNull(item.ReadTimeout)
	}

	if m.Retries.IsUnknown() {
		m.Retries = fwHelper.Int64ValueOrNull(item.Retries)
	}

	if m.UpstreamUrlMode.IsUnknown() {
		m.UpstreamUrlMode = fwHelper.StringPointerValueOrNull(item.UpstreamUrlMode)
	}

	if m.Sni.IsUnknown() {
		m.Sni = fwHelper.StringPointerValueOrNull(item.SNI)
	}

	if m.QuotaLimit.IsUnknown() {
		m.QuotaLimit = flattenCngwLlmModelServiceQuotaLimit(ctx, item.QuotaLimit, types.ObjectNull(cngwLlmModelServiceQuotaLimitAttrTypes()), diags)
	}

	if m.ModelRewriteRules.IsUnknown() {
		m.ModelRewriteRules = flattenCngwLlmModelServiceModelRewriteRules(ctx, item.ModelRewriteRules, types.ListNull(cngwLlmModelServiceModelRewriteRuleAttrType()), diags)
	}

	if m.CustomProviderName.IsUnknown() {
		m.CustomProviderName = fwHelper.StringPointerValueOrNull(item.CustomProviderName)
	}

	if m.CustomProviderId.IsUnknown() {
		m.CustomProviderId = fwHelper.StringPointerValueOrNull(item.CustomProviderId)
	}

	if m.ExternalInstanceId.IsUnknown() {
		m.ExternalInstanceId = fwHelper.StringPointerValueOrNull(item.ExternalInstanceId)
	}

	if m.ExtParams.IsUnknown() {
		m.ExtParams = flattenCngwLlmModelServiceExtParams(ctx, item.ExtParams, types.ListNull(cngwLlmModelServiceExtParamAttrType()), diags)
	}

	if m.KeyRotationEnabled.IsUnknown() {
		m.KeyRotationEnabled = fwHelper.BoolValueOrNull(item.KeyRotationEnabled)
	}

	if m.KeyRotationPeriodDays.IsUnknown() {
		m.KeyRotationPeriodDays = fwHelper.Int64ValueFromUint(item.KeyRotationPeriodDays)
	}

	if m.SourceId.IsUnknown() {
		m.SourceId = fwHelper.StringPointerValueOrNull(item.SourceId)
	}

	if m.Namespace.IsUnknown() {
		m.Namespace = fwHelper.StringPointerValueOrNull(item.Namespace)
	}

	if m.ServiceName.IsUnknown() {
		m.ServiceName = fwHelper.StringPointerValueOrNull(item.ServiceName)
	}

	if m.Protocol.IsUnknown() {
		m.Protocol = fwHelper.StringPointerValueOrNull(item.Protocol)
	}

	if m.LoadBalanceConfig.IsUnknown() {
		m.LoadBalanceConfig = flattenCngwLlmModelServiceLoadBalanceConfig(ctx, item.LoadBalanceConfig, types.ObjectNull(cngwLlmModelServiceLoadBalanceConfigAttrTypes()), diags)
	}

	if m.SmartBalance.IsUnknown() {
		m.SmartBalance = flattenCngwLlmModelServiceSmartBalance(ctx, item.SmartBalance, types.ObjectNull(cngwLlmModelServiceSmartBalanceAttrTypes()), diags)
	}

	if m.LengthLimitConfig.IsUnknown() {
		m.LengthLimitConfig = flattenCngwLlmModelServiceLengthLimitConfig(ctx, item.LengthLimitConfig, types.ObjectNull(cngwLlmModelServiceLengthLimitConfigAttrTypes()), diags)
	}
}

// normalizeCngwLlmModelServiceComputedUnknowns rewrites unknown attributes to
// typed nulls so the model can be persisted into state before the read-back
// fills them with the cloud-side values.
func normalizeCngwLlmModelServiceComputedUnknowns(m *CngwLlmModelServiceResourceModel) {
	if m.SecretKeyIds.IsUnknown() {
		m.SecretKeyIds = types.ListNull(types.StringType)
	}

	if m.DefaultModel.IsUnknown() {
		m.DefaultModel = types.StringNull()
	}

	if m.EnableModelFallback.IsUnknown() {
		m.EnableModelFallback = types.BoolNull()
	}

	if m.ModelFallbackRule.IsUnknown() {
		m.ModelFallbackRule = types.ObjectNull(cngwLlmModelServiceModelFallbackRuleAttrTypes())
	}

	if m.EnableModelParamCheck.IsUnknown() {
		m.EnableModelParamCheck = types.BoolNull()
	}

	if m.ModelParamCheckRule.IsUnknown() {
		m.ModelParamCheckRule = types.ObjectNull(cngwLlmModelServiceModelParamCheckRuleAttrTypes())
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.UpstreamUrl.IsUnknown() {
		m.UpstreamUrl = types.StringNull()
	}

	if m.ConnectTimeout.IsUnknown() {
		m.ConnectTimeout = types.Int64Null()
	}

	if m.WriteTimeout.IsUnknown() {
		m.WriteTimeout = types.Int64Null()
	}

	if m.ReadTimeout.IsUnknown() {
		m.ReadTimeout = types.Int64Null()
	}

	if m.Retries.IsUnknown() {
		m.Retries = types.Int64Null()
	}

	if m.UpstreamUrlMode.IsUnknown() {
		m.UpstreamUrlMode = types.StringNull()
	}

	if m.Sni.IsUnknown() {
		m.Sni = types.StringNull()
	}

	if m.QuotaLimit.IsUnknown() {
		m.QuotaLimit = types.ObjectNull(cngwLlmModelServiceQuotaLimitAttrTypes())
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.ListNull(types.StringType)
	}

	if m.ModelRewriteRules.IsUnknown() {
		m.ModelRewriteRules = types.ListNull(cngwLlmModelServiceModelRewriteRuleAttrType())
	}

	if m.CustomProviderName.IsUnknown() {
		m.CustomProviderName = types.StringNull()
	}

	if m.CustomProviderId.IsUnknown() {
		m.CustomProviderId = types.StringNull()
	}

	if m.ExternalInstanceId.IsUnknown() {
		m.ExternalInstanceId = types.StringNull()
	}

	if m.ExtParams.IsUnknown() {
		m.ExtParams = types.ListNull(cngwLlmModelServiceExtParamAttrType())
	}

	if m.KeyRotationEnabled.IsUnknown() {
		m.KeyRotationEnabled = types.BoolNull()
	}

	if m.KeyRotationPeriodDays.IsUnknown() {
		m.KeyRotationPeriodDays = types.Int64Null()
	}

	if m.SourceId.IsUnknown() {
		m.SourceId = types.StringNull()
	}

	if m.Namespace.IsUnknown() {
		m.Namespace = types.StringNull()
	}

	if m.ServiceName.IsUnknown() {
		m.ServiceName = types.StringNull()
	}

	if m.Protocol.IsUnknown() {
		m.Protocol = types.StringNull()
	}

	if m.LoadBalanceConfig.IsUnknown() {
		m.LoadBalanceConfig = types.ObjectNull(cngwLlmModelServiceLoadBalanceConfigAttrTypes())
	}

	if m.SmartBalance.IsUnknown() {
		m.SmartBalance = types.ObjectNull(cngwLlmModelServiceSmartBalanceAttrTypes())
	}

	if m.LengthLimitConfig.IsUnknown() {
		m.LengthLimitConfig = types.ObjectNull(cngwLlmModelServiceLengthLimitConfigAttrTypes())
	}
}

// expandCngwLlmModelServiceModelFallbackRule converts model_fallback_rule into
// the SDK structure.
func expandCngwLlmModelServiceModelFallbackRule(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.CloudNativeAPIGatewayLLMModelFallbackRule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceModelFallbackRuleModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.CloudNativeAPIGatewayLLMModelFallbackRule{
		FallbackModels: fwHelper.PointersFromList[string](ctx, model.FallbackModels, diags),
	}
}

// flattenCngwLlmModelServiceModelFallbackRule converts the cloud
// ModelFallbackRule into the model object.
func flattenCngwLlmModelServiceModelFallbackRule(ctx context.Context, cloud *cngwv20230418.CloudNativeAPIGatewayLLMModelFallbackRule, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceModelFallbackRuleAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceModelFallbackRuleModel{
		FallbackModels: types.ListNull(types.StringType),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceModelFallbackRuleModel{
		FallbackModels: fwHelper.ListFromPointersOrPrev(ctx, types.StringType, cloud.FallbackModels, model.FallbackModels, diags),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwLlmModelServiceModelParamCheckRule converts model_param_check_rule
// into the SDK structure.
func expandCngwLlmModelServiceModelParamCheckRule(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.CloudNativeAPIGatewayLLMModelParamCheckInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceModelParamCheckRuleModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.CloudNativeAPIGatewayLLMModelParamCheckInfo{
		AllowModelList:                 fwHelper.PointersFromList[string](ctx, model.AllowModelList, diags),
		ModelValidationFailureStrategy: fwHelper.StringPointerFromValue(model.ModelValidationFailureStrategy),
	}
}

// flattenCngwLlmModelServiceModelParamCheckRule converts the cloud
// ModelParamCheckRule into the model object.
func flattenCngwLlmModelServiceModelParamCheckRule(ctx context.Context, cloud *cngwv20230418.CloudNativeAPIGatewayLLMModelParamCheckInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceModelParamCheckRuleAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceModelParamCheckRuleModel{
		AllowModelList:                 types.ListNull(types.StringType),
		ModelValidationFailureStrategy: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceModelParamCheckRuleModel{
		AllowModelList:                 fwHelper.ListFromPointersOrPrev(ctx, types.StringType, cloud.AllowModelList, model.AllowModelList, diags),
		ModelValidationFailureStrategy: fwHelper.StringValueOrPrevEmptyAsNull(cloud.ModelValidationFailureStrategy, model.ModelValidationFailureStrategy),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwLlmModelServiceQuotaLimit converts quota_limit into the SDK
// structure.
func expandCngwLlmModelServiceQuotaLimit(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWLLMQuotaLimit {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceQuotaLimitModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWLLMQuotaLimit{
		RPMLimit:             fwHelper.Int64PointerFromValue(model.RPMLimit),
		TPMLimit:             fwHelper.Int64PointerFromValue(model.TPMLimit),
		ConcurrentCountLimit: fwHelper.Int64PointerFromValue(model.ConcurrentCountLimit),
	}
}

// flattenCngwLlmModelServiceQuotaLimit converts the cloud QuotaLimit into the
// model object.
func flattenCngwLlmModelServiceQuotaLimit(ctx context.Context, cloud *cngwv20230418.AIGWLLMQuotaLimit, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceQuotaLimitAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceQuotaLimitModel{
		RPMLimit:             types.Int64Null(),
		TPMLimit:             types.Int64Null(),
		ConcurrentCountLimit: types.Int64Null(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceQuotaLimitModel{
		RPMLimit:             fwHelper.Int64ValueOrPrev(cloud.RPMLimit, model.RPMLimit),
		TPMLimit:             fwHelper.Int64ValueOrPrev(cloud.TPMLimit, model.TPMLimit),
		ConcurrentCountLimit: fwHelper.Int64ValueOrPrev(cloud.ConcurrentCountLimit, model.ConcurrentCountLimit),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwLlmModelServiceModelRewriteRules converts model_rewrite_rules into
// the SDK structure.
func expandCngwLlmModelServiceModelRewriteRules(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.AIGWModelRewriteRule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwLlmModelServiceModelRewriteRuleModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	rules := make([]*cngwv20230418.AIGWModelRewriteRule, 0, len(items))
	for _, item := range items {
		rules = append(rules, &cngwv20230418.AIGWModelRewriteRule{
			SourceModel: fwHelper.StringPointerFromValue(item.SourceModel),
			TargetModel: fwHelper.StringPointerFromValue(item.TargetModel),
		})
	}

	return rules
}

// flattenCngwLlmModelServiceModelRewriteRules converts the cloud
// ModelRewriteRules into the model list.
func flattenCngwLlmModelServiceModelRewriteRules(ctx context.Context, cloud []*cngwv20230418.AIGWModelRewriteRule, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := cngwLlmModelServiceModelRewriteRuleAttrType()
	if len(cloud) == 0 {
		return cngwLlmModelServiceEmptyListOrPrev(prev, elemType)
	}

	values := make([]CngwLlmModelServiceModelRewriteRuleModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		values = append(values, CngwLlmModelServiceModelRewriteRuleModel{
			SourceModel: fwHelper.StringPointerValueOrNull(item.SourceModel),
			TargetModel: fwHelper.StringPointerValueOrNull(item.TargetModel),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, elemType, values)
	diags.Append(listDiags...)

	return list
}

// expandCngwLlmModelServiceExtParams converts ext_params into the SDK structure.
func expandCngwLlmModelServiceExtParams(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cngwv20230418.KeyValue {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwLlmModelServiceExtParamModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	params := make([]*cngwv20230418.KeyValue, 0, len(items))
	for _, item := range items {
		params = append(params, &cngwv20230418.KeyValue{
			Key:   fwHelper.StringPointerFromValue(item.Key),
			Value: fwHelper.StringPointerFromValue(item.Value),
		})
	}

	return params
}

// flattenCngwLlmModelServiceExtParams converts the cloud ExtParams into the
// model list.
func flattenCngwLlmModelServiceExtParams(ctx context.Context, cloud []*cngwv20230418.KeyValue, prev types.List, diags *diag.Diagnostics) types.List {
	elemType := cngwLlmModelServiceExtParamAttrType()
	if len(cloud) == 0 {
		return cngwLlmModelServiceEmptyListOrPrev(prev, elemType)
	}

	values := make([]CngwLlmModelServiceExtParamModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		values = append(values, CngwLlmModelServiceExtParamModel{
			Key:   fwHelper.StringPointerValueOrNull(item.Key),
			Value: fwHelper.StringPointerValueOrNull(item.Value),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, elemType, values)
	diags.Append(listDiags...)

	return list
}

// expandCngwLlmModelServiceLoadBalanceConfig converts load_balance_config into
// the SDK structure.
func expandCngwLlmModelServiceLoadBalanceConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWLoadBalanceConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceLoadBalanceConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWLoadBalanceConfig{
		Algorithm: fwHelper.StringPointerFromValue(model.Algorithm),
	}
}

// flattenCngwLlmModelServiceLoadBalanceConfig converts the cloud
// LoadBalanceConfig into the model object.
func flattenCngwLlmModelServiceLoadBalanceConfig(ctx context.Context, cloud *cngwv20230418.AIGWLoadBalanceConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceLoadBalanceConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceLoadBalanceConfigModel{
		Algorithm: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceLoadBalanceConfigModel{
		Algorithm: fwHelper.StringValueOrPrevEmptyAsNull(cloud.Algorithm, model.Algorithm),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwLlmModelServiceSmartBalance converts smart_balance into the SDK
// structure.
func expandCngwLlmModelServiceSmartBalance(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWSmartBalanceConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceSmartBalanceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWSmartBalanceConfig{
		Algorithm: fwHelper.StringPointerFromValue(model.Algorithm),
	}
}

// flattenCngwLlmModelServiceSmartBalance converts the cloud SmartBalance into
// the model object.
func flattenCngwLlmModelServiceSmartBalance(ctx context.Context, cloud *cngwv20230418.AIGWSmartBalanceConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceSmartBalanceAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceSmartBalanceModel{
		Algorithm: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceSmartBalanceModel{
		Algorithm: fwHelper.StringValueOrPrevEmptyAsNull(cloud.Algorithm, model.Algorithm),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// expandCngwLlmModelServiceLengthLimitConfig converts length_limit_config into
// the SDK structure.
func expandCngwLlmModelServiceLengthLimitConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.AIGWLengthLimitConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwLlmModelServiceLengthLimitConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.AIGWLengthLimitConfig{
		EnableInputLimit: fwHelper.BoolPointerFromValue(model.EnableInputLimit),
		MaxInputChars:    fwHelper.Uint64PointerFromValue(model.MaxInputChars),
	}
}

// flattenCngwLlmModelServiceLengthLimitConfig converts the cloud
// LengthLimitConfig into the model object.
func flattenCngwLlmModelServiceLengthLimitConfig(ctx context.Context, cloud *cngwv20230418.AIGWLengthLimitConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwLlmModelServiceLengthLimitConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwLlmModelServiceLengthLimitConfigModel{
		EnableInputLimit: types.BoolNull(),
		MaxInputChars:    types.Int64Null(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwLlmModelServiceLengthLimitConfigModel{
		EnableInputLimit: fwHelper.BoolValueOrPrev(cloud.EnableInputLimit, model.EnableInputLimit),
		MaxInputChars:    fwHelper.Int64ValueFromUintOrPrev(cloud.MaxInputChars, model.MaxInputChars),
	}

	return cngwLlmModelServiceFlattenObject(ctx, attrTypes, merged, diags)
}

// cngwLlmModelServiceEmptyListOrPrev normalizes the "cloud has no members"
// case of a user-configurable list: null/unknown previous values become null,
// an explicitly configured empty list is preserved, and a non-empty previous
// value the cloud cleared becomes null so the next plan refreshes it.
func cngwLlmModelServiceEmptyListOrPrev(prev types.List, elemType attr.Type) types.List {
	if prev.IsNull() || prev.IsUnknown() {
		return types.ListNull(elemType)
	}

	if len(prev.Elements()) == 0 {
		return prev
	}

	return types.ListNull(elemType)
}

// cngwLlmModelServiceFlattenObject builds a nested object and normalizes an
// all-null object to a typed null so the state matches a configuration that
// omits the object.
func cngwLlmModelServiceFlattenObject(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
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
