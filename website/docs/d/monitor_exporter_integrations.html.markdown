---
subcategory: "Cloud Monitor(Monitor)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_monitor_exporter_integrations"
sidebar_current: "docs-tencentcloud-data_source-monitor_exporter_integrations"
description: |-
  Use this data source to query the list of exporter integrations of a Cloud Monitor Prometheus instance.
---

# tencentcloud_monitor_exporter_integrations

Use this data source to query the list of exporter integrations of a Cloud Monitor Prometheus instance.

## Example Usage

```hcl
data "tencentcloud_monitor_exporter_integrations" "example" {
  instance_id = "prom-q9gigx6i"
  kind        = "mysql-exporter"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) Instance ID.
* `cluster_id` - (Optional, String) Cluster ID.
* `kind` - (Optional, String) Type.
* `kube_type` - (Optional, Int) Kubernetes cluster type. Valid values: 1 = TKE; 2 = EKS; 3 = MEKS.
* `name` - (Optional, String) Name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `category` - Instance type.
  * `content` - Content.
  * `grafana_dashboard_url` - Dashboard URL.
  * `instance_desc` - Instance description.
  * `kind` - Type.
  * `monitor_name` - Target name.
  * `monitor_type` - Monitor type. Valid values: `PodMonitor`, `ServiceMonitor`, `Probe`, `RawJob`.
  * `name` - Name.
  * `status` - Status.
* `id` - ID of the data source, a random token.
* `integration_set` - List of integration configurations.


