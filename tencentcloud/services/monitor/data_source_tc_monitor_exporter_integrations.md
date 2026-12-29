Use this data source to query the list of exporter integrations of a Cloud Monitor Prometheus instance.

Example Usage

```hcl
data "tencentcloud_monitor_exporter_integrations" "example" {
  instance_id = "prom-q9gigx6i"
  kind        = "mysql-exporter"
}
```
