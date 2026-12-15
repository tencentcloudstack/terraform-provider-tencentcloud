Provides a resource to manage the DataBuddy workspace group binding.

Example Usage

```hcl
resource "tencentcloud_databuddy_workspace_groups" "example" {
  workspace_id = "17973170604763378"
  group_id     = "17847100285324356"
  role_ids     = ["17847100285324357"]
  tags = [
    {
      tag_id = "17847100285324358"
      values = [
        {
          tag_value_id = "17847100285324359"
        },
      ]
    },
  ]
}
```

Import

Databuddy workspace groups can be imported using the composite id workspace_id#group_id, e.g.

```
terraform import tencentcloud_databuddy_workspace_groups.example 17973170604763378#17847100285324356
```
