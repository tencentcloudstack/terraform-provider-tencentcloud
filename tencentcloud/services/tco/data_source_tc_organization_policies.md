Use this data source to query the list of Organization policies.

Example Usage

```hcl
data "tencentcloud_organization_policies" "example" {
  keyword     = "tftest"
  policy_type = "TAG_POLICY"
  scope       = "All"
}
```
