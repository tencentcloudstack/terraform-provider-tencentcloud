Provides a resource to manage the CKafka system maintenance time configuration on an instance. Create and update both call the CreateSystemMaintenanceTime API, read calls DescribeInstanceAttributes. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its instance.

Example Usage

```hcl
resource "tencentcloud_ckafka_system_maintenance_time_config" "example" {
  instance_id = "ckafka-12345678"
  duration    = 10
  week        = [1, 1, 1, 1, 1, 0, 0]
  start_time  = "2019-08-19 00:00:00"
}
```

Import

Ckafka system maintenance time config can be imported using the id, e.g.

```
terraform import tencentcloud_ckafka_system_maintenance_time_config.example ckafka-12345678
```
