---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_notebook"
sidebar_current: "docs-tencentcloud-resource-tione_notebook"
description: |-
  Provides a resource to manage a TI-ONE notebook.
---

# tencentcloud_tione_notebook

Provides a resource to manage a TI-ONE notebook.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `auto_stopping` - (Required, Bool) Whether to stop automatically.
* `charge_type` - (Required, String) Billing mode of the compute resource. Valid values: PREPAID (prepaid, i.e. monthly subscription) and POSTPAID_BY_HOUR (postpaid by hour).
* `direct_internet_access` - (Required, Bool) Whether to access the public network.
* `log_enable` - (Required, Bool) Whether to report logs.
* `name` - (Required, String) Name. Up to 60 characters, only Chinese, English, digits, underscore "_" and hyphen "-" are supported, and it must start with Chinese, English or digits.
* `resource_conf` - (Required, Object) Compute resource configuration.
* `root_access` - (Required, Bool) Whether to grant ROOT permission.
* `additional_code_repo_ids` - (Optional, List) IDs of other GIT repositories, up to 3.
* `automatic_stop_time` - (Optional, Int) Automatic stop time, in hours.
* `data_configs` - (Optional, List) Data storage mount configuration.
* `default_code_repo_id` - (Optional, String) ID of the default GIT repository.
* `description` - (Optional, String) Description.
* `desired_state` - (Optional, String) Desired running state of the notebook managed by the provider. Valid values: START and STOP. START keeps the notebook running (StartNotebook), STOP keeps it stopped (StopNotebook).
* `envs` - (Optional, List) Custom environment variables.
* `expose_port_config` - (Optional, Object) Information of the exposed development machine service ports.
* `image_info` - (Optional, Object) Image information.
* `image_type` - (Optional, String) Image type, including SYSTEM, TCR and CCR.
* `isaac_sim_config` - (Optional, Object) Isaac Sim GUI configuration.
* `lifecycle_script_id` - (Optional, String) ID of the lifecycle script.
* `log_config` - (Optional, Object) Log configuration.
* `queues` - (Optional, List) Queue IDs.
* `resource_group_id` - (Optional, String) Resource group ID (for prepaid).
* `resource_supply_attribute` - (Optional, Object) Resource supply attribute.
* `ssh_config` - (Optional, Object) SSH configuration information.
* `subnet_id` - (Optional, String) Subnet ID.
* `system_disk_config` - (Optional, Object) System disk information.
* `tags` - (Optional, List) Tag configuration.
* `ti_project_id` - (Optional, String) TI workspace ID. A non-default workspace must fill in the workspace ID, the default workspace does not need it.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update/delete operations.
* `volume_size_in_gb` - (Optional, Int) Cloud disk storage volume size, in GB.
* `volume_source_cfs` - (Optional, Object) CFS storage configuration.
* `volume_source_goose_fs` - (Optional, Object) GooseFS storage configuration.
* `volume_source_type` - (Optional, String) Storage type. Valid values: FREE (free storage for prepaid), CLOUD_PREMIUM (premium cloud disk), CLOUD_SSD (SSD cloud disk), CFS (CFS storage), CFS_TURBO (CFS Turbo storage) and GooseFSx (GooseFSx storage).
* `vpc_id` - (Optional, String) Vpc-Id.
* `worker_config` - (Optional, Object) Development machine worker configuration.

The `data_configs` object supports the following:

