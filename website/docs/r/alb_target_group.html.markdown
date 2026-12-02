---
subcategory: "Application Load Balancer(alb)"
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
resource "tencentcloud_alb_target_group" "example" {
  target_type       = "Instance"
  vpc_id            = "vpc-12345"
  target_group_name = "tf-example-target-group"

  health_check_config = {
    health_check_enabled  = true
    health_check_protocol = "HTTP"
    health_check_path     = "/health"
  }

  tags = [{
    tag_key   = "env"
    tag_value = "test"
  }]
}
```

## Argument Reference

The following arguments are supported:

* `target_type` - (Required, String) Target group type. Valid value: Instance (default): CVM server type or ENI type.
* `vpc_id` - (Required, String) VPC ID.
* `dry_run` - (Optional, Bool) Whether to preview this request. false (default): send a normal request and create the target group directly. true: send a preview request to check whether the parameters, format, and business restrictions for creating the target group comply with the requirements.
* `health_check_config` - (Optional, Object) Health check configuration.
* `keepalive_enabled` - (Optional, Bool) Whether to enable persistent connections.
* `protocol` - (Optional, String) Backend service protocol type. Valid values: HTTP (default), HTTPS, GRPC, GRPCS.
* `scheduler_algorithm` - (Optional, String) Scheduling algorithm. Valid values: wrr (default): weighted round robin; wlc: weighted least connections.
* `sticky_session_config` - (Optional, Object) Sticky session configuration.
* `tags` - (Optional, Set) Tags.
* `target_group_name` - (Optional, String) Target group name. Defaults to the target group ID. It is 1-255 characters and can contain digits, uppercase and lowercase letters, Chinese characters, periods (.), underscores (_), and hyphens (-).

The `health_check_config` object supports the following:

* `health_check_enabled` - (Required, Bool) Whether to enable health check. true: enable. false: disable.
* `health_check_codes` - (Optional, Set) Health check status codes. For HTTP/HTTPS: http_1xx, http_2xx (default), http_3xx, http_4xx, http_5xx. For gRPC: the default is 12 and the value range is 0-99; a number, multiple numbers, ranges, or combinations such as "20" and "0-99" can be used. This parameter takes effect only when HealthCheckProtocol is HTTP, HTTPS, GRPC, or GRPCS.
* `health_check_healthy_threshold` - (Optional, Int) Threshold for determining that the backend service is healthy, that is, the number of consecutive successful health checks after which the backend service status changes from unhealthy to healthy. Valid values: 2-10. Default: 2.
* `health_check_host` - (Optional, String) Health check domain name. If this parameter is not set, the private IP of the backend service is used as the health check address. The domain name must be 1-255 characters, contain lowercase letters, digits, hyphens (-) and periods (.), contain at least one period which cannot be at the beginning or end, have a rightmost label containing only letters, and cannot begin or end with a hyphen. This parameter takes effect only when HealthCheckProtocol is HTTP, HTTPS, GRPC, or GRPCS.
* `health_check_http_version` - (Optional, String) Health check HTTP protocol version. Valid values: HTTP1.1 (default), HTTP1.0. This parameter takes effect only when HealthCheckProtocol is HTTP or HTTPS.
* `health_check_interval` - (Optional, Int) Health check interval in seconds. Valid values: 2-300. Default: 5.
* `health_check_method` - (Optional, String) Health check method. Valid values: GET, HEAD (default). This parameter takes effect only when HealthCheckProtocol is HTTP or HTTPS.
* `health_check_path` - (Optional, String) Forwarding rule path for health check. It is 1-80 characters and can contain letters, digits, `-/.%?#&=` and `_;~!()*[]@$^:',+`. The URL must start with a forward slash (/). This parameter takes effect only when HealthCheckProtocol is HTTP, HTTPS, GRPC, or GRPCS.
* `health_check_port` - (Optional, Int) Port on the backend server accessed by health check. Valid values: 0-65535. Default: 0, which indicates the backend server port.
* `health_check_protocol` - (Optional, String) Health check protocol. Valid values: HTTP (default), HTTPS, TCP, GRPC, GRPCS.
* `health_check_timeout` - (Optional, Int) Health check response timeout in seconds. Valid values: 2-60. Default: 2.
* `health_check_unhealthy_threshold` - (Optional, Int) Threshold for determining that the backend service is unhealthy, that is, the number of consecutive failed health checks after which the backend service status changes from healthy to unhealthy. Valid values: 2-10. Default: 2.

The `sticky_session_config` object supports the following:

* `sticky_session_enabled` - (Required, Bool) Whether to enable sticky sessions. true: enable. false: disable. Note: this field may return null, indicating that no valid value can be obtained.
* `cookie_timeout` - (Optional, Int) Sticky session duration in seconds. Valid values: 1-86400. Default: 1000. This parameter takes effect only when StickySessionEnabled is true. Note: this field may return null, indicating that no valid value can be obtained.
* `cookie` - (Optional, String) Custom cookie name. It is 1-255 characters containing only letters and digits and cannot be `tgw_l7_tg_route`, which is reserved for sticky sessions between target groups. This parameter takes effect only when StickySessionEnabled is true.
* `sticky_session_type` - (Optional, String) Sticky session type (how cookies are handled). Valid values: Insert (default) and Rewrite. This parameter takes effect only when StickySessionEnabled is true. Note: this field may return null, indicating that no valid value can be obtained.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the target group.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateTargetGroup](https://www.tencentcloud.com/document/api/1311/84233)
  - [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
* Read: [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
* Update:
  - [DescribeTargetGroups](https://www.tencentcloud.com/document/api/1311/84230)
  - [ModifyTargetGroupAttributes](https://www.tencentcloud.com/document/api/1311/84228)
* Delete: [DeleteTargetGroups](https://www.tencentcloud.com/document/api/1311/84232)

## Import

ALB target group can be imported using the id, e.g.

```
terraform import tencentcloud_alb_target_group.example lbtg-12345678
```

