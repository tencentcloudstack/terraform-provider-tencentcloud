Provides a resource to manage a DataBuddy workspace.

Example Usage

```hcl
resource "tencentcloud_databuddy_workspace" "example" {
  workspace_name   = "tf-example-workspace"
  workspace_region = "ap-guangzhou"
  description      = "workspace created by terraform"
}
```

Import

Databuddy workspace can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_workspace.example wsp-12345
```
