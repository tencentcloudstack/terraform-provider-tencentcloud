---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workflow"
sidebar_current: "docs-tencentcloud-resource-databuddy_workflow"
description: |-
  Provides a resource to manage a DataBuddy workflow.
---

# tencentcloud_databuddy_workflow

Provides a resource to manage a DataBuddy workflow.

## Example Usage

```hcl
resource "tencentcloud_databuddy_workflow" "example" {
  workspace_id = "17973170604763378"
  base_info = {
    workflow_name = "tf-example-workflow"
    description   = "workflow created by terraform"
  }
  param_list = [
    {
      param_key   = "env"
      param_value = "prod"
    },
  ]
  label_list = [
    {
      label_key   = "owner"
      label_value = "terraform"
    },
  ]
  advance_config = {
    queuing_mode       = "ON"
    max_concurrent_num = 1
  }
}
```

## Argument Reference

The following arguments are supported:

* `base_info` - (Required, Object) Basic information of the workflow. Required; WorkflowName is required and unique within the workspace.
* `workspace_id` - (Required, String) Workspace ID, which can be obtained through ListWorkspaces. Required.
* `advance_config` - (Optional, Object) Advanced settings of the workflow.
* `alarm` - (Optional, Object) Alarm configuration of the workflow.
* `bundle_id` - (Optional, String) BundleId, which can be obtained through Bundle related APIs.
* `bundle_info` - (Optional, String) Bundle information.
* `git_branch` - (Optional, String) Git branch information.
* `git_config_id` - (Optional, String) Git configuration ID, which can be obtained through Git configuration related APIs.
* `label_list` - (Optional, List) Label list.
* `monitor_metric` - (Optional, Object) Monitoring metric configuration. Required if MONITOR_INDICATOR_ALARM is selected in the alarm conditions.
* `param_list` - (Optional, List) Parameter list of the workflow.
* `task_list` - (Optional, List) Task list of the workflow.
* `trigger` - (Optional, List) Scheduling configuration of the workflow.

The `advance_config` object supports the following:

* `max_concurrent_num` - (Optional, Int) Default is 1. Effective only when QueuingMode is ON; only positive integers are allowed, invalid values are automatically converted to 1.
* `queuing_mode` - (Optional, String) Queuing mode, ON (default) or OFF.

The `alarm` object supports the following:

* `alarm_groups` - (Optional, List) Alarm groups, at most 50.
* `alarm_monitor_type` - (Optional, String) Monitored object type of the alarm, such as workflow or task; currently supports 1. WORKFLOW 2. TASK.
* `do_not_disturb_until_the_last_retry` - (Optional, Bool) Do not disturb until the last retry, default false.
* `do_not_disturb_when_manually_terminated` - (Optional, Bool) Do not disturb when manually terminated, default false.
* `do_not_disturb_when_skipped` - (Optional, Bool) Do not disturb when skipped, default false.

The `alarm_groups` object of `alarm` supports the following:

* `alarm_conditions` - (Optional, List) Alarm condition list. Values: START, SUCCESS, FAILURE, MONITOR_INDICATOR_ALARM.
* `channel_id` - (Optional, String) Notification channel ID, which can be obtained through basic platform notification channel related APIs.
* `channel_name` - (Optional, String) Notification channel name, which can be a user group name or an email address.
* `channel_type` - (Optional, Int) Notification channel type. Values: 0 unspecified, 1 Email, 2 Webhook, 3 Teams, 4 Slack.
* `is_email_channel` - (Optional, Bool) Whether the email channel is enabled, default false.

The `base_info` object supports the following:

* `workflow_name` - (Required, String) Name of the workflow, no more than 1024 characters.
* `description` - (Optional, String) Description.
* `owner_user_name` - (Optional, String) Username of the workflow owner.
* `run_user_uin` - (Optional, String) UIN of the workflow runner.

The `label_list` object supports the following:

