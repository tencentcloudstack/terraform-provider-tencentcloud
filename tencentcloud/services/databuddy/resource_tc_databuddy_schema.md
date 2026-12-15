Provides a resource to manage a DataBuddy schema.

Example Usage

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

Import

DataBuddy schema can be imported using the composite id `workspace_id#catalog_name#name`, e.g.

```
terraform import tencentcloud_databuddy_schema.example 17973170604763378#tf-example_catalog#tf-example_schema
```
