Use this data source to query the workspaces attached to a TI-ONE billing resource group.

Example Usage

```hcl
data "tencentcloud_tione_billing_resource_group_attached_workspaces" "example" {
  resource_group_id = "ersg-8jpj27jc"
  ti_project_id     = "0"
}
```
