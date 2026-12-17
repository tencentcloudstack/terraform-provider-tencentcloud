---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_notebook"
sidebar_current: "docs-tencentcloud-resource-tione_notebook"
description: |-
  Provides a resource to manage the started state of a TI-ONE notebook. Create and update both call the StartNotebook API and wait for the notebook to reach the Running status, read calls DescribeNotebook. Destroying this resource only removes it from state; the notebook itself is neither stopped nor deleted.
---

# tencentcloud_tione_notebook

Provides a resource to manage the started state of a TI-ONE notebook. Create and update both call the StartNotebook API and wait for the notebook to reach the Running status, read calls DescribeNotebook. Destroying this resource only removes it from state; the notebook itself is neither stopped nor deleted.

## Example Usage

```hcl
resource "tencentcloud_tione_notebook" "example" {
  id            = "nb-123456789"
  ti_project_id = "proj-12345"
  timeouts {
    create = "15m"
    update = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `id` - (Required, String) Notebook ID.
* `ti_project_id` - (Optional, String) TI workspace ID. When using a non-default workspace, the workspace ID must be specified; when using the default workspace, there is no need to specify the workspace ID.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
  - [StartNotebook](https://www.tencentcloud.com/search/?wd=StartNotebook&type=document&lang=en)
* Read: [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
* Update:
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
  - [StartNotebook](https://www.tencentcloud.com/search/?wd=StartNotebook&type=document&lang=en)

## Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example nb-123456789
```

