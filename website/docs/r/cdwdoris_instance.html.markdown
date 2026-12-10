---
subcategory: "CdwDoris"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cdwdoris_instance"
sidebar_current: "docs-tencentcloud-resource-cdwdoris_instance"
description: |-
  Provides a resource to create a CDWDoris instance
---

# tencentcloud_cdwdoris_instance

Provides a resource to create a CDWDoris instance

~> **NOTE:** Modifying `fe_spec` and `be_spec` (scale out, scale in and `spec_name` change) is only supported for instances with `is_ssc = false`.
~> **NOTE:** `ha_flag`, `ha_type` and `fe_spec.count` are coupled and must be consistent, otherwise the cloud API rejects the request with an invalid parameter error.

| `ha_flag` | `ha_type` | Meaning | `fe_spec.count` |
| --------- | --------- | ------- | --------------- |
| `false`   | `0`       | Non-high availability, only one FE is deployed | must be `1` |
| `true`    | `1`       | Read high availability | `>= 3` and odd |
| `true`    | `2`       | Read and write high availability | `>= 5` and odd |

- `ha_flag` tells whether high availability is enabled: use `false` together with `ha_type = 0`, and `true` together with `ha_type = 1` or `2`.
- `ha_type` decides how many FEs have to be deployed, while `fe_spec.count` is the FE count of the instance, so it must satisfy the requirement of the `ha_type` in use.
- `ha_flag` is immutable after creation. `ha_type` has no dedicated update API, it is only sent on creation and along with FE scale out/in.
- When `fe_spec.count` is changed later (scale out/in), the resulting FE count must still satisfy the `ha_type` in use and stay odd for `ha_type = 1`/`2`.

## Example Usage

### Create a POSTPAID instance(SSC)

```hcl
# availability zone
variable "availability_zone" {
  default = "ap-guangzhou-6"
}

# create vpc
resource "tencentcloud_vpc" "vpc" {
  name       = "vpc"
  cidr_block = "172.16.0.0/16"
}

# create subnet
resource "tencentcloud_subnet" "subnet" {
  availability_zone = var.availability_zone
  name              = "subnet"
  vpc_id            = tencentcloud_vpc.vpc.id
  cidr_block        = "172.16.0.0/24"
  is_multicast      = false
}

# create security group
resource "tencentcloud_security_group" "example" {
  name        = "tf-example"
  description = "security group desc."

  tags = {
    "createBy" = "Terraform"
  }
}

# create POSTPAID instance
resource "tencentcloud_cdwdoris_instance" "example" {
  zone                  = var.availability_zone
  user_vpc_id           = tencentcloud_vpc.vpc.id
  user_subnet_id        = tencentcloud_subnet.subnet.id
  product_version       = "3.1"
  instance_name         = "tf-example"
  doris_user_pwd        = "Password@2026"
  ha_flag               = false
  ha_type               = 0
  case_sensitive        = 0
  enable_multi_zones    = false
  is_ssc                = true
  workload_group_status = "close"

  security_group_ids = [
    tencentcloud_security_group.example.id
  ]

  charge_properties {
    charge_type = "POSTPAID_BY_HOUR"
  }

  fe_spec {
    spec_name = "S_8_32_H"
    count     = 5
    disk_size = 200
  }

  be_spec {
    spec_name = "S_8_32_H"
    count     = 3
    disk_size = 400
  }

  tags {
    tag_key   = "createBy"
    tag_value = "Terraform"
  }
}
```

### Create a PREPAID instance(Without SSC)

```hcl
# availability zone
variable "availability_zone" {
  default = "ap-guangzhou-6"
}

# create vpc
resource "tencentcloud_vpc" "vpc" {
  name       = "vpc"
  cidr_block = "172.16.0.0/16"
}

# create subnet
resource "tencentcloud_subnet" "subnet" {
  availability_zone = var.availability_zone
  name              = "subnet"
  vpc_id            = tencentcloud_vpc.vpc.id
  cidr_block        = "172.16.0.0/24"
  is_multicast      = false
}

# create security group
resource "tencentcloud_security_group" "example" {
  name        = "tf-example"
  description = "security group desc."

  tags = {
    "createBy" = "Terraform"
  }
}

# create PREPAID instance
resource "tencentcloud_cdwdoris_instance" "example" {
  zone                  = var.availability_zone
  user_vpc_id           = tencentcloud_vpc.vpc.id
  user_subnet_id        = tencentcloud_subnet.subnet.id
  product_version       = "2.1"
  instance_name         = "tf-example"
  doris_user_pwd        = "Password@2026"
  ha_flag               = false
  ha_type               = 0
  case_sensitive        = 0
  enable_multi_zones    = false
  is_ssc                = false
  workload_group_status = "close"

  security_group_ids = [
    tencentcloud_security_group.example.id
  ]

  charge_properties {
    charge_type = "PREPAID"
    time_span   = 1
    time_unit   = "m"
  }

  fe_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  be_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  tags {
    tag_key   = "createBy"
    tag_value = "Terraform"
  }
}
```

