Provides a resource to manage a TI-ONE log export task.

Example Usage

```hcl
resource "tencentcloud_tione_export" "example" {
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "train-abc123-1"
  start_time    = "2024-01-01T00:00:00+08:00"
  end_time      = "2024-01-01T01:00:00+08:00"
  format        = "csv"
  pod_name      = "train-abc123-1-0"
  type          = "USER"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

Import

Tione export can be imported using the id, e.g.

```
terraform import tencentcloud_tione_export.example export-12345
```
