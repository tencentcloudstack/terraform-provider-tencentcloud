---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_llm_param_rewrites_v2_config"
sidebar_current: "docs-tencentcloud-resource-cngw_llm_param_rewrites_v2_config"
description: |-
  Provides a resource to manage the CNGW LLM parameter rewrites V2 configuration of a gateway resource. Create and update both call the ModifyCloudNativeAPIGatewayLLMParamRewritesV2 API, read calls DescribeCloudNativeAPIGatewayLLMParamRewritesV2. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its parent resource.
---

# tencentcloud_cngw_llm_param_rewrites_v2_config

Provides a resource to manage the CNGW LLM parameter rewrites V2 configuration of a gateway resource. Create and update both call the ModifyCloudNativeAPIGatewayLLMParamRewritesV2 API, read calls DescribeCloudNativeAPIGatewayLLMParamRewritesV2. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its parent resource.

## Example Usage

```hcl
resource "tencentcloud_cngw_llm_param_rewrites_v2_config" "example" {
  gateway_id    = "gateway-lgx7bdt1"
  resource_type = "ModelAPI"
  resource_id   = "a527bbe6fac844268f316d100ea9e609"
  config = {
    schema  = "v2"
    enabled = true
    request_rules = [
      {
        id       = "rule-1"
        location = "req-body"
        conditions = [
          {
            location   = "req-body"
            key        = "stream"
            operator   = "eq"
            value_type = "boolean"
            value      = "false"
          },
        ]
        actions = [
          {
            operate = "set"
            key     = "model"
            type    = "string"
            value   = "\"deepseek-chat\""
          },
        ]
      },
    ]
  }
}
```

## Argument Reference

The following arguments are supported:

* `config` - (Required, Object) Parameter rewrite configuration.
* `gateway_id` - (Required, String) Gateway ID.
* `resource_id` - (Required, String) Resource ID.
* `resource_type` - (Required, String) Resource type. Valid values: ModelAPI: model API.

The `config` object supports the following:

* `enabled` - (Optional, Bool) Whether to enable parameter rewriting. true means enabled, false means disabled. Saved rules do not take effect after it is disabled.
* `legacy` - (Optional, Bool) Whether it comes from the legacy structure. true means the configuration or action is converted from the legacy structure, with type unset, and can be written back in the legacy structure. It does not change how add and set are executed. false means the caller submits ordered rules directly.
* `request_rules` - (Optional, List) Request-stage rule list. Up to 32 rules. Rule locations only allow req-body or req-query.
* `response_rules` - (Optional, List) Response-stage rule list. Up to 32 rules. Rule locations only allow resp-body. A non-empty array is rewritten element by element, an empty array stays empty, and an empty object can have sub-fields written.
* `schema` - (Optional, String) Rule format. Valid value: v2.

The `request_rules` object of `config` supports the following:

* `actions` - (Optional, List) Action list. Executed in array order, and a later action can see the writes of an earlier action.
* `conditions` - (Optional, List) Match condition list. Up to 5 conditions, and all must be satisfied to execute. Conditions are evaluated on the original content before rewriting.
* `id` - (Optional, String) Rule ID.
* `location` - (Optional, String) Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.

The `actions` object of `request_rules` supports the following:

* `key` - (Optional, String) Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.
* `legacy` - (Optional, Bool) Whether it comes from the legacy structure. true means the configuration or action is converted from the legacy structure, with type unset, and can be written back in the legacy structure. It does not change how add and set are executed. false means the caller submits ordered rules directly.
* `new_key` - (Optional, String) Parameter path after renaming. Up to 128 characters. Required only when the action is rename; it cannot be the same as the original path, and the two paths cannot be parent and child of each other. Do not pass for other actions.
* `operate` - (Optional, String) Action. Valid values: add: write only when the target does not exist; set: overwrite the existing value, or create it if it does not exist; remove: delete; rename: rename. Same as the legacy API. In the legacy structure, rename is only supported for the response body, and the new path is written in Value. For ordered rules, rename writes the new path in NewKey; do not pass Type or Value.
* `type` - (Optional, String) Parameter type. Valid values: string: string; number: number; boolean: boolean; json: object or array; unset: used only for compatible actions where Legacy is true. Required for add and set. Do not pass for remove and rename. Query parameters only allow string.
* `value` - (Optional, String) Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.

The `conditions` object of `request_rules` supports the following:

