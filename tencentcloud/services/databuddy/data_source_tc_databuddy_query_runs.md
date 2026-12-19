Use this data source to query the run records of a DataBuddy SQL query.

Example Usage

```hcl
data "tencentcloud_databuddy_query_runs" "example" {
  query_id     = "831897538112569344"
  workspace_id = "17697410068842890"
}
```
