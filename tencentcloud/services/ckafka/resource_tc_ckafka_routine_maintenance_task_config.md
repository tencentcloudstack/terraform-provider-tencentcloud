Provides a resource to manage the routine maintenance task configuration of a ckafka instance. Create and update both call the ModifyRoutineMaintenanceTask API, read calls DescribeInstances. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.

Example Usage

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

Import

Ckafka routine maintenance task config can be imported using the id, e.g.

```
terraform import tencentcloud_ckafka_routine_maintenance_task_config.example ckafka-12345678
```
