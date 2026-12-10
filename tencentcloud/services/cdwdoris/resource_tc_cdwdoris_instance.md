Provides a resource to create a CDWDoris instance

~> **NOTE:** Modifying `fe_spec` and `be_spec` (scale out, scale in and `spec_name` change) is only supported for instances with `is_ssc = false`.
~> **NOTE:** `ha_flag`, `ha_type` and `fe_spec.count` are coupled and must be consistent, otherwise the cloud API rejects the request with an invalid parameter error.

| `ha_flag` | `ha_type` | Meaning | `fe_spec.count` |
| --------- | --------- | ------- | --------------- |
| `false`   | `0`       | Non-high availability, only one FE is deployed | must be `1` |
| `true`    | `1`       | Read high availability | `>= 3` and odd |
| `true`    | `2`       | Read and write high availability | `>= 5` and odd |

- `ha_flag` tells whether high availability is enabled: use `false` together with `ha_type = 0`, and `true` together with `ha_type = 1` or `2`.
- `ha_type` decides how many FEs have to be deployed, while `fe_spec.count` is the FE count of the instance, so it must satisfy the requirement of the `ha_type` in use.
- `ha_flag` is immutable after creation. `ha_type` has no dedicated update API, it is only sent on creation and along with FE scale out/in.
- When `fe_spec.count` is changed later (scale out/in), the resulting FE count must still satisfy the `ha_type` in use and stay odd for `ha_type = 1`/`2`.

Example Usage

Create a POSTPAID instance(SSC)

```hcl
# availability zone
variable "availability_zone" {
  default = "ap-guangzhou-6"
}

# create vpc
resource "tencentcloud_vpc" "vpc" {
  name       = "vpc"
  cidr_block = "172.16.0.0/16"
}

# create subnet
resource "tencentcloud_subnet" "subnet" {
  availability_zone = var.availability_zone
  name              = "subnet"
  vpc_id            = tencentcloud_vpc.vpc.id
  cidr_block        = "172.16.0.0/24"
  is_multicast      = false
}

# create security group
resource "tencentcloud_security_group" "example" {
  name        = "tf-example"
  description = "security group desc."

  tags = {
    "createBy" = "Terraform"
  }
}

# create POSTPAID instance
resource "tencentcloud_cdwdoris_instance" "example" {
  zone                  = var.availability_zone
  user_vpc_id           = tencentcloud_vpc.vpc.id
  user_subnet_id        = tencentcloud_subnet.subnet.id
  product_version       = "3.1"
  instance_name         = "tf-example"
  doris_user_pwd        = "Password@2026"
  ha_flag               = false
  ha_type               = 0
  case_sensitive        = 0
  enable_multi_zones    = false
  is_ssc                = true
  workload_group_status = "close"

  security_group_ids = [
    tencentcloud_security_group.example.id
  ]

  charge_properties {
    charge_type = "POSTPAID_BY_HOUR"
  }

  fe_spec {
    spec_name = "S_8_32_H"
    count     = 5
    disk_size = 200
  }

  be_spec {
    spec_name = "S_8_32_H"
    count     = 3
    disk_size = 400
  }

  tags {
    tag_key   = "createBy"
    tag_value = "Terraform"
  }
}
```

Create a PREPAID instance(Without SSC)

```hcl
# availability zone
variable "availability_zone" {
  default = "ap-guangzhou-6"
}

# create vpc
resource "tencentcloud_vpc" "vpc" {
  name       = "vpc"
  cidr_block = "172.16.0.0/16"
}

# create subnet
resource "tencentcloud_subnet" "subnet" {
  availability_zone = var.availability_zone
  name              = "subnet"
  vpc_id            = tencentcloud_vpc.vpc.id
  cidr_block        = "172.16.0.0/24"
  is_multicast      = false
}

# create security group
resource "tencentcloud_security_group" "example" {
  name        = "tf-example"
  description = "security group desc."

  tags = {
    "createBy" = "Terraform"
  }
}

# create PREPAID instance
resource "tencentcloud_cdwdoris_instance" "example" {
  zone                  = var.availability_zone
  user_vpc_id           = tencentcloud_vpc.vpc.id
  user_subnet_id        = tencentcloud_subnet.subnet.id
  product_version       = "2.1"
  instance_name         = "tf-example"
  doris_user_pwd        = "Password@2026"
  ha_flag               = false
  ha_type               = 0
  case_sensitive        = 0
  enable_multi_zones    = false
  is_ssc                = false
  workload_group_status = "close"

  security_group_ids = [
    tencentcloud_security_group.example.id
  ]

  charge_properties {
    charge_type = "PREPAID"
    time_span   = 1
    time_unit   = "m"
  }

  fe_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  be_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  tags {
    tag_key   = "createBy"
    tag_value = "Terraform"
  }
}
```
