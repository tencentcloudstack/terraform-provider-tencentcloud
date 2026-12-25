Provides a resource to manage the CSIP log analysis Splunk delivery configuration. Create and update both call the ModifyLogAnalysisSplunkDeliveryConfig API, read calls DescribeLogAnalysisSplunkDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_splunk_delivery_config" "example" {
  splunk_config = {
    network_type   = 1
    service_type   = 2
    hec_ip         = "10.0.0.1"
    hec_port       = 8088
    hec_token      = "tf-example-hec-token"
    custom_uri     = "/services/collector"
    source_type    = "csip"
    index_name     = "csip_soc"
    splunk_uin     = "100000000001"
    region         = "ap-guangzhou"
    auth_type      = 1
    enable_indexer = 1
  }

  delivery_configs = [
    {
      product             = "csip_soc"
      log_category        = "alert_center"
      switch              = 1
      instance_id         = "51c9f8a8-fa87-4b62-98d8-06103154d84b"
      log_sub_category    = ["vul_defence"]
      is_all_sub_category = 0
      uin                 = ["100000000001"]
      member_id           = ["mem-example0001"]
    },
  ]

  member_id = ["mem-example0001"]
}
```

Import

CSIP log analysis Splunk delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_splunk_delivery_config.example default
```
