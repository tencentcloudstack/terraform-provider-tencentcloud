---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_system_security_policies"
sidebar_current: "docs-tencentcloud-data_source-alb_system_security_policies"
description: |-
  Use this data source to query the list of ALB system security policies.
---

# tencentcloud_alb_system_security_policies

Use this data source to query the list of ALB system security policies.

## Example Usage

```hcl
data "tencentcloud_alb_system_security_policies" "example" {
}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `tag_key` - Tag key.
    * `tag_value` - Tag value.
  * `ciphers` - Set of supported cipher suites. Supported encryption suite, which depends on the TLSVersions value. Cipher only needs to be supported by any passed-in TLSVersions. Description: If TLSv1.3 is selected, the Cipher list must contain ciphers supported by TLSv1.3. Call the DescribeSecurityPolicyCapabilities API to get the supported encryption suite list. The order of the returned cipher suites is not significant.
  * `create_time` - Creation time.
  * `security_policy_id` - Security policy ID. System security policies use fixed names such as tls-cipher-policy(default); the tls- followed by 8 alphanumeric characters format only applies to custom security policies.
  * `security_policy_name` - Security policy name. It must be 2-128 English or Chinese characters, starting with letters or Chinese characters. It can consist of digits, half-width periods (.), underscores (_), and dashes (-).
  * `status` - Security policy status. The current API most often returns Active, which means the security policy is in available status.
  * `tags` - Tag information.
  * `tls_versions` - Set of supported TLS protocol versions. Optional values include: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3. The order of the returned versions is not significant.
* `id` - ID of the data source, a random token.
* `security_policies` - List of system security policies.


