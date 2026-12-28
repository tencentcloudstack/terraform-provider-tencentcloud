Provides a resource to manage an MCP Tool group tool attachment of CNGW.

Example Usage

```hcl
resource "tencentcloud_cngw_mcp_tool_group_tool_attachment" "example" {
  gateway_id = "gateway-12345678"
  group_id   = "group-12345678"
  tool_id    = "tool-12345678"
}
```

Import

Cngw mcp tool group tool attachment can be imported using the composite id gateway_id#group_id#tool_id, e.g.

```
terraform import tencentcloud_cngw_mcp_tool_group_tool_attachment.example gateway-12345678#group-12345678#tool-12345678
```
