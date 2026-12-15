---
subcategory: "TencentCloud TI Platform(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_model_service"
sidebar_current: "docs-tencentcloud-resource-tione_model_service"
description: |-
  Provides a resource to manage a TI-ONE model service.
---

# tencentcloud_tione_model_service

Provides a resource to manage a TI-ONE model service.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `authorization_enable` - (Optional, Bool) Whether to enable API authentication. When enabled, a token is generated automatically and access requires token authentication.
* `callback_url` - (Optional, String) Callback address used to call back the service creation status. See the TI-ONE callback description for the format and content details.
* `charge_type` - (Optional, String) Billing mode: PREPAID (yearly/monthly subscription) or POSTPAID_BY_HOUR (pay-as-you-go).
* `command_base64` - (Optional, String) The startup command of the service, input in base64 format. When both Command and this parameter are configured, only this parameter takes effect.
* `command` - (Optional, String) The startup command of the service. If special characters cause configuration failure, use CommandBase64.
* `create_source` - (Optional, String) Creation source: AUTO_ML (auto learning), AUTO_ML_FORMAL (auto learning formal release), DEFAULT (default).
* `cron_scale_jobs` - (Optional, Set) Scheduled task configuration, required when using a scheduled policy.
* `deploy_type` - (Optional, String) Deployment type of the service, defaults to STANDARD. Valid values: STANDARD (standard deployment), DIST (multi-node distributed deployment), ROLE_SET (multi-role deployment).
* `env` - (Optional, Set) Environment variables, an optional parameter used to configure environment variables in the container.
* `gateway_config` - (Optional, Object) Gateway configuration.
* `gateway_log_config` - (Optional, Object) Gateway log delivery configuration.
* `grpc_enable` - (Optional, Bool) Whether to enable the grpc port.
* `health_probe` - (Optional, Object) Health probe.
* `horizontal_pod_autoscaler` - (Optional, Object) Automatic scaling information.
* `hybrid_billing_prepaid_replicas` - (Optional, Int) Effective when the billing mode is HYBRID_PAID, used to indicate the number of prepaid instances under the hybrid billing mode.
* `image_info` - (Optional, Object) Image information, configuring the image address and other information required by the service.
* `infer_template_id` - (Optional, String) Inference template ID, used in the built-in large model scenario.
* `instance_per_replicas` - (Optional, Int) Number of instances per replica, only effective when the deployment type is DIST, defaults to 1.
* `instance_type` - (Optional, String) Use a value from the specification list returned by the DescribeBillingSpecs API, or refer to the instance list, e.g. TI.S.MEDIUM.POST 2C4G, TI.S.LARGE.POST 4C8G, TI.S.2XLARGE16.POST 8C16G, TI.S.2XLARGE32.POST 8C32G, TI.S.4XLARGE32.POST 16C32G, TI.S.4XLARGE64.POST 16C64G, TI.S.6XLARGE48.POST 24C48G, TI.S.6XLARGE96.POST 24C96G, TI.S.8XLARGE64.POST 32C64G, TI.S.8XLARGE128.POST 32C128G.
* `log_config` - (Optional, Object) Log configuration, required when delivering service logs to a specified cls.
* `log_enable` - (Optional, Bool) Whether to enable log delivery. When enabled, the delivery destination cls must be configured.
* `model_hot_update_enable` - (Optional, Bool) Whether to enable model hot update. Disabled by default.
* `model_info` - (Optional, Object) Model information, required when a model needs to be mounted.
* `model_turbo_enable` - (Optional, Bool) Whether to enable model acceleration, only effective for models in StableDiffusion (dynamic acceleration) format.
* `new_version` - (Optional, Bool) Whether to add a new version.
* `pre_stop_command` - (Optional, List) Commands executed before the service instance stops. The instance ends after execution completes or after the graceful termination period is exceeded.
* `priority` - (Optional, Int) Priority of the service. Value range: [0, 9].
* `replicas` - (Optional, Int) Number of instances. PREPAID and POSTPAID_BY_HOUR: under manual scaling, the number of instances; under automatic scaling, the number of instances of the default time-based policy. HYBRID_PAID: under manual scaling for pay-as-you-go instances, the number of instances; under automatic scaling, the number of instances of the default time policy.
* `resource_group_id` - (Optional, String) Resource group ID under the prepaid mode, unique within the same service group.
* `resource_supply_attribute` - (Optional, Object) Resource supply attribute (supply modes such as tidal and spot). Empty means regular pay-as-you-go.
* `resources` - (Optional, Object) Resource description, specifying the cpu, memory, gpu and other information under the yearly/monthly subscription mode; not required for pay-as-you-go.
* `rolling_update` - (Optional, Object) Rolling update strategy.
* `scale_mode` - (Optional, String) Scaling type. Valid values: AUTO (automatic), MANUAL (manual). Defaults to MANUAL.
* `scale_strategy` - (Optional, String) Automatic scaling strategy configuration: HPA (elastic scaling via HPA), CRON (scaling via scheduled tasks).
* `scheduled_action` - (Optional, Object) Scheduled stop configuration.
* `scheduling_strategy` - (Optional, String) Scheduling strategy: binpack (fill up whole machines first to avoid GPU fragments, default), spread (spread across nodes to ensure high availability).
* `service_category` - (Optional, String) Service category.
* `service_description` - (Optional, String) Description of the model service.
* `service_eip` - (Optional, Object) Whether to enable TIONE internal network access to the external network. This feature only supports pay-as-you-go instance types and prepaid instances purchased from the TIONE platform; it does not take effect when using a resource group selected from CVM.
* `service_group_id` - (Optional, String) Service group ID, required when adding a new version.
* `service_group_name` - (Optional, String) Service group name. Up to 60 characters, only letters, numbers, underscore `_` and hyphen `-` are supported, and it must start with a letter or number.
* `service_limit` - (Optional, Object) Service rate limiting configuration.
* `service_port` - (Optional, Int) Service port, only effective with non-built-in images, defaults to 8501. Values 8501-8510, 6006 and 9092 are not supported.
* `sidecar` - (Optional, Object) Sidecar configuration.
* `tags` - (Optional, Set) Tencent Cloud tags.
* `termination_grace_period_seconds` - (Optional, Int) Graceful termination period of the service, in seconds. Defaults to 30, minimum is 1.
* `ti_project_id` - (Optional, String) TI workspace ID. Required when using a non-default workspace; not needed when using the default workspace.
* `volume_mount` - (Optional, Object) Mount configuration, currently only CFS is supported.
* `volume_mounts` - (Optional, Set) Data disk batch mount configuration, currently only CFS is supported. Only effective for model sources of Tencent Cloud storage, Tencent Cloud container image, resource group and data source.

