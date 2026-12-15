Provides a resource to manage a DataBuddy SQL script.

Example Usage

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

Import

Databuddy query can be imported using the composite id workspace_id#query_id, e.g.

```
terraform import tencentcloud_databuddy_query.example wsp-gz1un0f0#qry-12345
```
