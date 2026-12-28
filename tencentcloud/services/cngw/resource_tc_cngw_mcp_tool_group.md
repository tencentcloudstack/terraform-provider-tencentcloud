Provides a resource to manage a CNGW MCP tool group.

Example Usage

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

Import

CNGW MCP tool group can be imported using the composite id `gateway_id#group_id`, e.g.

```
terraform import tencentcloud_cngw_mcp_tool_group.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```
