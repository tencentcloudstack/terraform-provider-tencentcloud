Provides a resource to apply the priority order of Firewall Manager security group rules. The list order of `rule_id_list` is the priority order.

~> **NOTE:** The priority order of ALL rules of one rule group must be managed by ONE single `tencentcloud_fwm_security_group_rule_order_config` resource, with the full ordered list in `rule_id_list`. Do NOT declare multiple resources of this type for the same rule group, or the ordering will be overwritten by each apply.

Example Usage

```hcl
resource "tencentcloud_fwm_security_group_rule_order_config" "example" {
  group_id = "fwmrg-8wtdifyt"

  rule_id_list = [
    "1c7ef53b-0b11-47df-abb3-4ccd5a02dca0",
    "501c6dbb-0251-4a8c-815e-e248becbbca0",
    "20842ace-6ff6-4737-9f59-fae0b1137e82"
  ]
}
```

Import

the priority order of Firewall Manager security group rules can be imported using the group_id, e.g.

```
terraform import tencentcloud_fwm_security_group_rule_order_config.example fwmrg-8wtdifyt
```
