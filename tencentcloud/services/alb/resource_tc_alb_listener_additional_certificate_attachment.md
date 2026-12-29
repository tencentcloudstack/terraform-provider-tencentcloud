Provides a resource to manage an additional certificate attached to an Application Load Balancer listener.

Example Usage

```hcl
resource "tencentcloud_alb_listener_additional_certificate_attachment" "example" {
  load_balancer_id = "alb-12345678"
  listener_id      = "lst-12345678"
  certificate_id   = "cert-12345678"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

Import

ALB listener additional certificate attachment can be imported using the composite id load_balancer_id#listener_id#certificate_id, e.g.

```
terraform import tencentcloud_alb_listener_additional_certificate_attachment.example alb-12345678#lst-12345678#cert-12345678
```