The `cron_scale_jobs` object supports the following:

* `schedule` - (Required, String) Cron expression indicating the task execution time, accurate to the minute.
* `exclude_dates` - (Optional, Set) Exception times, Cron expressions. Tasks are not executed at these times. Up to 3 entries are supported.
* `max_replicas` - (Optional, Int) Target maximum number of instances.
* `min_replicas` - (Optional, Int) Target minimum number of instances.
* `name` - (Optional, String) Scheduled task name.
* `target_replicas` - (Optional, Int) Target number of instances.

The `env` object supports the following:

* `is_private` - (Optional, Bool) Whether it is invisible to the outside. `true` indicates the Value of the environment variable is sensitive.
* `name` - (Optional, String) Environment variable key.
* `value` - (Optional, String) Environment variable value.

The `gateway_config` object supports the following:

* `gateway_type` - (Optional, String) Gateway type.
* `hash_header_key` - (Optional, String) Header field name used by consistent hashing.
* `scheduling_algorithm` - (Optional, String) Gateway scheduling algorithm: round robin, consistent hashing, etc.

The `gateway_log_config` object supports the following:

* `logset_id` - (Required, String) CLS log set to which the gateway logs are delivered.
* `topic_id` - (Required, String) CLS topic to which the gateway logs are delivered.

