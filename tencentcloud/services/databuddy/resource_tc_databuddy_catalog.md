Provides a resource to manage a DataBuddy catalog.

Example Usage

```hcl
resource "tencentcloud_databuddy_catalog" "example" {
  workspace_id = "17973170604763378"
  name         = "tf-example-catalog"
  type         = "TABLE"
  comment      = "catalog created by terraform"
}
```
