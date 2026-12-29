Provides a resource to manage an application load balancer listener.

Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-12345678"
  listener_port     = 80
  listener_protocol = "HTTP"
  listener_name     = "tf-example-listener"

  default_actions = [
    {
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]
        target_group_sticky_session = {
          enabled = true
          timeout = 1000
        }
      }
      type = "TargetGroup"
    },
  ]

  certificate_ids = ["cert-12345678"]

  x_forwarded_for_config = {
    x_forwarded_for_mode = "append"
  }

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

Import

ALB listener can be imported using the composite id load_balancer_id#listener_id, e.g.

```
terraform import tencentcloud_alb_listener.example alb-12345678#lst-12345678
```
