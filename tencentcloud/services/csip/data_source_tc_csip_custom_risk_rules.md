Use this data source to query the custom risk rule configurations.

Example Usage

Query all custom risk rules

```hcl
data "tencentcloud_csip_custom_risk_rules" "example" {}
```

Query custom risk rules by filter

```hcl
data "tencentcloud_csip_custom_risk_rules" "example" {
  member_id = ["mem-6wfo0fzks3"]
  filters = [
    {
      name   = "Status"
      values = ["CHECKING"]
    }
  ]
  order = "desc"
  by    = "update_time"
}
```
