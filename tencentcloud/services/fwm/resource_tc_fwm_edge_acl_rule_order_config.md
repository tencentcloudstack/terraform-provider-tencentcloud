Provides a resource to apply the priority order of Firewall Manager edge ACL rules. The rules are split into the outbound and inbound directions, which are ordered independently; the list order of each list is the priority order within its direction.

~> **NOTE:** The priority order of ALL rules of one rule group must be managed by ONE single `tencentcloud_fwm_edge_acl_rule_order_config` resource, with the full ordered lists in `out_rule_id_list` and `in_rule_id_list`. Do NOT declare multiple resources of this type for the same rule group, or the ordering will be overwritten by each apply.

Example Usage

```hcl
resource "tencentcloud_fwm_edge_acl_rule_order_config" "example" {
  group_id = "fwmrg-vr5fcoshcl"
  out_rule_id_list = [
    "717fe3c4-ac4a-4941-a49a-1113f8bd345e",
    "c4cdcd62-6f4f-4394-903c-0e772aa55b7f",
    "1138b81b-4bd5-4149-9c3d-89d87e395305",

  ]

  in_rule_id_list = [
    "b5014236-56b6-460e-a244-8df318c8d411",
    "f3425445-1d12-4165-9670-67757f1649b6",
    "567fb38c-c7f8-47a6-ad8d-2baeb0bf3fce",
  ]
}
```

Import

the priority order of Firewall Manager edge ACL rules can be imported using the group_id, e.g.

```
terraform import tencentcloud_fwm_edge_acl_rule_order_config.example fwmrg-vr5fcoshcl
```
