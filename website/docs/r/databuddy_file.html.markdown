---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_file"
sidebar_current: "docs-tencentcloud-resource-databuddy_file"
description: |-
  Provides a resource to manage a DataBuddy code file.
---

# tencentcloud_databuddy_file

Provides a resource to manage a DataBuddy code file.

## Example Usage

```hcl
resource "tencentcloud_databuddy_file" "example" {
  workspace_id       = "wsp-gz1un0f0"
  file_name          = "tf-example.py"
  parent_folder_path = "/etl/daily"
  file_type          = "FILE"
  file_config = {
    resource_id     = "cr-12345"
    default_catalog = "catalog_a"
    default_schema  = "schema_a"
    sql_syntax      = "spark"
  }
  storage = {
    storage_type = 0
    content      = "print('hello')"
  }
}
```

## Argument Reference

The following arguments are supported:

* `file_name` - (Required, String) File name with extension, at most 255 bytes. It cannot start or end with `.` or `..`, and cannot contain spaces or control characters.
* `workspace_id` - (Required, String) Workspace ID. Source: WorkspaceId returned by the ListWorkspaces API.
* `bundle_id` - (Optional, String) Bound BundleId. Source: BundleId returned by the ListBundles API. NOTE: this field may return null, indicating that no valid value can be obtained.
* `bundle_info` - (Optional, String) Bound BundleInfo, JSON string. NOTE: this field may return null, indicating that no valid value can be obtained.
* `extract_archive` - (Optional, Bool) Whether to asynchronously extract the ZIP file in Storage to create the file, default false. When true, the asynchronous job is managed by Workspace for its entire lifecycle and the response only returns job information through AsyncOperation (FileId is empty); job progress queries are implemented by the platform WebSocket API and are not defined in this protocol.
* `file_config` - (Optional, Object) File runtime configuration.
* `file_type` - (Optional, String) File type. Valid values: FILE (normal file/script), NOTEBOOK_FILE (Notebook), SQL_FILE (SQL file). Corresponds to EntityType in common/domain/entity.proto.
* `parent_folder_path` - (Optional, String) Parent folder path, starting with / and without a trailing /. Pass / for the root directory. Source: Path returned by the ListFiles API.
* `storage` - (Optional, Object) Initial file content. When not passed, default content is generated according to FileType.

The `file_config` object supports the following:

* `advance_config` - (Optional, String) Advanced configuration, JSON string. NOTE: this field may return null, indicating that no valid value can be obtained.
* `cluster_id` - (Optional, String) Platform cluster ID. NOTE: this field may return null, indicating that no valid value can be obtained.
* `default_catalog_source` - (Optional, String) Source type of the default catalog, used to distinguish which catalog system the default catalog belongs to. Optional. Maximum length 32. Valid values: METALAKE - TC Catalog (metadata lake catalog); SETATS - Setats Catalog. When empty or invalid, the backend falls back to METALAKE. NOTE: this field may return null, indicating that no valid value can be obtained.
* `default_catalog` - (Optional, String) Default catalog. NOTE: this field may return null, indicating that no valid value can be obtained.
* `default_schema` - (Optional, String) Default schema. NOTE: this field may return null, indicating that no valid value can be obtained.
* `extra_params` - (Optional, String) Extended parameters, JSON string. NOTE: this field may return null, indicating that no valid value can be obtained.
* `params` - (Optional, String) Advanced runtime parameters used for variable substitution, map-json String,String. NOTE: this field may return null, indicating that no valid value can be obtained.
* `resource_id` - (Optional, String) Execution resource ID. Source: ResourceId returned by the ListComputeResources API. NOTE: this field may return null, indicating that no valid value can be obtained.
* `sql_syntax` - (Optional, String) SQL script syntax flag. NOTE: this field may return null, indicating that no valid value can be obtained.
* `widgets` - (Optional, String) Notebook interactive widget definitions, JSON string. NOTE: this field may return null, indicating that no valid value can be obtained.

The `storage` object supports the following:

* `content` - (Optional, String) File content.
* `storage_path` - (Optional, String) Storage path.
* `storage_type` - (Optional, Int) Storage type.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

The `file_config` object exports the following:

* `output_conf` - Output configuration of each cell. Returned only by the Get response and ignored in requests.
  * `cell_id` - Cell ID. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `dashboard_conf` - Dashboard chart configuration, JSON string. NOTE: this field may return null, indicating that no valid value can be obtained.
  * `output_path` - Presigned download link of the execution result file. NOTE: this field may return null, indicating that no valid value can be obtained.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateFile](https://www.tencentcloud.com/document/api/1332/84769)
  - [GetFile](https://www.tencentcloud.com/document/api/1332/84765)
  - [GetFileContent](https://www.tencentcloud.com/search/?wd=GetFileContent&type=document&lang=en)
* Read:
  - [GetFile](https://www.tencentcloud.com/document/api/1332/84765)
  - [GetFileContent](https://www.tencentcloud.com/search/?wd=GetFileContent&type=document&lang=en)
* Update:
  - [GetFile](https://www.tencentcloud.com/document/api/1332/84765)
  - [GetFileContent](https://www.tencentcloud.com/search/?wd=GetFileContent&type=document&lang=en)
  - [UpdateFile](https://www.tencentcloud.com/document/api/1332/84762)
* Delete: [DeleteFile](https://www.tencentcloud.com/document/api/1332/84767)

## Import

DataBuddy file can be imported using the composite id `workspace_id#file_id`, e.g.

```
terraform import tencentcloud_databuddy_file.example wsp-gz1un0f0#file-12345
```

