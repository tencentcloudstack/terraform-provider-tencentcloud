Provides an action to create an export job for the cloud asset configuration risks in the check view via the CreateCFGRisksExportJob API, and waits for the export task to finish. When `result_output_file` is set, the completed job metadata and the pre-signed `download_url` are written to that local file as JSON; no file is written by default. Progress output reports the job id and status, never the signed URL. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

~> **NOTE:** No result file is written unless `result_output_file` is configured. If set, the JSON file contains `job_id`, `export_status` and `download_url`; the download URL is pre-signed and has limited validity, so download the report promptly.

Example Usage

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
