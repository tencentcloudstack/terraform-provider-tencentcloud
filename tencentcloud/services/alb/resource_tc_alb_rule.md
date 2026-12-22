Provides a resource to manage an ALB forwarding rule.

Example Usage

```hcl
resource "tencentcloud_alb_rule" "example" {
  load_balancer_id = "alb-12345678"
  listener_id      = "lst-12345678"
  actions = [
    {
      order = 1
      type  = "Forward"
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
