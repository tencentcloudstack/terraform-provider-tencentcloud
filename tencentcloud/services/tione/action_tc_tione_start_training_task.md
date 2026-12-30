Provides an action to start a TI-ONE training task via the StartTrainingTask API. The StartTrainingTask API is asynchronous and returns no task id, so the action polls DescribeTrainingTask until the training task is started. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_tione_start_training_task" "example" {
  config {
    id            = "train-23091792777383936"
    ti_project_id = "tf-example-project"
    timeouts {
      invoke = "15m"
    }
  }
}
```
