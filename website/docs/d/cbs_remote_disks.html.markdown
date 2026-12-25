---
subcategory: "Cloud Block Storage(CBS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cbs_remote_disks"
sidebar_current: "docs-tencentcloud-data_source-cbs_remote_disks"
description: |-
  Use this data source to query the list of CBS remote disks (single-replica SSD disks).
---

# tencentcloud_cbs_remote_disks

Use this data source to query the list of CBS remote disks (single-replica SSD disks).

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filter conditions. This parameter cannot be specified together with RemoteDiskIds.

The `filters` object supports the following:

* `name` - (Required, String) Name of filter key.
* `values` - (Required, List) One or more filter values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `cage_id` - CageId, which can be obtained via DescribeDiskStoragePool. as an input parameter, it operates on resources of the specified cage Id and can be empty. as an output parameter, it indicates the cage Id to which the resource belongs and can be empty. Note: This field may return null, indicating that no valid values can be obtained.
    * `cdc_id` - The exclusive cluster ID of the instance. can be obtained via DescribeDiskStoragePool. as an input parameter, it indicates operations on resources belonging to the designated CdcId exclusive cluster and can be empty. as an output parameter, it indicates the exclusive cluster ID of the resource and can be empty. Note: This field may return null, indicating that no valid values can be obtained.
    * `cdc_name` - Dedicated cluster name. When it is an input parameter, it is ignored. When it is an output parameter, it is the name of the dedicated cluster the cloud disk belongs to, and it can be left blank. Note: This field may return null, indicating that no valid value was found.
    * `dedicated_cluster_id` - Dedicated cluster ID.
    * `project_id` - Instance'S project ID, which can be obtained by DescribeProject. by default if left blank, it is 0, indicating the default project.
    * `project_name` - Project to which instance belongs. search via DescribeProject. Note: This field may return null, indicating that no valid values can be obtained.
    * `zone` - The ID of the Availability Zone to which the cloud disk belongs. This parameter can be obtained from the Zone field in the returned values of DescribeZones.
  * `create_time` - Creation time of the single-replica SSD disk.
  * `deadline_time` - Expiration time of the single-replica SSD disk. This field may be empty for pay-as-you-go single-replica SSD disks billed by the hour. Note: This field may return null, indicating that no valid values can be obtained.
  * `disk_charge_type` - Billing type of the single-replica SSD disk. Valid values: PREPAID (prepaid), POSTPAID_BY_HOUR (pay-as-you-go by hour).
  * `disk_size` - Size of the single-replica SSD disk, in GiB.
  * `instance_id` - ID of the CVM instance to which the single-replica SSD disk is attached. It is an empty string when unattached. Note: This field may return null, indicating that no valid values can be obtained.
  * `placement` - Location of the single-replica SSD disk.
  * `remote_disk_id` - ID of the single-replica SSD disk.
  * `remote_disk_name` - Name of the single-replica SSD disk.
  * `remote_disk_state` - Status of the single-replica SSD disk. Valid values: UNATTACHED (unattached), ATTACHED (attached), TORECYCLE (pending recycle).
  * `remote_disk_type` - Type of the single-replica SSD disk. Valid values: REMOTE_SSD (single-replica SSD disk), ELASTIC_REMOTE_SSD (elastic single-replica SSD disk).
  * `renew_flag` - Auto-renewal flag. Valid values: NOTIFY_AND_AUTO_RENEW (notify before expiration and renew automatically), NOTIFY_AND_MANUAL_RENEW (notify before expiration and renew manually), DISABLE_NOTIFY_AND_MANUAL_RENEW (do not notify before expiration and renew manually). Note: This field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.
* `remote_disk_set` - List of detailed information about single-replica SSD disks.


