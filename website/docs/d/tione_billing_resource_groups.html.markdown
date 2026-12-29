---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_billing_resource_groups"
sidebar_current: "docs-tencentcloud-data_source-tione_billing_resource_groups"
description: |-
  Use this data source to query the list of TI-ONE billing resource groups.
---

# tencentcloud_tione_billing_resource_groups

Use this data source to query the list of TI-ONE billing resource groups.

## Example Usage

```hcl
data "tencentcloud_tione_billing_resource_groups" "example" {
  ti_project_id = "0"
  filters = [
    {
      name     = "ResourceGroupName"
      values   = ["tf-test-group"]
      negative = false
      fuzzy    = true
    },
  ]
  tag_filters = [
    {
      tag_key    = "env"
      tag_values = ["tf-test"]
    },
  ]
  search_word            = "tf-test"
  dont_show_instance_set = false
}
```

## Argument Reference

The following arguments are supported:

* `dont_show_instance_set` - (Optional, Bool) Whether to hide the node list. true: hidden, false: shown. Default: false.
* `filters` - (Optional, List) Filter.Name: valid values: ResourceGroupId (resource group id list), ResourceGroupName (resource group name list), AvailableNodeCount (number of available nodes in the resource group). Filter.Values: when the length is 1 and Filter.Fuzzy=true, fuzzy query is supported; otherwise, exact query is used. The upper limit of Filters per request is 5, and the upper limit of Filter.Values is 100.
* `search_word` - (Optional, String) Fuzzy search on resource group id and resource group name is supported.
* `tag_filters` - (Optional, List) Tag filter.
* `ti_project_id` - (Optional, String) TI workspace ID. Used only for the workspace whitelist feature. To use it, contact the TI administrator to enable the whitelist.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

