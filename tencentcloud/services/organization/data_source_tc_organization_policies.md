Use this data source to query the list of Organization policies.

Example Usage

```hcl
data "tencentcloud_organization_policies" "example" {
  keyword     = "tf-example-policy"
  policy_type = "SERVICE_CONTROL_POLICY"
  scope       = "All"
}
```
