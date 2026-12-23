---
subcategory: "Config"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_config_aggregate_config_rule_resource_evaluation_results"
sidebar_current: "docs-tencentcloud-data_source-config_aggregate_config_rule_resource_evaluation_results"
description: |-
  Use this data source to query the list of Config aggregate config rule resource evaluation results.
---

# tencentcloud_config_aggregate_config_rule_resource_evaluation_results

Use this data source to query the list of Config aggregate config rule resource evaluation results.

## Example Usage

```hcl
data "tencentcloud_config_aggregate_config_rule_resource_evaluation_results" "example" {
  account_group_id = "ca-Zp9EiU7Pa4Vy0lFFm8XM"
}
```

## Argument Reference

The following arguments are supported:

* `account_group_id` - (Optional, String) Account group ID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `configuration` - Current actual resource configuration. A length of 0 to 256 characters indicates non-compliant resource configuration.
    * `desired_value` - Expected resource configuration. A length of 0 to 256 characters indicates compliant resource configuration.
    * `operator` - Comparison operator between current and desired configuration of the resource. Length is 0-16 characters. This field may be empty when custom rule reporting evaluation result.
    * `property` - JSON path of current configuration in resource attribute structure. Length is 0-256 characters. This field may be empty when custom rule reporting evaluation result.
    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
  * `annotation` - Compliance details.
  * `resource_id` - Resource ID.
  * `resource_name` - Resource name.
  * `resource_region` - Resource region.
  * `resource_tags` - Resource tag.
  * `resource_type` - Resource type.
  * `rule_description` - Rule description.
  * `rule_id` - Rule ID.
  * `rule_identifier` - Rule ID.
  * `rule_name` - Rule name.
  * `rule_owner_id` - Account to which the rule belongs.
  * `rule_risk_level` - Rule risk level.
* `id` - ID of the data source, a random token.
* `items` - Configuration rule resource assessment result list.


