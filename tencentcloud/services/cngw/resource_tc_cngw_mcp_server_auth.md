Provides a resource to manage the authentication configuration of a CNGW MCP server. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerAuth API, read calls DescribeCloudNativeAPIGatewayMCPServerAuth. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.

Example Usage

```hcl
resource "tencentcloud_cngw_mcp_server_auth" "example" {
  gateway_id = "gateway-12345"
  server_id  = "server-12345"
  auth_type  = "ApiKey"

  jwt_auth_config = {
    header_names       = ["Authorization"]
    key_claim_name     = "sub"
    claims_to_verify   = ["exp", "nbf"]
    maximum_expiration = 3600
    secret_is_base64   = false
    run_on_pre_flight  = false
  }

  oidc_auth_config = {
    audience                           = "mcp-server"
    bearer_only                        = true
    scopes                             = ["openid"]
    consumer_claim                     = "sub"
    realm                              = "example"
    timeout                            = 30
    token_endpoint_auth_method         = "client_secret_post"
    introspection_endpoint             = "https://idp.example.com/introspect"
    introspection_endpoint_auth_method = "client_secret_basic"
    issuer_url                         = "https://idp.example.com"
    client_id                          = "mcp-client"
    client_secret                      = "fake-client-secret"
  }
}
```

Import

Cngw mcp server auth can be imported using the composite id gateway_id#server_id, e.g.

```
terraform import tencentcloud_cngw_mcp_server_auth.example gateway-12345#server-12345
```
