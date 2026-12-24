---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_listener"
sidebar_current: "docs-tencentcloud-resource-alb_listener"
description: |-
  Provides a resource to manage an application load balancer listener.
---

# tencentcloud_alb_listener

Provides a resource to manage an application load balancer listener.

## Example Usage

```hcl
resource "tencentcloud_alb_listener" "example" {
  load_balancer_id  = "alb-12345678"
  listener_port     = 80
  listener_protocol = "HTTP"
  listener_name     = "tf-example-listener"

  default_actions = [
    {
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]
        target_group_sticky_session = {
          enabled = true
          timeout = 1000
        }
      }
      type = "TargetGroup"
    },
  ]

  certificate_ids = ["cert-12345678"]

  x_forwarded_for_config = {
    x_forwarded_for_mode = "append"
  }

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `default_actions` - (Required, List) Default forwarding rule action list. Currently, a listener supports adding only 1 default forwarding rule action.
* `listener_port` - (Required, Int) Port used by the load balancing instance frontend. Value: 1-65535.
* `listener_protocol` - (Required, String) Listening protocol. Parameter Value: HTTP, HTTPS, or QUIC.
* `load_balancer_id` - (Required, String) Cloud Load Balancer instance ID. The format is alb- followed by 8 alphanumeric characters.
* `ca_certificate_ids` - (Optional, List) List of CA certificate IDs configured for the listener. Currently, a listener supports adding only 1 CA certificate. This parameter is required when the CaEnabled parameter value is true.
* `ca_enabled` - (Optional, Bool) Whether mutual authentication is enabled. Value: true: enabled. false (default value): not enabled.
* `certificate_ids` - (Optional, List) List of server certificate IDs.
* `gzip_enabled` - (Optional, Bool) Whether Gzip compression is enabled. Value: true (default): yes. false: no.
* `http2_enabled` - (Optional, Bool) Whether HTTP/2 is enabled. Default value: false for HTTP and true for HTTPS. Only the HTTPS protocol supports this parameter.
* `idle_timeout` - (Optional, Int) Connection idle timeout, in seconds. Value range: 1-600. Default value: 15. If no access request is received within the timeout period, load balancing will disconnect the current connection and create a new connection when the next request arrives.
* `listener_name` - (Optional, String) Custom listener name, containing 1-255 characters. It must contain Chinese and harmless string characters, and can contain Chinese, letters, digits, dashes (-), forward slashes (/), half-width periods (.), and underscores (_).
* `request_timeout` - (Optional, Int) Connection request timeout period. Unit: second. Value: 1-600. Default value: 60. If the real server does not return a response within the timeout period, load balancing will abandon waiting and return an HTTP 504 error code to the client.
* `security_policy_id` - (Optional, String) Security policy ID, format: tls- followed by 8 alphanumeric characters.
* `tags` - (Optional, Set) Tag list. Supports up to 20.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.
* `x_forwarded_for_config` - (Optional, Object) X-Forwarded-For configuration.

The `default_actions` object supports the following:

* `target_group_config` - (Required, Object) Forwarding target group configuration. When a listener is created, the target group configuration in the forwarding action enables only a single target group.
* `type` - (Required, String) Forward action type. When a listener is created, the default forward action type only supports forwarding to a target group.

The `target_group_config` object of `default_actions` supports the following:

* `target_groups` - (Required, List) Target group list.
* `target_group_sticky_session` - (Optional, Object) Session persistence between target groups.

The `target_group_sticky_session` object of `target_group_config` supports the following:

* `enabled` - (Required, Bool) Whether to enable session persistence. Off by default.
* `timeout` - (Optional, Int) Timeout period in seconds. Value range: 1-86400. Default value: 1000.

The `target_groups` object of `target_group_config` supports the following:

* `target_group_id` - (Required, String) Target group ID in the format of lbtg- followed by 8 alphanumeric characters.
* `weight` - (Optional, Int) Weight. Value range: [0, 100]. Default value: 10.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

The `x_forwarded_for_config` object supports the following:

* `x_forwarded_for_alb_id_enabled` - (Optional, Bool) Whether to get the CLB instance ID through the ALB-ID header field. - **true**: Yes. - **false**: No.
* `x_forwarded_for_client_src_port_enabled` - (Optional, Bool) Whether to obtain the port of the client accessing the load balancing instance through the X-Forwarded-Client-srcport header field. - **true**: Yes. - **false**: No.
* `x_forwarded_for_host_enabled` - (Optional, Bool) Whether to enable obtaining the client domain name that accesses the load balancing instance through the X-Forwarded-Host header field. - **true**: yes. - **false**: No.
* `x_forwarded_for_mode` - (Optional, String) Specify how to handle the X-Forwarded-For (XFF) HTTP header field. - **append**: Append mode (default). Appends the real IP of the client to the end of the X-Forwarded-For header, retaining the original XFF link information. -**remove**: Deletion mode. Remove the X-Forwarded-For header field and do not pass this header to the real server. - **passthrough**: Passthrough mode. The X-Forwarded-For header remains unchanged and is directly passed through to the real server without any modification.
* `x_forwarded_for_port_enabled` - (Optional, Bool) Whether to obtain the listening port of the load balancing instance through the X-Forwarded-Port header field. - **true**: yes. - **false**: No.
* `x_forwarded_for_proto_enabled` - (Optional, Bool) Whether to obtain the listening protocol of the load balancing instance through the X-Forwarded-Proto header field. - **true**: yes. - **false**: No.
* `x_tencent_client_idn_enabled` - (Optional, Bool) Whether to access the issuer of the client certificate $ssl_client_i_dn through the X-Tencent-Client-IDN header. - **true**: yes. - **false**: No.
* `x_tencent_client_sdn_enabled` - (Optional, Bool) Whether to access the subject of the client certificate $ssl_client_s_dn through the X-Tencent-Client-SDN header. - **true**: yes. - **false**: No.
* `x_tencent_client_serial_enabled` - (Optional, Bool) Whether to access the serial number $ssl_client_serial of the client certificate through the X-Tencent-Client-Serial header. - **true**: yes. - **false**: No.
* `x_tencent_client_verify_enabled` - (Optional, Bool) Access the verification result $ssl_client_verify of the client certificate through the X-Tencent-Client-Verify header. - **true**: yes. - **false**: No.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `load_balancer_id#listener_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateListener](https://www.tencentcloud.com/document/api/1311/84262)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Read: [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
* Update:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeListenerDetail](https://www.tencentcloud.com/document/api/1311/84259)
  - [ModifyListenerAttributes](https://www.tencentcloud.com/document/api/1311/84255)
* Delete:
  - [DeleteListener](https://www.tencentcloud.com/document/api/1311/84261)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)

## Import

ALB listener can be imported using the composite id load_balancer_id#listener_id, e.g.

```
terraform import tencentcloud_alb_listener.example alb-12345678#lst-12345678
```

