Use this data source to query the rules that reference a WAF custom page.

Example Usage

```hcl
data "tencentcloud_waf_custom_page_rule" "example" {
  page_id = "14430"
  filters = [
    {
      name        = "Domain"
      values      = ["example.com"]
      exact_match = true
    }
  ]
}
```