* `label_key_id` - (Optional, String) Label name ID, which can be obtained through label related APIs.
* `label_key` - (Optional, String) Label name.
* `label_value_id` - (Optional, String) Label value ID, which can be obtained through label related APIs.
* `label_value` - (Optional, String) Label value.

The `monitor_metric` object supports the following:

* `alarm_monitor_type` - (Optional, String) Monitored object type of the alarm, such as workflow or task; currently supports 1. WORKFLOW 2. TASK.
* `metrics` - (Optional, List) Monitoring metric list.

The `metrics` object of `monitor_metric` supports the following:

* `metric_type` - (Optional, String) Metric type, one of three: 1. RUN_DURATION 2. WAIT_DURATION 3. COMPLETION_TIME.
* `timeout_threshold` - (Optional, String) Timeout threshold, in milliseconds; for COMPLETION_TIME counted from 00:00 of the day.
* `warning_threshold` - (Optional, String) Warning threshold, in milliseconds; for COMPLETION_TIME counted from 00:00 of the day.

The `param_list` object supports the following:

* `param_key` - (Optional, String) Parameter name.
* `param_value` - (Optional, String) Parameter value.

The `task_list` object supports the following:

* `advanced_dependency_config` - (Optional, Object) Advanced run parameters of the task, configured when DependOnRunCondition is ADVANCED.
* `alarm` - (Optional, Object) Task alarm.
* `depend_on_list` - (Optional, List) Task dependencies.
* `depend_on_run_condition` - (Optional, String) Run condition of task dependencies: ALL_SUCCESS, ONE_SUCCESS, NONE_FAILED, ALL_DONE, ONE_FAILED, ALL_FAILED, ALL_DONE_AT_LEAST_ONE_SUCCESS, ALL_SKIPPED, ONE_DONE, ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS, NONE_SKIPPED, ALL_DONE_AT_LEAST_ONE_FAILED, ADVANCED.
* `description` - (Optional, String) Task description.
* `left_coordinate` - (Optional, Number) X coordinate of the task.
* `monitor_metric` - (Optional, Object) Monitoring metrics.
* `param_list` - (Optional, List) Task parameters.
* `resource_group_id` - (Optional, String) Compute resource group ID. Obtain compute resource values through ListComputeResourceOptions; ResourceTypes must be passed according to task type: DATA_INTEGRATION passes [1], PYTHON/NOTEBOOK/RAY_JOB/DATA_QUALITY/IF_ELSE pass [2], SQL passes [2,3]; other task types do not need this field.
* `task_name` - (Optional, String) Task name.
* `task_retry_strategy` - (Optional, Object) Task retry strategy.
* `task_type` - (Optional, Object) Task type.
* `top_coordinate` - (Optional, Number) Y coordinate of the task.

The `advanced_dependency_config` object of `task_list` supports the following:

* `conditions` - (Optional, List) Task run condition rule list.
* `operator` - (Optional, String) Logical operator: OR / AND.

The `conditions` object of `advanced_dependency_config` supports the following:

* `allowed_states` - (Optional, List) Allowed run states of the task: SUCCESS, FAILED, UPSTREAM_FAILED, EXCLUDED.
* `upstream_task_id` - (Optional, String) Upstream task ID.
* `upstream_task_name` - (Optional, String) Upstream task name.

The `alarm` object of `task_list` supports the following:

* `alarm_groups` - (Optional, List) Alarm groups, at most 50.
* `alarm_monitor_type` - (Optional, String) Monitored object type of the alarm, such as workflow or task; currently supports 1. WORKFLOW 2. TASK.
* `do_not_disturb_until_the_last_retry` - (Optional, Bool) Do not disturb until the last retry, default false.
* `do_not_disturb_when_manually_terminated` - (Optional, Bool) Do not disturb when manually terminated, default false.
* `do_not_disturb_when_skipped` - (Optional, Bool) Do not disturb when skipped, default false.

