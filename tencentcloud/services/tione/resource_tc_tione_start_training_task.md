Provides a resource to start or stop a TI-ONE training task. The status attribute selects the operation: RUNNING calls StartTrainingTask, STOPPED calls StopTrainingTask, and both wait for the task to reach the requested status through DescribeTrainingTask. When status is not configured the task keeps its cloud-side status and no write API is called. Destroying this resource only removes it from state; the cloud-side training task is not changed.

Example Usage

```hcl
resource "tencentcloud_tione_start_training_task" "example" {
  training_task_id = "task-12345"
  ti_project_id    = "proj-12345"
  status           = "RUNNING"
  timeouts {
    create = "30m"
    update = "30m"
  }
}
```

Import

Tione start training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_start_training_task.example task-12345
```
