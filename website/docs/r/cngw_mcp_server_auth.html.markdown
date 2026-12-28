---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_mcp_server_auth"
sidebar_current: "docs-tencentcloud-resource-cngw_mcp_server_auth"
description: |-
  Provides a resource to manage the authentication configuration of a CNGW MCP server. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerAuth API, read calls DescribeCloudNativeAPIGatewayMCPServerAuth. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.
---

# tencentcloud_cngw_mcp_server_auth

Provides a resource to manage the authentication configuration of a CNGW MCP server. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerAuth API, read calls DescribeCloudNativeAPIGatewayMCPServerAuth. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `auth_type` - (Required, String) Authentication type. Valid values: None: No authentication.; ApiKey: API Key authentication.
* `gateway_id` - (Required, String) Gateway instance ID.
* `server_id` - (Required, String) MCP service ID.
* `jwt_auth_config` - (Optional, Object) JWT authentication configuration.
* `oauth_auth_config` - (Optional, Object) OAuth authentication configuration.
* `oidc_auth_config` - (Optional, Object) OIDC authentication configuration.

The `jwt_auth_config` object supports the following:

* `claims_to_verify` - (Optional, Set) Standard consumer validation. Enumeration values: exp: exp; nbf: nbf.
* `cookie_names` - (Optional, Set) List of signed cookie names.
* `header_names` - (Optional, Set) List of signed header names.
* `key_claim_name` - (Optional, String) Consumer identifier.
* `maximum_expiration` - (Optional, Int) Maximum validity period.
* `run_on_pre_flight` - (Optional, Bool) CORS preflight verification.
* `secret_is_base64` - (Optional, Bool) Whether Base64 encoding is used.
* `uri_param_names` - (Optional, Set) List of signed URL parameter names.

The `oauth_auth_config` object supports the following:

* `header_names` - (Optional, Set) Header name for obtaining the token.
* `mandatory_scope` - (Optional, Bool) Indicates whether to forcibly determine the authorization scope.
* `scopes` - (Optional, Set) Authorization scope.
* `token_expiration` - (Optional, Int) Expiration time.

The `oidc_auth_config` object supports the following:

* `audience` - (Optional, String) Target audience.
* `bearer_only` - (Optional, Bool) Whether it is BearerOnly. Currently, it can only be true.
* `client_id` - (Optional, String) Client ID.
* `client_secret` - (Optional, String) Client secret.
* `consumer_claim` - (Optional, String) Consumer identifier.
* `introspection_endpoint_auth_method` - (Optional, String) Token introspection endpoint authentication method. Valid values: client_secret_basic: client_secret_basic; client_secret_post: client_secret_post.
* `introspection_endpoint` - (Optional, String) Token introspection endpoint.
* `issuer_url` - (Optional, String) Issuer URL.
* `realm` - (Optional, String) Authentication realm.
* `scopes` - (Optional, Set) Authorization scope.
* `timeout` - (Optional, Int) Timeout period.
* `token_endpoint_auth_method` - (Optional, String) Token endpoint authentication method. Valid values: client_secret_post: client_secret_post; client_secret_basic: client_secret_basic; private_key_jwt: private_key_jwt.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the MCP server authentication configuration, in the format of `<GatewayId>#<ServerId>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeCloudNativeAPIGatewayMCPServerAuth](https://www.tencentcloud.com/document/api/1310/87428)
  - [ModifyCloudNativeAPIGatewayMCPServerAuth](https://www.tencentcloud.com/document/api/1310/87415)
* Read: [DescribeCloudNativeAPIGatewayMCPServerAuth](https://www.tencentcloud.com/document/api/1310/87428)
* Update:
  - [DescribeCloudNativeAPIGatewayMCPServerAuth](https://www.tencentcloud.com/document/api/1310/87428)
  - [ModifyCloudNativeAPIGatewayMCPServerAuth](https://www.tencentcloud.com/document/api/1310/87415)

## Import

Cngw mcp server auth can be imported using the composite id gateway_id#server_id, e.g.

```
terraform import tencentcloud_cngw_mcp_server_auth.example gateway-12345#server-12345
```

