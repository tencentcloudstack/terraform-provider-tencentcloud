---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_training_task"
sidebar_current: "docs-tencentcloud-resource-tione_training_task"
description: |-
  Provides a resource to manage a TI-ONE training task.
---

# tencentcloud_tione_training_task

Provides a resource to manage a TI-ONE training task.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `charge_type` - (Required, String) Billing mode. For example, PREPAID indicates yearly/monthly subscription (resource group). POSTPAID_BY_HOUR indicates pay-as-you-go mode.
* `name` - (Required, String) Training task name. The name cannot exceed 60 characters in length, and can contain only Chinese characters, letters, digits, underscores (_), and hyphens (-). It must start with a Chinese character, letter, or digit.
* `resource_config_infos` - (Required, List) Resource configuration. Specify the CVM instance specification ID and number of nodes. The API for querying the CVM instance specification ID is DescribeBillingSpecsPrice. For example, [{"Role":"WORKER", "InstanceType": "TI.S.MEDIUM.POST", "InstanceNum": 1}].
* `service` - (Required, String) Service type. TRAIN indicates task-based modeling, NOTEBOOK indicates Notebook, INFER indicates an online service, and BATCH indicates batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.
* `callback_url` - (Optional, String) Callback URL. This parameter is used for the asynchronous callback to create, start, or stop training tasks. For the callback format and content, see [[TI-ONE API Callback Description]](https://www.tencentcloud.com/document/product/851/84292?from_cn_redirect=1).
* `code_package_path` - (Optional, Object) COS code package path.
* `code_repos` - (Optional, List) Code repository configuration.
* `data_configs` - (Optional, List) Data configurations. This parameter depends on the DataSource field. The maximum number of configurations is 10.
* `data_source` - (Optional, String) Data source. For example, DATASET, COS, CFS, CFSTurbo, HDFS, and GooseFSx.
* `encoded_start_cmd_info` - (Optional, Object) Encoded task startup command. If StartCmdInfo is also configured, only this parameter takes effect.
* `end_time` - (Optional, String) Log query end time (an RFC3339-format time string). The start time and the end time must be both specified or both left empty. The default value is the current time.
* `envs` - (Optional, List) Environment Variables.
* `expose_network_config` - (Optional, Object) Network exposure configuration.
* `format` - (Optional, String) Log export data format. Valid values: json and csv. The default value is csv.
* `framework_environment` - (Optional, String) Training framework environment, which can be queried via the DescribeTrainingFrameworks API. For example, tf1.15-py3.7-cpu and torch1.9-py3.8-cuda11.1-gpu.
* `framework_name` - (Optional, String) Training framework name, which can be queried via the DescribeTrainingFrameworks API. For example, SPARK, PYSPARK, TENSORFLOW, and PYTORCH.
* `framework_version` - (Optional, String) Training framework version, which can be queried via the DescribeTrainingFrameworks API. For example, 1.15 and 1.9.
* `image_info` - (Optional, Object) Custom image information.
* `instance_id` - (Optional, String) Instance ID to query.
* `instance_type` - (Optional, String) Instance type.
* `job_category` - (Optional, String) Type of the task.
* `log_config` - (Optional, Object) CLS logging configuration.
* `log_enable` - (Optional, Bool) Indicates whether to report logs.
* `output` - (Optional, Object) COS training output path.
* `pod_name` - (Optional, String) Name of the Pod, that is, the Pod corresponding to the service to query. It corresponds to the Service parameter, and PodName is obtained in different ways depending on the Service type: for TRAIN, call the [DescribeTrainingTaskPods API](/document/product/851/75088) to query the training task pod list, and PodName is Response.PodNames; for NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, and PodName is Response.NotebookDetail.PodName; for INFER, call the [DescribeModelService API](/document/product/851/82287) to query the service details, and PodName is Response.Service.ServiceInfo.PodInfos; for BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList. Note: a trailing wildcard * is supported.
* `queues` - (Optional, Set) Queue ID.
* `remark` - (Optional, String) Remarks. The value of this parameter cannot exceed 1024 characters.
* `resource_group_id` - (Optional, String) ID of the prepaid dedicated resource group, which can be queried via the DescribeBillingResourceGroups API.
* `resource_supply_attribute` - (Optional, Object) Training Diagnostic Tool Configuration.
* `schedule_policy` - (Optional, Object) Scheduling policy configuration.
* `service_id` - (Optional, String) Service ID, corresponding to the Service parameter. ServiceId is obtained in different ways depending on the Service type: for TRAIN, call DescribeTrainingTask to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId; for NOTEBOOK, call DescribeNotebook and ServiceId is Response.NotebookDetail.PodName; for INFER, call DescribeModelServiceGroup and ServiceId is Response.ServiceGroup.Services.ServiceId; for BATCH, call DescribeBatchTask and ServiceId is Response.BatchTaskDetail.LatestInstanceId. When it is omitted, the provider derives it from the latest instance ID of the training task.
* `start_cmd_info` - (Optional, Object) Task startup command. Specify this parameter based on the task training mode. If the configuration fails due to special characters, use the EncodedStartCmdInfo parameter instead.
* `start_time` - (Optional, String) Log query start time (an RFC3339-format time string). The default value is one hour before the current time.
* `subnet_id` - (Optional, String) Subnet ID.
* `tags` - (Optional, Set) Tag configuration.
* `ti_project_id` - (Optional, String) TI Workspace ID. Used solely for the "Workspace" allowlist feature. To use this feature, please contact a TI administrator to enable allowlisting.
* `train_tool_config` - (Optional, Object) Train tool configuration.
* `training_mode` - (Optional, String) Training mode, which can be queried via the DescribeTrainingFrameworks API. For example, PS_WORKER, DDP, MPI, and HOROVOD.
* `tuning_parameters` - (Optional, String) Tuning parameters. The value of this parameter cannot exceed 2048 characters in length.
* `type` - (Optional, String) Log type. Valid values: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.
* `vpc_id` - (Optional, String) VPC Id.

The `code_package_path` object supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) COSFS custom mount parameters, used to override the default cosfs2 configuration.

