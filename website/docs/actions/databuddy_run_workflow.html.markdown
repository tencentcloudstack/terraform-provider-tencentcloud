---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_run_workflow"
sidebar_current: "docs-tencentcloud-action-databuddy_run_workflow"
description: |-
  Provides an action to run a DataBuddy workflow via the RunWorkflow API. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_databuddy_run_workflow

Provides an action to run a DataBuddy workflow via the RunWorkflow API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_databuddy_run_workflow" "example" {
  config {
    workspace_id = "ws-12345"
    workflow_id  = "wf-12345"
    run_type     = 1
    task_ids     = ["task-12345"]
  }
}
```

## Argument Reference

The following arguments are supported:

* `run_type` - (Required, Int) Run type. Required. Values: 1 normal run, 2 advanced run.
* `workflow_id` - (Required, String) Workflow ID, which can be obtained through ListWorkflows. Required.
* `workspace_id` - (Required, String) Workspace ID, which can be obtained through ListWorkspaces. Required.
* `advanced_params` - (Optional, List) Custom run parameters to fill in when the run type is advanced run.
* `idempotency_token` - (Optional, String) Idempotency token. Optional. Repeated requests with the same token trigger the run only once.
* `scheduled_time_config` - (Optional, Object) Scheduled time list configuration.
* `task_ids` - (Optional, List) Set of task IDs to run this time, which can be obtained through ListWorkflowTasks. If not specified, all tasks under the workflow are run by default.

The `advanced_params` object supports the following:

* `param_key` - (Optional, String) Parameter name. Note: this field may return null, which means that no valid value can be obtained.
* `param_value` - (Optional, String) Parameter value. Note: this field may return null, which means that no valid value can be obtained.

The `scheduled_time_config` object supports the following:

* `cycle_num` - (Optional, Int) Cycle step. Note: this field may return null, which means that no valid value can be obtained.
* `cycle_type` - (Optional, String) Cycle type. Enumeration values: DAY_CYCLE: day; HOUR_CYCLE: hour; MINUTE_CYCLE: minute; WEEK_CYCLE: week. Note: this field may return null, which means that no valid value can be obtained.
* `end_time` - (Optional, String) Scheduling effective end time. Parameter format: millisecond timestamp (UTC). Note: this field may return null, which means that no valid value can be obtained.
* `scheduled_time_zone` - (Optional, String) Scheduling time zone, in IANA time zone ID format. Note: this field may return null, which means that no valid value can be obtained.
* `start_time` - (Optional, String) Scheduling effective start time. Parameter format: millisecond timestamp (UTC). Note: this field may return null, which means that no valid value can be obtained.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke: [RunWorkflow](https://www.tencentcloud.com/document/api/1332/84749)

