---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_training_task"
sidebar_current: "docs-tencentcloud-action-tione_training_task"
description: |-
  Provides an action to stop a TI-ONE training task via the StopTrainingTask API. The action waits for the asynchronous stop to complete by polling DescribeTrainingTask until the task is stopped. This is a one-time operation; no cloud-side state is persisted.
---

# tencentcloud_tione_training_task

Provides an action to stop a TI-ONE training task via the StopTrainingTask API. The action waits for the asynchronous stop to complete by polling DescribeTrainingTask until the task is stopped. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_tione_training_task" "example" {
  config {
    id            = "train-12345"
    ti_project_id = "tf-example-project"

    timeouts {
      invoke = "30m"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `id` - (Required, String) Training task ID.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be specified when using a non-default workspace, and is not required when using the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the invoke operation.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke:
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
  - [StopTrainingTask](https://www.tencentcloud.com/search/?wd=StopTrainingTask&type=document&lang=en)

