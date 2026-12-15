---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workflows"
sidebar_current: "docs-tencentcloud-data_source-databuddy_workflows"
description: |-
  Use this data source to query the list of DataBuddy workflows.
---

# tencentcloud_databuddy_workflows

Use this data source to query the list of DataBuddy workflows.

## Example Usage

```hcl
data "tencentcloud_databuddy_workflows" "example" {
  workspace_id          = "wsp-12345abcde"
  workflow_name_keyword = "tf-example"
  workflow_names        = ["tf-example-workflow"]
  workflow_ids          = ["wf-12345"]
  run_user_uins         = ["1000000001"]
  label_key_ids         = ["lkey-12345"]
  label_value_ids       = ["lval-12345"]
  quick_selection_type  = "MY_FAVORITE"
  order_bys = [
    {
      direction = "DESC"
      name      = "CreateTime"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, String) Workspace ID, which can be obtained through ListWorkspaces. Required.
* `label_key_ids` - (Optional, List) Label key IDs, exact match, which can be obtained through label related APIs. Optional, multiple values (values are OR'ed).
* `label_value_ids` - (Optional, List) Label value IDs, exact match, which can be obtained through label related APIs. Optional, multiple values (values are OR'ed).
* `order_bys` - (Optional, List) Sort conditions, priority is expressed by the array order when multiple conditions are given. Optional. Sortable field whitelist: CreateTime.
* `quick_selection_type` - (Optional, String) Quick selection type. Optional, single value, currently only MY_FAVORITE (my favorites) is supported.
* `run_user_uins` - (Optional, List) UIN of the workflow runner, exact match. Optional, multiple values (values are OR'ed).
* `workflow_ids` - (Optional, List) Workflow IDs, exact match. Optional, multiple values (values are OR'ed). Refer to the Data return value of ListWorkflows.
* `workflow_name_keyword` - (Optional, String) Workflow name keyword, fuzzy matches WorkflowName. Optional, single value.
* `workflow_names` - (Optional, List) Workflow names, exact match. Optional, multiple values (values are OR'ed).

The `order_bys` object supports the following:

* `direction` - (Required, String) Sort direction, Asc (ascending) or Desc (descending), case insensitive.
* `name` - (Required, String) Sort field name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

              * `allowed_states` - Task runnable condition. Supported state values: - SUCCESS: success - FAILED: failed - UPSTREAM_FAILED: upstream failed - EXCLUDED: excluded from run. NOTE: this field may return null, indicating that no valid value can be obtained.
              * `upstream_task_id` - Upstream task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
              * `upstream_task_name` - Upstream task name. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `allowed_states` - Task runnable condition. Supported state values: - SUCCESS: success - FAILED: failed - UPSTREAM_FAILED: upstream failed - EXCLUDED: excluded from run. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `conditions` - Task run condition rule list. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `max_retry_times` - Maximum retry times, default 3. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `operator` - Logical operator OR / AND. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `retry_between_wait_time_unit` - Wait time unit between retries. Millisecond: MILLISECOND; second: SECOND; minute (default): MINUTE; hour: HOUR. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `retry_between_wait_time` - Wait time between retries, default 5. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `task_id` - Task ID, which can be obtained through ListWorkflowTasks. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `task_run_failure_retry_switch` - Retry switch when task run fails, default true. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `task_run_timeout_retry_switch` - Retry switch when task run times out, default false. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `upstream_task_id` - Upstream task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
            * `upstream_task_name` - Upstream task name. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `advanced_dependency_config` - Advanced dependency configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `allowed_states` - Task runnable condition. Supported state values: - SUCCESS: success - FAILED: failed - UPSTREAM_FAILED: upstream failed - EXCLUDED: excluded from run. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `conditions` - Task run condition rule list. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `depend_on_list` - Task dependency list. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `depend_on_run_condition` - Task dependency run condition. ALL_SUCCESS: all succeeded: all upstream dependent tasks have been executed and succeeded; ONE_SUCCESS: at least one succeeded: at least one upstream dependent task succeeded; NONE_FAILED: no failure currently: no dependent task failed and at least one dependent task is running; ALL_DONE: all done: all upstream dependent tasks have been executed and completed (whether succeeded or failed); ONE_FAILED: at least one failed: at least one upstream dependent task failed; ALL_FAILED: all failed: all upstream dependent tasks failed; ALL_DONE_AT_LEAST_ONE_SUCCESS: all upstream done with at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one succeeded, otherwise the run is skipped; ALL_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ONE_DONE: at least one done: as soon as one upstream task is done, the dependency is judged and succeeds if it passes, otherwise it still waits for upstream tasks; ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS: all upstream done with no failure and at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if none failed and at least one succeeded, otherwise the run is skipped; NONE_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ALL_DONE_AT_LEAST_ONE_FAILED: all upstream done with at least one failure: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one failed, otherwise the run is skipped; ADVANCED: configured when the run condition is in advanced mode. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `left_coordinate` - Task X coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `max_retry_times` - Maximum retry times, default 3. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `operator` - Logical operator OR / AND. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `resource_group_id` - Task resource group ID. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `resource_group_name` - Task resource group name. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `retry_between_wait_time_unit` - Wait time unit between retries. Millisecond: MILLISECOND; second: SECOND; minute (default): MINUTE; hour: HOUR. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `retry_between_wait_time` - Wait time between retries, default 5. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_id` - Task ID, which can be obtained through ListWorkflowTasks. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_id` - Task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_retry_strategy` - Task retry policy. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_run_failure_retry_switch` - Retry switch when task run fails, default true. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_run_timeout_retry_switch` - Retry switch when task run times out, default false. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `task_type_name` - Task type name, refer to the TaskTypeName field description of the TaskType data structure. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `top_coordinate` - Task Y coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `upstream_task_id` - Upstream task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `upstream_task_name` - Upstream task name. NOTE: this field may return null, indicating that no valid value can be obtained.
          * `workflow_id` - Workflow ID. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `advanced_dependency_config` - Advanced dependency configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `allowed_states` - Task runnable condition. Supported state values: - SUCCESS: success - FAILED: failed - UPSTREAM_FAILED: upstream failed - EXCLUDED: excluded from run. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `conditions` - Task run condition rule list. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `depend_on_list` - Task dependency list. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `depend_on_run_condition` - Task dependency run condition. ALL_SUCCESS: all succeeded: all upstream dependent tasks have been executed and succeeded; ONE_SUCCESS: at least one succeeded: at least one upstream dependent task succeeded; NONE_FAILED: no failure currently: no dependent task failed and at least one dependent task is running; ALL_DONE: all done: all upstream dependent tasks have been executed and completed (whether succeeded or failed); ONE_FAILED: at least one failed: at least one upstream dependent task failed; ALL_FAILED: all failed: all upstream dependent tasks failed; ALL_DONE_AT_LEAST_ONE_SUCCESS: all upstream done with at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one succeeded, otherwise the run is skipped; ALL_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ONE_DONE: at least one done: as soon as one upstream task is done, the dependency is judged and succeeds if it passes, otherwise it still waits for upstream tasks; ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS: all upstream done with no failure and at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if none failed and at least one succeeded, otherwise the run is skipped; NONE_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ALL_DONE_AT_LEAST_ONE_FAILED: all upstream done with at least one failure: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one failed, otherwise the run is skipped; ADVANCED: configured when the run condition is in advanced mode. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `inner_task` - Inner workflow task node. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `left_coordinate` - Task X coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `max_retry_times` - Maximum retry times, default 3. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `operator` - Logical operator OR / AND. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `resource_group_id` - Task resource group ID. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `resource_group_name` - Task resource group name. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `retry_between_wait_time_unit` - Wait time unit between retries. Millisecond: MILLISECOND; second: SECOND; minute (default): MINUTE; hour: HOUR. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `retry_between_wait_time` - Wait time between retries, default 5. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_id` - Task ID, which can be obtained through ListWorkflowTasks. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_id` - Task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_retry_strategy` - Task retry policy. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_run_failure_retry_switch` - Retry switch when task run fails, default true. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_run_timeout_retry_switch` - Retry switch when task run times out, default false. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `task_type_name` - Task type name, refer to the TaskTypeName field description of the TaskType data structure. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `top_coordinate` - Task Y coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `upstream_task_id` - Upstream task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `upstream_task_name` - Upstream task name. NOTE: this field may return null, indicating that no valid value can be obtained.
        * `workflow_id` - Workflow ID. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `advanced_dependency_config` - Advanced dependency configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `batch_wait_time` - Batch wait time. Format: number. Default value: 120. Unit: seconds; default 120 seconds (2 minutes); 60-3600 seconds (1-60 minutes); after files arrive, wait for this duration before triggering a run. If new files arrive during the wait, the timer restarts. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `conditions` - Task run condition rule list. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `cos_bucket` - COS bucket name where the matched file is located. Example: `dlc-sh-store-139153****`. Not filled in input; ignored if filled. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `cos_region` - COS region where the matched file is located. Example: `ap-shanghai`. Not filled in input; ignored if filled. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `depend_on_list` - Task dependency list. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `depend_on_run_condition` - Task dependency run condition. ALL_SUCCESS: all succeeded: all upstream dependent tasks have been executed and succeeded; ONE_SUCCESS: at least one succeeded: at least one upstream dependent task succeeded; NONE_FAILED: no failure currently: no dependent task failed and at least one dependent task is running; ALL_DONE: all done: all upstream dependent tasks have been executed and completed (whether succeeded or failed); ONE_FAILED: at least one failed: at least one upstream dependent task failed; ALL_FAILED: all failed: all upstream dependent tasks failed; ALL_DONE_AT_LEAST_ONE_SUCCESS: all upstream done with at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one succeeded, otherwise the run is skipped; ALL_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ONE_DONE: at least one done: as soon as one upstream task is done, the dependency is judged and succeeds if it passes, otherwise it still waits for upstream tasks; ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS: all upstream done with no failure and at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if none failed and at least one succeeded, otherwise the run is skipped; NONE_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ALL_DONE_AT_LEAST_ONE_FAILED: all upstream done with at least one failure: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one failed, otherwise the run is skipped; ADVANCED: configured when the run condition is in advanced mode. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `file_name_pattern` - File name matching rule. Examples: empty: all files within the current listening scope; `*.csv`: any file name ending with .csv; `orders_*.csv`: file names starting with orders_ and ending with .csv; `orders.csv`: exact match of orders.csv. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `file_storage_path` - File storage path. Example: `cosn://dlc-sh-store-139153****/test/`. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `inner_task` - Inner workflow task node. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `left_coordinate` - Task X coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `max_retry_times` - Maximum retry times, default 3. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `min_trigger_interval_time` - Minimum trigger interval time. Format: number. Default value: 300. Unit: seconds; default 300 seconds (5 minutes); 60-86400 seconds (1-1440 minutes); the minimum interval between two triggers. Files arriving within the period wait until the time ends before triggering a run. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `operator` - Logical operator OR / AND. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `recursive` - Whether to include subdirectories. Default value: false. Whether to recursively match subdirectories, default false. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `resource_group_id` - Task resource group ID. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `resource_group_name` - Task resource group name. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `retry_between_wait_time_unit` - Wait time unit between retries. Millisecond: MILLISECOND; second: SECOND; minute (default): MINUTE; hour: HOUR. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `retry_between_wait_time` - Wait time between retries, default 5. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_id` - Task ID, which can be obtained through ListWorkflowTasks. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_id` - Task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_retry_mode` - Retry mode of all tasks under this workflow, valid only when TriggerMode is CONTINUE_RUN. Enum values: onFailure: automatically retry on failure; never: never retry. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_retry_strategy` - Task retry policy. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_run_failure_retry_switch` - Retry switch when task run fails, default true. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_run_timeout_retry_switch` - Retry switch when task run times out, default false. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `task_type_name` - Task type name, refer to the TaskTypeName field description of the TaskType data structure. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `top_coordinate` - Task Y coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
      * `workflow_id` - Workflow ID. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `advanced_config` - Advanced configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `advanced_dependency_config` - Advanced dependency configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `config_mode` - Configuration mode. Common: COMMON; cron expression: CRON_EXPRESSION. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `crontab_expression` - Cron expression. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `cycle_type` - Cycle type. Supported types: ONEOFF_CYCLE: one-off; YEAR_CYCLE: year; MONTH_CYCLE: month; WEEK_CYCLE: week; DAY_CYCLE: day; HOUR_CYCLE: hour; MINUTE_CYCLE: minute; CRONTAB_CYCLE: crontab expression type. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `depend_on_list` - Task dependency list. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `depend_on_run_condition` - Task dependency run condition. ALL_SUCCESS: all succeeded: all upstream dependent tasks have been executed and succeeded; ONE_SUCCESS: at least one succeeded: at least one upstream dependent task succeeded; NONE_FAILED: no failure currently: no dependent task failed and at least one dependent task is running; ALL_DONE: all done: all upstream dependent tasks have been executed and completed (whether succeeded or failed); ONE_FAILED: at least one failed: at least one upstream dependent task failed; ALL_FAILED: all failed: all upstream dependent tasks failed; ALL_DONE_AT_LEAST_ONE_SUCCESS: all upstream done with at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one succeeded, otherwise the run is skipped; ALL_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ONE_DONE: at least one done: as soon as one upstream task is done, the dependency is judged and succeeds if it passes, otherwise it still waits for upstream tasks; ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS: all upstream done with no failure and at least one success: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if none failed and at least one succeeded, otherwise the run is skipped; NONE_SKIPPED: all upstream done with no skipped run: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ALL_DONE_AT_LEAST_ONE_FAILED: all upstream done with at least one failure: when all upstream dependent tasks reach a terminal state, the dependency is judged successful if at least one failed, otherwise the run is skipped; ADVANCED: configured when the run condition is in advanced mode. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `end_time` - Schedule end time, in milliseconds timestamp. Must be greater than StartTime. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `error_code_string` - Run error code. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `extra_info` - JSON format, used for reconciliation. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `file_arrival_config` - Workflow schedule file arrival configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `inner_task` - Inner workflow task node. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `label_key_id` - Label name ID, which can be obtained through label related APIs. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `label_key` - Label name. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `label_value_id` - Label value ID, which can be obtained through label related APIs. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `label_value` - Label value. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `left_coordinate` - Task X coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `resource_group_id` - Resource group ID. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `resource_group_id` - Task resource group ID. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `resource_group_name` - Resource group name. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `resource_group_name` - Task resource group name. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `resource_group_status` - Resource group status. Parameter format: 0 // unspecified 1 // pending creation 2 // creating 3 // running 4 // stopped 5 // stopping 6 // starting 7 // updating 8 // deleting 9 // deleted 10 // manually started / auto started (a task is submitted and auto start/stop is enabled) 11 // available: only exists in data computing type 12 // unavailable: only exists in data computing type 13 // failed. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `run_start_time` - Run start time, in milliseconds timestamp. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `run_state` - Run state. CREATE("initializing"), QUEUED("waiting"), PENDING("preparing"), RUNNING("running"), SKIPPED("skipped"), SUCCESS("succeeded"), FAILED("failed"), TERMINATING("terminating"), TERMINATED("terminated"), CANCELLED("manually terminated"), etc. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `scheduler_status` - Schedule status. Start: START, pause: PAUSE. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `scheduler_time_zone` - Schedule time zone. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `start_time` - Schedule effective time, in milliseconds timestamp. Must be less than EndTime. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `task_id` - Task ID. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `task_name` - Task name. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `task_retry_strategy` - Task retry policy. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `task_type_name` - Task type name, refer to the TaskTypeName field description of the TaskType data structure. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `top_coordinate` - Task Y coordinate. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `trigger_id` - Schedule configuration ID, which does not need to be passed in at creation and is generated by the server. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `trigger_mode` - Trigger mode. Time trigger: TIME_TRIGGER; continuous run: CONTINUE_RUN. Note: in TIME_TRIGGER mode, SchedulerStatus, SchedulerTimeZone, StartTime, EndTime, ConfigMode, CycleType and CrontabExpression are required; in CONTINUE_RUN mode, AdvancedConfig is required. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `workflow_id` - Workflow ID. NOTE: this field may return null, indicating that no valid value can be obtained.
    * `workflow_run_id` - Workflow run ID. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `bundle_id` - Unique identifier of the bundle bound to the workflow, empty when not bound. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `bundle_info` - Bundle information. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `create_time` - Creation time, in milliseconds timestamp. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `create_user_uin` - Creator UIN. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `description` - Description. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `git_branch` - Git branch information. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `git_config_id` - Git configuration ID. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `label_list` - Label list. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `owner_display_name` - Workflow owner display name. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `owner_user_name` - Workflow owner username. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `owner_user_uin` - Workflow owner UIN. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `permission` - Permission type. PERMISSION_TYPE_UNSPECIFIED: unspecified permission; MANAGE: management permission: includes all operation permissions; RUN: run permission: can execute the entity; VIEW: view permission: can view the entity content. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `resource_group_info_list` - Resource group information list. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `run_user_name` - Workflow runner username. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `run_user_uin` - Workflow runner UIN. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `task_list` - Workflow task node list. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `trigger` - Workflow schedule configuration. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `update_time` - Update time, in milliseconds timestamp. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `workflow_id` - Workflow ID. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `workflow_name` - Workflow name. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `workflow_run_list` - Workflow run status list. NOTE: this field may return null, indicating that no valid value can be obtained.
* `id` - ID of the data source, a random token.
* `items` - Workflow list. NOTE: this field may return null, indicating that no valid value can be obtained.


