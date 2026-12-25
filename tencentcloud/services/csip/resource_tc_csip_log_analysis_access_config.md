Provides a resource to manage the CSIP log analysis access configuration. Create and update both call the ModifyLogAnalysisAccessConfig API, read calls DescribeLogAnalysisAccessConfig. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_access_config" "example" {
  member_id = ["mem-1234567890abcdef"]
  log_access_change_list = [
    {
      log_expire_time = "2026-07-23 00:00:00"
    },
  ]
}
```

Import

Csip log analysis access config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_access_config.example default
```
