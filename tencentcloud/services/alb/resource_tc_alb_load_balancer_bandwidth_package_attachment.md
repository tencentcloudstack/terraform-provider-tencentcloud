Provides a resource to attach a bandwidth package to an application load balancer instance.

Example Usage

```hcl
resource "tencentcloud_alb_load_balancer_bandwidth_package_attachment" "example" {
  load_balancer_id     = "alb-12345678"
  bandwidth_package_id = "bwp-12345678"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

Import

ALB load balancer bandwidth package attachment can be imported using the composite id `load_balancer_id#bandwidth_package_id`, e.g.

```
terraform import tencentcloud_alb_load_balancer_bandwidth_package_attachment.example alb-12345678#bwp-12345678
```
