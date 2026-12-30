---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_cfg_risks_export_job"
sidebar_current: "docs-tencentcloud-action-csip_cfg_risks_export_job"
description: |-
  Provides an action to create an export job for the cloud asset configuration risks in the check view via the CreateCFGRisksExportJob API, and waits for the export task to finish. When `result_output_file` is set, the completed job metadata and the pre-signed `download_url` are written to that local file as JSON; no file is written by default. Progress output reports the job id and status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_csip_cfg_risks_export_job

Provides an action to create an export job for the cloud asset configuration risks in the check view via the CreateCFGRisksExportJob API, and waits for the export task to finish. When `result_output_file` is set, the completed job metadata and the pre-signed `download_url` are written to that local file as JSON; no file is written by default. Progress output reports the job id and status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

~> **NOTE:** No result file is written unless `result_output_file` is configured. If set, the JSON file contains `job_id`, `export_status` and `download_url`; the download URL is pre-signed and has limited validity, so download the report promptly.

## Example Usage

```hcl
action "tencentcloud_csip_cfg_risks_export_job" "example" {
  config {
    member_id = ["mem-68x8x7x65x6x00x"]

    standard_ids  = [3]
    asset_tag_ids = [1]

    filters {
      name   = "Status"
      values = ["SUCCESS", "FAILED"]
    }

    result_output_file = "/tmp/csip_cfg_risks_export_job_result.json"

    timeouts {
      invoke = "15m"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `asset_tag_ids` - (Optional, List) Asset tag ID.
* `by` - (Optional, String) Sorting field.
* `filters` - (Optional, List of Object) Filter content.
* `limit` - (Optional, Int) Page size.
* `member_id` - (Optional, List) Group account member id.
* `offset` - (Optional, Int) Offset.
* `order` - (Optional, String) Sorting type.
* `result_output_file` - (Optional, String) Path of a local file to write the completed export job result to as JSON. The payload contains `job_id`, `export_status` and `download_url` (the pre-signed DownloadURL returned by DescribeExportJobDownloadURL, which has limited validity). Progress output only reports the job id and status, never the signed URL. When omitted or empty, no file is written.
* `standard_ids` - (Optional, List) Standard ID.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the invoke operation.

The `filters` object supports the following:

* `exact_match` - (Optional, String) Whether to perform exact match. 1: exact match. Default: fuzzy match.
* `name` - (Optional, String) Filter condition name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).
* `values` - (Optional, List) List of filter condition values.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke:
  - [CreateCFGRisksExportJob](https://www.tencentcloud.com/search/?wd=CreateCFGRisksExportJob&type=document&lang=en)
  - [DescribeExportJobDownloadURL](https://www.tencentcloud.com/search/?wd=DescribeExportJobDownloadURL&type=document&lang=en)

