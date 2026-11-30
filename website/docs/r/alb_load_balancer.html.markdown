---
subcategory: "Application Load Balancer(alb)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_load_balancer"
sidebar_current: "docs-tencentcloud-resource-alb_load_balancer"
description: |-
  Provides a resource to manage an Application Load Balancer instance.
---

# tencentcloud_alb_load_balancer

Provides a resource to manage an Application Load Balancer instance.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `address_type` - (Required, String) Network address type of the application load balancer. Valid values: `Internet` (the load balancer has a public IP address and its DNS domain resolves to the public IP, so it can be accessed from the public network) and `Intranet` (the load balancer has only a private IP address and its DNS domain resolves to the private IP, so it can be accessed only from the VPC where the load balancer resides).
* `load_balancer_billing_config` - (Required, Object) Billing configuration of the application load balancer instance.
* `vpc_id` - (Required, String) ID of the virtual private cloud (VPC).
* `zone_mappings` - (Required, List) List of availability zone and VPC subnet mappings. At most 10 availability zones can be added. If the current region supports two or more availability zones, at least two must be added.
* `address_ip_version` - (Optional, String) IP address version. Valid values are IPv4 and IPv6.
* `client_token` - (Optional, String) Client token used to guarantee the idempotency of the request. Generate a unique value from your client so that different requests use different values. ClientToken supports ASCII characters only.
* `delete_protection` - (Optional, Object) Deletion protection configuration.
* `dry_run` - (Optional, Bool) Whether to only pre-check the request. `true`: send a check request without creating an application load balancer instance; if the check fails, the corresponding error is returned, and if the check passes, the error code `DryRunOperation` is returned. `false` (default): send a normal request and perform the operation directly after passing the check.
* `internet_address_type` - (Optional, String) EIP address type. Valid values: `EIP` (ordinary elastic public IP), `AntiDDoSEIP` (Anti-DDoS EIP), `AnycastEIP` (accelerated EIP), `HighQualityEIP` (premium IP, supported only in Singapore and Hong Kong, China) and `ResidentialEIP` (native IP). The default is EIP.
* `load_balancer_name` - (Optional, String) Name of the application load balancer instance. It contains 1 to 80 characters and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).
* `tags` - (Optional, List) Tags.

The `delete_protection` object supports the following:

* `deletion_protection_enabled` - (Optional, Bool) Whether to enable deletion protection. When enabled, the instance can be prevented from being accidentally deleted. `true`: enable deletion protection; `false`: disable deletion protection.
* `reason` - (Optional, String) Reason for enabling modification protection. It contains 1 to 255 characters, must be Chinese and harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).

The `load_balancer_billing_config` object supports the following:

* `charge_type` - (Required, String) Billing type of the instance. Value `POSTPAID_BY_HOUR` means pay-as-you-go. This field may return null, indicating that no valid value can be obtained.
* `bandwidth_package_id` - (Optional, String) ID of the shared bandwidth package.

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

The `zone_mappings` object supports the following:

* `subnet_id` - (Required, String) ID of the subnet. This field may return null, indicating that no valid value can be obtained.
* `zone_id` - (Required, String) ID of the availability zone. At most 10 availability zones can be added. If the current region supports two or more availability zones, at least two must be added. You can call the DescribeZones API to obtain the information corresponding to the availability zone ID. This field may return null, indicating that no valid value can be obtained.
* `load_balancer_address` - (Optional, Object) ID of the EIP instance bound to the public network instance. This field may return null, indicating that no valid value can be obtained.

The `load_balancer_address` object of `zone_mappings` supports the following:

* `ipv4_address` - (Optional, List) IPv4 address list.
* `ipv6_address` - (Optional, List) IPv6 address list.

The `ipv4_address` object of `load_balancer_address` supports the following:

* `address_id` - (Optional, String) EIP AddressId.
* `address` - (Optional, String) IP address.

The `ipv6_address` object of `load_balancer_address` supports the following:

* `address_id` - (Optional, String) EIP AddressId.
* `address` - (Optional, String) IP address.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, which is the load balancer ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateLoadBalancer](https://www.tencentcloud.com/document/api/1311/84283)
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
* Read: [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
* Update:
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
  - [ModifyLoadBalancerAttributes](https://www.tencentcloud.com/document/api/1311/84286)
* Delete: [DeleteLoadBalancers](https://www.tencentcloud.com/document/api/1311/84285)

## Import

Application load balancer can be imported using the id, e.g.

```
terraform import tencentcloud_alb_load_balancer.example alb-12345678
```

