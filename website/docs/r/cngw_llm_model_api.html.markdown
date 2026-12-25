---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_llm_model_api"
sidebar_current: "docs-tencentcloud-resource-cngw_llm_model_api"
description: |-
  Provides a resource to manage a Cloud Native API Gateway LLM model API.
---

# tencentcloud_cngw_llm_model_api

Provides a resource to manage a Cloud Native API Gateway LLM model API.

## Example Usage

```hcl
resource "tencentcloud_cngw_llm_model_api" "example" {
  gateway_id            = "gateway-12345678"
  name                  = "tf-example-model-api"
  scene_type            = "Chat"
  request_protocol      = "openai"
  list_model_service_id = ["ms-12345678"]
  route_list = [
    {
      name    = "route-example"
      methods = ["POST"]
      paths   = ["/v1/chat/completions"]
    },
  ]
  base_path   = "/v1/openai"
  description = "created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) Gateway ID.
* `list_model_service_id` - (Required, Set) List of associated ModelService IDs, 1 to 10 items. Note: The field name is recommended to be changed to ModelServiceIds, and is currently retained for compatibility.
* `name` - (Required, String) Model API name, containing up to 60 characters. It must be unique within the same gateway.
* `request_protocol` - (Required, String) Request protocol (lowercase). Currently, only the following is supported: openai.
* `route_list` - (Required, List) Route list, containing at least 1 route. Each route includes Kong route attributes such as Methods, Paths, and Hosts.
* `scene_type` - (Required, String) Business scenario. Valid values: Chat: Chat; Image: Image (requires gateway version 3.9.3 or later).
* `base_path` - (Optional, String) Unified prefix path (optional). For example, /v1/openai.
* `cross_service_fallback_config` - (Optional, Object) Cross-service Fallback configuration. Required when EnableCrossServiceFallback=true.
* `description` - (Optional, String) Model API description, containing up to 200 characters.
* `enable_cross_service_fallback` - (Optional, Bool) Whether to enable cross-service Fallback. If enabled, CrossServiceFallbackConfig is required.
* `log_config` - (Optional, Object) Log output configuration (request/response payloads are written to LLM Log). Requires gateway version 3.9.4 or later.
* `match_headers` - (Optional, List) Header route matching rule. Currently, only Operator=exact is supported.
* `max_documents_config` - (Optional, Object) Advanced configuration for the maximum document count in the Rerank scenario.
* `model_name_route` - (Optional, Object) Entry routing configuration for selecting a model API based on the top-level model field in the request body. Passing an object enables this feature, and ModelNames must be a non-empty list. If not passed, this feature is disabled. It is used only for supported POST routes in the Chat scenario: /v1/chat/completions and /v1/responses of the openai protocol, or /v1/messages of the anthropic protocol. For public cloud, gateway version 3.9.8 or later is required. For TCS, version 3.9.6 or later is required.
* `model_service_route` - (Optional, Object) Multi-model service routing policy. AUTO intelligent compression is controlled by AutoRouteConfig.CompressionEnabled. Route modification is a full replacement, and if this switch is not passed, intelligent compression is considered disabled.
* `priority_schedule_config` - (Optional, Object) Request priority scheduling configuration.
* `sensitive_word_route` - (Optional, Object) Sensitive information routing configuration. PolicyIds can select up to 10 unique content security policies that are enabled and whose effective scope covers this model API.
* `standard_model_name` - (Optional, String) Top-level standard model name of a single-model API. It can be set only when ListModelServiceId contains one model service and ModelServiceRoute is not configured. In multi-model scenarios, configure it in the corresponding route or fallback entry. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.
* `tag_filter` - (Optional, Object) Tag filtering policy. Requires gateway version 3.9.4 or later.

The `cross_service_fallback_config` object supports the following:

* `fallback_service_chain` - (Required, List) Fallback service chain.
* `trigger_conditions` - (Required, Set) Trigger condition. Enumeration values: ServiceUnavailable: service unavailable; ConnectionTimeout: connection timed out; RateLimited: rate limited.
* `quota_fallback_trigger` - (Optional, Object) Quota downgrade trigger configuration.

The `fallback_service_chain` object of `cross_service_fallback_config` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `model_service_name` - (Optional, String) ModelService name.

The `quota_fallback_trigger` object of `cross_service_fallback_config` supports the following:

* `check_dimension` - (Optional, String) Check dimension policy. Enumeration values: AnyInsufficient: Triggered when either RPM or TPM is insufficient.; AllInsufficient: Triggered only when both RPM and TPM are insufficient.
* `threshold_percent` - (Optional, Int) Quota awareness threshold percentage (shared by RPM and TPM). Value range: [0, 99].

The `log_config` object supports the following:

* `enable_request_log_payloads` - (Optional, Bool) Whether to enable request payload logging.
* `enable_response_log_payloads` - (Optional, Bool) Whether to enable response payload logging.
* `request_log_payload_max_size` - (Optional, Int) Maximum bytes of the request body to be logged. Value range: [512, 1048576]. It is required when EnableRequestLogPayloads is set to true.
* `request_log_payload_mode` - (Optional, String) Request payload access log output mode. Valid values: raw: The body in the access log records the original client request.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.
* `request_log_payload_truncation_policy` - (Optional, String) Request Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.
* `response_log_payload_max_size` - (Optional, Int) Maximum bytes of the response body to be logged. Value range: [512, 1048576]. It is required when EnableResponseLogPayloads is set to true.
* `response_log_payload_mode` - (Optional, String) Upstream original payload access log output mode. Valid values: raw: The body in the access log records the original upstream response from the client.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.
* `response_log_payload_truncation_policy` - (Optional, String) Response Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.

The `match_headers` object supports the following:

* `key` - (Required, String) Key.
* `operator` - (Required, String) Operation type.
* `value` - (Required, String) Value.

The `max_documents_config` object supports the following:

* `enable_max_documents` - (Required, Bool) Enable the maximum document count limit.
* `max_document_value` - (Optional, Int) Maximum document count limit for the Rerank scenario.

The `model_name_route` object supports the following:

* `model_names` - (Optional, Set) List of model names and aliases. A model is enabled if the object exists.

The `model_service_route` object supports the following:

* `selected_types` - (Required, Set) Effective routing policy. The array must contain exactly one item. Top-level supports Weighted, ModelName, IntentRoute, LatencyPriority, TokenLengthRoute, CacheAwareRoute, and Auto. Secondary targets of TokenLengthRoute support ModelService, Weighted, and LatencyPriority. If Auto is selected, AutoRouteConfig must be filled in, and the gateway version must be 3.9.9 or later and support intelligent routing. When AUTO intelligent compression is enabled, the scenario must be text generation (Chat).
* `auto_route_config` - (Optional, Object) AUTO intelligent routing configuration. Required when SelectedTypes is Auto.
* `cache_aware_route_config` - (Optional, Object) Prefix cache-aware routing.
* `case_insensitive` - (Optional, Bool) Whether model name matching is case-insensitive. When enabled, the request model name is compared with the MatchModelName rule without case sensitivity during ModelName routing. This is supported only when the gateway version >= 3.9.9. For earlier versions, this field is returned as null.
* `intent_route_config` - (Optional, Object) Intent recognition.
* `latency_priority_config` - (Optional, Object) Delayed routing.
* `model_name_config` - (Optional, List) Model name routing configuration, up to 10 entries.
* `route_session_affinity_config` - (Optional, Object) Route session affinity configuration.
* `token_length_route_config` - (Optional, Object) token length route.
* `weighted_config` - (Optional, List) Weighted routing configuration, up to 10 entries.

The `auto_route_config` object of `model_service_route` supports the following:

* `confidence_threshold` - (Required, Number) Required for creation and modification. Valid range: 0-1.
* `default_model_service_id` - (Required, String) Default ModelService ID that belongs to this instance. Requests are forwarded to this service when no intent is matched, the confidence is below the threshold, or recognition fails.
* `intent_model_service_id` - (Required, String) ModelService ID used for intent recognition at runtime. It must belong to the current gateway.
* `rules` - (Required, List) At least 2 rules are required. Intents cannot be duplicated, and targets must cover at least 2 different model services. The maximum number of rules is validated against the AutoRouteRuleCount quota of the gateway instance.
* `compression_enabled` - (Optional, Bool) Whether to enable intelligent compression. Defaults to false. When enabled, the platform compresses tool result content based on built-in configurations and automatically selects a compressor based on the content type. CCR can retrieve the original text. The instance must be eligible for context compression. Otherwise, OperationDenied.OperationDenied is returned. When modifying the model API, full replacement is used. If this field is not passed, it is equivalent to disabling. When the routing policy is changed to a non-AUTO policy, this feature is automatically disabled. Query returns the current switch. For the effective progress, see CompressionStatus.
* `compression_error` - (Optional, String) Reason for intelligent compression failure. Read-only. Returned only in query responses and ignored during submission. When CompressionStatus is Failed, this field contains the desensitized failure reason, up to 256 characters. Otherwise, it is an empty string.
* `compression_status` - (Optional, String) Intelligent compression status. Read-only. Returned only in query responses and ignored during submission. Valid values: Disabled: Not enabled. Enabling: Being enabled (resource preparation and configuration delivery are in progress). Enabled: Effective. Disabling: Being disabled. Failed: Failed (see CompressionError for the reason).
* `default_model_service_name` - (Optional, String) Name of the default model service. Returned only in query responses and ignored during saving.
* `intent_model_service_name` - (Optional, String) Name of the intent recognition model service. Returned only in query responses and ignored during saving.

The `rules` object of `auto_route_config` supports the following:

* `model_service_id` - (Required, String) Target model service ID. It must belong to ListModelServiceId of this model API.
* `intent_code` - (Optional, String) Built-in intent code. Use either this parameter or IntentId. Enumeration values: Coder: Code writing; Math: Mathematical calculation; Translation: Translation; Flash: Quick Q&A; Complex: Complex reasoning.
* `intent_id` - (Optional, String) Custom intent ID. Use either this parameter or IntentCode.
* `intent_name` - (Optional, String) Display name of the intent. Returned only in query responses and ignored during saving.
* `model_name` - (Optional, String) Current specified model name of the target service. Returned only in query responses and ignored during saving.
* `model_service_name` - (Optional, String) Name of the target model service. Returned only in query responses and ignored during saving.
* `source` - (Optional, String) Rule source. If not specified, Manual is saved. Valid values: Recommend (intelligent recommendation) and Manual (manually added).

The `cache_aware_route_config` object of `model_service_route` supports the following:

* `candidates` - (Optional, List) List of model services for prefix cache-aware routing.

The `candidates` object of `cache_aware_route_config` supports the following:

* `model_service_id` - (Optional, String) ModelService ID.
* `model_service_name` - (Optional, String) ModelService name.

The `intent_route_config` object of `model_service_route` supports the following:

* `confidence_threshold` - (Required, Number) Confidence.
* `default_model_service_id` - (Required, String) Default service ID.
* `intent_model_service_id` - (Required, String) ID of the intent recognition model.
* `default_standard_model_name` - (Optional, String) Standard model name corresponding to the default routing target DefaultModelServiceId. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.
* `intent_standard_model_name` - (Optional, String) Standard model name corresponding to IntentModelServiceId that performs intent recognition. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.
* `rules` - (Optional, List) Rule.

The `rules` object of `intent_route_config` supports the following:

* `intent_code` - (Optional, String) Intent code. Enumeration values: Coder: code writing; Math: mathematical calculation; Translation: translation; Flash: quick Q&A; Complex: complex reasoning.
* `intent_id` - (Optional, String) Intent ID.
* `intent_name` - (Optional, String) Intent name.
* `model_service_id` - (Optional, String) ModelService ID.
* `standard_model_name` - (Optional, String) Standard model name corresponding to the target ModelServiceId in the current intent routing rule. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.
* `target` - (Optional, Object) Secondary routing configuration for intent routing.

The `target` object of `rules` supports the following:

* `selected_types` - (Required, Set) Policy for secondary routing.
* `latency_priority_config` - (Optional, Object) Delayed routing configuration.
* `weighted_config` - (Optional, List) Weighted routing configuration.

The `latency_priority_config` object of `target` supports the following:

* `latency_metric` - (Required, String) Latency metrics. Enumeration values: LLMLatency: LLM latency; NetworkLatency: network latency.
* `rules` - (Required, List) List of route rules.
* `route_mode` - (Optional, String) Routing policy. Valid values: FastMode: fast mode; BalanceMode: balanced mode.

The `rules` object of `latency_priority_config` supports the following:

* `model_service_id` - (Required, String) ModelService ID.

The `weighted_config` object of `target` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `weight` - (Required, Int) Weight value.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `latency_priority_config` object of `model_service_route` supports the following:

* `latency_metric` - (Required, String) Latency metrics. Enumeration values: LLMLatency: LLM latency; NetworkLatency: network latency.
* `rules` - (Required, List) List of route rules.
* `route_mode` - (Optional, String) Routing policy. Valid values: FastMode: fast mode; BalanceMode: balanced mode.

The `rules` object of `latency_priority_config` supports the following:

* `model_service_id` - (Required, String) ModelService ID.

The `model_name_config` object of `model_service_route` supports the following:

* `match_model_name` - (Required, String) Matched ModelService.
* `model_service_id` - (Required, String) ModelService ID.
* `rewrite_model_name` - (Optional, String) Rewrite model.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current model name matching routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `route_session_affinity_config` object of `model_service_route` supports the following:

* `enabled` - (Optional, Bool) Whether to enable session affinity.
* `header_name` - (Optional, String) Request header parameter name.
* `session_key_source` - (Optional, String) Affinity parameter type. Enumeration values: header: Request header; consumer: Consumer.
* `ttl_seconds` - (Optional, Int) Affinity validity period. Unit: seconds (s).

The `token_length_route_config` object of `model_service_route` supports the following:

* `default_encoding_name` - (Optional, String) Default tokenizer encoder. Enumeration values: o200k_base: OpenApi o200k_base; cl100k_base: OpenApi cl100k_base; p50k_base: OpenApi p50k_base; r50k_base: OpenApi r50k_base.
* `default_target` - (Optional, Object) Default secondary route to be executed when token counting fails, rules are empty, or no rules are matched (currently only one specified model route can be selected).
* `rules` - (Optional, List) Rule.

The `default_target` object of `token_length_route_config` supports the following:

* `selected_types` - (Required, Set) Effective routing algorithm type: weighted routing, model name routing, parameter routing, etc. Weighted/ModelName/Query (multiple values are reserved, but only one can be specified for now).
* `latency_priority_config` - (Optional, Object) Delayed routing.
* `model_service_config` - (Optional, Object) Specifies the model route (currently only used for sub-route selection during Token length-based routing).
* `weighted_config` - (Optional, List) Weighted routing configuration, up to 10 entries.

The `latency_priority_config` object of `default_target` supports the following:

* `latency_metric` - (Required, String) Latency metrics. Enumeration values: LLMLatency: LLM latency; NetworkLatency: network latency.
* `rules` - (Required, List) List of route rules.
* `route_mode` - (Optional, String) Routing policy. Valid values: FastMode: fast mode; BalanceMode: balanced mode.

The `rules` object of `latency_priority_config` supports the following:

* `model_service_id` - (Required, String) ModelService ID.

The `model_service_config` object of `default_target` supports the following:

* `model_service_name` - (Optional, String) ModelService name.

The `weighted_config` object of `default_target` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `weight` - (Required, Int) Weight value.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `rules` object of `token_length_route_config` supports the following:

* `max_token_length` - (Required, Int) Upper bound of the token length, inclusive.
* `min_token_length` - (Required, Int) Lower bound of the token length, inclusive. 0 is valid.
* `target` - (Required, Object) Secondary route to be executed when this segment is matched.

The `target` object of `rules` supports the following:

* `selected_types` - (Required, Set) Effective routing algorithm type: weighted routing, model name routing, parameter routing, etc. Weighted/ModelName/Query (multiple values are reserved, but only one can be specified for now).
* `latency_priority_config` - (Optional, Object) Delayed routing.
* `model_service_config` - (Optional, Object) Specifies the model route (currently only used for sub-route selection during Token length-based routing).
* `weighted_config` - (Optional, List) Weighted routing configuration, up to 10 entries.

The `latency_priority_config` object of `target` supports the following:

* `latency_metric` - (Required, String) Latency metrics. Enumeration values: LLMLatency: LLM latency; NetworkLatency: network latency.
* `rules` - (Required, List) List of route rules.
* `route_mode` - (Optional, String) Routing policy. Valid values: FastMode: fast mode; BalanceMode: balanced mode.

The `rules` object of `latency_priority_config` supports the following:

* `model_service_id` - (Required, String) ModelService ID.

The `model_service_config` object of `target` supports the following:

* `model_service_name` - (Optional, String) ModelService name.

The `weighted_config` object of `target` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `weight` - (Required, Int) Weight value.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `weighted_config` object of `model_service_route` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `weight` - (Required, Int) Weight value.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `priority_schedule_config` object supports the following:

* `enabled` - (Optional, Bool) Whether to enable priority scheduling. Enumeration values: true: Yes; false: No.

The `route_list` object supports the following:

* `name` - (Required, String) Service name.
* `id` - (Optional, String) Service ID.
* `methods` - (Optional, Set) HTTP Method.
* `paths` - (Optional, Set) Http Path.

The `sensitive_word_route` object supports the following:

* `enabled` - (Optional, Bool) Whether to enable the feature.
* `model_name_config` - (Optional, List) Route configuration by route name.
* `model_service_names` - (Optional, Set) The query API returns a list of model API names.
* `model_service_refs` - (Optional, Set) List of model API IDs.
* `selected_types` - (Optional, Set) Routing method. Valid values: Weighted: weighted routing; ModelName: routing by model name.
* `standard_model_name` - (Optional, String) Standard model name for direct selection of a single model in sensitive word routing. It can be set only when Enabled=true, SelectedTypes is empty, and ModelServiceRefs contains only one model service. When the Weighted or ModelName policy is used, enter the name in the corresponding configuration entry. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.
* `weighted_config` - (Optional, List) Weighted routing configuration.

The `model_name_config` object of `sensitive_word_route` supports the following:

* `match_model_name` - (Required, String) Matched ModelService.
* `model_service_id` - (Required, String) ModelService ID.
* `rewrite_model_name` - (Optional, String) Rewrite model.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current model name matching routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `weighted_config` object of `sensitive_word_route` supports the following:

* `model_service_id` - (Required, String) ModelService ID.
* `weight` - (Required, Int) Weight value.
* `standard_model_name` - (Optional, String) Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.

The `tag_filter` object supports the following:

* `match_strategy` - (Optional, String) Matching policy. Enumeration values: AND; OR.
* `tags` - (Optional, Set) Tag.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource. The value is formatted as `<gateway_id>#<model_api_id>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87406)
  - [DescribeCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87403)
* Read: [DescribeCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87403)
* Update:
  - [DescribeCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87403)
  - [ModifyCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87400)
* Delete: [DeleteCloudNativeAPIGatewayLLMModelAPI](https://www.tencentcloud.com/document/api/1310/87405)

## Import

Cloud Native API Gateway LLM model API can be imported using the composite id gateway_id#model_api_id, e.g.

```
terraform import tencentcloud_cngw_llm_model_api.example gateway-12345678#modelapi-12345678
```

