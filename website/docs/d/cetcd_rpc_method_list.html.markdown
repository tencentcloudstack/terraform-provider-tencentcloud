---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_rpc_method_list"
sidebar_current: "docs-tencentcloud-data_source-cetcd_rpc_method_list"
description: |-
  Use this data source to query the gRPC method list.
---

# tencentcloud_cetcd_rpc_method_list

Use this data source to query the gRPC method list.

## Example Usage

```hcl
data "tencentcloud_cetcd_rpc_method_list" "example" {
  instance_id = "etcd-12345678"
  pod_name    = "etcd-12345678-etcd-0"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) etcd instance ID.
* `pod_name` - (Required, String) etcd cluster pod name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `name` - Method name.
* `id` - ID of the data source, a random token.
* `method_list` - gRPC method list.


