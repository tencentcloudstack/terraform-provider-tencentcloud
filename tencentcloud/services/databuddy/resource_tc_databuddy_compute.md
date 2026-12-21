Provides a resource to manage a DataBuddy compute resource.

Example Usage

```hcl
resource "tencentcloud_databuddy_compute" "example" {
  workspace_id  = "17973170604763378"
  resource_name = "tf-example-compute"
  resource_type = 3
  bill_type     = "postpaid"
  config = {
    cluster_type = "SPARK"
    max_cu       = 16
    min_cu       = 1
    subnet_id    = "subnet-12345678"
    vpc_id       = "vpc-12345678"
    zone         = "ap-guangzhou-3"
  }
  description    = "compute resource created by terraform"
  engine_version = "Standard-S 1.1"
}
```

Import

DataBuddy compute resource can be imported using the composite id workspace_id#compute_resource_id, e.g.

```
terraform import tencentcloud_databuddy_compute.example 17973170604763378#compute-12345
```
