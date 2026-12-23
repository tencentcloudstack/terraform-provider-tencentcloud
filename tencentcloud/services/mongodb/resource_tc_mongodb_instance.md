Provide a resource to create a Mongodb instance.

~> **NOTE:** If `availability_zone_list` needs to be changed, attention should be paid to cascading modifications of `available_zone` or `hidden_zone`.

~> **NOTE:** The `cpu` parameter takes effect only when the configuration is changed. Changing the `cpu` triggers the `ModifyDBInstanceSpec` API to adjust the CPU specification of the running MongoDB instance in-place. The supported CPU specifications can be obtained through the `DescribeSpecInfo` API.

~> **NOTE:**  Please note that the `key_id` field represents the CMK name, which corresponds to the `alias` field in KMS.

Example Usage

```hcl
resource "tencentcloud_mongodb_instance" "example" {
  instance_name   = "tf-example"
  memory          = 4
  volume          = 100
  engine_version  = "MONGO_40_WT"
  machine_type    = "HIO10G"
  available_zone  = "ap-guangzhou-6"
  vpc_id          = "vpc-i5yyodl9"
  subnet_id       = "subnet-hhi88a58"
  project_id      = 0
  password        = "Password@2026"
  security_groups = ["sg-8gbd3tj9", "sg-2g6p85pr"]
}
```

Update the CPU specification of the MongoDB instance.

```hcl
resource "tencentcloud_mongodb_instance" "example" {
  instance_name   = "tf-example"
  memory          = 4
  volume          = 100
  engine_version  = "MONGO_40_WT"
  machine_type    = "HIO10G"
  available_zone  = "ap-guangzhou-6"
  vpc_id          = "vpc-i5yyodl9"
  subnet_id       = "subnet-hhi88a58"
  project_id      = 0
  password        = "Password@2026"
  cpu             = 2
  security_groups = ["sg-8gbd3tj9", "sg-2g6p85pr"]
}
```

Or

```hcl
resource "tencentcloud_mongodb_instance" "example" {
  instance_name  = "tf-example"
  memory         = 4
  volume         = 100
  engine_version = "MONGO_40_WT"
  machine_type   = "HIO10G"
  available_zone = "ap-guangzhou-6"
  availability_zone_list = [
    "ap-guangzhou-6",
    "ap-guangzhou-3",
    "ap-guangzhou-4",
  ]
  hidden_zone     = "ap-guangzhou-4"
  vpc_id          = "vpc-i5yyodl9"
  subnet_id       = "subnet-hhi88a58"
  project_id      = 0
  password        = "Password@2026"
  security_groups = ["sg-8gbd3tj9", "sg-2g6p85pr"]
}
```

Create instance with auto encryption

```hcl
resource "tencentcloud_mongodb_instance" "example" {
  instance_name         = "tf-example"
  cpu                   = 2
  memory                = 4
  volume                = 100
  engine_version        = "MONGO_80_WT"
  machine_type          = "GE.LD.T1"
  available_zone        = "ap-guangzhou-6"
  vpc_id                = "vpc-i5yyodl9"
  subnet_id             = "subnet-hhi88a58"
  project_id            = 0
  password              = "Password@2026"
  data_encryption       = "TDE"
  encryption_key_source = "auto"
  security_groups       = ["sg-8gbd3tj9", "sg-2g6p85pr"]
}
```

Create instance with custom encryption

```hcl
resource "tencentcloud_mongodb_instance" "example" {
  instance_name         = "tf-example"
  cpu                   = 2
  memory                = 4
  volume                = 100
  engine_version        = "MONGO_80_WT"
  machine_type          = "GE.LD.T1"
  available_zone        = "ap-guangzhou-6"
  vpc_id                = "vpc-i5yyodl9"
  subnet_id             = "subnet-hhi88a58"
  project_id            = 0
  password              = "Password@2026"
  data_encryption       = "TDE"
  encryption_key_source = "manual"
  key_id                = "kms-alias"
  kms_region            = "ap-guangzhou"
  security_groups       = ["sg-8gbd3tj9", "sg-2g6p85pr"]
}
```

Import

Mongodb instance can be imported using the id, e.g.

```
terraform import tencentcloud_mongodb_instance.example cmgo-41s6jwy4
```