The `alarm_groups` object of `alarm` supports the following:

* `alarm_conditions` - (Optional, List) Alarm condition list. Values: START, SUCCESS, FAILURE, MONITOR_INDICATOR_ALARM.
* `channel_id` - (Optional, String) Notification channel ID, which can be obtained through basic platform notification channel related APIs.
* `channel_name` - (Optional, String) Notification channel name, which can be a user group name or an email address.
* `channel_type` - (Optional, Int) Notification channel type. Values: 0 unspecified, 1 Email, 2 Webhook, 3 Teams, 4 Slack.
* `is_email_channel` - (Optional, Bool) Whether the email channel is enabled, default false.

The `depend_on_list` object of `task_list` supports the following:

* `task_id` - (Optional, String) Task ID, which can be obtained through ListWorkflowTasks.
* `task_name` - (Optional, String) Task name.

The `monitor_metric` object of `task_list` supports the following:

* `alarm_monitor_type` - (Optional, String) Monitored object type of the alarm, such as workflow or task; currently supports 1. WORKFLOW 2. TASK.
* `metrics` - (Optional, List) Monitoring metric list.

The `metrics` object of `monitor_metric` supports the following:

* `metric_type` - (Optional, String) Metric type, one of three: 1. RUN_DURATION 2. WAIT_DURATION 3. COMPLETION_TIME.
* `timeout_threshold` - (Optional, String) Timeout threshold, in milliseconds; for COMPLETION_TIME counted from 00:00 of the day.
* `warning_threshold` - (Optional, String) Warning threshold, in milliseconds; for COMPLETION_TIME counted from 00:00 of the day.

The `param_list` object of `task_list` supports the following:

* `param_key` - (Optional, String) Parameter name.
* `param_value` - (Optional, String) Parameter value.

The `task_retry_strategy` object of `task_list` supports the following:

* `max_retry_times` - (Optional, Int) Maximum retry times, default 3.
* `retry_between_wait_time_unit` - (Optional, String) Unit of the wait time between retries: MILLISECOND, SECOND, MINUTE (default), HOUR.
* `retry_between_wait_time` - (Optional, Int) Wait time between retries, default 5.
* `task_run_failure_retry_switch` - (Optional, Bool) Retry switch when a task run fails, default true.
* `task_run_timeout_retry_switch` - (Optional, Bool) Retry switch when a task run times out, default false.

The `task_type` object of `task_list` supports the following:

* `notebook` - (Optional, Object) Notebook extension information.
* `runtime_property_list` - (Optional, List) Runtime property list; refer to the TaskType.RuntimePropertyList description.
* `task_type_name` - (Optional, String) Task type: SQL, DATA_INTEGRATION, NOTEBOOK, RUN_WORKFLOW, PYTHON, RAY_JOB, DATA_QUALITY, IF_ELSE or FOR_EACH.
* `task_type_property_list` - (Optional, List) Task extended property list; refer to the TaskType.TaskPropertyList description.

The `notebook` object of `task_type` supports the following:

* `display_path` - (Optional, String) Used for front-end display only, meaningless to the execution platform.
* `notebook_absolute_path` - (Optional, String) Absolute path of the notebook.
* `notebook_path` - (Optional, String) Relative path of the notebook.
* `source` - (Optional, String) Script source: SCRIPT_SOURCE_LOCAL, SCRIPT_SOURCE_GIT, SCRIPT_SOURCE_CFS, SCRIPT_SOURCE_COS or SCRIPT_SOURCE_WORKSPACE.

The `runtime_property_list` object of `task_type` supports the following:

* `property_key` - (Optional, String) Property key. An omitted or empty value makes the server silently ignore this property item, equivalent to the property being unconfigured.
* `property_value` - (Optional, String) Property value.

The `task_type_property_list` object of `task_type` supports the following:

