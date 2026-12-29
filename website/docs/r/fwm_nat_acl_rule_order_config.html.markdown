---
subcategory: "Firewall Manager(FWM)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_fwm_nat_acl_rule_order_config"
sidebar_current: "docs-tencentcloud-resource-fwm_nat_acl_rule_order_config"
description: |-
  Provides a resource to apply the priority order of Firewall Manager NAT ACL rules. The rules are split into the outbound and inbound directions, which are ordered independently; the list order of each list is the priority order within its direction.
---

# tencentcloud_fwm_nat_acl_rule_order_config

Provides a resource to apply the priority order of Firewall Manager NAT ACL rules. The rules are split into the outbound and inbound directions, which are ordered independently; the list order of each list is the priority order within its direction.

~> **NOTE:** The priority order of ALL rules of one rule group must be managed by ONE single `tencentcloud_fwm_nat_acl_rule_order_config` resource, with the full ordered lists in `out_rule_id_list` and `in_rule_id_list`. Do NOT declare multiple resources of this type for the same rule group, or the ordering will be overwritten by each apply.

## Example Usage

```hcl
resource "tencentcloud_fwm_nat_acl_rule_order_config" "example" {
  group_id = "fwmrg-in3q0qkq0n"

  out_rule_id_list = [
    "dee63c77-825b-4489-bae1-05a6feebd64a",
    "a5d69415-3e50-4849-8b43-9c36156e9780",
    "bddf297b-5374-4a23-9abe-cd6193b818ac"
  ]

  in_rule_id_list = [
    "f05ea537-aec7-4459-aaf8-df60bb9921c1",
    "36fbdfce-cb0c-447d-a0c5-6dfb294995be",
    "c4f2c256-9e1e-48ec-b58f-c3be0f6debae"
  ]
}
```

## Argument Reference

The following arguments are supported:

* `group_id` - (Required, String) ID of the rule group the rules belong to.
* `in_rule_id_list` - (Optional, List) Ordered list of inbound rule IDs (Direction = 1). The list order is the priority order within the inbound direction.
* `out_rule_id_list` - (Optional, List) Ordered list of outbound rule IDs (Direction = 0). The list order is the priority order within the outbound direction.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the NAT rule order config, same as the group_id attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeNatAclRules](https://www.tencentcloud.com/search/?wd=DescribeNatAclRules&type=document&lang=en)
  - [ModifyNatAclRule](https://www.tencentcloud.com/search/?wd=ModifyNatAclRule&type=document&lang=en)
* Read: [DescribeNatAclRules](https://www.tencentcloud.com/search/?wd=DescribeNatAclRules&type=document&lang=en)
* Update:
  - [DescribeNatAclRules](https://www.tencentcloud.com/search/?wd=DescribeNatAclRules&type=document&lang=en)
  - [ModifyNatAclRule](https://www.tencentcloud.com/search/?wd=ModifyNatAclRule&type=document&lang=en)

## Import

the priority order of Firewall Manager NAT ACL rules can be imported using the group_id, e.g.

```
terraform import tencentcloud_fwm_nat_acl_rule_order_config.example fwmrg-in3q0qkq0n
```

