Provides an action to rerun a DataBuddy workflow run via the RerunWorkflowRun API. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_databuddy_rerun_workflow_run" "example" {
  config {
    workspace_id    = "17623497097012366"
    workflow_id     = "af39770f-8090-435c-8121-b65bb20abf21"
    workflow_run_id = "af39770f-8090-435c-8121-b65bb20abf21_1797001332997_p079368bfe24609ca"
    run_type        = 1
    advanced_params = [
      {
        param_key   = "key1"
        param_value = "value1"
      },
    ]
    task_ids = ["f4ec3e79-7368-44c9-8b04-031fad7f1a76"]
    scheduled_time_config = {
      scheduled_time_zone = "Asia/Shanghai"
      start_time          = "1788228057000"
      end_time            = "1788400857000"
      cycle_type          = "DAY_CYCLE"
      cycle_num           = 1
    }
  }
}
```
