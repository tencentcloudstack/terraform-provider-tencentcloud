Provides a resource to create a IOA company directory config.

Example Usage

```hcl
resource "tencentcloud_ioa_company_directory_config" "example" {
  type                = "WeCom"
  name                = "tf-example"
  config              = "encrypted-hex-config-data"
  sync_enable         = true
  sync_policy         = "daily"
  sync_policy_params  = jsonencode({ "hour" = 2 })
  create_auth_config  = true
  display_on_login_page = true
  description         = "tf example description"
  scene               = "API"

  name_i18n {
    lang  = "zh-CN"
    value = "示例目录"
  }

  name_i18n {
    lang  = "en-US"
    value = "Example Directory"
  }
}
```

Encrypting the `config` Value with SM2

`config` must be the directory configuration JSON encrypted with your SM2 public key and then hex encoded; The example below encrypts it at plan time through the `hashicorp/external` data source, which invokes `resource_tc_ioa_company_directory_config_sm2_encrypt.sh`. That helper script ships next to this document in the provider source tree: copy it into your module (the snippet expects `${path.module}/resource_tc_ioa_company_directory_config_sm2_encrypt.sh`) or point `program` at its path.

```hcl
terraform {
  required_version = ">= 1.0.0"
  required_providers {
    external = {
      source  = "hashicorp/external"
      version = "~> 2.3"
    }
  }
}

variable "sm2_public_key" {
  type        = string
  description = "SM2 public key (130 hex chars starting with 04; 128 chars without the 04 prefix are also accepted)"
  default     = "042fbf158236812bf9a2d715c3f5fa0c905ebb7ef11ebe4172f867a5fc4031334694bfc565df10d1da329fef508fc9d8e265db7aea0fab4c73770b74a46e506791"
}

variable "secret_text" {
  type        = string
  description = "Plaintext to encrypt"
  sensitive   = true
}

variable "add_04_prefix" {
  type        = bool
  description = "Whether to prepend the 04 prefix to the ciphertext hex (c1c3c2 format only)"
  default     = false
}

variable "output_format" {
  type        = string
  description = "Ciphertext format: c1c3c2 (raw hex, flat layout) or asn1 (DER SM2CipherText hex; verified compatible with @tencent/tencentsm >= 3.x and Go tjfoc/gmsm DecryptAsn1)"
  default     = "asn1"

  validation {
    condition     = contains(["c1c3c2", "asn1"], var.output_format)
    error_message = "output_format must be either c1c3c2 or asn1."
  }
}

data "external" "sm2_encrypt" {
  # Invoke the external script sm2_encrypt.sh to perform SM2 encryption
  program = ["bash", "${path.module}/resource_tc_ioa_company_directory_config_sm2_encrypt.sh"]

  query = {
    public_key    = var.sm2_public_key
    plaintext     = var.secret_text
    add_04        = tostring(var.add_04_prefix)
    output_format = var.output_format
  }
}

output "sm2_ciphertext_hex" {
  description = "Hex string of the SM2-encrypted ciphertext"
  value       = data.external.sm2_encrypt.result["ciphertext_hex"]
  #   sensitive   = true
}
```

Usage notes:

* The script requires `jq`, `xxd` and an SM2-capable OpenSSL (`1.1.1` or `3.x`, non-FIPS build). Set `OPENSSL_BIN` when the binary is neither on `PATH` nor at `/usr/local/openssl3/bin/openssl`.
* `sm2_public_key` accepts 130 hex characters starting with `04`, or 128 hex characters (the `04` prefix is added automatically).
* `secret_text` is the plaintext configuration JSON (see the `config` argument reference), for example `{"azure_tenant_id":"...","client_id":"...","client_secret":"...","cloud_type":"Global","group_ids":"..."}`. Keep it out of version control, e.g. pass it via `TF_VAR_secret_text` or a git-ignored `*.tfvars`.
* `output_format` selects the ciphertext layout: `asn1` (default) is the DER-encoded SM2CipherText hex accepted by `@tencent/tencentsm` 3.x and the Go `tjfoc/gmsm`/`emmansun/gmsm` ASN.1 decoders; `c1c3c2` is the flat `C1||C3||C2` hex layout expected by legacy decoders.
* `add_04_prefix` only affects the `c1c3c2` output: set it to `true` when the decryptor (for example the `tjfoc/gmsm` raw `Decrypt`) expects the `04` prefix.
* `data.external.sm2_encrypt.result["ciphertext_hex"]` (also exported as `sm2_ciphertext_hex`) is the value to pass to `config`:

```hcl
resource "tencentcloud_ioa_company_directory_config" "example" {
  type                  = "MicrosoftEntraID"
  name                  = "tf-example-aad"
  config                = data.external.sm2_encrypt.result["ciphertext_hex"]
  sync_enable           = true
  sync_policy           = "daily"
  sync_policy_params    = jsonencode({ "hour" = 2 })
  create_auth_config    = true
  display_on_login_page = true
}
```

* SM2 encryption is randomized, so the same plaintext yields a different ciphertext on each run and `config` shows a diff on every plan. Add `lifecycle { ignore_changes = [config] }` when the configuration JSON stays unchanged, or feed `config` from a ciphertext computed once outside Terraform.

Import

IOA company directory config can be imported using the id, e.g.

```
terraform import tencentcloud_ioa_company_directory_config.example 2875393
```
