---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_export"
sidebar_current: "docs-tencentcloud-resource-tione_export"
description: |-
  Provides a resource to manage a TI-ONE log export task.
---

# tencentcloud_tione_export

Provides a resource to manage a TI-ONE log export task.

## Example Usage

```hcl
resource "tencentcloud_tione_export" "example" {
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "train-abc123-1"
  start_time    = "2024-01-01T00:00:00+08:00"
  end_time      = "2024-01-01T01:00:00+08:00"
  format        = "csv"
  pod_name      = "train-abc123-1-0"
  type          = "USER"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `service` - (Required, String) Service type. Valid values: TRAIN (task-based modeling), NOTEBOOK (Notebook), INFER (online service), BATCH (batch prediction): - TRAIN - NOTEBOOK - INFER - BATCH.
* `end_time` - (Optional, String) Log query end time (an RFC3339 time string). The start time and end time must be specified together or omitted together. Defaults to the current time.
* `format` - (Optional, String) Log export data format. Valid values: json, csv. Default: csv.
* `instance_id` - (Optional, String) Instance ID to query.
* `instance_type` - (Optional, String) Type of the instance.
* `job_category` - (Optional, String) Category of the task.
* `pod_name` - (Optional, String) Name of the Pod, that is, the Pod of the service to query. It corresponds to the Service parameter, and the way to obtain PodName differs by Service type, as follows: - When Service is TRAIN: call [DescribeTrainingTaskPods](https://cloud.tencent.com/document/product/851/75088) to query the training task Pod list; PodName is Response.PodNames in the API response. - When Service is NOTEBOOK: call [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) to query Notebook details; PodName is Response.NotebookDetail.PodName in the API response. - When Service is INFER: call [DescribeModelService](https://cloud.tencent.com/document/product/851/82287) to query single service details; PodName is Response.Service.ServiceInfo.PodInfos in the API response. - When Service is BATCH: call [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) to query batch task details; PodName is Response.BatchTaskDetail. PodList in the API response. Note: a trailing wildcard * is supported.
* `service_id` - (Optional, String) Service ID, which corresponds to the Service parameter. The way to obtain the service ID differs by Service type, as follows: - When Service is TRAIN: call [DescribeTrainingTask](https://cloud.tencent.com/document/product/851/75089) to query training task details; ServiceId is Response.TrainingTaskDetail.LatestInstanceId in the API response. - When Service is NOTEBOOK: call [DescribeNotebook](https://cloud.tencent.com/document/product/851/95662) to query Notebook details; ServiceId is Response.NotebookDetail.PodName in the API response. - When Service is INFER: call [DescribeModelServiceGroup](https://cloud.tencent.com/document/product/851/82285) to query service group details; ServiceId is Response.ServiceGroup.Services.ServiceId in the API response. - When Service is BATCH: call [DescribeBatchTask](https://cloud.tencent.com/document/product/851/80180) to query batch task details; ServiceId is Response.BatchTaskDetail.LatestInstanceId in the API response.
* `start_time` - (Optional, String) Log query start time (an RFC3339 time string). Defaults to one hour before the current time.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required for the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/delete operations.
* `type` - (Optional, String) Log type. Valid values: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `cos_path` - Log export path. It is valid for one hour, so download as soon as possible.
* `create_time` - Creation time of the download task.
* `file_name` - Name of the log download file.
* `id` - ID of the log export task.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateExport](https://www.tencentcloud.com/search/?wd=CreateExport&type=document&lang=en)
  - [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)
* Read: [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)
* Update: [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)
* Delete:
  - [DeleteExport](https://www.tencentcloud.com/search/?wd=DeleteExport&type=document&lang=en)
  - [DescribeExport](https://www.tencentcloud.com/search/?wd=DescribeExport&type=document&lang=en)

## Import

Tione export can be imported using the id, e.g.

```
terraform import tencentcloud_tione_export.example export-12345
```

