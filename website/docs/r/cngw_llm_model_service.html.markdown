---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_llm_model_service"
sidebar_current: "docs-tencentcloud-resource-cngw_llm_model_service"
description: |-
  Provides a resource to manage a CNGW LLM model service.
---

# tencentcloud_cngw_llm_model_service

Provides a resource to manage a CNGW LLM model service.

## Example Usage

```hcl
resource "tencentcloud_cngw_llm_model_service" "example" {
  gateway_id               = "gateway-lgx7bdt1"
  name                     = "tf-example"
  service_type             = "LLMService"
  model_provider           = "deepseek"
  model_protocol           = "OpenAI-Deepseek"
  model_selector           = "Specify"
  default_model            = "deepseek-v4-flash"
  enable_model_fallback    = true
  description              = "remark."
  upstream_url             = "https://api.deepseek.com"
  connect_timeout          = 10000
  write_timeout            = 60000
  read_timeout             = 60000
  retries                  = 0
  key_rotation_period_days = 90

  model_fallback_rule = {
    fallback_models = ["deepseek-flash", "deepseek-v4-pro"]
  }

  quota_limit = {
    rpm_limit              = 1000
    tpm_limit              = 2000
    concurrent_count_limit = 10
  }

  length_limit_config = {
    enable_input_limit = true
    max_input_chars    = 40000
  }
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) Gateway id.
* `model_protocol` - (Required, String) API protocol standard, which varies with the provider: OpenAI to OpenAI/v1, Anthropic to Anthropic/v1, and so on.
* `model_provider` - (Required, String) Model provider, options: OpenAI, Anthropic, Azure OpenAI, and so on.
* `model_selector` - (Required, String) Model selection mode, options: `Specify` (specified model), `PassThrough` (pass through the requested model).
* `name` - (Required, String) Service name, up to 60 characters. Chinese and English letters, digits and separators (`-`, `_`) are supported. It cannot start with a digit or a separator, and cannot end with a separator.
* `service_type` - (Required, String) Service type. Currently only LLMService is supported. Valid values: `LLMService`: large language model service.
* `connect_timeout` - (Optional, Int) Connection timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 10000.
* `custom_provider_id` - (Optional, String) Model custom provider ID.
* `custom_provider_name` - (Optional, String) Model custom provider name.
* `default_model` - (Optional, String) Default model. Required when the model selection mode is Specify.
* `description` - (Optional, String) Description.
* `enable_model_fallback` - (Optional, Bool) Enable model fallback. Required when the model selection mode is Specify.
* `enable_model_param_check` - (Optional, Bool) Enable model parameter validation, that is, whether to validate the model parameter passed by the client. Required when the model selection mode is PassThrough.
* `ext_params` - (Optional, List) Other parameters.
* `external_instance_id` - (Optional, String) External service source ID.
* `key_rotation_enabled` - (Optional, Bool) Key rotation switch.
* `key_rotation_period_days` - (Optional, Int) Key rotation period. Unit: day.
* `length_limit_config` - (Optional, Object) Content length limit configuration.
* `load_balance_config` - (Optional, Object) Load balance configuration.
* `model_fallback_rule` - (Optional, Object) Fallback model rule. Required when EnableSpecifyModelFallback is true.
* `model_param_check_rule` - (Optional, Object) Model validation information. Required when EnableModelParamCheck is true.
* `model_rewrite_rules` - (Optional, List) Parameter rewrite rules.
* `namespace` - (Optional, String) Namespace.
* `protocol` - (Optional, String) Protocol type, such as OpenAI and Custom.
* `quota_limit` - (Optional, Object) Quota limit at the model service level (RPM/TPM). Requires gateway version >= 3.9.4.
* `read_timeout` - (Optional, Int) Read timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 60000.
* `retries` - (Optional, Int) Retry count. Value range: [0, 5]. Unit: time. Default: 0.
* `secret_key_ids` - (Optional, List) Authentication token issued by the LLM provider.
* `service_name` - (Optional, String) Service name.
* `smart_balance` - (Optional, Object) Smart load balance configuration.
* `sni` - (Optional, String) SNI.
* `source_id` - (Optional, String) Source service ID.
* `tags` - (Optional, List) Tags.
* `upstream_url_mode` - (Optional, String) Path concatenation mode. Valid values: `FixedPath`: fixed path, `AutoConcat`: automatic concatenation.
* `upstream_url` - (Optional, String) Custom URL of the service provider.
* `write_timeout` - (Optional, Int) Write timeout. Value range: [1, 3600000]. Unit: millisecond. Default: 60000.

The `ext_params` object supports the following:

* `key` - (Optional, String) Key of the parameter.
* `value` - (Optional, String) Value of the parameter.

The `length_limit_config` object supports the following:

* `enable_input_limit` - (Optional, Bool) Whether to enable the input length limit.
* `max_input_chars` - (Optional, Int) Maximum number of input characters.

The `load_balance_config` object supports the following:

* `algorithm` - (Optional, String) Load balance type. Valid values: `RoundRobin`: round robin, `WeightedRoundRobin`: weighted round robin, `LeastConnections`: least connections, `Random`: random. Default: RoundRobin.

The `model_fallback_rule` object supports the following:

* `fallback_models` - (Optional, List) Fallback models, tried in order when the primary model is unavailable.

The `model_param_check_rule` object supports the following:

* `allow_model_list` - (Optional, List) List of allowed models.
* `model_validation_failure_strategy` - (Optional, String) Handling strategy when model parameter validation fails, options: `Return404` (return 404), `FallBackToDefaultModel` (fall back to the default model).

The `model_rewrite_rules` object supports the following:

* `source_model` - (Optional, String) Source model.
* `target_model` - (Optional, String) Target model.

The `quota_limit` object supports the following:

* `concurrent_count_limit` - (Optional, Int) Concurrent request limit.
* `rpm_limit` - (Optional, Int) Maximum number of requests per minute for this model service. 0 means no limit on this dimension.
* `tpm_limit` - (Optional, Int) Maximum number of tokens per minute for this model service. 0 means no limit on this dimension.

The `smart_balance` object supports the following:

* `algorithm` - (Optional, String) Load balance type. Valid values: `LeastRequests`: least running requests, `LeastQueued`: least queued requests, `LeastTTFT`: least TTFT, `LeastTPOT`: least TPOT.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `<GatewayId>#<ModelServiceId>`.
* `model_service_id` - ID of the model service.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87398)
  - [DescribeCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87396)
* Read: [DescribeCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87396)
* Update:
  - [DescribeCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87396)
  - [ModifyCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87394)
* Delete: [DeleteCloudNativeAPIGatewayLLMModelService](https://www.tencentcloud.com/document/api/1310/87397)

## Import

CNGW LLM model service can be imported using the composite id `gateway_id#model_service_id`, e.g.

```
terraform import tencentcloud_cngw_llm_model_service.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```

