---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_start_training_task"
sidebar_current: "docs-tencentcloud-resource-tione_start_training_task"
description: |-
  Provides a resource to start a TI-ONE training task. Create and update both call the StartTrainingTask API and wait for the task to reach the RUNNING status through DescribeTrainingTask, read calls DescribeTrainingTask. Destroying this resource only removes it from state; the cloud-side training task is not stopped.
---

# tencentcloud_tione_start_training_task

Provides a resource to start a TI-ONE training task. Create and update both call the StartTrainingTask API and wait for the task to reach the RUNNING status through DescribeTrainingTask, read calls DescribeTrainingTask. Destroying this resource only removes it from state; the cloud-side training task is not stopped.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `training_task_id` - (Required, String) Training task ID.
* `ti_project_id` - (Optional, String) TI workspace ID. A non-default workspace requires the workspace ID, while the default workspace does not.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, same as the training task id.
* `status` - Task status. Valid values: `SUBMITTING` (submitting), `PENDING` (queued), `STARTING` (starting), `RUNNING` (running), `STOPPING` (stopping), `STOPPED` (stopped), `SUCCEED` (completed), `FAILED` (abnormal), `SUBMIT_FAILED` (submit failed).

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StartTrainingTask](https://www.tencentcloud.com/search/?wd=StartTrainingTask&type=document&lang=en)
* Read: [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
* Update:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StartTrainingTask](https://www.tencentcloud.com/search/?wd=StartTrainingTask&type=document&lang=en)

## Import

Tione start training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_start_training_task.example task-12345
```

