---
subcategory: "Firewall Manager(FWM)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_fwm_strategy_order_config"
sidebar_current: "docs-tencentcloud-resource-fwm_strategy_order_config"
description: |-
  Provides a resource to apply the priority order of Firewall Manager strategies. The strategies are split into the pre and post exec areas, which are ordered independently; the list order of each list is the priority order within its area.
---

# tencentcloud_fwm_strategy_order_config

Provides a resource to apply the priority order of Firewall Manager strategies. The strategies are split into the pre and post exec areas, which are ordered independently; the list order of each list is the priority order within its area.

~> **NOTE:** It is strongly recommended to manage the priority order of each product with exactly ONE `tencentcloud_fwm_strategy_order_config` resource: put the complete ordered lists of ALL strategies of that product into `pre_strategy_id_list` and `post_strategy_id_list`. If multiple resources of this type target the same product, each apply overwrites the ordering set by the others, and the final order depends on the apply sequence.

## Example Usage

```hcl
resource "tencentcloud_fwm_strategy_order_config" "example" {
  product = "cfw_edge_acl"
  pre_strategy_id_list = [
    "fwms-mdluv6r9",
    "fwms-3ri6oky4",
    "fwms-5uyi6dlv"
  ]

  post_strategy_id_list = [
    "fwms-2ttmpdph",
    "fwms-y237pdvs",
    "fwms-z3gdrn8i"
  ]
}
```

## Argument Reference

The following arguments are supported:

* `product` - (Required, String) Product the strategies belong to.
* `post_strategy_id_list` - (Optional, List) Ordered list of post strategy IDs. The list order is the priority order within the post area.
* `pre_strategy_id_list` - (Optional, List) Ordered list of pre strategy IDs. The list order is the priority order within the pre area.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the strategy order config, same as the product attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create: [ModifyStrategy](https://www.tencentcloud.com/search/?wd=ModifyStrategy&type=document&lang=en)
* Read: [DescribeStrategies](https://www.tencentcloud.com/search/?wd=DescribeStrategies&type=document&lang=en)
* Update: [ModifyStrategy](https://www.tencentcloud.com/search/?wd=ModifyStrategy&type=document&lang=en)

## Import

the priority order of Firewall Manager strategies can be imported using the product, e.g.

```
terraform import tencentcloud_fwm_strategy_order_config.example cfw_edge_acl
```

