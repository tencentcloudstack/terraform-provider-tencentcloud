Provides a resource to manage the DDoS protection policy of an Anti-DDoS protection instance.

Example Usage

```hcl
resource "tencentcloud_antiddos_resource_protections" "example" {
  protection_id = "prot-3t4pafh3u10f"
  protection_policy = {
    default_protection = {
      sensitivity_level = "medium"
    }

    ip_acl_rules = {
      rules = [
        {
          action = "drop"
          ips    = ["1.1.1.1", "2.2.2.0/24"]
        }
      ]
    }

    port_acl_rules = {
      rules = [
        {
          source_port_range = {
            from_port = 20
            to_port   = 20
          }
          destination_port_range = {
            from_port = 80
            to_port   = 80
          }
          protocol = "tcp"
          action   = "drop"
        }
      ]
    }

    geo_blocking = {
      geo_code = ["AF"]
    }

    protocol_blocking = {
      tcp_protocol   = "off"
      udp_protocol   = "on"
      icmp_protocol  = "off"
      other_protocol = "off"
    }

    connection_protection = {
      source_ip_new_connection_limit        = 100
      source_ip_concurrent_connection_limit = 0
      destination_ip_new_connection_limit   = 0
      destination_ip_concurrent_connection_limit = 0
      abnormal_connection_limit = {
        abnormal_connect_threshold = 0
        abnormal_connect_condition = {
          syn_ratio_threshold = 0
          syn_count_threshold = 0
          connect_timeout     = 0
          empty_connection    = "off"
        }
      }
    }
  }
}
```

Import

Anti-DDoS resource protections can be imported using the id, e.g.

```
terraform import tencentcloud_antiddos_resource_protections.example prot-3t4pafh3u10f
```
