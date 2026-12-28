---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_mcp_tool_group_tool_attachment"
sidebar_current: "docs-tencentcloud-resource-cngw_mcp_tool_group_tool_attachment"
description: |-
  Provides a resource to manage an MCP Tool group tool attachment of CNGW.
---

# tencentcloud_cngw_mcp_tool_group_tool_attachment

Provides a resource to manage an MCP Tool group tool attachment of CNGW.

## Example Usage

```hcl
resource "tencentcloud_cngw_mcp_tool_group_tool_attachment" "example" {
  gateway_id = "gateway-12345678"
  group_id   = "group-12345678"
  tool_id    = "tool-12345678"
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) Gateway instance ID.
* `group_id` - (Required, String) MCP Tool group ID.
* `tool_id` - (Required, String) MCP Tool ID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, formatted as `gateway_id#group_id#tool_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddCloudNativeAPIGatewayToolsToMCPToolGroup](https://www.tencentcloud.com/search/?wd=AddCloudNativeAPIGatewayToolsToMCPToolGroup&type=document&lang=en)
  - [DescribeCloudNativeAPIGatewayMCPToolGroupToolList](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayMCPToolGroupToolList&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGatewayMCPToolGroupToolList](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayMCPToolGroupToolList&type=document&lang=en)
* Delete: [RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup](https://www.tencentcloud.com/search/?wd=RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup&type=document&lang=en)

## Import

Cngw mcp tool group tool attachment can be imported using the composite id gateway_id#group_id#tool_id, e.g.

```
terraform import tencentcloud_cngw_mcp_tool_group_tool_attachment.example gateway-12345678#group-12345678#tool-12345678
```

