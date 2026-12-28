Provides a resource to manage a CNGW secret key.

Example Usage

```hcl
resource "tencentcloud_cngw_secret_key" "example" {
  gateway_id    = "gateway-lgx7bdt1"
  generate_type = "System"
  name          = "tf-example-secret-key"
  resource_type = "ModelService"
  secret_type   = "ApiKey"
  description   = "created by terraform"
}
```

Import

CNGW secret key can be imported using the composite id `gateway_id#secret_key_id`, e.g.

```
terraform import tencentcloud_cngw_secret_key.example gateway-lgx7bdt1#secret-key-12345
```
