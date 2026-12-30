---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_start_training_task"
sidebar_current: "docs-tencentcloud-action-tione_start_training_task"
description: |-
  Provides an action to start a TI-ONE training task via the StartTrainingTask API. The StartTrainingTask API is asynchronous and returns no task id, so the action polls DescribeTrainingTask until the training task is started. This is a one-time operation; no cloud-side state is persisted.
---

# tencentcloud_tione_start_training_task

Provides an action to start a TI-ONE training task via the StartTrainingTask API. The StartTrainingTask API is asynchronous and returns no task id, so the action polls DescribeTrainingTask until the training task is started. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_tione_start_training_task" "example" {
  config {
    id            = "train-23091792777383936"
    ti_project_id = "tf-example-project"
    timeouts {
      invoke = "15m"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `id` - (Required, String) Training task ID.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the invoke operation.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StartTrainingTask](https://www.tencentcloud.com/search/?wd=StartTrainingTask&type=document&lang=en)

