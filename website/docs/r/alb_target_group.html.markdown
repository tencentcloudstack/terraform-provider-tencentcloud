---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_target_group"
sidebar_current: "docs-tencentcloud-resource-alb_target_group"
description: |-
  Provides a resource to manage an ALB target group.
---

# tencentcloud_alb_target_group

Provides a resource to manage an ALB target group.

## Example Usage

```hcl
resource "tencentcloud_vpc" "example" {
  name       = "tf-example-vpc"
  cidr_block = "10.0.0.0/16"
}

resource "tencentcloud_alb_target_group" "example" {
  target_type       = "Instance"
  vpc_id            = tencentcloud_vpc.example.id
  target_group_name = "tf-example-target-group"
  health_check_config = {
    health_check_enabled = true
    health_check_host    = "example.com"
  }
}
```

## Argument Reference

The following arguments are supported:

* `target_type` - (Required, String) Target Group Type. Value: Instance (default): Cvm server type or Eni type.
* `vpc_id` - (Required, String) VPC ID.
* `health_check_config` - (Optional, Object) Health check configuration. When `health_check_enabled` is set to `true` and the health check protocol is not `TCP`, `health_check_host` MUST also be set: the ALB API rejects an enabled health check without a health check domain, and a request missing it fails asynchronously AFTER the target group itself was created (MissingParameter: Lack of parameter HealthCheckHost). The whole object must be set explicitly: omitting it makes the cloud create the target group with health checks enabled by default, which is the same rejected request, so an omitted block fails the plan. Set `health_check_enabled = false` to turn health checks off, or pass a complete block with `health_check_host` (or `health_check_protocol = "TCP"`, which needs no host).
* `keepalive_enabled` - (Optional, Bool) Whether to enable long connections.
* `protocol` - (Optional, String) Backend service protocol type. Values: HTTP (default): supports binding HTTP and HTTPS listeners; HTTPS: supports binding HTTPS listeners; GRPC: supports binding HTTPS listeners; GRPCS: supports binding HTTPS listeners.
* `scheduler_algorithm` - (Optional, String) Scheduling algorithm. Value: wrr (default): weighted polling. Backend servers are selected by weight. The higher the weight, the more likely the server is to be polled.; wlc: weighted least connections. When different backend servers have the same weight, the server with fewer current connections is more likely to be polled.
* `sticky_session_config` - (Optional, Object) Session persistence configuration. Note: when `sticky_session_enabled` is set to `false`, the cloud only echoes `sticky_session_enabled` back from the API; the API still applies its documented defaults, which the provider records in state (`cookie_timeout` 1000, `sticky_session_type` Insert), so an import does not show a permanent null diff on these leaves. `cookie` is never echoed back: an imported resource keeps it null in state and in the plan until the next write sends the configured value.
* `tags` - (Optional, Set) Tag.
* `target_group_name` - (Optional, String) Target group name, defaulting to the target group ID. It is 1-255 characters long and can contain digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.

The `health_check_config` object supports the following:

