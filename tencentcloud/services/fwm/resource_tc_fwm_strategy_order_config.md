Provides a resource to manage the receiver accounts and priority order of a Firewall Manager strategy.

Example Usage

```hcl
resource "tencentcloud_fwm_strategy_order_config" "example" {
  strategy_id = "s-12345"
  group_id    = "fg-67890"
  sequence    = 1

  receive_account = [
    {
      uin           = "100000000001"
      nickname      = "tf-example"
      receiver_type = 0
    }
  ]

  receive_group = ["agf-12345"]
}
```

Import

Firewall Manager strategy order config can be imported using the id, e.g.

```
terraform import tencentcloud_fwm_strategy_order_config.example s-12345
```
