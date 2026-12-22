Provides a resource to manage a WAF response page.

Example Usage

```hcl
resource "tencentcloud_waf_response_page" "example" {
  name         = "tf-example"
  status       = 502
  content_type = "text/html"
  html         = "{\n    \"status\": \"response\",\n    \"code\": 200,\n    \"message\": \"Response\",\n    \"request_id\": \"WAF-REQUEST-ID\"\n}"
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
    },
    {
      key   = "customKey"
      value = "costomValue"
      type  = "custom"
    }
  ]
  tags = [
    {
      tag_key   = "createBy"
      tag_value = "Terraform"
    }
  ]
}
```

Import

WAF response page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_response_page.example 2043
```
