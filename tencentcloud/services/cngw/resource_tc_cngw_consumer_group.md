Provides a resource to manage a CNGW consumer group.

Example Usage

```hcl
resource "tencentcloud_cngw_consumer_group" "example" {
  gateway_id  = "gateway-lgx7bdt1"
  name        = "tf-example"
  status      = "Enable"
  description = "remark."
}
```

Import

CNGW consumer group can be imported using the composite id `gateway_id#consumer_group_id`, e.g.

```
terraform import tencentcloud_cngw_consumer_group.example gateway-lgx7bdt1#cg-3f9a8f8f9d6e4a1b8c2d7e6f5a4b3c2d
```
