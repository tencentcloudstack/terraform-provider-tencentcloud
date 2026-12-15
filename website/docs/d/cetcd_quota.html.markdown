---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_quota"
sidebar_current: "docs-tencentcloud-data_source-cetcd_quota"
description: |-
  Use this data source to query the etcd cluster quota.
---

# tencentcloud_cetcd_quota

Use this data source to query the etcd cluster quota.

## Example Usage

```hcl
data "tencentcloud_cetcd_quota" "example" {}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.
* `quota_limit` - Current quota limit.


