Provides a resource to manage a CNGW LLM model service.

Example Usage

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

Import

CNGW LLM model service can be imported using the composite id `gateway_id#model_service_id`, e.g.

```
terraform import tencentcloud_cngw_llm_model_service.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```