* `property_key` - (Optional, String) Property key. An omitted or empty value makes the server silently ignore this property item, equivalent to the property being unconfigured.
* `property_value` - (Optional, String) Property value.

The `trigger` object supports the following:

* `advanced_config` - (Optional, Object) Advanced configuration.
* `config_mode` - (Optional, String) Configuration mode: COMMON (regular) or CRON_EXPRESSION (cron expression).
* `crontab_expression` - (Optional, String) Cron expression.
* `cycle_type` - (Optional, String) Cycle type: ONEOFF_CYCLE (one-off), YEAR_CYCLE (year), MONTH_CYCLE (month), WEEK_CYCLE (week), DAY_CYCLE (day), HOUR_CYCLE (hour), MINUTE_CYCLE (minute), CRONTAB_CYCLE (crontab expression).
* `end_time` - (Optional, String) End time of the schedule, in milliseconds timestamp. Must be greater than StartTime.
* `extra_info` - (Optional, String) JSON format, used for reconciliation.
* `file_arrival_config` - (Optional, Object) File arrival configuration for workflow scheduling.
* `scheduler_status` - (Optional, String) Scheduling status: START (started) or PAUSE (paused).
* `scheduler_time_zone` - (Optional, String) Scheduling time zone.
* `start_time` - (Optional, String) Effective time of the schedule, in milliseconds timestamp. Must be less than EndTime.
* `trigger_mode` - (Optional, String) Trigger mode: TIME_TRIGGER (scheduled trigger) or CONTINUE_RUN (continuous run). In TIME_TRIGGER mode SchedulerStatus, SchedulerTimeZone, StartTime, EndTime, ConfigMode, CycleType and CrontabExpression are required; in CONTINUE_RUN mode AdvancedConfig is required.

The `advanced_config` object of `trigger` supports the following:

* `task_retry_mode` - (Optional, String) Retry mode of all tasks under the workflow, only effective when TriggerMode is CONTINUE_RUN. Values: onFailure (automatically retry on failure), never (never retry).

The `file_arrival_config` object of `trigger` supports the following:

* `batch_wait_time` - (Optional, String) Batch wait time. Numeric value, default 120, unit seconds; default 120 seconds (2 minutes); range 60-3600 seconds (1-60 minutes); wait this duration after a file arrives before triggering a run.
* `cos_bucket` - (Optional, String) Name of the COS bucket containing the matched files. Do not pass on input; ignored if provided.
* `cos_region` - (Optional, String) COS region of the matched files. Do not pass on input; ignored if provided.
* `file_name_pattern` - (Optional, String) File name matching rule. Empty matches all files in the monitored range; *.csv matches any file name ending with .csv; orders_*.csv matches names starting with orders_ and ending with .csv; orders.csv matches exactly.
* `file_storage_path` - (Optional, String) File storage path, e.g. cosn://bucket/path/.
* `min_trigger_interval_time` - (Optional, String) Minimum trigger interval time. Numeric value, default 300, unit seconds; default 300 seconds (5 minutes); range 60-86400 seconds (1-1440 minutes); minimum interval between two triggers.
* `recursive` - (Optional, Bool) Whether to include subdirectories. Default: false. Whether to match subdirectories recursively, default false.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateWorkflow](https://www.tencentcloud.com/document/api/1332/84759)
  - [GetWorkflow](https://www.tencentcloud.com/document/api/1332/84757)
* Read: [GetWorkflow](https://www.tencentcloud.com/document/api/1332/84757)
* Update:
  - [GetWorkflow](https://www.tencentcloud.com/document/api/1332/84757)
  - [UpdateWorkflow](https://www.tencentcloud.com/document/api/1332/84747)
* Delete: [DeleteWorkflow](https://www.tencentcloud.com/document/api/1332/84758)

## Import

DataBuddy workflow can be imported using the composite id `workspace_id#workflow_id`, e.g.

```
terraform import tencentcloud_databuddy_workflow.example 17973170604763378#wf-12345
```

