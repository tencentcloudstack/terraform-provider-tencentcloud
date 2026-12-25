---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_billing_resource_group_attached_workspaces"
sidebar_current: "docs-tencentcloud-data_source-tione_billing_resource_group_attached_workspaces"
description: |-
  Use this data source to query the workspaces attached to a TI-ONE billing resource group.
---

# tencentcloud_tione_billing_resource_group_attached_workspaces

Use this data source to query the workspaces attached to a TI-ONE billing resource group.

## Example Usage

```hcl
data "tencentcloud_tione_billing_resource_group_attached_workspaces" "example" {
  resource_group_id = "ersg-8jpj27jc"
  ti_project_id     = "0"
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_id` - (Required, String) Resource group ID.
* `ti_project_id` - (Optional, String) TI workspace ID. For a non-default workspace, the workspace ID must be specified; for the default workspace, the workspace ID is not required.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

      * `cpu_num` - CPU resource per node, in 1/1000 core.
      * `enable_rdma` - Whether RDMA is enabled.
      * `gpu_num` - Number of GPUs per node, in 1/100 card.
      * `gpu_type` - GPU type of the node.
      * `instance_count` - Number of nodes.
      * `instance_id` - Resource group node ID.
      * `instance_name` - Resource group node name.
      * `memory` - Memory resource per node, in units of 1 MB.
    * `instance_set` - Node information to which the task is scheduled.
    * `pod_names` - Names of the Pods started by the task.
    * `start_time` - Start time.
    * `sub_uin_name` - Sub-account name of the task creator.
    * `sub_uin` - Sub-account UIN of the task creator.
    * `task_id` - Task ID.
    * `task_name` - Task name.
    * `task_resource_infos` - Resource information occupied by the task.
    * `task_status` - Task status.
    * `task_type` - Task type.
  * `running_jobs` - List of tasks occupying resources in the resource group under the current workspace.
  * `ti_project_id` - Workspace ID.
  * `ti_project_name` - Workspace name.
* `id` - ID of the data source, a random token.
* `workspaces` - Workspace list.


