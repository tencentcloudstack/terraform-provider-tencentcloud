---
subcategory: "Firewall Manager(FWM)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_fwm_vpc_acl_rule_order_config"
sidebar_current: "docs-tencentcloud-resource-fwm_vpc_acl_rule_order_config"
description: |-
  Provides a resource to apply the priority order of Firewall Manager VPC ACL rules. The list order of `rule_id_list` is the priority order.
---

# tencentcloud_fwm_vpc_acl_rule_order_config

Provides a resource to apply the priority order of Firewall Manager VPC ACL rules. The list order of `rule_id_list` is the priority order.

~> **NOTE:** The priority order of ALL rules of one rule group must be managed by ONE single `tencentcloud_fwm_vpc_acl_rule_order_config` resource, with the full ordered list in `rule_id_list`. Do NOT declare multiple resources of this type for the same rule group, or the ordering will be overwritten by each apply.

## Example Usage

```hcl
resource "tencentcloud_fwm_vpc_acl_rule_order_config" "example" {
  group_id = "fwmrg-y53zyyg7da"

  rule_id_list = [
    "946a38ff-cceb-4736-933f-b022de1645ae",
    "630fee10-13be-4f5a-a929-d4c5348e6e3d",
    "848c758e-cc95-4ce7-8811-5941a9a4983d"
  ]
}
```

## Argument Reference

The following arguments are supported:

* `group_id` - (Required, String) ID of the rule group the rules belong to.
* `rule_id_list` - (Optional, List) Ordered list of rule IDs. The list order is the priority order.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the VPC rule order config, same as the group_id attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeVpcAclRules](https://www.tencentcloud.com/search/?wd=DescribeVpcAclRules&type=document&lang=en)
  - [ModifyVpcAclRule](https://www.tencentcloud.com/search/?wd=ModifyVpcAclRule&type=document&lang=en)
* Read: [DescribeVpcAclRules](https://www.tencentcloud.com/search/?wd=DescribeVpcAclRules&type=document&lang=en)
* Update:
  - [DescribeVpcAclRules](https://www.tencentcloud.com/search/?wd=DescribeVpcAclRules&type=document&lang=en)
  - [ModifyVpcAclRule](https://www.tencentcloud.com/search/?wd=ModifyVpcAclRule&type=document&lang=en)

## Import

the priority order of Firewall Manager VPC ACL rules can be imported using the group_id, e.g.

```
terraform import tencentcloud_fwm_vpc_acl_rule_order_config.example fwmrg-y53zyyg7da
```

