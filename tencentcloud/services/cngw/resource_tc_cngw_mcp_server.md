Provides a resource to manage a CNGW MCP server.

Example Usage

```hcl
resource "tencentcloud_cngw_mcp_server" "example" {
  gateway_id    = "gateway-lgx7bdt1"
  name          = "tf-example-mcp-server"
  display_name  = "tf-example-mcp-server"
  server_type   = "MCP"
  transport     = "StreamableHttp"
  upstream_type = "HostIP"
  description   = "created by terraform"
  timeout       = 30000
  retry_count   = 2

  upstream_info = {
    host = "upstream.example.com"
    port = 8080
  }

  session_config = {
    session_storage = "memory"
  }

  enable_health_check = true

  health_check = {
    health_check_type              = "HTTP"
    health_check_interval_second   = 10
    health_check_timeout           = 5
    health_check_fail_threshold    = 3
    health_check_recover_threshold = 2
    health_check_path              = "/healthz"
    health_check_method            = "GET"
    healthy_status_mode            = "default"
  }
}
```

Import

CNGW MCP server can be imported using the composite id `gateway_id#server_id`, e.g.

```
terraform import tencentcloud_cngw_mcp_server.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```
