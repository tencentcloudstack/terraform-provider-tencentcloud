Provides a CAM sub-user resource that supports the write-only `password_wo` attribute.

~> **NOTE:** `password_wo` is never persisted in the Terraform plan or state; `password_wo_version` acts as its rotation trigger, so it must be set alongside `password_wo` and be at least 1. Removing both arguments stops Terraform from managing the password; switching back to `password` is also supported.

~> **NOTE:** A resource imported with `terraform import` has no recorded `password_wo_version`, so setting it after an import pushes the password in that same apply. If that password equals the one already on the account, CAM rejects the change because of the account password reuse rule.

Example Usage

Basic sub-user

```hcl
resource "tencentcloud_cam_user_wo" "example" {
  name                = "tf-example"
  remark              = "Remark."
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "189********"
  email               = "example@qq.com"
  country_code        = "86"
  force_delete        = true
  tags = {
    createBy = "Terraform"
  }
}
```

Write-only password

```hcl
resource "tencentcloud_cam_user_wo" "wo" {
  name                = "tf-example-wo"
  console_login       = true
  use_api             = true
  password_wo         = "Password@1234"
  password_wo_version = 1
}
```

Rotating the write-only password

```hcl
resource "tencentcloud_cam_user_wo" "rotate" {
  name                = "tf-example-rotate"
  console_login       = true
  password_wo         = "Password@1234"
  password_wo_version = 2
}
```

Encrypted secret key

```hcl
resource "tencentcloud_cam_user_wo" "encrypted" {
  name    = "tf-example-encrypted"
  use_api = true
  pgp_key = "keybase:some_person_that_exists"
}

output "encrypted_secret_key" {
  value = tencentcloud_cam_user_wo.encrypted.encrypted_secret_key
}
```

Import

CAM user can be imported using the id, e.g.

```
terraform import tencentcloud_cam_user_wo.example tf-example
```
