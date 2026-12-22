Provides a resource to manage an ALB target group.

Example Usage

```hcl
resource "tencentcloud_vpc" "example" {
  name       = "tf-example-vpc"
  cidr_block = "10.0.0.0/16"
}

resource "tencentcloud_alb_target_group" "example" {
  target_type       = "Instance"
  vpc_id            = tencentcloud_vpc.example.id
  target_group_name = "tf-example-target-group"
}
```

Import

ALB target group can be imported using the id, e.g.

```
terraform import tencentcloud_alb_target_group.example lbtg-12345678
```
