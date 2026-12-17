---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_training_task"
sidebar_current: "docs-tencentcloud-resource-tione_training_task"
description: |-
  Provides a resource to manage the started state of an existing TI-ONE training task. Create and update both call the StartTrainingTask API (skipped when the task is already started), read calls DescribeTrainingTask. Destroying this resource only removes it from state; the training task keeps running.
---

# tencentcloud_tione_training_task

Provides a resource to manage the started state of an existing TI-ONE training task. Create and update both call the StartTrainingTask API (skipped when the task is already started), read calls DescribeTrainingTask. Destroying this resource only removes it from state; the training task keeps running.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `id` - (Required, String) Training task ID.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be set when using a non-default workspace, and does not need to be set when using the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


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

Tione training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-123311
```

