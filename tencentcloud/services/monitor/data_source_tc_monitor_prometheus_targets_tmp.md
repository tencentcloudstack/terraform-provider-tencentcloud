Use this data source to query the targets information of a TMP (TencentCloud Managed Service for Prometheus) instance.

Example Usage

```hcl
data "tencentcloud_monitor_prometheus_targets_tmp" "example" {
  instance_id  = "prom-12345"
  cluster_id   = "cls-12345"
  cluster_type = "tke"

  filters = [
    {
      name   = "Health"
      values = ["up", "down"]
    },
  ]
}
```
