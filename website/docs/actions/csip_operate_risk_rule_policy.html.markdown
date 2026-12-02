---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_operate_risk_rule_policy"
sidebar_current: "docs-tencentcloud-action-csip_operate_risk_rule_policy"
description: |-
  Provides an action to enable or disable the custom risk rule policy via the OperateRiskRulePolicy API. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_csip_operate_risk_rule_policy

Provides an action to enable or disable the custom risk rule policy via the OperateRiskRulePolicy API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `operate_type` - (Required, String) Enable or disable.
* `check_all` - (Optional, Bool) Whether to select all.
* `member_id` - (Optional, Set) Member IDs of the organization account.
* `rule_ids` - (Optional, Set) Set of risk rule IDs.
* `user_app_id` - (Optional, Int) User AppID.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke: [OperateRiskRulePolicy](https://www.tencentcloud.com/search/?wd=OperateRiskRulePolicy&type=document&lang=en)

