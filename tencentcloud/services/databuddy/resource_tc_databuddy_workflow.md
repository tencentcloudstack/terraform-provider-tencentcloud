Provides a resource to manage a DataBuddy workflow.

Example Usage

```hcl
resource "tencentcloud_databuddy_workflow" "example" {
  workspace_id = "17973170604763378"
  base_info = {
    workflow_name = "tf-example-workflow"
    description   = "workflow created by terraform"
  }
  param_list = [
    {
      param_key   = "env"
      param_value = "prod"
    },
  ]
  label_list = [
    {
      label_key   = "owner"
      label_value = "terraform"
    },
  ]
  advance_config = {
    queuing_mode       = "ON"
    max_concurrent_num = 1
  }
}
```

Import

DataBuddy workflow can be imported using the composite id `workspace_id#workflow_id`, e.g.

```
terraform import tencentcloud_databuddy_workflow.example 17973170604763378#wf-12345
```
