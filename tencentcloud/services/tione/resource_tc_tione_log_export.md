Provides a resource to manage a TI-ONE log export task.

Example Usage

```hcl
resource "tencentcloud_tione_log_export" "example" {
  service    = "TRAIN"
  service_id = "task-12345"
  start_time = "2024-01-01T00:00:00Z"
  end_time   = "2024-01-01T01:00:00Z"
  format     = "csv"
  type       = "USER"

  timeouts {
    create = "30m"
  }
}
```

Import

Tione log export can be imported using the id, e.g.

```
terraform import tencentcloud_tione_log_export.example export-12345
```
