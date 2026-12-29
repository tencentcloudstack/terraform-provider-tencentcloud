Provides a resource to manage an Organization policy.

Example Usage

```hcl
resource "tencentcloud_organization_policy" "example" {
  name        = "tf-example-policy"
  content     = "{\"version\":\"2.0\",\"statement\":[]}"
  type        = "SERVICE_CONTROL_POLICY"
  description = "created by terraform"
}
```

Import

Organization policy can be imported using the composite id policy_id#type, e.g.

```
terraform import tencentcloud_organization_policy.example 1001#SERVICE_CONTROL_POLICY
```
