Provides a resource to start a TI-ONE training task. Create and update call StartTrainingTask and wait for the task to reach the RUNNING status through DescribeTrainingTask, read calls DescribeTrainingTask. Destroying the resource stops the task through StopTrainingTask when its status is still RUNNING and waits for STOPPED; the task itself is not deleted.

Example Usage

```hcl
resource "tencentcloud_tione_start_training_task" "example" {
  training_task_id = "task-12345"
  ti_project_id    = "proj-12345"
  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

Import

Tione start training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_start_training_task.example task-12345
```
