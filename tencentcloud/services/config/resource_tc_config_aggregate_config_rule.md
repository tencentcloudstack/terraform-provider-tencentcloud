Provides a resource to create a TencentCloud Config aggregate config rule under an account group.

Example Usage

If identifier_type is SYSTEM

```hcl
resource "tencentcloud_config_aggregate_config_rule" "example" {
  account_group_id = "ca-Zp9EiU7Pa4Vy0lFFm8XM"
  identifier       = "cam-user-administrator-access-attached-check"
  identifier_type  = "SYSTEM"
  rule_name        = "tf-example"
  risk_level       = 1
  description      = "remark."
  region_scope     = ["ap-guangzhou"]
  resource_type = [
    "QCS::CAM::User"
  ]

  trigger_type = [
    {
      message_type = "ConfigurationItemChangeNotification"
    },
    {
      message_type                = "ScheduledNotification"
      maximum_execution_frequency = "Twelve_Hours"
    },
  ]
}
```

If identifier_type is CUSTOMIZE

```hcl
resource "tencentcloud_config_aggregate_config_rule" "example" {
  account_group_id = "ca-Zp9EiU7Pa4Vy0lFFm8XM"
  identifier       = "ap-guangzhou:wecom-smartsheet-mcp"
  identifier_type  = "CUSTOMIZE"
  rule_name        = "tf-example"
  risk_level       = 1
  description      = "remark."
  region_scope     = ["ap-guangzhou", "ap-shanghai"]
  resource_type = [
    "QCS::VPC::Havip",
    "QCS::VPC::Eipv6",
    "QCS::CVM::Host",
    "QCS::CVM::Image",
    "QCS::CBS::Snapshot",
  ]

  trigger_type = [
    {
      message_type = "ConfigurationItemChangeNotification"
    },
    {
      message_type                = "ScheduledNotification"
      maximum_execution_frequency = "TwentyFour_Hours"
    },
  ]

  input_parameter = [
    {
      parameter_key = "rule1"
      value         = "10"
    },
    {
      parameter_key = "rule2"
      value         = "true"
    },
    {
      parameter_key = "rule3"
      value         = "disable"
    },
  ]
}
```

Import

Config aggregate config rule can be imported using the composite id `<account_group_id>#<rule_id>`, e.g.

```
terraform import tencentcloud_config_aggregate_config_rule.example ca-Zp9EiU7Pa4Vy0lFFm8XM#cr-dOxJjGuI8kllKBl0ZOdM
```