Provides a resource to manage a TDSQL-C for MySQL clone instance.

Example Usage

```hcl
resource "tencentcloud_tdmysql_clone_instance" "example" {
  zone               = "ap-guangzhou"
  vpc_id             = "vpc-12345678"
  subnet_id          = "subnet-12345678"
  spec_code          = "4c8g"
  disk               = 200
  storage_node_num   = 2
  source_instance_id = "tdsql3-5baee8df"

  timeouts {
    create = "60m"
    update = "60m"
    delete = "60m"
  }
}
```

Import

Tdsql clone instance can be imported using the id, e.g.

```
terraform import tencentcloud_tdmysql_clone_instance.example tdsql3-5baee8df
```
