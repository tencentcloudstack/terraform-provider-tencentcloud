---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_load_balancer"
sidebar_current: "docs-tencentcloud-resource-alb_load_balancer"
description: |-
  Provides a resource to manage an application load balancer instance.
---

# tencentcloud_alb_load_balancer

Provides a resource to manage an application load balancer instance.

## Example Usage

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

  address_ip_version    = "IPv4"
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

## Argument Reference

The following arguments are supported:

* `address_type` - (Required, String) Address type of the application load balancer. Valid values: `Internet` (the load balancer has a public IP address and the DNS domain name resolves to the public IP, so it can be accessed from the public network) and `Intranet` (the load balancer only has a private IP address and the DNS domain name resolves to the private IP, so it can only be accessed from the internal network of the VPC where the load balancer resides). Changed in place through ModifyLoadBalancerAddressType.
* `load_balancer_billing_config` - (Required, Object) Billing configuration of the application load balancer instance.
* `vpc_id` - (Required, String) ID of the private network. Changing it forces recreation.
* `zone_mappings` - (Required, Set) List of availability zone and private network subnet mappings. Up to 10 availability zones are supported. If the current region supports 2 or more availability zones, at least 2 availability zones must be added. No API can change the availability zones of an existing instance, so changing this attribute forces recreation.
* `address_ip_version` - (Optional, String) IP address version. Valid values: `IPv4` and `IPv6`. Changing it forces recreation.
* `deletion_protection` - (Optional, Object) Deletion protection configuration.
* `internet_address_type` - (Optional, String) EIP address type. Valid values: `EIP` (regular elastic public IP), `AntiDDoSEIP` (Anti-DDoS EIP), `AnycastEIP` (accelerated EIP), `HighQualityEIP` (premium IP, only supported in Singapore and Chinese Hong Kong) and `ResidentialEIP` (native IP). It defaults to `EIP` when not passed. Changing it forces recreation.
* `load_balancer_name` - (Optional, String) Name of the application load balancer instance. Length: 1~80 characters. It may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_). Changed in place through ModifyLoadBalancerAttributes.
* `modification_protection` - (Optional, Object) Modification protection settings. Changed in place through ModifyLoadBalancerModificationProtection.
* `security_group_ids` - (Optional, List) IDs of the security groups bound to the application load balancer instance. The order is significant: security groups are matched from top to bottom by priority, so this is an ordered list. Changed in place through SetLoadBalancerSecurityGroups.
* `tags` - (Optional, Set) Tags. Changing them forces recreation.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.

The `deletion_protection` object supports the following:

* `deletion_protection_enabled` - (Optional, Bool) Whether to enable deletion protection. Once enabled, the instance is protected from accidental deletion. `true`: enable deletion protection; `false`: disable deletion protection.
* `reason` - (Optional, String) Reason description for enabling deletion protection. Length: 1~255 characters. It must be composed of Chinese and harmless strings, and may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_).

The `load_balancer_billing_config` object supports the following:

* `charge_type` - (Required, String) Billing type of the instance. Valid value: `POSTPAID_BY_HOUR` (pay as you go). Note: this field may return null, indicating that no valid value can be obtained.
* `bandwidth_package_id` - (Optional, String) ID of the bandwidth package. The cloud answers the bound package id, so the attribute is Optional+Computed: a configuration that omits it keeps the cloud value instead of planning a diff back to null. A configured change forces recreation.

The `modification_protection` object supports the following:

* `modification_protection_enabled` - (Optional, Bool) Whether to enable modification protection. Once enabled, the instance is protected from accidental modification or deletion. `true`: enable modification protection; `false`: disable modification protection.
* `reason` - (Optional, String) Reason description for enabling modification protection. Length: 1~255 characters. It must be composed of Chinese and harmless strings, and may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_).

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

The `zone_mappings` object supports the following:

* `subnet_id` - (Required, String) ID of the subnet. Note: this field may return null, indicating that no valid value can be obtained.
* `zone_id` - (Required, String) ID of the availability zone. Up to 10 availability zones are supported. If the current region supports 2 or more availability zones, at least 2 availability zones must be added. The information of an availability zone ID can be obtained through the DescribeZones API. Note: this field may return null, indicating that no valid value can be obtained.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.

The `modification_protection` object exports the following:

* `operator_uin` - UIN of the operator that enabled the modification protection.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateLoadBalancer](https://www.tencentcloud.com/document/api/1311/84283)
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
  - [ModifyLoadBalancerModificationProtection](https://www.tencentcloud.com/document/api/1311/84249)
  - [SetLoadBalancerSecurityGroups](https://www.tencentcloud.com/document/api/1311/84247)
* Read: [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
* Update:
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
  - [ModifyLoadBalancerAddressType](https://www.tencentcloud.com/document/api/1311/84265)
  - [ModifyLoadBalancerAttributes](https://www.tencentcloud.com/document/api/1311/84286)
  - [ModifyLoadBalancerModificationProtection](https://www.tencentcloud.com/document/api/1311/84249)
  - [SetLoadBalancerSecurityGroups](https://www.tencentcloud.com/document/api/1311/84247)
* Delete:
  - [DeleteLoadBalancers](https://www.tencentcloud.com/document/api/1311/84285)
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)

## Import

Application load balancer can be imported using the id, e.g.

```
terraform import tencentcloud_alb_load_balancer.example alb-12345678
```

