Provides a resource to manage the CSIP log analysis Kafka delivery configuration. Create and update both call ModifyLogAnalysisKafkaDeliveryConfig and ModifyLogAnalysisKafkaDeliveryDetail, read calls DescribeLogAnalysisKafkaDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_kafka_delivery_config" "example" {
  kafka_config = {
    kafka_name    = "csip-test-env"
    kafka_id      = "ckafka-ce80kte5"
    access_method = 2
    kafka_addr    = "21.204.240.3:9608"
    has_pwd       = 1
    password      = "fake-password"
    enable_ssl    = 1
    ckafka_uin    = "100014592178"
    region        = "ap-guangzhou"
  }
  delivery_categories = [
    {
      product      = "csip_soc"
      log_category = "alert_center"
      switch       = 1
      rule_groups = [
        {
          log_sub_category    = ["nat_acl"]
          is_all_sub_category = 0
          region              = "ap-guangzhou"
          topic_id            = "topic-12345"
          topic_name          = "csip_topic"
        },
      ]
    },
  ]
}
```

Import

CSIP log analysis Kafka delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_kafka_delivery_config.example default
```