The `code_repos` object supports the following:

* `id` - (Required, String) Code repository ID.
* `target_path` - (Required, String) Target address for the code repository download.

The `data_configs` object supports the following:

* `cbs_source` - (Optional, Object) CBS configuration information. Note: This field may return null, indicating that no valid values can be obtained.
* `cfs_source` - (Optional, Object) Data from CFS. Note: This field may return null, indicating that no valid values can be obtained.
* `cfs_turbo_source` - (Optional, Object) TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.
* `cos_source` - (Optional, Object) Data from COS. Note: This field may return null, indicating that no valid values can be obtained.
* `data_set_source` - (Optional, Object) Data from the data set. Note: This field may return null, indicating that no valid values can be obtained.
* `data_source_type` - (Optional, String) DATASET, COS, CFS, CFSTurbo, GooseFSx, HDFS, and WEDATA_HDFS Note: This field may return null, indicating that no valid values can be obtained.
* `data_source_usage` - (Optional, String) Storage purpose. Valid values: BUILTIN_CODE, BUILTIN_DATA, BUILTIN_MODEL, USER_DATA, USER_CODE, USER_MODEL, OUTPUT, and OTHER. Note: This field may return null, indicating that no valid values can be obtained.
* `goosefs_source` - (Optional, Object) GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.
* `hdfs_source` - (Optional, Object) Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.
* `host_path_source` - (Optional, Object) Host path information.
* `local_disk_source` - (Optional, Object) Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.
* `mapping_path` - (Optional, String) Mapping path.
* `public_data_source` - (Optional, Object) Public cloud data source. Note: This field may return null, indicating that no valid values can be obtained.
* `read_only` - (Optional, Bool) Whether it is read-only storage.

The `cbs_source` object of `data_configs` supports the following:

* `volume_size_in_gb` - (Required, Int) Storage size. Note: This field may return null, indicating that no valid values can be obtained.

The `cfs_source` object of `data_configs` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.

The `cfs_turbo_source` object of `data_configs` supports the following:

* `id` - (Optional, String) CFSTurbo instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `path` - (Optional, String) CFSTurbo path. Note: This field may return null, indicating that no valid values can be obtained.

The `cos_source` object of `data_configs` supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) COSFS custom mount parameters, used to override the default cosfs2 configuration.

The `data_set_source` object of `data_configs` supports the following:

* `id` - (Required, String) Data set ID.

The `goosefs_source` object of `data_configs` supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE, which supports user-defined configuration. The input format is parameter names separated by spaces.
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Client mount parameters, which are parameter names separated by commas.
* `name_space` - (Optional, String) GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.
* `path` - (Optional, String) Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.
* `type` - (Optional, String) GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.

