---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_training_tasks"
sidebar_current: "docs-tencentcloud-data_source-tione_training_tasks"
description: |-
  Use this data source to query the list of TI-ONE training tasks.
---

# tencentcloud_tione_training_tasks

Use this data source to query the list of TI-ONE training tasks.

## Example Usage

```hcl
data "tencentcloud_tione_training_tasks" "example" {
  ti_project_id = "0"
  filters = [
    {
      name     = "Name"
      values   = ["tf-test-task"]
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
  order       = "DESC"
  order_field = "UpdateTime"
}
```

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Filter conditions, e.g., [{ "Name": "Id", "Values": ["train-23091792777383936"] }]. Valid values: Name (name): task1; Id (task ID): train-23091792777383936; Status (status): SUBMITTING/PENDING/STARTING / RUNNING / STOPPING / STOPPED / FAILED / SUCCEED / SUBMIT_FAILED; ResourceGroupId (resource group Id): trsg-kvvfrwl7; Creator (creator uin): 100014761913; ChargeType (billing type): PREPAID (prepaid) / POSTPAID_BY_HOUR (postpaid); CHARGE_STATUS (billing status): NOT_BILLING (not billing) / BILLING (billing) / ARREARS_STOP (stopped for arrears).
* `order_field` - (Optional, String) Sorting field. Valid values: "CreateTime", "UpdateTime", and "StartTime". Default: "UpdateTime".
* `order` - (Optional, String) Sorting order of the output list. Valid values: ASC (ascending) and DESC (descending). Default: DESC.
* `tag_filters` - (Optional, List) Tag filters, e.g., [{ "TagKey": "TagKeyA", "TagValue": ["TagValueA"] }].
* `ti_project_id` - (Optional, String) TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.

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

      * `enable` - Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
      * `key_id` - KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.
      * `password` - Password, base64 encoded; when keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.
      * `secret_id` - User credential ID. Note: This field may return null, indicating that no valid values can be obtained.
      * `username` - Username. Note: This field may return null, indicating that no valid values can be obtained.
    * `allow_save_all_content` - Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
    * `bucket` - Bucket.Note: This field may return null, indicating that no valid values can be obtained.
    * `cpu` - Number of CPU cores, which is required to be configured when resource groups are used. Unit: 1/1000, where 1000 represents 1 core.
    * `gpu_type` - GPU card type, which is required to be configured when resource groups are used.
    * `gpu` - Number of GPU cards, which is required to be configured when resource groups are used. Unit: 1/100, where 100 represents 1 card.
    * `image_name` - Image name.Note: This field may return null, indicating that no valid values can be obtained.
    * `image_secret` - Username and password information of the image repository (required only when ImageType is CUSTOM for a third-party image). Note: This field may return null, indicating that no valid values can be obtained.
    * `image_type` - Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
    * `image_url` - Image address.
    * `instance_num` - Number of compute nodes.
    * `instance_type_alias` - CVM instance specification name. CVM instance specification (for postpaid billing). Valid values: 4C8G 8C16G 8C32G 16C32G 6C64G 24C48G 24C96G 32C64G 32C128G 8C40G V100*1 8C80G V100*2 32C160G V100*4 72C320G V100*8 32C128G T4*1 40C160G T4*2 80C32.
    * `instance_type` - CVM instance specification ID. CVM instance specification (for postpaid billing). Valid values: TI.S.LARGE.POST: 4C8G TI.S.2XLARGE16.POST: 8C16G TI.S.2XLARGE32.POST: 8C32G TI.S.4XLARGE32.POST: 16C32G TI.S.4XLARGE64.POST: 16C64G TI.S.6XLARGE48.POST: 24C48G TI.S.6XLARGE96.POST: 24C96G TI.S.8XLARGE64.POST: 32C64G TI.S.8XLARGE128.POST: 32C128G TI.GN10.2XLARGE40.POST: 8C40G V100*1 TI.GN10.5XLARGE80.POST: 18C80G V100*2 TI.GN10.10XLARGE160.POST: 32C160G V100*4 TI.GN10.20XLARGE320.POST: 72C320G V100*8 TI.GN7.8XLARGE128.POST: 32C128G T4*1 TI.GN7.10XLARGE160.POST: 40C160G T4*2 TI.GN7.20XLARGE320.POST: 80C32.
    * `is_platform_operator` - Whether the operation is performed by the platform.
    * `is_private` - Whether it is invisible to the outside. When true, the Value of this environment variable is a sensitive value.
    * `memory` - Memory size, in MB. This parameter needs to be configured when resource groups are used.
    * `mount_params` - Custom COSFS mount parameters, used to override the default cosfs2 configuration.
    * `name` - Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.
    * `operation_type` - Operation type.
    * `paths` - Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
    * `rdma_config` - RDMA configuration. Note: This field may return null, indicating that no valid values can be obtained.
    * `region` - Region.Note: This field may return null, indicating that no valid values can be obtained.
    * `registry_id` - Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
    * `registry_region` - Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
    * `role` - Role. For example, PS, WORKER, DRIVER, and EXECUTOR.
    * `sub_uin_name` - Operator sub-account name.
    * `sub_uin` - Operator sub-account UIN.
    * `support_data_pipeline` - Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.
    * `tag_key` - Tag key.Note: This field may return null, indicating that no valid values can be obtained.
    * `tag_value` - Tag value.Note: This field may return null, indicating that no valid values can be obtained.
    * `value` - Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.
  * `app_id` - Task AppId.
  * `billing_info` - Billing amount information, e.g., 2.00 CNY/hour (pay-as-you-go).
  * `callback_url` - Callback URL. Note: This field may return null, indicating that no valid values can be obtained.
  * `charge_status` - Billing status, e.g., BILLING (billing in progress), ARREARS_STOP (stopped due to arrears), NOT_BILLING (not billed).
  * `charge_type` - Billing mode.
  * `create_time` - Creation time.
  * `end_time` - Training end time. Note: This field may return null, indicating that no valid values can be obtained.
  * `envs` - Environment variables.
  * `failure_reason` - Failure reason. Note: This field may return null, indicating that no valid values can be obtained.
  * `framework_environment` - Framework runtime environment. Note: This field may return null, indicating that no valid values can be obtained.
  * `framework_name` - Framework name. Note: This field may return null, indicating that no valid values can be obtained.
  * `framework_version` - Training framework version. Note: This field may return null, indicating that no valid values can be obtained.
  * `id` - Training task ID.
  * `image_info` - Custom image information. Note: This field may return null, indicating that no valid values can be obtained.
  * `latest_operator_info` - Operator information.
  * `message` - Task message. Note: This field may return null, indicating that no valid values can be obtained.
  * `name` - Training task name.
  * `output` - Training output.
  * `resource_config_infos` - Resource configuration.
  * `resource_group_id` - Dedicated resource group for prepaid billing. Note: This field may return null, indicating that no valid values can be obtained.
  * `resource_group_name` - Dedicated resource group name for prepaid billing.
  * `runtime_in_seconds` - Runtime in seconds. Note: This field may return null, indicating that no valid values can be obtained.
  * `start_time` - Training start time. Note: This field may return null, indicating that no valid values can be obtained.
  * `status` - Task status. Valid values: SUBMITTING (submitting), PENDING (waiting in queue), STARTING (starting), RUNNING (running), STOPPING (stopping), STOPPED (stopped), FAILED (failed), SUCCEED (completed), SUBMIT_FAILED (submission failed).
  * `sub_uin_name` - Task creator name. Note: This field may return null, indicating that no valid values can be obtained.
  * `sub_uin` - Task sub-account UIN information. Note: This field may return null, indicating that no valid values can be obtained.
  * `tags` - Tag configuration. Note: This field may return null, indicating that no valid values can be obtained.
  * `training_mode` - Training mode, e.g., PS_WORKER, DDP, MPI, HOROVOD. Note: This field may return null, indicating that no valid values can be obtained.
  * `update_time` - Update time.
* `id` - ID of the data source, a random token.
* `training_task_set` - Training task set.


