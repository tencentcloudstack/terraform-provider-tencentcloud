Provides a resource to manage an Organization policy.

Example Usage

```hcl
resource "tencentcloud_organization_policy" "example" {
  content = jsonencode({
    tags = {
      created_by = {
        tag_key = {
          "@@assign" = "created_by"
        }
        tag_value = {
          "@@assign" = ["terraform1"]
        }
      }
    }
  })
  description = "tf测试"
  name        = "tftest"
  type        = "TAG_POLICY"
}
```

Import

Organization policy can be imported using the composite id policy_id#type, e.g.

```
terraform import tencentcloud_organization_policy.example 1001#SERVICE_CONTROL_POLICY
```
