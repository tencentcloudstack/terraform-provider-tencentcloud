---
subcategory: "Web Application Firewall(WAF)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_waf_block_page"
sidebar_current: "docs-tencentcloud-resource-waf_block_page"
description: |-
  Provides a resource to manage a WAF custom block page.
---

# tencentcloud_waf_block_page

Provides a resource to manage a WAF custom block page.

## Example Usage

```hcl
resource "tencentcloud_waf_block_page" "example" {
  name         = "tf-example"
  status       = 405
  content_type = "text/html"
  html         = "<!DOCTYPE html>\n<html>\n<head>\n    <title>Request Blocked</title>\n</head>\n<body>\n    <h1>Request Blocked</h1>\n    <p>The Web Application Firewall (WAF) detected a potential security threat.</p>\n    <p>Request ID: WAF-REQUEST-ID</p>\n    <p>Reason for Blocking: SECURITY_REASON</p>\n    <p>If you need assistance, please contact your administrator.</p>\n</body>\n</html>"
  desc         = "remark."
  custom_headers = [
    {
      key   = "x-frame-options"
      value = "DENY"
      type  = "default"
    },
    {
      key   = "x-content-type-options"
      value = "test"
      type  = "default"
    },
    {
      key   = "content-security-policy"
      value = "test"
      type  = "default"
    }
  ]
  tags = [
    {
      tag_key   = "createBy"
      tag_value = "Terraform"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `content_type` - (Required, String) Content-Type returned in the HTTP response. Valid values: application/json, application/html and text/html.
* `html` - (Required, String) The HTML code of the custom page, which can contain at most 10240 characters.
* `name` - (Required, String) Displayed name, which can contain at most 30 characters.
* `status` - (Required, Int) HTTP status code. Valid values: 2XX, 4XX and 624 (domains of type CLB-WAF only allow a custom block page with status code 624).
* `custom_headers` - (Optional, Set) Custom header information.
* `desc` - (Optional, String) Page description.
* `tags` - (Optional, Set) Tag information.

The `custom_headers` object supports the following:

* `key` - (Optional, String) Key information of the custom header.
* `type` - (Optional, String) Custom header type. Valid values: default (built-in) and custom (custom).
* `value` - (Optional, String) Value information of the custom header.

The `tags` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_value` - (Optional, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the block page.
* `page_id` - Custom page ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddBlockPage](https://www.tencentcloud.com/search/?wd=AddBlockPage&type=document&lang=en)
  - [DescribeCustomPage](https://www.tencentcloud.com/search/?wd=DescribeCustomPage&type=document&lang=en)
* Read: [DescribeCustomPage](https://www.tencentcloud.com/search/?wd=DescribeCustomPage&type=document&lang=en)
* Delete: [DeleteBlockPage](https://www.tencentcloud.com/search/?wd=DeleteBlockPage&type=document&lang=en)

## Import

WAF block page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_block_page.example 226280
```