The `hdfs_source` object of `data_configs` supports the following:

* `id` - (Required, String) Cluster instance ID, such as emr-xxxxxxxx.
* `path` - (Required, String) Path.

The `host_path_source` object of `data_configs` supports the following:

* `path` - (Optional, String) Host path to be mounted.

The `local_disk_source` object of `data_configs` supports the following:

* `instance_id` - (Required, String) Node ID. Note: This field may return null, indicating that no valid values can be obtained.
* `local_path` - (Optional, String) Local path. Note: This field may return null, indicating that no valid values can be obtained.

The `public_data_source` object of `data_configs` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `encoded_start_cmd_info` object supports the following:

* `start_cmd_info` - (Optional, String) Startup command of the task, which is input in base64 format. Note that the complete input of {"StartCmd":"","PsStartCmd":"","WorkerStartCmd":""} is required for conversion.

The `envs` object supports the following:

* `is_private` - (Optional, Bool) Whether it is invisible externally. true indicates that the Value of this environment variable is a sensitive value.
* `name` - (Optional, String) Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.
* `value` - (Optional, String) Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.

The `expose_network_config` object supports the following:

* `expose_port_config` - (Optional, Object) Configuration for exposing container ports to the public network.
* `ssh_config` - (Optional, Object) SSH configuration.

The `expose_port_config` object of `expose_network_config` supports the following:

* `clb_host` - (Optional, String) CLB domain. Note: This field may return null, indicating that no valid values can be obtained.
* `clb_id` - (Optional, String) CLB ID. Note: This field may return null, indicating that no valid values can be obtained.
* `enable` - (Optional, Bool) Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
* `vpc_id` - (Optional, String) VPC Id.

The `ssh_config` object of `expose_network_config` supports the following:

* `enable` - (Optional, Bool) Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.
* `is_address_changed` - (Optional, Bool) Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.
* `login_command` - (Optional, String) Login command. Note: This field may return null, indicating that no valid values can be obtained.
* `port` - (Optional, Int) Port number. Note: This field may return null, indicating that no valid values can be obtained.
* `public_key` - (Optional, String) Public key information. Note: This field may return null, indicating that no valid values can be obtained.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Image repository username and password information, required only when ImageType is CUSTOM (a third-party image). Note: This field may return null, indicating that no valid values can be obtained.
* `registry_id` - (Optional, String) Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `registry_region` - (Optional, String) Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `support_data_pipeline` - (Optional, Bool) Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.
* `password` - (Optional, String) Password, base64-encoded. When keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.
* `secret_id` - (Optional, String) User credential ID. Note: This field may return null, indicating that no valid values can be obtained.
* `username` - (Optional, String) Username. Note: This field may return null, indicating that no valid values can be obtained.

The `log_config` object supports the following:

* `logset_id` - (Required, String) Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.
* `topic_id` - (Required, String) Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.

The `output` object supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) COSFS custom mount parameters, used to override the default cosfs2 configuration.

The `resource_config_infos` object supports the following:

* `role` - (Required, String) Role. For example, PS, WORKER, DRIVER, and EXECUTOR.
* `cpu` - (Optional, Int) Number of CPU cores, which is required to be configured when resource groups are used. Unit: 1/1000, where 1000 represents 1 core.
* `gpu_type` - (Optional, String) GPU card type, which is required to be configured when resource groups are used.
* `gpu` - (Optional, Int) Number of GPU cards, which is required to be configured when resource groups are used. Unit: 1/100, where 100 represents 1 card.
* `instance_num` - (Optional, Int) Number of compute nodes.
* `instance_type_alias` - (Optional, String) CVM instance specification name. CVM instance specification (for postpaid billing). Valid values: 4C8G 8C16G 8C32G 16C32G 6C64G 24C48G 24C96G 32C64G 32C128G 8C40G V100*1 8C80G V100*2 32C160G V100*4 72C320G V100*8 32C128G T4*1 40C160G T4*2 80C32.
* `instance_type` - (Optional, String) CVM instance specification ID. CVM instance specification (for postpaid billing). Valid values: TI.S.LARGE.POST: 4C8G TI.S.2XLARGE16.POST: 8C16G TI.S.2XLARGE32.POST: 8C32G TI.S.4XLARGE32.POST: 16C32G TI.S.4XLARGE64.POST: 16C64G TI.S.6XLARGE48.POST: 24C48G TI.S.6XLARGE96.POST: 24C96G TI.S.8XLARGE64.POST: 32C64G TI.S.8XLARGE128.POST: 32C128G TI.GN10.2XLARGE40.POST: 8C40G V100*1 TI.GN10.5XLARGE80.POST: 18C80G V100*2 TI.GN10.10XLARGE160.POST: 32C160G V100*4 TI.GN10.20XLARGE320.POST: 72C320G V100*8 TI.GN7.8XLARGE128.POST: 32C128G T4*1 TI.GN7.10XLARGE160.POST: 40C160G T4*2 TI.GN7.20XLARGE320.POST: 80C32.
* `memory` - (Optional, Int) Memory size, in MB. This parameter needs to be configured when resource groups are used.
* `rdma_config` - (Optional, Object) RDMA configuration. Note: This field may return null, indicating that no valid values can be obtained.

