---
subcategory: "Web Application Firewall(WAF)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_waf_custom_page_rule"
sidebar_current: "docs-tencentcloud-data_source-waf_custom_page_rule"
description: |-
  Use this data source to query the rules that reference a WAF custom page.
---

# tencentcloud_waf_custom_page_rule

Use this data source to query the rules that reference a WAF custom page.

## Example Usage

```hcl
data "tencentcloud_waf_custom_page_rule" "example" {
  page_id = "page-12345"
  filters = [
    {
      name        = "Domain"
      values      = ["example.com"]
      exact_match = true
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `page_id` - (Required, String) Custom page ID.
* `filters` - (Optional, List) Supports filtering by Domain and RuleID.

The `filters` object supports the following:

* `exact_match` - (Required, Bool) Exact search or not.
* `name` - (Required, String) Field name; Filter Filter the sub-order number (value) by DealName.
* `values` - (Required, List) Values after filtering.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `domain` - Domain.
  * `rule_id` - Rule ID. If it is empty, the rule applies to the entire domain.
  * `scene_id` - Scene ID. For a bot custom rule, the scene ID is returned for redirected query.
  * `type` - Module that the rule belongs to. Valid values: domain, bot, api_limit, applet, acl, cc.
* `id` - ID of the data source, a random token.
* `rule_list` - List of rules referenced by the page.


