Use this data source to query the list of targets associated with a specified policy.

Example Usage

```hcl
data "tencentcloud_organization_list_targets_for_policy" "example" {
  policy_id   = 12345
  target_type = "All"
}
```
