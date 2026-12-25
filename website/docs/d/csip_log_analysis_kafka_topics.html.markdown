---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_log_analysis_kafka_topics"
sidebar_current: "docs-tencentcloud-data_source-csip_log_analysis_kafka_topics"
description: |-
  Use this data source to query the list of CKafka topics used for CSIP log analysis.
---

# tencentcloud_csip_log_analysis_kafka_topics

Use this data source to query the list of CKafka topics used for CSIP log analysis.

## Example Usage

```hcl
data "tencentcloud_csip_log_analysis_kafka_topics" "example" {
  region_id  = "ap-guangzhou"
  instance   = "ckafka-7ghz3q2m"
  ckafka_uin = "100000000001"
  member_id  = ["mem-6wfo0fzks3"]
}
```

## Argument Reference

The following arguments are supported:

* `ckafka_uin` - (Required, String) UIN of the account that owns the CKafka resource. When called by the current account, it must be the same as the login account UIN.
* `instance` - (Required, String) ID of the CKafka instance whose topics are queried, for example ckafka-7ghz3q2m.
* `region_id` - (Required, String) Region ID of the CKafka instance, for example ap-guangzhou.
* `member_id` - (Optional, List) Member ID of the organization account.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `topic_id` - Topic ID.
  * `topic_name` - Topic name.
* `data` - List of CKafka topics. The API pages through all topics in the specified CKafka instance.
* `id` - ID of the data source, a random token.


