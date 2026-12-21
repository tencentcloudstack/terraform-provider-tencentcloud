Provides a resource to manage a WAF response page.

Example Usage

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

Import

WAF response page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_response_page.example 12345
```
