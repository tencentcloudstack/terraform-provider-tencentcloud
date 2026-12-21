---
subcategory: "Web Application Firewall(WAF)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_waf_response_page"
sidebar_current: "docs-tencentcloud-resource-waf_response_page"
description: |-
  Provides a resource to manage a WAF response page.
---

# tencentcloud_waf_response_page

Provides a resource to manage a WAF response page.

## Example Usage

```hcl
resource "tencentcloud_waf_response_page" "example" {
  name         = "tf-example-response-page"
  status       = 500
  content_type = "text/html"
  html         = "blocked by WAF"
  custom_headers = [
    {
      key   = "X-Custom-Header"
      value = "custom"
      type  = "custom"
    },
  ]
  desc = "created by terraform"
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `content_type` - (Required, String) Content-Type returned by HTTP. Valid values: `application/json`, `application/html`, `text/html`.
* `html` - (Required, String) HTML code of the custom page. The length cannot exceed 10240 characters.
* `name` - (Required, String) Name to display. The length cannot exceed 30 characters.
* `status` - (Required, Int) HTTP status code. Valid values: 5XX.
* `custom_headers` - (Optional, Set) Custom header information.
* `desc` - (Optional, String) Page description.
* `tags` - (Optional, Set) Tag information.

The `custom_headers` object supports the following:

* `key` - (Optional, String) Key information of the custom header.
* `type` - (Optional, String) Custom header type. Valid values: `default` (built-in), `custom` (custom).
* `value` - (Optional, String) Value information of the custom header.

The `tags` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_value` - (Optional, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, which is the string form of `page_id`.
* `page_id` - ID of the response page assigned by the cloud on creation.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddResponsePage](https://www.tencentcloud.com/search/?wd=AddResponsePage&type=document&lang=en)
  - [DescribeCustomPage](https://www.tencentcloud.com/search/?wd=DescribeCustomPage&type=document&lang=en)
* Read: [DescribeCustomPage](https://www.tencentcloud.com/search/?wd=DescribeCustomPage&type=document&lang=en)
* Delete: [DeleteResponsePage](https://www.tencentcloud.com/search/?wd=DeleteResponsePage&type=document&lang=en)

## Import

WAF response page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_response_page.example 12345
```

