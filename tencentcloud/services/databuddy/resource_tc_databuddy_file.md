Provides a resource to manage a DataBuddy code file.

Example Usage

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

Import

DataBuddy file can be imported using the composite id `workspace_id#file_id`, e.g.

```
terraform import tencentcloud_databuddy_file.example wsp-gz1un0f0#file-12345
```
