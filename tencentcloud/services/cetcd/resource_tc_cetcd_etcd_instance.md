Provides a resource to manage a Cloud Native Etcd (CETCD) instance.

Example Usage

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

Import

Cetcd etcd instance can be imported using the id, e.g.

```
terraform import tencentcloud_cetcd_etcd_instance.example etcd-12345
```
