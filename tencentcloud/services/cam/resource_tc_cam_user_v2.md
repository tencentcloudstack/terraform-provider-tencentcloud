Provides a resource to manage a CAM sub-user using the terraform-plugin-framework implementation.

This is the framework-based counterpart of `tencentcloud_cam_user`. It additionally supports `password_wo`, a write-only password whose value is never persisted in Terraform plan or state, so it can be fed straight from a secret manager without leaking into `terraform.tfstate`, the `password_wo_version` rotation counter that pushes a new `password_wo` value to CAM, and `pgp_key` / `encrypted_secret_key` / `key_fingerprint`, which encrypt the create-time `secret_key`.

-> **Note:** `password_wo` requires Terraform CLI 1.11 or later. Configurations that do not set `password_wo` are unaffected and keep working on older CLI versions.

-> **Note:** `secret_id` and `secret_key` are only returned by the `AddUser` API at creation time; `GetUser` never returns them again. They are therefore still stored in state (marked sensitive) — Terraform's write-only semantics apply to inputs, not to outputs. To keep the plaintext key out of state, set `pgp_key` and consume `encrypted_secret_key` instead, or set `use_api = false` and manage the key separately with `tencentcloud_cam_access_key`.

-> **Note:** A write-only value never produces a diff, so bumping `password_wo_version` is the supported way to push a new `password_wo` value to CAM. Setting `password_wo` for the first time does not require the counter.

-> **Note:** Exactly one of `password` and `password_wo` may be set. If neither is set and `console_login` is true, CAM generates a random password, which is then stored in `password` (marked sensitive).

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

Write-only password fed from an external secret manager

```hcl
resource "tencentcloud_cam_user_v2" "wo" {
  name          = "tf-example-wo"
  console_login = true
  use_api       = true
  password_wo   = var.cam_user_password
}
```

Rotating the write-only password

```hcl
resource "tencentcloud_cam_user_v2" "rotate" {
  name                = "tf-example-rotate"
  console_login       = true
  password_wo         = var.cam_user_password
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

-> **Note:** `password`, `password_wo`, `secret_id`, `secret_key`, `encrypted_secret_key` and `key_fingerprint` cannot be recovered by import, because the read API never returns them.
