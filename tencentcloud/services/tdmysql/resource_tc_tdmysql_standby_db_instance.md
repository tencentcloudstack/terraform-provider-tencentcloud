Provides a resource to manage a TDSQL Boundless standby database instance.

Example Usage

```hcl
resource "tencentcloud_tdmysql_standby_db_instance" "example" {
  primary_instance_id     = "tdsql3-j3ojkgbh82"
  primary_instance_region = "ap-guangzhou"
  zone                    = "ap-guangzhou-7"
  vpc_id                  = "vpc-i5yyodl9"
  subnet_id               = "subnet-hhi88a58"
  disk                    = 200
  spec_code               = "4c8g"
  storage_node_num        = 2
  storage_node_cpu        = 4
  storage_node_mem        = 8
  full_replications       = 2
  vport                   = 3306
  instance_name           = "tf-example"
  instance_type           = "hybrid"
  storage_type            = "CLOUD_HSSD"
  instance_mode           = "enhanced"
  security_group_ids      = ["sg-8gbd3tj9", "sg-2g6p85pr"]
  pay_mode                = "0"
  replications            = "3"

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
terraform import tencentcloud_tdmysql_standby_db_instance.example tdsql3-41t5c2rvee
```
