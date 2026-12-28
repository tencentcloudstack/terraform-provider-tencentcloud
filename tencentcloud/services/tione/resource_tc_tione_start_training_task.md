Provides a resource to start a TI-ONE training task. Create and update both call the StartTrainingTask API and wait for the task to reach the RUNNING status through DescribeTrainingTask, read calls DescribeTrainingTask. Destroying this resource only removes it from state; the cloud-side training task is not stopped.

Example Usage

```hcl
resource "tencentcloud_tione_start_training_task" "example" {
  training_task_id = "task-12345"
  ti_project_id    = "proj-12345"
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
