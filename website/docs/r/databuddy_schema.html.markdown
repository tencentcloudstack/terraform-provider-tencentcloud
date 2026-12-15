---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_schema"
sidebar_current: "docs-tencentcloud-resource-databuddy_schema"
description: |-
  Provides a resource to manage a DataBuddy schema.
---

# tencentcloud_databuddy_schema

Provides a resource to manage a DataBuddy schema.

## Example Usage

```hcl
resource "tencentcloud_databuddy_schema" "example" {
  workspace_id   = "17973170604763378"
  catalog_name   = "tf-example_catalog"
  name           = "tf-example_schema"
  comment        = "schema created by terraform"
  connection_id  = "conn-12345678"
  catalog_source = "METALAKE"
}
```

## Argument Reference

The following arguments are supported:

* `catalog_name` - (Required, String) Catalog name.
* `name` - (Required, String) Schema name.
* `workspace_id` - (Required, String) Unique ID of the workspace where the call is made.
* `catalog_source` - (Optional, String) Data catalog source, optional (a new field in the Setats converged edition). Values: METALAKE (professional edition tclake) / CONNECTION (analytics edition Linked Catalog) / SETATS (Setats metadata). Routing priority: explicit non-empty CatalogSource > non-empty ConnectionId (treated as CONNECTION) > default METALAKE; when CatalogSource is non-empty, ConnectionId is ignored. Changing this attribute recreates the resource.
* `comment` - (Optional, String) Description. NOTE: this field may return null, indicating that no valid value can be obtained.
* `connection_id` - (Optional, String) Data source connection ID, optional (a new field in the converged edition). Analytics edition catalogs do not support creating a schema; a non-empty value returns the ANA_CATALOG_NOT_SUPPORTED error from the server. Obtain it through the ListConnections API. Changing this attribute recreates the resource.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateSchema](https://www.tencentcloud.com/document/api/1332/84790)
  - [GetSchema](https://www.tencentcloud.com/document/api/1332/87112)
* Read: [GetSchema](https://www.tencentcloud.com/document/api/1332/87112)
* Update:
  - [GetSchema](https://www.tencentcloud.com/document/api/1332/87112)
  - [UpdateSchema](https://www.tencentcloud.com/document/api/1332/87095)
* Delete: [DeleteSchema](https://www.tencentcloud.com/document/api/1332/84788)

## Import

DataBuddy schema can be imported using the composite id `workspace_id#catalog_name#name`, e.g.

```
terraform import tencentcloud_databuddy_schema.example 17973170604763378#tf-example_catalog#tf-example_schema
```

