Provides an action to create a cloud asset configuration detection risk PDF report export job via the CreateCFGRiskPDFReportExportJob API. The action waits for the asynchronous export job to complete. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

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
