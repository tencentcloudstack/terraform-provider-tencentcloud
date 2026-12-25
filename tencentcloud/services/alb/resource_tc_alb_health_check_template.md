Provides a resource to manage an ALB health check template.

Example Usage

```hcl
resource "tencentcloud_alb_health_check_template" "example" {
  health_check_template_name       = "tf-example-hct"
  health_check_protocol            = "HTTP"
  health_check_port                = 80
  health_check_interval            = 5
  health_check_timeout             = 2
  health_check_healthy_threshold   = 3
  health_check_unhealthy_threshold = 3
  health_check_method              = "GET"
  health_check_path                = "/health"
  health_check_host                = "example.com"
  health_check_http_version        = "HTTP1.1"
  health_check_codes               = ["http_2xx"]
  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]
}
```

Import

ALB health check template can be imported using the id, e.g.

```
terraform import tencentcloud_alb_health_check_template.example hct-12345678
```
