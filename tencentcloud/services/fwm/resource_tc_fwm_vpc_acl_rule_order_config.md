Provides a resource to apply the priority order of Firewall Manager VPC ACL rules. The list order of `rule_id_list` is the priority order.

~> **NOTE:** The priority order of ALL rules of one rule group must be managed by ONE single `tencentcloud_fwm_vpc_acl_rule_order_config` resource, with the full ordered list in `rule_id_list`. Do NOT declare multiple resources of this type for the same rule group, or the ordering will be overwritten by each apply.

Example Usage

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

Import

the priority order of Firewall Manager VPC ACL rules can be imported using the group_id, e.g.

```
terraform import tencentcloud_fwm_vpc_acl_rule_order_config.example fwmrg-y53zyyg7da
```
