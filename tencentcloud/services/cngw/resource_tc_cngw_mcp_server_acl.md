Provides a resource to manage the MCP server ACL configuration on a CNGW gateway. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerACL API, read calls DescribeCloudNativeAPIGatewayMCPServerACL. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.

Example Usage

```hcl
resource "tencentcloud_cngw_mcp_server_acl" "example" {
  gateway_id             = "gateway-lgx7bdt1"
  server_id              = "df9e26e5b6e948c9bccd8f2f1d2303bd"
  acl_type               = "Allow"
  acl_consumer_ids       = ["consumer-12345"]
  acl_consumer_group_ids = ["consumer-group-12345"]
}
```

Import

Cngw mcp server ACL can be imported using the composite id gateway_id#server_id, e.g.

```
terraform import tencentcloud_cngw_mcp_server_acl.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```
