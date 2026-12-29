---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_instances"
sidebar_current: "docs-tencentcloud-data_source-cetcd_instances"
description: |-
  Use this data source to query the list of etcd instances.
---

# tencentcloud_cetcd_instances

Use this data source to query the list of etcd instances.

## Example Usage

```hcl
data "tencentcloud_cetcd_instances" "example" {
  instance_ids = ["etcd-12345"]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Supports filtering by vpc-id and instance-id. InstanceIds and Filters cannot be specified at the same time.
* `instance_ids` - (Optional, List) Query by one or more instance IDs. The instance ID is in the format of etcd-xxxxxxxx. InstanceIds and Filters cannot be specified at the same time.

The `filters` object supports the following:

* `name` - (Required, String) Property name. When multiple filters are specified, the relationship between filters is logical AND.
* `values` - (Required, List) Property values. When the same filter has multiple values, the relationship between the values under the same filter is logical OR.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `name` - Node name.
    * `status` - Node status.
    * `version` - Current version of the node.
    * `zone` - Availability zone.
  * `deletion_protection` - Deletion protection. true enables deletion protection; false disables it. Note: This field may return null, indicating that no valid values can be obtained.
  * `description` - Instance description. Note: This field may return null, indicating that no valid values can be obtained.
  * `endpoint` - Public access endpoint. Note: This field may return null, indicating that no valid values can be obtained.
  * `instance_id` - Instance ID.
  * `members` - etcd member information. Note: This field may return null, indicating that no valid values can be obtained.
  * `name` - Instance name.
  * `status` - Instance status.
  * `version` - etcd version.
  * `vpc_id` - VPC ID of the instance.
* `etcds` - List of etcd instance details. Note: This field may return null, indicating that no valid values can be obtained.
* `id` - ID of the data source, a random token.


