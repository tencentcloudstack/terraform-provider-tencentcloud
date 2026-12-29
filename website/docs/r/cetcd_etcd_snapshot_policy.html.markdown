---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_etcd_snapshot_policy"
sidebar_current: "docs-tencentcloud-resource-cetcd_etcd_snapshot_policy"
description: |-
  Provides a resource to manage an etcd snapshot policy.
---

# tencentcloud_cetcd_etcd_snapshot_policy

Provides a resource to manage an etcd snapshot policy.

## Example Usage

```hcl
resource "tencentcloud_cetcd_etcd_snapshot_policy" "example" {
  instance_id          = "etcd-abcd1234"
  snapshot_policy_name = "tf-example-snapshot-policy"

  backup_settings = {
    backup_interval  = 86400
    max_backup_count = 7
    cos_bucket_name  = "tf-example-bucket-1250000000"
  }
}
```

## Argument Reference

The following arguments are supported:

* `backup_settings` - (Required, Object) Backup settings.
* `instance_id` - (Required, String) etcd instance ID.
* `snapshot_policy_name` - (Required, String) Snapshot policy name.

The `backup_settings` object supports the following:

* `backup_interval` - (Required, Int) Backup interval (s). Note: This field may return null, indicating that no valid values can be obtained.
* `max_backup_count` - (Required, Int) Maximum number of backups. Note: This field may return null, indicating that no valid values can be obtained.
* `cos_bucket_name` - (Optional, String) COS bucket name. Note: This field may return null, indicating that no valid values can be obtained.
* `password` - (Optional, String) Password. Note: This field may return null, indicating that no valid values can be obtained.
* `user` - (Optional, String) Username. Note: This field may return null, indicating that no valid values can be obtained.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `instance_id#snapshot_policy_name`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create: [CreateEtcdSnapshotPolicy](https://www.tencentcloud.com/search/?wd=CreateEtcdSnapshotPolicy&type=document&lang=en)
* Read: [DescribeEtcdSnapshotPolicies](https://www.tencentcloud.com/search/?wd=DescribeEtcdSnapshotPolicies&type=document&lang=en)
* Update: [ModifyEtcdSnapshotPolicy](https://www.tencentcloud.com/search/?wd=ModifyEtcdSnapshotPolicy&type=document&lang=en)
* Delete: [DeleteEtcdSnapshotPolicy](https://www.tencentcloud.com/search/?wd=DeleteEtcdSnapshotPolicy&type=document&lang=en)

## Import

Cetcd etcd snapshot policy can be imported using the composite id instance_id#snapshot_policy_name, e.g.

```
terraform import tencentcloud_cetcd_etcd_snapshot_policy.example etcd-abcd1234#tf-example-snapshot-policy
```

