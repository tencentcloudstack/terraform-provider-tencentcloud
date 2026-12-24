---
subcategory: "Config"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_config_aggregate_config_rule_evaluation_results"
sidebar_current: "docs-tencentcloud-data_source-config_aggregate_config_rule_evaluation_results"
description: |-
  Use this data source to query the list of Config aggregate config rule evaluation results.
---

# tencentcloud_config_aggregate_config_rule_evaluation_results

Use this data source to query the list of Config aggregate config rule evaluation results.

## Example Usage

```hcl
data "tencentcloud_config_aggregate_config_rule_evaluation_results" "example" {
  account_group_id = "ca-Zp9EiU7Pa4Vy0lFFm8XM"
  config_rule_id   = "cr-dOxJjGuI8kllKBl0ZOdM"
}
```

## Argument Reference

The following arguments are supported:

* `account_group_id` - (Required, String) Account group ID.
* `config_rule_id` - (Required, String) Rule ID.
* `compliance_type` - (Optional, List) Evaluation result. Valid values: COMPLIANT and NON_COMPLIANT.
* `resource_owner_id` - (Optional, Int) Resource owner ID.
* `resource_owner_ids` - (Optional, List) Filtered resource owner UIN collection.
* `resource_type` - (Optional, List) Type.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `configuration` - Current actual resource configuration. A length of 0 to 256 characters indicates non-compliant resource configuration.
    * `desired_value` - Expected resource configuration. A length of 0 to 256 characters indicates compliant resource configuration.
    * `operator` - Comparison operator between current and desired configuration of the resource. Length is 0-16 characters. This field may be empty when custom rule reporting evaluation result.
    * `property` - JSON path of current configuration in resource attribute structure. Length is 0-256 characters. This field may be empty when custom rule reporting evaluation result.
  * `annotation` - Assessment result.
  * `compliance_pack_id` - Compliance package ID.
  * `compliance_type` - Evaluation result. Valid values: COMPLIANT and NON_COMPLIANT.
  * `config_rule_id` - Rule ID.
  * `config_rule_invoked_time` - Evaluation initiation time.
  * `config_rule_name` - Rule name.
  * `invoking_event_message_type` - Rule initiation type.
  * `resource_id` - Resource ID.
  * `resource_name` - Resource name.
  * `resource_owner_id` - Resource owner ID.
  * `resource_owner_name` - Resource owner user name.
  * `resource_region` - Resource region.
  * `resource_type` - Type.
  * `result_recorded_time` - Actual evaluation time.
  * `risk_level` - Risk level.
* `id` - ID of the data source, a random token.
* `items` - Details.


