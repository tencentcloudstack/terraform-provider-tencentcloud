---
subcategory: "Firewall Manager(FWM)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_fwm_strategy_order_config"
sidebar_current: "docs-tencentcloud-resource-fwm_strategy_order_config"
description: |-
  Provides a resource to manage the receiver accounts and priority order of a Firewall Manager strategy.
---

# tencentcloud_fwm_strategy_order_config

Provides a resource to manage the receiver accounts and priority order of a Firewall Manager strategy.

## Example Usage

```hcl
resource "tencentcloud_fwm_strategy_order_config" "example" {
  strategy_id = "s-12345"
  group_id    = "fg-67890"
  sequence    = 1

  receive_account = [
    {
      uin           = "100000000001"
      nickname      = "tf-example"
      receiver_type = 0
    }
  ]

  receive_group = ["agf-12345"]
}
```

## Argument Reference

The following arguments are supported:

* `strategy_id` - (Required, String) Strategy ID the order configuration belongs to.
* `group_id` - (Optional, String) Rule group ID.
* `receive_account` - (Optional, Set) Dispatch rule receive accounts (tenant uins).
* `receive_group` - (Optional, Set) Dispatch rule receive account groups.
* `sequence` - (Optional, Int) Priority.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the strategy order config, same as the strategy_id locator attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeStrategies](https://www.tencentcloud.com/search/?wd=DescribeStrategies&type=document&lang=en)
  - [ModifyStrategy](https://www.tencentcloud.com/search/?wd=ModifyStrategy&type=document&lang=en)
* Read: [DescribeStrategies](https://www.tencentcloud.com/search/?wd=DescribeStrategies&type=document&lang=en)
* Update:
  - [DescribeStrategies](https://www.tencentcloud.com/search/?wd=DescribeStrategies&type=document&lang=en)
  - [ModifyStrategy](https://www.tencentcloud.com/search/?wd=ModifyStrategy&type=document&lang=en)

## Import

Firewall Manager strategy order config can be imported using the id, e.g.

```
terraform import tencentcloud_fwm_strategy_order_config.example s-12345
```

