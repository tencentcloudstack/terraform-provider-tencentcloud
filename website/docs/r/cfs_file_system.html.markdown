---
subcategory: "Cloud File Storage(CFS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cfs_file_system"
sidebar_current: "docs-tencentcloud-resource-cfs_file_system"
description: |-
  Provides a resource to create a cloud file system(CFS).
---

# tencentcloud_cfs_file_system

Provides a resource to create a cloud file system(CFS).

## Example Usage

### Standard Nfs CFS

```hcl
resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  availability_zone = "ap-guangzhou-3"
  access_group_id   = "pgroup-7nx89k7l"
  protocol          = "NFS"
  vpc_id            = "vpc-ah9fbkap"
  subnet_id         = "subnet-9mu2t9iw"
}
```

### Encrypted Nfs CFS

```hcl
resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  availability_zone = "ap-guangzhou-3"
  access_group_id   = "pgroup-7nx89k7l"
  protocol          = "NFS"
  vpc_id            = "vpc-ah9fbkap"
  subnet_id         = "subnet-9mu2t9iw"
  encrypted         = true
}
```

### Encrypted Nfs CFS with KMS Key

```hcl
resource "tencentcloud_kms_key" "example" {
  alias       = "test-cfs-kms-key"
  description = "key for cfs encryption"
}

resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  availability_zone = "ap-guangzhou-3"
  access_group_id   = "pgroup-7nx89k7l"
  protocol          = "NFS"
  vpc_id            = "vpc-ah9fbkap"
  subnet_id         = "subnet-9mu2t9iw"
  encrypted         = true
  kms_key_id        = tencentcloud_kms_key.example.id
}
```

### High-Performance Nfs CFS

```hcl
resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  availability_zone = "ap-guangzhou-6"
  access_group_id   = "pgroup-drwt29od"
  protocol          = "NFS"
  storage_type      = "HP"
  vpc_id            = "vpc-86v957zb"
  subnet_id         = "subnet-enm92y0m"
}
```

### Standard Turbo CFS

```hcl
resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  net_interface     = "CCN"
  availability_zone = "ap-guangzhou-6"
  access_group_id   = "pgroup-drwt29od"
  protocol          = "TURBO"
  storage_type      = "TB"
  capacity          = 20480
  ccn_id            = "ccn-39lqkygf"
  cidr_block        = "11.0.0.0/24"

  timeouts {
    create = "30m"
    update = "30m"
  }
}
```

### High-Performance Turbo CFS

