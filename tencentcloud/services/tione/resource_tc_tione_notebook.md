Provides a resource to manage a TI-ONE notebook.

Example Usage

```hcl
resource "tencentcloud_tione_notebook" "example" {
  name        = "tf-example-notebook"
  charge_type = "POSTPAID_BY_HOUR"

  resource_conf = {
    instance_type = "TI.S.LARGE.POST"
  }

  log_enable             = true
  root_access            = true
  auto_stopping          = true
  direct_internet_access = true
  volume_source_type     = "CLOUD_SSD"
  volume_size_in_gb      = 50

  tags = [
    {
      tag_key   = "env"
      tag_value = "prod"
    },
  ]

  description = "created by terraform"

  timeouts {
    create = "30m"
  }
}
```

Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example nb-1188415493581985152
```
