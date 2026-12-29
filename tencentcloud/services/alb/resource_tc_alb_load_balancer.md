Provides a resource to manage an application load balancer instance.

Example Usage

```hcl
resource "tencentcloud_vpc" "example" {
  name       = "tf-example-vpc"
  cidr_block = "10.0.0.0/16"
}

resource "tencentcloud_subnet" "example" {
  vpc_id            = tencentcloud_vpc.example.id
  name              = "tf-example-subnet"
  cidr_block        = "10.0.1.0/24"
  availability_zone = "ap-guangzhou-3"
}

resource "tencentcloud_alb_load_balancer" "example" {
  address_type = "Internet"
  vpc_id       = tencentcloud_vpc.example.id

  load_balancer_billing_config = {
    charge_type = "POSTPAID_BY_HOUR"
  }

  zone_mappings = [
    {
      zone_id   = "ap-guangzhou-3"
      subnet_id = tencentcloud_subnet.example.id
    },
  ]

  address_ip_version = "IPv4"
  internet_address_type = "EIP"
  load_balancer_name    = "tf-example-alb"

  deletion_protection = {
    deletion_protection_enabled = false
  }

  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]

  modification_protection = {
    modification_protection_enabled = false
  }

  security_group_ids = ["sg-12345678"]

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

Import

Application load balancer can be imported using the id, e.g.

```
terraform import tencentcloud_alb_load_balancer.example alb-12345678
```
