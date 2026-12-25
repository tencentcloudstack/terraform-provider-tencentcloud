Provides a resource to manage a Cloud Native API Gateway LLM model API.

Example Usage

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

Import

Cloud Native API Gateway LLM model API can be imported using the composite id gateway_id#model_api_id, e.g.

```
terraform import tencentcloud_cngw_llm_model_api.example gateway-12345678#modelapi-12345678
```
