Provides a resource to manage a TDSQL Boundless(tdmysql) clone instance.

Example Usage

```hcl
resource "tencentcloud_tdmysql_clone_instance" "example" {
  zone               = "ap-guangzhou-6"
  vpc_id             = "vpc-i5yyodl9"
  subnet_id          = "subnet-hhi88a58"
  spec_code          = "4c8g"
  disk               = 200
  source_instance_id = "tdsql3-j3ojkgbh82"
  storage_node_num   = 2
  storage_node_cpu   = 4
  storage_node_mem   = 8
  full_replications  = 2
  vport              = 3306
  instance_type      = "hybrid"
  storage_type       = "CLOUD_HSSD"
  instance_name      = "tf-example"
  instance_mode      = "enhanced"
  security_group_ids = ["sg-8gbd3tj9", "sg-2g6p85pr"]
  recover_time       = "2026-12-09 17:23:06"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "30m"
  }
}
```

Import

TDSQL Boundless(tdmysql) clone instance can be imported using the id, e.g.

```
terraform import tencentcloud_tdmysql_clone_instance.example tdsql3-8qd8lsumwi
```
