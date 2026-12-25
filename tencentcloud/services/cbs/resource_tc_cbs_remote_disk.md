Provides a resource to manage a single CBS remote disk.

Example Usage

```hcl
resource "tencentcloud_cbs_remote_disk" "example" {
  disk_charge_type = "PREPAID"
  disk_size        = 2000
  instance_id      = "ins-12345"
  placement = {
    zone    = "ap-guangzhou-3"
    cage_id = "cage-12345"
    cdc_id  = "cluster-12345"
  }
  disk_charge_prepaid = {
    period     = 1
    renew_flag = "NOTIFY_AND_MANUAL_RENEW"
  }
  disk_name       = "tf-example-remote-disk"
  auto_renew_flag = "NOTIFY_AND_MANUAL_RENEW"
  project_id      = 0
}
```

Import

CBS remote disk can be imported using the id, e.g.

```
terraform import tencentcloud_cbs_remote_disk.example disk-12345
```
