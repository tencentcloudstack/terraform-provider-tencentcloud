---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_cfg_risk_pdf_report_export_job"
sidebar_current: "docs-tencentcloud-action-csip_cfg_risk_pdf_report_export_job"
description: |-
  Provides an action to create a cloud asset configuration detection risk PDF report export job via the CreateCFGRiskPDFReportExportJob API. The action waits for the asynchronous export job to complete. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_csip_cfg_risk_pdf_report_export_job

Provides an action to create a cloud asset configuration detection risk PDF report export job via the CreateCFGRiskPDFReportExportJob API. The action waits for the asynchronous export job to complete. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_csip_cfg_risk_pdf_report_export_job" "example" {
  config {
    standard_id = 100646

    member_id = ["mem-xxxx"]

    filters = [{
      name        = "Status"
      values      = ["CHECKING"]
      exact_match = "1"
    }]

    limit         = 10
    offset        = 0
    order         = "DESC"
    by            = "RiskCount"
    asset_tag_ids = [110001]

    timeouts {
      invoke = "15m"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `standard_id` - (Required, Int) Compliance standard ID.
* `asset_tag_ids` - (Optional, Set) Asset tag IDs.
* `by` - (Optional, String) Sort field.
* `filters` - (Optional, Set) Filter conditions.
* `limit` - (Optional, Int) Page size.
* `member_id` - (Optional, Set) Member IDs of the organization account.
* `offset` - (Optional, Int) Offset.
* `order` - (Optional, String) Sort type.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the invoke operation.

The `filters` object supports the following:

* `exact_match` - (Optional, String) Whether to match exactly: 1 means exact match; fuzzy match by default.
* `name` - (Optional, String) Filter name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).
* `values` - (Optional, Set) List of filter values.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke:
  - [CreateCFGRiskPDFReportExportJob](https://www.tencentcloud.com/search/?wd=CreateCFGRiskPDFReportExportJob&type=document&lang=en)
  - [DescribeExportJobDownloadURL](https://www.tencentcloud.com/search/?wd=DescribeExportJobDownloadURL&type=document&lang=en)

