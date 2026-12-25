---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_log_analysis_category_tree"
sidebar_current: "docs-tencentcloud-data_source-csip_log_analysis_category_tree"
description: |-
  Use this data source to query the log analysis category tree.
---

# tencentcloud_csip_log_analysis_category_tree

Use this data source to query the log analysis category tree.

## Example Usage

```hcl
data "tencentcloud_csip_log_analysis_category_tree" "example" {
  member_id = ["member-12345"]
}
```

## Argument Reference

The following arguments are supported:

* `member_id` - (Optional, List) Member ID of the organization account.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `key` - Field.
    * `value` - Value.
  * `log_category_name` - Product category name.
  * `log_category` - Product category.
  * `log_sub_category` - Product sub-category.
  * `product_name` - Product name.
  * `product` - Product name.
* `category_list` - Log category.
* `id` - ID of the data source, a random token.


