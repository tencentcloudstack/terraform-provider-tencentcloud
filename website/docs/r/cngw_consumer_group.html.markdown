---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_consumer_group"
sidebar_current: "docs-tencentcloud-resource-cngw_consumer_group"
description: |-
  Provides a resource to manage a CNGW consumer group.
---

# tencentcloud_cngw_consumer_group

Provides a resource to manage a CNGW consumer group.

## Example Usage

```hcl
resource "tencentcloud_cngw_consumer_group" "example" {
  gateway_id  = "gateway-lgx7bdt1"
  name        = "tf-example"
  status      = "Enable"
  description = "remark."
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) Gateway instance id.
* `name` - (Required, String) Consumer group name, up to 60 characters. It must be unique within the same gateway.
* `status` - (Required, String) Enablement status. Enumeration values: Enable: Enable; Disable: Disable.
* `description` - (Optional, String) Consumer group description, up to 200 characters.
* `operation_source` - (Optional, String) Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.
* `parent_consumer_group_ids` - (Optional, List) Used only for CustomOrganization. 1-32 UUIDs of custom parent departments under the current gateway. Multiple parent relationships are fully retained. If omitted, the custom root is used. An empty array is invalid. Synced departments or unowned groups cannot be used. This field is not used for Legacy.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `bind_count` - Number of bound consumers.
* `consumer_group_id` - Consumer group ID.
* `create_time` - Creation time.
* `external_id` - Read-only external identifier of the retained organization department. Returned only for SoftDeleted objects. Used for subsequent deletion checks and not displayed on the basic information page.
* `id` - ID of the resource, in the format of `<GatewayId>#<ConsumerGroupId>`.
* `modify_time` - Update time yyyy-MM-dd hh:mm:ss.
* `source_type` - Resource type. Enumeration values: Public: Public; Private: Private; SourceDeleted: Source deleted.
* `sync_status` - Synchronization status. Enumeration values: Fail: Failed; Succes: Succeeded.
* `synced_version` - Synchronization version.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87480)
  - [DescribeCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87476)
* Read: [DescribeCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87476)
* Update:
  - [DescribeCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87476)
  - [ModifyCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87474)
* Delete: [DeleteCloudNativeAPIGatewayConsumerGroup](https://www.tencentcloud.com/document/api/1310/87478)

## Import

CNGW consumer group can be imported using the composite id `gateway_id#consumer_group_id`, e.g.

```
terraform import tencentcloud_cngw_consumer_group.example gateway-lgx7bdt1#cg-3f9a8f8f9d6e4a1b8c2d7e6f5a4b3c2d
```

