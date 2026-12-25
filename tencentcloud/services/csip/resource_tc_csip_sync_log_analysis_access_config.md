Provides a resource to manage the CSIP log analysis access sync configuration. Create and update both call the SyncLogAnalysisAccessConfig API, read calls DescribeLogAnalysisAccessSyncList. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_sync_log_analysis_access_config" "example" {
  sync_mode      = 1
  target_app_ids = [1300000001]
  member_id      = ["mem-12345"]
}
```

Import

Csip sync log analysis access config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_sync_log_analysis_access_config.example csip-sync-config-12345
```
