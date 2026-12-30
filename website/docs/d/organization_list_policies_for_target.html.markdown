---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_list_policies_for_target"
sidebar_current: "docs-tencentcloud-data_source-organization_list_policies_for_target"
description: |-
  Use this data source to query the list of policies associated with an organization target.
---

# tencentcloud_organization_list_policies_for_target

Use this data source to query the list of policies associated with an organization target.

## Example Usage

```hcl
data "tencentcloud_organization_list_policies_for_target" "example" {
  target_id   = 10083
  policy_type = "SERVICE_CONTROL_POLICY"
  keyword     = "tf-example"
}
```

## Argument Reference

The following arguments are supported:

* `target_id` - (Required, Int) Account UIN or node ID.
* `keyword` - (Optional, String) Search keywords. Searches can be performed by policy name.
* `policy_type` - (Optional, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `add_time` - Policy creation time.
  * `attach_time` - Policy binding time.
  * `name` - Department name.
  * `remark` - Remarks.
  * `strategy_id` - Policy ID.
  * `strategy_name` - Policy name.
  * `type` - Association type. 1: node association; 2: user association.
  * `uin` - Associated account or node.
  * `update_time` - Policy update time.
* `id` - ID of the data source, a random token.
* `list` - List of policies associated with a target.


