Provides a resource to manage a TokenHub API key.

Example Usage

```hcl
resource "tencentcloud_tokenhub_api_key" "example" {
  api_key_name = "tf-example-api-key"
  platform     = "maas"
  bind_type    = "model_custom_endpoint_custom"
  bindings = [
    {
      resource_id   = "endpoint-12345"
      resource_type = "endpoint"
    },
  ]
  ip_whitelist = ["10.0.0.1", "10.0.0.0/24"]
  quotas = [
    {
      cycle_unit      = "d"
      cycle_credits   = "1000000"
      month_start_day = 1
    },
  ]
}
```

Import

TokenHub API key can be imported using the composite id `<ApiKeyId>#<Platform>`, e.g.

```
terraform import tencentcloud_tokenhub_api_key.example api-key-12345#maas
```