* `data_source_type` - (Required, String) DATASET, COS, CFS, CFSTurbo, GooseFSx, HDFS, and WEDATA_HDFS Note: This field may return null, indicating that no valid values can be obtained.
* `mapping_path` - (Required, String) Mapping path.
* `cbs_source` - (Optional, Object) CBS configuration information. Note: This field may return null, indicating that no valid values can be obtained.
* `cfs_source` - (Optional, Object) Data from CFS. Note: This field may return null, indicating that no valid values can be obtained.
* `cfs_turbo_source` - (Optional, Object) TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.
* `cos_source` - (Optional, Object) Data from COS. Note: This field may return null, indicating that no valid values can be obtained.
* `data_set_source` - (Optional, Object) Data from the data set. Note: This field may return null, indicating that no valid values can be obtained.
* `data_source_usage` - (Optional, String) Storage purpose. Valid values: BUILTIN_CODE, BUILTIN_DATA, BUILTIN_MODEL, USER_DATA, USER_CODE, USER_MODEL, OUTPUT, and OTHER. Note: This field may return null, indicating that no valid values can be obtained.
* `goose_fs_source` - (Optional, Object) GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.
* `goose_fsx_client_cluster_id` - (Optional, String) goosefsx client id.
* `hdfs_source` - (Optional, Object) Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.
* `host_path_source` - (Optional, Object) Host path information.
* `local_disk_source` - (Optional, Object) Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.
* `preload_file_source` - (Optional, Object) Preloaded file.
* `public_data_source` - (Optional, Object) Public cloud data source.
* `read_only` - (Optional, Bool) Whether it is a read-only storage.

The `cbs_source` object of `data_configs` supports the following:

* `volume_size_in_gb` - (Required, Int) Storage size.

The `cfs_source` object of `data_configs` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is a platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.

The `cfs_turbo_source` object of `data_configs` supports the following:

* `id` - (Optional, String) CFSTurbo instance ID.
* `path` - (Optional, String) CFSTurbo path.

The `cos_source` object of `data_configs` supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) COSFS custom mount parameters, used to override the cosfs2 default configuration.

The `data_set_source` object of `data_configs` supports the following:

* `id` - (Required, String) Data set ID.

The `goose_fs_source` object of `data_configs` supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE, custom configuration is supported, the input format is parameter names separated by "space".
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Mount parameters of the client, comma separated parameter names.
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

* `file_id` - (Optional, String) File cache id.
* `preload_file_type` - (Optional, String) Preloaded file type.

The `public_data_source` object of `data_configs` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `envs` object supports the following:

* `is_private` - (Optional, Bool) Whether it is invisible externally, true means the Value of this environment variable is a sensitive value.
* `name` - (Optional, String) Environment variable key.
* `value` - (Optional, String) Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.

The `expose_port_config` object supports the following:

* `clb_host` - (Optional, String) clb domain.
* `clb_id` - (Optional, String) clb id.
* `enable` - (Optional, Bool) Whether to enable exposing the container service ports.
* `port_elements` - (Optional, List) Single exposed port information.
* `vpc_id` - (Optional, String) vpc id.

The `port_elements` object of `expose_port_config` supports the following:

