Provides a resource to manage a CNGW LLM model service.

Example Usage

```hcl
resource "tencentcloud_cngw_llm_model_service" "example" {
  gateway_id        = "gateway-12345"
  name              = "tf-example-model-service"
  service_type      = "LLMService"
  model_provider    = "OpenAI"
  model_protocol    = "OpenAI/v1"
  model_selector    = "PassThrough"
  description       = "created by terraform"
  upstream_url      = "https://api.openai.com"
  upstream_url_mode = "FixedPath"
  connect_timeout   = 10000
  write_timeout     = 60000
  read_timeout      = 60000
  retries           = 0
  tags              = ["tf-example"]

  load_balance_config = {
    algorithm = "RoundRobin"
  }
}
```

Import

CNGW LLM model service can be imported using the composite id `gateway_id#model_service_id`, e.g.

```
terraform import tencentcloud_cngw_llm_model_service.example gateway-12345#model-service-67890
```
