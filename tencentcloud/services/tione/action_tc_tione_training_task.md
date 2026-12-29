Provides an action to stop a TI-ONE training task via the StopTrainingTask API. The action waits for the asynchronous stop to complete by polling DescribeTrainingTask until the task is stopped. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_tione_training_task" "example" {
  config {
    id            = "train-12345"
    ti_project_id = "tf-example-project"

    timeouts {
      invoke = "30m"
    }
  }
}
```
