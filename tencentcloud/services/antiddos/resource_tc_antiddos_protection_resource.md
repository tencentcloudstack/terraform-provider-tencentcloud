Provides a resource to manage the protection resource of an Anti-DDoS protection instance.

Example Usage

```hcl
resource "tencentcloud_antiddos_protection_resource" "example" {
  protection_id     = "bgp-00000001"
  resource          = "qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345"
  conflict_strategy = "REJECT"
}
```

Import

Anti-DDoS protection resource can be imported using the composite id protection_id#resource, e.g.

```
terraform import tencentcloud_antiddos_protection_resource.example bgp-00000001#qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345
```