* `key` - (Optional, String) Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.
* `location` - (Optional, String) Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.
* `operator` - (Optional, String) Comparison method. Valid values: eq: equal; ne: not equal; exists: field exists; absent: field does not exist. Equal and not equal require Value. Do not pass Value for exists and absent.
* `value_type` - (Optional, String) Condition value type. Valid values: string, number, boolean, json. When not specified for equal and not equal, it is treated as string.
* `value` - (Optional, String) Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.

The `response_rules` object of `config` supports the following:

* `actions` - (Optional, List) Action list. Executed in array order, and a later action can see the writes of an earlier action.
* `conditions` - (Optional, List) Match condition list. Up to 5 conditions, and all must be satisfied to execute. Conditions are evaluated on the original content before rewriting.
* `id` - (Optional, String) Rule ID.
* `location` - (Optional, String) Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.

The `actions` object of `response_rules` supports the following:

* `key` - (Optional, String) Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.
* `legacy` - (Optional, Bool) Whether it comes from the legacy structure. true means the configuration or action is converted from the legacy structure, with type unset, and can be written back in the legacy structure. It does not change how add and set are executed. false means the caller submits ordered rules directly.
* `new_key` - (Optional, String) Parameter path after renaming. Up to 128 characters. Required only when the action is rename; it cannot be the same as the original path, and the two paths cannot be parent and child of each other. Do not pass for other actions.
* `operate` - (Optional, String) Action. Valid values: add: write only when the target does not exist; set: overwrite the existing value, or create it if it does not exist; remove: delete; rename: rename. Same as the legacy API. In the legacy structure, rename is only supported for the response body, and the new path is written in Value. For ordered rules, rename writes the new path in NewKey; do not pass Type or Value.
* `type` - (Optional, String) Parameter type. Valid values: string: string; number: number; boolean: boolean; json: object or array; unset: used only for compatible actions where Legacy is true. Required for add and set. Do not pass for remove and rename. Query parameters only allow string.
* `value` - (Optional, String) Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.

The `conditions` object of `response_rules` supports the following:

* `key` - (Optional, String) Parameter path. Up to 128 characters. An unescaped dot indicates hierarchy, and a backslash plus dot indicates a dot in the key name. Array subscripts are not supported. In the legacy structure, a request body has at most 1 unescaped dot, and a response body has at most 2. An ordered rule path has at most 5 segments. Query parameters cannot be hierarchical and only allow letters, digits, underscores and hyphens.
* `location` - (Optional, String) Location. Rule values: req-body: request body, req-query: request query, resp-body: response body. Conditions can also use req-header and resp-header. Request-stage rules can only use request-side locations, and response-stage rules can only use response-side locations. Header key names are case-insensitive.
* `operator` - (Optional, String) Comparison method. Valid values: eq: equal; ne: not equal; exists: field exists; absent: field does not exist. Equal and not equal require Value. Do not pass Value for exists and absent.
* `value_type` - (Optional, String) Condition value type. Valid values: string, number, boolean, json. When not specified for equal and not equal, it is treated as string.
* `value` - (Optional, String) Parameter value. Written in JSON, with length not exceeding 4096 bytes. Strings, numbers, booleans, objects or arrays are written directly as JSON values. Required for equal and not equal; do not pass for exists, absent or remove. When renaming in the legacy structure, this field is the new parameter path string. For ordered rule renaming, use NewKey and do not pass this field.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the CNGW LLM parameter rewrites V2 configuration, in the format of gateway_id#resource_type#resource_id.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeCloudNativeAPIGatewayLLMParamRewritesV2](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayLLMParamRewritesV2&type=document&lang=en)
  - [ModifyCloudNativeAPIGatewayLLMParamRewritesV2](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGatewayLLMParamRewritesV2&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGatewayLLMParamRewritesV2](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayLLMParamRewritesV2&type=document&lang=en)
* Update:
  - [DescribeCloudNativeAPIGatewayLLMParamRewritesV2](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayLLMParamRewritesV2&type=document&lang=en)
  - [ModifyCloudNativeAPIGatewayLLMParamRewritesV2](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGatewayLLMParamRewritesV2&type=document&lang=en)

## Import

CNGW LLM parameter rewrites V2 configuration can be imported using the composite id gateway_id#resource_type#resource_id, e.g.

```
terraform import tencentcloud_cngw_llm_param_rewrites_v2_config.example gateway-lgx7bdt1#ModelAPI#a527bbe6fac844268f316d100ea9e609
```

