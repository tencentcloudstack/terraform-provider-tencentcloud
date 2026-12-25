---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_security_policy_capabilities"
sidebar_current: "docs-tencentcloud-data_source-alb_security_policy_capabilities"
description: |-
  Use this data source to query the security policy capabilities of ALB in the current region.
---

# tencentcloud_alb_security_policy_capabilities

Use this data source to query the security policy capabilities of ALB in the current region.

## Example Usage

```hcl
data "tencentcloud_alb_security_policy_capabilities" "example" {
}
```

## Argument Reference

The following arguments are supported:



## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `ciphers` - List of supported cipher suites.
  * `tls_version` - Supported TLS protocol versions. Optional values include: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3.
* `id` - ID of the data source, a random token.
* `security_policy_capabilities` - List of security policy configuration capabilities. Return all supported TLS versions and their corresponding encryption suite information in the current region. **Return content includes:** -Supported TLS protocol versions (for example, TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3). -List of cipher suites supported by each TLS version. **Usage scenario:** -Get optional encryption suites by calling this API before creating a security policy (CreateSecurityPolicy). -Before modifying the security policy (ModifySecurityPolicyAttributes), confirm the validity of the new configuration.


