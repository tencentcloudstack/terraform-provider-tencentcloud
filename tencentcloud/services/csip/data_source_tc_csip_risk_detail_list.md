Use this data source to query the cloud configuration risk detail list.

Example Usage

Query risk details by risk rule

```hcl
data "tencentcloud_csip_risk_detail_list" "example" {
  risk_rule_id = "tf-test-risk-rule-id"
}
```

Query risk details with filters

```hcl
data "tencentcloud_csip_risk_detail_list" "example" {
  risk_rule_id = "tf-test-risk-rule-id"
  member_id    = ["mem-6wfo0fzks3"]
  filters = [
    {
      name   = "Status"
      values = ["CHECKING"]
    }
  ]
  order       = "desc"
  by          = "update_time"
  instance_id = "ins-12345"
}
```
