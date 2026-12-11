---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_resource_protections"
sidebar_current: "docs-tencentcloud-resource-antiddos_resource_protections"
description: |-
  Provides a resource to manage the DDoS protection policy of an Anti-DDoS protection instance.
---

# tencentcloud_antiddos_resource_protections

Provides a resource to manage the DDoS protection policy of an Anti-DDoS protection instance.

## Example Usage

```hcl
resource "tencentcloud_antiddos_resource_protections" "example" {
  protection_id = "prot-3ygvb71q88oe"
  protection_policy = {
    connection_protection = {
      abnormal_connection_limit = {
        abnormal_connect_condition = {
          connect_timeout     = 50
          empty_connection    = "on"
          syn_count_threshold = 200
          syn_ratio_threshold = 100
        }
        abnormal_connect_threshold = 100
      }
      destination_ip_concurrent_connection_limit = 100
      destination_ip_new_connection_limit        = 100
      source_ip_concurrent_connection_limit      = 200
      source_ip_new_connection_limit             = 100
    }
    default_protection = {
      sensitivity_level = "medium"
    }
    geo_blocking = {
      geo_code = ["Other"]
    }
    ip_acl_rules = {
      rules = [
        {
          action = "allow"
          ips    = ["0.0.0.1"]
        },
        {
          action = "drop"
          ips    = ["1.1.1.0"]
        },
      ]
    }
    packet_filter_rules = {
      rules = [
        {
          action = "allow"
          destination_port_range = {
            from_port = 9092
            to_port   = 9092
          }
          packet_filter_conditions = [
          ]
          packet_size_range = {
            max = 1000
            min = 100
          }
          protocol = "all"
          source_port_range = {
            from_port = 9092
            to_port   = 9092
          }
        },
      ]
    }
    port_acl_rules = {
      rules = [
        {
          action = "allow"
          destination_port_range = {
            from_port = 9090
            to_port   = 9091
          }
          protocol = "all"
          source_port_range = {
            from_port = 9090
            to_port   = 9091
          }
        },
      ]
    }
    protocol_blocking = {
      icmp_protocol  = "on"
      other_protocol = "on"
      tcp_protocol   = "on"
      udp_protocol   = "on"
    }
    speed_limit_rules = {
      rules = [
        {
          bandwidth_limit = 1000
          destination_port_ranges = [
            {
              from_port = 9091
              to_port   = 9091
            },
          ]
          ip_protocol_numbers = ["0-255"]
          mode                = "destination_ip"
          packet_rate_limit   = 1000
        },
      ]
    }
    traffic_signature = {
      switch = "on"
      tcp_check_port_ranges = [
        {
          from_port = 1
          to_port   = 65535
        },
      ]
      tcp_traffic_signature_offset = 1
      traffic_signature_keys       = ["3131373833353335-d7fe-xxxxxxxxxx", "3131373833353335-e4d7-xxxxxxxxxx"]
      udp_check_port_ranges = [
        {
          from_port = 1
          to_port   = 65535
        },
      ]
      udp_traffic_signature_offset = 1
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `protection_id` - (Required, String) Protection instance ID.
* `protection_policy` - (Required, Object) Protection policy. Partial modification is supported: a sub-policy absent from the configuration keeps its current value on the cloud side.

The `protection_policy` object supports the following:

* `connection_protection` - (Optional, Object) Connection attack protection configuration.
* `default_protection` - (Optional, Object) Default protection configuration.
* `geo_blocking` - (Optional, Object) Region blocking configuration.
* `ip_acl_rules` - (Optional, Object) IP allowlist/blocklist rule list.
* `packet_filter_rules` - (Optional, Object) Packet feature filtering rule list.
* `port_acl_rules` - (Optional, Object) Port filtering rule list.
* `protocol_blocking` - (Optional, Object) Protocol blocking configuration.
* `speed_limit_rules` - (Optional, Object) Rate limiting rule list.
* `traffic_signature` - (Optional, Object) Traffic signature configuration.

The `connection_protection` object of `protection_policy` supports the following:

* `abnormal_connection_limit` - (Optional, Object) Source IP abnormal connection limit.
* `destination_ip_concurrent_connection_limit` - (Optional, Int) Destination IP concurrent connection limit. 0 means no limit (disabled), and a value greater than 0 enables the limit. New connections are limited once the limit is hit. Value range: [0, 4294967295].
* `destination_ip_new_connection_limit` - (Optional, Int) Destination IP new connection limit per second. 0 means no limit (disabled), and a value greater than 0 enables the limit. New connections are limited once the limit is hit. Value range: [0, 4294967295].
* `source_ip_concurrent_connection_limit` - (Optional, Int) Source IP concurrent connection limit. 0 means no limit (disabled), and a value greater than 0 enables the limit. New connections are limited once the limit is hit. Value range: [0, 4294967295].
* `source_ip_new_connection_limit` - (Optional, Int) Source IP new connection limit per second. 0 means no limit (disabled), and a value greater than 0 enables the limit. New connections are limited once the limit is hit. Value range: [0, 4294967295].

The `abnormal_connection_limit` object of `connection_protection` supports the following:

* `abnormal_connect_condition` - (Optional, Object) Abnormal connection determination conditions. A connection is counted as one abnormal statistic when any condition is met.
* `abnormal_connect_threshold` - (Optional, Int) Abnormal connection limit, which limits the number of abnormal connections of a single source IP at the same time. 0 means not enabled. Value range: [0, 4294967295].

The `abnormal_connect_condition` object of `abnormal_connection_limit` supports the following:

* `connect_timeout` - (Optional, Int) Connection timeout (seconds). 0 means no check. A connection that receives no data within the configured time is handled as an abnormal connection. Value range: [0, 65535].
* `empty_connection` - (Optional, String) Whether to enable empty connection protection. A client that holds a relatively large number of empty connections is handled as an abnormal connection. Valid values: `on` (enable), `off` (disable).
* `syn_count_threshold` - (Optional, Int) SYN ratio threshold (percentage). 0 means no check. A connection whose SYN packet ratio exceeds the configured ratio is handled as an abnormal connection. Value range: [0, 65535].
* `syn_ratio_threshold` - (Optional, Int) SYN ratio threshold (percentage). 0 means no check. A connection whose SYN packet ratio exceeds the configured ratio is handled as an abnormal connection. Value range: [0, 100].

The `default_protection` object of `protection_policy` supports the following:

* `sensitivity_level` - (Optional, String) DDoS protection level configuration, which determines the sensitivity of the scrubbing policy. Valid values: `high` (high sensitivity, the scrubbing policy is relatively strict and is recommended when attack traffic is passed through in normal mode), `medium` (medium sensitivity, the default value; the scrubbing policy fits most businesses and protects against common attacks), `low` (loose sensitivity, the scrubbing policy is relatively loose and only protects against attack packets with clear attack characteristics).

The `geo_blocking` object of `protection_policy` supports the following:

* `geo_code` - (Optional, List) Blocked region list. Two-letter codes of the ISO 3166-1 alpha-2 standard are used.

The `ip_acl_rules` object of `protection_policy` supports the following:

* `rules` - (Optional, List) IP allowlist/blocklist rule list.

The `rules` object of `ip_acl_rules` supports the following:

* `action` - (Optional, String) Action. Valid values: `drop` (blocklist, namely block), `allow` (allowlist, namely allow).
* `ips` - (Optional, List) IP list. Supported formats: IPv4, IPv6 and CIDR.

The `packet_filter_rules` object of `protection_policy` supports the following:

* `rules` - (Optional, List) Feature filtering rule list.

The `rules` object of `packet_filter_rules` supports the following:

* `action` - (Optional, String) Action executed after a match. Valid values: `drop` (drop), `allow` (allow), `drop_and_block` (drop and block), `forward` (continue protection, namely continue with the next protection sub-policy instead of the other rules of feature filtering).
* `destination_port_range` - (Optional, Object) Destination port range.
* `packet_filter_conditions` - (Optional, List) Packet matching condition list.
* `packet_size_range` - (Optional, Object) Packet length range.
* `protocol` - (Optional, String) Protocol type. Valid values: `tcp` (TCP protocol), `udp` (UDP protocol), `all` (all protocols).
* `source_port_range` - (Optional, Object) Source port range.

The `destination_port_range` object of `rules` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `packet_filter_conditions` object of `rules` supports the following:

* `content` - (Optional, Object) Packet matching content.
* `match_begin` - (Optional, String) Start position of packet matching. Valid values: `ip_header` (match from the IP header), `transport_header` (match from the TCP/UDP header), `payload` (match from the application layer payload).

The `content` object of `packet_filter_conditions` supports the following:

* `depth` - (Optional, Int) Check depth, namely the maximum number of bytes to check from `offset`. Value range: [0, 1500]. Unit: byte.
* `offset` - (Optional, Int) Start offset of matching, calculated from the matching start position (`match_begin`). Value range: [0, 1500]. Unit: byte.
* `type` - (Optional, String) Format type of the matching value. Valid values: `string` (plain string), `hex` (hexadecimal string).
* `value` - (Optional, String) Matching value. When `type` is `string` it is a plain string, for example `GET /index`; when `type` is `hex` it is a hexadecimal string, for example `0x7e2f68656c6c6f`.

The `packet_size_range` object of `rules` supports the following:

* `max` - (Optional, Int) Maximum value.
* `min` - (Optional, Int) Minimum value. It means a single value when it is the same as `max`.

The `source_port_range` object of `rules` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `port_acl_rules` object of `protection_policy` supports the following:

* `rules` - (Optional, List) Port filtering rule list.

The `rules` object of `port_acl_rules` supports the following:

* `action` - (Optional, String) Action. Valid values: `drop` (drop), `allow` (allow), `forward` (continue protection, namely continue with the next protection sub-policy module instead of the other rules of port filtering).
* `destination_port_range` - (Optional, Object) Destination port range.
* `protocol` - (Optional, String) Protocol type. Valid values: `all` (all protocols), `tcp` (TCP protocol), `udp` (UDP protocol).
* `source_port_range` - (Optional, Object) Source port range.

The `destination_port_range` object of `rules` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `source_port_range` object of `rules` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `protocol_blocking` object of `protection_policy` supports the following:

* `icmp_protocol` - (Optional, String) ICMP protocol blocking. Valid values: `on` (enable), `off` (disable).
* `other_protocol` - (Optional, String) Blocking of the other protocols (the protocols other than TCP/UDP/ICMP). Valid values: `on` (enable), `off` (disable).
* `tcp_protocol` - (Optional, String) TCP protocol blocking. Valid values: `on` (enable), `off` (disable).
* `udp_protocol` - (Optional, String) UDP protocol blocking. Valid values: `on` (enable), `off` (disable).

The `speed_limit_rules` object of `protection_policy` supports the following:

* `rules` - (Optional, List) Port rate limiting rule list.

The `rules` object of `speed_limit_rules` supports the following:

* `bandwidth_limit` - (Optional, Int) Traffic bandwidth limit. Value range: [0, 4294967295]. Unit: bps. 0 means no limit. At least one of `bandwidth_limit` and `packet_rate_limit` must be set to a value greater than 0.
* `destination_port_ranges` - (Optional, List) Destination port range list.
* `ip_protocol_numbers` - (Optional, List) IP protocol numbers. Refer to the IP protocol number list. Format: numbers in the range of 0-255. A single IP protocol number and an IP protocol number range are supported. `0-255` means all protocols.
* `mode` - (Optional, String) Rate limiting statistics dimension. Valid values: `destination_ip` (statistics by destination IP), `source_destination_ip` (statistics by source IP + destination IP).
* `packet_rate_limit` - (Optional, Int) Packet rate limit. Value range: [0, 4294967295]. Unit: pps. 0 means no limit. At least one of `bandwidth_limit` and `packet_rate_limit` must be set to a value greater than 0.

The `destination_port_ranges` object of `rules` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `traffic_signature` object of `protection_policy` supports the following:

* `switch` - (Optional, String) Traffic signature configuration switch.
* `tcp_check_port_ranges` - (Optional, List) Port ranges checked for the TCP protocol. Multiple ports or port ranges can be entered.
* `tcp_traffic_signature_offset` - (Optional, Int) Start offset of the signature in the packet payload under the TCP protocol. An offset of 0 to 100 bytes is supported. Default value: 0.
* `traffic_signature_keys` - (Optional, List) Traffic signature keys.
* `udp_check_port_ranges` - (Optional, List) Port ranges checked for the UDP protocol. Multiple ports or port ranges can be entered.
* `udp_traffic_signature_offset` - (Optional, Int) Start offset of the signature in the packet payload under the UDP protocol. An offset of 0 to 100 bytes is supported. Default value: 0.

The `tcp_check_port_ranges` object of `traffic_signature` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

The `udp_check_port_ranges` object of `traffic_signature` supports the following:

* `from_port` - (Optional, Int) Start port. Value range: [1, 65535]. It means a single port when it is the same as `to_port`.
* `to_port` - (Optional, Int) End port. Value range: [1, 65535].

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the protection policy, same as the locator attribute.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeDDoSProtectionPolicy](https://www.tencentcloud.com/document/api/1213/86664)
  - [ModifyDDoSProtectionPolicy](https://www.tencentcloud.com/document/api/1213/86663)
* Read: [DescribeDDoSProtectionPolicy](https://www.tencentcloud.com/document/api/1213/86664)
* Update:
  - [DescribeDDoSProtectionPolicy](https://www.tencentcloud.com/document/api/1213/86664)
  - [ModifyDDoSProtectionPolicy](https://www.tencentcloud.com/document/api/1213/86663)

## Import

Anti-DDoS resource protections can be imported using the id, e.g.

```
terraform import tencentcloud_antiddos_resource_protections.example prot-3t4pafh3u10f
```

