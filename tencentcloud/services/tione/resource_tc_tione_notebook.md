Provides a resource to manage a TIONE notebook.

Example Usage

```hcl
resource "tencentcloud_tione_notebook" "example" {
  name        = "tf-example-notebook"
  charge_type = "POSTPAID_BY_HOUR"
  resource_conf = {
    instance_type = "TI.S.2XLARGE16.POST"
  }
  log_enable             = true
  root_access            = true
  auto_stopping          = true
  direct_internet_access = false
  volume_source_type     = "CLOUD_PREMIUM"
  volume_size_in_gb      = 50
  automatic_stop_time    = 1
  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]
  description = "notebook managed by terraform"
}
```

Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example notebook-xxxx
```
