---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_billing_resource_group"
sidebar_current: "docs-tencentcloud-data_source-tione_billing_resource_group"
description: |-
  Use this data source to query the nodes of a TI-ONE billing resource group.
---

# tencentcloud_tione_billing_resource_group

Use this data source to query the nodes of a TI-ONE billing resource group.

## Example Usage

```hcl
data "tencentcloud_tione_billing_resource_group" "example" {
  resource_group_id = "ersg-8jpj27jc"
  ti_project_id     = "0"
  order             = "DESC"
  order_field       = "CreateTime"
  filters = [
    {
      name     = "InstanceId"
      values   = ["ins-xxxxxxxx"]
      negative = false
      fuzzy    = false
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_id` - (Required, String) Resource group ID, which is the value of ResourceGroupId in the response of the CreateBillingResourceGroup API.
* `filters` - (Optional, List) Filter conditions. Note: 1. Filter.Name only supports the following enum values: InstanceId (resource group node ID), InstanceStatus (resource group node status). 2. Filter.Values: when the length is 1 and Filter.Fuzzy is true, fuzzy query is supported; otherwise, exact query is used. 3. Filter.Negative: whether to reverse the query. Default value: false. 4. Filter.Fuzzy: whether to enable fuzzy query. Default value: false. 5. Up to 10 Filters per request, and up to 100 Filter.Values.
* `order_field` - (Optional, String) Field to sort by. Valid values: CreateTime (creation time), ExpireTime (expiration time). Default value: CreateTime.
* `order` - (Optional, String) Sort order. Valid values: ASC, DESC. Default value: DESC.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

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
    * `product` - Product type. Valid values: CVM (cloud server), CDH (dedicated host), CPM2.0 (bare metal cloud server).
    * `rdma_number` - RDMA number.
    * `rdma_number` - RDMA number.
    * `rdma_number` - RDMA number.
    * `rdma` - RDMA. Value range: [0, 99].
    * `rdma` - RDMA. Value range: [0, 99].
    * `rdma` - RDMA. Value range: [0, 99].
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
    * `task_type_id` - Task type ID. Valid values: 101: instance running hidden risk; 102: instance running exception; 103: instance disk exception; 104: instance network connection exception; 105: instance running warning; 106: instance disk warning; 107: instance maintenance upgrade.
    * `task_type_name` - Chinese name of the task type.
  * `auto_renew_flag` - Auto-renewal flag. Valid values: NOTIFY_AND_MANUAL_RENEW (manual renewal with expiration notification), NOTIFY_AND_AUTO_RENEW (auto-renewal with expiration notification), DISABLE_NOTIFY_AND_MANUAL_RENEW (manual renewal without expiration notification). Note: This field may return null, indicating that no valid values can be obtained.
  * `auto_renew` - Whether to enable auto-renewal. Note: This field may return null, indicating that no valid values can be obtained.
  * `available_resource` - Available resources of the node. Note: This field may return null, indicating that no valid values can be obtained.
  * `create_time` - Creation time. Note: Beijing time, e.g., 2021-12-01 12:00:00. Note: This field may return null, indicating that no valid values can be obtained.
  * `cvm_instance_id` - Managed CVM ID.
  * `cvm_instance_type` - CVM instance type. Note: This field may return null, indicating that no valid values can be obtained.
  * `err_code` - Deployment failure error code. Note: This field may return null, indicating that no valid values can be obtained.
  * `err_msg` - Deployment failure error message. Note: This field may return null, indicating that no valid values can be obtained.
  * `expire_time` - Expiration time. Note: Beijing time, e.g., 2021-12-11 12:00:00. Note: This field may return null, indicating that no valid values can be obtained.
  * `instance_id` - Resource group node ID.
  * `instance_ip` - IP address of the resource group node. Note: This field may return null, indicating that no valid values can be obtained.
  * `instance_name` - Name of the resource group node. Note: This field may return null, indicating that no valid values can be obtained.
  * `instance_status` - Node status. Valid values: DEPLOYING (deploying), RUNNING (running), DEPLOY_FAILED (deployment failed), RELEASING (releasing), RELEASED (released), EXCEPTION (exception), DEBT_OR_EXPIRED (overdue or expired). Note: This field may return null, indicating that no valid values can be obtained.
  * `isolated` - Whether the node is isolated.
  * `repair_task_info` - Repair task information.
  * `spec_alias` - Billing item alias.
  * `spec_features` - Billing item feature list. Note: This field may return null, indicating that no valid values can be obtained.
  * `spec_id` - Billing item ID.
  * `sub_uin` - Creator.
  * `total_resource` - Total resources of the node. Note: This field may return null, indicating that no valid values can be obtained.
  * `used_resource` - Used resources of the node. Note: This field may return null, indicating that no valid values can be obtained.
  * `zone_name` - Availability zone name of the node.
* `id` - ID of the data source, a random token.
* `instance_set` - Resource group node information. Note: This field may return null, indicating that no valid values can be obtained.
* `resource_group_sw_type` - Resource group management type.


