---
subcategory: "TencentCloud TI-ONE(tione)"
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

## Argument Reference

The following arguments are supported:

* `authorization_enable` - (Optional, Bool) Whether to enable authentication.Note: This field may return null, indicating that no valid values can be obtained.
* `callback_url` - (Optional, String) Callback address, used to call back the service creation status information. For details of the callback format and content, see https://cloud.tencent.com/document/product/851/84292.
* `charge_type` - (Optional, String) Billing type.Note: This field may return null, indicating that no valid values can be obtained.
* `command_base64` - (Optional, String) Startup command of the service, entered in base64 format. When it is configured together with Command, only this parameter takes effect.
* `command` - (Optional, String) Service startup command.Note: This field may return null, indicating that no valid values can be obtained.
* `create_source` - (Optional, String) Creation source of the service.AUTO_ML: comes from one-click release of automatic learning.DEFAULT: other sources.Note: This field may return null, indicating that no valid values can be obtained.
* `cron_scale_jobs` - (Optional, List) Scheduled scaling task.Note: This field may return null, indicating that no valid values can be obtained.
* `deploy_type` - (Optional, String) Deployment type of the service. Valid values: STANDARD (standard deployment) and DIST (multi-machine distributed deployment). The default value is STANDARD.Note: This field may return null, indicating that no valid values can be obtained.
* `env` - (Optional, List) Environment variables.Note: This field may return null, indicating that no valid values can be obtained.
* `gateway_config` - (Optional, Object) Gateway-related configuration.
* `gateway_log_config` - (Optional, Object) Configuration related to gateway log delivery.
* `grpc_enable` - (Optional, Bool) Whether to enable the gRPC port.
* `health_probe` - (Optional, Object) Health probe.
* `horizontal_pod_autoscaler` - (Optional, Object) HPA configurations.Note: This field may return null, indicating that no valid values can be obtained.
* `hybrid_billing_prepaid_replicas` - (Optional, Int) This parameter is valid when the billing mode is HYBRID_PAID, and is used to identify the number of prepaid instances in the hybrid billing mode. The default value is 1 if this parameter is left unspecified.Note: This field may return null, indicating that no valid values can be obtained.
* `image_info` - (Optional, Object) Image information.Note: This field may return null, indicating that no valid values can be obtained.
* `infer_template_id` - (Optional, String) Inference template ID.
* `instance_per_replicas` - (Optional, Int) Number of instances per replica. This parameter is valid only when the deployment type is DIST. Default value: 1.Note: This field may return null, indicating that no valid values can be obtained.
* `instance_type` - (Optional, String) Type specifications corresponding to the postpaid instance.Note: This field may return null, indicating that no valid values can be obtained.
* `log_config` - (Optional, Object) Log configurations.Note: This field may return null, indicating that no valid values can be obtained.
* `log_enable` - (Optional, Bool) Whether to enable logs.Note: This field may return null, indicating that no valid values can be obtained.
* `model_hot_update_enable` - (Optional, Bool) Whether to enable hot update for the model. By default, hot update is disabled.Note: This field may return null, indicating that no valid values can be obtained.
* `model_info` - (Optional, Object) Model information.Note: This field may return null, indicating that no valid values can be obtained.
* `model_turbo_enable` - (Optional, Bool) Whether to enable model acceleration, which is only valid for models in the StableDiffusion (dynamic acceleration) format.Note: This field may return null, indicating that no valid values can be obtained.
* `new_version` - (Optional, Bool) Whether to add a new version.
* `pre_stop_command` - (Optional, List) Command executed before the service instance stops. The instance ends after the command execution is completed or after the execution time exceeds the graceful exit time limit.
* `priority` - (Optional, Int) Service priority. Value range: [0, 9].
* `replicas` - (Optional, Int) Expected number of running Pods. The instance is 0 when the stop status is reached.Corresponding relationships under different billing and scaling modes are as follows.PREPAID and POSTPAID_BY_HOUR:Corresponding number of instances in the manual scaling mode.Corresponding number of instances based on the default time-based policy in the auto-scaling mode.HYBRID_PAID: Corresponding number of instances for postpaid instances in the manual scaling mode.Corresponding number of instances under the default time-based policy for postpaid instances in the auto-scaling mode.Note: This field may return null, indicating that no valid values can be obtained.
* `resource_group_id` - (Optional, String) Resource group ID for yearly/monthly subscription services. The value is null for pay-as-you-go services.Note: This field may return null, indicating that no valid values can be obtained.
* `resource_supply_attribute` - (Optional, Object) Resource supply attributes (supply modes such as tide and spot). An empty value indicates regular pay-as-you-go.
* `resources` - (Optional, Object) Resource information.Note: This field may return null, indicating that no valid values can be obtained.
* `rolling_update` - (Optional, Object) Rolling update configurations.
* `scale_mode` - (Optional, String) Instance quantity adjusting mode. Defaults to manual.Supported valid values: AUTO (automatic), MANUAL (manual).Note: This field may return null, indicating that no valid values can be obtained.
* `scale_strategy` - (Optional, String) Scheduled scaling policy.Note: This field may return null, indicating that no valid values can be obtained.
* `scheduled_action` - (Optional, Object) Deprecated. See the corresponding field in ServiceInfo.Note: This field may return null, indicating that no valid values can be obtained.
* `scheduling_strategy` - (Optional, String) Scheduling strategy. [binpack] preferentially fills up a whole machine to avoid fragmented GPUs (default); [spread] preferentially spreads across nodes to ensure high service availability.
* `service_category` - (Optional, String) Service category.
* `service_description` - (Optional, String) Service description.Note: This field may return null, indicating that no valid values can be obtained.
* `service_eip` - (Optional, Object) Settings of enabling the TI-ONE private network to access external resources.Note: This field may return null, indicating that no valid values can be obtained.
* `service_group_id` - (Optional, String) Service group ID.
* `service_group_name` - (Optional, String) Service group name.
* `service_limit` - (Optional, Object) Deprecated. See the corresponding field in ServiceInfo.Note: This field may return null, indicating that no valid values can be obtained.
* `service_port` - (Optional, Int) Service port, with the default value of 8501.Note: This field may return null, indicating that no valid values can be obtained.
* `sidecar` - (Optional, Object) Sidecar configuration.
* `tags` - (Optional, Set) Tag of the service.Note: This field may return null, indicating that no valid values can be obtained.
* `termination_grace_period_seconds` - (Optional, Int) Graceful exit time limit of the service, in seconds. Default value: 30. Minimum value: 1.
* `ti_project_id` - (Optional, String) TI workspace ID. The workspace ID must be specified when using a non-default workspace, and can be omitted for the default workspace.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.
* `volume_mount` - (Optional, Object) Mounting.Note: This field may return null, indicating that no valid values can be obtained.
* `volume_mounts` - (Optional, List) Batch data disk mounting configurations.
* `weights` - (Optional, List) Weight settings.

