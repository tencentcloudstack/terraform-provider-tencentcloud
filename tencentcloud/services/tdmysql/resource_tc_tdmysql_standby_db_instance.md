Provides a resource to manage a TDSQL Boundless standby database instance.

Example Usage

```hcl
resource "tencentcloud_tdmysql_standby_db_instance" "example" {
  primary_instance_id = "tdsql3-5baee8df"
  zone                = "ap-guangzhou"
  vpc_id              = "vpc-4kg8fgis"
  subnet_id           = "subnet-4kguxfmi"
  spec_code           = "4c8g"
  disk                = 200
  storage_node_num    = 2
  replications        = 2
  instance_name       = "tf-example-standby-instance"
  pay_mode            = "0"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

Import

Tdmysql standby DB instance can be imported using the id, e.g.

```
terraform import tencentcloud_tdmysql_standby_db_instance.example tdsql3-4ac6dz6r
```
