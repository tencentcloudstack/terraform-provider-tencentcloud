---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_etcd_snapshot"
sidebar_current: "docs-tencentcloud-resource-cetcd_etcd_snapshot"
description: |-
  Provides a resource to create a snapshot of an etcd instance.
---

# tencentcloud_cetcd_etcd_snapshot

Provides a resource to create a snapshot of an etcd instance.

## Example Usage

```hcl
resource "tencentcloud_cetcd_etcd_snapshot" "example" {
  instance_id   = "etcd-abcd1234"
  snapshot_name = "tf-example-snapshot"
  user          = "backup-user"
  password      = "backup-password"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) Etcd instance id.
* `snapshot_name` - (Required, String) Etcd snapshot name.
* `password` - (Optional, String) Backup password.
* `user` - (Optional, String) Backup user name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, composed of instance id and snapshot name in the format `instance_id#snapshot_name`.
* `size` - Snapshot size.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateEtcdSnapshot](https://www.tencentcloud.com/search/?wd=CreateEtcdSnapshot&type=document&lang=en)
  - [DescribeEtcdSnapshots](https://www.tencentcloud.com/search/?wd=DescribeEtcdSnapshots&type=document&lang=en)
* Read: [DescribeEtcdSnapshots](https://www.tencentcloud.com/search/?wd=DescribeEtcdSnapshots&type=document&lang=en)
* Delete: [DeleteEtcdSnapshot](https://www.tencentcloud.com/search/?wd=DeleteEtcdSnapshot&type=document&lang=en)

## Import

Cetcd etcd snapshot can be imported using the composite id instance_id#snapshot_name, e.g.

```
terraform import tencentcloud_cetcd_etcd_snapshot.example etcd-abcd1234#tf-example-snapshot
```