The `cron_scale_jobs` object supports the following:

* `schedule` - (Required, String) Cron expression, which identifies the task execution time, and is accurate to minutes.
* `exclude_dates` - (Optional, List) Exception periods, defined by Cron expressions, during which tasks are not executed. Up to 3 Cron expressions are supported.Note: This field may return null, indicating that no valid values can be obtained.
* `max_replicas` - (Optional, Int) Maximum target.Note: This field may return null, indicating that no valid values can be obtained.
* `min_replicas` - (Optional, Int) Minimum target.Note: This field may return null, indicating that no valid values can be obtained.
* `name` - (Optional, String) Scheduled task name.Note: This field may return null, indicating that no valid values can be obtained.
* `target_replicas` - (Optional, Int) Number of target instances.Note: This field may return null, indicating that no valid values can be obtained.

The `env` object supports the following:

* `is_private` - (Optional, Bool) Whether it is invisible to the outside. When true, the Value of this environment variable is a sensitive value.
* `name` - (Optional, String) Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.
* `value` - (Optional, String) Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.

The `gateway_config` object supports the following:

* `gateway_type` - (Optional, String) Gateway type.
* `hash_header_key` - (Optional, String) Header field name used for consistent hashing.
* `scheduling_algorithm` - (Optional, String) Gateway scheduling algorithm, such as round-robin and consistent hashing.

