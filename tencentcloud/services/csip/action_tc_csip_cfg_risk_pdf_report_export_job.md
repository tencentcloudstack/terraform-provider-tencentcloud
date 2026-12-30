Provides an action to create a cloud asset configuration detection risk PDF report export job via the CreateCFGRiskPDFReportExportJob API. The action waits for the asynchronous export job to complete. When `result_output_file` is set, the completed job metadata and the pre-signed `download_url` are written to that local file as JSON; no file is written by default. Progress output reports the job id and status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

~> **NOTE:** No result file is written unless `result_output_file` is configured. If set, the JSON file contains `standard_id`, `job_id`, `export_status` and `download_url`; the download URL is pre-signed and has limited validity, so download the report promptly.

Example Usage

```hcl
action "tencentcloud_csip_cfg_risk_pdf_report_export_job" "example" {
  config {
    standard_id = 6

    member_id = ["mem-xxxx"]

    filters = [{
      name   = "Status"
      values = ["CHECKING"]
    }]

    result_output_file = "/tmp/csip_cfg_risk_pdf_report_result.json"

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
