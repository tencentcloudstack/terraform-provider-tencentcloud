Provides a resource to manage a Cloud Native etcd (CETCD) instance.

Example Usage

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

Import

Cetcd etcd instance can be imported using the id, e.g.

```
terraform import tencentcloud_cetcd_etcd_instance.example etcd-12345678
```
