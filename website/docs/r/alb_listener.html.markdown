---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_listener"
sidebar_current: "docs-tencentcloud-resource-alb_listener"
description: |-
  Provides a resource to manage an ALB (Application Load Balancer) listener.
---

# tencentcloud_alb_listener

Provides a resource to manage an ALB (Application Load Balancer) listener.

## Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-12345678"
  listener_name     = "tf-example-listener"
  listener_protocol = "HTTP"
  listener_port     = 80

  default_actions = [
    {
      type = "FORWARD_TO_TARGET_GROUP"

      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]

        target_group_sticky_session = {
          enabled = false
          timeout = 1000
        }
      }
    },
  ]

  idle_timeout    = 15
  request_timeout = 60

  gzip_enabled  = true
  http2_enabled = false

  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `default_actions` - (Required, List) Framework attribute.
* `listener_port` - (Required, Int) Port used by the front end of the load balancer instance. Valid values: 1 to 65535.
* `listener_protocol` - (Required, String) Listener protocol. Valid values: `HTTP`, `HTTPS`.
* `load_balancer_id` - (Required, String) Load balancer instance ID, in the format of `alb-` followed by 8 alphanumeric characters.
* `ca_certificate_ids` - (Optional, List) List of CA certificate IDs configured for the listener. Currently, only 1 CA certificate can be added to a listener. This parameter is required when the CaEnabled parameter is set to true.
* `ca_enabled` - (Optional, Bool) Whether to enable mutual authentication. Valid values: `true`: enable. `false` (default): disable.
* `certificate_ids` - (Optional, List) Server certificate ID list.
* `gzip_enabled` - (Optional, Bool) Whether to enable Gzip compression. Valid values: `true` (default): yes. `false`: no.
* `http2_enabled` - (Optional, Bool) Whether to enable the HTTP/2 feature. The HTTP protocol defaults to false, and the HTTPS protocol defaults to true. Only the HTTPS protocol supports this parameter.
* `idle_timeout` - (Optional, Int) Connection idle timeout time, in seconds. Valid values: 1 to 600. Default: 15. If there is no access request within the timeout period, the load balancer disconnects the current connection and creates a new connection when the next request arrives.
* `listener_name` - (Optional, String) Custom listener name. The length is 1 to 255 characters, which must be characters in Chinese and harmless strings; it can contain Chinese, letters, numbers, dashes (-), slashes (/), periods (.), and underscores (_).
* `request_timeout` - (Optional, Int) Connection request timeout, in seconds. Valid values: 1 to 600. Default: 60. If the backend server does not return a response within the timeout period, the load balancer stops waiting and returns an HTTP 504 error code to the client.
* `security_policy_id` - (Optional, String) Security policy ID, in the format of `tls-` followed by 8 alphanumeric characters.
* `tags` - (Optional, Set) Tag list. Up to 20 are supported.
* `x_forwarded_for_config` - (Optional, Object) Framework attribute.

The `default_actions` object supports the following:

* `target_group_config` - (Required, Object) Framework attribute.
* `type` - (Required, String) Forwarding action type. When creating a listener, the default forwarding action type only supports forwarding to a target group.

The `target_group_config` object of `default_actions` supports the following:

* `target_groups` - (Required, List) Target group list.
* `target_group_sticky_session` - (Optional, Object) Session persistence between target groups.

The `target_group_sticky_session` object of `target_group_config` supports the following:

* `enabled` - (Required, Bool) Whether to enable session persistence, disabled by default.
* `timeout` - (Optional, Int) Timeout in seconds, the value range is 1 to 86400, the default is 1000.

The `target_groups` object of `target_group_config` supports the following:

* `target_group_id` - (Required, String) Target group ID, in the format of `lbtg-` followed by 8 alphanumeric characters.
* `weight` - (Optional, Int) Weight, the value range is [0, 100], the default is 10.

The `tags` object supports the following:

* `tag_key` - (Required, String) Key of the tag.
* `tag_value` - (Required, String) Value of the tag.

The `x_forwarded_for_config` object supports the following:

* `x_forwarded_for_alb_id_enabled` - (Optional, Bool) Whether to obtain the load balancer instance ID through the ALB-ID header field. - **true**: yes. - **false**: no.
* `x_forwarded_for_client_src_port_enabled` - (Optional, Bool) Whether to obtain the port of the client accessing the load balancer instance through the X-Forwarded-Client-srcport header field. - **true**: yes. - **false**: no.
* `x_forwarded_for_host_enabled` - (Optional, Bool) Whether to enable obtaining the domain accessed by the client through the X-Forwarded-Host header field. - **true**: yes. - **false**: no.
* `x_forwarded_for_mode` - (Optional, String) Specifies how to handle the X-Forwarded-For (XFF) HTTP header field. - **append**: append mode (default), appends the real client IP address to the end of the X-Forwarded-For header, preserving the original XFF chain information. - **remove**: remove mode, removes the X-Forwarded-For header field and does not pass it to backend servers. - **passthrough**: passthrough mode, keeps the X-Forwarded-For header unchanged and passes it directly to backend servers without any modification.
* `x_forwarded_for_port_enabled` - (Optional, Bool) Whether to obtain the listening port of the load balancer instance through the X-Forwarded-Port header field. - **true**: yes. - **false**: no.
* `x_forwarded_for_proto_enabled` - (Optional, Bool) Whether to obtain the listener protocol of the load balancer instance through the X-Forwarded-Proto header field. - **true**: yes. - **false**: no.
* `x_tencent_client_idn_enabled` - (Optional, Bool) Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. - **true**: yes. - **false**: no.
* `x_tencent_client_sdn_enabled` - (Optional, Bool) Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. - **true**: yes. - **false**: no.
* `x_tencent_client_serial_enabled` - (Optional, Bool) Whether to access the serial number of the client certificate $ssl_client_serial through the X-Tencent-Client-Serial header. - **true**: yes. - **false**: no.
* `x_tencent_client_verify_enabled` - (Optional, Bool) Whether to access the verification result of the client certificate $ssl_client_verify through the X-Tencent-Client-Verify header. - **true**: yes. - **false**: no.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format `load_balancer_id#listener_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateListener](https://www.tencentcloud.com/document/api/1311/84262)
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Read: [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Update:
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
  - [ModifyListenerAttributes](https://www.tencentcloud.com/document/api/1311/84255)
* Delete: [DeleteListener](https://www.tencentcloud.com/document/api/1311/84261)

## Import

ALB listeners can be imported using the composite id `load_balancer_id#listener_id`, e.g.

```
terraform import tencentcloud_alb_listener.example alb-12345678#lst-12345678
```

