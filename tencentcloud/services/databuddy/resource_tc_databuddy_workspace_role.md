Provides a resource to manage a DataBuddy workspace role.

Example Usage

```hcl
resource "tencentcloud_databuddy_workspace_role" "example" {
  workspace_id = "17973170604763378"
  basic_info = {
    name         = "tf-example-role"
    description  = "workspace role created by terraform"
    display_name = "TF Example Role"
  }
  permissions = [
    {
      module_id   = "104"
      permissions = "RWD"
    },
  ]
}
```

Import

Databuddy workspace role can be imported using the composite id `workspace_id#role_id`, e.g.

```
terraform import tencentcloud_databuddy_workspace_role.example 17973170604763378#869986134523174912
```
