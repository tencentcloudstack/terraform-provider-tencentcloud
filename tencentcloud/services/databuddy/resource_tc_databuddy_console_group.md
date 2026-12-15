Provides a resource to manage a DataBuddy console group.

Example Usage

```hcl
resource "tencentcloud_databuddy_console_group" "example" {
  group_name     = "tf-example-console-group"
  group_nickname = "tf-example"
  description    = "console group created by terraform"
}
```

Import

Databuddy console group can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_console_group.example 17676143448574812
```
