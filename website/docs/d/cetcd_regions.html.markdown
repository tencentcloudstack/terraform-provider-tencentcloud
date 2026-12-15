---
subcategory: "Cloud Native etcd(cetcd)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_regions"
sidebar_current: "docs-tencentcloud-data_source-cetcd_regions"
description: |-
  Use this data source to query the list of regions supported by etcd.
---

# tencentcloud_cetcd_regions

Use this data source to query the list of regions supported by etcd.

## Example Usage

```hcl
data "tencentcloud_cetcd_regions" "example" {}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `alias` - Region alias. Note: this field may return null, indicating that no valid values can be obtained.
  * `feature_gates` - Region feature gates (all attributes are returned in JSON format). Note: this field may return null, indicating that no valid values can be obtained.
  * `region_id` - Region ID. Note: this field may return null, indicating that no valid values can be obtained.
  * `region_name` - Region name. Note: this field may return null, indicating that no valid values can be obtained.
  * `remark` - Region allowlist. Note: this field may return null, indicating that no valid values can be obtained.
  * `status` - Region status. Note: this field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.
* `regions` - List of supported regions. Note: this field may return null, indicating that no valid values can be obtained.


