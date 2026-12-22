Provides a resource to manage a WAF custom block page.

Example Usage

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

Import

WAF block page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_block_page.example 226280
```
