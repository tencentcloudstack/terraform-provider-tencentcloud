Provides a resource to manage a TI-ONE notebook.

Example Usage

```hcl
resource "tencentcloud_tione_notebook" "example" {
  name                   = "tf-example-notebook"
  charge_type            = "POSTPAID_BY_HOUR"
  log_enable             = false
  root_access            = true
  auto_stopping          = true
  direct_internet_access = false

  resource_conf = {
    instance_type = "TI.S.LARGE.POST"
  }

  image_info = {
    image_type = "PreSet"
    image_url  = "ti-registry.example.com/tione/tione-notebook:latest"
  }

  volume_source_type = "FREE"
  volume_size_in_gb  = 20

  desired_state = "START"

  tags = [{
    tag_key   = "createdBy"
    tag_value = "terraform"
  }]
}
```

Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example nb-123456789
```
