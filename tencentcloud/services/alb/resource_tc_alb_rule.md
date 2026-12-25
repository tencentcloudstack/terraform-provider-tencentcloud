Provides a resource to manage an ALB forwarding rule.

Example Usage

```hcl
resource "tencentcloud_alb_rule" "example" {
  load_balancer_id = "alb-12345678"
  listener_id      = "lst-12345678"
  actions = [
    {
      order = 1
      type  = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]
      }
    },
  ]
  conditions = [
    {
      type        = "Path"
      path_config = ["/example"]
    },
  ]
  priority = 100

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

Import

ALB rule can be imported using the composite id load_balancer_id#listener_id#rule_id, e.g.

```
terraform import tencentcloud_alb_rule.example alb-12345678#lst-12345678#rule-12345678
```