The `health_probe` object supports the following:

* `liveness_probe` - (Optional, Object) Liveness probe.
* `readiness_probe` - (Optional, Object) Readiness probe.
* `startup_probe` - (Optional, Object) Startup probe.

The `liveness_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of failures considered as detection failure.
* `initial_delay_seconds` - (Optional, Int) Delay before waiting for the service to start.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of successes considered as detection success, defaults to 3 for readiness and 1 for liveness/startup.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `liveness_probe` supports the following:

* `action_type` - (Optional, String) Action type.
* `exec` - (Optional, Object) Exec action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP socket action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Command.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) Path.
* `port` - (Optional, Int) Port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Port.

The `readiness_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of failures considered as detection failure.
* `initial_delay_seconds` - (Optional, Int) Delay before waiting for the service to start.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of successes considered as detection success, defaults to 3 for readiness and 1 for liveness/startup.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `readiness_probe` supports the following:

* `action_type` - (Optional, String) Action type.
* `exec` - (Optional, Object) Exec action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP socket action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Command.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) Path.
* `port` - (Optional, Int) Port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Port.

The `startup_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of failures considered as detection failure.
* `initial_delay_seconds` - (Optional, Int) Delay before waiting for the service to start.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of successes considered as detection success, defaults to 3 for readiness and 1 for liveness/startup.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `startup_probe` supports the following:

* `action_type` - (Optional, String) Action type.
* `exec` - (Optional, Object) Exec action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP socket action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Command.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) Path.
* `port` - (Optional, Int) Port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Port.

The `horizontal_pod_autoscaler` object supports the following:

* `hpa_metrics` - (Required, Set) Supported metrics: gpu-util (GPU utilization, range {10, 100}), cpu-util (CPU utilization, range {10, 100}), memory-util (memory utilization, range {10, 100}).
* `max_replicas` - (Required, Int) Maximum number of instances.
* `min_replicas` - (Required, Int) Minimum number of instances.
* `scale_down_stabilization_window_seconds` - (Optional, Int) Scale-down stabilization window, in seconds.
* `scale_up_stabilization_window_seconds` - (Optional, Int) Scale-up stabilization window, in seconds.

The `hpa_metrics` object of `horizontal_pod_autoscaler` supports the following:

* `name` - (Required, String) Metric name.
* `value` - (Required, Int) Metric value.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type: TCR (Tencent Cloud TCR image), CCR (Tencent Cloud TCR personal edition image), PreSet (platform preset image), CUSTOM (third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.
* `image_name` - (Optional, String) Image name.
* `image_secret` - (Optional, Object) Image repository username and password information, only required when ImageType is CUSTOM (third-party image).
* `registry_id` - (Optional, String) Instance ID of the TCR image.
* `registry_region` - (Optional, String) Region of the TCR image.
* `support_data_pipeline` - (Optional, Bool) Whether data pipeline is supported.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS key ID used to encrypt the password.
* `password` - (Optional, String) Password, base64 encoded; encrypted when KeyId is not empty.
* `secret_id` - (Optional, String) User credential ID.
* `username` - (Optional, String) Username.

The `log_config` object supports the following:

* `logset_id` - (Required, String) CLS log set to which the logs are delivered.
* `topic_id` - (Required, String) CLS topic to which the logs are delivered.

The `model_info` object supports the following:

* `model_version_id` - (Required, String) Model version ID, the ID returned by DescribeTrainingModelVersion when querying the model. For auto-learning models, fill in the auto-learning task ID.
* `algorithm_framework` - (Optional, String) Algorithm framework of the model, reserved.
* `cos_path_info` - (Optional, Object) COS path information.
* `goose_fsx` - (Optional, Object) GooseFSx configuration, effective when ModelSource is GooseFSx.
* `is_private_model` - (Optional, Bool) Whether it is a privatized large model.
* `model_category` - (Optional, String) Category of the model: MultiModal (multimodal), LLM (text large model).
* `model_format` - (Optional, String) Model format.
* `model_id` - (Optional, String) Model ID.
* `model_name` - (Optional, String) Model name.
* `model_source` - (Optional, String) Model source.
* `model_type` - (Optional, String) Model type, defaults to NORMAL. Valid values: ACCELERATE (accelerated model), AUTO_ML (auto-learning model).
* `model_version` - (Optional, String) Model version.
* `public_data_source` - (Optional, Object) Data source configuration.

The `cos_path_info` object of `model_info` supports the following:

* `bucket` - (Required, String) Bucket.
* `paths` - (Required, Set) Path list, only a single path is currently supported.
* `region` - (Required, String) Region.
* `mount_params` - (Optional, String) COSFS custom mount parameters, used to override the cosfs2 default configuration.

The `goose_fsx` object of `model_info` supports the following:

* `id` - (Optional, String) GooseFSx instance ID.
* `path` - (Optional, String) Path to be mounted on the GooseFSx instance.

The `public_data_source` object of `model_info` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Sub path relative to the data source.

The `resource_supply_attribute` object supports the following:

* `cluster_type` - (Optional, String) Cluster type. Valid values: DEFAULT (default cluster), THIRD (third-party cluster). Default value: DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.

The `resources` object supports the following:

* `cpu` - (Required, Int) CPU resource, in 1/1000 core.
* `memory` - (Required, Int) Memory resource, in 1M.
* `data_disk` - (Optional, Int) Data disk size (GB).
* `enable_rdma` - (Optional, Bool) Whether to enable RDMA.
* `gpu_type` - (Optional, String) GPU card model, T4 or V100. Only the current GPU card model is displayed; when multiple types are used at the same time, refer to the value of RealGpuDetailSet.
* `gpu` - (Optional, Int) Number of GPU cards, in 0.01 unit of the GpuType. Gpu=100 indicates one GPU card is used, but the card here may be a virtualized 1/4 card or a whole card.
* `rdma_number` - (Optional, Int) RDMA number.
* `rdma` - (Optional, Int) RDMA, value range: [0, 99].
* `real_gpu_detail_set` - (Optional, Set) No need to fill in when creating or updating, for display only. Detailed GPU usage information.
* `real_gpu` - (Optional, Int) No need to fill in when creating or updating. For pay-as-you-go non-whole-card instances, the actual GPU card resources. RealGpu=100 indicates one actual GPU card is used.
* `root_disk` - (Optional, Int) Root disk size (GB).

The `real_gpu_detail_set` object of `resources` supports the following:

* `name` - (Optional, String) GPU card type; valid values: V100, A100, T4.
* `value` - (Optional, Int) Number of GPU cards, in 1/100 card, e.g. 100 indicates 1 card.

The `rolling_update` object supports the following:

* `max_surge` - (Optional, Object) Maximum new instances added during rolling update.
* `max_unavailable` - (Optional, Object) Maximum unavailable instances during rolling update.

The `max_surge` object of `rolling_update` supports the following:

* `type` - (Optional, String) Num or Percent, indicating quantity and percentage respectively. Defaults to Num.
* `value` - (Optional, Int) Value.

The `max_unavailable` object of `rolling_update` supports the following:

* `type` - (Optional, String) Num or Percent, indicating quantity and percentage respectively. Defaults to Num.
* `value` - (Optional, Int) Value.

The `scheduled_action` object supports the following:

* `schedule_stop_time` - (Optional, String) Time to perform the scheduled stop, in the format: 2022-01-26T19:46:22+08:00.
* `schedule_stop` - (Optional, Bool) Whether to stop the service on schedule, true or false. When true, ScheduleStopTime is required; when false, ScheduleStopTime does not take effect.

The `service_eip` object supports the following:

* `enable_eip` - (Optional, Bool) Whether to enable TIONE internal network access to the external network.
* `subnet_id` - (Optional, String) User subnet ID.
* `vpc_id` - (Optional, String) User VPC ID.

The `service_limit` object supports the following:

* `enable_instance_req_limit` - (Optional, Bool) Whether to enable the maximum concurrency limit per instance, true or false. When true, InstanceReqLimit is required.
* `enable_instance_rps_limit` - (Optional, Bool) Whether to enable instance-level rate limiting, true or false. When true, InstanceRpsLimit is required.
* `instance_req_limit` - (Optional, Int) Maximum concurrency of each service instance.
* `instance_rps_limit` - (Optional, Int) Request per second limit of each service instance, 0 means no limit.

The `sidecar` object supports the following:

* `image_info` - (Optional, Object) Image configuration.

The `image_info` object of `sidecar` supports the following:

* `image_type` - (Required, String) Image type: TCR (Tencent Cloud TCR image), CCR (Tencent Cloud TCR personal edition image), PreSet (platform preset image), CUSTOM (third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.
* `image_name` - (Optional, String) Image name.
* `image_secret` - (Optional, Object) Image repository username and password information, only required when ImageType is CUSTOM (third-party image).
* `registry_id` - (Optional, String) Instance ID of the TCR image.
* `registry_region` - (Optional, String) Region of the TCR image.
* `support_data_pipeline` - (Optional, Bool) Whether data pipeline is supported.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS key ID used to encrypt the password.
* `password` - (Optional, String) Password, base64 encoded; encrypted when KeyId is not empty.
* `secret_id` - (Optional, String) User credential ID.
* `username` - (Optional, String) Username.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

The `volume_mount` object supports the following:

* `cfs_config` - (Optional, Object) CFS configuration information.
* `mount_path` - (Optional, String) Custom mount path inside the container.
* `public_data_source` - (Optional, Object) Configuration information when mounting a data source.
* `volume_source_type` - (Optional, String) Mount source type: CFS, COS, PUBLIC_DATA_SOURCE. Defaults to CFS.

The `cfs_config` object of `volume_mount` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) CFS mount type, valid values: STORAGE (storage extension mode), SOURCE (data source mode). Defaults to STORAGE.
* `protocol` - (Optional, String) Protocol: 1 (NFS), 2 (TURBO).

The `public_data_source` object of `volume_mount` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Sub path relative to the data source.

The `volume_mounts` object supports the following:

* `cfs_config` - (Optional, Object) CFS configuration information.
* `mount_path` - (Optional, String) Custom mount path inside the container.
* `public_data_source` - (Optional, Object) Configuration information when mounting a data source.
* `volume_source_type` - (Optional, String) Mount source type: CFS, COS, PUBLIC_DATA_SOURCE. Defaults to CFS.

The `cfs_config` object of `volume_mounts` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) CFS mount type, valid values: STORAGE (storage extension mode), SOURCE (data source mode). Defaults to STORAGE.
* `protocol` - (Optional, String) Protocol: 1 (NFS), 2 (TURBO).

The `public_data_source` object of `volume_mounts` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Sub path relative to the data source.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateModelService](https://www.tencentcloud.com/search/?wd=CreateModelService&type=document&lang=en)
  - [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
* Read: [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
* Update:
  - [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
  - [ModifyModelService](https://www.tencentcloud.com/search/?wd=ModifyModelService&type=document&lang=en)
* Delete: [DeleteModelService](https://www.tencentcloud.com/search/?wd=DeleteModelService&type=document&lang=en)

## Import

Tione model service can be imported using the id, e.g.

```
terraform import tencentcloud_tione_model_service.example msvc-12345
```

