Use this data source to query the list of DataBuddy workflows.

Example Usage

```hcl
data "tencentcloud_databuddy_workflows" "example" {
  workspace_id          = "wsp-12345abcde"
  workflow_name_keyword = "tf-example"
  workflow_names        = ["tf-example-workflow"]
  workflow_ids          = ["wf-12345"]
  run_user_uins         = ["1000000001"]
  label_key_ids         = ["lkey-12345"]
  label_value_ids       = ["lval-12345"]
  quick_selection_type  = "MY_FAVORITE"
  order_bys = [
    {
      direction = "DESC"
      name      = "CreateTime"
    },
  ]
}
```
