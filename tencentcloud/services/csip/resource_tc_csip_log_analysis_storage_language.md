Provides a resource to manage the CSIP log analysis storage language configuration. Create and update both call the ModifyLogAnalysisStorageLanguage API, read calls DescribeLogAnalysisStorageLanguage. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_storage_language" "example" {
  member_id = ["mem-xxxxxxxxxxxxxxxxxxxxx70"]
  storage_language_list = [
    {
      product  = "csip_soc"
      language = "en"
    },
  ]
}
```

Import

Csip log analysis storage language can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_storage_language.example default
```
