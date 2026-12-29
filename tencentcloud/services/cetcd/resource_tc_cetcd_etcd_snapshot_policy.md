Provides a resource to manage an etcd snapshot policy.

Example Usage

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

Import

Cetcd etcd snapshot policy can be imported using the composite id instance_id#snapshot_policy_name, e.g.

```
terraform import tencentcloud_cetcd_etcd_snapshot_policy.example etcd-abcd1234#tf-example-snapshot-policy
```