The `tag_filters` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_values` - (Optional, List) Multiple tag values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

        * `name` - GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
        * `name` - GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
        * `name` - GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
        * `value` - GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.
        * `value` - GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.
        * `value` - GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.
      * `cpu` - Processor resource, in 1/1000 cores.Note: This field may return null, indicating that no valid values can be obtained.
      * `cpu` - Processor resource, in 1/1000 cores.Note: This field may return null, indicating that no valid values can be obtained.
      * `cpu` - Processor resource, in 1/1000 cores.Note: This field may return null, indicating that no valid values can be obtained.
      * `create_time` - Task creation time.
      * `data_disk` - Data disk size (GB).
      * `data_disk` - Data disk size (GB).
      * `data_disk` - Data disk size (GB).
      * `enable_rdma` - Indicates whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
      * `enable_rdma` - Indicates whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
      * `enable_rdma` - Indicates whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu_type` - GPU card model. Valid values: T4 and V100. It only displays the current GPU card model. If multiple types of cards are used simultaneously, see the value of RealGpuDetailSet.Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu_type` - GPU card model. Valid values: T4 and V100. It only displays the current GPU card model. If multiple types of cards are used simultaneously, see the value of RealGpuDetailSet.Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu_type` - GPU card model. Valid values: T4 and V100. It only displays the current GPU card model. If multiple types of cards are used simultaneously, see the value of RealGpuDetailSet.Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu` - Number of GPU card resources, in 0.01 units of GpuType.Gpu=100 indicates the use of "1" GPU card. However, this "1" card could refer to a virtualized 1/4 card or a full physical card, depending on the instance type.Example 1: If the instance type includes 1 virtual GPU card, and each virtual GPU card corresponds to 1/4 of a physical T4 card, then GpuType=T4, Gpu=100, and RealGpu=25.Example 2: If the instance type includes 4 full GPU cards, and each card corresponds to 1 physical T4 card, then GpuType=T4, Gpu=400, and RealGpu=400.Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu` - Number of GPU card resources, in 0.01 units of GpuType.Gpu=100 indicates the use of "1" GPU card. However, this "1" card could refer to a virtualized 1/4 card or a full physical card, depending on the instance type.Example 1: If the instance type includes 1 virtual GPU card, and each virtual GPU card corresponds to 1/4 of a physical T4 card, then GpuType=T4, Gpu=100, and RealGpu=25.Example 2: If the instance type includes 4 full GPU cards, and each card corresponds to 1 physical T4 card, then GpuType=T4, Gpu=400, and RealGpu=400.Note: This field may return null, indicating that no valid values can be obtained.
      * `gpu` - Number of GPU card resources, in 0.01 units of GpuType.Gpu=100 indicates the use of "1" GPU card. However, this "1" card could refer to a virtualized 1/4 card or a full physical card, depending on the instance type.Example 1: If the instance type includes 1 virtual GPU card, and each virtual GPU card corresponds to 1/4 of a physical T4 card, then GpuType=T4, Gpu=100, and RealGpu=25.Example 2: If the instance type includes 4 full GPU cards, and each card corresponds to 1 physical T4 card, then GpuType=T4, Gpu=400, and RealGpu=400.Note: This field may return null, indicating that no valid values can be obtained.
      * `memory` - Memory resource, in MB.Note: This field may return null, indicating that no valid values can be obtained.
      * `memory` - Memory resource, in MB.Note: This field may return null, indicating that no valid values can be obtained.
      * `memory` - Memory resource, in MB.Note: This field may return null, indicating that no valid values can be obtained.
      * `name` - GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
      * `name` - GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
      * `product` - Product type. Valid values: CVM: cloud server, CDH: dedicated host, CPM2.0: bare metal cloud server.
      * `rdma_number` - rdma number.
      * `rdma_number` - rdma number.
      * `rdma_number` - rdma number.
      * `rdma` - rdma. Value range: [0, 99].
      * `rdma` - rdma. Value range: [0, 99].
      * `rdma` - rdma. Value range: [0, 99].
      * `real_gpu_detail_set` - It is not required for creation or update operations. This field is used for display only. It involves detailed GPU usage information.
      * `real_gpu_detail_set` - It is not required for creation or update operations. This field is used for display only. It involves detailed GPU usage information.
      * `real_gpu_detail_set` - It is not required for creation or update operations. This field is used for display only. It involves detailed GPU usage information.
      * `real_gpu` - It is not required for creation or update operations. This field is used for display only.The actual GPU card resources for postpaid instances using fractional GPU cards. This value represents the total number of actual physical GPU cards consumed.RealGpu=100 indicates the consumption of 1 GPU card. Depending on the actual instance type, this may represent: 4 instances each using a 1/4 card, 2 instances each using a 1/2 card, or 1 instance using a full card.
      * `real_gpu` - It is not required for creation or update operations. This field is used for display only.The actual GPU card resources for postpaid instances using fractional GPU cards. This value represents the total number of actual physical GPU cards consumed.RealGpu=100 indicates the consumption of 1 GPU card. Depending on the actual instance type, this may represent: 4 instances each using a 1/4 card, 2 instances each using a 1/2 card, or 1 instance using a full card.
      * `real_gpu` - It is not required for creation or update operations. This field is used for display only.The actual GPU card resources for postpaid instances using fractional GPU cards. This value represents the total number of actual physical GPU cards consumed.RealGpu=100 indicates the consumption of 1 GPU card. Depending on the actual instance type, this may represent: 4 instances each using a 1/4 card, 2 instances each using a 1/2 card, or 1 instance using a full card.
      * `root_disk` - Root disk size (GB).
      * `root_disk` - Root disk size (GB).
      * `root_disk` - Root disk size (GB).
      * `task_detail` - Task details.
      * `task_id` - Repair task ID.
      * `task_type_id` - Task type ID. Valid values: 101: instance running risk, 102: instance running exception, 103: instance disk exception, 104: instance network connection exception, 105: instance running alert, 106: instance disk alert, 107: instance maintenance and upgrade.
      * `task_type_name` - Chinese name of the task type.
      * `value` - GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.
      * `value` - GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.
    * `auto_renew_flag` - Auto renewal flag. Valid values: NOTIFY_AND_MANUAL_RENEW: manual renewal (auto renewal disabled) with expiration notification, NOTIFY_AND_AUTO_RENEW: auto renewal with expiration notification, DISABLE_NOTIFY_AND_MANUAL_RENEW: manual renewal (auto renewal disabled) without expiration notification. Note: this field may return null, indicating that no valid values can be obtained.
    * `auto_renew` - Whether to auto renew. Note: this field may return null, indicating that no valid values can be obtained.
    * `available_resource` - Available resources of the node. Note: this field may return null, indicating that no valid values can be obtained.
    * `cpu` - Number of CPU cores, in 1/1000 core. For example, 100 indicates 0.1 core.
    * `cpu` - Number of CPU cores, in 1/1000 core. For example, 100 indicates 0.1 core.
    * `create_time` - Creation time. Note: Beijing time, for example: 2021-12-01 12:00:00. Note: this field may return null, indicating that no valid values can be obtained.
    * `cvm_instance_id` - Managed CVM id.
    * `cvm_instance_type` - CVM instance type. Note: this field may return null, indicating that no valid values can be obtained.
    * `err_code` - Deployment failure error code. Note: this field may return null, indicating that no valid values can be obtained.
    * `err_msg` - Deployment failure error message. Note: this field may return null, indicating that no valid values can be obtained.
    * `expire_time` - Expiration time. Note: Beijing time, for example: 2021-12-11 12:00:00. Note: this field may return null, indicating that no valid values can be obtained.
    * `gpu_detail_set` - GPU details. Note: this field may return null, indicating that no valid values can be obtained.
    * `gpu_detail_set` - GPU details. Note: this field may return null, indicating that no valid values can be obtained.
    * `gpu` - Total number of cards, which is the sum of the card counts in GpuDetail, in 1/100 card. For example, 100 represents 1 card. Note: this field may return null, indicating that no valid values can be obtained.
    * `gpu` - Total number of cards, which is the sum of the card counts in GpuDetail, in 1/100 card. For example, 100 represents 1 card. Note: this field may return null, indicating that no valid values can be obtained.
    * `instance_id` - Resource group node id.
    * `instance_ip` - IP of the resource group node. Note: this field may return null, indicating that no valid values can be obtained.
    * `instance_name` - Name of the resource group node. Note: this field may return null, indicating that no valid values can be obtained.
    * `instance_status` - Node status. Valid values: DEPLOYING: deploying, RUNNING: running, DEPLOY_FAILED: deployment failed, RELEASING: releasing, RELEASED: released, EXCEPTION: exception, DEBT_OR_EXPIRED: overdue or expired. Note: this field may return null, indicating that no valid values can be obtained.
    * `isolated` - Whether it is isolated.
    * `memory` - Memory, in MB.
    * `memory` - Memory, in MB.
    * `repair_task_info` - Repair task information.
    * `spec_alias` - Billing item alias.
    * `spec_features` - Billing item feature list. Note: this field may return null, indicating that no valid values can be obtained.
    * `spec_id` - Billing item ID.
    * `sub_uin` - Creator.
    * `tag_key` - Tag key.Note: This field may return null, indicating that no valid values can be obtained.
    * `tag_value` - Tag value.Note: This field may return null, indicating that no valid values can be obtained.
    * `total_resource` - Total resources of the node. Note: this field may return null, indicating that no valid values can be obtained.
    * `used_resource` - Used resources of the node. Note: this field may return null, indicating that no valid values can be obtained.
    * `zone_name` - Node availability zone name.
  * `free_instance` - Number of available nodes (nodes in running status).
  * `instance_set` - Node information. Note: this field may return null, indicating that no valid values can be obtained.
  * `resource_group_id` - Resource group id.
  * `resource_group_name` - Resource group name.
  * `tag_set` - Tag list. Note: this field may return null, indicating that no valid values can be obtained.
  * `total_instance` - Total number of nodes (all nodes).
  * `total_resource` - Total resources of the resource group. Note: this field may return null, indicating that no valid values can be obtained.
  * `used_resource` - Used resources of the resource group. Note: this field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.
* `resource_group_set` - Resource group details. Note: this field may return null, indicating that no valid values can be obtained.


