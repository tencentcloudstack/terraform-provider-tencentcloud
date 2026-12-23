Use this data source to query the list of Config aggregate config rule evaluation results.

Example Usage

```hcl
data "tencentcloud_config_aggregate_config_rule_evaluation_results" "example" {
  account_group_id = "ca-aggregator-12345"
  config_rule_id   = "cr-12345"
}
```
