---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_credential"
sidebar_current: "docs-tencentcloud-ephemeral_resource-cetcd_credential"
description: |-
  Use this ephemeral resource to query the access credentials of an etcd instance. The value is not persisted in state and expires after use.
---

# tencentcloud_cetcd_credential

Use this ephemeral resource to query the access credentials of an etcd instance. The value is not persisted in state and expires after use.

~> **NOTE:** Ephemeral Resources are supported in HashiCorp Terraform version 1.10 and later.

## Example Usage

```hcl
ephemeral "tencentcloud_cetcd_credential" "example" {
  instance_id = "etcd-abcd1234"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) ID of the etcd instance.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `ca_cert` - CA certificate. Note: This field may return null, indicating that no valid values can be obtained.
  * `cert` - Certificate. Note: This field may return null, indicating that no valid values can be obtained.
  * `key` - Private key. Note: This field may return null, indicating that no valid values can be obtained.
* `credentials` - Access credentials. Note: This field may return null, indicating that no valid values can be obtained.

## API Reference

This ephemeral resource reads the following TencentCloud APIs:

* Open: [DescribeEtcdCredentials](https://www.tencentcloud.com/search/?wd=DescribeEtcdCredentials&type=document&lang=en)

