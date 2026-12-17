Provides a resource to manage the started state of an existing TI-ONE training task. Create and update both call the StartTrainingTask API (skipped when the task is already started), read calls DescribeTrainingTask. Destroying this resource only removes it from state; the training task keeps running.

Example Usage

```hcl
resource "tencentcloud_tione_training_task" "example" {
  id            = "train-123311"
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
