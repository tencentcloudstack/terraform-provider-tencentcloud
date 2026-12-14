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

* `name` - (Required, String) Protection instance name. Input limit: The protection instance name can contain up to 60 characters and must be unique under the same root account.
* `protection_level` - (Optional, String) Protection level of the protection instance. Valid values: `advanced`: Advanced protection; `ultimate`: Ultimate protection, available only when the current root account has subscribed to any protection capacity add-on. Available protection levels vary by subscription plan, and the types of protected resources and protection capacity that can be connected also vary accordingly. For details, see DDoS Protection Capacity Description.
* `tags` - (Optional, List) Tag. It is used for permission control and cost allocation of protection instances. You need to first create the corresponding tag in the Tag Console before you can pass in the tag key and tag value here.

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

