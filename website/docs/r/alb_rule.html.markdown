---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_rule"
sidebar_current: "docs-tencentcloud-resource-alb_rule"
description: |-
  Provides a resource to manage an ALB forwarding rule.
---

# tencentcloud_alb_rule

Provides a resource to manage an ALB forwarding rule.

## Example Usage

```hcl
resource "tencentcloud_alb_rule" "example" {
  load_balancer_id = "alb-12345678"
  listener_id      = "lst-12345678"
  actions = [
    {
      order = 1
      type  = "TargetGroup"
      target_group_config = {
        target_groups = [
          {
            target_group_id = "lbtg-12345678"
            weight          = 10
          },
        ]
      }
    },
  ]
  conditions = [
    {
      type        = "Path"
      path_config = ["/example"]
    },
  ]
  priority = 100

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `actions` - (Required, Set) Action list of the forwarding rule.
* `conditions` - (Required, Set) List of forward rule conditions.
* `listener_id` - (Required, String) Listener ID, in the format of lst- followed by 8 alphanumeric characters.
* `load_balancer_id` - (Required, String) ALB instance ID. The format is alb- followed by 8 alphanumeric characters.
* `priority` - (Required, Int) Priority. A smaller value indicates higher priority. Must be unique. Value range: 1-10000.
* `direction` - (Optional, String) Direction of the forwarding rule. Request: request direction from the client to load balancing. Response: response direction from the real server to load balancing. Default: Request. Changing this attribute forces rule replacement.
* `rule_name` - (Optional, String) Forwarding rule name. It can contain 1-255 characters consisting of digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).
* `tags` - (Optional, Set) Tag.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.

The `actions` object supports the following:

* `order` - (Required, Int) Forward action execution sequence. Must be unique and in ascending order. Value range: 1-50000.
* `type` - (Required, String) Forwarding action type. Valid values: TargetGroup: Forward to a target group. Redirect: Redirection. FixedResponse: returns fixed content. Rewrite: Rewrite. InsertHeader: Write to HTTP Header. RemoveHeader: Delete HTTP Header. The forward action must include one of TargetGroup, Redirect, or FixedResponse, and the execution order must be placed last.
* `fixed_response_config` - (Optional, Object) Fixed response content configuration.
* `insert_header_config` - (Optional, Object) Insert HTTP Header configuration.
* `redirect_config` - (Optional, Object) Redirection configuration. Except for HttpCode, other configuration cannot all use default values.
* `remove_header_config` - (Optional, Object) Delete HTTP Header configuration.
* `rewrite_config` - (Optional, Object) Rewrite the configuration. Host, Path and Query cannot all use default values (${host}, ${path}, ${query}); at least one field must be non-default.
* `target_group_config` - (Optional, Object) Forwarding target group configuration.

The `fixed_response_config` object of `actions` supports the following:

* `http_code` - (Required, Int) HTTP response code returned. 2xx, 4xx, and 5xx are supported.
* `content_type` - (Optional, String) Format of the returned fixed content. Value: text/plain, text/css, text/html, application/javascript, or application/json.
* `content` - (Optional, String) Fixed content returned. Supports only ASCII characters, up to 1 KB.

The `insert_header_config` object of `actions` supports the following:

* `key` - (Required, String) Key of the inserted HTTP Header. Length: 1-40 characters. Supported character sets: a-z, A-Z, 0-9, -, and _. Chinese characters are not allowed. No support for Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, and x-forwarded-port.
* `value_type` - (Required, String) Type of the HTTP Header value. Value: SystemDefined: system defined header. UserDefined: user-defined header. ReferenceHeader: refers to one header in the request header.
* `value` - (Required, String) Type of the HTTP Header value. When ValueType is SystemDefined, the value range is as follows: ClientPort: client port, ClientIp: client IP address, Protocol: protocol of client requests, CLBPort: listening port of the load balancing instance. When ValueType is UserDefined, it is a printable character of 1 to 128 characters in length. It does not support ". It cannot be space at the beginning and ending, and cannot be \ at the end. When ValueType is ReferenceHeader, refer to a header in the request header. It must be 1-128 printable characters. It does not support ". It cannot begin or end with a space, and cannot end with \.

The `redirect_config` object of `actions` supports the following:

* `http_code` - (Required, Int) HTTP code for redirection. Supports 301, 302, 303, 307, and 308.
* `host` - (Optional, String) Redirected host address. Default value: ${host}. Length: 3-128 characters. Supported character sets: a-z 0-9 _. -.
* `path` - (Optional, String) Redirect path. Default value: ${path}. Length: 1-128 characters. Supported character sets: a-z, A-Z, 0-9, ?, =, _, ., -, /, :
* `port` - (Optional, String) The port for redirection. Default value: ${port}. Value range: 1-65535.
* `protocol` - (Optional, String) Protocol for redirection. Valid values: HTTP and HTTPS. Default value: ${protocol}.
* `query` - (Optional, String) Query string for redirect. Default value: ${query}. Length: 1-128 characters. Supports printable characters. Does not support #[]{}<>& and spaces.

The `remove_header_config` object of `actions` supports the following:

* `key` - (Required, String) Key of the HTTP Header to delete. Length: 1-40 characters. Supported character sets: a-z, A-Z, 0-9, -, and _. No support for Cookie, Host, Content-Length, Connection, Upgrade, transfer-encoding, keep-alive, te, authority, x-forwarded-for, x-forwarded-proto, x-forwarded-host, x-forwarded-port, and server.

The `rewrite_config` object of `actions` supports the following:

* `host` - (Optional, String) Rewritten host address. Default value: ${host}. Length: 3-128 characters. Supported character sets: a-z 0-9 _. -.
* `path` - (Optional, String) Rewrite path. Default value: ${path}. Length: 1-128 characters. Supported character sets: a-z, A-Z, 0-9, ?, =, _, ., -, /, :
* `query` - (Optional, String) Rewritten query string. Default value: ${query}. Length: 1-128 characters. Supports printable characters. Does not support #[]{}|<>& or spaces.

The `target_group_config` object of `actions` supports the following:

* `target_groups` - (Required, Set) Target group list.
* `target_group_sticky_session` - (Optional, Object) Session persistence between target groups.

The `target_group_sticky_session` object of `target_group_config` supports the following:

* `enabled` - (Required, Bool) Whether to enable session persistence. Off by default.
* `timeout` - (Optional, Int) Timeout period in seconds. Value range: 1-86400. Default value: 1000.

The `target_groups` object of `target_group_config` supports the following:

* `target_group_id` - (Required, String) Target group ID in the format of lbtg- followed by 8 alphanumeric characters.
* `weight` - (Optional, Int) Weight. Value range: [0, 100]. Default value: 10.

The `conditions` object supports the following:

* `type` - (Required, String) Forwarding condition type. Valid values: Host: host. Path: Path. Header: HTTP header field. QueryString: HTTP query string. Method: Request method. Cookie:Cookie. SourceIp: Source IP.
* `cookie_config` - (Optional, Set) Cookie configuration.
* `header_config` - (Optional, Object) HTTP Header configuration.
* `host_config` - (Optional, Set) Host name. The host configuration can only appear once in a rule, with a length of 3 to 128 characters. It supports exact match, regular expression matching, and wildcard matching. It cannot start or end with a half-width period (.) or underscore (_). Exact match. Supported character sets: a-z 0-9. - _. Regular expression matching. A value that begins with a tilde (~) indicates regular expression matching. Supported character sets: a-z 0-9. -? = ~ _ - + \ ^ *! $ & | ( ) [ ]. Wildcard matching. An asterisk (*) matches multiple characters, and a half-width question mark (?) matches any single character. Supported character sets: a-z 0-9. - _ *?.
* `method_config` - (Optional, Set) Request method. Parameter values: HEAD, GET, POST, OPTIONS, PUT, PATCH, DELETE.
* `path_config` - (Optional, Set) Forwarding path. Length: 1-128 characters. Supports exact matching, regular expression matching, and wildcard matching. Exact match. Supported character sets: a-z A-Z 0-9. - _ / =:. For regular expression matching, it must start with `~`. A `~` at the beginning means case-sensitive, and `~*` at the beginning means case-insensitive. Supported character sets: a-z A-Z 0-9. - _ / =? ~ ^ * $: ( ) [ ] + |. Wildcard matching. * means multiple character wildcard, and? means any single character wildcard. Supported character sets: a-z A-Z 0-9. - _ / =:
* `query_string_config` - (Optional, Set) Query string configuration.
* `source_ip_config` - (Optional, Set) Source IP matching configuration. CIDR format, IP address x.x.x.x/32, IP range x.x.x.x/24.

The `cookie_config` object of `conditions` supports the following:

* `key` - (Required, String) Key of the Cookie, 1-64 characters, supporting letters, digits, and underscores.
* `value` - (Required, String) Cookie value, 1-128 characters in length, supporting printable characters.

The `header_config` object of `conditions` supports the following:

* `key` - (Required, String) Key of the HTTP Header. Length: 1-40 characters. Supported character sets: a-z, A-Z, 0-9, -, _. Chinese characters are not allowed. No support for Host and Cookie.
* `values` - (Required, Set) Value of the HTTP Header. Length: 1-128 characters. Printable characters supported. It cannot begin or end with a space, and cannot end with a backslash.

The `query_string_config` object of `conditions` supports the following:

* `key` - (Required, String) Key of the query string. Length: 1-16 characters. Supports printable characters. Does not support spaces or #[]{}\|<>&. Supports * as a multi-character wildcard and? as a single-character wildcard.
* `value` - (Required, String) Value of the query string. Length: 1-128 characters. Supports printable characters. Does not support spaces or #[]{}\|<>&. Supports * as a multi-character wildcard and? as a single-character wildcard.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `load_balancer_id#listener_id#rule_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateRules](https://www.tencentcloud.com/document/api/1311/84277)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeRules](https://www.tencentcloud.com/document/api/1311/84275)
* Read: [DescribeRules](https://www.tencentcloud.com/document/api/1311/84275)
* Update:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeRules](https://www.tencentcloud.com/document/api/1311/84275)
  - [ModifyRulesAttributes](https://www.tencentcloud.com/document/api/1311/84274)
* Delete:
  - [DeleteRules](https://www.tencentcloud.com/document/api/1311/84276)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)

## Import

ALB rule can be imported using the composite id load_balancer_id#listener_id#rule_id, e.g.

```
terraform import tencentcloud_alb_rule.example alb-12345678#lst-12345678#rule-12345678
```

