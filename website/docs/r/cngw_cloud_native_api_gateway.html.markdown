---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_cloud_native_api_gateway"
sidebar_current: "docs-tencentcloud-resource-cngw_cloud_native_api_gateway"
description: |-
  Provides a resource to manage a CNGW cloud native API gateway.
---

# tencentcloud_cngw_cloud_native_api_gateway

Provides a resource to manage a CNGW cloud native API gateway.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `gateway_version` - (Required, String) Cloud native API gateway version. Reference values: `2.4.1`, `2.5.1`.
* `name` - (Required, String) Cloud native API gateway name, up to 60 characters.
* `node_config` - (Required, Object) Cloud native API gateway node configuration.
* `type` - (Required, String) Cloud native API gateway type. Currently only `kong` is supported.
* `vpc_config` - (Required, Object) Cloud native API gateway vpc configuration.
* `delete_protect` - (Optional, Bool) Whether to enable instance deletion protection. Default value: false.
* `description` - (Optional, String) Cloud native API gateway description, up to 120 characters.
* `enable_cls` - (Optional, Bool) Whether to enable CLS log. Default value: fasle.
* `enable_http_port` - (Optional, Bool) Whether to enable HTTP port 80 access.
* `engine_region` - (Optional, String) Actual region of the instance. Default value: ap-guangzhou.
* `feature_version` - (Optional, String) Product version. Valid values: `STANDARD` (standard edition), `PROFESSIONAL` (professional edition).
* `ingress_class_name` - (Optional, String) Ingress class name.
* `internet_config` - (Optional, Object) Public network configuration.
* `internet_max_bandwidth_out` - (Optional, Int) Public network outbound bandwidth, value range: [1,2048] Mbps.
* `internet_pay_mode` - (Optional, String) Public network billing mode. Valid values: `BANDWIDTH` and `TRAFFIC`, which mean billing by bandwidth and by traffic.
* `prom_id` - (Optional, String) Associated prometheus ID.
* `tags` - (Optional, Set) Tag list.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create operation.
* `trade_type` - (Optional, Int) Billing type. Reference values: 0: pay-as-you-go (default value); 1: prepaid (creating prepaid instances is not supported by the API yet).

The `internet_config` object supports the following:

* `description` - (Optional, String) Load balancer description.
* `internet_address_version` - (Optional, String) Public network address version. Valid values: `IPV4` and `IPV6`. Default value: `IPV4`.
* `internet_max_bandwidth_out` - (Optional, Int) Public network bandwidth.
* `internet_pay_mode` - (Optional, String) Public network billing type. Currently only `BANDWIDTH` is allowed. Default value: `BANDWIDTH`.
* `master_zone_id` - (Optional, String) Primary availability zone.
* `multi_zone_flag` - (Optional, Bool) Whether the load balancer spans multiple availability zones.
* `sla_type` - (Optional, String) Load balancer specification type. Supported values: `clb.c2.medium`, `clb.c3.small`, `clb.c3.medium`, `clb.c4.small`, `clb.c4.medium`, `clb.c4.large`, `clb.c4.xlarge`. If not specified, a shared instance is used.
* `slave_zone_id` - (Optional, String) Secondary availability zone.

The `node_config` object supports the following:

* `number` - (Required, Int) Node quantity, value range: 2-9.
* `specification` - (Required, String) Node specification, value range: `1c2g`, `2c4g`, `4c8g`, `8c16g`.

The `tags` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_value` - (Optional, String) Tag value.

The `vpc_config` object supports the following:

* `subnet_id` - (Optional, String) Subnet ID.
* `vpc_id` - (Optional, String) VPC ID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, the cloud native API gateway instance ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=CreateCloudNativeAPIGateway&type=document&lang=en)
  - [DescribeCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGateway&type=document&lang=en)
  - [ModifyCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGateway&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGateway&type=document&lang=en)
* Update:
  - [DescribeCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGateway&type=document&lang=en)
  - [ModifyCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGateway&type=document&lang=en)
* Delete: [DeleteCloudNativeAPIGateway](https://www.tencentcloud.com/search/?wd=DeleteCloudNativeAPIGateway&type=document&lang=en)

## Import

CNGW cloud native API gateway can be imported using the id, e.g.

```
terraform import tencentcloud_cngw_cloud_native_api_gateway.example gateway-12345678
```

