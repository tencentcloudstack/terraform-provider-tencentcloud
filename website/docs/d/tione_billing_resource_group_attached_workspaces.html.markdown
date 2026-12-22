---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_billing_resource_group_attached_workspaces"
sidebar_current: "docs-tencentcloud-data_source-tione_billing_resource_group_attached_workspaces"
description: |-
  Use this data source to query the list of workspaces attached to a TI-ONE billing resource group.
---

# tencentcloud_tione_billing_resource_group_attached_workspaces

Use this data source to query the list of workspaces attached to a TI-ONE billing resource group.

## Example Usage

```hcl
data "tencentcloud_tione_billing_resource_group_attached_workspaces" "example" {
  resource_group_id = "rsg-mhsj8wrk"
  ti_project_id     = "0"
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_id` - (Required, String) Resource group ID.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the data source, a random token.


