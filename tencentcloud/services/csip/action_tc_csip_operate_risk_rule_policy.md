Provides an action to enable or disable the custom risk rule policy via the OperateRiskRulePolicy API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_csip_operate_risk_rule_policy" "example" {
  config {
    operate_type = "enable"
    rule_ids = [
      "tc-001",
    ]
    check_all = false
    member_id = [
      "mem-6wfo0fzks3",
    ]
    user_app_id = 14323111
  }
}
```
