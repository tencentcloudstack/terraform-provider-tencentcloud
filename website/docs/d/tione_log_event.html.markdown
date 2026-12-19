---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_log_event"
sidebar_current: "docs-tencentcloud-data_source-tione_log_event"
description: |-
  Use this data source to query the logs and events of TencentCloud TI-ONE services.
---

# tencentcloud_tione_log_event

Use this data source to query the logs and events of TencentCloud TI-ONE services.

## Example Usage

```hcl
data "tencentcloud_tione_log_event" "example" {
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "tf-test-service-id"
  pod_name      = "tf-test-pod*"
  log_stream    = "stdout"
  start_time    = "2024-01-01T00:00:00Z"
  end_time      = "2024-01-02T00:00:00Z"
  order         = "DESC"
  order_field   = "Timestamp"
  filters = [
    {
      name     = "Key"
      values   = ["error"]
      negative = false
      fuzzy    = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. TRAIN: training task modeling; NOTEBOOK: notebook; INFER: online service; BATCH: batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `end_time` - (Optional, String) End time of the query, in RFC3339 format. Defaults to the current time.
* `filters` - (Optional, List) Filter conditions. For logs, Filter.Name only supports Key (filtering logs by keyword), and Filter.Values are the keywords to filter logs; multiple values mean all conditions must be met. For events, Filter.Name supports ResourceKind (filtering by the resource type associated with the event) and Type (filtering by the event type); for ResourceKind, Values can be K8S resource types such as Deployment, Replicaset, and Pod; for Type, Values can only be Normal or Warning; multiple values mean all conditions must be met. Filter.Negative and Filter.Fuzzy are not used.
* `log_stream` - (Optional, String) Log category. Valid values: stdout, stderr. Default: empty string.
* `order_field` - (Optional, String) Field to sort by. Valid values: Timestamp for logs, and FirstTimestamp or LastTimestamp for events. Defaults to Timestamp for logs and LastTimestamp for events.
* `order` - (Optional, String) Sort order. Valid values: ASC, DESC. Defaults to DESC.
* `pod_name` - (Optional, String) Pod name, i.e. the Pod of the service to query, corresponding to the Service parameter. The way to obtain PodName differs by Service: for TRAIN, call the DescribeTrainingTaskPods API (https://www.tencentcloud.com/document/product/851/75088) to query the training task Pod list, and PodName is Response.PodNames in the response; for NOTEBOOK, call the DescribeNotebook API (https://www.tencentcloud.com/document/product/851/95662) to query the notebook details, and PodName is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelService API (https://www.tencentcloud.com/document/product/851/82287) to query a single service detail, and PodName is Response.Service.ServiceInfo.PodInfos in the response; for BATCH, call the DescribeBatchTask API (https://www.tencentcloud.com/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList in the response. Note: a trailing wildcard * is supported.
* `service_id` - (Optional, String) Service ID, corresponding to the Service parameter. The way to obtain the service ID differs by Service: for TRAIN, call the DescribeTrainingTask API (https://www.tencentcloud.com/document/product/851/75089) to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for NOTEBOOK, call the DescribeNotebook API (https://www.tencentcloud.com/document/product/851/95662) to query the notebook details, and ServiceId is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelServiceGroup API (https://www.tencentcloud.com/document/product/851/82285) to query the service group details, and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for BATCH, call the DescribeBatchTask API (https://www.tencentcloud.com/document/product/851/80180) to query the batch task details, and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.
* `start_time` - (Optional, String) Start time of the query, in RFC3339 format. Defaults to one hour before the current time for logs, and one day before the current time for events.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `count` - Number of times the event occurred. Note: this field may return null, indicating that no valid values can be obtained.
  * `first_timestamp` - Time when the event first occurred. Note: this field may return null, indicating that no valid values can be obtained.
  * `id` - ID of a single log. Note: this field may return null, indicating that no valid values can be obtained.
  * `id` - ID of the event. Note: this field may return null, indicating that no valid values can be obtained.
  * `last_timestamp` - Time when the event last occurred. Note: this field may return null, indicating that no valid values can be obtained.
  * `message` - Content of a single log. Note: this field may return null, indicating that no valid values can be obtained.
  * `message` - Detailed information of the event. Note: this field may return null, indicating that no valid values can be obtained.
  * `pkg_id` - ID of the log reporting request package.
  * `pkg_log_id` - ID of the log within the request package.
  * `pod_name` - Pod name corresponding to the log. Note: this field may return null, indicating that no valid values can be obtained.
  * `resource_kind` - Type of the resource associated with the event. Note: this field may return null, indicating that no valid values can be obtained.
  * `resource_name` - Name of the resource associated with the event. Note: this field may return null, indicating that no valid values can be obtained.
  * `timestamp` - Timestamp of the log, in RFC3339 format. Note: this field may return null, indicating that no valid values can be obtained.
  * `type` - Type of the event. Note: this field may return null, indicating that no valid values can be obtained.
* `content` - Log list. Note: this field may return null, indicating that no valid values can be obtained.
* `events` - Event list. Note: this field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.


