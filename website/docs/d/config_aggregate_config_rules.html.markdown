---
subcategory: "Config"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_config_aggregate_config_rules"
sidebar_current: "docs-tencentcloud-data_source-config_aggregate_config_rules"
description: |-
  Use this data source to query the list of Config aggregate config rules.
---

# tencentcloud_config_aggregate_config_rules

Use this data source to query the list of Config aggregate config rules.

## Example Usage

```hcl
data "tencentcloud_config_aggregate_config_rules" "example" {
  account_group_id = "ca-Zp9EiU7Pa4Vy0lFFm8XM"
  rule_name        = "tf-example"
}
```

## Argument Reference

The following arguments are supported:

* `account_group_id` - (Required, String) Account group ID.
* `compliance_result` - (Optional, List) Evaluation results.
* `order_type` - (Optional, String) Sorting type. Valid values: desc (descending) and asc (ascending).
* `risk_level` - (Optional, List) Risk level. Valid values: 1: high-risk 2: medium-risk 3: low risk.
* `rule_name` - (Optional, String) Rule name.
* `rule_owner_id` - (Optional, Int) ID of the account to which the rule belongs.
* `state` - (Optional, String) Rule status.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `configuration` - Current actual resource configuration. A length of 0 to 256 characters indicates non-compliant resource configuration.
    * `default_value` - Default value.
    * `description` - Description.
    * `desired_value` - Expected resource configuration. A length of 0 to 256 characters indicates compliant resource configuration.
    * `desired_value` - Expected value.
    * `empty_as` - Compliance status when the condition is empty. Valid values: COMPLIANT, NON_COMPLIANT, and NOT_APPLICABLE.
    * `maximum_execution_frequency` - Triggering time period.
    * `message_type` - Trigger Type.
    * `operator` - Comparison operator between current and desired configuration of the resource. Length is 0-16 characters. This field may be empty when custom rule reporting evaluation result.
    * `operator` - Operator.
    * `parameter_key` - Parameter key.
    * `parameter_key` - Parameter name.
    * `property` - JSON path of current configuration in resource attribute structure. Length is 0-256 characters. This field may be empty when custom rule reporting evaluation result.
    * `required` - Whether it is mandatory.
    * `select_path` - Configuration path.
    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
    * `type` - Parameter type. Required type: Require, optional type: Optional.
    * `type` - Parameter type. Valid values: Require (required) and Optional (optional).
    * `value_type` - Value type. Valid values: Integer and String.
    * `value` - Parameter value.
  * `account_group_id` - Account group ID.
  * `account_group_name` - Account group name.
  * `annotation` - ["",""].
  * `compliance_pack_id` - Compliance package ID.
  * `compliance_pack_name` - Compliance package name.
  * `compliance_result` - Compliant: 'COMPLIANT' Non-compliance: 'NON_COMPLIANT' Unable to apply rule: 'NOT_APPLICABLE'.
  * `config_rule_id` - Rule ID.
  * `config_rule_invoked_time` - Rule evaluation time Format: YYYY-MM-DD h:i:s.
  * `create_time` - Creation time. Format: YYYY-MM-DD h:i:s.
  * `description` - Rule description.
  * `exclude_resource_ids_scope` - The rule is invalid for the specified resource ID, meaning that evaluation will not be performed on this resource.
  * `identifier_type` - CUSTOMIZE: custom rule SYSTEM: managed rule.
  * `identifier` - Rule ID.
  * `input_parameter` - Rule parameters.
  * `labels` - Rule tags.
  * `manage_input_parameter` - Parameter details.
  * `manage_trigger_type` - Trigger methods supported by preset rules. ScheduledNotification: periodic trigger ConfigurationItemChangeNotification: Triggered by a change.
  * `regions_scope` - Associated regions.
  * `resource_type` - Resource types supported by the rule. The rule applies only to resources of the specified resource types.
  * `risk_level` - Rule risk level. 1: Low risk 2: Medium-risk 3: High-risk.
  * `rule_name` - Rule Name.
  * `rule_owner_id` - Rule owner user ID.
  * `service_function` - Function corresponding to the rule.
  * `source_condition` - Rule trigger condition.
  * `status` - ACTIVE: enable NO_ACTIVE: Disabled.
  * `tags_scope` - Associated tag.
  * `trigger_type` - Trigger Type ScheduledNotification: periodic trigger. ConfigurationItemChangeNotification: Triggered by a change.
* `id` - ID of the data source, a random token.
* `items` - Details.


