Provides a resource to manage an Application Load Balancer instance.

Example Usage

```hcl
resource "tencentcloud_alb_load_balancer" "example" {
  address_type = "Internet"
  vpc_id       = "vpc-12345678"

  load_balancer_billing_config = {
    charge_type = "POSTPAID_BY_HOUR"
  }

  zone_mappings = [
    {
      subnet_id = "subnet-12345678"
      zone_id   = "ap-guangzhou-1"
    }
  ]

  address_ip_version    = "IPv4"
  load_balancer_name    = "tf-test-alb"
  internet_address_type = "EIP"

  delete_protection = {
    deletion_protection_enabled = false
    reason                      = "managed by terraform"
  }

  tags = [
    {
      tag_key   = "environment"
      tag_value = "test"
    }
  ]
}
```

Import

Application load balancer can be imported using the id, e.g.

```
terraform import tencentcloud_alb_load_balancer.example alb-12345678
```