```hcl
resource "tencentcloud_cfs_file_system" "example" {
  name              = "test_file_system"
  net_interface     = "CCN"
  availability_zone = "ap-guangzhou-6"
  access_group_id   = "pgroup-drwt29od"
  protocol          = "TURBO"
  storage_type      = "TP"
  capacity          = 10240
  ccn_id            = "ccn-39lqkygf"
  cidr_block        = "11.0.0.0/24"

  timeouts {
    create = "30m"
    update = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `access_group_id` - (Required, String) ID of a access group.
* `availability_zone` - (Required, String, ForceNew) The available zone that the file system locates at.
* `auto_snapshot_policy_id` - (Optional, String, ForceNew) Scheduled snapshot policy ID For valid values, see DescribeAutoSnapshotPolicies.
* `capacity` - (Optional, Int) File system capacity, in GiB (required for the Turbo series). For Standard Turbo, the minimum purchase required is 40,960 GiB (40 TiB) and the expansion increment is 20,480 GiB (20 TiB). For High-Performance Turbo, the minimum purchase required is 20,480 GiB (20 TiB) and the expansion increment is 10,240 GiB (10 TiB).
* `ccn_id` - (Optional, String) CCN instance ID (required if the network type is CCN).
* `cfs_version` - (Optional, String, ForceNew) File system version. Valid values: v1.5: Creates a General Purpose Standard or General Purpose Performance file system.; v3.1: Creates a General Purpose Standard (Enhanced) or General Purpose Performance (Enhanced) file system. This parameter is required if you want to create an enhanced file system.; v4.0: Creates a Turbo Standard, Turbo Performance, or Throughput file system. This parameter is optional. To create a General Purpose Standard (Enhanced) or General Purpose Performance (Enhanced) file system, the root account must be added to the allowlist. Contact us if needed.
* `cidr_block` - (Optional, String) CCN IP range used by the CFS (required if the network type is CCN), which cannot conflict with other IP ranges bound in CCN.
* `enable_auto_scale_up` - (Optional, Bool, ForceNew) Indicates whether to enable the automatic scale-out policy. Only turbo file storage supports this feature.
* `encrypted` - (Optional, Bool, ForceNew) Indicates whether the cfs_file_system is encrypted. true means encrypted, false means not encrypted. Modifying this parameter will trigger a rebuild.
* `kms_key_id` - (Optional, String, ForceNew) ID of the KMS key used for encryption. Required only when a general-purpose file system is encrypted. The general-purpose file system encryption is a whitelist feature and is not supported in all regions. To use it, please submit a ticket for application.
* `meta_type` - (Optional, String, ForceNew) Metadata type of the Turbo file system. Valid values: basic: Creates standard metadata.; enhanced: Creates enhanced metadata. For details, see Turbo File System Metadata Types.
* `mount_ip` - (Optional, String, ForceNew) IP of mount point.
* `name` - (Optional, String) Name of a file system.
* `net_interface` - (Optional, String) Network type, Default `VPC`. Valid values: `VPC` and `CCN`. Select `VPC` for a Standard or High-Performance file system, and `CCN` for a Standard Turbo or High-Performance Turbo one.
* `protocol` - (Optional, String, ForceNew) File system protocol. Valid values: `NFS`, `CIFS`, `TURBO`. If this parameter is left empty, `NFS` is used by default. For the Turbo series, you must set this parameter to `TURBO`.
* `scenario` - (Optional, String, ForceNew) Business scenario. Valid values: AgentSandbox: Required when creating AgentCFS.
* `snapshot_id` - (Optional, String, ForceNew) File system snapshot ID For valid values, see DescribeCfsSnapshots.
* `storage_type` - (Optional, String, ForceNew) Storage type of the file system. Valid values: `SD` (Standard), `HP` (High-Performance), `TB` (Standard Turbo), and `TP` (High-Performance Turbo). Default value: `SD`.
* `subnet_id` - (Optional, String, ForceNew) ID of a subnet.
* `tags` - (Optional, Map) Instance tags.
* `vpc_id` - (Optional, String, ForceNew) ID of a VPC network.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `create_time` - Create time of the file system.
* `fs_id` - Mount root-directory.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to `20m`) Used when creating the resource.
* `update` - (Defaults to `20m`) Used when updating the resource.
## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCfsFileSystem](https://www.tencentcloud.com/document/api/582/34517)
  - [DescribeCfsFileSystems](https://www.tencentcloud.com/document/api/582/34514)
  - [ModifyResourceTags](https://www.tencentcloud.com/document/api/651/33012)
* Read:
  - [DescribeCfsFileSystems](https://www.tencentcloud.com/document/api/582/34514)
  - [DescribeMountTargets](https://www.tencentcloud.com/document/api/582/34513)
  - [DescribeResourceTagsByResourceIds](https://www.tencentcloud.com/document/api/651/33022)
* Update:
  - [DescribeCfsFileSystems](https://www.tencentcloud.com/document/api/582/34514)
  - [ModifyResourceTags](https://www.tencentcloud.com/document/api/651/33012)
  - [ScaleUpFileSystem](https://www.tencentcloud.com/document/api/582/55870)
  - [UpdateCfsFileSystemName](https://www.tencentcloud.com/document/api/582/35059)
  - [UpdateCfsFileSystemPGroup](https://www.tencentcloud.com/document/api/582/34512)
* Delete: [DeleteCfsFileSystem](https://www.tencentcloud.com/document/api/582/34516)

## Import

Cloud file system can be imported using the id, e.g.

```
terraform import tencentcloud_cfs_file_system.example cfs-6hgquxmj
```

