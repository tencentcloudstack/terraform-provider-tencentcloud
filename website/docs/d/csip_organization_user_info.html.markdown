---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_organization_user_info"
sidebar_current: "docs-tencentcloud-data_source-csip_organization_user_info"
description: |-
  Use this data source to query the list of CSIP organization users.
---

# tencentcloud_csip_organization_user_info

Use this data source to query the list of CSIP organization users.

## Example Usage

### Query all organization users

```hcl
data "tencentcloud_csip_organization_user_info" "example" {}
```

### Query organization users by filter

```hcl
data "tencentcloud_csip_organization_user_info" "example" {
  member_id = ["mem-6wfo0fzks3"]
  filters = [
    {
      name          = "Appid"
      values        = ["1300448058"]
      operator_type = 7
    }
  ]
  order = "desc"
  by    = "insert_time"
}
```

## Argument Reference

The following arguments are supported:

* `by` - (Optional, String) Field to sort by.
* `end_time` - (Optional, String) Can be left empty; the query time used by logs.
* `filters` - (Optional, List) Columns and contents to filter.
* `member_id` - (Optional, List) Member IDs of the organization account.
* `not_support_cloud` - (Optional, Bool) Do not support multi-cloud.
* `order` - (Optional, String) Sort in ascending or descending order, asc for ascending and desc for descending.
* `start_time` - (Optional, String) Can be left empty; the query time used by logs.

The `filters` object supports the following:

* `name` - (Required, String) Item to filter.
* `values` - (Required, List) Values to filter.
* `operator_type` - (Optional, Int) Middle-platform definition: 1 equal to, 2 greater than, 3 less than, 4 greater than or equal to, 5 less than or equal to, 6 not equal to, 9 fuzzy match, 13 non-fuzzy match, 14 bitwise AND. Fill in 7 for exact match and 9 for fuzzy match.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `app_id` - Member account AppId.
  * `asset_count` - Number of assets.
  * `attack_count` - Number of attacks.
  * `auth_type` - Account permission type. Enumerated values: 1: authentication type - root account AKSK; 2: authentication type - sub-account AKSK; 3: authentication type - role.
  * `cfw_protect` - Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.
  * `cloud_type` - Account type, 0 for Tencent Cloud account, 1 for AWS account.
  * `csip_protect` - "Free" // free edition, "Advanced" // advanced edition, "Enterprise" // enterprise edition, "Ultimate" // flagship edition.
  * `cwp_protect` - Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.
  * `enable` - 1 enabled, 0 not enabled.
  * `is_expired` - Whether the multi-cloud account has expired.
  * `join_type_info` - Detailed join information.
  * `join_type` - How the account joined, create/invite.
  * `member_id` - Member account ID.
  * `nick_name` - Member account name.
  * `node_name` - Department node name, the department the account belongs to.
  * `permission_list` - Permission list of the multi-cloud account.
  * `quota_consumer` - 1 means quota consumer.
  * `risk_count` - Number of risks.
  * `role` - Member/Admin/; member or administrator.
  * `security_score` - Security score.
  * `shared_modules` - List of shared modules.
  * `sub_user_count` - Number of sub-accounts.
  * `sync_frequency` - 0 is the default value, 1 is 10 minutes, 2 is 1 hour, 3 is 24 hours.
  * `tc_member_type` - 0 Tencent Cloud organization account, 1 Tencent Cloud connected account, 2 non-Tencent Cloud.
  * `text` - Chinese translation.
  * `text` - Chinese translation.
  * `uin` - Member account Uin.
  * `value` - English translation.
  * `value` - English translation.
  * `waf_protect` - Empty means not enabled; otherwise different strings correspond to different versions, common is universal and does not distinguish versions.
* `cloud_type_lst` - Cloud vendor enum.
* `data` - List of organization users.
* `id` - ID of the data source, a random token.
* `join_type_lst` - Join type enum.


