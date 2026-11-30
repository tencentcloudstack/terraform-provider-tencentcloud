Provides a resource to create a cls cloud product log task

~> **NOTE:** This resource has been deprecated in Terraform TencentCloud provider version 1.81.188. Please use `tencentcloud_cls_cloud_product_log_task_v2` instead.

~> **NOTE:** Using this resource will create new `logset` and `topic`

Example Usage

```hcl
resource "tencentcloud_cls_cloud_product_log_task" "example" {
  instance_id          = "postgres-1p7xvpc1"
  assumer_name         = "PostgreSQL"
  log_type             = "PostgreSQL-SLOW"
  cloud_product_region = "gz"
  cls_region           = "ap-guangzhou"
  logset_name          = "tf-example"
  topic_name           = "tf-example"

  tags {
    key   = "createdBy"
    value = "terraform"
  }

  topic_config {
    partition_count = 2
    storage_type    = "hot"
    period          = 10
    describes       = "tf-example-topic"

    extends {
      anonymous_access {
        operations = ["trackLog"]

        conditions {
          attributes      = "VpcID"
          rule            = 1
          condition_value = "v-123456"
        }
      }
    }
  }
}
```

Argument Reference

The following arguments are supported:

* `instance_id` - (Required) Instance ID. Obtain it from the official documentation of the corresponding cloud product.
* `assumer_name` - (Required) Cloud product identification. Supported values: APIS, BH, CDB, CDS, CFS, CLB, CSIP, CWP, DCDB, DNSPod, EMR, HTTPDNS, KHL, llmsgw, MariaDB, MDP, MongoDB, PostgreSQL, TCSS, TDSQL-C, TDStore, TencentDB-Redis, TEO, TokenHub, TSE.
* `log_type` - (Required) Log type, must correspond to the `assumer_name` value. Supported values: APIS-ACCESS, BH-COMMANDLOG, BH-FILELOG, CDB-AUDIT, CDS-AUDIT, CDS-RISK, CFS-AUDIT, CMR-SPEND, CSIP, CWP, DCDB-AUDIT, DCDB-ERROR, DCDB-SLOW, DNSPod-RESOLVELOG, EMR-OPERATION, HTTPDNS-RESOLVELOG, MariaDB-AUDIT, MariaDB-ERROR, MariaDB-SLOW, MDP-SSAI, MongoDB-AUDIT, MongoDB-ErrorLog, MongoDB-OperationLog, MongoDB-SlowLog, PostgreSQL-AUDIT, PostgreSQL-ERROR, PostgreSQL-SLOW, TCSS, TDSQL-C-AUDIT, TDMYSQL-SLOW, Redis-AUDIT, Redis-ERROR, Redis-SLOW, TEO-INEFERENCE, llmsgw-mcp-security-alarm.
* `cloud_product_region` - (Required) Cloud product region. The input format varies by log type:
  - Short region code (e.g., `gz`, `sh`, `bj`): applies to APIS (all), CDB-AUDIT, TDSQL-C-AUDIT, TDMYSQL-SLOW, DCDB (all), MariaDB (all), PostgreSQL (all), MongoDB-AUDIT, TencentDB-Redis (all), EMR-OPERATION.
  - Long region code (e.g., `ap-guangzhou`, `ap-shanghai`): applies to CDS (all), MongoDB-SlowLog, MongoDB-ErrorLog, MongoDB-OperationLog, DNSPod-RESOLVELOG, HTTPDNS-RESOLVELOG, MDP-SSAI, CFS-AUDIT, TEO-INEFERENCE, CSIP, TCSS, TSE, CWP, KHL.
  - BH Polaris name: applies to BH (all), values: `overseas-polaris`, `fsi-polaris`, `general-polaris`, `intl-sg-prod`.
* `cls_region` - (Required) CLS target region. Refer to the region list documentation for supported regions.
* `logset_name` - (Optional) Log set name, required when `logset_id` is not specified. If the log set does not exist, it will be created automatically.
* `topic_name` - (Optional) Log topic name, required when `topic_id` is not specified. If the log topic does not exist, it will be created automatically.
* `extend` - (Optional) Log configuration extension information, generally used to store additional log delivery configurations.
* `tags` - (Optional) Tag description list. Up to 10 tag key-value pairs are supported, and a resource can only be bound to the same tag key once. Tags are bound to the associated log topic.
  - `key` - (Required) Tag key.
  - `value` - (Required) Tag value.
* `topic_config` - (Optional) Log topic information. When a cloud product log delivery task is created with `topic_name`, a log topic with these attributes will be created.
  - `encryption` - (Optional) Encryption related parameters. This parameter can only be set by whitelisted users in supported regions. Enumerated values: 0 (no encryption), 1 (kms-cls cloud product key encryption). Default is 0.
  - `partition_count` - (Optional) Number of topic partitions. 1 is created by default, up to 10 partitions are supported.
  - `auto_split` - (Optional) Whether to enable automatic splitting. Default is true.
  - `max_split_partitions` - (Optional) The maximum number of partitions allowed per topic after automatic splitting is enabled. Default is 50.
  - `storage_type` - (Optional) Topic storage type, values: `hot` (standard storage), `cold` (low-frequency storage). Metric topics do not support this configuration. Default is `hot`.
  - `period` - (Optional) Log storage time in days. Log topics: 1 to 3600 days for standard storage, 7 to 3600 days for low-frequency storage. Metric topics: 1 to 3600 days. A value of 3640 means permanent retention.
  - `hot_period` - (Optional) 0: disable log tiering. Non-zero: number of days in standard storage after log tiering is enabled; must be greater than or equal to 7 and less than `period`. Only takes effect when `storage_type` is `hot`; metric topics do not support this configuration.
  - `billing_mode` - (Optional) Billing mode. Enumerated values: 0 (pay-as-you-go by used features), 1 (pay by raw log volume, currently only available to a limited number of customers).
  - `describes` - (Optional) Topic description.
  - `is_source_from` - (Optional) Whether to record the public network source IP and the server receiving time.
  - `is_web_tracking` - (Optional) Authentication-free switch. false: disabled; true: enabled. Default is false. After enabling, specified operations are allowed to access the log topic anonymously.
  - `custom_kms_info` - (Optional) User-defined KMS key information; if empty, the default key (alias KMS-CLS) is used. Only takes effect when `encryption` is 1.
    - `kms_region` - (Optional) Region supported by KMS, format: `ap-guangzhou`. Refer to the TencentCloud Key Management System documentation.
    - `kms_key_id` - (Optional) KMS key ID.
  - `topic_id` - (Optional) User-defined topic ID, format: `custom-part-APPID`. Automatically generated if not set. The custom part supports lowercase letters, digits and `-`, cannot start or end with `-`, and must be 3 to 40 characters long. The suffix must be `-` followed by the user APPID. If specified, it must be unique across all regions.
  - `extends` - (Optional) Topic extension information.
    - `anonymous_access` - (Optional) Anonymous access configuration of the log topic.
      - `operations` - (Optional) Operation list, supports `trackLog` (JS/HTTP log upload) and `realtimeProducer` (Kafka protocol log upload).
      - `conditions` - (Optional) Condition list.
        - `attributes` - (Optional) Condition attribute, currently only supports `VpcID`.
        - `rule` - (Optional) Condition rule, 1: equal, 2: not equal.
        - `condition_value` - (Optional) The value corresponding to the condition attribute.

Import

cls cloud product log task can be imported using the id, e.g.

```
terraform import tencentcloud_cls_cloud_product_log_task.example postgres-1p7xvpc1#PostgreSQL#PostgreSQL-SLOW#gz
```
