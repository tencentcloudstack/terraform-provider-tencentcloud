---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_log_analysis_kafka_instances"
sidebar_current: "docs-tencentcloud-data_source-csip_log_analysis_kafka_instances"
description: |-
  Use this data source to query the list of running CKafka instances under log analysis.
---

# tencentcloud_csip_log_analysis_kafka_instances

Use this data source to query the list of running CKafka instances under log analysis.

## Example Usage

```hcl
data "tencentcloud_csip_log_analysis_kafka_instances" "example" {
  ckafka_uin = "100012345678"
  member_id  = ["mem-example-1a"]
}
```

## Argument Reference

The following arguments are supported:

* `ckafka_uin` - (Required, String) UIN of the account that owns the CKafka resource. When called by the current account, it must be consistent with the login account UIN.
* `member_id` - (Optional, List) Member ID of the organization account.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `instance_name` - CKafka instance name.
  * `instance` - CKafka instance ID.
  * `region_id` - Region ID of the CKafka instance, for example ap-guangzhou.
* `data` - List of running CKafka instances, returned in aggregate by region query results.
* `id` - ID of the data source, a random token.


