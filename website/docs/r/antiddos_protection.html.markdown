---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_protection"
sidebar_current: "docs-tencentcloud-resource-antiddos_protection"
description: |-
  Provides a resource to manage an Anti-DDoS protection instance.
---

# tencentcloud_antiddos_protection

Provides a resource to manage an Anti-DDoS protection instance.

## Example Usage

```hcl
resource "tencentcloud_antiddos_protection" "example" {
  name             = "tf-example-protection"
  protection_level = "advanced"
  tags = [
    {
      tag_key   = "env"
      tag_value = "test"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) Protection instance name. Input limit: the name can be up to 60 characters long, and it must be unique within the same main account.
* `protection_level` - (Optional, String) Protection level of the protection instance. Valid values: `advanced` (enhanced protection), `ultimate` (premium protection, only available when the current main account has subscribed to any extension pack). Different subscription plans provide different protection levels, and the protected resource types and protection capacity differ accordingly. For details, see the DDoS protection capacity description documentation.
* `tags` - (Optional, List) Tags. Used for permission control and billing of the protection instance. The tags must first be created in the tag console before the tag key and tag value can be passed in here.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the protection instance.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateProtection](https://www.tencentcloud.com/document/api/1213/86639)
  - [DescribeProtections](https://www.tencentcloud.com/document/api/1213/86637)
* Read: [DescribeProtections](https://www.tencentcloud.com/document/api/1213/86637)
* Update:
  - [DescribeProtections](https://www.tencentcloud.com/document/api/1213/86637)
  - [ModifyProtection](https://www.tencentcloud.com/document/api/1213/86636)
* Delete: [DeleteProtection](https://www.tencentcloud.com/document/api/1213/86638)

## Import

Anti-DDoS protection instance can be imported using the id, e.g.

```
terraform import tencentcloud_antiddos_protection.example bgp-12345
```

