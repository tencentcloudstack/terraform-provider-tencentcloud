---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_list_targets_for_policy"
sidebar_current: "docs-tencentcloud-data_source-organization_list_targets_for_policy"
description: |-
  Use this data source to query the list of targets associated with a specified policy.
---

# tencentcloud_organization_list_targets_for_policy

Use this data source to query the list of targets associated with a specified policy.

## Example Usage

```hcl
data "tencentcloud_organization_list_targets_for_policy" "example" {
  policy_id   = 65461
  target_type = "All"
  policy_type = "TAG_POLICY"
}
```

## Argument Reference

The following arguments are supported:

* `policy_id` - (Required, Int) Policy ID.
* `keyword` - (Optional, String) Search by multiple policy IDs, separated by spaces.
* `policy_type` - (Optional, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.
* `target_type` - (Optional, String) Policy type. Valid values: All, User, and Node.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `add_time` - Binding time.
  * `name` - Account or node name.
  * `node_path_ids` - ID path of the organization levels the target belongs to.
  * `node_path` - Name path of the organization levels the target belongs to.
  * `related_type` - Association type. 1: node association; 2: user association.
  * `uin` - SCP account UIN or node ID.
* `id` - ID of the data source, a random token.
* `list` - Specifies the list of targets associated with the SCP policy.


