---
subcategory: "Tencent Kubernetes Engine(TKE)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_kubernetes_native_node_pool"
sidebar_current: "docs-tencentcloud-resource-kubernetes_native_node_pool"
description: |-
  Provides a resource to create a TKE kubernetes native node pool
---

# tencentcloud_kubernetes_native_node_pool

Provides a resource to create a TKE kubernetes native node pool

## Example Usage

```hcl
resource "tencentcloud_kubernetes_native_node_pool" "example" {
  cluster_id = "cls-eyier120"
  name       = "tf-example"
  type       = "Native"

  labels {
    name  = "labelName"
    value = "labelValue"
  }

  tags {
    resource_type = "machine"
    tags {
      key   = "keep-test-np1"
      value = "test1"
    }

    tags {
      key   = "keep-test-np3"
      value = "test3"
    }
  }

  deletion_protection = false
  unschedulable       = false

  native {
    scaling {
      min_replicas  = 1
      max_replicas  = 10
      create_policy = "ZoneEquality"
    }

    subnet_ids = ["subnet-itb6d123"]
    system_disk {
      disk_type = "CLOUD_PREMIUM"
      disk_size = 50
    }

    instance_types       = ["SA2.MEDIUM2"]
    security_group_ids   = ["sg-7tum9120"]
    auto_repair          = false
    instance_charge_type = "PREPAID"
    instance_charge_prepaid {
      period     = 1
      renew_flag = "NOTIFY_AND_MANUAL_RENEW"
    }

    management {
      nameservers = ["183.60.83.19", "183.60.82.98"]
      hosts       = ["192.168.2.42 static.fake.com", "192.168.2.42 static.fake.com2"]
      kernel_args = ["kernel.pid_max=65535", "fs.file-max=400000"]
    }

    host_name_pattern = "aaa{R:3}"
    kubelet_args      = ["allowed-unsafe-sysctls=net.core.somaxconn", "root-dir=/var/lib/test"]
    lifecycle {
      pre_init  = "ZWNobyBoZWxsb3dvcmxk"
      post_init = "ZWNobyBoZWxsb3dvcmxk"
    }

    runtime_root_dir   = "/var/lib/docker"
    enable_autoscaling = true
    replicas           = 2
    internet_accessible {
      max_bandwidth_out = 50
      charge_type       = "TRAFFIC_POSTPAID_BY_HOUR"
    }

    data_disks {
      disk_type             = "CLOUD_PREMIUM"
      file_system           = "ext4"
      disk_size             = 100
      mount_target          = "/var/lib/containerd"
      auto_format_and_mount = true
    }

    key_ids      = ["skey-9pcs2100"]
    custom_image = "img-j9tbqlc2"
  }

  annotations {
    name  = "node.tke.cloud.tencent.com/test-anno"
    value = "test"
  }

  annotations {
    name  = "node.tke.cloud.tencent.com/test-label"
    value = "test"
  }
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required, String, ForceNew) ID of the cluster.
* `name` - (Required, String) Node pool name.
* `native` - (Required, List) Native node pool creation parameters.
* `type` - (Required, String) Node pool type. Optional value is `Native`.
* `annotations` - (Optional, Set) Node Annotation List.
* `deletion_protection` - (Optional, Bool) Whether to enable deletion protection.
* `labels` - (Optional, Set) Node Labels.
* `tags` - (Optional, Set) Node tags.
* `taints` - (Optional, List) Node taint.
* `unschedulable` - (Optional, Bool) Whether the node is not schedulable by default. The native node is not aware of it and passes false by default.

The `annotations` object supports the following:

* `name` - (Required, String) Name in the map table.
* `value` - (Required, String) Value in the map table.

The `data_disks` object of `native` supports the following:

* `auto_format_and_mount` - (Required, Bool) Whether to automatically format the disk and mount it.
* `disk_size` - (Required, Int) Cloud disk size (G).
* `disk_type` - (Required, String) Cloud disk type. Valid values: `CLOUD_PREMIUM`: Premium Cloud Storage, `CLOUD_SSD`: cloud SSD disk, `CLOUD_BSSD`: Basic SSD, `CLOUD_HSSD`: Enhanced SSD, `CLOUD_TSSD`: Tremendous SSD, `LOCAL_NVME`: local NVME disk.
* `disk_partition` - (Optional, String) Mount device name or partition name.
* `encrypt` - (Optional, String) Pass in this parameter to create an encrypted cloud disk. The value is fixed to `ENCRYPT`.
* `file_system` - (Optional, String) File system (ext3/ext4/xfs).
* `kms_key_id` - (Optional, String) Customize the key when purchasing an encrypted disk. When this parameter is passed in, the Encrypt parameter is not empty.
* `mount_target` - (Optional, String) Mount directory.
* `snapshot_id` - (Optional, String) Snapshot ID. If passed in, the cloud disk will be created based on this snapshot. The snapshot type must be a data disk snapshot.
* `throughput_performance` - (Optional, Int) Cloud disk performance, unit: MB/s. Use this parameter to purchase additional performance for the cloud disk.

The `instance_charge_prepaid` object of `native` supports the following:

* `period` - (Required, Int, ForceNew) Postpaid billing cycle, unit (month): 1, 2, 3, 4, 5,, 6, 7, 8, 9, 10, 11, 12, 24, 36, 48, 60.
* `renew_flag` - (Optional, String, ForceNew) Prepaid renewal method:
  - `NOTIFY_AND_AUTO_RENEW`: Notify users of expiration and automatically renew (default).
  - `NOTIFY_AND_MANUAL_RENEW`: Notify users of expiration, but do not automatically renew.
  - `DISABLE_NOTIFY_AND_MANUAL_RENEW`: Do not notify users of expiration and do not automatically renew.

The `internet_accessible` object of `native` supports the following:

* `charge_type` - (Required, String, ForceNew) Network billing method. Optional value is `TRAFFIC_POSTPAID_BY_HOUR`, `BANDWIDTH_POSTPAID_BY_HOUR` and `BANDWIDTH_PACKAGE`.
* `max_bandwidth_out` - (Required, Int, ForceNew) Maximum bandwidth output. Note: When chargeType is `TRAFFIC_POSTPAID_BY_HOUR` and `BANDWIDTH_POSTPAID_BY_HOUR`, the valid range is 1~100. When chargeType is `BANDWIDTH_PACKAG`, the valid range is 1~2000.
* `bandwidth_package_id` - (Optional, String, ForceNew) Bandwidth package ID. Note: When ChargeType is BANDWIDTH_PACKAG, the value cannot be empty; otherwise, the value must be empty.

The `labels` object supports the following:

* `name` - (Required, String) Name in the map table.
* `value` - (Required, String) Value in map table.

The `lifecycle` object of `native` supports the following:

* `post_init` - (Optional, String) Custom script after node initialization.
* `pre_init` - (Optional, String) Custom script before node initialization.

The `management` object of `native` supports the following:

* `hosts` - (Optional, List) Hosts configuration.
* `kernel_args` - (Optional, List) Kernel parameter configuration.
* `nameservers` - (Optional, List) Dns configuration.

The `mirrors` object of `registry` supports the following:

* `endpoints` - (Required, List) List of image mirror endpoints, written to hosts.toml in order.
* `registry` - (Required, String) Source registry, such as `docker.io` or `registry.k8s.io`.
* `override_path` - (Optional, Bool) Whether to write override_path in hosts.toml. When it is true, the mirror endpoints path no longer appends the namespace suffix.

The `native` object supports the following:

* `instance_charge_type` - (Required, String, ForceNew) Node billing type. `PREPAID` is a yearly and monthly subscription, `POSTPAID_BY_HOUR` is a pay-as-you-go plan. The default is `POSTPAID_BY_HOUR`.
* `instance_types` - (Required, List, ForceNew) Model list.
* `security_group_ids` - (Required, List) Security group list.
* `subnet_ids` - (Required, List) Subnet list.
* `system_disk` - (Required, List, ForceNew) System disk configuration.
* `auto_repair` - (Optional, Bool) Whether to enable self-healing ability.
* `custom_image` - (Optional, String) Custom image ID.
* `data_disks` - (Optional, List) Native node pool data disk list.
* `enable_autoscaling` - (Optional, Bool) Whether to enable elastic scaling.
* `health_check_policy_name` - (Optional, String) Fault self-healing rule name.
* `host_name_pattern` - (Optional, String) Native node pool hostName pattern string.
* `instance_charge_prepaid` - (Optional, List, ForceNew) Billing configuration for yearly and monthly models.
* `internet_accessible` - (Optional, List, ForceNew) Public network bandwidth settings.
* `key_ids` - (Optional, List) Node pool ssh public key id array.
* `kubelet_args` - (Optional, List) Kubelet custom parameters.
* `lifecycle` - (Optional, List) Predefined scripts.
* `machine_type` - (Optional, String, ForceNew) Node pool type. Example value: `NativeCVM` or `Native`. Default is `Native`.
* `management` - (Optional, List) Node pool management parameter settings.
* `registry` - (Optional, List) Customize the containerd image registry of the native node pool (only effective for containerd). It will be ignored if the node pool is not using containerd.
* `replicas` - (Optional, Int) Desired number of nodes.
* `runtime_root_dir` - (Optional, String, ForceNew) Runtime root directory.
* `scaling` - (Optional, List) Node pool scaling configuration.

The `registry` object of `native` supports the following:

* `insecure_registries` - (Optional, List) Insecure image registries (skip certificate verification).
* `mirrors` - (Optional, List) List of image mirror sites, rendering an independent hosts.toml for each registry.

The `scaling` object of `native` supports the following:

* `create_policy` - (Optional, String) Node pool expansion strategy. `ZoneEquality`: multiple availability zones are broken up; `ZonePriority`: the preferred availability zone takes precedence.
* `max_replicas` - (Optional, Int) Maximum number of replicas in node pool.
* `min_replicas` - (Optional, Int) Minimum number of replicas in node pool.

The `system_disk` object of `native` supports the following:

* `disk_size` - (Required, Int, ForceNew) Cloud disk size (G).
* `disk_type` - (Required, String, ForceNew) Cloud disk type. Valid values: `CLOUD_PREMIUM`: Premium Cloud Storage, `CLOUD_SSD`: cloud SSD disk, `CLOUD_BSSD`: Basic SSD, `CLOUD_HSSD`: Enhanced SSD.
* `encrypt` - (Optional, String) Encrypt System Drive. Allow value: `ENCRYPT`.
* `kms_key_id` - (Optional, String) Kms key ID.

The `tags` object of `tags` supports the following:

* `key` - (Optional, String) Tag Key.
* `value` - (Optional, String) Tag Value.

The `tags` object supports the following:

* `resource_type` - (Optional, String) The resource type bound to the label. `cluster`: related to clusters; `machine`: related to node pools.
* `tags` - (Optional, Set) Tag pair list.

The `taints` object supports the following:

* `effect` - (Optional, String) Effect of the taint.
* `key` - (Optional, String) Key of the taint.
* `value` - (Optional, String) Value of the taint.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created_at` - Creation time.
* `life_state` - Node pool status.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateNodePool](https://www.tencentcloud.com/document/api/457/66318)
  - [DescribeNodePools](https://www.tencentcloud.com/document/api/457/66311)
* Read: [DescribeNodePools](https://www.tencentcloud.com/document/api/457/66311)
* Update: [ModifyNodePool](https://www.tencentcloud.com/document/api/457/66309)
* Delete:
  - [DeleteNodePool](https://www.tencentcloud.com/document/api/457/66316)
  - [DescribeClusterMachines](https://www.tencentcloud.com/search/?wd=DescribeClusterMachines&type=document&lang=en)
  - [DescribeNodePools](https://www.tencentcloud.com/document/api/457/66311)

## Import

TKE kubernetes native node pool can be imported using the id, e.g.

```
terraform import tencentcloud_kubernetes_native_node_pool.kubernetes_native_node_pool cls-eyier120#np-4h43fuxj
```

