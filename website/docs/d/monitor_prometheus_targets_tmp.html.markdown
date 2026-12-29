---
subcategory: "Cloud Monitor(Monitor)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_monitor_prometheus_targets_tmp"
sidebar_current: "docs-tencentcloud-data_source-monitor_prometheus_targets_tmp"
description: |-
  Use this data source to query the targets information of a TMP (TencentCloud Managed Service for Prometheus) instance.
---

# tencentcloud_monitor_prometheus_targets_tmp

Use this data source to query the targets information of a TMP (TencentCloud Managed Service for Prometheus) instance.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required, String) Cluster ID.
* `instance_id` - (Required, String) Instance ID.
* `cluster_type` - (Optional, String) Cluster type.
* `filters` - (Optional, List) Filters. You can filter by `RawJob`, `Job`, `ServiceMonitor`, `PodMonitor`, or `Health`. `Health` contains three values: `up`, `down`, `unknown`.

The `filters` object supports the following:

* `key` - (Optional, String) Filter dimension name.
* `name` - (Optional, String) Filter name.
* `type` - (Optional, String) Filter method. Valid values: `=`, `!=`, `in`.
* `value` - (Optional, String) Filter value. For the `in` filter method, separate multiple values by comma.
* `values` - (Optional, List) Filter value range.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `state` - Current status of the target. Supported values: up (healthy), down (unhealthy), unknown (unknown).
    * `url` - URL of the scrape target.
  * `job_name` - Name of the job.
  * `targets` - List of targets of the job.
  * `total` - Total number of targets.
  * `up` - Total number of healthy targets.
* `id` - ID of the data source, a random token.
* `jobs` - Targets information of all jobs.


