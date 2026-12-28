Provides a resource to start or stop a TI-ONE training task according to the desired status. Create and update call StartTrainingTask (status RUNNING) or StopTrainingTask (status STOPPED) and wait for the task to reach that status through DescribeTrainingTask, read calls DescribeTrainingTask. Destroying this resource only removes it from state; the cloud-side training task keeps its current status.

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
