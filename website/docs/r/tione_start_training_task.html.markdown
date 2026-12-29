---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_start_training_task"
sidebar_current: "docs-tencentcloud-resource-tione_start_training_task"
description: |-
  Provides a resource to start or stop a TI-ONE training task. The status attribute selects the operation: RUNNING calls StartTrainingTask, STOPPED calls StopTrainingTask, and both wait for the task to reach the requested status through DescribeTrainingTask. When status is not configured the task keeps its cloud-side status and no write API is called. Destroying this resource only removes it from state; the cloud-side training task is not changed.
---

# tencentcloud_tione_start_training_task

Provides a resource to start or stop a TI-ONE training task. The status attribute selects the operation: RUNNING calls StartTrainingTask, STOPPED calls StopTrainingTask, and both wait for the task to reach the requested status through DescribeTrainingTask. When status is not configured the task keeps its cloud-side status and no write API is called. Destroying this resource only removes it from state; the cloud-side training task is not changed.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `training_task_id` - (Required, String) Training task ID.
* `status` - (Optional, String) Training task status. Set `RUNNING` to start the task through StartTrainingTask or `STOPPED` to stop it through StopTrainingTask; when omitted, the status reported by the cloud is kept.
* `ti_project_id` - (Optional, String) TI workspace ID. A non-default workspace requires the workspace ID, while the default workspace does not.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, same as the training task id.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StartTrainingTask](https://www.tencentcloud.com/search/?wd=StartTrainingTask&type=document&lang=en)
  - [StopTrainingTask](https://www.tencentcloud.com/search/?wd=StopTrainingTask&type=document&lang=en)
* Read: [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
* Update:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StartTrainingTask](https://www.tencentcloud.com/search/?wd=StartTrainingTask&type=document&lang=en)
  - [StopTrainingTask](https://www.tencentcloud.com/search/?wd=StopTrainingTask&type=document&lang=en)

## Import

Tione start training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_start_training_task.example task-12345
```

