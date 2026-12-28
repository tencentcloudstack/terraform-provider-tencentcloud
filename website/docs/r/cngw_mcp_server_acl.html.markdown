---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_mcp_server_acl"
sidebar_current: "docs-tencentcloud-resource-cngw_mcp_server_acl"
description: |-
  Provides a resource to manage the MCP server ACL configuration on a CNGW gateway. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerACL API, read calls DescribeCloudNativeAPIGatewayMCPServerACL. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.
---

# tencentcloud_cngw_mcp_server_acl

Provides a resource to manage the MCP server ACL configuration on a CNGW gateway. Create and update both call the ModifyCloudNativeAPIGatewayMCPServerACL API, read calls DescribeCloudNativeAPIGatewayMCPServerACL. Destroying this resource only removes it from state; the cloud-side configuration lives and dies with its MCP server.

## Example Usage

```hcl
resource "tencentcloud_cngw_mcp_server_acl" "example" {
  gateway_id             = "gateway-lgx7bdt1"
  server_id              = "df9e26e5b6e948c9bccd8f2f1d2303bd"
  acl_type               = "Allow"
  acl_consumer_ids       = ["consumer-12345"]
  acl_consumer_group_ids = ["consumer-group-12345"]
}
```

## Argument Reference

The following arguments are supported:

* `acl_type` - (Required, String) ACL type. Enumeration values: None: Disable; Allow: Allowlist; Deny: Blocklist Default value: None.
* `gateway_id` - (Required, String) Gateway instance ID.
* `server_id` - (Required, String) MCP service ID.
* `acl_consumer_group_ids` - (Optional, Set) List of consumer group IDs to associate.
* `acl_consumer_ids` - (Optional, Set) List of consumer IDs to associate.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `<GatewayId>#<ServerId>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeCloudNativeAPIGatewayMCPServerACL](https://www.tencentcloud.com/document/api/1310/87429)
  - [ModifyCloudNativeAPIGatewayMCPServerACL](https://www.tencentcloud.com/document/api/1310/87416)
* Read: [DescribeCloudNativeAPIGatewayMCPServerACL](https://www.tencentcloud.com/document/api/1310/87429)
* Update:
  - [DescribeCloudNativeAPIGatewayMCPServerACL](https://www.tencentcloud.com/document/api/1310/87429)
  - [ModifyCloudNativeAPIGatewayMCPServerACL](https://www.tencentcloud.com/document/api/1310/87416)

## Import

Cngw mcp server ACL can be imported using the composite id gateway_id#server_id, e.g.

```
terraform import tencentcloud_cngw_mcp_server_acl.example gateway-lgx7bdt1#df9e26e5b6e948c9bccd8f2f1d2303bd
```

