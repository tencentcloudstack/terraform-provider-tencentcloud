Provides a resource to manage a DataBuddy folder.

Example Usage

```hcl
resource "tencentcloud_databuddy_folder" "example" {
  workspace_id = "17973170604763378"
  folder_name  = "tf-example-folder"
  folder_type  = "FOLDER"
  parent_folder = {
    folder_id = "920697039512612864"
  }
}
```

Import

DataBuddy folder can be imported using the composite id workspace_id#folder_id, e.g.

```
terraform import tencentcloud_databuddy_folder.example 17973170604763378#920697039512612865
```
