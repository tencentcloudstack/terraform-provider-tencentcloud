---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workspace"
sidebar_current: "docs-tencentcloud-resource-databuddy_workspace"
description: |-
  Provides a resource to manage a DataBuddy workspace.
---

# tencentcloud_databuddy_workspace

Provides a resource to manage a DataBuddy workspace.

## Example Usage

```hcl
resource "tencentcloud_databuddy_workspace" "example" {
  workspace_name   = "tf-example-workspace"
  workspace_region = "ap-guangzhou"
  description      = "workspace created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `workspace_name` - (Required, String) Workspace name, max_len=128.
* `workspace_region` - (Required, String) Workspace region (e.g. ap-guangzhou), max_len=64.
* `description` - (Optional, String) Workspace description, max_len=300.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateWorkspace](https://www.tencentcloud.com/document/api/1332/84743)
  - [GetWorkspace](https://www.tencentcloud.com/document/api/1332/84739)
* Read: [GetWorkspace](https://www.tencentcloud.com/document/api/1332/84739)
* Update:
  - [GetWorkspace](https://www.tencentcloud.com/document/api/1332/84739)
  - [UpdateWorkspace](https://www.tencentcloud.com/document/api/1332/84734)
* Delete: [DeleteWorkspace](https://www.tencentcloud.com/document/api/1332/84741)

## Import

Databuddy workspace can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_workspace.example wsp-12345
```

