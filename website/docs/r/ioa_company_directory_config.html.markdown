---
subcategory: "Identity and Access Management Open APIs(IOA)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_ioa_company_directory_config"
sidebar_current: "docs-tencentcloud-resource-ioa_company_directory_config"
description: |-
  Provides a resource to create a IOA company directory config.
---

# tencentcloud_ioa_company_directory_config

Provides a resource to create a IOA company directory config.

## Example Usage

```hcl
resource "tencentcloud_ioa_company_directory_config" "example" {
  type                  = "WeCom"
  name                  = "tf-example"
  config                = "encrypted-hex-config-data"
  sync_enable           = true
  sync_policy           = "daily"
  sync_policy_params    = jsonencode({ "hour" = 2 })
  create_auth_config    = true
  display_on_login_page = true
  description           = "tf example description"
  scene                 = "API"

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

### at its path.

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

### :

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

## Argument Reference

The following arguments are supported:

* `config` - (Required, String) Configuration data encrypted by SM2 then Hex encoded. Example value: {"azure_tenant_id":"Directory (tenant) ID, required","client_id":"Application (client) ID, required","client_secret":"Client secret value, required","cloud_type":"Cloud version type, required; valid values are 'Global' for the international version and '21Vianet' for the China version","group_ids":"Add AAD Group IDs for synchronization"}.
* `create_auth_config` - (Required, Bool) Whether to synchronously create an auth source.
* `display_on_login_page` - (Required, Bool) Whether to display on the login page.
* `name` - (Required, String) Enterprise directory name.
* `sync_enable` - (Required, Bool) Whether scheduled sync is enabled.
* `sync_policy_params` - (Required, String) JSON string of sync strategy parameters.
* `sync_policy` - (Required, String) Scheduled sync strategy, enum: `4hours`, `daily`, `weekly`.
* `type` - (Required, String) Enterprise directory type, enum: `WeCom`, `Lark`, `DingTalk`, `MicrosoftEntraID`.
* `description` - (Optional, String) Directory description.
* `name_i18n` - (Optional, List) Multi-language names.
* `scene` - (Optional, String, ForceNew) Usage scene: API created, quick start, normal config. Create-only, not present in Describe output.

The `name_i18n` object supports the following:

* `lang` - (Required, String) Language enum, e.g. `zh-CN`, `en-US`.
* `value` - (Required, String) Localized name value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## API Reference

This resource interacts with the following TencentCloud APIs:

* Create: [CreateCompanyDirectoryConfig](https://www.tencentcloud.com/search/?wd=CreateCompanyDirectoryConfig&type=document&lang=en)
* Read: [DescribeCompanyDirectoryConfig](https://www.tencentcloud.com/search/?wd=DescribeCompanyDirectoryConfig&type=document&lang=en)
* Update: [ModifyCompanyDirectoryConfig](https://www.tencentcloud.com/search/?wd=ModifyCompanyDirectoryConfig&type=document&lang=en)
* Delete: [DeleteAccountGroup](https://www.tencentcloud.com/search/?wd=DeleteAccountGroup&type=document&lang=en)

## Import

IOA company directory config can be imported using the id, e.g.

```
terraform import tencentcloud_ioa_company_directory_config.example 2875393
```