## Argument Reference

The following arguments are supported:

* `be_spec` - (Required, List) BE specifications. Note: `spec_name` and `count` are mutable after creation. Changing `spec_name` calls `ScaleUpInstance` (product docs 102606) to modify the node specification; when `count` increases, `ScaleOutInstance` (product docs 102607) is called with `InstanceId`, `Type=BE`, `NodeCount` and `HaType`; when `count` decreases, `ReduceInstance` (product docs 109429) is called for scale-in. The `del_hosts` field is only valid on scale-in: if `del_hosts` is set, the specified node IPs are removed directly; otherwise `DescribeInstanceNodes` (product docs 102616) is called to fetch node IPs and the nodes exceeding the new `count` are removed.
* `charge_properties` - (Required, List) Payment type.
* `doris_user_pwd` - (Required, String) Database password.
* `fe_spec` - (Required, List) FE specifications. Note: `spec_name` and `count` are mutable after creation. Changing `spec_name` calls `ScaleUpInstance` (product docs 102606) to modify the node specification; when `count` increases, `ScaleOutInstance` (product docs 102607) is called with `InstanceId`, `Type=FE`, `NodeCount` and `HaType`; when `count` decreases, `ReduceInstance` (product docs 109429) is called for scale-in. The `del_hosts` field is only valid on scale-in: if `del_hosts` is set, the specified node IPs are removed directly; otherwise `DescribeInstanceNodes` (product docs 102616) is called to fetch node IPs and the nodes exceeding the new `count` are removed.
* `ha_flag` - (Required, Bool) Whether it is highly available.
* `instance_name` - (Required, String) Instance name.
* `product_version` - (Required, String) Product version number.
* `user_subnet_id` - (Required, String) User subnet ID.
* `user_vpc_id` - (Required, String) User VPCID.
* `workload_group_status` - (Required, String) Whether to enable resource group. `open` - enable, `close` - disable.
* `zone` - (Required, String) Availability zone.
* `case_sensitive` - (Optional, Int) Whether the table name is case sensitive, 0 refers to sensitive, 1 refers to insensitive, compared in lowercase; 2 refers to insensitive, and the table name is changed to lowercase for storage.
* `disk_encrypt` - (Optional, Int, ForceNew) Disk encryption. Immutable after creation. `0` - disable, `1` - enable. Default is `0`.
* `eip` - (Optional, String) Elastic network interface address. Note: This field may return null, indicating that no valid values can be obtained.
* `enable_multi_zones` - (Optional, Bool) Whether to enable multi-availability zone.
* `ha_type` - (Optional, Int) High availability type: 0 indicates non-high availability (only one FE, FeSpec.CreateInstanceSpec.Count=1), 1 indicates read high availability (at least 3 FEs must be deployed, FeSpec.CreateInstanceSpec.Count>=3, and it must be an odd number), 2 indicates read and write high availability (at least 5 FEs must be deployed, FeSpec.CreateInstanceSpec.Count>=5, and it must be an odd number).
* `is_ssc` - (Optional, Bool, ForceNew) Whether it is storage-compute separation. Default is false.
* `security_group_ids` - (Optional, List: [`String`]) Security Group Id list.
* `tags` - (Optional, List) Tag list.
* `user_multi_zone_infos` - (Optional, List) After the Multi-AZ is enabled, all user's Availability Zones and Subnets information are shown.

The `be_spec` object supports the following:

* `count` - (Required, Int) Quantities. Mutable after creation: increase triggers `ScaleOutInstance`, decrease triggers `ReduceInstance` scale-in.
* `disk_size` - (Required, Int) Cloud disk size.
* `spec_name` - (Required, String) Specification name. Mutable after creation, modified by `ScaleUpInstance` (product docs 102606).
* `del_hosts` - (Optional, List) Node IP list to delete on scale-in, only valid when `count` decreases. If set, the specified nodes are removed directly by `ReduceInstance`; if not set, `DescribeInstanceNodes` is called to fetch node IPs and the nodes exceeding the new `count` are removed. Note: This field may return null, indicating that no valid values can be obtained.

