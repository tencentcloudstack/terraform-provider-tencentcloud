---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_consumer_group_auth_attachment"
sidebar_current: "docs-tencentcloud-resource-cngw_consumer_group_auth_attachment"
description: |-
  Provides a resource to attach a CNGW consumer group authorization to a gateway resource.
---

# tencentcloud_cngw_consumer_group_auth_attachment

Provides a resource to attach a CNGW consumer group authorization to a gateway resource.

## Example Usage

```hcl
resource "tencentcloud_cngw_consumer_group_auth_attachment" "example" {
  gateway_id        = "gateway-lgx7bdt1"
  resource_type     = "ModelAPI"
  resource_id       = "model-api-12345"
  consumer_group_id = "cg-12345"
}
```

## Argument Reference

The following arguments are supported:

* `consumer_group_id` - (Required, String) Group id.
* `gateway_id` - (Required, String) Gateway instance id.
* `resource_id` - (Required, String) ID of the corresponding resource.; When ResourceType=ModelAPI, it is the model API ID.; When ResourceType=MCPServer, it is the MCP Server ID.
* `resource_type` - (Required, String) Resource type. Enumeration values: ModelAPI: model API.
* `model_scopes` - (Optional, List) Available scope of the AI gateway model.

The `model_scopes` object supports the following:

* `allow_list` - (Optional, List) List of models allowed to access. Set this parameter when ScopeType=ALLOWLIST.
* `allowed_models` - (Optional, List) List of models and providers allowed to access. If set, this list is used as the model scope.
* `mag_refs` - (Optional, List) Model access group. Set this parameter when ScopeType=MAG.
* `model_time_windows` - (Optional, List) Time window for each model and provider combination within the ALLOWLIST scope.
* `scope_type` - (Optional, String) Scope type. Enumeration values: ALL: Allow all access; ALLOWLIST: List of models allowed to access; MAG: Model access group.
* `time_window` - (Optional, Object) Unified time window for the ALL or MAG scope. This parameter is mutually exclusive with ModelTimeWindows.

The `allowed_models` object of `model_scopes` supports the following:

* `model` - (Optional, String) Model name.
* `provider` - (Optional, String) Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.

The `model_time_windows` object of `model_scopes` supports the following:

* `enabled` - (Optional, Bool) Whether to enable the time window. false indicates that the time is not limited.
* `model` - (Optional, String) Model name.
* `provider` - (Optional, String) Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.
* `rules` - (Optional, List) Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.

The `rules` object of `model_time_windows` supports the following:

* `current_hit` - (Optional, Bool) Read-only. Indicates whether the current time in the gateway time zone matches the rule. This field is ignored when passed in a request.
* `end_time` - (Optional, String) Rule end time, in the format of HH:mm.
* `name` - (Optional, String) Time window rule name.
* `priority` - (Optional, Int) Time window rule priority. If not specified, the default value 100 is used.
* `start_time` - (Optional, String) Rule start time, in the format of HH:mm.
* `weekdays` - (Optional, List) List of days when the rule takes effect. 1 indicates Monday and 7 indicates Sunday.

The `time_window` object of `model_scopes` supports the following:

* `enabled` - (Optional, Bool) Whether to enable the time window. false indicates that the time is not limited.
* `rules` - (Optional, List) Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.

The `rules` object of `time_window` supports the following:

* `current_hit` - (Optional, Bool) Read-only. Indicates whether the current time in the gateway time zone matches the rule. This field is ignored when passed in a request.
* `end_time` - (Optional, String) Rule end time, in the format of HH:mm.
* `name` - (Optional, String) Time window rule name.
* `priority` - (Optional, Int) Time window rule priority. If not specified, the default value 100 is used.
* `start_time` - (Optional, String) Rule start time, in the format of HH:mm.
* `weekdays` - (Optional, List) List of days when the rule takes effect. 1 indicates Monday and 7 indicates Sunday.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, in the format of `<GatewayId>#<ResourceType>#<ResourceId>#<ConsumerGroupId>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddCloudNativeAPIGatewayConsumerGroupAuth](https://www.tencentcloud.com/document/api/1310/87483)
  - [DescribeCloudNativeAPIGatewayConsumerGroupList](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayConsumerGroupList&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGatewayConsumerGroupList](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayConsumerGroupList&type=document&lang=en)
* Delete: [RemoveCloudNativeAPIGatewayConsumerGroupAuth](https://www.tencentcloud.com/document/api/1310/87473)

## Import

Cngw consumer group auth attachment can be imported using the composite id gateway_id#resource_type#resource_id#consumer_group_id, e.g.

```
terraform import tencentcloud_cngw_consumer_group_auth_attachment.example gateway-lgx7bdt1#ModelAPI#model-api-12345#cg-12345
```

