Use this data source to query the logs and events of TencentCloud TI-ONE services.

Example Usage

```hcl
data "tencentcloud_tione_log_event" "example" {
  service       = "TRAIN"
  ti_project_id = "0"
  service_id    = "tf-test-service-id"
  pod_name      = "tf-test-pod*"
  log_stream    = "stdout"
  start_time    = "2024-01-01T00:00:00Z"
  end_time      = "2024-01-02T00:00:00Z"
  order         = "DESC"
  order_field   = "Timestamp"
  filters = [
    {
      name     = "Key"
      values   = ["error"]
      negative = false
      fuzzy    = false
    },
  ]
}
```
