---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_inference_service_instances"
sidebar_current: "docs-tencentcloud-data_source-teo_inference_service_instances"
description: |-
  Use this data source to query the list of TEO inference service instances.
---

# tencentcloud_teo_inference_service_instances

Use this data source to query the list of TEO inference service instances.

## Example Usage

```hcl
data "tencentcloud_teo_inference_service_instances" "example" {
  zone_id    = "zone-3qcox8or8ccl"
  service_id = "svc-12345"
  filters = [
    {
      name   = "Status"
      values = ["Running"]
    },
  ]
  sort_by    = "CreateTime"
  sort_order = "Desc"
}
```

## Argument Reference

The following arguments are supported:

* `service_id` - (Required, String) Inference service ID.
* `zone_id` - (Required, String) Site ID.
* `filters` - (Optional, List) Filter conditions. Multiple conditions are in AND relationship, and the maximum number of Filters.Values is 20. If this parameter is not specified, all instances under the current inference service that meet other query conditions are returned. Input restrictions: Filter.Name: filter condition name. Currently, the following values are supported: Status: filter by status.
* `sort_by` - (Optional, String) Sort field. Enumeration values: CreateTime: instance creation time. Default value: CreateTime.
* `sort_order` - (Optional, String) Sort order. Enumeration values: Asc: ascending order; Desc: descending order. Default value: Desc.

The `filters` object supports the following:

* `name` - (Required, String) Name of the field to filter.
* `values` - (Required, List) Filter values of the field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `create_time` - Creation time.
  * `instance_id` - Instance ID.
  * `status` - Instance status. Enumeration values: Pending: waiting; Running: running; Succeeded: successfully ended; Failed: failed; Unknown: unknown status.
* `id` - ID of the data source, a random token.
* `instances` - Inference service instance list.


