---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_available_versions"
sidebar_current: "docs-tencentcloud-data_source-cetcd_available_versions"
description: |-
  Use this data source to query the list of etcd available versions.
---

# tencentcloud_cetcd_available_versions

Use this data source to query the list of etcd available versions.

## Example Usage

```hcl
data "tencentcloud_cetcd_available_versions" "example" {
}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `name` - Version name. Note: this field may return null, indicating that no valid values can be obtained.
  * `remark` - Remark information. Note: this field may return null, indicating that no valid values can be obtained.
  * `version` - Version information. Note: this field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.
* `versions` - Supported version list. Note: this field may return null, indicating that no valid values can be obtained.


