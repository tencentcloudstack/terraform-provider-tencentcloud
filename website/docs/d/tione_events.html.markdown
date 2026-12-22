---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_events"
sidebar_current: "docs-tencentcloud-data_source-tione_events"
description: |-
  Use this data source to query the list of TI-ONE events.
---

# tencentcloud_tione_events

Use this data source to query the list of TI-ONE events.

## Example Usage

```hcl
data "tencentcloud_tione_events" "example" {
  service       = "NOTEBOOK"
  ti_project_id = "0"
  service_id    = "nb-pod-12345"
  start_time    = "2024-11-14T00:00:00+08:00"
  end_time      = "2024-11-15T00:00:00+08:00"
  order         = "DESC"
  order_field   = "LastTimestamp"
  filters = [
    {
      name     = "Type"
      values   = ["Warning"]
      negative = false
      fuzzy    = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. TRAIN for task-based modeling, NOTEBOOK for Notebook, INFER for online serving, BATCH for batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `end_time` - (Optional, String) Latest time of events to query (in RFC3339 format). Default value: current time.
* `filters` - (Optional, List) Filter conditions. Filter.Name currently supports ResourceKind (filter by the resource type associated with the event) and Type (filter by event type). Filter.Values: for Name set to ResourceKind, valid values include K8S resource types such as Deployment, Replicaset, and Pod; for Name set to Type, the only valid values are Normal and Warning; multiple values mean all conditions must be met. Filter.Negative and Filter.Fuzzy are not used.
* `order_field` - (Optional, String) Field to sort by (valid values: FirstTimestamp, LastTimestamp). Default value: LastTimestamp.
* `order` - (Optional, String) Sort order (valid values: ASC, DESC). Default value: DESC.
* `service_id` - (Optional, String) Service ID, which corresponds to the Service parameter. Service IDs are obtained differently for different services: for Service type TRAIN, call the DescribeTrainingTask API (https://cloud.tencent.com/document/product/851/75089) to query training task details and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for Service type NOTEBOOK, call the DescribeNotebook API (https://cloud.tencent.com/document/product/851/95662) to query notebook details and ServiceId is Response.NotebookDetail.PodName in the response; for Service type INFER, call the DescribeModelServiceGroup API (https://cloud.tencent.com/document/product/851/82285) to query service group details and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for Service type BATCH, call the DescribeBatchTask API (https://cloud.tencent.com/document/product/851/80180) to query batch task details and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.
* `start_time` - (Optional, String) Earliest time of events to query (in RFC3339 format). Default value: one day before the current time.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `count` - Number of times the event occurred. Note: This field may return null, indicating that no valid values can be obtained.
  * `first_timestamp` - Time when the event first occurred. Note: This field may return null, indicating that no valid values can be obtained.
  * `id` - ID of the event. Note: This field may return null, indicating that no valid values can be obtained.
  * `last_timestamp` - Time when the event last occurred. Note: This field may return null, indicating that no valid values can be obtained.
  * `message` - Specific information of the event. Note: This field may return null, indicating that no valid values can be obtained.
  * `resource_kind` - Type of the resource associated with the event. Note: This field may return null, indicating that no valid values can be obtained.
  * `resource_name` - Name of the resource associated with the event. Note: This field may return null, indicating that no valid values can be obtained.
  * `type` - Type of the event. Note: This field may return null, indicating that no valid values can be obtained.
* `events` - List of events. Note: This field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.


