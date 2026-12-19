---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_query_runs"
sidebar_current: "docs-tencentcloud-data_source-databuddy_query_runs"
description: |-
  Use this data source to query the run records of a DataBuddy SQL query.
---

# tencentcloud_databuddy_query_runs

Use this data source to query the run records of a DataBuddy SQL query.

## Example Usage

```hcl
data "tencentcloud_databuddy_query_runs" "example" {
  query_id     = "831897538112569344"
  workspace_id = "17697410068842890"
}
```

## Argument Reference

The following arguments are supported:

* `query_id` - (Required, String) SQL query ID. Source: the QueryId returned by the CreateQuery / ListQueries API.
* `workspace_id` - (Required, String) Workspace ID. Required.
* `end_time` - (Optional, Int) End timestamp (milliseconds). Optional.
* `run_ids` - (Optional, List) List of run record IDs. Optional (all records are returned when omitted). Source: the RunId returned by the ListQueryRuns API.
* `start_time` - (Optional, Int) Start timestamp (milliseconds). Optional. Defaults to the last 30 days.
* `version_id` - (Optional, String) SQL query version ID. Optional. Queries the run records of the specified version. Source: the VersionId returned by the ListCodeFileVersions API. The latest version is used when omitted.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `content` - Content of the sub-query execution.
    * `end_time` - End time of the execution (seconds).
    * `error_message` - Error message of the failed execution.
    * `execution_id` - Sub-query execution ID.
    * `execution_name` - Sub-query name.
    * `start_time` - Start time of the execution (seconds).
    * `status` - Sub-query status.
    * `time_cost` - Execution time cost (milliseconds).
  * `end_time` - End timestamp (milliseconds).
  * `error_message` - Error message of the failed run.
  * `executions` - Sub-query execution records.
  * `query_id` - SQL query ID.
  * `run_id` - Run record ID.
  * `run_name` - Run record name.
  * `sql_syntax` - SQL syntax marker snapshot: SPARK_SQL (Spark SQL syntax, default), DORIS_SQL (Doris SQL syntax). Valid values: SPARK_SQL (Spark SQL syntax), DORIS_SQL (Doris SQL syntax). Note: this field may return null, indicating that no valid value can be obtained.
  * `start_time` - Start timestamp (milliseconds).
  * `status` - Run status. Valid values: FAILED (run failed), RUNNING (running).
  * `time_cost` - Execution time cost (milliseconds).
* `id` - ID of the data source, a random token.
* `items` - List of run records.


