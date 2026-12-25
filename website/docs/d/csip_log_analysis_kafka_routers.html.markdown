---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_log_analysis_kafka_routers"
sidebar_current: "docs-tencentcloud-data_source-csip_log_analysis_kafka_routers"
description: |-
  Use this data source to query the CKafka routers of a CSIP log analysis CKafka instance.
---

# tencentcloud_csip_log_analysis_kafka_routers

Use this data source to query the CKafka routers of a CSIP log analysis CKafka instance.

## Example Usage

```hcl
data "tencentcloud_csip_log_analysis_kafka_routers" "example" {
  region_id  = "ap-guangzhou"
  instance   = "ckafka-7ghz3q2m"
  ckafka_uin = "100000000001"
  member_id  = ["mem-6wfo0fzks3"]
}
```

## Argument Reference

The following arguments are supported:

* `ckafka_uin` - (Required, String) UIN of the account that owns the CKafka resource. When called by the current account it must match the login account UIN.
* `instance` - (Required, String) ID of the CKafka instance whose routers are queried, for example ckafka-7ghz3q2m.
* `region_id` - (Required, String) Region ID of the CKafka instance, for example ap-guangzhou.
* `member_id` - (Optional, List) Member IDs of the organization account.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `enable_ssl` - Whether SSL is enabled. Valid values: 0: not enabled; 1: enabled.
    * `has_pwd` - Whether password authentication is required. Valid values: 0: no password required; 1: password required.
    * `vip` - CKafka access address, in the format of domain or IP plus port, for example kafka.example.com:9092.
  * `access_method` - CKafka access method. Valid values: 1: public domain access; 2: support environment access; 4: VPC internal route access.
  * `vip_list` - List of CKafka access addresses for this access method.
* `data` - CKafka router configurations returned for the three access methods: public domain, support environment and VPC internal route.
* `id` - ID of the data source, a random token.
* `request_id` - Unique request ID, returned by the server on every request (if the request failed to reach the server for other reasons, no RequestId is returned for that request). This RequestId must be provided when locating the problem.


