Provides a resource to manage a single CBS remote disk.

Example Usage

Create Post-Paid CBS Remote Disk

```hcl
resource "tencentcloud_cbs_remote_disk" "example" {
  disk_name        = "tf-example"
  disk_charge_type = "POSTPAID_BY_HOUR"
  disk_size        = 2000
  instance_id      = "ins-kej8dnoq"
  placement = {
    zone       = "ap-guangzhou-6"
    project_id = 0
  }
}
```

Create Pre-Paid CBS Remote Disk

```hcl
resource "tencentcloud_cbs_remote_disk" "example" {
  disk_name        = "tf-example"
  disk_charge_type = "PREPAID"
  disk_size        = 2000
  instance_id      = "ins-kej8dnoq"
  placement = {
    zone       = "ap-guangzhou-6"
    project_id = 0
  }

  disk_charge_prepaid = {
    period     = 1
    renew_flag = "NOTIFY_AND_MANUAL_RENEW"
  }
}
```

Import

CBS remote disk can be imported using the id, e.g.

```
terraform import tencentcloud_cbs_remote_disk.example rdisk-lub8gnzf
```
