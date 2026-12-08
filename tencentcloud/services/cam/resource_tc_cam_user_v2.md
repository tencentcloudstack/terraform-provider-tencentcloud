Provides a resource to manage a CAM sub-user using the terraform-plugin-framework implementation.

This is the framework-based counterpart of `tencentcloud_cam_user`. It additionally supports `password_wo`, a write-only password whose value is never persisted in Terraform plan or state, together with `password_wo_version` as its rotation trigger.

Example Usage

Basic sub-user

```hcl
resource "tencentcloud_cam_user_v2" "example" {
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
resource "tencentcloud_cam_user_v2" "wo" {
  name          = "tf-example-wo"
  console_login = true
  use_api       = true
  password_wo   = "Password@1234"
}
```

Rotating the write-only password

```hcl
resource "tencentcloud_cam_user_v2" "rotate" {
  name                = "tf-example-rotate"
  console_login       = true
  password_wo         = "Password@1234"
  password_wo_version = 2
}
```

Encrypted secret key

```hcl
resource "tencentcloud_cam_user_v2" "encrypted" {
  name    = "tf-example-encrypted"
  use_api = true
  pgp_key = "keybase:some_person_that_exists"
}

output "encrypted_secret_key" {
  value = tencentcloud_cam_user_v2.encrypted.encrypted_secret_key
}
```

Import

CAM user can be imported using the id, e.g.

```
terraform import tencentcloud_cam_user_v2.example tf-example
```
