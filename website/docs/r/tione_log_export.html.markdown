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
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "train-fsdjl-1"
  start_time    = "2021-11-30T16:22:09+08:00"
  end_time      = "2021-11-30T17:22:09+08:00"
  format        = "csv"
  pod_name      = "train-fsdjl-1"
  job_category  = "FullManagedJob"
  instance_type = "INFER"
  instance_id   = "ms-mcgxxxxx-1"
  type          = "PLATFORM_INIT"
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. TRAIN indicates a training task, NOTEBOOK indicates a Notebook, INFER indicates an online service, and BATCH indicates a batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `end_time` - (Optional, String) Log query end time, an RFC3339-format time string. The start time and the end time must be both specified or both omitted. The default value is the current time.
* `format` - (Optional, String) Log export data format. Valid values: json, csv. The default value is csv.
* `instance_id` - (Optional, String) ID of the instance to query.
* `instance_type` - (Optional, String) Type of the instance.
* `job_category` - (Optional, String) Type of the described task.
* `pod_name` - (Optional, String) Name of the Pod, i.e. the Pod of the service to query, corresponding to the Service parameter. The way to obtain PodName differs by Service type, as follows: for Service type TRAIN, call the [DescribeTrainingTaskPods API](/document/product/851/75088) to query the training task pod list, and PodName is Response.PodNames in the response; for Service type NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, and PodName is Response.NotebookDetail.PodName in the response; for Service type INFER, call the [DescribeModelService API](/document/product/851/82287) to query the details of a single service, and PodName is Response.Service.ServiceInfo.PodInfos in the response; for Service type BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList in the response. Note: a trailing wildcard `*` is supported.
* `service_id` - (Optional, String) Service ID, corresponding to the Service parameter. The way to obtain the service ID differs by Service type, as follows: for Service type TRAIN, call the [DescribeTrainingTask API](/document/product/851/75089) to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the response; for Service type NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, and ServiceId is Response.NotebookDetail.PodName in the response; for Service type INFER, call the [DescribeModelServiceGroup API](/document/product/851/82285) to query the service group details, and ServiceId is Response.ServiceGroup.Services.ServiceId in the response; for Service type BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, and ServiceId is Response.BatchTaskDetail.LatestInstanceId in the response.
* `start_time` - (Optional, String) Log query start time, an RFC3339-format time string. The default value is one hour before the current time.
* `ti_project_id` - (Optional, String) TI workspace ID. When a non-default workspace is used, the workspace ID must be specified; when the default workspace is used, it is not required.
* `type` - (Optional, String) Log type. Valid values: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the form of the log export task ID.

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
terraform import tencentcloud_tione_log_export.example export-a85ac32e-42a8-49e3-b19b-c2a9ba831b40
```

