---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_workspace_users"
sidebar_current: "docs-tencentcloud-resource-databuddy_workspace_users"
description: |-
  Provides a resource to manage DataBuddy workspace users.
---

# tencentcloud_databuddy_workspace_users

Provides a resource to manage DataBuddy workspace users.

## Example Usage

```hcl
resource "tencentcloud_databuddy_workspace_users" "example" {
  workspace_id = "17973170604763378"
  user_uins    = ["1000000001", "1000000002"]
  role_ids     = ["920697039512612864"]
  tags = [
    {
      tag_id = "920697039512612865"
      values = [
        {
          tag_value_id = "920697039512612866"
        },
      ]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `role_ids` - (Required, Set) Role IDs, which can be obtained through the ListWorkspaceRoles API.
* `user_uins` - (Required, Set) Required, user UIN list, at most 100 items per request.
* `workspace_id` - (Required, String) Workspace ID.
* `tags` - (Optional, Set) Tag set to be updated (tag dimensions and tag values are specified by ID), overwrite update semantics: when passed, all direct-bound tags of the target users are replaced; when not passed or an empty array is passed, all direct-bound tags of the target users are cleared. In each element TagId is required and Values[].TagValueId is required; the passed TagValue, Source and GroupNames are not read by the server and need not be passed. Tag dimensions and tag values can be created through CreateTags / CreateTagValues first, then their IDs can be obtained through ListTags (TagId from Items[].TagId, TagValueId from Items[].TagValues[].TagValueId).

The `tags` object supports the following:

* `tag_id` - (Optional, String) Tag dimension ID. Required in the ID-mode write APIs (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags); can be obtained from Items[].TagId of the ListTags response, or obtained after creating through CreateTags; not required in the name-mode APIs (AttachWorkspaceUserTags / DetachWorkspaceUserTags); filled back in query API responses. The API reports TagNotExist when the ID does not exist or has been deleted.
* `tag_name` - (Optional, String) Tag name. Required in the name-mode APIs (AttachWorkspaceUserTags / DetachWorkspaceUserTags); not required in the ID-mode write APIs (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags) and ignored by the server; filled back in query API responses.
* `values` - (Optional, Set) Tag value set bound under this tag dimension, element structure see TagValueInfo. In the ID-mode write APIs element TagValueId is required; in the name-mode APIs element TagValue is required; filled back in query API responses.

The `values` object of `tags` supports the following:

* `group_names` - (Optional, Set) List of inherited user group names (empty when tag source Source=1 user direct binding). Only returned in query API responses; all write APIs do not need to pass it and the server ignores it.
* `source` - (Optional, Int) Tag source, enumerated values: 0=unspecified 1=user direct binding 2=user group inheritance 3=both. Only returned in query API responses; all write APIs do not need to pass it and the server ignores it.
* `tag_value_id` - (Optional, String) Tag value ID. Required in the ID-mode write APIs (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags); can be obtained from Items[].TagValues[].TagValueId of the ListTags response, or obtained after creating through CreateTagValues; not required in the name-mode APIs (AttachWorkspaceUserTags / DetachWorkspaceUserTags); filled back in query API responses. The API reports TagValueNotExist when the ID does not exist or has been deleted.
* `tag_value` - (Optional, String) Tag value content. Required in the name-mode APIs (AttachWorkspaceUserTags / DetachWorkspaceUserTags); not required in the ID-mode write APIs (UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags) and ignored by the server; filled back in query API responses.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddWorkspaceUsers](https://www.tencentcloud.com/document/api/1332/84744)
  - [ListWorkspaceUsers](https://www.tencentcloud.com/document/api/1332/84737)
  - [UpdateWorkspaceUsersTags](https://www.tencentcloud.com/document/api/1332/87129)
* Read: [ListWorkspaceUsers](https://www.tencentcloud.com/document/api/1332/84737)
* Update:
  - [ListWorkspaceUsers](https://www.tencentcloud.com/document/api/1332/84737)
  - [UpdateWorkspaceUsersRoles](https://www.tencentcloud.com/document/api/1332/87130)
  - [UpdateWorkspaceUsersTags](https://www.tencentcloud.com/document/api/1332/87129)
* Delete: [RemoveWorkspaceUsers](https://www.tencentcloud.com/document/api/1332/87053)

## Import

Databuddy workspace users can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_workspace_users.example 17973170604763378
```

