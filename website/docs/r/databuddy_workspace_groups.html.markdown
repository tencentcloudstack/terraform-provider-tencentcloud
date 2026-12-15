---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workspace_groups"
sidebar_current: "docs-tencentcloud-resource-databuddy_workspace_groups"
description: |-
  Provides a resource to manage the DataBuddy workspace group binding.
---

# tencentcloud_databuddy_workspace_groups

Provides a resource to manage the DataBuddy workspace group binding.

## Example Usage

```hcl
resource "tencentcloud_databuddy_workspace_groups" "example" {
  workspace_id = "17973170604763378"
  group_id     = "17847100285324356"
  role_ids     = ["17847100285324357"]
  tags = [
    {
      tag_id = "17847100285324358"
      values = [
        {
          tag_value_id = "17847100285324359"
        },
      ]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `group_id` - (Required, String) User group ID, which can be obtained through the ListConsoleGroups API.
* `role_ids` - (Required, Set) Role IDs, which can be obtained through the ListWorkspaceRoles API.
* `workspace_id` - (Required, String) Workspace ID.
* `tags` - (Optional, Set) Tag list, which overwrites the tags of the user group; passing it overwrites the tags, and omitting it or an empty list clears all tags.

The `tags` object supports the following:

* `tag_id` - (Required, String) Tag dimension ID. Required in the ID-mode write API (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags); it can be obtained from Items[].TagId returned by the ListTags API, or created with CreateTags. The API reports TagNotExist when the ID does not exist or has been deleted.
* `values` - (Required, Set) Set of tag values bound under this tag dimension. The element structure is TagValueInfo. In the ID-mode write API, TagValueId is required for each element.

The `values` object of `tags` supports the following:

* `tag_value_id` - (Required, String) Tag value ID. Required in the ID-mode write API (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags); it can be obtained from Items[].TagValues[].TagValueId returned by the ListTags API, or created with CreateTagValues. The API reports TagValueNotExist when the ID does not exist or has been deleted.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddWorkspaceGroups](https://www.tencentcloud.com/document/api/1332/84745)
  - [ListWorkspaceGroups](https://www.tencentcloud.com/document/api/1332/84738)
  - [UpdateWorkspaceGroupsTags](https://www.tencentcloud.com/document/api/1332/87131)
* Read: [ListWorkspaceGroups](https://www.tencentcloud.com/document/api/1332/84738)
* Update:
  - [ListWorkspaceGroups](https://www.tencentcloud.com/document/api/1332/84738)
  - [UpdateWorkspaceGroupsRoles](https://www.tencentcloud.com/document/api/1332/87052)
  - [UpdateWorkspaceGroupsTags](https://www.tencentcloud.com/document/api/1332/87131)
* Delete: [RemoveWorkspaceGroups](https://www.tencentcloud.com/document/api/1332/84735)

## Import

Databuddy workspace groups can be imported using the composite id workspace_id#group_id, e.g.

```
terraform import tencentcloud_databuddy_workspace_groups.example 17973170604763378#17847100285324356
```

