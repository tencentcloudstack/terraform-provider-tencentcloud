---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_rerun_workflow_run"
sidebar_current: "docs-tencentcloud-action-databuddy_rerun_workflow_run"
description: |-
  Provides an action to rerun a DataBuddy workflow run via the RerunWorkflowRun API. This is a one-time operation; no cloud-side state is persisted.
---

# tencentcloud_databuddy_rerun_workflow_run

Provides an action to rerun a DataBuddy workflow run via the RerunWorkflowRun API. This is a one-time operation; no cloud-side state is persisted.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_databuddy_rerun_workflow_run" "example" {
  config {
    workspace_id    = "17623497097012366"
    workflow_id     = "af39770f-8090-435c-8121-b65bb20abf21"
    workflow_run_id = "af39770f-8090-435c-8121-b65bb20abf21_1797001332997_p079368bfe24609ca"
    run_type        = 1
    advanced_params = [
      {
        param_key   = "key1"
        param_value = "value1"
      },
    ]
    task_ids = ["f4ec3e79-7368-44c9-8b04-031fad7f1a76"]
    scheduled_time_config = {
      scheduled_time_zone = "Asia/Shanghai"
      start_time          = "1788228057000"
      end_time            = "1788400857000"
      cycle_type          = "DAY_CYCLE"
      cycle_num           = 1
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `run_type` - (Required, Int) Run type. Required. Values: 1 normal run, 2 advanced run.
* `workflow_id` - (Required, String) Workflow ID, which can be obtained through ListWorkflows. Required.
* `workflow_run_id` - (Required, String) Workflow run ID, which can be obtained through ListWorkflowRuns. Required.
* `workspace_id` - (Required, String) Workspace ID, which can be obtained through ListWorkspaces. Required.
* `advanced_params` - (Optional, List) Custom run parameters filled in when the run type is advanced run.
* `scheduled_time_config` - (Optional, Object) Scheduled time list configuration.
* `task_ids` - (Optional, List) Set of task IDs to rerun this time, which can be obtained through ListWorkflowTasks. If not passed, all tasks under the workflow are rerun by default.

The `advanced_params` object supports the following:

* `param_key` - (Optional, String) Parameter name. NOTE: this field may return null, indicating that no valid value can be obtained.
* `param_value` - (Optional, String) Parameter value. NOTE: this field may return null, indicating that no valid value can be obtained.

The `scheduled_time_config` object supports the following:

* `cycle_num` - (Optional, Int) Cycle step. NOTE: this field may return null, indicating that no valid value can be obtained.
* `cycle_type` - (Optional, String) Cycle type. Enum values: DAY_CYCLE: day; HOUR_CYCLE: hour; MINUTE_CYCLE: minute; WEEK_CYCLE: week. NOTE: this field may return null, indicating that no valid value can be obtained.
* `end_time` - (Optional, String) Schedule effective end time. Parameter format: millisecond timestamp (UTC). NOTE: this field may return null, indicating that no valid value can be obtained.
* `scheduled_time_zone` - (Optional, String) Schedule time zone, IANA time zone ID. NOTE: this field may return null, indicating that no valid value can be obtained.
* `start_time` - (Optional, String) Schedule effective start time. Parameter format: millisecond timestamp (UTC). NOTE: this field may return null, indicating that no valid value can be obtained.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke: [RerunWorkflowRun](https://www.tencentcloud.com/document/api/1332/84750)

