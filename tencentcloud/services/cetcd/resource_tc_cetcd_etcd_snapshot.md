Provides a resource to create a snapshot of an etcd instance.

Example Usage

```hcl
resource "tencentcloud_cetcd_etcd_snapshot" "example" {
  instance_id   = "etcd-abcd1234"
  snapshot_name = "tf-example-snapshot"
  user          = "backup-user"
  password      = "backup-password"
}
```

Import

Cetcd etcd snapshot can be imported using the composite id instance_id#snapshot_name, e.g.

```
terraform import tencentcloud_cetcd_etcd_snapshot.example etcd-abcd1234#tf-example-snapshot
```
