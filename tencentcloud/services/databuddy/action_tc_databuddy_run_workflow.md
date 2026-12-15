Provides an action to run a DataBuddy workflow via the RunWorkflow API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_databuddy_run_workflow" "example" {
  config {
    workspace_id = "ws-12345"
    workflow_id  = "wf-12345"
    run_type     = 1
    task_ids     = ["task-12345"]
  }
}
```
