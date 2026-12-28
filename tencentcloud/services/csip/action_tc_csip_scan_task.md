Provides an action to create a CSIP (Cloud Security Intelligence Platform) immediate scan task via the CreateScanTask API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_csip_scan_task" "example" {
  config {
    member_id    = ["mem-6wfo0fzks3"]
    task_mode    = 3
    rule_ids     = ["tc_003"]
    standard_ids = [3, 5]
  }
}
```