The `gateway_log_config` object supports the following:

* `logset_id` - (Required, String) Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.
* `topic_id` - (Required, String) Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.

The `health_probe` object supports the following:

* `liveness_probe` - (Optional, Object) Liveness probe.
* `readiness_probe` - (Optional, Object) Readiness probe.
* `startup_probe` - (Optional, Object) Startup probe.

The `liveness_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of acknowledged failed detections.
* `initial_delay_seconds` - (Optional, Int) Delay in waiting for a service startup.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of acknowledged successful detections. The default values for readiness, liveness, and startup statuses are 3, 1, and 1.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `liveness_probe` supports the following:

* `action_type` - (Optional, String) Probe type. The default value is HTTPGet. Valid values: HTTPGet, Exec, and TCPSocket.
* `exec` - (Optional, Object) Executes check command action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP Socket check action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Execution command list.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) HTTP path.
* `port` - (Optional, Int) Called port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Called port.

The `readiness_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of acknowledged failed detections.
* `initial_delay_seconds` - (Optional, Int) Delay in waiting for a service startup.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of acknowledged successful detections. The default values for readiness, liveness, and startup statuses are 3, 1, and 1.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `readiness_probe` supports the following:

* `action_type` - (Optional, String) Probe type. The default value is HTTPGet. Valid values: HTTPGet, Exec, and TCPSocket.
* `exec` - (Optional, Object) Executes check command action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP Socket check action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Execution command list.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) HTTP path.
* `port` - (Optional, Int) Called port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Called port.

The `startup_probe` object of `health_probe` supports the following:

* `failure_threshold` - (Optional, Int) Number of acknowledged failed detections.
* `initial_delay_seconds` - (Optional, Int) Delay in waiting for a service startup.
* `period_seconds` - (Optional, Int) Polling check interval.
* `probe_action` - (Optional, Object) Probe action.
* `success_threshold` - (Optional, Int) Number of acknowledged successful detections. The default values for readiness, liveness, and startup statuses are 3, 1, and 1.
* `timeout_seconds` - (Optional, Int) Check timeout duration.

The `probe_action` object of `startup_probe` supports the following:

* `action_type` - (Optional, String) Probe type. The default value is HTTPGet. Valid values: HTTPGet, Exec, and TCPSocket.
* `exec` - (Optional, Object) Executes check command action.
* `http_get` - (Optional, Object) HTTP GET action.
* `tcp_socket` - (Optional, Object) TCP Socket check action.

The `exec` object of `probe_action` supports the following:

* `command` - (Optional, List) Execution command list.

The `http_get` object of `probe_action` supports the following:

* `path` - (Optional, String) HTTP path.
* `port` - (Optional, Int) Called port.

The `tcp_socket` object of `probe_action` supports the following:

* `port` - (Optional, Int) Called port.

The `horizontal_pod_autoscaler` object supports the following:

* `hpa_metrics` - (Required, List) Supported."gpu-util": GPU utilization; value range: 10-100. "cpu-util": CPU utilization; value range: 10-100. "memory-util": memory utilization; value range: 10-100. "service-qps": the QPS value of single instances; value range: 1-5000."concurrency-util": the number of concurrent requests of single instances. Value range: 1-100000.Note: This field may return null, indicating that no valid values can be obtained.
* `max_replicas` - (Required, Int) Maximum number of instances.Note: This field may return null, indicating that no valid values can be obtained.
* `min_replicas` - (Required, Int) Minimum number of instances.Note: This field may return null, indicating that no valid values can be obtained.
* `scale_down_stabilization_window_seconds` - (Optional, Int) Scale-in cooldown period, in seconds.
* `scale_up_stabilization_window_seconds` - (Optional, Int) Scale-out cooldown period, in seconds.

