Provides a resource to manage the log analysis Kafka delivery configuration of Cloud Security Posture Management (CSIP). Create and update call ModifyLogAnalysisKafkaDeliveryConfig and ModifyLogAnalysisKafkaDeliveryDetail, read calls DescribeLogAnalysisKafkaDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_log_analysis_kafka_delivery_config" "example" {
  member_id = ["1200000001"]

  kafka_config = {
    kafka_name    = "tf-example-kafka"
    kafka_id      = "ckafka-example"
    access_method = 4
    kafka_addr    = "10.0.0.1:9092"
    user_name     = "tf-example"
    has_pwd       = 1
    password      = "tf-example-password"
    enable_ssl    = 0
    region        = "ap-guangzhou"
    band_width    = 40
    disk_size     = 200
    kafka_version = "2.8.2"
    vpc_id        = "vpc-example"
    subnet_id     = "subnet-example"
    password_type = 1
  }

  source_app_ids = [1250000000]

  delivery_categories = [
    {
      product      = "cwp"
      log_category = "host"
      switch       = 1
      rule_groups = [
        {
          log_sub_category    = ["baseline"]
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

Csip log analysis kafka delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_kafka_delivery_config.example tf-example-id
```
