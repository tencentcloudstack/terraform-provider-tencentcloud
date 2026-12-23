Provides a resource to manage the CSIP log analysis store region. Create and update both call the ModifyLogAnalysisStoreRegion API, read calls DescribeLogAnalysisStoreRegion. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_store_region" "example" {
  store_region      = "ap-shanghai"
  clean_history_log = false
  member_id         = ["mem-1000096"]
}
```

Import

Csip log analysis store region can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_store_region.example csip-log-analysis-store-region
```
