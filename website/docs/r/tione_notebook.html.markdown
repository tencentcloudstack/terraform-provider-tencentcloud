---
subcategory: "TencentCloud TI Platform(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_notebook"
sidebar_current: "docs-tencentcloud-resource-tione_notebook"
description: |-
  Provides a resource to manage a TIONE notebook.
---

# tencentcloud_tione_notebook

Provides a resource to manage a TIONE notebook.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `auto_stopping` - (Required, Bool) Whether to stop automatically.
* `charge_type` - (Required, String) Billing mode of compute resources. Valid values: PREPAID (yearly/monthly subscription), POSTPAID_BY_HOUR (pay-as-you-go by hour).
* `direct_internet_access` - (Required, Bool) Whether to access the public internet.
* `log_enable` - (Required, Bool) Whether to report logs.
* `name` - (Required, String) Name of the notebook, up to 60 characters. Only Chinese and English characters, digits, underscore `_` and hyphen `-` are supported, and it can only start with a Chinese or English character or a digit.
* `resource_conf` - (Required, Object) Compute resource configuration.
* `root_access` - (Required, Bool) Whether to have ROOT permission.
* `additional_code_repo_ids` - (Optional, Set) IDs of other GIT repositories, up to 3.
* `automatic_stop_time` - (Optional, Int) Automatic stop time, in hours.
* `data_configs` - (Optional, Set) Data storage mount configuration.
* `default_code_repo_id` - (Optional, String) ID of the default GIT repository.
* `description` - (Optional, String) Description of the notebook.
* `envs` - (Optional, Set) Custom environment variables.
* `image_info` - (Optional, Object) Image information.
* `image_type` - (Optional, String) Image type, including SYSTEM, TCR, CCR.
* `lifecycle_script_id` - (Optional, String) ID of the lifecycle script.
* `log_config` - (Optional, Object) Log configuration.
* `queues` - (Optional, Set) Queue IDs.
* `resource_group_id` - (Optional, String) Resource group ID (for prepaid).
* `resource_supply_attribute` - (Optional, Object) Resource supply attribute.
* `ssh_config` - (Optional, Object) SSH configuration.
* `subnet_id` - (Optional, String) Subnet ID.
* `tags` - (Optional, Set) Tag configuration.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be filled in when using a non-default workspace, and does not need to be filled in when using the default workspace.
* `volume_size_in_gb` - (Optional, Int) Size of the cloud disk storage volume, in GB.
* `volume_source_cfs` - (Optional, Object) CFS storage configuration.
* `volume_source_goose_fs` - (Optional, Object) GooseFS storage configuration.
* `volume_source_type` - (Optional, String) Type of the storage. Valid values: FREE (free storage for prepaid), CLOUD_PREMIUM (high-performance cloud disk), CLOUD_SSD (SSD cloud disk), CFS (CFS storage), CFS_TURBO (CFS Turbo storage), GooseFSx (GooseFSx storage).
* `vpc_id` - (Optional, String) VPC ID.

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
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) Custom COSFS mount parameters, used to override the default cosfs2 configuration.

The `data_set_source` object of `data_configs` supports the following:

* `id` - (Required, String) Data set ID.

The `goosefs_source` object of `data_configs` supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE supports user-defined configuration, and the input format is parameter names separated by spaces.
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Mount parameters of the client, parameter names separated by commas.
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

The `envs` object supports the following:

* `is_private` - (Optional, Bool) Whether it is invisible externally. true indicates that the Value of this environment variable is a sensitive value.
* `name` - (Optional, String) Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.
* `value` - (Optional, String) Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Username and password of the image repository, required only when ImageType is CUSTOM (a third-party image).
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

The `resource_conf` object supports the following:

* `cpu` - (Optional, Int) CPU resource in units of 1/1000 core (for prepaid).
* `gpu_type` - (Optional, String) GPU card type, referring to the card type of the resource group, e.g. H800, A800, A100, T4, P4, V100 (for prepaid).
* `gpu` - (Optional, Int) GPU card resource in units of 1/100 card, e.g. 1 Gpu = 1/100 T4 card when GpuType=T4 (for prepaid).
* `instance_type` - (Optional, String) Compute specification (for postpaid). Valid values: TI.S.LARGE.POST: 4C8G, TI.S.2XLARGE16.POST: 8C16G, TI.S.2XLARGE32.POST: 8C32G, TI.S.4XLARGE32.POST: 16C32G, TI.S.4XLARGE64.POST: 16C64G, TI.S.6XLARGE48.POST: 24C48G, TI.S.6XLARGE96.POST: 24C96G, TI.S.8XLARGE64.POST: 32C64G, TI.S.8XLARGE128.POST: 32C128G, TI.GN10.2XLARGE40.POST: 8C40G V100*1, TI.GN10.5XLARGE80.POST: 18C80G V100*2, TI.GN10.10XLARGE160.POST: 32C160G V100*4, TI.GN10.20XLARGE320.POST: 72C320G V100*8, TI.GN7.8XLARGE128.POST: 32C128G T4*1, TI.GN7.10XLARGE160.POST: 40C160G T4*2, TI.GN7.20XLARGE320.POST: 80C320G T4*4.
* `memory` - (Optional, Int) Memory resource in units of 1 MB (for prepaid).

The `resource_supply_attribute` object supports the following:

* `cluster_type` - (Optional, String) Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tidal, SPOT: spot, empty: regular pay-as-you-go.

The `ssh_config` object supports the following:

* `enable` - (Optional, Bool) Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.
* `port` - (Optional, Int) Port number. Note: This field may return null, indicating that no valid values can be obtained.
* `public_key` - (Optional, String) Public key information. Note: This field may return null, indicating that no valid values can be obtained.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.Note: This field may return null, indicating that no valid values can be obtained.
* `tag_value` - (Required, String) Tag value.Note: This field may return null, indicating that no valid values can be obtained.

The `volume_source_cfs` object supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.

The `volume_source_goose_fs` object supports the following:

* `fuse_options` - (Optional, String) GooseFS FUSE supports user-defined configuration, and the input format is parameter names separated by spaces.
* `id` - (Optional, String) GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
* `mount_options` - (Optional, String) Mount parameters of the client, parameter names separated by commas.
* `name_space` - (Optional, String) GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.
* `path` - (Optional, String) Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.
* `type` - (Optional, String) GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateNotebook](https://www.tencentcloud.com/search/?wd=CreateNotebook&type=document&lang=en)
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
  - [ModifyNotebook](https://www.tencentcloud.com/search/?wd=ModifyNotebook&type=document&lang=en)
* Read: [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
* Update:
  - [DescribeNotebook](https://www.tencentcloud.com/search/?wd=DescribeNotebook&type=document&lang=en)
  - [ModifyNotebook](https://www.tencentcloud.com/search/?wd=ModifyNotebook&type=document&lang=en)
  - [StartNotebook](https://www.tencentcloud.com/search/?wd=StartNotebook&type=document&lang=en)
  - [StopNotebook](https://www.tencentcloud.com/search/?wd=StopNotebook&type=document&lang=en)
* Delete: [DeleteNotebook](https://www.tencentcloud.com/search/?wd=DeleteNotebook&type=document&lang=en)

## Import

Tione notebook can be imported using the id, e.g.

```
terraform import tencentcloud_tione_notebook.example notebook-xxxx
```

