---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_training_task"
sidebar_current: "docs-tencentcloud-resource-tione_training_task"
description: |-
  Provides a resource to manage a TI-ONE training task. Creation polls DescribeTrainingTask until the task reaches a running or terminal state; the cloud has no update API, so every configuration change replaces the task; destroy calls DeleteTrainingTask.
---

# tencentcloud_tione_training_task

Provides a resource to manage a TI-ONE training task. Creation polls DescribeTrainingTask until the task reaches a running or terminal state; the cloud has no update API, so every configuration change replaces the task; destroy calls DeleteTrainingTask.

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

## Argument Reference

The following arguments are supported:

* `charge_type` - (Required, String) Billing mode. For example, PREPAID indicates yearly/monthly subscription (resource group). POSTPAID_BY_HOUR indicates pay-as-you-go mode.
* `name` - (Required, String) Training task name. The name cannot exceed 60 characters in length, and can contain only Chinese characters, letters, digits, underscores (_), and hyphens (-). It must start with a Chinese character, letter, or digit.
* `resource_config_infos` - (Required, Set) Resource configuration. Specify the CVM instance specification ID and number of nodes. The API for querying the CVM instance specification ID is DescribeBillingSpecsPrice. For example, [{"Role":"WORKER", "InstanceType": "TI.S.MEDIUM.POST", "InstanceNum": 1}].
* `callback_url` - (Optional, String) Callback URL. This parameter is used for the asynchronous callback to create, start, or stop training tasks. For the callback format and content, see [[TI-ONE API Callback Description]](https://www.tencentcloud.com/document/product/851/84292?from_cn_redirect=1).
* `code_package_path` - (Optional, Object) COS code package path.
* `code_repos` - (Optional, Set) Code repository configuration.
* `data_configs` - (Optional, Set) Data configurations. This parameter depends on the DataSource field. The maximum number of configurations is 10.
* `data_source` - (Optional, String) Data source. For example, DATASET, COS, CFS, CFSTurbo, HDFS, and GooseFSx.
* `encoded_start_cmd_info` - (Optional, Object) Encoded task startup command. If StartCmdInfo is also configured, only this parameter takes effect.
* `envs` - (Optional, Set) Environment Variables.
* `expose_network_config` - (Optional, Object) Network exposure configuration.
* `framework_environment` - (Optional, String) Training framework environment, which can be queried via the DescribeTrainingFrameworks API. For example, tf1.15-py3.7-cpu and torch1.9-py3.8-cuda11.1-gpu.
* `framework_name` - (Optional, String) Training framework name, which can be queried via the DescribeTrainingFrameworks API. For example, SPARK, PYSPARK, TENSORFLOW, and PYTORCH.
* `framework_version` - (Optional, String) Training framework version, which can be queried via the DescribeTrainingFrameworks API. For example, 1.15 and 1.9.
* `image_info` - (Optional, Object) Custom image information.
* `log_config` - (Optional, Object) CLS logging configuration.
* `log_enable` - (Optional, Bool) Indicates whether to report logs.
* `output` - (Optional, Object) COS training output path.
* `queues` - (Optional, Set) Queue ID.
* `remark` - (Optional, String) Remarks. The value of this parameter cannot exceed 1024 characters.
* `resource_group_id` - (Optional, String) ID of the prepaid dedicated resource group, which can be queried via the DescribeBillingResourceGroups API.
* `resource_supply_attribute` - (Optional, Object) Training Diagnostic Tool Configuration.
* `schedule_policy` - (Optional, Object) Scheduling policy configuration.
* `start_cmd_info` - (Optional, Object) Task startup command. Specify this parameter based on the task training mode. If the configuration fails due to special characters, use the EncodedStartCmdInfo parameter instead.
* `subnet_id` - (Optional, String) Subnet ID.
* `tags` - (Optional, Set) Tag configuration.
* `ti_project_id` - (Optional, String) TI Workspace ID. Used solely for the "Workspace" allowlist feature. To use this feature, please contact a TI administrator to enable allowlisting.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create operation.
* `train_tool_config` - (Optional, Object) Train tool configuration.
* `training_mode` - (Optional, String) Training mode, which can be queried via the DescribeTrainingFrameworks API. For example, PS_WORKER, DDP, MPI, and HOROVOD.
* `tuning_parameters` - (Optional, String) Tuning parameters. The value of this parameter cannot exceed 2048 characters in length.
* `vpc_id` - (Optional, String) VPC Id.

The `code_package_path` object supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) Custom COSFS mount parameters, used to override the default cosfs2 configuration.
* `paths` - (Optional, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.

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
* `goose_fs_source` - (Optional, Object) GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.
* `goosefsx_client_cluster_id` - (Optional, String) goosefsx client ID.
* `hdfs_source` - (Optional, Object) Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.
* `host_path_source` - (Optional, Object) Host path information.
* `local_disk_source` - (Optional, Object) Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.
* `mapping_path` - (Optional, String) Mapping path.
* `preload_file_source` - (Optional, Object) Preload file.
* `public_data_source` - (Optional, Object) Public cloud data source.
* `read_only` - (Optional, Bool) Whether the storage is read-only.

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
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) Custom COSFS mount parameters, used to override the default cosfs2 configuration.
* `paths` - (Optional, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.

The `data_set_source` object of `data_configs` supports the following:

* `id` - (Required, String) Data set ID.

The `goose_fs_source` object of `data_configs` supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE supports custom configuration; the input format is parameter names separated by spaces.
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Client mount parameters, comma-separated parameter names.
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

The `preload_file_source` object of `data_configs` supports the following:

* `file_id` - (Optional, String) File cache ID.
* `preload_file_type` - (Optional, String) Preload file type.

The `public_data_source` object of `data_configs` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `encoded_start_cmd_info` object supports the following:

* `start_cmd_info` - (Optional, String) Startup command of the task, which is input in base64 format. Note that the complete input of {"StartCmd":"","PsStartCmd":"","WorkerStartCmd":""} is required for conversion.

The `envs` object supports the following:

* `is_private` - (Optional, Bool) Whether the environment variable is invisible externally; true means the Value of this environment variable is a sensitive value.
* `name` - (Optional, String) Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.
* `value` - (Optional, String) Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.

The `expose_network_config` object supports the following:

* `expose_port_config` - (Optional, Object) Configuration for exposing container ports to the public network.
* `ssh_config` - (Optional, Object) SSH configuration.

The `expose_port_config` object of `expose_network_config` supports the following:

* `clb_host` - (Optional, String) CLB domain.
* `clb_id` - (Optional, String) CLB id.
* `enable` - (Optional, Bool) Whether to enable exposing container service ports. Note: this field may return null, indicating that no valid values can be obtained.
* `port_elements` - (Optional, Set) Single exposed port information.Note: This field may return null, indicating that no valid values can be obtained.
* `vpc_id` - (Optional, String) VPC Id.

The `port_elements` object of `expose_port_config` supports the following:

* `bind_status` - (Optional, String) Port binding status.
* `name` - (Optional, String) Any string that meets the conditions.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol.
* `public_visit_port` - (Optional, Int) CLB listening exposed port.Note: This field may return null, indicating that no valid values can be obtained.
* `service_listen_port` - (Optional, Int) Container service listening port.Note: This field may return null, indicating that no valid values can be obtained.
* `unbind_clb` - (Optional, Bool) Whether to unbind the CLB.

The `ssh_config` object of `expose_network_config` supports the following:

* `disable_shared_public_access` - (Optional, Bool) Whether to disable SSH shared public network access. It takes effect only when SSHConfig.Enable=true. false or unset means the shared public network entrance is used; true means only the task SSH is enabled without applying for a shared public network entrance. Default value: false.
* `enable` - (Optional, Bool) Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.
* `is_address_changed` - (Optional, Bool) Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.
* `login_command` - (Optional, String) Login command. Note: This field may return null, indicating that no valid values can be obtained.
* `pod_ssh_info` - (Optional, Object) Pod access information. Note: This field may return null, indicating that no valid values can be obtained.
* `port` - (Optional, Int) Port number. Note: This field may return null, indicating that no valid values can be obtained.
* `public_key` - (Optional, String) Public key information. Note: This field may return null, indicating that no valid values can be obtained.
* `user_credential_id_list` - (Optional, List) List of SSH credentials.

The `pod_ssh_info` object of `ssh_config` supports the following:

* `host` - (Optional, String) IP address of the Pod.
* `login_command` - (Optional, String) SSH access command.
* `port` - (Optional, Int) SSH port of the Pod.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_id` - (Optional, String) Image ID.Note: This field may return null, indicating that no valid values can be obtained.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Image repository username and password information, which is required only when ImageType is CUSTOM (third-party image).
* `registry_id` - (Optional, String) Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `registry_region` - (Optional, String) Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `support_data_pipeline` - (Optional, Bool) Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS public key ID used to encrypt the password.
* `password` - (Optional, String) Password, base64-encoded. When keyId is not empty, the password is encrypted.
* `secret_id` - (Optional, String) User credential ID.
* `username` - (Optional, String) Username.

The `log_config` object supports the following:

* `logset_id` - (Required, String) Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.
* `topic_id` - (Required, String) Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.

The `output` object supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) Custom COSFS mount parameters, used to override the default cosfs2 configuration.
* `paths` - (Optional, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.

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

* `cluster_type` - (Optional, String) Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.

The `schedule_policy` object supports the following:

* `back_off_limit` - (Optional, Int) Number of abnormal restarts. Value range: [0, 100]. Note: this field may return null, indicating that no valid values can be obtained.
* `check_node_failure_as_restart_trigger` - (Optional, Bool) Whether to enable node failure as a restart trigger. Default value: false. true means node-failure triggering is enabled; false means disabled (default). Effective condition: it must be true together with DisableTaskFailureAsRestartTrigger. Behavior once effective: on task failure the node failure is confirmed first, and the task restarts only after the confirmation; if the confirmation times out, no restart happens. When not both true (including this field alone being true), the task restarts on failure.
* `cross_resource_group_scheduling` - (Optional, Bool) Whether to support cross-resource-group scheduling. Default value: false. When enabled, the task scheduling policy carries the cross-resource-group scheduling flag.
* `disable_task_failure_as_restart_trigger` - (Optional, Bool) Whether to disable task failure as a restart trigger. Default value: false. true means task-failure-triggered restart is disabled; false means enabled (default: the task restarts on failure). Setting this field alone to true does not disable the restart; the task still restarts on failure. Only when both this field and CheckNodeFailureAsRestartTrigger are true does the trigger change to node failure (see that field for the rule).
* `priority_class` - (Optional, String) Task priority. Valid values: p0~p9, where p0 is the highest and p9 is the lowest. Note: this field may return null, indicating that no valid values can be obtained.
* `resource_reservation_config` - (Optional, Object) Resource reservation configuration for restarts.

The `resource_reservation_config` object of `schedule_policy` supports the following:

* `enable` - (Required, Bool) Whether to enable reserving resources on restart. Default value: false. When enabled, the nodes occupied by the original task are reserved for the new task on automatic restart, for the duration specified by ReserveDurationInHours; the reservation is released automatically once the new task starts scheduling.
* `reserve_duration_in_hours` - (Optional, Int) Retention duration of the reserved resources. Value range: [1, 9999]. Unit: hours. Effective only when Enable is true; when Enable is true, this value must be greater than 0.

The `start_cmd_info` object supports the following:

* `ps_start_cmd` - (Optional, String) Startup command for ps nodes.
* `start_cmd` - (Optional, String) Startup command.
* `worker_start_cmd` - (Optional, String) Startup command for Worker nodes.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.Note: This field may return null, indicating that no valid values can be obtained.
* `tag_value` - (Required, String) Tag value.Note: This field may return null, indicating that no valid values can be obtained.

The `train_tool_config` object supports the following:

* `enable_hang_monitor` - (Optional, Bool) Whether to enable Hang detection. Default value: false.
* `enable_profiling` - (Optional, Bool) Whether to enable training profiling. Default value: false. It can only be specified when the task is created and cannot be modified while the task is running; task restarts reuse the value specified at creation.
* `hang_monitor_nodes` - (Optional, List) Node list for Hang detection.
* `log_hang_timeout_in_minute` - (Optional, Int) Hang timeout. Value range: [1, 14400]. Unit: minutes.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - Training task ID.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeSandboxInstances](https://www.tencentcloud.com/search/?wd=DescribeSandboxInstances&type=document&lang=en)
  - [StartSandboxInstance](https://www.tencentcloud.com/search/?wd=StartSandboxInstance&type=document&lang=en)
* Read: [DescribeSandboxInstances](https://www.tencentcloud.com/search/?wd=DescribeSandboxInstances&type=document&lang=en)
* Update:
  - [DescribeSandboxInstances](https://www.tencentcloud.com/search/?wd=DescribeSandboxInstances&type=document&lang=en)
  - [UpdateSandboxInstance](https://www.tencentcloud.com/search/?wd=UpdateSandboxInstance&type=document&lang=en)
* Delete: [StopSandboxInstance](https://www.tencentcloud.com/search/?wd=StopSandboxInstance&type=document&lang=en)

## Import

Tione training task can be imported using the id, e.g.

```
terraform import tencentcloud_tione_training_task.example train-23091792777383936
```

