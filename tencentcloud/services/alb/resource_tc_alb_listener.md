Provides a resource to manage an ALB (Application Load Balancer) listener.

Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-12345678"
  listener_name     = "tf-example-listener"
  listener_protocol = "HTTP"
  listener_port     = 80

  default_actions = [
    {
      type = "FORWARD_TO_TARGET_GROUP"

      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]

        target_group_sticky_session = {
          enabled = false
          timeout = 1000
        }
      }
    },
  ]

  idle_timeout    = 15
  request_timeout = 60

  gzip_enabled  = true
  http2_enabled = false

  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]
}
```

Import

ALB listeners can be imported using the composite id `load_balancer_id#listener_id`, e.g.

```
terraform import tencentcloud_alb_listener.example alb-12345678#lst-12345678
```
