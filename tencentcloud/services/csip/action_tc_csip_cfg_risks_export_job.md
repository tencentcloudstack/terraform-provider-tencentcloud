Provides an action to create an export job for the cloud asset configuration risks in the check view via the CreateCFGRisksExportJob API, and waits for the export task to finish. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_csip_cfg_risks_export_job" "example" {
  config {
    member_id = ["mem-68x8x7x65x6x00x"]

    standard_ids  = [3]
    asset_tag_ids = [1]

    filters {
      name        = "Status"
      values      = ["SUCCESS", "FAILED"]
      exact_match = "1"
    }

    timeouts {
      invoke = "15m"
    }
  }
}
```
