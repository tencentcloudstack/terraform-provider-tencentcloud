Provides a resource to manage a WAF custom block page.

Example Usage

```hcl
resource "tencentcloud_waf_block_page" "example" {
  name         = "tf-example-block-page"
  status       = 403
  content_type = "text/html"
  html         = "forbidden-page-html"
  custom_headers = [
    {
      key   = "X-Block"
      value = "denied"
      type  = "custom"
    },
  ]
  desc = "created by terraform"
  tags = [
    {
      tag_key   = "env"
      tag_value = "prod"
    },
  ]
}
```

Import

WAF block page can be imported using the id, e.g.

```
terraform import tencentcloud_waf_block_page.example 12345
```
