---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_logs"
sidebar_current: "docs-tencentcloud-data_source-tione_logs"
description: |-
  Use this data source to query the list of TI-ONE logs.
---

# tencentcloud_tione_logs

Use this data source to query the list of TI-ONE logs.

## Example Usage

```hcl
data "tencentcloud_tione_logs" "example" {
  service       = "NOTEBOOK"
  ti_project_id = "0"
  start_time    = "2026-12-15T18:28:28+08:00"
  end_time      = "2026-12-16T06:34:48+08:00"
  service_id    = "nb-1740019622838159360-d7wxh8fv67sw"
  pod_name      = "nb-1740019622838159360-d7wxh8fv67sw"
  order         = "DESC"
  order_field   = "Timestamp"
  log_stream    = "stdout"
  offset        = 0
  limit         = 5
  filters = [
    {
      name     = "message"
      values   = ["ProcessMonitor"]
      negative = false
      fuzzy    = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. TRAIN: task-based modeling; NOTEBOOK: Notebook; INFER: online service; BATCH: batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `end_time` - (Optional, String) End time of the log query (time string in RFC3339 format). Default value: current time.
* `filters` - (Optional, List) Filter conditions. Note: Filter.Name: currently only Key is supported (that is, filtering logs by keyword). Filter.Values: keywords for filtering logs; when Values has multiple entries, all of them must be matched. Filter.Negative and Filter.Fuzzy are not used.
* `limit` - (Optional, Int) Number of logs to query. Default value: 100, maximum value: 1000.
* `log_stream` - (Optional, String) Log category. Valid values: `stdout`: stdout; `stderr`: stderr. Default value: "".
* `offset` - (Optional, Int) Data offset specified when using OFFSET paging query. Default value: 0.
* `order_field` - (Optional, String) Field to sort by (optional value: Timestamp). Default value: Timestamp.
* `order` - (Optional, String) Sort direction (optional values: ASC, DESC). Default value: DESC.
* `pod_name` - (Optional, String) Pod name, that is, the Pod of the service to query; it corresponds to the Service parameter, and the way to obtain PodName differs by Service type, as follows: Service type TRAIN: call the [DescribeTrainingTaskPods](https://cloud.tencent.com/document/product/851/75088) API to query the training task pod list; PodName is Response.PodNames in the API return value. Service type NOTEBOOK: call the [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) API to query Notebook details; PodName is Response.NotebookDetail.PodName in the API return value. Service type INFER: call the [DescribeModelService](https://cloud.tencent.com/document/product/851/82287) API to query single service details; PodName is Response.Service.ServiceInfo.PodInfos in the API return value. Service type BATCH: call the [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) API to query batch task details; PodName is Response.BatchTaskDetail. PodList in the API return value. Note: The ending wildcard * is supported.
* `service_id` - (Optional, String) Service ID, which corresponds to the Service parameter. The way to obtain the service ID differs by Service type, as follows: Service type TRAIN: call the [DescribeTrainingTask](https://cloud.tencent.com/document/product/851/75089) API to query training task details; ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the API return value. Service type NOTEBOOK: call the [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) API to query Notebook details; ServiceId is Response.NotebookDetail.PodName in the API return value. Service type INFER: call the [DescribeModelServiceGroup](https://cloud.tencent.com/document/product/851/82285) API to query service group details; ServiceId is Response.ServiceGroup.Services.ServiceId in the API return value. Service type BATCH: call the [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) API to query batch task details; ServiceId is Response.BatchTaskDetail.LatestInstanceId in the API return value.
* `start_time` - (Optional, String) Start time of the log query (time string in RFC3339 format). Default value: one hour before the current time.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `id` - ID of a single log. Note: This field may return null, indicating that no valid values can be obtained.
  * `message` - Content of a single log. Note: This field may return null, indicating that no valid values can be obtained.
  * `pkg_id` - ID of the log reporting request packet.
  * `pkg_log_id` - ID of the log within the request packet.
  * `pod_name` - Pod name corresponding to this log. Note: This field may return null, indicating that no valid values can be obtained.
  * `timestamp` - Timestamp of the log (time string in RFC3339 format). Note: This field may return null, indicating that no valid values can be obtained.
* `content` - Log array. Note: This field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.


