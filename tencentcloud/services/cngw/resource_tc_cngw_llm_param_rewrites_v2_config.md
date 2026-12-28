Provides a resource to manage the CNGW LLM parameter rewrites V2 configuration of a gateway resource. Create and update both call the ModifyCloudNativeAPIGatewayLLMParamRewritesV2 API, read calls DescribeCloudNativeAPIGatewayLLMParamRewritesV2. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its parent resource.

Example Usage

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

Import

CNGW LLM parameter rewrites V2 configuration can be imported using the composite id gateway_id#resource_type#resource_id, e.g.

```
terraform import tencentcloud_cngw_llm_param_rewrites_v2_config.example gateway-lgx7bdt1#ModelAPI#a527bbe6fac844268f316d100ea9e609
```
