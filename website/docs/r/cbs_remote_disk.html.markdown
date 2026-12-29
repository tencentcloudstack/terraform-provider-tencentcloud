---
subcategory: "Cloud Block Storage(CBS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cbs_remote_disk"
sidebar_current: "docs-tencentcloud-resource-cbs_remote_disk"
description: |-
  Provides a resource to manage a single CBS remote disk.
---

# tencentcloud_cbs_remote_disk

Provides a resource to manage a single CBS remote disk.

## Example Usage

### Create Post-Paid CBS Remote Disk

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

### Create Pre-Paid CBS Remote Disk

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

## Argument Reference

The following arguments are supported:

* `disk_charge_type` - (Required, String) Billing type of the remote disk. Valid values: `PREPAID`: prepaid, i.e. monthly or yearly subscription; `POSTPAID_BY_HOUR`: pay-as-you-go by hour.
* `disk_size` - (Required, Int) Size of the remote disk in GiB. Value range: [2000, 7000].
* `instance_id` - (Required, String) ID of the CVM instance to which the remote disk is to be attached.
* `placement` - (Required, Object) Location of the instance. This parameter can be used to specify the availability zone and project that the instance belongs to. If the project is not specified, the disk is created under the default project.
* `disk_charge_prepaid` - (Optional, Object) Prepaid mode, i.e. parameter settings for monthly or yearly subscription. This parameter specifies the purchase duration, whether to enable auto-renewal and other attributes of the remote disk. This parameter is required when creating a prepaid remote disk, and not required when creating a pay-as-you-go remote disk.
* `disk_name` - (Optional, String) Display name of the remote disk.

The `disk_charge_prepaid` object supports the following:

* `period` - (Required, Int) Purchase duration of the remote disk, in months by default. Value range: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36.
* `cur_instance_deadline` - (Optional, String) Specifies this parameter when the expiration time of the remote disk needs to be aligned with the attached instance. This parameter indicates the current expiration time of the instance. In this case, if Period is passed in, it indicates the renewal duration of the instance, and the remote disk is automatically renewed according to the expiration time aligned with the instance after renewal.
* `renew_flag` - (Optional, String) Auto-renewal flag. Valid values: `NOTIFY_AND_AUTO_RENEW`: notify on expiration and renew automatically; `NOTIFY_AND_MANUAL_RENEW`: notify on expiration without automatic renewal; `DISABLE_NOTIFY_AND_MANUAL_RENEW`: no notification and no automatic renewal. Default value: `NOTIFY_AND_MANUAL_RENEW`.

The `placement` object supports the following:

* `zone` - (Required, String) The ID of the Availability Zone to which the cloud disk belongs. This parameter can be obtained from the Zone field in the returned values of DescribeZones.
* `cage_id` - (Optional, String) CageId, which can be obtained via DescribeDiskStoragePool. as an input parameter, it operates on resources of the specified cage Id and can be empty. as an output parameter, it indicates the cage Id to which the resource belongs and can be empty. Note: This field may return null, indicating that no valid values can be obtained.
* `cdc_id` - (Optional, String) The exclusive cluster ID of the instance. can be obtained via DescribeDiskStoragePool. as an input parameter, it indicates operations on resources belonging to the designated CdcId exclusive cluster and can be empty. as an output parameter, it indicates the exclusive cluster ID of the resource and can be empty. Note: This field may return null, indicating that no valid values can be obtained.
* `dedicated_cluster_id` - (Optional, String) Dedicated cluster ID.
* `project_id` - (Optional, Int) Instance'S project ID, which can be obtained by DescribeProject. by default if left blank, it is 0, indicating the default project.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateRemoteDisks](https://www.tencentcloud.com/search/?wd=CreateRemoteDisks&type=document&lang=en)
  - [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
* Read: [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
* Update:
  - [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
  - [ModifyRemoteDiskAttributes](https://www.tencentcloud.com/search/?wd=ModifyRemoteDiskAttributes&type=document&lang=en)
  - [RenewRemoteDisk](https://www.tencentcloud.com/search/?wd=RenewRemoteDisk&type=document&lang=en)
* Delete:
  - [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
  - [DetachRemoteDisks](https://www.tencentcloud.com/search/?wd=DetachRemoteDisks&type=document&lang=en)
  - [TerminateRemoteDisks](https://www.tencentcloud.com/search/?wd=TerminateRemoteDisks&type=document&lang=en)

## Import

CBS remote disk can be imported using the id, e.g.

```
terraform import tencentcloud_cbs_remote_disk.example rdisk-lub8gnzf
```

