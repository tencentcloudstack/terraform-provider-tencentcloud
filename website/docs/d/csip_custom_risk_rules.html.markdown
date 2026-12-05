---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_custom_risk_rules"
sidebar_current: "docs-tencentcloud-data_source-csip_custom_risk_rules"
description: |-
  Use this data source to query the custom risk rule configurations.
---

# tencentcloud_csip_custom_risk_rules

Use this data source to query the custom risk rule configurations.

## Example Usage

### Query all custom risk rules

```hcl
data "tencentcloud_csip_custom_risk_rules" "example" {}
```

### Query custom risk rules by filter

```hcl
data "tencentcloud_csip_custom_risk_rules" "example" {
  member_id = ["mem-6wfo0fzks3"]
  filters = [
    {
      name   = "Status"
      values = ["CHECKING"]
    }
  ]
  order = "desc"
  by    = "update_time"
}
```

## Argument Reference

The following arguments are supported:

* `by` - (Optional, String) Sort field.
* `filters` - (Optional, List) Filter conditions.
* `member_id` - (Optional, List) Member IDs of the organization account.
* `order` - (Optional, String) Sort type.

The `filters` object supports the following:

* `name` - (Required, String) Filter name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).
* `values` - (Required, List) List of filter values.
* `exact_match` - (Optional, String) Whether to match exactly: 1 means exact match; fuzzy match by default.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `tag` - Tag.
    * `terms` - Terms.
  * `asset_type_icon_url` - Asset type icon.
  * `asset_type` - Asset type.
  * `check_type` - Check type.
  * `classify` - Risk classification.
  * `count` - Statistics information.
  * `count` - Statistics information.
  * `count` - Statistics information.
  * `count` - Statistics information.
  * `enable_default` - Default enable status of the rule.
  * `id` - Standard ID.
  * `is_free` - Whether the rule is free.
  * `name` - Standard name.
  * `policy_enable_count` - Number of accounts with the policy enabled.
  * `provider` - Tencent Cloud.
  * `related_uin_count` - Number of associated accounts.
  * `risk_title` - Risk title.
  * `rule_id` - Risk rule ID.
  * `severity` - Risk level.
  * `standard_terms` - Security standard terms.
  * `status` - Risk rule enable status.
  * `text` - CVM instance type.
  * `text` - CVM instance type.
  * `text` - Name.
  * `text` - Name.
  * `text` - Name.
  * `text` - Name.
  * `value` - CVM instance name.
  * `value` - CVM instance name.
  * `value` - Value.
  * `value` - Value.
  * `value` - Value.
  * `value` - Value.
* `asset_type_list` - Asset type options.
* `check_type_list` - Check types.
* `classify_list` - Security classifications.
* `id` - ID of the data source, a random token.
* `provider_list` - Cloud provider options.
* `risk_rule_list` - List of risk rules.
* `rule_severity_list` - Risk levels.
* `standard_list` - Security standards.
* `standard_name_list` - Security standards.


