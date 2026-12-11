Provides a resource to manage the DDoS protection policy of an Anti-DDoS protection instance.

Example Usage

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

Import

Anti-DDoS resource protections can be imported using the id, e.g.

```
terraform import tencentcloud_antiddos_resource_protections.example prot-3t4pafh3u10f
```
