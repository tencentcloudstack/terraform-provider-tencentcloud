---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_risk_detail_list"
sidebar_current: "docs-tencentcloud-data_source-csip_risk_detail_list"
description: |-
  Use this data source to query the cloud configuration risk detail list.
---

# tencentcloud_csip_risk_detail_list

Use this data source to query the cloud configuration risk detail list.

## Example Usage

### Query risk details by risk rule

```hcl
data "tencentcloud_csip_risk_detail_list" "example" {
  risk_rule_id = "tf-test-risk-rule-id"
}
```

### Query risk details with filters

```hcl
data "tencentcloud_csip_risk_detail_list" "example" {
  risk_rule_id = "tf-test-risk-rule-id"
  member_id    = ["mem-6wfo0fzks3"]
  filters = [
    {
      name   = "Status"
      values = ["CHECKING"]
    }
  ]
  order       = "desc"
  by          = "update_time"
  instance_id = "ins-12345"
}
```

## Argument Reference

The following arguments are supported:

* `risk_rule_id` - (Required, String) Risk rule ID.
* `by` - (Optional, String) Sort field.
* `filters` - (Optional, List) Filter conditions.
* `instance_id` - (Optional, String) Instance ID.
* `member_id` - (Optional, List) Member IDs of the organization account.
* `order` - (Optional, String) Sort type.

The `filters` object supports the following:

* `name` - (Required, String) Filter name. Valid value: Status (execution result, Values: SUCCESS/FAILED/USER_CANCELED/CHECKING).
* `values` - (Required, List) List of filter values.
* `exact_match` - (Optional, String) Whether to match exactly: 1 means exact match; fuzzy match by default.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `app_id` - User AppID.
  * `asset_type` - Asset type.
  * `check_status` - Risk verification status.
  * `cloud_account_id` - Cloud account ID.
  * `cloud_account_name` - Cloud account name.
  * `create_time` - First discovery time.
  * `instance_id` - Instance ID.
  * `instance_name` - Instance name.
  * `provider_name` - Cloud provider name.
  * `provider` - Cloud provider.
  * `reason` - Reason for ignoring the risk.
  * `risk_content` - Risk content.
  * `risk_id` - Risk ID.
  * `risk_rule_id` - Risk rule ID.
  * `risk_status` - Risk status.
  * `update_time` - Update time.
* `asset_risk_detail_list` - List of risk details under the asset view.
* `id` - ID of the data source, a random token.


