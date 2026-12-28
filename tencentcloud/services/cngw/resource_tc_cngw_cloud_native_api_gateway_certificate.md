Provides a resource to manage a CNGW cloud native API gateway certificate.

Example Usage

```hcl
resource "tencentcloud_cngw_cloud_native_api_gateway_certificate" "example" {
  gateway_id   = "gateway-12345678"
  cert_id      = "cert-12345678"
  bind_domains = ["example.com"]
  name         = "tf-example"
  cert_type    = "SVR"
  cert_usage   = "SERVER"
}
```

Import

CNGW cloud native API gateway certificate can be imported using the composite id `gateway_id#id`, e.g.

```
terraform import tencentcloud_cngw_cloud_native_api_gateway_certificate.example gateway-12345678#cert-12345678
```
