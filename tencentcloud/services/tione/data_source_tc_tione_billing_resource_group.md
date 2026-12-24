Use this data source to query the nodes of a TI-ONE billing resource group.

Example Usage

```hcl
data "tencentcloud_tione_billing_resource_group" "example" {
  resource_group_id = "ersg-8jpj27jc"
  ti_project_id     = "0"
  order             = "DESC"
  order_field       = "CreateTime"
  filters = [
    {
      name     = "InstanceId"
      values   = ["ins-xxxxxxxx"]
      negative = false
      fuzzy    = false
    },
  ]
}
```