The `hpa_metrics` object of `horizontal_pod_autoscaler` supports the following:

* `name` - (Required, String) Metric name.
* `value` - (Required, Int) Metric value.

The `image_info` object supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Username and password information of the image repository (required only when ImageType is CUSTOM for a third-party image). Note: This field may return null, indicating that no valid values can be obtained.
* `registry_id` - (Optional, String) Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `registry_region` - (Optional, String) Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `support_data_pipeline` - (Optional, Bool) Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.
* `password` - (Optional, String) Password, base64 encoded; when keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.
* `secret_id` - (Optional, String) User credential ID. Note: This field may return null, indicating that no valid values can be obtained.
* `username` - (Optional, String) Username. Note: This field may return null, indicating that no valid values can be obtained.

The `log_config` object supports the following:

* `logset_id` - (Required, String) Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.
* `topic_id` - (Required, String) Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.

The `model_info` object supports the following:

* `model_version_id` - (Required, String) The model version ID is returned by the DescribeTrainingModelVersion API when querying the model.Enter the task ID of the Automated Machine Learning (AutoML) model.
* `algorithm_framework` - (Optional, String) Algorithm framework corresponding to the model (reserved field).Note: This field may return null, indicating that no valid values can be obtained.
* `cos_path_info` - (Optional, Object) COS path information.
* `goose_fsx` - (Optional, Object) GooseFSx configuration. This parameter takes effect if ModelSource is GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.
* `is_private_model` - (Optional, Bool) Whether it is a private LLM.Note: This field may return null, indicating that no valid values can be obtained.
* `model_category` - (Optional, String) Model category. Valid values: MultiModal (multi-modal) and LLM (text LLM).
* `model_format` - (Optional, String) Model format.Note: This field may return null, indicating that no valid values can be obtained.
* `model_id` - (Optional, String) Model ID.
* `model_name` - (Optional, String) Model name.
* `model_source` - (Optional, String) Model source.
* `model_type` - (Optional, String) Default: NORMAL; accelerated model: ACCELERATE; automatic learning model: AUTO_ML.Note: This field may return null, indicating that no valid values can be obtained.
* `model_version` - (Optional, String) Model version.
* `public_data_source` - (Optional, Object) Data source configurations.

The `cos_path_info` object of `model_info` supports the following:

* `bucket` - (Required, String) Bucket.Note: This field may return null, indicating that no valid values can be obtained.
* `paths` - (Required, List) Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.
* `region` - (Required, String) Region.Note: This field may return null, indicating that no valid values can be obtained.
* `mount_params` - (Optional, String) Custom COSFS mount parameters, used to override the default cosfs2 configuration.

The `goose_fsx` object of `model_info` supports the following:

* `id` - (Optional, String) GooseFSx instance ID.
* `path` - (Optional, String) Path to mount the GooseFSx instance.

The `public_data_source` object of `model_info` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `resource_supply_attribute` object supports the following:

* `cluster_type` - (Optional, String) Cluster type. Enumeration values: DEFAULT: default cluster; THIRD: third-party cluster. Default value: DEFAULT.
* `supply_type` - (Optional, String) Resource supply type. TIDE: tide; SPOT: spot; empty: regular pay-as-you-go.

The `resources` object supports the following:

