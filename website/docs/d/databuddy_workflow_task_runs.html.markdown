---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workflow_task_runs"
sidebar_current: "docs-tencentcloud-data_source-databuddy_workflow_task_runs"
description: |-
  Use this data source to query the list of workflow task runs.
---

# tencentcloud_databuddy_workflow_task_runs

Use this data source to query the list of workflow task runs.

## Example Usage

```hcl
data "tencentcloud_databuddy_workflow_task_runs" "example" {
  workspace_id = "wsp-gz1un0f0"
  task_id      = "task-12345"
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, String) Workspace ID, which can be obtained via ListWorkspaces. Required.
* `task_id` - (Optional, String) Task ID, which can be obtained via ListWorkflowTasks. Optional, exact match. At least one of TaskId and WorkflowRunId must be passed: when only TaskId is passed, the entire run history of the task is queried.
* `workflow_run_id` - (Optional, String) Workflow run ID, which can be obtained via ListWorkflowRuns. Optional, exact match. At least one of TaskId and WorkflowRunId must be passed: when only WorkflowRunId is passed, all task runs under this workflow run are queried.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

        * `error_code_string` - Error code. Note: this field may return null, indicating that no valid values can be obtained.
        * `iteration_index` - Iteration index. Note: this field may return null, indicating that no valid values can be obtained.
        * `run_cost_time` - Run duration, in seconds. Note: this field may return null, indicating that no valid values can be obtained.
        * `run_end_time` - Run end time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
        * `run_start_time` - Run start time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
        * `run_state` - Run state. Note: this field may return null, indicating that no valid values can be obtained.
        * `task_params` - Run parameters. Note: this field may return null, indicating that no valid values can be obtained.
        * `workflow_task_run_id` - Task run ID. Note: this field may return null, indicating that no valid values can be obtained.
      * `allowed_states` - Task runnable conditions. Supported state values: - SUCCESS: succeeded - FAILED: failed - UPSTREAM_FAILED: upstream failed - EXCLUDED: excluded from running. Note: this field may return null, indicating that no valid values can be obtained.
      * `count` - Count of the enum item. Note: this field may return null, indicating that no valid values can be obtained.
      * `error_code_string` - Error code. Note: this field may return null, indicating that no valid values can be obtained.
      * `inner_task_run` - Embedded workflow inner task run. Note: this field may return null, indicating that no valid values can be obtained.
      * `iteration_index` - Iteration index. Note: this field may return null, indicating that no valid values can be obtained.
      * `label_key` - Enum label key. Note: this field may return null, indicating that no valid values can be obtained.
      * `label_value` - Enum label value. Note: this field may return null, indicating that no valid values can be obtained.
      * `run_cost_time` - Run duration, in seconds. Note: this field may return null, indicating that no valid values can be obtained.
      * `run_end_time` - Run end time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
      * `run_start_time` - Run start time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
      * `run_state` - Run state (refer to the workflow run state enumeration). Note: this field may return null, indicating that no valid values can be obtained.
      * `upstream_task_id` - Upstream task ID. Note: this field may return null, indicating that no valid values can be obtained.
      * `upstream_task_name` - Upstream task name. Note: this field may return null, indicating that no valid values can be obtained.
      * `workflow_params` - Run parameters. Note: this field may return null, indicating that no valid values can be obtained.
      * `workflow_run_id` - Embedded workflow run ID. Note: this field may return null, indicating that no valid values can be obtained.
    * `batch_wait_time` - Batch wait time. Parameter format: number. Default value: 120. Unit: seconds; default 120 seconds (2 minutes); 60-3600 seconds (1-60 minutes); the time to wait after files arrive before triggering a run. If new files arrive during the wait, the timer restarts. Note: this field may return null, indicating that no valid values can be obtained.
    * `conditions` - List of task run condition rules. Note: this field may return null, indicating that no valid values can be obtained.
    * `cos_bucket` - Name of the COS bucket where the matched files are located. Example: dlc-sh-store-139153****. If not filled in the request, it is ignored when filled. Note: this field may return null, indicating that no valid values can be obtained.
    * `cos_region` - COS region where the matched files are located. Example: ap-shanghai. If not filled in the request, it is ignored when filled. Note: this field may return null, indicating that no valid values can be obtained.
    * `failure_count` - Number of failures. Note: this field may return null, indicating that no valid values can be obtained.
    * `file_name_pattern` - File name matching pattern. Examples: empty: all files within the current listening range; *.csv: any file name ending with .csv; orders_*.csv: file name starting with orders_ and ending with .csv; orders.csv: exact match of orders.csv. Note: this field may return null, indicating that no valid values can be obtained.
    * `file_storage_path` - File storage path. Example: cosn://dlc-sh-store-139153****/test/. Note: this field may return null, indicating that no valid values can be obtained.
    * `inner_task_id` - Embedded task ID, which can be obtained via ListWorkflowTasks. Note: this field may return null, indicating that no valid values can be obtained.
    * `inner_task_run_biz_enum_infos` - Statistics of embedded task run states (list of instance business enum key-value pairs). Note: this field may return null, indicating that no valid values can be obtained.
    * `inner_workflow_id` - Embedded workflow ID, which can be obtained via ListWorkflows. Note: this field may return null, indicating that no valid values can be obtained.
    * `items` - Iteration run list. Note: this field may return null, indicating that no valid values can be obtained.
    * `iteration_count` - Number of iterations. Note: this field may return null, indicating that no valid values can be obtained.
    * `min_trigger_interval_time` - Minimum trigger interval. Parameter format: number. Default value: 300. Unit: seconds; default 300 seconds (5 minutes); 60-86400 seconds (1-1440 minutes); minimum interval between two triggers. Files arriving during the period wait until the interval ends to trigger a run. Note: this field may return null, indicating that no valid values can be obtained.
    * `operator` - Logical operator, OR / AND. Note: this field may return null, indicating that no valid values can be obtained.
    * `recursive` - Whether to include subdirectories. Default value: false. Whether to recursively match subdirectories, default false. Note: this field may return null, indicating that no valid values can be obtained.
    * `resource_group_id` - Resource group ID. Note: this field may return null, indicating that no valid values can be obtained.
    * `resource_group_name` - Resource group name. Note: this field may return null, indicating that no valid values can be obtained.
    * `resource_group_status` - Resource group status. Parameter format: 0 // unspecified, 1 // pending creation, 2 // creating, 3 // running, 4 // stopped, 5 // stopping, 6 // starting, 7 // updating, 8 // deleting, 9 // deleted, 10 // user-initiated start / automatic start (task submitted and auto start/stop enabled), 11 // available: only for data computing type, 12 // unavailable: only for data computing type, 13 // failed. Note: this field may return null, indicating that no valid values can be obtained.
    * `success_count` - Number of successes. Note: this field may return null, indicating that no valid values can be obtained.
    * `task_id` - Task ID. Note: this field may return null, indicating that no valid values can be obtained.
    * `task_name` - Task name. Note: this field may return null, indicating that no valid values can be obtained.
    * `task_type_name` - Task type name. Please refer to the description of the TaskTypeName field in data structure TaskType. Note: this field may return null, indicating that no valid values can be obtained.
  * `advanced_dependency_config` - Advanced dependency configuration. Note: this field may return null, indicating that no valid values can be obtained.
  * `create_time` - Creation time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `create_user_uin` - UIN of the creator. Note: this field may return null, indicating that no valid values can be obtained.
  * `depend_on_list` - List of upstream task IDs that this task depends on. Reserved field, currently returned as []. Note: this field may return null, indicating that no valid values can be obtained.
  * `depend_on_run_condition` - Task dependency run condition. ALL_SUCCESS: all succeeded: all upstream dependency tasks have been executed and succeeded; ONE_SUCCESS: at least one succeeded: at least one upstream dependency task succeeded; NONE_FAILED: no failure currently: no dependency task failed and at least one dependency task is running; ALL_DONE: all completed: all upstream dependency tasks have been executed and completed, regardless of success or failure; ONE_FAILED: at least one failed: at least one upstream dependency task failed; ALL_FAILED: all failed: all upstream dependency tasks failed; ALL_DONE_AT_LEAST_ONE_SUCCESS: all upstream completed with at least one succeeded: when all upstream dependency tasks reach a terminal state, the dependency judgement succeeds if at least one succeeded, otherwise the run is skipped; ALL_SKIPPED: all upstream completed with no skipped run: when all upstream dependency tasks reach a terminal state, the dependency judgement succeeds if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ONE_DONE: at least one done: as soon as any upstream task finishes, the dependency judgement runs and succeeds, otherwise it keeps waiting for upstream; ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS: all upstream completed, no failure and at least one succeeded: when all upstream dependency tasks reach a terminal state, the dependency judgement succeeds if none failed and at least one succeeded, otherwise the run is skipped; NONE_SKIPPED: all upstream completed with no skipped run: when all upstream dependency tasks reach a terminal state, the dependency judgement succeeds if all upstream states are success, failed or upstream failed, otherwise the run is skipped; ALL_DONE_AT_LEAST_ONE_FAILED: all upstream completed with at least one failed: when all upstream dependency tasks reach a terminal state, the dependency judgement succeeds if at least one failed, otherwise the run is skipped; ADVANCED: configured when the run condition is in advanced mode. Note: this field may return null, indicating that no valid values can be obtained.
  * `dependence_finished_time` - Dependency task completion time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `error_code_string` - Error code. Note: this field may return null, indicating that no valid values can be obtained.
  * `error_message` - Error message. Note: this field may return null, indicating that no valid values can be obtained.
  * `file_arrival_config` - File arrival configuration for workflow scheduling. Note: this field may return null, indicating that no valid values can be obtained.
  * `inner_task` - Embedded workflow task information. Note: this field may return null, indicating that no valid values can be obtained.
  * `inner_workflow_task_run` - Embedded workflow task run details (only for FOR_EACH tasks; other task types do not return this field). Note: this field may return null, indicating that no valid values can be obtained.
  * `is_latest_run` - Whether this is the latest run. Note: this field may return null, indicating that no valid values can be obtained.
  * `issue_time` - Time issued to the execution platform, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `job_id` - Execution platform execution ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `left_coordinate` - Task X coordinate. Note: this field may return null, indicating that no valid values can be obtained.
  * `rerun_times` - Number of reruns. Note: this field may return null, indicating that no valid values can be obtained.
  * `resource_group_id` - ID of the resource group to which the task belongs. Note: this field may return null, indicating that no valid values can be obtained.
  * `resource_group_info_list` - List of resource group information. Note: this field may return null, indicating that no valid values can be obtained.
  * `retry_times` - Number of retries; 0 means the first run. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_cost_time` - Run duration, in seconds. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_end_time` - Run end time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_params` - Run parameters. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_result` - Run result. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_start_time` - Run start time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_state` - Run state, such as CREATE ("initialized"), QUEUED ("queued"), PENDING ("preparing"), RUNNING ("running"), SKIPPED ("skipped"), SUCCESS ("succeeded"), FAILED ("failed"), TERMINATING ("terminating"), TERMINATED ("terminated"), CANCELLED ("manually terminated"), etc. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_user_name` - Name of the running user. Note: this field may return null, indicating that no valid values can be obtained.
  * `run_user_uin` - UIN of the running user. Note: this field may return null, indicating that no valid values can be obtained.
  * `scheduled_time` - Scheduled dispatch time. Parameter format: milliseconds timestamp, UTC. Note: this field may return null, indicating that no valid values can be obtained.
  * `task_id` - Task ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `task_name` - Task name. Note: this field may return null, indicating that no valid values can be obtained.
  * `task_type_extensions` - Task extension information, including the script path. Note: this field may return null, indicating that no valid values can be obtained.
  * `task_type_name` - Task type name. Please refer to the description of the TaskTypeName field in data structure TaskType. Note: this field may return null, indicating that no valid values can be obtained.
  * `task_version_id` - Task version ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `time_zone` - Time zone. Note: this field may return null, indicating that no valid values can be obtained.
  * `top_coordinate` - Task Y coordinate. Note: this field may return null, indicating that no valid values can be obtained.
  * `trigger_type` - Trigger type. Enumerated values: Manual: manual trigger; Scheduler: scheduled trigger. Note: this field may return null, indicating that no valid values can be obtained.
  * `update_time` - Update time, in milliseconds timestamp. Note: this field may return null, indicating that no valid values can be obtained.
  * `wait_time` - Wait duration (elapsed time from dependencies ready to run start), in seconds. Note: this field may return null, indicating that no valid values can be obtained.
  * `workflow_id` - Workflow ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `workflow_name` - Workflow name. Note: this field may return null, indicating that no valid values can be obtained.
  * `workflow_run_id` - Workflow run ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `workflow_task_run_id` - Task run ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `workspace_id` - Workspace ID. Note: this field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.
* `items` - List of workflow task run history.


