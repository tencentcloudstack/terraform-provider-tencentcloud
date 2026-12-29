Provides a resource to manage an Anti-DDoS protection instance.

Example Usage

```hcl
resource "tencentcloud_antiddos_protection" "example" {
  name             = "tf-example-protection"
  protection_level = "advanced"
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    }
  ]
}
```

Import

Anti-DDoS protection instance can be imported using the id, e.g.

```
terraform import tencentcloud_antiddos_protection.example bgp-12345
```