* `cpu` - (Required, Int) Processor resource, in 1/1000 cores.Note: This field may return null, indicating that no valid values can be obtained.
* `memory` - (Required, Int) Memory resource, in MB.Note: This field may return null, indicating that no valid values can be obtained.
* `data_disk` - (Optional, Int) Data disk size (GB).
* `enable_rdma` - (Optional, Bool) Indicates whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.
* `gpu_type` - (Optional, String) GPU card model. Valid values: T4 and V100. It only displays the current GPU card model. If multiple types of cards are used simultaneously, see the value of RealGpuDetailSet.Note: This field may return null, indicating that no valid values can be obtained.
* `gpu` - (Optional, Int) Number of GPU card resources, in 0.01 units of GpuType.Gpu=100 indicates the use of "1" GPU card. However, this "1" card could refer to a virtualized 1/4 card or a full physical card, depending on the instance type.Example 1: If the instance type includes 1 virtual GPU card, and each virtual GPU card corresponds to 1/4 of a physical T4 card, then GpuType=T4, Gpu=100, and RealGpu=25.Example 2: If the instance type includes 4 full GPU cards, and each card corresponds to 1 physical T4 card, then GpuType=T4, Gpu=400, and RealGpu=400.Note: This field may return null, indicating that no valid values can be obtained.
* `rdma_number` - (Optional, Int) RDMA number.
* `rdma` - (Optional, Int) RDMA. Value range: [0, 99].
* `real_gpu_detail_set` - (Optional, List) It is not required for creation or update operations. This field is used for display only. It involves detailed GPU usage information.
* `real_gpu` - (Optional, Int) It is not required for creation or update operations. This field is used for display only.The actual GPU card resources for postpaid instances using fractional GPU cards. This value represents the total number of actual physical GPU cards consumed.RealGpu=100 indicates the consumption of 1 GPU card. Depending on the actual instance type, this may represent: 4 instances each using a 1/4 card, 2 instances each using a 1/2 card, or 1 instance using a full card.
* `root_disk` - (Optional, Int) Root disk size (GB).

The `real_gpu_detail_set` object of `resources` supports the following:

* `name` - (Optional, String) GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.
* `value` - (Optional, Int) GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.

The `rolling_update` object supports the following:

* `max_surge` - (Optional, Object) Maximum number of new instances during rolling updates.
* `max_unavailable` - (Optional, Object) Maximum unavailability for rolling updates.

The `max_surge` object of `rolling_update` supports the following:

* `type` - (Optional, String) Valid values: Num and Percent, which indicate quantity and percentage respectively. The default value is Num.
* `value` - (Optional, Int) Numeric value.

The `max_unavailable` object of `rolling_update` supports the following:

* `type` - (Optional, String) Valid values: Num and Percent, which indicate quantity and percentage respectively. The default value is Num.
* `value` - (Optional, Int) Numeric value.

The `scheduled_action` object supports the following:

* `schedule_stop_time` - (Optional, String) Time to execute the scheduled stop. Format: "2022-01-26T19:46:22+08:00".
* `schedule_stop` - (Optional, Bool) Whether to stop the service on schedule. Valid values: true and false. If the value is true, ScheduleStopTime is required. If the value is false, ScheduleStopTime does not take effect.

The `service_eip` object supports the following:

* `enable_eip` - (Optional, Bool) Whether to enable access from the TI-ONE private network to external resources.Note: This field may return null, indicating that no valid values can be obtained.
* `subnet_id` - (Optional, String) User subnet ID.Note: This field may return null, indicating that no valid values can be obtained.
* `vpc_id` - (Optional, String) User VPC ID.Note: This field may return null, indicating that no valid values can be obtained.

The `service_limit` object supports the following:

* `enable_instance_req_limit` - (Optional, Bool) Whether to enable the maximum concurrency quantity limit for a single instance. Valid values: true and false. If the value is true, InstanceReqLimit is required. If the value is false, InstanceReqLimit does not take effect.
* `enable_instance_rps_limit` - (Optional, Bool) Whether to enable throttling and speed limit at the instance level. Valid values: true and false. If the value is true, InstanceRpsLimit is required. If the value is false, InstanceRpsLimit does not take effect.
* `instance_req_limit` - (Optional, Int) Maximum concurrency for each service instance.
* `instance_rps_limit` - (Optional, Int) Speed limit for the requests per second (RPS) of each service instance. 0 indicates no throttling.

The `sidecar` object supports the following:

* `image_info` - (Optional, Object) Image information.Note: This field may return null, indicating that no valid values can be obtained.

