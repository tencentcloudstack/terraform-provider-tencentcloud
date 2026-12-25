Provides a resource to attach a remote disk to a CBS instance.

Example Usage

```hcl
resource "tencentcloud_cbs_remote_disk_attachment" "example" {
  instance_id    = "ins-12345"
  remote_disk_id = "rdisk-12345"
}
```

Import

CBS remote disk attachment can be imported using the composite id instance_id#remote_disk_id, e.g.

```
terraform import tencentcloud_cbs_remote_disk_attachment.example ins-12345#rdisk-12345
```
