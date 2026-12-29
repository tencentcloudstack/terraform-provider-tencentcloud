---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_etcd_instance"
sidebar_current: "docs-tencentcloud-resource-cetcd_etcd_instance"
description: |-
  Provides a resource to manage a Cloud Native Etcd (CETCD) instance.
---

# tencentcloud_cetcd_etcd_instance

Provides a resource to manage a Cloud Native Etcd (CETCD) instance.

## Example Usage

```hcl
resource "tencentcloud_cetcd_etcd_instance" "example" {
  name              = "tf-example-etcd"
  vpc_id            = "vpc-12345"
  service_subnet_id = "subnet-service-12345"
  subnet_ids        = ["subnet-a-12345"]
  etcd_version      = "3.5.9"
  size              = 3
  description       = "created by terraform"
  cpu               = 2
  mem               = 4
  storage_type      = "CLOUD_SSD"

  advanced_settings = {
    security_settings = {
      https            = true
      client_cert_auth = false
    }
    auto_compaction_settings = {
      auto_compaction_mode      = "periodic"
      auto_compaction_retention = "1h"
    }
    backup_settings = {
      backup_interval  = 86400
      max_backup_count = 7
      cos_bucket_name  = "tf-example-bucket"
    }
    custom_domains = "etcd.example.com"
    custom_ips     = "10.0.0.10"
  }

  security_group_ids = ["sg-12345"]
  tags = [
    {
      key   = "createdBy"
      value = "terraform"
    },
  ]
  charge_type         = "POSTPAID_BY_HOUR"
  disk_size           = 20
  deletion_protection = true
  force_delete        = false
  enable_auth         = true
  enable_delete_cos   = false

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `etcd_version` - (Required, String) Etcd version.
* `name` - (Required, String) Etcd instance name.
* `vpc_id` - (Required, String) VPC to which the etcd belongs.
* `advanced_settings` - (Optional, Object) Advanced settings.
* `charge_prepaid` - (Optional, Object) Prepaid related configuration.
* `charge_type` - (Optional, String) Charge type. Valid values: `PREPAID` (prepaid), `POSTPAID_BY_HOUR` (postpaid by hour).
* `cpu` - (Optional, Int) Node CPU.
* `deletion_protection` - (Optional, Bool) Deletion protection: true means deletion protection is enabled; false means it is disabled.
* `description` - (Optional, String) Description of the etcd cluster.
* `disk_size` - (Optional, Int) Storage size in GB.
* `enable_auth` - (Optional, Bool) Synchronize the auth state.
* `enable_delete_cos` - (Optional, Bool) Delete the COS data associated with the cluster.
* `force_delete` - (Optional, Bool) Force the deletion of the instance: when deletion protection is enabled, disable it first (DisableEtcdInstanceDeletionProtection) and then delete the instance. Defaults to false, in which case deleting a protected instance fails.
* `mem` - (Optional, Int) Node memory.
* `password` - (Optional, String) Password of the root account.
* `security_group_ids` - (Optional, List) List of security groups bound to the instance.
* `service_subnet_id` - (Optional, String) Subnet where the ip addresses used by etcd to provide external access is located. The cloud API does not return it, so it is sent at creation only and imported configurations must supply it.
* `size` - (Optional, Int) Number of etcd nodes. Valid values: 1, 3, 5.
* `storage_type` - (Optional, String) Node storage type.
* `subnet_ids` - (Optional, List) Subnets where the etcd is deployed.
* `tags` - (Optional, List) Tencent Cloud tags.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.

The `advanced_settings` object supports the following:

* `auto_compaction_settings` - (Optional, Object) Automatic compaction settings.
* `backup_settings` - (Optional, Object) Backup related settings.
* `custom_domains` - (Optional, String) Custom domains.
* `custom_ips` - (Optional, String) Custom ip addresses.
* `monitor_settings` - (Optional, Object) Monitoring settings.
* `security_settings` - (Optional, Object) Security related settings.

The `auto_compaction_settings` object of `advanced_settings` supports the following:

* `auto_compaction_mode` - (Required, String) Automatic compaction mode.
* `auto_compaction_retention` - (Required, String) Automatic compaction retention time / revision count.

The `backup_settings` object of `advanced_settings` supports the following:

* `backup_interval` - (Required, Int) Backup interval, in seconds.
* `max_backup_count` - (Required, Int) Maximum number of backups.
* `cos_bucket_name` - (Optional, String) COS bucket name.
* `password` - (Optional, String) Password.
* `user` - (Optional, String) User name.

The `monitor_settings` object of `advanced_settings` supports the following:

* `existed_prometheus_instance_id` - (Optional, String) Prometheus ID.
* `prometheus_creation_param` - (Optional, Object) Prometheus creation parameters.

The `prometheus_creation_param` object of `monitor_settings` supports the following:

* `data_retention` - (Required, Int) Retention duration, in days only (12d = 12 days).
* `grafana_password` - (Required, String) Grafana password.
* `grafana_user_name` - (Required, String) Grafana user name.
* `subnet_id` - (Required, String) Subnet ID.

The `security_settings` object of `advanced_settings` supports the following:

* `client_cert_auth` - (Optional, Bool) Whether to enable client certificate authentication.
* `https` - (Optional, Bool) Whether to enable https.

The `charge_prepaid` object supports the following:

* `period` - (Required, Int) Prepaid purchase period, in months.
* `renew_flag` - (Required, String) Prepaid auto-renewal setting. Valid values: `NOTIFY_AND_MANUAL_RENEW` (default state, the user has not set it, i.e. the initial state), `NOTIFY_AND_AUTO_RENEW` (auto-renewal), `DISABLE_NOTIFY_AND_MANUAL_RENEW` (explicitly no auto-renewal, set by the user).

The `tags` object supports the following:

* `key` - (Required, String) Tag key.
* `value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `name` - Node name.
  * `status` - Node status.
  * `version` - Current version of the node.
  * `zone` - Availability zone.
* `endpoint` - External access address.
* `id` - ID of the resource.
* `members` - Etcd member information.
* `status` - Instance status.
* `version` - Etcd version reported by the cloud.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateEtcdInstance](https://www.tencentcloud.com/search/?wd=CreateEtcdInstance&type=document&lang=en)
  - [DescribeEtcdTasks](https://www.tencentcloud.com/search/?wd=DescribeEtcdTasks&type=document&lang=en)
* Update:
  - [DescribeEtcdTasks](https://www.tencentcloud.com/search/?wd=DescribeEtcdTasks&type=document&lang=en)
  - [ModifyEtcdAttribute](https://www.tencentcloud.com/search/?wd=ModifyEtcdAttribute&type=document&lang=en)
  - [ModifyEtcdConfiguration](https://www.tencentcloud.com/search/?wd=ModifyEtcdConfiguration&type=document&lang=en)
  - [ResizeEtcdInstance](https://www.tencentcloud.com/search/?wd=ResizeEtcdInstance&type=document&lang=en)
  - [UpgradeEtcdInstance](https://www.tencentcloud.com/search/?wd=UpgradeEtcdInstance&type=document&lang=en)
* Delete:
  - [DeleteEtcdInstance](https://www.tencentcloud.com/search/?wd=DeleteEtcdInstance&type=document&lang=en)
  - [DescribeEtcdTasks](https://www.tencentcloud.com/search/?wd=DescribeEtcdTasks&type=document&lang=en)

## Import

Cetcd etcd instance can be imported using the id, e.g.

```
terraform import tencentcloud_cetcd_etcd_instance.example etcd-12345
```

