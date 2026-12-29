Provides a resource to manage a backend service bound to an ALB target group.

Example Usage

```hcl
resource "tencentcloud_alb_target_group_target" "example" {
  target_group_id = "lbtg-0zrnc9qa"
  target_ip       = "10.0.1.10"
  port            = 80
  weight          = 10

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

Import

ALB target group target can be imported using the composite id target_group_id#target_ip#port, e.g.

```
terraform import tencentcloud_alb_target_group_target.example lbtg-0zrnc9qa#10.0.1.10#80
```
