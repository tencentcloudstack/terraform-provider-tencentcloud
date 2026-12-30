Provides a resource to manage the CBS disk security configurations. Create and update both call the ModifyDiskSecurityConfigurations API, read calls DescribeDiskSecurityConfigurations. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_cbs_disk_security_configurations" "example" {
  bind_auto_snapshot_policy = ["ap-guangzhou-3"]
  backup_delete_disk        = ["ap-shanghai-2"]
}
```

Import

CBS disk security configurations can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_cbs_disk_security_configurations.example default
```
