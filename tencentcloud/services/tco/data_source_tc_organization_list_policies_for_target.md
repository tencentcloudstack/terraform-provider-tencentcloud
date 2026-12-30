Use this data source to query the list of policies associated with an organization target.

Example Usage

```hcl
data "tencentcloud_organization_list_policies_for_target" "example" {
  target_id   = 10083
  policy_type = "SERVICE_CONTROL_POLICY"
  keyword     = "tf-example"
}
```
