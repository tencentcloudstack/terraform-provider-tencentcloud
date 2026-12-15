Provides a resource to manage a TI-ONE model service.

Example Usage

```hcl
resource "tencentcloud_tione_model_service" "example" {
  service_group_name  = "tf-example-model-service"
  service_description = "created by terraform"
  charge_type         = "POSTPAID_BY_HOUR"
  instance_type       = "TI.S.MEDIUM.POST"
  replicas            = 1
  model_info = {
    model_version_id = "mv-12345"
  }
  resources = {
    cpu    = 2000
    memory = 4096
  }
  tags = [
    {
      tag_key   = "tf-example"
      tag_value = "tf-example-value"
    },
  ]
}
```

Import

Tione model service can be imported using the id, e.g.

```
terraform import tencentcloud_tione_model_service.example msvc-12345
```
