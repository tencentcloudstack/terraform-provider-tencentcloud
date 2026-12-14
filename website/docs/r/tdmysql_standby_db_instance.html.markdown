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
  primary_instance_id     = "tdsql3-j3ojkgbh82"
  primary_instance_region = "ap-guangzhou"
  zone                    = "ap-guangzhou-7"
  vpc_id                  = "vpc-i5yyodl9"
  subnet_id               = "subnet-hhi88a58"
  disk                    = 200
  spec_code               = "4c8g"
  storage_node_num        = 2
  storage_node_cpu        = 4
  storage_node_mem        = 8
  full_replications       = 2
  vport                   = 3306
  instance_name           = "tf-example"
  instance_type           = "hybrid"
  storage_type            = "CLOUD_HSSD"
  instance_mode           = "enhanced"
  security_group_ids      = ["sg-8gbd3tj9", "sg-2g6p85pr"]
  pay_mode                = "0"
  replications            = "3"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `disk` - (Required, Int) Disk capacity of storage nodes, in GB. Updated in place through the ModifyDBInstance API.
* `primary_instance_id` - (Required, String) Primary instance id.
* `replications` - (Required, Int) Number of storage node replicas, up to 5, must be an odd number.
* `spec_code` - (Required, String) Purchase spec code. Updated in place through the ModifyDBInstance API.
* `storage_node_num` - (Required, Int) Number of storage nodes. Updated in place through the ExpandInstance API.
* `subnet_id` - (Required, String) Subnet id of the instance.
* `vpc_id` - (Required, String) VPC id of the instance.
* `zone` - (Required, String) Zone where the standby instance is created.
* `auto_voucher` - (Optional, Bool) Whether to use vouchers automatically.
* `az_mode` - (Optional, Int) Availability zone mode, 1: single availability zone, 3: multi availability zone primary AZ mode. Updated in place through the ExpandInstance API.
* `full_replications` - (Optional, Int) Number of full-featured replicas. Updated in place through the ExpandInstance API.
* `instance_mode` - (Optional, String) Instance mode: normal (standard) or enhanced.
* `instance_name` - (Optional, String) Instance name, 1-60 characters, Chinese/English letters, digits, - and _ allowed. Updated in place through the ModifyInstanceName API.
* `instance_type` - (Optional, String) Instance architecture type, supported since 19.0.0, e.g. `hybrid`.
* `password` - (Optional, String) Password of the dbaadmin account.
* `pay_mode` - (Optional, String) Payment mode: 0 for post-paid, 1 for pre-paid.
* `primary_instance_region` - (Optional, String) Region of the primary instance.
* `resource_tags` - (Optional, List) List of tag key-value pairs.
* `security_group_ids` - (Optional, Set) List of security group ids to bind. Updated in place through the ModifyDBInstanceSecurityGroups API.
* `storage_node_cpu` - (Optional, Int) CPU cores of storage nodes. Updated in place through the ModifyDBInstance API.
* `storage_node_mem` - (Optional, Int) Memory size of storage nodes. Updated in place through the ModifyDBInstance API.
* `storage_type` - (Optional, String) Disk type: CLOUD_HSSD (enhanced SSD), CLOUD_TCS (local SSD). Updated in place through the ModifyDBInstance API.
* `time_span` - (Optional, Int) Size of the purchase period.
* `time_unit` - (Optional, String) Time unit of the purchase period: y (year), m (month), d (day).
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.
* `vip_release_delay` - (Optional, Int) VIP retention duration in hours, ranging from 0 to 168; 0 means immediate release with a one-minute release delay. If this parameter is not passed, the VIP is released by default after 24 hours.
* `vip` - (Optional, String) Specify the vip to change; if left empty, a random vip is used.
* `voucher_ids` - (Optional, List) List of voucher ids.
* `vport` - (Optional, Int) Custom port. Updated in place through the ModifyDBInstanceVPort API.
* `zones` - (Optional, List) List of availability zones for multi-AZ deployment, Zones[0] is the primary availability zone. Updated in place through the ExpandInstance API.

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
terraform import tencentcloud_tdmysql_standby_db_instance.example tdsql3-41t5c2rvee
```

