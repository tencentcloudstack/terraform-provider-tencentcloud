Provides a resource to manage the CSIP log analysis access auto sync configuration. Create and update both call the ModifyLogAnalysisAccessAutoSyncConfig API, read calls DescribeLogAnalysisAccessAutoSyncConfig. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_access_auto_sync_config" "example" {
  enabled               = true
  source_app_id         = 1250000001
  account_scope         = "SPECIFIED"
  sync_mode             = 2
  sync_storage_language = true
  target_app_ids        = [1250000002, 1250000003]
}
```

Import

Csip log analysis access auto sync config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_access_auto_sync_config.example auto-sync-config-id
```
