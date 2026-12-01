---
subcategory: "Cloud Log Service(CLS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cls_cloud_product_log_task"
sidebar_current: "docs-tencentcloud-resource-cls_cloud_product_log_task"
description: |-
  Provides a resource to create a cls cloud product log task
---

# tencentcloud_cls_cloud_product_log_task

Provides a resource to create a cls cloud product log task

~> **NOTE:** This resource has been deprecated in Terraform TencentCloud provider version 1.81.188. Please use `tencentcloud_cls_cloud_product_log_task_v2` instead.

~> **NOTE:** Using this resource will create new `logset` and `topic`

## Example Usage

```hcl
resource "tencentcloud_cls_cloud_product_log_task" "example" {
  instance_id          = "postgres-1p7xvpc1"
  assumer_name         = "PostgreSQL"
  log_type             = "PostgreSQL-SLOW"
  cloud_product_region = "gz"
  cls_region           = "ap-guangzhou"
  logset_name          = "tf-example"
  topic_name           = "tf-example"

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

## Argument Reference

The following arguments are supported:

* `assumer_name` - (Required, String) Cloud product identifier. Supported products: `APIS`, `BH`, `CDB`, `CDS`, `CFS`, `CLB`, `CSIP`, `CWP`, `DCDB`, `DNSPod`, `EMR`, `HTTPDNS`, `KHL`, `llmsgw`, `MariaDB`, `MDP`, `MongoDB`, `PostgreSQL`, `TCSS`, `TDSQL-C`, `TDStore`, `TencentDB-Redis`, `TEO`, `TokenHub`, `TSE`.
* `cloud_product_region` - (Required, String) Cloud product region. The input format varies by log type:
- Short region code (e.g., `gz`, `sh`, `bj`): applies to APIS (all log types), CDB-AUDIT, TDSQL-C-AUDIT, TDMYSQL-SLOW, DCDB (all log types), MariaDB (all log types), PostgreSQL (all log types), MongoDB-AUDIT (note: different from SlowLog/ErrorLog/OperationLog), TencentDB-Redis (all log types), EMR-OPERATION.
- Long region code (e.g., `ap-guangzhou`, `ap-shanghai`, `ap-singapore`): applies to CDS (all log types), MongoDB-SlowLog, MongoDB-ErrorLog, MongoDB-OperationLog, DNSPod-RESOLVELOG, HTTPDNS-RESOLVELOG, MDP-SSAI, CFS-AUDIT, TEO-INEFERENCE, TokenHub-ActivityLog, TokenHub-AuditLog, llmsgw-mcp-security-alarm, CSIP, TCSS, TSE, CWP, KHL.
- BH Polaris name: applies to BH (all log types), values: `overseas-polaris` (Hong Kong and other overseas regions), `fsi-polaris` (finance zone), `general-polaris` (general zone), `intl-sg-prod` (international site).
* `cls_region` - (Required, String) CLS target region.
* `instance_id` - (Required, String) Instance ID.
* `log_type` - (Required, String) Log type. The supported log types for each cloud product (`assumer_name`) are as follows:
- `APIS`: `APIS-ACCESS`
- `BH`: `BH-COMMANDLOG`, `BH-FILELOG`
- `CDB`: `CDB-AUDIT`
- `CDS`: `CDS-AUDIT`, `CDS-RISK`
- `CFS`: `CFS-AUDIT`
- `CLB`: `CMR-SPEND`
- `CSIP`: `CSIP`
- `CWP`: `CWP`
- `DCDB`: `DCDB-AUDIT`, `DCDB-ERROR`, `DCDB-SLOW`
- `DNSPod`: `DNSPod-RESOLVELOG`
- `EMR`: `EMR-OPERATION`
- `HTTPDNS`: `HTTPDNS-RESOLVELOG`
- `MariaDB`: `MariaDB-AUDIT`, `MariaDB-ERROR`, `MariaDB-SLOW`
- `MDP`: `MDP-SSAI`
- `MongoDB`: `MongoDB-AUDIT`, `MongoDB-ErrorLog`, `MongoDB-OperationLog`, `MongoDB-SlowLog`
- `PostgreSQL`: `PostgreSQL-AUDIT`, `PostgreSQL-ERROR`, `PostgreSQL-SLOW`
- `TCSS`: `TCSS`
- `TDSQL-C`: `TDSQL-C-AUDIT`
- `TDStore`: `TDMYSQL-SLOW`
- `TencentDB-Redis`: `Redis-AUDIT`, `Redis-ERROR`, `Redis-SLOW`
- `TEO`: `TEO-INEFERENCE`
- `llmsgw`: `llmsgw-mcp-security-alarm`.
* `extend` - (Optional, String) Log configuration extension information, generally used to store additional log delivery configurations.
* `logset_name` - (Optional, String) Log set name, it will be automatically created.
* `topic_config` - (Optional, List, ForceNew) Log topic information. When a cloud product log delivery task is created with `topic_name`, a log topic with these attributes will be created. Note: this parameter takes effect only at creation time; the API does not support modifying or querying it, so any change to it will force the task to be recreated.
* `topic_name` - (Optional, String) The name of the log topic, it will be automatically created.

The `anonymous_access` object of `extends` supports the following:

* `conditions` - (Optional, List) Condition list.
* `operations` - (Optional, List) Operation list, supports `trackLog` (JS/HTTP log upload) and `realtimeProducer` (Kafka protocol log upload).

The `conditions` object of `anonymous_access` supports the following:

* `attributes` - (Optional, String) Condition attribute, currently only supports `VpcID`.
* `condition_value` - (Optional, String) The value corresponding to the condition attribute.
* `rule` - (Optional, Int) Condition rule, 1: equal, 2: not equal.

The `custom_kms_info` object of `topic_config` supports the following:

* `kms_key_id` - (Optional, String) KMS key ID.
* `kms_region` - (Optional, String) Region supported by KMS, format: `ap-guangzhou`. Refer to the TencentCloud Key Management System documentation.

The `extends` object of `topic_config` supports the following:

* `anonymous_access` - (Optional, List) Anonymous access configuration of the log topic.

The `topic_config` object supports the following:

* `auto_split` - (Optional, Bool) Whether to enable automatic splitting. Default is true. Unset means following the API default; explicitly set `false` to disable it.
* `billing_mode` - (Optional, Int) Billing mode. Enumerated values:
- 0: pay-as-you-go by used features
- 1: pay by raw log volume (currently only available to a limited number of customers).
* `custom_kms_info` - (Optional, List) User-defined KMS key information; if empty, the default key (alias KMS-CLS) is used. Only takes effect when `encryption` is 1.
* `describes` - (Optional, String) Topic description.
* `encryption` - (Optional, Int) Encryption related parameters. This parameter can only be set by whitelisted users in supported regions. Enumerated values:
- 0: no encryption
- 1: kms-cls cloud product key encryption. Default is 0.
* `extends` - (Optional, List) Topic extension information.
* `hot_period` - (Optional, Int) 0: disable log tiering. Non-zero: number of days in standard storage after log tiering is enabled; must be greater than or equal to 7 and less than `period`. Only takes effect when `storage_type` is `hot`; metric topics do not support this configuration.
* `is_source_from` - (Optional, Bool) Whether to record the public network source IP and the server receiving time.
* `is_web_tracking` - (Optional, Bool) Authentication-free switch. false: disabled; true: enabled. Default is false. After enabling, specified operations are allowed to access the log topic anonymously.
* `max_split_partitions` - (Optional, Int) The maximum number of partitions allowed per topic after automatic splitting is enabled. Default is 50.
* `partition_count` - (Optional, Int) Number of topic partitions. 1 is created by default, up to 10 partitions are supported.
* `period` - (Optional, Int) Log storage time in days. Log topics: 1 to 3600 days for standard storage, 7 to 3600 days for low-frequency storage. Metric topics: 1 to 3600 days. A value of 3640 means permanent retention.
* `storage_type` - (Optional, String) Topic storage type, values: `hot` (standard storage), `cold` (low-frequency storage). Metric topics do not support this configuration. Default is `hot`.
* `topic_id` - (Optional, String, ForceNew) User-defined topic ID, format: `custom-part-APPID`. Automatically generated if not set.
- The custom part supports lowercase letters, digits and `-`, cannot start or end with `-`, and must be 3 to 40 characters long.
- The suffix must be `-` followed by the user APPID, which can be queried at https://console.cloud.tencent.com/developer.
- If specified, it must be unique across all regions.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `logset_id` - Log set ID.
* `topic_id` - Log theme ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudProductLogCollection](https://www.tencentcloud.com/document/api/614/80568)
  - [DescribeCloudProductLogTasks](https://www.tencentcloud.com/document/api/614/80566)
* Read: [DescribeCloudProductLogTasks](https://www.tencentcloud.com/document/api/614/80566)
* Update: [ModifyCloudProductLogCollection](https://www.tencentcloud.com/document/api/614/80565)
* Delete:
  - [DeleteCloudProductLogCollection](https://www.tencentcloud.com/document/api/614/80567)
  - [DeleteLogset](https://www.tencentcloud.com/document/api/614/42779)
  - [DeleteTopic](https://www.tencentcloud.com/document/api/614/42784)
  - [DescribeCloudProductLogTasks](https://www.tencentcloud.com/document/api/614/80566)

## Import

cls cloud product log task can be imported using the id, e.g.

```
terraform import tencentcloud_cls_cloud_product_log_task.example postgres-1p7xvpc1#PostgreSQL#PostgreSQL-SLOW#gz
```

