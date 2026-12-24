---
subcategory: "Cloud Kafka(ckafka)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_ckafka_system_maintenance_time_config"
sidebar_current: "docs-tencentcloud-resource-ckafka_system_maintenance_time_config"
description: |-
  Provides a resource to manage the CKafka system maintenance time configuration on an instance. Create and update both call the CreateSystemMaintenanceTime API, read calls DescribeInstanceAttributes. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.
---

# tencentcloud_ckafka_system_maintenance_time_config

Provides a resource to manage the CKafka system maintenance time configuration on an instance. Create and update both call the CreateSystemMaintenanceTime API, read calls DescribeInstanceAttributes. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.

## Example Usage

```hcl
resource "tencentcloud_ckafka_system_maintenance_time_config" "example" {
  instance_id = "ckafka-7k5nbnem"
  duration    = 10
  week        = [1, 1, 1, 1, 1, 0, 0]
  start_time  = "2026-12-24 00:00:00"
}
```

## Argument Reference

The following arguments are supported:

* `duration` - (Required, Int) Duration of the maintenance window in hours, 1-24 hours.
* `instance_id` - (Required, String) ckafka cluster instance Id.
* `start_time` - (Required, String) Start time of the daily maintenance window.
* `week` - (Required, List) Maintenance days of a week. The first element represents Monday; 0 means no maintenance and 1 means maintenance.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the system maintenance time configuration, same as the locator attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateSystemMaintenanceTime](https://www.tencentcloud.com/search/?wd=CreateSystemMaintenanceTime&type=document&lang=en)
  - [DescribeInstanceAttributes](https://www.tencentcloud.com/document/api/597/35358)
* Read: [DescribeInstanceAttributes](https://www.tencentcloud.com/document/api/597/35358)
* Update:
  - [CreateSystemMaintenanceTime](https://www.tencentcloud.com/search/?wd=CreateSystemMaintenanceTime&type=document&lang=en)
  - [DescribeInstanceAttributes](https://www.tencentcloud.com/document/api/597/35358)

## Import

Ckafka system maintenance time config can be imported using the id, e.g.

```
terraform import tencentcloud_ckafka_system_maintenance_time_config.example ckafka-7k5nbnem
```

