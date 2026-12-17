Provides a resource to manage a TI-ONE training task. Creation polls DescribeTrainingTask until the task reaches a running or terminal state; the cloud has no update API, so every configuration change replaces the task; destroy calls DeleteTrainingTask.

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
  framework_name        = "PYTORCH"
  framework_version     = "1.9"
  framework_environment = "torch1.9-py3.8-cuda11.1-gpu"
  training_mode         = "DDP"
  tags = [
    {
      tag_key   = "CreatedBy"
      tag_value = "Terraform"
    },
  ]
  start_cmd_info = {
    start_cmd = "python train.py"
  }
  data_configs = [
    {
      mapping_path     = "/data/training"
      data_source_type = "COS"
      cos_source = {
        bucket = "tf-example-bucket"
        region = "ap-guangzhou"
        paths  = ["/data/training/"]
      }
    },
  ]
  output = {
    bucket = "tf-example-bucket"
    region = "ap-guangzhou"
    paths  = ["/output/"]
  }
  log_enable = true
  remark     = "created by terraform"

  timeouts {
    create = "30m"
  }
}
```

Import

Tione training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-23091792777383936
```
