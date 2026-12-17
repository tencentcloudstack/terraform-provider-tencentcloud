Provides a resource to manage the started state of a TI-ONE notebook. Create and update both call the StartNotebook API and wait for the notebook to reach the Running status, read calls DescribeNotebook. Destroying this resource only removes it from state; the notebook itself is neither stopped nor deleted.

Example Usage

```hcl
resource "tencentcloud_tione_notebook" "example" {
  id            = "nb-123456789"
  ti_project_id = "proj-12345"
  timeouts {
    create = "15m"
    update = "15m"
  }
}
```

Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example nb-123456789
```
