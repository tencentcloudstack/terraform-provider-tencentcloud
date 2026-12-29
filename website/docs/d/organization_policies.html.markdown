---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_policies"
sidebar_current: "docs-tencentcloud-data_source-organization_policies"
description: |-
  Use this data source to query the list of Organization policies.
---

# tencentcloud_organization_policies

Use this data source to query the list of Organization policies.

## Example Usage

```hcl
data "tencentcloud_organization_policies" "example" {
  keyword     = "tf-example-policy"
  policy_type = "SERVICE_CONTROL_POLICY"
  scope       = "All"
}
```

## Argument Reference

The following arguments are supported:

* `keyword` - (Optional, String) Search keyword. Searches can be performed by policy name.
* `policy_type` - (Optional, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.
* `scope` - (Optional, String) Query range. Valid values: All: all policies; QCS; only preset policies; Local: only custom policies. The default value is All.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `add_time` - Policy creation time.
  * `attached_times` - Policy binding count.
  * `description` - Policy description information.
  * `policy_id` - Policy ID.
  * `policy_name` - Policy name.
  * `type` - Policy type. 1: custom; 2: preset.
  * `update_time` - Policy update time.
* `id` - ID of the data source, a random token.
* `list` - Policy list data.