* `bind_status` - (Optional, String) Port binding status.
* `name` - (Optional, String) Any string that meets the conditions.
* `protocol` - (Optional, String) Protocol.
* `public_visit_port` - (Optional, Int) CLB listening exposed port number.
* `service_listen_port` - (Optional, Int) Container service listening port number.
* `unbind_clb` - (Optional, Bool) Whether to unbind Clb.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_id` - (Optional, String) Image ID.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Image repository username and password information (only required when ImageType is CUSTOM third-party image).
* `registry_id` - (Optional, String) Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `registry_region` - (Optional, String) Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `support_data_pipeline` - (Optional, Bool) Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS public key ID used to encrypt the password.
* `password` - (Optional, String) Password, base64 encoded. When keyId is not empty, the password is encrypted.
* `secret_id` - (Optional, String) User credential ID.
* `username` - (Optional, String) Username.

The `isaac_sim_config` object supports the following:

* `access_type` - (Optional, String) Access method: BROWSER (browser access) / STREAMING (streaming access).
* `enable` - (Optional, Bool) Whether to enable.

The `log_config` object supports the following:

* `logset_id` - (Required, String) Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.
* `topic_id` - (Required, String) Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.

The `resource_conf` object supports the following:

* `cpu` - (Optional, Int) Cpu resource, in 1/1000 core (for prepaid).
* `gpu_type` - (Optional, String) GpuType card type, refer to the card types on the resource group. e.g. H800, A800, A100, T4, P4, V100, etc. (for prepaid).
* `gpu` - (Optional, Int) Gpu resource, in 1/100 card, e.g. when GpuType=T4, 1 Gpu = 1/100 T4 card (for prepaid).
* `instance_type` - (Optional, String) Compute spec (for postpaid), valid values: TI.S.LARGE.POST: 4C8G, TI.S.2XLARGE16.POST: 8C16G, TI.S.2XLARGE32.POST: 8C32G, TI.S.4XLARGE32.POST: 16C32G, TI.S.4XLARGE64.POST: 16C64G, TI.S.6XLARGE48.POST: 24C48G, TI.S.6XLARGE96.POST: 24C96G, TI.S.8XLARGE64.POST: 32C64G, TI.S.8XLARGE128.POST: 32C128G, TI.GN10.2XLARGE40.POST: 8C40G V100*1, TI.GN10.5XLARGE80.POST: 18C80G V100*2, TI.GN10.10XLARGE160.POST: 32C160G V100*4, TI.GN10.20XLARGE320.POST: 72C320G V100*8, TI.GN7.8XLARGE128.POST: 32C128G T4*1, TI.GN7.10XLARGE160.POST: 40C160G T4*2, TI.GN7.20XLARGE320.POST: 80C320G T4*4.
* `memory` - (Optional, Int) Memory resource, in 1 MB (for prepaid).
* `spec_template_id` - (Optional, String) Spec template id.

The `resource_supply_attribute` object supports the following:

* `cluster_type` - (Optional, String) Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tidal, SPOT: spot, empty: regular postpaid by usage.

The `ssh_config` object supports the following:

* `disable_shared_public_access` - (Optional, Bool) Whether to disable SSH shared public network access. Only effective when SSHConfig.Enable=true. false or not passed means using the shared public network entrance. true means only enabling task SSH and not applying for a shared public network entrance. Default value: false.
* `enable` - (Optional, Bool) Whether to enable SSH.
* `is_address_changed` - (Optional, Bool) Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.
* `login_command` - (Optional, String) Login command.
* `pod_ssh_info` - (Optional, Object) Pod access information. Note: This field may return null, indicating that no valid values can be obtained.
* `port` - (Optional, Int) Port number.
* `public_key` - (Optional, String) Public key information. Note: This field may return null, indicating that no valid values can be obtained.
* `user_credential_id_list` - (Optional, List) SSH credential list.

The `pod_ssh_info` object of `ssh_config` supports the following:

* `host` - (Optional, String) IP address of the Pod.
* `login_command` - (Optional, String) SSH access command.
* `port` - (Optional, Int) SSH port of the Pod.

The `system_disk_config` object supports the following:

* `cbs_disk` - (Optional, Object) Cloud disk information.
* `system_disk_type` - (Optional, Int) System disk type: 1-cloud disk, 0-temporary storage.

The `cbs_disk` object of `system_disk_config` supports the following:

* `disk_type` - (Optional, String) CBS type.
* `volume_size_in_gb` - (Optional, Int) CBS size.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.Note: This field may return null, indicating that no valid values can be obtained.

The `volume_source_cfs` object supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is a platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.

The `volume_source_goose_fs` object supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE, custom configuration is supported, the input format is parameter names separated by "space".
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Mount parameters of the client, comma separated parameter names.
* `name_space` - (Optional, String) GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.
* `path` - (Optional, String) Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.
* `type` - (Optional, String) GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.

The `worker_config` object supports the following:

* `enable` - (Optional, Bool) Enable.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `status` - Status of the notebook.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateNotebook](https://www.tencentcloud.com/search/?wd=CreateNotebook&type=document&lang=en)
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
* Read: [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
* Update:
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
  - [ModifyNotebook](https://www.tencentcloud.com/search/?wd=ModifyNotebook&type=document&lang=en)
  - [ModifyNotebookTags](https://www.tencentcloud.com/search/?wd=ModifyNotebookTags&type=document&lang=en)
* Delete:
  - [DeleteNotebook](https://www.tencentcloud.com/search/?wd=DeleteNotebook&type=document&lang=en)
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)

## Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example nb-123456789
```

