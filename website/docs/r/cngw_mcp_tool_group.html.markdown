---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_mcp_tool_group"
sidebar_current: "docs-tencentcloud-resource-cngw_mcp_tool_group"
description: |-
  Provides a resource to manage a CNGW MCP tool group.
---

# tencentcloud_cngw_mcp_tool_group

Provides a resource to manage a CNGW MCP tool group.

## Example Usage

```hcl
resource "tencentcloud_cngw_mcp_tool_group" "example" {
  gateway_id        = "gateway-lgx7bdt1"
  name              = "tf-example-mcp-tool-group"
  display_name      = "tf-example-mcp-tool-group"
  conflict_strategy = "AutoPrefix"
  description       = "created by terraform"
  tool_count_limit  = 100
}
```

## Argument Reference

The following arguments are supported:

* `display_name` - (Required, String) Display name of the MCP tool group.
* `gateway_id` - (Required, String) Gateway instance ID.
* `name` - (Required, String) MCP tool group name.
* `conflict_strategy` - (Optional, String) Tool name conflict handling strategy. Valid values: `AutoPrefix`: automatically add the MCP name as a prefix when a tool with the same name already exists in the group; `Reject`: tools with duplicate names are not allowed.
* `description` - (Optional, String) Description of the MCP tool group.
* `tool_count_limit` - (Optional, Int) Maximum number of tools allowed in the MCP tool group. Value range: [1, 100].

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `group_id` - ID of the MCP Tool group.
* `id` - ID of the resource, in the format of `<GatewayId>#<GroupId>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=CreateCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)
  - [DescribeCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)
* Update:
  - [DescribeCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)
  - [ModifyCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)
* Delete: [DeleteCloudNativeAPIGatewayMCPToolGroup](https://www.tencentcloud.com/search/?wd=DeleteCloudNativeAPIGatewayMCPToolGroup&type=document&lang=en)

## Import

CNGW MCP tool group can be imported using the composite id `gateway_id#group_id`, e.g.

```
terraform import tencentcloud_cngw_mcp_tool_group.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```

