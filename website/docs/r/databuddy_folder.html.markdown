---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_folder"
sidebar_current: "docs-tencentcloud-resource-databuddy_folder"
description: |-
  Provides a resource to manage a DataBuddy folder.
---

# tencentcloud_databuddy_folder

Provides a resource to manage a DataBuddy folder.

## Example Usage

```hcl
resource "tencentcloud_databuddy_folder" "example" {
  workspace_id = "17973170604763378"
  folder_name  = "tf-example-folder"
  folder_type  = "FOLDER"
  parent_folder = {
    folder_id = "920697039512612864"
  }
}
```

## Argument Reference

The following arguments are supported:

* `folder_name` - (Required, String) Folder name.
* `folder_type` - (Required, String) Folder type. Enum values: FOLDER: folder; GIT_FOLDER: git folder.
* `workspace_id` - (Required, String) Workspace ID.
* `git_config` - (Optional, Object) Git configuration, required when FolderType=GIT_FOLDER.
* `parent_folder` - (Optional, Object) Parent node.

The `git_config` object supports the following:

* `auth_config_name` - (Optional, String) Name of the associated gitAuth configuration.
* `branch` - (Optional, String) Branch name.
* `repo_url` - (Optional, String) Git repository URL.
* `sparse_checkout` - (Optional, Object) Checkout rules. NOTE: this field may return null, indicating that no valid value can be obtained.

The `sparse_checkout` object of `git_config` supports the following:

* `cone_mode` - (Optional, Bool) Whether to use cone mode (true is recommended, directory matching is more efficient). NOTE: this field may return null, indicating that no valid value can be obtained.
* `enabled` - (Optional, Bool) Whether to enable sparse checkout. NOTE: this field may return null, indicating that no valid value can be obtained.
* `patterns` - (Optional, List) List of sparse checkout paths (e.g. ["src/module-a/", "docs/"]). NOTE: this field may return null, indicating that no valid value can be obtained.

The `parent_folder` object supports the following:

* `folder_id` - (Optional, String) Node id.
* `path_name` - (Optional, String) Node path.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `folder_id` - Folder ID.
* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateFolder](https://www.tencentcloud.com/document/api/1332/84768)
  - [GetFolder](https://www.tencentcloud.com/document/api/1332/84764)
* Read: [GetFolder](https://www.tencentcloud.com/document/api/1332/84764)
* Update:
  - [GetFolder](https://www.tencentcloud.com/document/api/1332/84764)
  - [UpdateFolder](https://www.tencentcloud.com/document/api/1332/84761)
* Delete: [DeleteFolder](https://www.tencentcloud.com/document/api/1332/84766)

## Import

DataBuddy folder can be imported using the composite id workspace_id#folder_id, e.g.

```
terraform import tencentcloud_databuddy_folder.example 17973170604763378#920697039512612865
```

