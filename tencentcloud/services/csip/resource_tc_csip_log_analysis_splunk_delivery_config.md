Provides a resource to manage the SPLUNK delivery configuration of CSIP log analysis. Create and update both call the ModifyLogAnalysisSplunkDeliveryConfig API, read calls DescribeLogAnalysisSplunkDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_splunk_delivery_config" "example" {
  splunk_config = {
    network_type   = 1
    service_type   = 2
    hec_ip         = "10.0.0.1"
    hec_port       = 8088
    hec_token      = "hec-token"
    custom_uri     = "/services/collector"
    source_type    = "http:csip"
    index_name     = "csip-index"
    splunk_uin     = "100000000001"
    auth_type      = 0
    enable_indexer = 1
    source         = "csip"
  }
  delivery_configs = [
    {
      product             = "cwp"
      log_category        = "HostBased"
      switch              = 1
      is_all_sub_category = 1
    },
  ]
  source_app_ids = [1250000001]
}
```

Import

CSIP log analysis splunk delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_splunk_delivery_config.example id-12345
```
