Provides a resource to manage a TI-ONE log export task.

Example Usage

```hcl
resource "tencentcloud_tione_log_export" "example" {
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "train-fsdjl-1"
  start_time    = "2021-11-30T16:22:09+08:00"
  end_time      = "2021-11-30T17:22:09+08:00"
  format        = "csv"
  pod_name      = "train-fsdjl-1"
  job_category  = "FullManagedJob"
  instance_type = "INFER"
  instance_id   = "ms-mcgxxxxx-1"
  type          = "PLATFORM_INIT"
}
```

Import

Tione log export can be imported using the id, e.g.

```
terraform import tencentcloud_tione_log_export.example export-a85ac32e-42a8-49e3-b19b-c2a9ba831b40
```
