---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_query"
sidebar_current: "docs-tencentcloud-resource-databuddy_query"
description: |-
  Provides a resource to manage a DataBuddy SQL script.
---

# tencentcloud_databuddy_query

Provides a resource to manage a DataBuddy SQL script.

## Example Usage

```hcl
resource "tencentcloud_databuddy_query" "example" {
  workspace_id     = "wsp-gz1un0f0"
  query_name       = "tf-example-sql"
  parent_folder_id = "folder-12345"
  query_config = {
    default_catalog = "catalog_a"
    sql_syntax      = "SPARK_SQL"
    cluster_id      = "cluster-12345"
  }
  storage = {
    content      = "c2VsZWN0IDE="
    storage_path = "/aaa/bbb/ccc.sql"
    storage_type = 1
  }
}
```

## Argument Reference

The following arguments are supported:

* `parent_folder_id` - (Required, String) Parent folder ID. An empty string means the root directory. Source: FileId returned by the ListFiles API.
* `query_name` - (Required, String) SQL script name, required.
* `workspace_id` - (Required, String) Workspace ID, required.
* `query_config` - (Optional, Object) SQL script configuration.
* `storage` - (Optional, Object) SQL script storage information.

The `query_config` object supports the following:

* `advance_config` - (Optional, String) SQL script advanced configuration, base64. Note: this field may return null, indicating that no valid value can be obtained.
* `cluster_id` - (Optional, String) Platform cluster ID. Note: this field may return null, indicating that no valid value can be obtained.
* `default_catalog_source` - (Optional, String) Source type of the default catalog, optional. Maximum length 32. Valid values: METALAKE - TC Catalog; SETATS - Setats Catalog. When empty or invalid, the backend falls back to METALAKE. Note: this field may return null, indicating that no valid value can be obtained.
* `default_catalog` - (Optional, String) Default catalog of the SQL script. Note: this field may return null, indicating that no valid value can be obtained.
* `default_schema` - (Optional, String) Default schema of the SQL script. Note: this field may return null, indicating that no valid value can be obtained.
* `extra_params` - (Optional, String) Extra parameters of the SQL script, JSON string. Note: this field may return null, indicating that no valid value can be obtained.
* `params` - (Optional, String) Parameter information of the SQL script, JSON string. Note: this field may return null, indicating that no valid value can be obtained.
* `resource_id` - (Optional, String) ID of the resource group bound to the SQL script. Note: this field may return null, indicating that no valid value can be obtained.
* `sql_syntax` - (Optional, String) SQL script syntax tag. Note: this field may return null, indicating that no valid value can be obtained.

The `storage` object supports the following:

* `content` - (Optional, String) SQL script content. Content must be passed as base64.
* `storage_path` - (Optional, String) Storage path.
* `storage_type` - (Optional, Int) Storage type. Valid values: 1 - file content carried in the read/write request; 2 - stored in COS.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateQuery](https://www.tencentcloud.com/document/api/1332/87090)
  - [GetQuery](https://www.tencentcloud.com/document/api/1332/87088)
  - [UpdateQuery](https://www.tencentcloud.com/document/api/1332/87082)
* Read: [GetQuery](https://www.tencentcloud.com/document/api/1332/87088)
* Update:
  - [GetQuery](https://www.tencentcloud.com/document/api/1332/87088)
  - [UpdateQuery](https://www.tencentcloud.com/document/api/1332/87082)
* Delete: [DeleteQuery](https://www.tencentcloud.com/document/api/1332/87089)

## Import

Databuddy query can be imported using the composite id workspace_id#query_id, e.g.

```
terraform import tencentcloud_databuddy_query.example wsp-gz1un0f0#qry-12345
```

