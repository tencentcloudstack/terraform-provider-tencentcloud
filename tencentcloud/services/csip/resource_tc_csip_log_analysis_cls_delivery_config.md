Provides a resource to manage the log analysis CLS delivery configuration of Cloud Security Posture Management (CSIP). Create and update call ModifyLogAnalysisCLSDeliveryConfig and ModifyLogAnalysisCLSDeliveryDetail, read calls DescribeLogAnalysisCLSDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_cls_delivery_config" "example" {
  member_id      = ["mem-example"]
  source_app_ids = [1250000001]

  delivery_categories = [
    {
      product      = "cwp"
      log_category = "process_log"
      switch       = 1
      rule_groups = [
        {
          log_sub_category    = ["process_launch"]
          is_all_sub_category = 1
          region              = "ap-guangzhou"
          logset_id           = "logset-example"
          logset_name         = "tf-example-logset"
          topic_id            = "topic-example"
          topic_name          = "tf-example-topic"
        },
      ]
    },
  ]
}
```

Import

Csip log analysis CLS delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_cls_delivery_config.example tf-example-id
```
