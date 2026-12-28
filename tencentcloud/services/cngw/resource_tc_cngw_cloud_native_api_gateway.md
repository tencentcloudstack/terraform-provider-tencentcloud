Provides a resource to manage a CNGW cloud native API gateway.

Example Usage

```hcl
resource "tencentcloud_cngw_cloud_native_api_gateway" "example" {
  name            = "tf-example-gateway"
  type            = "kong"
  gateway_version = "2.5.1"
  node_config = {
    specification = "2c4g"
    number        = 2
  }
  vpc_config = {
    vpc_id    = "vpc-12345678"
    subnet_id = "subnet-12345678"
  }
  description = "tf-example-description"
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    },
  ]
  enable_cls                 = false
  feature_version            = "STANDARD"
  internet_max_bandwidth_out = 10
  engine_region              = "ap-guangzhou"
  ingress_class_name         = "kong"
  trade_type                 = 0
  internet_config = {
    internet_address_version   = "IPV4"
    internet_pay_mode          = "BANDWIDTH"
    internet_max_bandwidth_out = 10
    description                = "tf-example-description"
    sla_type                   = "clb.c2.medium"
    multi_zone_flag            = false
    master_zone_id             = "ap-guangzhou-1"
    slave_zone_id              = "ap-guangzhou-2"
  }
  prom_id           = "prom-12345678"
  enable_http_port  = true
  delete_protect    = false
  internet_pay_mode = "BANDWIDTH"
  timeouts {
    create = "30m"
  }
}
```

Import

CNGW cloud native API gateway can be imported using the id, e.g.

```
terraform import tencentcloud_cngw_cloud_native_api_gateway.example gateway-12345678
```
