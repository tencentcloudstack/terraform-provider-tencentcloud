---
subcategory: "Cloud Block Storage(CBS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cbs_disk_security_configuration"
sidebar_current: "docs-tencentcloud-resource-cbs_disk_security_configuration"
description: |-
  Provides a resource to manage the CBS disk security configurations. Create and update both call the ModifyDiskSecurityConfigurations API, read calls DescribeDiskSecurityConfigurations, and delete calls DeleteDiskSecurityConfigurations.
---

# tencentcloud_cbs_disk_security_configuration

Provides a resource to manage the CBS disk security configurations. Create and update both call the ModifyDiskSecurityConfigurations API, read calls DescribeDiskSecurityConfigurations, and delete calls DeleteDiskSecurityConfigurations.

## Example Usage

```hcl
resource "tencentcloud_cbs_disk_security_configuration" "example" {
  bind_auto_snapshot_policy = ["ap-guangzhou-3"]
  backup_delete_disk        = ["ap-shanghai-2"]
}
```

## Argument Reference

The following arguments are supported:

* `backup_delete_disk` - (Optional, Set) Set of availability zones where snapshots are backed up by default when a disk is passively destroyed.
* `bind_auto_snapshot_policy` - (Optional, Set) Set of availability zones that bind the periodic snapshot policy by default.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Region of the disk security configurations, used as the unique id.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DeleteDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DeleteDiskSecurityConfigurations&type=document&lang=en)
  - [DescribeDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DescribeDiskSecurityConfigurations&type=document&lang=en)
  - [ModifyDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=ModifyDiskSecurityConfigurations&type=document&lang=en)
* Read: [DescribeDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DescribeDiskSecurityConfigurations&type=document&lang=en)
* Update:
  - [DeleteDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DeleteDiskSecurityConfigurations&type=document&lang=en)
  - [DescribeDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DescribeDiskSecurityConfigurations&type=document&lang=en)
  - [ModifyDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=ModifyDiskSecurityConfigurations&type=document&lang=en)
* Delete: [DeleteDiskSecurityConfigurations](https://www.tencentcloud.com/search/?wd=DeleteDiskSecurityConfigurations&type=document&lang=en)

## Import

CBS disk security configurations can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_cbs_disk_security_configuration.example default
```

