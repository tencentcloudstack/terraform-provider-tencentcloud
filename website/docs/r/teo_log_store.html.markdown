---
subcategory: "TencentCloud EdgeOne(TEO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_teo_log_store"
sidebar_current: "docs-tencentcloud-resource-teo_log_store"
description: |-
  Provides a resource to manage a TEO log store.
---

# tencentcloud_teo_log_store

Provides a resource to manage a TEO log store.

## Example Usage

```hcl
resource "tencentcloud_teo_log_store" "example" {
  zone_id        = "zone-3qcox8or8ccl"
  log_type       = "l7-access-logs"
  area           = "mainland"
  retention_days = 31
}
```

## Argument Reference

The following arguments are supported:

* `area` - (Required, String) Data region. Valid values: mainland: Chinese mainland; overseas: Global (excluding the Chinese mainland).
* `log_type` - (Required, String) Log type. Valid values: l7-access-logs: Layer-7 access logs; web-attack: Managed rule logs.
* `retention_days` - (Required, Int) The retention period of logs in the log repository, in the unit of days. Valid values: 31; 183; 365. Note: After the log retention period is modified, both existing logs and new logs will be evicted according to the modified retention period, which takes effect in about 24 hours. You cannot modify the retention period again before the previous modification takes effect. Modify it with caution.
* `zone_id` - (Required, String) ID of the site to which the log store belongs.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateLogStore](https://www.tencentcloud.com/search/?wd=CreateLogStore&type=document&lang=en)
  - [DescribeLogStores](https://www.tencentcloud.com/search/?wd=DescribeLogStores&type=document&lang=en)
* Read: [DescribeLogStores](https://www.tencentcloud.com/search/?wd=DescribeLogStores&type=document&lang=en)
* Update:
  - [DescribeLogStores](https://www.tencentcloud.com/search/?wd=DescribeLogStores&type=document&lang=en)
  - [ModifyLogStore](https://www.tencentcloud.com/search/?wd=ModifyLogStore&type=document&lang=en)
* Delete: [DeleteLogStore](https://www.tencentcloud.com/search/?wd=DeleteLogStore&type=document&lang=en)

## Import

TEO log store can be imported using the id, e.g.

```
terraform import tencentcloud_teo_log_store.example 06b54125-f624-421c-b577-dcf12fa077f8
```

