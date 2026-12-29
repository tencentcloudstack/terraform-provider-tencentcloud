Use this data source to query the targets information of a TMP (TencentCloud Managed Service for Prometheus) instance.

Example Usage

```hcl
data "tencentcloud_monitor_prometheus_targets_tmp" "example" {
  instance_id  = "prom-q9gigx6i"
  cluster_id   = "non-cluster"
  cluster_type = "non"

  filters = [
    {
      name   = "PodMonitor"
      values = ["prom-q9gigx6i/test-qcloud-exporter"]
    },
  ]
}
```
