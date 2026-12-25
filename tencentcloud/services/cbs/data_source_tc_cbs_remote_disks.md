Use this data source to query the list of CBS remote disks (single-replica SSD disks).

Example Usage

```hcl
data "tencentcloud_cbs_remote_disks" "example" {
  filters = [
    {
      name   = "remote-disk-state"
      values = ["ATTACHED"]
    },
  ]
}
```
