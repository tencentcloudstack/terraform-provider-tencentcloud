---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_mcp_server"
sidebar_current: "docs-tencentcloud-resource-cngw_mcp_server"
description: |-
  Provides a resource to manage a CNGW MCP server.
---

# tencentcloud_cngw_mcp_server

Provides a resource to manage a CNGW MCP server.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `display_name` - (Required, String) Display name.
* `gateway_id` - (Required, String) Instance ID.
* `name` - (Required, String) Name.
* `server_type` - (Required, String) MCP service type. Enumeration values: MCP: MCP; Rest2MCP: Rest2MCP; Database: Database.
* `transport` - (Required, String) Transport protocol: StreamableHttp or SSE. Enumeration values: StreamableHttp: Streamable HTTP; SSE: Server-Sent Events.
* `upstream_type` - (Required, String) Backend type. Enumeration values: MCPRegistry: MCP registry; Registry: Common registry; HostIP: Domain name or ip; VirtualMCPServer: Virtual MCP server; DNS: Private domain name; Kubernetes: Kubernetes service; Database: Database.
* `description` - (Optional, String) Description.
* `enable_health_check` - (Optional, Bool) Whether to enable health check.
* `health_check` - (Optional, Object) Health check configuration.
* `log_config` - (Optional, Object) Log collection configuration.
* `mapping_config` - (Optional, Object) Database mapping configuration.
* `param_rewrite_config` - (Optional, Object) Service-level parameter rewriting rule.
* `preserve_host` - (Optional, Bool) Whether to enable the feature of retaining the original Host.
* `response_content_type` - (Optional, String) Response format of the Rest2MCP service. Enumeration values: text/event-stream: Streaming transmission; application/json: json format.
* `retry_count` - (Optional, Int) Number of retries. Maximum value: 3.
* `session_config` - (Optional, Object) Session configuration.
* `timeout` - (Optional, Int) Timeout period, in milliseconds. Maximum value: 60000.
* `upstream_info` - (Optional, Object) Registry source information.

The `health_check` object supports the following:

* `health_check_fail_threshold` - (Required, Int) Failure threshold for health checks.
* `health_check_interval_second` - (Required, Int) Health check interval.
* `health_check_recover_threshold` - (Required, Int) Recovery threshold for health checks.
* `health_check_timeout` - (Required, Int) Health check timeout period.
* `health_check_type` - (Required, String) Health check type. Valid values: MCP: Standard MCP.; HTTP: HTTP.
* `health_check_method` - (Optional, String) Health check method.
* `health_check_path` - (Optional, String) Health check path.
* `healthy_http_status_ranges` - (Optional, Set) Custom status code range for health checks. Format of each item: ^\d{3}-\d{3}$. 200 <= start <= end <= 599. Up to 10 items.
* `healthy_http_statuses` - (Optional, Set) Custom status code array for health checks. 200 <= code <= 599. Up to 20 items.
* `healthy_status_mode` - (Optional, String) Status code mode. Enumeration values: default: Built-in default determination (2xx). Non-empty sets are not accepted.; custom: Custom set. An empty set means no match. If not passed, the existing value is retained.

The `log_config` object supports the following:

* `enable_request_log_payloads` - (Optional, Bool) Whether to enable request payload logging.
* `enable_response_log_payloads` - (Optional, Bool) Whether to enable response payload logging.
* `request_log_payload_max_size` - (Optional, Int) Maximum bytes of the request body to be logged. Value range: [512, 1048576]. It is required when EnableRequestLogPayloads is set to true.
* `request_log_payload_mode` - (Optional, String) Request payload access log output mode. Valid values: raw: The body in the access log records the original client request.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.
* `request_log_payload_truncation_policy` - (Optional, String) Request Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.
* `response_log_payload_max_size` - (Optional, Int) Maximum bytes of the response body to be logged. Value range: [512, 1048576]. It is required when EnableResponseLogPayloads is set to true.
* `response_log_payload_mode` - (Optional, String) Upstream original payload access log output mode. Valid values: raw: The body in the access log records the original upstream response from the client.; processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.
* `response_log_payload_truncation_policy` - (Optional, String) Response Body size truncation policy. Valid values: Bounded: Truncate the size.; UnBounded: Do not truncate the size.

The `mapping_config` object supports the following:

* `database` - (Optional, String) Bound database name.
* `mode` - (Optional, String) Mapping mode. Enumeration values: table: table-level; database: database-level.
* `source_id` - (Optional, String) Database service source ID.
* `source_name` - (Optional, String) Source display name.

The `param_rewrite_config` object supports the following:

* `enable` - (Optional, Bool) Whether to enable service-level parameter rewriting.
* `request` - (Optional, Object) Service-level request parameter rewriting configuration.

The `request` object of `param_rewrite_config` supports the following:

* `headers` - (Optional, List) Header rewriting rule.

The `headers` object of `request` supports the following:

* `key` - (Required, String) Key.
* `operate` - (Required, String) Operation method.
* `value` - (Optional, String) Value.

The `session_config` object supports the following:

* `redis_config` - (Optional, Object) Redis configuration.
* `session_storage` - (Optional, String) Session storage type. Valid values: memory: memory; redis: redis.

The `redis_config` object of `session_config` supports the following:

* `host` - (Optional, String) Domain name or ip.
* `password` - (Optional, String) Password.
* `port` - (Optional, Int) Port.
* `redis_config_id` - (Optional, String) Redis configuration ID.
* `type` - (Optional, String) Redis deployment type, such as standalone or cluster.
* `username` - (Optional, String) Username.

The `upstream_info` object supports the following:

* `host` - (Optional, String) Domain name or ip.
* `mcp_endpoint` - (Optional, String) Endpoint provided by MCP to clients.
* `mcp_server_id` - (Optional, String) MCP service id.
* `message_endpoint` - (Optional, String) message endpoint path. Configured when the protocol is SSE.
* `namespace` - (Optional, String) Namespace.
* `port` - (Optional, Int) Port.
* `protocol` - (Optional, String) Protocol. This parameter is required when UpstreamType is Registry.; http; https.
* `service_group` - (Optional, String) Service group.
* `service_id` - (Optional, String) Service id.
* `source_id` - (Optional, String) Registry source ID.
* `tls_config` - (Optional, Object) TLS authentication configuration.

The `tls_config` object of `upstream_info` supports the following:

* `client_cert_id` - (Optional, String) Client certificate ID (for mTLS).
* `tls_verify` - (Optional, Bool) Indicates whether to verify the upstream server certificate. Default value: false.
* `upstream_ca_cert_ids` - (Optional, Set) List of trusted CA certificate IDs.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `<GatewayId>#<ServerId>`.
* `server_id` - Service id.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87437)
  - [DescribeCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87430)
* Read: [DescribeCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87430)
* Update:
  - [DescribeCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87430)
  - [ModifyCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87417)
* Delete: [DeleteCloudNativeAPIGatewayMCPServer](https://www.tencentcloud.com/document/api/1310/87434)

## Import

CNGW MCP server can be imported using the composite id `gateway_id#server_id`, e.g.

```
terraform import tencentcloud_cngw_mcp_server.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```