The `image_info` object of `sidecar` supports the following:

* `image_type` - (Required, String) Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).
* `image_url` - (Required, String) Image address.
* `allow_save_all_content` - (Optional, Bool) Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.
* `image_name` - (Optional, String) Image name.Note: This field may return null, indicating that no valid values can be obtained.
* `image_secret` - (Optional, Object) Username and password information of the image repository (required only when ImageType is CUSTOM for a third-party image). Note: This field may return null, indicating that no valid values can be obtained.
* `registry_id` - (Optional, String) Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `registry_region` - (Optional, String) Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.
* `support_data_pipeline` - (Optional, Bool) Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.

The `image_secret` object of `image_info` supports the following:

* `key_id` - (Optional, String) KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.
* `password` - (Optional, String) Password, base64 encoded; when keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.
* `secret_id` - (Optional, String) User credential ID. Note: This field may return null, indicating that no valid values can be obtained.
* `username` - (Optional, String) Username. Note: This field may return null, indicating that no valid values can be obtained.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.Note: This field may return null, indicating that no valid values can be obtained.
* `tag_value` - (Required, String) Tag value.Note: This field may return null, indicating that no valid values can be obtained.

The `volume_mount` object supports the following:

* `cfs_config` - (Optional, Object) Cloud File Storage (CFS) configuration information.
* `mount_path` - (Optional, String) Mounting path in the custom container.Note: This field may return null, indicating that no valid values can be obtained.
* `public_data_source` - (Optional, Object) Data source configurations.
* `volume_source_type` - (Optional, String) Mounting source type. Valid values: CFS and COS. The default value is CFS.

The `cfs_config` object of `volume_mount` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.

The `public_data_source` object of `volume_mount` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `volume_mounts` object supports the following:

* `cfs_config` - (Optional, Object) Cloud File Storage (CFS) configuration information.
* `mount_path` - (Optional, String) Mounting path in the custom container.Note: This field may return null, indicating that no valid values can be obtained.
* `public_data_source` - (Optional, Object) Data source configurations.
* `volume_source_type` - (Optional, String) Mounting source type. Valid values: CFS and COS. The default value is CFS.

The `cfs_config` object of `volume_mounts` supports the following:

* `id` - (Required, String) CFS instance ID.
* `path` - (Required, String) Storage path.
* `is_preset_storage` - (Optional, Bool) Whether it is platform preset storage.
* `mount_type` - (Optional, String) Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.
* `protocol` - (Optional, String) Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.

The `public_data_source` object of `volume_mounts` supports the following:

* `data_source_id` - (Optional, String) Data source ID.
* `sub_path` - (Optional, String) Relative subpath to the data source.

The `weights` object supports the following:

* `service_id` - (Required, String) Service ID.
* `weight` - (Required, Int) Traffic weight value. Under a ServiceGroup, different service versions allocate traffic according to weight proportions.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the model service.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateModelService](https://www.tencentcloud.com/search/?wd=CreateModelService&type=document&lang=en)
  - [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
  - [ModifyServiceGroupWeights](https://www.tencentcloud.com/search/?wd=ModifyServiceGroupWeights&type=document&lang=en)
* Read: [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
* Update:
  - [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
  - [ModifyModelService](https://www.tencentcloud.com/search/?wd=ModifyModelService&type=document&lang=en)
  - [ModifyServiceGroupWeights](https://www.tencentcloud.com/search/?wd=ModifyServiceGroupWeights&type=document&lang=en)
* Delete:
  - [DeleteModelService](https://www.tencentcloud.com/search/?wd=DeleteModelService&type=document&lang=en)
  - [DescribeModelService](https://www.tencentcloud.com/search/?wd=DescribeModelService&type=document&lang=en)
  - [ModifyModelService](https://www.tencentcloud.com/search/?wd=ModifyModelService&type=document&lang=en)

## Import

TI-ONE model service can be imported using the id, e.g.

```
terraform import tencentcloud_tione_model_service.example svc-12345
```