* `health_check_enabled` - (Required, Bool) Whether to enable the health check. - **true**: enable. - **false**: not enabled.
* `health_check_codes` - (Optional, Set) Health check status code. Value: - When the health check protocol is **HTTP/HTTPS**: - **http_1xx** - **http_2xx** (default value) - **http_3xx** - **http_4xx** - **http_5xx** - When the health check protocol is **gRPC**: default value: 12, value range: 0-99. The input value can be a numerical value, multiple values, a range, or a composite of these, for example: - **"20"** - **"0-99"** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.
* `health_check_healthy_threshold` - (Optional, Int) Threshold for determining backend service health. After the number of consecutive successful health checks reaches this value, the backend service status changes from **unhealthy** to **healthy**. Value range: **2**-**10**. Default value: **2**.
* `health_check_host` - (Optional, String) Health check domain. If this parameter is not set, the intranet IP of the backend service is used as the health check address by default. Domain restriction: -Length limit: **1-255** characters. - It can contain lowercase letters, digits, hyphens (-), and half-width periods (.). -At least one half-width period (.) is required, and it cannot appear at the beginning or end. -The rightmost domain tag can only contain letters. It cannot contain digits or en dashes (-). -En dash (-) cannot appear at the beginning or end. >This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.
* `health_check_http_version` - (Optional, String) HTTP version for health check. - **HTTP1.1** (default) - **HTTP1.0** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
* `health_check_interval` - (Optional, Int) Health check interval. Unit: second. Valid values: **2**-**300**. Default value: **5**.
* `health_check_method` - (Optional, String) Health check method. Valid values: - **GET** - **HEAD** (default value) > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
* `health_check_path` - (Optional, String) Forwarding rule path for health check. Length: 1-80 characters. Only letters, digits, characters `-/.%?#&=` and extended characters `_;~!()*[]@$^:',+` can be used. The URL must start with a forward slash (/). > The forwarding rule path parameter takes effect only when **HealthCheckProtocol** is set to **HTTP**, **HTTPS**, **GRPC**, or **GRPCS**.
* `health_check_port` - (Optional, Int) Health check accesses the backend server port. Valid values: **0-65535**. Default value: **0**, which indicates the backend server port.
* `health_check_protocol` - (Optional, String) Health check protocol. Valid values: - **HTTP** (default): Simulate browser access requests by sending HEAD or GET requests to check whether the server application is healthy. - **HTTPS**: Checks the health of a server application by sending HEAD or GET requests to simulate browser access requests. (Encrypts data and is more secure compared with HTTP.) - **TCP**: Detect whether the server port is alive by sending SYN handshake messages. - **GRPC**: Check whether the server application is healthy by sending a POST request. - **GRPCS**: Send a POST request to check whether the server application is healthy.
* `health_check_timeout` - (Optional, Int) timeout period for health check. Unit: seconds. Valid values: **2**-**60**. Default value: **2**.
* `health_check_unhealthy_threshold` - (Optional, Int) Threshold for determining an unhealthy backend service. The backend service status changes from **healthy** to **unhealthy** after the health check fails this number of consecutive times. Value range: **2**-**10**. Default value: **2**.

The `sticky_session_config` object supports the following:

* `sticky_session_enabled` - (Required, Bool) Whether to enable session persistence. - **true**: enabled. - **false**: not enabled.
* `cookie_timeout` - (Optional, Int) Session hold time. Value range: **1-86400**. Unit: **seconds**. Default value: **1000**. >This parameter takes effect only when **StickySessionEnabled** is **true**.
* `cookie` - (Optional, String) Custom Cookie name. Length: 1-255 characters. It can only contain English letters and digits, and cannot be `tgw_l7_tg_route`. This field is a reserved field for the session persistence Cookie between target groups. >This parameter takes effect only when **StickySessionEnabled** is **true**. Note: `DescribeTargetGroups` never echoes this field back (in either session-persistence state), so a refreshed state keeps the configured value and an imported resource cannot recover it: after `terraform import` the state holds no cookie and the plan is kept free of a diff, so the configured value is only sent on the next write. Once the state holds a cookie, a change to it shows up as a normal diff.
* `sticky_session_type` - (Optional, String) Session persistence type (the way cookies are handled). - **Insert** (default value): Embed a Cookie. When a client accesses the backend service for the first time, the application CLB will embed a Cookie in the Return Request. The next time the client carries this Cookie in a request, load balancing will forward the request to the same backend service as last time. - **Rewrite**: Rewrite the Cookie. Load balancing rewrites the user-defined Cookie. The next client request carries the Cookie, and load balancing forwards the request to the same backend service as the last request. >This parameter takes effect only when **StickySessionEnabled** is **true**.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Target group ID. The format is `lbtg-` followed by 8 alphanumeric characters.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateTargetGroup](https://www.tencentcloud.com/document/api/1311/84233)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
* Read: [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
* Update:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
  - [ModifyTargetGroupAttributes](https://www.tencentcloud.com/document/api/1311/84228)
* Delete:
  - [DeleteTargetGroups](https://www.tencentcloud.com/document/api/1311/84232)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)

## Import

ALB target group can be imported using the id, e.g.

```
terraform import tencentcloud_alb_target_group.example lbtg-12345678
```

