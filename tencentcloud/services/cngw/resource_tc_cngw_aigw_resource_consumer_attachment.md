Provides a resource to manage the authorization of an AI gateway resource consumer.

Example Usage

```hcl
resource "tencentcloud_cngw_aigw_resource_consumer_attachment" "example" {
  gateway_id    = "gateway-lgx7bdt1"
  resource_type = "ModelAPI"
  resource_id   = "resource-123456"
  consumer_id   = "consumer-123456"

  model_scopes = [
    {
      scope_type = "ALL"
    },
  ]
}
```

Import

CNGW AI gateway resource consumer attachment can be imported using the composite id gateway_id#resource_type#resource_id#consumer_id, e.g.

```
terraform import tencentcloud_cngw_aigw_resource_consumer_attachment.example gateway-lgx7bdt1#ModelAPI#resource-123456#consumer-123456
```
