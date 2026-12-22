Provides a resource to manage the running state of an existing TI-ONE training task. Create and update call the StartTrainingTask or StopTrainingTask API according to the `running` switch (the write is skipped when the task is already in the desired state), read calls DescribeTrainingTask. Destroying this resource only removes it from state; the task keeps its current status.

Example Usage

```hcl
resource "tencentcloud_tione_training_task" "example" {
  id            = "train-123311"
  running       = true
  ti_project_id = "0"
  timeouts {
    create = "15m"
    update = "15m"
  }
}
```

Import

Tione training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-123311
```
