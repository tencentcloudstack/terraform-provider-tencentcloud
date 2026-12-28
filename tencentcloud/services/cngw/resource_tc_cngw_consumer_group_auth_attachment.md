Provides a resource to attach a CNGW consumer group authorization to a gateway resource.

Example Usage

```hcl
resource "tencentcloud_cngw_consumer_group_auth_attachment" "example" {
  gateway_id        = "gateway-lgx7bdt1"
  resource_type     = "ModelAPI"
  resource_id       = "model-api-12345"
  consumer_group_id = "cg-12345"
}
```

Import

Cngw consumer group auth attachment can be imported using the composite id gateway_id#resource_type#resource_id#consumer_group_id, e.g.

```
terraform import tencentcloud_cngw_consumer_group_auth_attachment.example gateway-lgx7bdt1#ModelAPI#model-api-12345#cg-12345
```
