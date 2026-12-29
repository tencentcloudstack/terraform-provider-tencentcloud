Provides a resource to manage a TI-ONE model service.

Example Usage

```hcl
resource "tencentcloud_tione_model_service" "example" {
  ti_project_id       = "project-12345"
  service_group_name  = "tf-example-service"
  service_description = "created by terraform"
  charge_type         = "POSTPAID_BY_HOUR"
  instance_type       = "TI.S.MEDIUM.POST"
  scale_mode          = "MANUAL"
  replicas            = 1
  service_port        = 8501
  deploy_type         = "STANDARD"

  model_info = {
    model_version_id = "mv-12345"
    model_source     = "COS"
    cos_path_info = {
      bucket = "tf-example-bucket"
      region = "ap-guangzhou"
      paths  = ["model/"]
    }
  }

  image_info = {
    image_type = "TCR"
    image_url  = "ccr.ccs.tencentyun.com/tf-example/inference:latest"
  }

  env = [
    {
      name       = "MODEL_NAME"
      value      = "tf-example"
      is_private = false
    },
  ]

  resources = {
    cpu    = 2000
    memory = 4096
  }

  log_enable           = false
  authorization_enable = false

  timeouts {
    create = "30m"
    update = "30m"
  }
}
```

Import

TI-ONE model service can be imported using the id, e.g.

```
terraform import tencentcloud_tione_model_service.example svc-12345
```
