Use this data source to query the list of TI-ONE billing resource groups.

Example Usage

```hcl
data "tencentcloud_tione_billing_resource_groups" "example" {
  ti_project_id = "0"
  filters = [
    {
      name     = "ResourceGroupName"
      values   = ["tf-test-group"]
      negative = false
      fuzzy    = true
    },
  ]
  tag_filters = [
    {
      tag_key    = "env"
      tag_values = ["tf-test"]
    },
  ]
  search_word            = "tf-test"
  dont_show_instance_set = false
}
```
