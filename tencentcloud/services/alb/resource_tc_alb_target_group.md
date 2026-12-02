Provides a resource to manage an ALB target group.

Example Usage

```hcl
resource "tencentcloud_alb_target_group" "example" {
  target_type      = "Instance"
  vpc_id           = "vpc-12345"
  target_group_name = "tf-example-target-group"

  health_check_config = {
    health_check_enabled = true
    health_check_protocol = "HTTP"
    health_check_path     = "/health"
  }

  tags = [{
    tag_key   = "env"
    tag_value = "test"
  }]
}
```

Import

ALB target group can be imported using the id, e.g.

```
terraform import tencentcloud_alb_target_group.example lbtg-12345678
```
