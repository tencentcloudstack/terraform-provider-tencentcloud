---
subcategory: "TDSQL Boundless(tdmysql)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tdmysql_standby_db_instance"
sidebar_current: "docs-tencentcloud-resource-tdmysql_standby_db_instance"
description: |-
  Provides a resource to manage a TDSQL Boundless standby database instance.
---

# tencentcloud_tdmysql_standby_db_instance

Provides a resource to manage a TDSQL Boundless standby database instance.

## Example Usage

```hcl
resource "tencentcloud_tdmysql_standby_db_instance" "example" {
  primary_instance_id = "tdsql3-5baee8df"
  zone                = "ap-guangzhou"
  vpc_id              = "vpc-4kg8fgis"
  subnet_id           = "subnet-4kguxfmi"
  spec_code           = "4c8g"
  disk                = 200
  storage_node_num    = 2
  replications        = 2
  instance_name       = "tf-example-standby-instance"
  pay_mode            = "0"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `disk` - (Required, Int) Disk capacity of storage nodes, in GB.
* `primary_instance_id` - (Required, String) Primary instance id.
* `replications` - (Required, Int) Number of storage node replicas, up to 5, must be an odd number.
* `spec_code` - (Required, String) Purchase spec code.
* `storage_node_num` - (Required, Int) Number of storage nodes.
* `subnet_id` - (Required, String) Subnet id of the instance.
* `vpc_id` - (Required, String) VPC id of the instance.
* `zone` - (Required, String) Zone where the standby instance is created.
* `auto_voucher` - (Optional, Bool) Whether to use vouchers automatically.
* `full_replications` - (Optional, Int) Number of full-featured replicas.
* `instance_mode` - (Optional, String) Instance mode: normal (standard) or enhanced.
* `instance_name` - (Optional, String) Instance name, 1-60 characters, Chinese/English letters, digits, - and _ allowed.
* `instance_type` - (Optional, String) Instance architecture type, supported since 19.0.0, e.g. `hybrid`.
* `password` - (Optional, String) Password of the dbaadmin account.
* `pay_mode` - (Optional, String) Payment mode: 0 for post-paid, 1 for pre-paid.
* `primary_instance_region` - (Optional, String) Region of the primary instance.
* `resource_tags` - (Optional, List) List of tag key-value pairs.
* `security_group_ids` - (Optional, Set) List of security group ids to bind.
* `storage_node_cpu` - (Optional, Int) CPU cores of storage nodes.
* `storage_node_mem` - (Optional, Int) Memory size of storage nodes.
* `storage_type` - (Optional, String) Disk type: CLOUD_HSSD (enhanced SSD), CLOUD_TCS (local SSD).
* `time_span` - (Optional, Int) Size of the purchase period.
* `time_unit` - (Optional, String) Time unit of the purchase period: y (year), m (month), d (day).
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.
* `voucher_ids` - (Optional, List) List of voucher ids.
* `vport` - (Optional, Int) Custom port.
* `zones` - (Optional, List) List of availability zones for multi-AZ deployment, Zones[0] is the primary availability zone.

The `resource_tags` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_value` - (Optional, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateStandbyDBInstance](https://www.tencentcloud.com/document/api/1292/83611)
  - [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
  - [DescribeFlow](https://www.tencentcloud.com/document/api/1292/78260)
* Read:
  - [DescribeDBInstanceDetail](https://www.tencentcloud.com/document/api/1292/80111)
  - [DescribeDBSecurityGroups](https://www.tencentcloud.com/document/api/1292/78263)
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

Tdmysql standby DB instance can be imported using the id, e.g.

```
terraform import tencentcloud_tdmysql_standby_db_instance.example tdsql3-4ac6dz6r
```

