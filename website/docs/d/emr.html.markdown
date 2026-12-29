---
subcategory: "MapReduce(EMR)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_emr"
sidebar_current: "docs-tencentcloud-datasource-emr"
description: |-
  Provides an available EMR for the user.
---

# tencentcloud_emr

Provides an available EMR for the user.

The EMR data source fetch proper EMR from user's EMR pool.

## Example Usage

```hcl
data "tencentcloud_emr" "example" {
  display_strategy = "clusterList"
  instance_ids     = ["emr-rnzqrleq", "emr-3dn6ylu0"]
  project_id       = -1
  order_field      = "addTime"
  asc              = 0
}
```

## Argument Reference

The following arguments are supported:

* `display_strategy` - (Required, String) Cluster filter strategy. Valid values: clusterList (clusters other than destroyed), monitorManage (clusters other than destroyed, creating and creation failed), cloudHardwareManage/componentManage (reserved values, same as monitorManage).
* `asc` - (Optional, Int) Sort order. Valid values: 0 (descending), 1 (ascending). Default value is 0.
* `instance_ids` - (Optional, List: [`String`]) Query by one or more instance IDs. Instance ID format: emr-xxxxxxxx.
* `order_field` - (Optional, String) Sort field. Valid values: clusterId (sort by instance ID), addTime (sort by instance creation time), status (sort by instance status code).
* `project_id` - (Optional, Int) Project ID. Default value is 0, representing the default project. Set to -1 to query clusters under all projects.
* `result_output_file` - (Optional, String) Used to save results.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `clusters` - A list of clusters will be exported and its every element contains the following attributes:
  * `add_time` - Add time of instance.
  * `alarm_info` - Cluster error status alarm information.
  * `alias_info` - Serialized aliases of all cluster nodes.
  * `app_id` - User APPID.
  * `bind_file_system_num` - Number of file systems bound to the cluster.
  * `charge_type` - Charge type of instance.
  * `cluster_external_service_info` - Cluster dependency information.
    * `cluster_id` - Shared cluster ID.
    * `cluster_status` - Shared cluster status.
    * `depend_type` - Dependency type. 0: depended on by other clusters; 1: depends on other clusters.
    * `service` - Shared service.
  * `cluster_id` - Cluster ID of instance.
  * `cluster_name` - Cluster name of instance.
  * `cluster_relation_info_list` - RSS cluster binding list.
    * `cluster_id_list` - Cluster ID list.
    * `cluster_type` - Cluster type.
  * `cluster_title` - Cluster title.
  * `config_detail` - Cluster product configuration detail.
    * `application_role` - Custom application role.
    * `cbs_encrypt` - Whether CBS encryption is enabled.
    * `charge_type` - Charge type.
    * `com_node_size` - Number of common nodes.
    * `com_resource` - Common node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `core_node_size` - Number of core nodes.
    * `core_resource` - Core node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `master_node_size` - Number of master nodes.
    * `master_resource` - Master node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `on_cos` - Whether COS is used.
    * `public_key_id` - SSH key ID.
    * `router_node_size` - Number of router nodes.
    * `security_group` - Initial security group ID of the cluster.
    * `security_groups` - Security group IDs.
    * `security_on` - Whether security mode is enabled.
    * `soft_info` - Software information.
    * `support_ha` - Whether HA is supported.
    * `task_node_size` - Number of task nodes.
    * `task_resource` - Task node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
  * `config` - Cluster product configuration information. It is deprecated, use `config_detail` instead.
    * `application_role` - Custom application role.
    * `cbs_encrypt` - Whether CBS encryption is enabled.
    * `charge_type` - Charge type.
    * `com_node_size` - Number of common nodes.
    * `com_resource` - Common node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `core_node_size` - Number of core nodes.
    * `core_resource` - Core node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `master_node_size` - Number of master nodes.
    * `master_resource` - Master node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
    * `on_cos` - Whether COS is used.
    * `public_key_id` - SSH key ID.
    * `router_node_size` - Number of router nodes.
    * `security_group` - Initial security group ID of the cluster.
    * `security_groups` - Security group IDs.
    * `security_on` - Whether security mode is enabled.
    * `soft_info` - Software information.
    * `support_ha` - Whether HA is supported.
    * `task_node_size` - Number of task nodes.
    * `task_resource` - Task node resource.
      * `cpu` - Number of CPU cores.
      * `disk_size` - Disk size.
      * `disk_type` - Disk type.
      * `instance_type` - Instance type.
      * `mem_size` - Memory size.
      * `root_size` - System disk size.
      * `spec_name` - Specification name.
      * `spec` - Specification.
      * `storage_type` - Disk type.
  * `display_name` - Scene display name.
  * `emr_version` - EMR version.
  * `ftitle` - Title of instance.
  * `hive_meta_db` - Hive metadata information.
  * `id` - ID of instance.
  * `is_cvm_replace` - Whether automatic compensation for abnormal nodes is enabled.
  * `is_io_hung_self_recovery` - Whether IO hang self-recovery is enabled.
  * `is_multi_zone_cluster` - Whether it is a multi-AZ cluster.
  * `is_trade_cluster` - Whether it is a billed cluster.
  * `is_woodpecker_cluster` - Whether the new architecture is used.
  * `master_ip` - Master node public IP of instance.
  * `meta_db_group_info` - Metadata database group information.
    * `components` - Components using the MetaDB.
    * `default_meta_version` - MetaDB version.
    * `link_instance_id` - CDB instance ID.
    * `meta_data_jdbc_url` - JDBC connection of the custom MetaDB.
    * `meta_data_pass` - Password of the custom MetaDB.
    * `meta_data_user` - Username of the custom MetaDB.
    * `meta_type` - Hive shared meta DB type. EMR_DEFAULT_META: created by the cluster by default; EMR_EXIST_META: use the specified EMR-MetaDB; USER_CUSTOM_META: use a custom MetaDB.
    * `unify_meta_instance_id` - EMR-MetaDB instance ID.
  * `meta_db` - Metadata database information.
  * `product_id` - Cluster version ID.
  * `project_id` - Project ID of instance.
  * `redis_id` - Redis information.
  * `region_id` - Region ID of instance.
  * `resource_order_id` - Resource order ID.
  * `run_time` - Running time of instance.
  * `scene_emr_version` - Scene EMR version.
  * `scene_name` - Scene name.
  * `scene_service_class` - Scene cluster type.
  * `service_class` - Cluster type: EMR, CLICKHOUSE, DRUID.
  * `status` - Status code of instance. 2: running; 3: creating; 4: scaling out; 5: adding router nodes; 6: installing components; 7: executing commands; 8: restarting services; 9: entering maintenance; 10: service suspended; 11: exiting maintenance; 12: exiting suspension; 13: distributing configurations; 14: destroying cluster; 15: destroying core nodes; 16: destroying task nodes; 17: destroying router nodes; 18: changing webproxy password; 19: isolating cluster; 20: cluster flushing; 21: cluster recycling; 22: waiting for configuration change; 23: cluster isolated; 24: scaling in nodes; 33: waiting for refund; 34: refunded; 301: creation failed; 302: scaling out failed.
  * `subnet_id` - Subnet ID.
  * `subnet_name` - Subnet name.
  * `tags` - Tag information.
    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
  * `topology_info_list` - Node topology information.
    * `node_info_list` - Node information.
      * `node_size` - Number of nodes.
      * `node_type` - Node type: Master, Core, Task, Router, Common.
    * `subnet_info_list` - Subnet information.
      * `subnet_id` - Subnet ID.
      * `subnet_name` - Subnet name.
    * `zone_id` - Availability zone ID.
    * `zone` - Availability zone information.
  * `trade_version` - Trade version.
  * `uin` - User UIN.
  * `uniq_subnet_id` - Subnet ID in string format.
  * `uniq_vpc_id` - Cluster VPC ID in string format.
  * `vpc_id` - Cluster VPC ID.
  * `vpc_name` - VPC name.
  * `zone_id` - Zone ID of instance.
  * `zone` - Zone of instance.

## API Reference

This data source queries the following TencentCloud APIs:

* Read: [DescribeInstances](https://www.tencentcloud.com/document/api/1026/31052)

