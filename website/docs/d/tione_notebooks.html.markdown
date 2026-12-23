---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_notebooks"
sidebar_current: "docs-tencentcloud-data_source-tione_notebooks"
description: |-
  Use this data source to query the list of TI-ONE notebooks.
---

# tencentcloud_tione_notebooks

Use this data source to query the list of TI-ONE notebooks.

## Example Usage

```hcl
data "tencentcloud_tione_notebooks" "example" {
  ti_project_id = "0"
  order         = "DESC"
  order_field   = "UpdateTime"
  filters = [
    {
      name     = "Status"
      values   = ["Running"]
      negative = false
      fuzzy    = false
    },
  ]
  tag_filters = [
    {
      tag_key    = "env"
      tag_values = ["tf-test"]
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filters, e.g. [{ "Name": "Id", "Values": ["nb-123456789"] }]. Value range: Name (name): notebook1; Id (notebook ID): nb-123456789; Status (status): Starting / Running / Stopped / Stopping / Failed / SubmitFailed; Creator (creator uin): 100014761913; ChargeType (billing type): PREPAID (prepaid) / POSTPAID_BY_HOUR (postpaid); ChargeStatus (billing status): NOT_BILLING (not billed) / BILLING (billing) / BILLING_STORAGE (storage billing) / ARREARS_STOP (stopped for arrears); DefaultCodeRepoId (default code repository ID): cr-123456789; AdditionalCodeRepoId (associated code repository ID): cr-123456789; LifecycleScriptId (lifecycle ID): ls-12312312311312.
* `order_field` - (Optional, String) Field to sort by, such as CreateTime and UpdateTime. Default value: UpdateTime.
* `order` - (Optional, String) Sort order of the output list. Valid values: ASC (ascending order), DESC (descending order). Default value: DESC.
* `tag_filters` - (Optional, List) Tag filter, e.g. [{ "TagKey": "TagKeyA", "TagValue": ["TagValueA"] }].
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

The `tag_filters` object supports the following:

* `tag_key` - (Optional, String) Tag key.
* `tag_values` - (Optional, List) Multiple tag values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

      * `host` - IP address of the Pod.
      * `login_command` - SSH access command.
      * `port` - SSH port of the Pod.
    * `clb_host` - CLB domain.
    * `clb_id` - CLB ID.
    * `cpu` - CPU processor resource, in units of 1/1000 core (for prepaid).
    * `disable_shared_public_access` - Whether to disable shared public network access for SSH. Takes effect only when SSHConfig.Enable is true. false or not specified means using the shared public network entry; true means enabling only task SSH without applying for a shared public network entry. Default: false.
    * `enable` - Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.
    * `enable` - Whether to enable exposing container service ports.
    * `fuse_options` - GooseFS FUSE, supports user-defined configuration; the input format is parameter names separated by spaces.
    * `gpu_type` - GpuType card type. Refer to the corresponding card type on the resource group, e.g. H800, A800, A100, T4, P4, V100 (for prepaid).
    * `gpu` - GPU card resource, in units of 1/100 card; for example, when GpuType=T4, 1 GPU = 1/100 T4 card (for prepaid).
    * `id` - CFS instance ID.
    * `id` - GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.
    * `instance_type` - Compute specification (for postpaid). Valid values: TI.S.LARGE.POST: 4C8G; TI.S.2XLARGE16.POST: 8C16G; TI.S.2XLARGE32.POST: 8C32G; TI.S.4XLARGE32.POST: 16C32G; TI.S.4XLARGE64.POST: 16C64G; TI.S.6XLARGE48.POST: 24C48G; TI.S.6XLARGE96.POST: 24C96G; TI.S.8XLARGE64.POST: 32C64G; TI.S.8XLARGE128.POST: 32C128G; TI.GN10.2XLARGE40.POST: 8C40G V100*1; TI.GN10.5XLARGE80.POST: 18C80G V100*2; TI.GN10.10XLARGE160.POST: 32C160G V100*4; TI.GN10.20XLARGE320.POST: 72C320G V100*8; TI.GN7.8XLARGE128.POST: 32C128G T4*1; TI.GN7.10XLARGE160.POST: 40C160G T4*2; TI.GN7.20XLARGE320.POST: 80C320G T4*4. Note: This field may return null, indicating that no valid values can be obtained.
    * `is_address_changed` - Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.
    * `is_platform_operator` - Whether it is a platform operation.
    * `is_preset_storage` - Whether the storage is platform preset.
    * `login_command` - Login command. Note: This field may return null, indicating that no valid values can be obtained.
    * `memory` - Memory resource, in units of 1M (for prepaid).
    * `mount_options` - Mount parameters of the client, comma-separated parameter names.
    * `mount_type` - Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
    * `name_space` - GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.
    * `operation_type` - Operation type.
    * `path` - Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.
    * `path` - Storage path.
    * `pod_ssh_info` - Pod access information. Note: This field may return null, indicating that no valid values can be obtained.
    * `port` - Port number. Note: This field may return null, indicating that no valid values can be obtained.
    * `protocol` - Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.
    * `public_key` - Public key information. Note: This field may return null, indicating that no valid values can be obtained.
    * `sub_uin_name` - Operator sub-account name.
    * `sub_uin` - Operator sub-account UIN.
    * `tag_key` - Tag key.Note: This field may return null, indicating that no valid values can be obtained.
    * `tag_value` - Tag value.Note: This field may return null, indicating that no valid values can be obtained.
    * `type` - GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.
    * `vpc_id` - VPC ID.
  * `app_id` - AppId.
  * `auto_stopping` - Whether to enable automatic termination.
  * `automatic_stop_time` - Automatic stop time.
  * `billing_infos` - Billing amount information, e.g. 2.00 CNY/hour (for postpaid).
  * `charge_status` - Billing status.
  * `charge_type` - Billing mode.
  * `create_time` - Creation time.
  * `description` - Description.
  * `end_time` - End time.
  * `expose_port_config` - Container service exposed port configuration.
  * `failure_reason` - Failure reason.
  * `id` - Notebook ID.
  * `instance_type_alias` - Postpaid resource specification name.
  * `latest_operator_info` - Operator information.
  * `message` - Notebook information.
  * `name` - Notebook name.
  * `pod_name` - Pod name.
  * `resource_conf` - Resource configuration.
  * `resource_group_id` - Prepaid resource group.
  * `resource_group_instance_id` - Prepaid dedicated resource group.
  * `resource_group_name` - Prepaid resource group name.
  * `runtime_in_seconds` - Running time.
  * `ssh_config` - SSH configuration.
  * `start_time` - Start time.
  * `status` - Status.
  * `sub_uin_name` - Sub-user name.
  * `sub_uin` - Sub-user ID.
  * `tags` - Tag configuration.
  * `update_time` - Update time.
  * `user_types` - Notebook user type.
  * `volume_size_in_gb` - Storage volume size.
  * `volume_source_cfs` - CFS storage configuration.
  * `volume_source_goose_fs` - GooseFS storage configuration.
  * `volume_source_type` - Storage type. Valid values: FREE: free storage for prepaid; CLOUD_PREMIUM: high-performance cloud disk; CLOUD_SSD: SSD cloud disk; CFS: CFS storage, including NFS and turbo.
* `id` - ID of the data source, a random token.
* `notebook_set` - Notebook details.


