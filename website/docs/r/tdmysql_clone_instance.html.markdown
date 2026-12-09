---
subcategory: "TDSQL Boundless(tdmysql)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tdmysql_clone_instance"
sidebar_current: "docs-tencentcloud-resource-tdmysql_clone_instance"
description: |-
  Provides a resource to manage a TDSQL-C for MySQL clone instance.
---

# tencentcloud_tdmysql_clone_instance

Provides a resource to manage a TDSQL-C for MySQL clone instance.

## Example Usage

```hcl
resource "tencentcloud_tdmysql_clone_instance" "example" {
  zone               = "ap-guangzhou"
  vpc_id             = "vpc-12345678"
  subnet_id          = "subnet-12345678"
  spec_code          = "4c8g"
  disk               = 200
  storage_node_num   = 2
  source_instance_id = "tdsql3-5baee8df"

  timeouts {
    create = "60m"
    update = "60m"
    delete = "60m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `disk` - (Required, Int) Storage node disk capacity in GB.
* `source_instance_id` - (Required, String) Source instance id. Maps to the CreateCloneInstance request field `InstanceId`.
* `spec_code` - (Required, String) The purchase specification.
* `storage_node_num` - (Required, Int) The number of storage nodes.
* `subnet_id` - (Required, String) The subnet id of the string type.
* `vpc_id` - (Required, String) The vpc id of the string type.
* `zone` - (Required, String) The zone where the instance is created.
* `az_mode` - (Optional, Int) Availability zone mode, 1: single availability zone, 3: multi availability zone primary AZ mode. Updated in place through the ModifyDBInstance API.
* `backup_name` - (Optional, String) Backup rollback name.
* `create_version` - (Optional, String) Creation version.
* `full_replications` - (Optional, Int) Number of all-capability replicas, range 1-3. Updated in place through the ModifyDBInstance API.
* `hybrid_node_cpu` - (Optional, Int) Number of peer node CPU cores; if not passed, the current value is kept. Updated in place through the ModifyDBInstance API.
* `hybrid_node_mem` - (Optional, Int) Peer node memory size in GB; if not passed, the current value is kept. Updated in place through the ModifyDBInstance API.
* `hybrid_node_num` - (Optional, Int) Number of peer nodes; if not passed, the current value is kept. Updated in place through the ModifyDBInstance API.
* `instance_mode` - (Optional, String) Instance mode, normal: standard; enhanced: enhanced.
* `instance_name` - (Optional, String) Instance name, 1-60 characters, which can contain Chinese and English letters, digits, - and _. Updated in place through the ModifyInstanceName API.
* `instance_type` - (Optional, String) Instance architecture type, separate: separated architecture; hybrid: peer architecture.
* `primary_az` - (Optional, String) Primary availability zone, effective when AZMode is 3. Updated in place through the ModifyDBInstance API.
* `recover_time` - (Optional, String) Recovery time point.
* `resource_tags` - (Optional, List) Array of tag key-value pairs. No update API covers this attribute, so a change forces replacement.
* `security_group_ids` - (Optional, Set) List of security group ids. Updated in place through the ModifyDBInstanceSecurityGroups API.
* `storage_node_cpu` - (Optional, Int) Number of storage node CPU cores.
* `storage_node_mem` - (Optional, Int) Storage node memory size.
* `storage_type` - (Optional, String) Disk type, CLOUD_HSSD enhanced SSD, CLOUD_TCS local SSD disk. Updated in place through the ModifyDBInstance API.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.
* `vip_release_delay` - (Optional, Int) VIP retention duration in hours, ranging from 0 to 168; 0 means immediate release with a one-minute release delay. If this parameter is not passed, the VIP is released by default after 24 hours.
* `vip` - (Optional, String) Specify the vip to change; if left empty, a random vip is used.
* `vport` - (Optional, Int) Creation port number. Updated in place through the ModifyDBInstanceVPort API.
* `wait_switch` - (Optional, Int) Switch time: 0 execute immediately (default); 1 execute the flash cut action within the maintenance window.
* `zones` - (Optional, List) Multi availability zone list, Zones[0] is the primary availability zone.

The `resource_tags` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_value` - (Optional, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloneInstance](https://www.tencentcloud.com/document/api/1292/80105)
  - [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
  - [DescribeFlow](https://www.tencentcloud.com/document/api/1292/78260)
* Read: [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
* Update:
  - [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
  - [DescribeFlow](https://www.tencentcloud.com/document/api/1292/78260)
  - [ExpandInstance](https://www.tencentcloud.com/document/api/1292/80109)
  - [ModifyDBInstance](https://www.tencentcloud.com/document/api/1292/85845)
  - [ModifyDBInstanceSecurityGroups](https://www.tencentcloud.com/document/api/1292/78262)
  - [ModifyDBInstanceVPort](https://www.tencentcloud.com/document/api/1292/80894)
  - [ModifyInstanceName](https://www.tencentcloud.com/document/api/1292/78270)
  - [ModifyInstanceNetwork](https://www.tencentcloud.com/document/api/1292/80893)
* Delete:
  - [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
  - [DestroyInstances](https://www.tencentcloud.com/document/api/1292/78272)
  - [IsolateDBInstance](https://www.tencentcloud.com/document/api/1292/78271)

## Import

Tdsql clone instance can be imported using the id, e.g.

```
terraform import tencentcloud_tdmysql_clone_instance.example tdsql3-5baee8df
```

