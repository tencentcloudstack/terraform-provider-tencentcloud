---
subcategory: "TokenHub(tokenhub)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tokenhub_api_key"
sidebar_current: "docs-tencentcloud-resource-tokenhub_api_key"
description: |-
  Provides a resource to manage a TokenHub API key.
---

# tencentcloud_tokenhub_api_key

Provides a resource to manage a TokenHub API key.

## Example Usage

```hcl
resource "tencentcloud_tokenhub_api_key" "example" {
  api_key_name = "tf-example-api-key"
  platform     = "maas"
  bind_type    = "model_custom_endpoint_custom"
  bindings = [
    {
      resource_id   = "endpoint-12345"
      resource_type = "endpoint"
    },
  ]
  ip_whitelist = ["10.0.0.1", "10.0.0.0/24"]
  quotas = [
    {
      cycle_unit      = "d"
      cycle_credits   = "1000000"
      month_start_day = 1
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `api_key_name` - (Required, String) API key name. Maximum 128 characters. If it is not specified, the name is not modified.
* `bind_type` - (Required, String) Binding type. Valid values: `all` (all models and endpoints), `model_custom_endpoint_custom` (custom model + custom endpoint).
* `platform` - (Required, String) Platform type. Valid value: `maas`.
* `bindings` - (Optional, Set) Resource binding list (models and endpoints mixed). Each entry must specify `resource_type` explicitly. It is not required when `bind_type` is `all`; it is required when `bind_type` is `model_custom_endpoint_custom`.
* `ip_whitelist` - (Optional, Set) IP whitelist list. IPv4 (e.g. `1.2.3.4`) and CIDR (e.g. `10.0.0.0/24`) formats are supported; IPv6 is not supported yet. A maximum of 50 entries is allowed, and duplicates are not supported. If it is not specified or an empty array is passed, IPs are not restricted.
* `quotas` - (Optional, Set) Token quota configuration with multiple dimensions. It is optional; if it is not specified, the quota is not enabled.
* `remark` - (Optional, String) Remark information.
* `status` - (Optional, String) Initial status. Valid values: `enable` (enabled), `disable` (disabled). If it is not specified, the default value is `enable`.

The `bindings` object supports the following:

* `resource_id` - (Required, String) Resource ID (model ID or service ID).
* `resource_type` - (Required, String) Resource type. Valid values: `endpoint` (inference service), `model` (model). Binding an `endpoint` is recommended; binding a `model` is going offline. API keys that already bound a model can still be used, but the console will not display the model binding list.

The `quotas` object supports the following:

* `cycle_credits` - (Required, String) Total quota of the current cycle of this dimension (number of tokens). It cannot be greater than 10 trillion. A string is used to avoid precision loss of large numbers.
* `cycle_unit` - (Required, String) Quota cycle. Valid values: `d` (daily), `m` (monthly), `lifetime` (total quota, never reset).
* `month_start_day` - (Optional, Int) Start day of the monthly quota. It is optional when `cycle_unit` is `m`, ranging from 1 to 31, and defaults to 1. For a month with fewer days (e.g. February), the last day of that month is used automatically.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the API key, in the format of `<ApiKeyId>#<Platform>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateApiKey](https://www.tencentcloud.com/document/api/1300/81296)
  - [DescribeApiKey](https://www.tencentcloud.com/document/api/1300/81370)
* Read: [DescribeApiKey](https://www.tencentcloud.com/document/api/1300/81370)
* Update:
  - [DescribeApiKey](https://www.tencentcloud.com/document/api/1300/81370)
  - [ModifyApiKeyBindings](https://www.tencentcloud.com/search/?wd=ModifyApiKeyBindings&type=document&lang=en)
  - [ModifyApiKeyInfo](https://www.tencentcloud.com/document/api/1300/81294)
  - [ModifyApiKeyStatus](https://www.tencentcloud.com/document/api/1300/81293)
  - [Send](https://www.tencentcloud.com/search/?wd=Send&type=document&lang=en)
* Delete: [DeleteApiKey](https://www.tencentcloud.com/document/api/1300/81295)

## Import

TokenHub API key can be imported using the composite id `<ApiKeyId>#<Platform>`, e.g.

```
terraform import tencentcloud_tokenhub_api_key.example api-key-12345#maas
```

