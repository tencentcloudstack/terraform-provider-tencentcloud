Use this data source to query the list of Config aggregate config rules.

Example Usage

```hcl
data "tencentcloud_config_aggregate_config_rules" "example" {
  account_group_id = "ca-12345678"
  rule_name        = "tf-example-rule"
}
```
