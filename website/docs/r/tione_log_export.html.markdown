---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_log_export"
sidebar_current: "docs-tencentcloud-resource-tione_log_export"
description: |-
  Provides a resource to manage a TI-ONE log export task.
---

# tencentcloud_tione_log_export

Provides a resource to manage a TI-ONE log export task.

## Example Usage

```hcl
resource "tencentcloud_tione_log_export" "example" {
  service    = "TRAIN"
  service_id = "task-12345"
  start_time = "2024-01-01T00:00:00Z"
  end_time   = "2024-01-01T01:00:00Z"
  format     = "csv"
  type       = "USER"

  timeouts {
    create = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. TRAIN is task-based modeling, NOTEBOOK is a Notebook, INFER is an online service, and BATCH is batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `end_time` - (Optional, String) Log query end time (an RFC3339-format time string). The start time and the end time must be filled in or left empty together. The default value is the current time.
* `format` - (Optional, String) Log export data format. json or csv. Defaults to csv.
* `instance_id` - (Optional, String) Instance ID to query.
* `instance_type` - (Optional, String) Type of the instance.
* `job_category` - (Optional, String) Describes the type of the task.
* `pod_name` - (Optional, String) Pod name, i.e. the Pod corresponding to the service to be queried, mapped to the Service parameter. PodName is obtained in different ways depending on the Service type: for TRAIN, call the DescribeTrainingTaskPods API (/document/product/851/75088) to query the training task Pod list, and PodName is Response.PodNames in the response; for NOTEBOOK, call the DescribeNotebook API (/document/product/851/95662) to query the Notebook details, and PodName is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelService API (/document/product/851/82287) to query the single service details, and PodName is Response.Service.ServiceInfo.PodInfos in the response; for BATCH, call the DescribeBatchTask API (/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList in the response. Note: a trailing wildcard * is supported.
* `service_id` - (Optional, String) Service ID, corresponding to the Service parameter. The service ID is obtained in different ways depending on the Service type: for TRAIN, call the DescribeTrainingTask API (/document/product/851/75089) to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for NOTEBOOK, call the DescribeNotebook API (/document/product/851/95662) to query the Notebook details, and ServiceId is Response.NotebookDetail.PodName in the response; for INFER, call the DescribeModelServiceGroup API (/document/product/851/82285) to query the service group details, and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for BATCH, call the DescribeBatchTask API (/document/product/851/80180) to query the batch task details, and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.
* `start_time` - (Optional, String) Log query start time (an RFC3339-format time string). The default value is one hour before the current time.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be filled in when using a non-default workspace, while it is not required when using the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create operation.
* `type` - (Optional, String) Log type: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the log export task.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateExport](https://www.tencentcloud.com/search/?wd=CreateExport&type=document&lang=en)
  - [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)
* Read: [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)
* Delete: [DeleteExport](https://www.tencentcloud.com/search/?wd=DeleteExport&type=document&lang=en)

## Import

Tione log export can be imported using the id, e.g.

```
terraform import tencentcloud_tione_log_export.example export-12345
```

