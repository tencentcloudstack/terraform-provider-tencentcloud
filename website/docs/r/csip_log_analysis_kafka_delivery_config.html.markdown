---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_log_analysis_kafka_delivery_config"
sidebar_current: "docs-tencentcloud-resource-csip_log_analysis_kafka_delivery_config"
description: |-
  Provides a resource to manage the log analysis Kafka delivery configuration of Cloud Security Posture Management (CSIP). Create and update call ModifyLogAnalysisKafkaDeliveryConfig and ModifyLogAnalysisKafkaDeliveryDetail, read calls DescribeLogAnalysisKafkaDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.
---

# tencentcloud_csip_log_analysis_kafka_delivery_config

Provides a resource to manage the log analysis Kafka delivery configuration of Cloud Security Posture Management (CSIP). Create and update call ModifyLogAnalysisKafkaDeliveryConfig and ModifyLogAnalysisKafkaDeliveryDetail, read calls DescribeLogAnalysisKafkaDelivery. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `delivery_categories` - (Optional, List) Delivery configuration aggregated by log category.
* `kafka_config` - (Optional, Object) kafka access configuration.
* `member_id` - (Optional, List) Member id of the organization account.
* `source_app_ids` - (Optional, List) List of member AppIds from which data is collected in multi-account scenarios.

The `delivery_categories` object supports the following:

* `delivery_status` - (Optional, Int) Category-level aggregation delivery status. Read-only field, ignored when writing. 0: Not configured; 1: Normal; 2: Abnormal; 4: Disabled.
* `log_category` - (Optional, String) Log category.
* `product` - (Optional, String) Product name.
* `rule_groups` - (Optional, List) All shipping rule groups under this category. The request is the complete set: Rule groups that exist in the database but are not submitted this time will be deleted.
* `switch` - (Optional, Int) Category-level shipping switch. 0: Disabled; 1: Enabled.

The `rule_groups` object of `delivery_categories` supports the following:

* `delivery_status` - (Optional, Int) Delivery status of this rule group. Read-only field, ignored when writing.
* `error_info` - (Optional, String) Error message of this rule group. Read-only field, ignored when writing.
* `instance_id` - (Optional, String) CLS delivery task ID. Read-only field, ignored when writing.
* `is_all_sub_category` - (Optional, Int) Whether to deliver all subcategories under this category. 0: No; 1: Yes.
* `log_sub_category` - (Optional, List) Log subcategories delivered by this group.
* `logset_id` - (Optional, String) Logset ID.
* `logset_name` - (Optional, String) Logset name.
* `region` - (Optional, String) Target region.
* `topic_id` - (Optional, String) Kafka TopicId / CLS TopicId.
* `topic_name` - (Optional, String) Kafka TopicName.
* `update_time` - (Optional, String) Last updated time. Read-only field, ignored when writing.

The `kafka_config` object supports the following:

* `access_method` - (Optional, Int) Access mode. 1: public domain access; 2: support environment access; 3: other access; 4: vpc access.
* `band_width` - (Optional, Int) Peak bandwidth.
* `ckafka_uin` - (Optional, String) kafka uin.
* `disk_size` - (Optional, Int) Disk capacity.
* `enable_ssl` - (Optional, Int) Whether to enable SSL.
* `has_pwd` - (Optional, Int) 0: no password; 1: password required.
* `instance_status` - (Optional, Int) Delivery status. 1: Healthy; 2: Warning; 3: Abnormal.
* `kafka_addr` - (Optional, String) Access address.
* `kafka_id` - (Optional, String) Instance ID, for example, ckafka-ce80kte5.
* `kafka_name` - (Optional, String) Instance name, for example, Cloud Mirror test environment.
* `kafka_version` - (Optional, String) kafka version.
* `password_type` - (Optional, Int) Password format type. 0: Ciphertext; 1: Plaintext. Valid values: 0: Ciphertext; 1: Plaintext.
* `password` - (Optional, String) Password.
* `region` - (Optional, String) Region.
* `subnet_id` - (Optional, String) Subnet id.
* `user_name` - (Optional, String) Username.
* `vpc_id` - (Optional, String) vpcid.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Opaque id of the log analysis Kafka delivery configuration, generated by the provider; it has no cloud-side meaning.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeLogAnalysisKafkaDelivery](https://www.tencentcloud.com/search/?wd=DescribeLogAnalysisKafkaDelivery&type=document&lang=en)
  - [ModifyLogAnalysisKafkaDeliveryConfig](https://www.tencentcloud.com/search/?wd=ModifyLogAnalysisKafkaDeliveryConfig&type=document&lang=en)
  - [ModifyLogAnalysisKafkaDeliveryDetail](https://www.tencentcloud.com/search/?wd=ModifyLogAnalysisKafkaDeliveryDetail&type=document&lang=en)
* Read: [DescribeLogAnalysisKafkaDelivery](https://www.tencentcloud.com/search/?wd=DescribeLogAnalysisKafkaDelivery&type=document&lang=en)
* Update:
  - [DescribeLogAnalysisKafkaDelivery](https://www.tencentcloud.com/search/?wd=DescribeLogAnalysisKafkaDelivery&type=document&lang=en)
  - [ModifyLogAnalysisKafkaDeliveryConfig](https://www.tencentcloud.com/search/?wd=ModifyLogAnalysisKafkaDeliveryConfig&type=document&lang=en)
  - [ModifyLogAnalysisKafkaDeliveryDetail](https://www.tencentcloud.com/search/?wd=ModifyLogAnalysisKafkaDeliveryDetail&type=document&lang=en)

## Import

Csip log analysis kafka delivery config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_log_analysis_kafka_delivery_config.example tf-example-id
```

