---
subcategory: "Cloud Native Etcd(CETCD)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cetcd_etcd_instance"
sidebar_current: "docs-tencentcloud-resource-cetcd_etcd_instance"
description: |-
  Provides a resource to manage a Cloud Native etcd (CETCD) instance.
---

# tencentcloud_cetcd_etcd_instance

Provides a resource to manage a Cloud Native etcd (CETCD) instance.

## Example Usage

```hcl
resource "tencentcloud_cetcd_etcd_instance" "example" {
  name              = "tf-example-etcd"
  description       = "created by terraform"
  vpc_id            = "vpc-12345678"
  service_subnet_id = "subnet-12345678"
  subnet_ids        = ["subnet-12345678"]
  etcd_version      = "v3.5.9"
  size              = 3
  charge_type       = "POSTPAID_BY_HOUR"

  auto_compaction_settings = {
    auto_compaction_mode      = "periodic"
    auto_compaction_retention = "1h"
  }

  deletion_protection = true

  tags = [
    {
      key   = "createdBy"
      value = "terraform"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `etcd_version` - (Required, String) etcd version.
* `service_subnet_id` - (Required, String) Subnet where the ip addresses used to access the etcd instance are located.
* `size` - (Required, Int) Number of etcd nodes. Valid values: 1, 3, 5.
* `subnet_ids` - (Required, List) Deployment subnets of the etcd instance.
* `vpc_id` - (Required, String) VPC that the etcd instance belongs to.
* `advanced_settings` - (Optional, Object) Advanced settings.
* `auto_compaction_settings` - (Optional, Object) Auto compaction settings.
* `charge_prepaid` - (Optional, Object) Prepaid configuration.
* `charge_type` - (Optional, String) Charge type. PREPAID: prepaid. POSTPAID_BY_HOUR: postpaid by hour.
* `cpu` - (Optional, Int) Node CPU.
* `deletion_protection` - (Optional, Bool) Deletion protection. true: deletion protection is enabled; false: deletion protection is disabled.
* `description` - (Optional, String) Description of the etcd cluster.
* `disk_size` - (Optional, Int) Storage size in GB.
* `enable_auth` - (Optional, Bool) Whether to synchronize the auth status.
* `enable_delete_cos` - (Optional, Bool) Whether to delete the COS data associated with the cluster.
* `mem` - (Optional, Int) Node memory.
* `monitor_settings` - (Optional, Object) Monitoring settings.
* `name` - (Optional, String) Name of the etcd instance.
* `password` - (Optional, String) Password of the root account.
* `security_group_ids` - (Optional, Set) Security groups bound to the instance.
* `storage_type` - (Optional, String) Node storage type.
* `tags` - (Optional, Set) Tencent Cloud tags.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.

The `advanced_settings` object supports the following:

* `backup_settings` - (Optional, Object) Backup related settings.
* `custom_domains` - (Optional, String) Custom domain names.
* `custom_ips` - (Optional, String) Custom ip addresses.
* `security_settings` - (Optional, Object) Security related settings.

The `backup_settings` object of `advanced_settings` supports the following:

* `backup_interval` - (Optional, Int) Backup interval in seconds. Note: this field may return null, indicating that no valid value can be obtained.
* `cos_bucket_name` - (Optional, String) COS bucket name. Note: this field may return null, indicating that no valid value can be obtained.
* `max_backup_count` - (Optional, Int) Maximum number of backups. Note: this field may return null, indicating that no valid value can be obtained.
* `password` - (Optional, String) Password. Note: this field may return null, indicating that no valid value can be obtained.
* `user` - (Optional, String) User name. Note: this field may return null, indicating that no valid value can be obtained.

The `security_settings` object of `advanced_settings` supports the following:

* `client_cert_auth` - (Optional, Bool) Whether to enable client certificate authentication. Note: this field may return null, indicating that no valid value can be obtained.
* `https` - (Optional, Bool) Whether to enable https. Note: this field may return null, indicating that no valid value can be obtained.

The `auto_compaction_settings` object supports the following:

* `auto_compaction_mode` - (Required, String) Auto compaction mode. Note: this field may return null, indicating that no valid value can be obtained.
* `auto_compaction_retention` - (Required, String) Auto compaction retention time / revision count. Note: this field may return null, indicating that no valid value can be obtained.

The `charge_prepaid` object supports the following:

* `period` - (Required, Int) Prepaid purchase period in months.
* `renew_flag` - (Required, String) Auto-renewal setting of the prepaid instance. NOTIFY_AND_MANUAL_RENEW: the default status (not set by the user, i.e. the initial status). NOTIFY_AND_AUTO_RENEW: auto-renewal. DISABLE_NOTIFY_AND_MANUAL_RENEW: explicitly no auto-renewal (set by the user).

The `monitor_settings` object supports the following:

* `existed_prometheus_instance_id` - (Optional, String) Prometheus instance ID.
* `prometheus_creation_param` - (Optional, Object) Parameters for creating a Prometheus instance.

The `prometheus_creation_param` object of `monitor_settings` supports the following:

* `data_retention` - (Required, Int) Data retention period. Only days are supported, 12d means 12 days.
* `grafana_password` - (Required, String) Grafana password.
* `grafana_user_name` - (Required, String) Grafana user name.
* `subnet_id` - (Required, String) Subnet ID.

The `tags` object supports the following:

* `key` - (Required, String) Tag key.
* `value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `name` - Node name.
  * `status` - Node status.
  * `version` - Current version of the node.
  * `zone` - Availability zone of the node.
