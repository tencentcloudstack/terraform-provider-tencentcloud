Provides a resource to manage a TI-ONE training task.

Example Usage

```hcl
resource "tencentcloud_tione_training_task" "example" {
  name        = "tf-example-training-task"
  charge_type = "POSTPAID_BY_HOUR"

  resource_config_infos = [
    {
      role          = "WORKER"
      instance_type = "TI.S.MEDIUM.POST"
      instance_num  = 1
    },
  ]

  framework_name    = "PYTORCH"
  framework_version = "1.9"

  output = {
    bucket = "tf-example-bucket"
    region = "ap-guangzhou"
    paths  = ["tf-example-output/"]
  }

  start_cmd_info = {
    start_cmd = "python train.py"
  }

  code_package_path = {
    bucket = "tf-example-bucket"
    region = "ap-guangzhou"
    paths  = ["tf-example-code.zip"]
  }

  service = "TRAIN"
}
```

Import

TI-ONE training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-12345
```