The `charge_properties` object supports the following:

* `charge_type` - (Optional, String) Billing type: `PREPAID` for prepayment, and `POSTPAID_BY_HOUR` for postpayment. Note: This field may return null, indicating that no valid values can be obtained.
* `renew_flag` - (Optional, Int) Whether to automatically renew. 1 means automatic renewal is enabled. Note: This field may return null, indicating that no valid values can be obtained.
* `time_span` - (Optional, Int) Billing duration Note: This field may return null, indicating that no valid values can be obtained.
* `time_unit` - (Optional, String) Billing time unit, and `m` means month, etc. Note: This field may return null, indicating that no valid values can be obtained.

The `fe_spec` object supports the following:

* `count` - (Required, Int) Quantities. Mutable after creation: increase triggers `ScaleOutInstance`, decrease triggers `ReduceInstance` scale-in.
* `disk_size` - (Required, Int) Cloud disk size.
* `spec_name` - (Required, String) Specification name. Mutable after creation, modified by `ScaleUpInstance` (product docs 102606).
* `del_hosts` - (Optional, List) Node IP list to delete on scale-in, only valid when `count` decreases. If set, the specified nodes are removed directly by `ReduceInstance`; if not set, `DescribeInstanceNodes` is called to fetch node IPs and the nodes exceeding the new `count` are removed. Note: This field may return null, indicating that no valid values can be obtained.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

The `user_multi_zone_infos` object supports the following:

* `subnet_id` - (Optional, String) Subnet ID Note: This field may return null, indicating that no valid values can be obtained.
* `subnet_ip_num` - (Optional, Int) The number of available IP addresses in the current subnet Note: This field may return null, indicating that no valid values can be obtained.
* `zone` - (Optional, String) Availability zone Note: This field may return null, indicating that no valid values can be obtained.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to `30m`) Used when creating the resource.
* `update` - (Defaults to `30m`) Used when updating the resource.
* `delete` - (Defaults to `30m`) Used when deleting the resource.
## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateInstanceNew](https://www.tencentcloud.com/search/?wd=CreateInstanceNew&type=document&lang=en)
  - [DescribeInstanceState](https://www.tencentcloud.com/search/?wd=DescribeInstanceState&type=document&lang=en)
  - [ModifySecurityGroups](https://www.tencentcloud.com/search/?wd=ModifySecurityGroups&type=document&lang=en)
  - [ModifyWorkloadGroupStatus](https://www.tencentcloud.com/search/?wd=ModifyWorkloadGroupStatus&type=document&lang=en)
* Read:
  - [DescribeInstance](https://www.tencentcloud.com/search/?wd=DescribeInstance&type=document&lang=en)
  - [DescribeWorkloadGroup](https://www.tencentcloud.com/search/?wd=DescribeWorkloadGroup&type=document&lang=en)
* Update:
  - [DescribeInstanceNodes](https://www.tencentcloud.com/search/?wd=DescribeInstanceNodes&type=document&lang=en)
  - [DescribeInstanceState](https://www.tencentcloud.com/search/?wd=DescribeInstanceState&type=document&lang=en)
  - [ModifyInstance](https://www.tencentcloud.com/search/?wd=ModifyInstance&type=document&lang=en)
  - [ModifySecurityGroups](https://www.tencentcloud.com/search/?wd=ModifySecurityGroups&type=document&lang=en)
  - [ModifyWorkloadGroupStatus](https://www.tencentcloud.com/search/?wd=ModifyWorkloadGroupStatus&type=document&lang=en)
  - [ReduceInstance](https://www.tencentcloud.com/search/?wd=ReduceInstance&type=document&lang=en)
  - [ScaleOutInstance](https://www.tencentcloud.com/search/?wd=ScaleOutInstance&type=document&lang=en)
  - [ScaleUpInstance](https://www.tencentcloud.com/search/?wd=ScaleUpInstance&type=document&lang=en)
* Delete:
  - [DescribeInstanceState](https://www.tencentcloud.com/search/?wd=DescribeInstanceState&type=document&lang=en)
  - [DescribeInstances](https://www.tencentcloud.com/search/?wd=DescribeInstances&type=document&lang=en)
  - [DestroyInstance](https://www.tencentcloud.com/search/?wd=DestroyInstance&type=document&lang=en)