The `rdma_config` object of `resource_config_infos` supports the following:

* `enable` - (Optional, Bool) Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.

The `resource_supply_attribute` object supports the following:

* `cluster_type` - (Optional, String) Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). The default value is DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.

The `schedule_policy` object supports the following:

* `back_off_limit` - (Optional, Int) Number of abnormal restarts. Value range: [0, 100]. Note: This field may return null, indicating that no valid values can be obtained.
* `check_node_failure_as_restart_trigger` - (Optional, Bool) Whether to enable node failure as a restart trigger. The default value is false. When it is set to true, node failure triggers a restart; when it is set to false, this trigger is disabled (default). It takes effect only when DisableTaskFailureAsRestartTrigger is also true. After it takes effect, when a task fails, the system first checks for node failure and restarts the task only after the failure is confirmed; if the check times out, the task is not restarted. When both fields are not true at the same time (including when this field is true alone), the task restarts immediately upon failure.
* `cross_resource_group_scheduling` - (Optional, Bool) Whether to support cross-resource-group scheduling. The default value is false. When enabled, the task scheduling policy carries the cross-resource-group scheduling flag.
* `disable_task_failure_as_restart_trigger` - (Optional, Bool) Whether to disable task failure as a restart trigger. The default value is false. When it is set to true, task failure no longer triggers a restart; when it is false (default), the task restarts upon failure. Setting this field to true alone does not disable the restart; the task still restarts upon failure. Only when it is true together with CheckNodeFailureAsRestartTrigger does the behavior change to node-failure triggering (see that field for the rule).
* `priority_class` - (Optional, String) Task priority. Valid values: p0~p9, where p0 is the highest and p9 is the lowest. Note: This field may return null, indicating that no valid values can be obtained.
* `resource_reservation_config` - (Optional, Object) Resource reservation configuration for restarts.

The `resource_reservation_config` object of `schedule_policy` supports the following:

* `enable` - (Required, Bool) Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
* `reserve_duration_in_hours` - (Optional, Int) Retention duration of the reserved resources. Value range: [1, 9999], in hours. It takes effect only when Enable is true; when Enable is true, this value must be greater than 0.

The `start_cmd_info` object supports the following:

* `ps_start_cmd` - (Optional, String) Startup command for ps nodes.
* `start_cmd` - (Optional, String) Startup command.
* `worker_start_cmd` - (Optional, String) Startup command for Worker nodes.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.Note: This field may return null, indicating that no valid values can be obtained.
* `tag_value` - (Required, String) Tag value.Note: This field may return null, indicating that no valid values can be obtained.

The `train_tool_config` object supports the following:

* `enable_hang_monitor` - (Optional, Bool) Whether to enable Hang detection. The default value is false.
* `hang_monitor_nodes` - (Optional, List) Node list for Hang detection.
* `log_hang_timeout_in_minute` - (Optional, Int) Hang timeout. Value range: [1, 14400], in minutes.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `export_id` - ID of the log export task.
* `id` - Training task ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateExport](https://www.tencentcloud.com/search/?wd=CreateExport&type=document&lang=en)
  - [CreateTrainingTask](https://www.tencentcloud.com/document/api/1141/83379)
  - [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
* Read: [DescribeTrainingTask](https://www.tencentcloud.com/search/?wd=DescribeTrainingTask&type=document&lang=en)
* Delete:
  - [DeleteExport](https://www.tencentcloud.com/search/?wd=DeleteExport&type=document&lang=en)
  - [StopTrainingTask](https://www.tencentcloud.com/search/?wd=StopTrainingTask&type=document&lang=en)

## Import

TI-ONE training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-12345
```