* `endpoint` - Access address. Note: this field may return null, indicating that no valid value can be obtained.
* `id` - ID of the resource.
* `members` - etcd member information. Note: this field may return null, indicating that no valid value can be obtained.
* `status` - Instance status.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateEtcdInstance](https://www.tencentcloud.com/search/?wd=CreateEtcdInstance&type=document&lang=en)
  - [DescribeEtcdInstances](https://www.tencentcloud.com/search/?wd=DescribeEtcdInstances&type=document&lang=en)
  - [ModifyEtcdAttribute](https://www.tencentcloud.com/search/?wd=ModifyEtcdAttribute&type=document&lang=en)
* Update:
  - [DescribeEtcdInstances](https://www.tencentcloud.com/search/?wd=DescribeEtcdInstances&type=document&lang=en)
  - [DisableEtcdInstanceDeletionProtection](https://www.tencentcloud.com/search/?wd=DisableEtcdInstanceDeletionProtection&type=document&lang=en)
  - [EnableEtcdInstanceDeletionProtection](https://www.tencentcloud.com/search/?wd=EnableEtcdInstanceDeletionProtection&type=document&lang=en)
  - [ModifyEtcdAttribute](https://www.tencentcloud.com/search/?wd=ModifyEtcdAttribute&type=document&lang=en)
  - [ModifyEtcdConfiguration](https://www.tencentcloud.com/search/?wd=ModifyEtcdConfiguration&type=document&lang=en)
  - [ResizeEtcdInstance](https://www.tencentcloud.com/search/?wd=ResizeEtcdInstance&type=document&lang=en)
  - [UpgradeEtcdInstance](https://www.tencentcloud.com/search/?wd=UpgradeEtcdInstance&type=document&lang=en)
* Delete:
  - [DeleteEtcdInstance](https://www.tencentcloud.com/search/?wd=DeleteEtcdInstance&type=document&lang=en)
  - [DescribeEtcdInstances](https://www.tencentcloud.com/search/?wd=DescribeEtcdInstances&type=document&lang=en)
  - [DisableEtcdInstanceDeletionProtection](https://www.tencentcloud.com/search/?wd=DisableEtcdInstanceDeletionProtection&type=document&lang=en)

## Import

Cetcd etcd instance can be imported using the id, e.g.

```
terraform import tencentcloud_cetcd_etcd_instance.example etcd-12345678
```

