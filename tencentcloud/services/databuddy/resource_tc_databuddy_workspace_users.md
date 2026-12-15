Provides a resource to manage DataBuddy workspace users.

Example Usage

```hcl
resource "tencentcloud_databuddy_workspace_users" "example" {
  workspace_id = "17973170604763378"
  user_uins    = ["1000000001", "1000000002"]
  role_ids     = ["920697039512612864"]
  tags = [
    {
      tag_id = "920697039512612865"
      values = [
        {
          tag_value_id = "920697039512612866"
        },
      ]
    },
  ]
}
```

Import

Databuddy workspace users can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_workspace_users.example 17973170604763378
```
