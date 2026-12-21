---
subcategory: "Cloud Kafka(ckafka)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_ckafka_routine_maintenance_task_config"
sidebar_current: "docs-tencentcloud-resource-ckafka_routine_maintenance_task_config"
description: |-
  Provides a resource to manage the routine maintenance task configuration of a ckafka instance. Create and update both call the ModifyRoutineMaintenanceTask API, read calls DescribeInstances. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.
---

# tencentcloud_ckafka_routine_maintenance_task_config

Provides a resource to manage the routine maintenance task configuration of a ckafka instance. Create and update both call the ModifyRoutineMaintenanceTask API, read calls DescribeInstances. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.

## Example Usage

```hcl
resource "tencentcloud_ckafka_routine_maintenance_task_config" "example" {
  instance_id         = "ckafka-12345678"
  maintenance_type    = "QUOTA"
  maintenance_subtype = "INSTANCE_STORAGE_CAPACITY"
  topic_name          = "example-topic"
  configure_threshold = 80
  configure_step_size = 10
  configure_limit     = 100
  planned_time        = 3600
  extra_config        = "{}"
  status              = 0
  week                = "1,2,3,4,5"
  timeouts {
    create = "15m"
    update = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) Specifies the ckafka cluster instance id. can be obtained through the DescribeInstances api.
* `maintenance_subtype` - (Required, String) INSTANCE_STORAGE_CAPACITY (automatic disk scale-out)/MESSAGE_RETENTION_PERIOD (dynamic MESSAGE RETENTION policy).
* `maintenance_type` - (Required, String) Automated operation and maintenance category. valid values: QUOTA, ANALYSIS, RE_BALANCE, ELASTIC_BANDWIDTH.
* `configure_limit` - (Optional, Int) Task adjustment upper limit.
* `configure_step_size` - (Optional, Int) Specifies the step length for task adjustment.
* `configure_threshold` - (Optional, Int) Task trigger threshold.
* `extra_config` - (Optional, String) Additional task information.
* `planned_time` - (Optional, Int) Specifies the expected trigger time of the task, storing the offset in seconds from 0 AM of the current day.
* `status` - (Optional, Int) Task status. 0: enabled, 1: disabled.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.
* `topic_name` - (Optional, String) Topic name.
* `week` - (Optional, String) Specifies the day of the week.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the routine maintenance task configuration, same as the locator attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeInstances](https://www.tencentcloud.com/document/api/597/35357)
  - [DescribeTaskStatus](https://www.tencentcloud.com/document/api/597/55881)
  - [ModifyRoutineMaintenanceTask](https://www.tencentcloud.com/document/api/597/74425)
* Read: [DescribeInstances](https://www.tencentcloud.com/document/api/597/35357)
* Update:
  - [DescribeInstances](https://www.tencentcloud.com/document/api/597/35357)
  - [DescribeTaskStatus](https://www.tencentcloud.com/document/api/597/55881)
  - [ModifyRoutineMaintenanceTask](https://www.tencentcloud.com/document/api/597/74425)

## Import

Ckafka routine maintenance task config can be imported using the id, e.g.

```
terraform import tencentcloud_ckafka_routine_maintenance_task_config.example ckafka-12345678
```

