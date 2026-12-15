package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &TioneModelServiceResource{}
	_ resource.ResourceWithImportState = &TioneModelServiceResource{}
)

// NewTioneModelServiceResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneModelServiceResource() resource.Resource {
	return &TioneModelServiceResource{}
}

// TioneModelServiceResource implements resource.Resource for
// tencentcloud_tione_model_service.
type TioneModelServiceResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// TioneModelServiceResourceModel maps the schema attributes. The state id is
// the ServiceId field of the create response (a single-value id).
//
// Computed minimalism: the only Computed attribute is `id`; every other
// attribute is a plain user-configured field, so Read never refreshes them
// (the create-only fields must not be refreshed per conventions section 2
// rule 6, and the describe response shape diverges from the write requests).
type TioneModelServiceResourceModel struct {
	Id                            types.String `tfsdk:"id"`
	TiProjectId                   types.String `tfsdk:"ti_project_id"`
	ServiceGroupId                types.String `tfsdk:"service_group_id"`
	ServiceGroupName              types.String `tfsdk:"service_group_name"`
	ServiceDescription            types.String `tfsdk:"service_description"`
	ChargeType                    types.String `tfsdk:"charge_type"`
	ResourceGroupId               types.String `tfsdk:"resource_group_id"`
	ModelInfo                     types.Object `tfsdk:"model_info"`
	ImageInfo                     types.Object `tfsdk:"image_info"`
	Env                           types.Set    `tfsdk:"env"`
	Resources                     types.Object `tfsdk:"resources"`
	InstanceType                  types.String `tfsdk:"instance_type"`
	ScaleMode                     types.String `tfsdk:"scale_mode"`
	Replicas                      types.Int64  `tfsdk:"replicas"`
	HorizontalPodAutoscaler       types.Object `tfsdk:"horizontal_pod_autoscaler"`
	LogEnable                     types.Bool   `tfsdk:"log_enable"`
	LogConfig                     types.Object `tfsdk:"log_config"`
	AuthorizationEnable           types.Bool   `tfsdk:"authorization_enable"`
	Tags                          types.Set    `tfsdk:"tags"`
	NewVersion                    types.Bool   `tfsdk:"new_version"`
	CronScaleJobs                 types.Set    `tfsdk:"cron_scale_jobs"`
	ScaleStrategy                 types.String `tfsdk:"scale_strategy"`
	HybridBillingPrepaidReplicas  types.Int64  `tfsdk:"hybrid_billing_prepaid_replicas"`
	CreateSource                  types.String `tfsdk:"create_source"`
	ModelHotUpdateEnable          types.Bool   `tfsdk:"model_hot_update_enable"`
	ScheduledAction               types.Object `tfsdk:"scheduled_action"`
	VolumeMount                   types.Object `tfsdk:"volume_mount"`
	ServiceLimit                  types.Object `tfsdk:"service_limit"`
	CallbackUrl                   types.String `tfsdk:"callback_url"`
	ModelTurboEnable              types.Bool   `tfsdk:"model_turbo_enable"`
	ServiceCategory               types.String `tfsdk:"service_category"`
	Command                       types.String `tfsdk:"command"`
	ServiceEIP                    types.Object `tfsdk:"service_eip"`
	CommandBase64                 types.String `tfsdk:"command_base64"`
	ServicePort                   types.Int64  `tfsdk:"service_port"`
	DeployType                    types.String `tfsdk:"deploy_type"`
	InstancePerReplicas           types.Int64  `tfsdk:"instance_per_replicas"`
	TerminationGracePeriodSeconds types.Int64  `tfsdk:"termination_grace_period_seconds"`
	PreStopCommand                types.List   `tfsdk:"pre_stop_command"`
	GrpcEnable                    types.Bool   `tfsdk:"grpc_enable"`
	HealthProbe                   types.Object `tfsdk:"health_probe"`
	RollingUpdate                 types.Object `tfsdk:"rolling_update"`
	Sidecar                       types.Object `tfsdk:"sidecar"`
	VolumeMounts                  types.Set    `tfsdk:"volume_mounts"`
	SchedulingStrategy            types.String `tfsdk:"scheduling_strategy"`
	GatewayLogConfig              types.Object `tfsdk:"gateway_log_config"`
	GatewayConfig                 types.Object `tfsdk:"gateway_config"`
	ResourceSupplyAttribute       types.Object `tfsdk:"resource_supply_attribute"`
	InferTemplateId               types.String `tfsdk:"infer_template_id"`
	Priority                      types.Int64  `tfsdk:"priority"`
}

func (r *TioneModelServiceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_model_service"
}

func (r *TioneModelServiceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE model service.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
			},
			// ti_project_id is a locating context field of every CRUD request,
			// not an updatable property: a change replaces the resource.
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. Required when using a non-default workspace; not needed when using the default workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service group ID, required when adding a new version.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_group_name": schema.StringAttribute{
				Optional:    true,
				Description: "Service group name. Up to 60 characters, only letters, numbers, underscore `_` and hyphen `-` are supported, and it must start with a letter or number.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_description": schema.StringAttribute{
				Optional:    true,
				Description: "Description of the model service.",
			},
			"charge_type": schema.StringAttribute{
				Optional:    true,
				Description: "Billing mode: PREPAID (yearly/monthly subscription) or POSTPAID_BY_HOUR (pay-as-you-go).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Resource group ID under the prepaid mode, unique within the same service group.",
			},
			"model_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Model information, required when a model needs to be mounted.",
				Attributes: map[string]schema.Attribute{
					"model_version_id": schema.StringAttribute{
						Required:    true,
						Description: "Model version ID, the ID returned by DescribeTrainingModelVersion when querying the model. For auto-learning models, fill in the auto-learning task ID.",
					},
					"model_id": schema.StringAttribute{
						Optional:    true,
						Description: "Model ID.",
					},
					"model_name": schema.StringAttribute{
						Optional:    true,
						Description: "Model name.",
					},
					"model_version": schema.StringAttribute{
						Optional:    true,
						Description: "Model version.",
					},
					"model_source": schema.StringAttribute{
						Optional:    true,
						Description: "Model source.",
					},
					"cos_path_info": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "COS path information.",
						Attributes: map[string]schema.Attribute{
							"bucket": schema.StringAttribute{
								Required:    true,
								Description: "Bucket.",
							},
							"region": schema.StringAttribute{
								Required:    true,
								Description: "Region.",
							},
							"paths": schema.SetAttribute{
								Required:    true,
								ElementType: types.StringType,
								Description: "Path list, only a single path is currently supported.",
							},
							"mount_params": schema.StringAttribute{
								Optional:    true,
								Description: "COSFS custom mount parameters, used to override the cosfs2 default configuration.",
							},
						},
					},
					"goose_fsx": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "GooseFSx configuration, effective when ModelSource is GooseFSx.",
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Optional:    true,
								Description: "GooseFSx instance ID.",
							},
							"path": schema.StringAttribute{
								Optional:    true,
								Description: "Path to be mounted on the GooseFSx instance.",
							},
						},
					},
					"algorithm_framework": schema.StringAttribute{
						Optional:    true,
						Description: "Algorithm framework of the model, reserved.",
					},
					"model_type": schema.StringAttribute{
						Optional:    true,
						Description: "Model type, defaults to NORMAL. Valid values: ACCELERATE (accelerated model), AUTO_ML (auto-learning model).",
					},
					"model_format": schema.StringAttribute{
						Optional:    true,
						Description: "Model format.",
					},
					"is_private_model": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether it is a privatized large model.",
					},
					"model_category": schema.StringAttribute{
						Optional:    true,
						Description: "Category of the model: MultiModal (multimodal), LLM (text large model).",
					},
					"public_data_source": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Data source configuration.",
						Attributes: map[string]schema.Attribute{
							"data_source_id": schema.StringAttribute{
								Optional:    true,
								Description: "Data source ID.",
							},
							"sub_path": schema.StringAttribute{
								Optional:    true,
								Description: "Sub path relative to the data source.",
							},
						},
					},
				},
			},
			"image_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Image information, configuring the image address and other information required by the service.",
				Attributes: map[string]schema.Attribute{
					"image_type": schema.StringAttribute{
						Required:    true,
						Description: "Image type: TCR (Tencent Cloud TCR image), CCR (Tencent Cloud TCR personal edition image), PreSet (platform preset image), CUSTOM (third-party custom image).",
					},
					"image_url": schema.StringAttribute{
						Required:    true,
						Description: "Image address.",
					},
					"registry_region": schema.StringAttribute{
						Optional:    true,
						Description: "Region of the TCR image.",
					},
					"registry_id": schema.StringAttribute{
						Optional:    true,
						Description: "Instance ID of the TCR image.",
					},
					"allow_save_all_content": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to allow exporting all content.",
					},
					"image_name": schema.StringAttribute{
						Optional:    true,
						Description: "Image name.",
					},
					"support_data_pipeline": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether data pipeline is supported.",
					},
					"image_secret": schema.SingleNestedAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: "Image repository username and password information, only required when ImageType is CUSTOM (third-party image).",
						Attributes: map[string]schema.Attribute{
							"key_id": schema.StringAttribute{
								Optional:    true,
								Description: "KMS key ID used to encrypt the password.",
							},
							"username": schema.StringAttribute{
								Optional:    true,
								Description: "Username.",
							},
							"password": schema.StringAttribute{
								Optional:    true,
								Description: "Password, base64 encoded; encrypted when KeyId is not empty.",
							},
							"secret_id": schema.StringAttribute{
								Optional:    true,
								Description: "User credential ID.",
							},
						},
					},
				},
			},
			"env": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Environment variables, an optional parameter used to configure environment variables in the container.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Environment variable key.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "Environment variable value.",
						},
						"is_private": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether it is invisible to the outside. `true` indicates the Value of the environment variable is sensitive.",
						},
					},
				},
			},
			"resources": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Resource description, specifying the cpu, memory, gpu and other information under the yearly/monthly subscription mode; not required for pay-as-you-go.",
				Attributes: map[string]schema.Attribute{
					"cpu": schema.Int64Attribute{
						Required:    true,
						Description: "CPU resource, in 1/1000 core.",
					},
					"memory": schema.Int64Attribute{
						Required:    true,
						Description: "Memory resource, in 1M.",
					},
					"gpu": schema.Int64Attribute{
						Optional:    true,
						Description: "Number of GPU cards, in 0.01 unit of the GpuType. Gpu=100 indicates one GPU card is used, but the card here may be a virtualized 1/4 card or a whole card.",
					},
					"gpu_type": schema.StringAttribute{
						Optional:    true,
						Description: "GPU card model, T4 or V100. Only the current GPU card model is displayed; when multiple types are used at the same time, refer to the value of RealGpuDetailSet.",
					},
					"real_gpu": schema.Int64Attribute{
						Optional:    true,
						Description: "No need to fill in when creating or updating. For pay-as-you-go non-whole-card instances, the actual GPU card resources. RealGpu=100 indicates one actual GPU card is used.",
					},
					"real_gpu_detail_set": schema.SetNestedAttribute{
						Optional:    true,
						Description: "No need to fill in when creating or updating, for display only. Detailed GPU usage information.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Optional:    true,
									Description: "GPU card type; valid values: V100, A100, T4.",
								},
								"value": schema.Int64Attribute{
									Optional:    true,
									Description: "Number of GPU cards, in 1/100 card, e.g. 100 indicates 1 card.",
								},
							},
						},
					},
					"enable_rdma": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable RDMA.",
					},
					"rdma_number": schema.Int64Attribute{
						Optional:    true,
						Description: "RDMA number.",
					},
					"root_disk": schema.Int64Attribute{
						Optional:    true,
						Description: "Root disk size (GB).",
					},
					"data_disk": schema.Int64Attribute{
						Optional:    true,
						Description: "Data disk size (GB).",
					},
					"rdma": schema.Int64Attribute{
						Optional:    true,
						Description: "RDMA, value range: [0, 99].",
					},
				},
			},
			"instance_type": schema.StringAttribute{
				Optional:    true,
				Description: "Use a value from the specification list returned by the DescribeBillingSpecs API, or refer to the instance list, e.g. TI.S.MEDIUM.POST 2C4G, TI.S.LARGE.POST 4C8G, TI.S.2XLARGE16.POST 8C16G, TI.S.2XLARGE32.POST 8C32G, TI.S.4XLARGE32.POST 16C32G, TI.S.4XLARGE64.POST 16C64G, TI.S.6XLARGE48.POST 24C48G, TI.S.6XLARGE96.POST 24C96G, TI.S.8XLARGE64.POST 32C64G, TI.S.8XLARGE128.POST 32C128G.",
			},
			"scale_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Scaling type. Valid values: AUTO (automatic), MANUAL (manual). Defaults to MANUAL.",
			},
			"replicas": schema.Int64Attribute{
				Optional:    true,
				Description: "Number of instances. PREPAID and POSTPAID_BY_HOUR: under manual scaling, the number of instances; under automatic scaling, the number of instances of the default time-based policy. HYBRID_PAID: under manual scaling for pay-as-you-go instances, the number of instances; under automatic scaling, the number of instances of the default time policy.",
			},
			"horizontal_pod_autoscaler": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Automatic scaling information.",
				Attributes: map[string]schema.Attribute{
					"min_replicas": schema.Int64Attribute{
						Required:    true,
						Description: "Minimum number of instances.",
					},
					"max_replicas": schema.Int64Attribute{
						Required:    true,
						Description: "Maximum number of instances.",
					},
					"hpa_metrics": schema.SetNestedAttribute{
						Required:    true,
						Description: "Supported metrics: gpu-util (GPU utilization, range {10, 100}), cpu-util (CPU utilization, range {10, 100}), memory-util (memory utilization, range {10, 100}).",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Required:    true,
									Description: "Metric name.",
								},
								"value": schema.Int64Attribute{
									Required:    true,
									Description: "Metric value.",
								},
							},
						},
					},
					"scale_up_stabilization_window_seconds": schema.Int64Attribute{
						Optional:    true,
						Description: "Scale-up stabilization window, in seconds.",
					},
					"scale_down_stabilization_window_seconds": schema.Int64Attribute{
						Optional:    true,
						Description: "Scale-down stabilization window, in seconds.",
					},
				},
			},
			"log_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to enable log delivery. When enabled, the delivery destination cls must be configured.",
			},
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Log configuration, required when delivering service logs to a specified cls.",
				Attributes: map[string]schema.Attribute{
					"logset_id": schema.StringAttribute{
						Required:    true,
						Description: "CLS log set to which the logs are delivered.",
					},
					"topic_id": schema.StringAttribute{
						Required:    true,
						Description: "CLS topic to which the logs are delivered.",
					},
				},
			},
			"authorization_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to enable API authentication. When enabled, a token is generated automatically and access requires token authentication.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tencent Cloud tags.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.",
						},
					},
				},
			},
			"new_version": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to add a new version.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"cron_scale_jobs": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Scheduled task configuration, required when using a scheduled policy.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"schedule": schema.StringAttribute{
							Required:    true,
							Description: "Cron expression indicating the task execution time, accurate to the minute.",
						},
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Scheduled task name.",
						},
						"target_replicas": schema.Int64Attribute{
							Optional:    true,
							Description: "Target number of instances.",
						},
						"min_replicas": schema.Int64Attribute{
							Optional:    true,
							Description: "Target minimum number of instances.",
						},
						"max_replicas": schema.Int64Attribute{
							Optional:    true,
							Description: "Target maximum number of instances.",
						},
						"exclude_dates": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Exception times, Cron expressions. Tasks are not executed at these times. Up to 3 entries are supported.",
						},
					},
				},
			},
			"scale_strategy": schema.StringAttribute{
				Optional:    true,
				Description: "Automatic scaling strategy configuration: HPA (elastic scaling via HPA), CRON (scaling via scheduled tasks).",
			},
			"hybrid_billing_prepaid_replicas": schema.Int64Attribute{
				Optional:    true,
				Description: "Effective when the billing mode is HYBRID_PAID, used to indicate the number of prepaid instances under the hybrid billing mode.",
			},
			"create_source": schema.StringAttribute{
				Optional:    true,
				Description: "Creation source: AUTO_ML (auto learning), AUTO_ML_FORMAL (auto learning formal release), DEFAULT (default).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_hot_update_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to enable model hot update. Disabled by default.",
			},
			"scheduled_action": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Scheduled stop configuration.",
				Attributes: map[string]schema.Attribute{
					"schedule_stop": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to stop the service on schedule, true or false. When true, ScheduleStopTime is required; when false, ScheduleStopTime does not take effect.",
					},
					"schedule_stop_time": schema.StringAttribute{
						Optional:    true,
						Description: "Time to perform the scheduled stop, in the format: 2022-01-26T19:46:22+08:00.",
					},
				},
			},
			"volume_mount": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Mount configuration, currently only CFS is supported.",
				Attributes:  tioneModelServiceVolumeMountAttributes,
			},
			"service_limit": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Service rate limiting configuration.",
				Attributes: map[string]schema.Attribute{
					"enable_instance_rps_limit": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable instance-level rate limiting, true or false. When true, InstanceRpsLimit is required.",
					},
					"instance_rps_limit": schema.Int64Attribute{
						Optional:    true,
						Description: "Request per second limit of each service instance, 0 means no limit.",
					},
					"enable_instance_req_limit": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable the maximum concurrency limit per instance, true or false. When true, InstanceReqLimit is required.",
					},
					"instance_req_limit": schema.Int64Attribute{
						Optional:    true,
						Description: "Maximum concurrency of each service instance.",
					},
				},
			},
			"callback_url": schema.StringAttribute{
				Optional:    true,
				Description: "Callback address used to call back the service creation status. See the TI-ONE callback description for the format and content details.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"model_turbo_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to enable model acceleration, only effective for models in StableDiffusion (dynamic acceleration) format.",
			},
			"service_category": schema.StringAttribute{
				Optional:    true,
				Description: "Service category.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"command": schema.StringAttribute{
				Optional:    true,
				Description: "The startup command of the service. If special characters cause configuration failure, use CommandBase64.",
			},
			"service_eip": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Whether to enable TIONE internal network access to the external network. This feature only supports pay-as-you-go instance types and prepaid instances purchased from the TIONE platform; it does not take effect when using a resource group selected from CVM.",
				Attributes: map[string]schema.Attribute{
					"enable_eip": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable TIONE internal network access to the external network.",
					},
					"vpc_id": schema.StringAttribute{
						Optional:    true,
						Description: "User VPC ID.",
					},
					"subnet_id": schema.StringAttribute{
						Optional:    true,
						Description: "User subnet ID.",
					},
				},
			},
			"command_base64": schema.StringAttribute{
				Optional:    true,
				Description: "The startup command of the service, input in base64 format. When both Command and this parameter are configured, only this parameter takes effect.",
			},
			"service_port": schema.Int64Attribute{
				Optional:    true,
				Description: "Service port, only effective with non-built-in images, defaults to 8501. Values 8501-8510, 6006 and 9092 are not supported.",
			},
			"deploy_type": schema.StringAttribute{
				Optional:    true,
				Description: "Deployment type of the service, defaults to STANDARD. Valid values: STANDARD (standard deployment), DIST (multi-node distributed deployment), ROLE_SET (multi-role deployment).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_per_replicas": schema.Int64Attribute{
				Optional:    true,
				Description: "Number of instances per replica, only effective when the deployment type is DIST, defaults to 1.",
			},
			"termination_grace_period_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Graceful termination period of the service, in seconds. Defaults to 30, minimum is 1.",
			},
			"pre_stop_command": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Commands executed before the service instance stops. The instance ends after execution completes or after the graceful termination period is exceeded.",
			},
			"grpc_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to enable the grpc port.",
			},
			"health_probe": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Health probe.",
				Attributes: map[string]schema.Attribute{
					"liveness_probe": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Liveness probe.",
						Attributes:  tioneModelServiceProbeAttributes,
					},
					"readiness_probe": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Readiness probe.",
						Attributes:  tioneModelServiceProbeAttributes,
					},
					"startup_probe": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Startup probe.",
						Attributes:  tioneModelServiceProbeAttributes,
					},
				},
			},
			"rolling_update": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Rolling update strategy.",
				Attributes: map[string]schema.Attribute{
					"max_unavailable": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Maximum unavailable instances during rolling update.",
						Attributes:  tioneModelServiceNumOrPercentAttributes,
					},
					"max_surge": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Maximum new instances added during rolling update.",
						Attributes:  tioneModelServiceNumOrPercentAttributes,
					},
				},
			},
			"sidecar": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Sidecar configuration.",
				Attributes: map[string]schema.Attribute{
					"image_info": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Image configuration.",
						Attributes:  tioneModelServiceImageInfoAttributes,
					},
				},
			},
			"volume_mounts": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Data disk batch mount configuration, currently only CFS is supported. Only effective for model sources of Tencent Cloud storage, Tencent Cloud container image, resource group and data source.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneModelServiceVolumeMountAttributes,
				},
			},
			"scheduling_strategy": schema.StringAttribute{
				Optional:    true,
				Description: "Scheduling strategy: binpack (fill up whole machines first to avoid GPU fragments, default), spread (spread across nodes to ensure high availability).",
			},
			"gateway_log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Gateway log delivery configuration.",
				Attributes: map[string]schema.Attribute{
					"logset_id": schema.StringAttribute{
						Required:    true,
						Description: "CLS log set to which the gateway logs are delivered.",
					},
					"topic_id": schema.StringAttribute{
						Required:    true,
						Description: "CLS topic to which the gateway logs are delivered.",
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"gateway_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Gateway configuration.",
				Attributes: map[string]schema.Attribute{
					"gateway_type": schema.StringAttribute{
						Optional:    true,
						Description: "Gateway type.",
					},
					"scheduling_algorithm": schema.StringAttribute{
						Optional:    true,
						Description: "Gateway scheduling algorithm: round robin, consistent hashing, etc.",
					},
					"hash_header_key": schema.StringAttribute{
						Optional:    true,
						Description: "Header field name used by consistent hashing.",
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Resource supply attribute (supply modes such as tidal and spot). Empty means regular pay-as-you-go.",
				Attributes: map[string]schema.Attribute{
					"supply_type": schema.StringAttribute{
						Optional:    true,
						Description: "Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.",
					},
					"cluster_type": schema.StringAttribute{
						Optional:    true,
						Description: "Cluster type. Valid values: DEFAULT (default cluster), THIRD (third-party cluster). Default value: DEFAULT.",
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"infer_template_id": schema.StringAttribute{
				Optional:    true,
				Description: "Inference template ID, used in the built-in large model scenario.",
			},
			"priority": schema.Int64Attribute{
				Optional:    true,
				Description: "Priority of the service. Value range: [0, 9].",
			},
		},
	}
}

// tioneModelServiceProbeAttributes returns the attribute map shared by the
// liveness / readiness / startup probes of health_probe.
var tioneModelServiceProbeAttributes = map[string]schema.Attribute{
	"probe_action": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Probe action.",
		Attributes: map[string]schema.Attribute{
			"http_get": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "HTTP GET action.",
				Attributes: map[string]schema.Attribute{
					"path": schema.StringAttribute{
						Optional:    true,
						Description: "Path.",
					},
					"port": schema.Int64Attribute{
						Optional:    true,
						Description: "Port.",
					},
				},
			},
			"exec": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Exec action.",
				Attributes: map[string]schema.Attribute{
					"command": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "Command.",
					},
				},
			},
			"tcp_socket": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "TCP socket action.",
				Attributes: map[string]schema.Attribute{
					"port": schema.Int64Attribute{
						Optional:    true,
						Description: "Port.",
					},
				},
			},
			"action_type": schema.StringAttribute{
				Optional:    true,
				Description: "Action type.",
			},
		},
	},
	"initial_delay_seconds": schema.Int64Attribute{
		Optional:    true,
		Description: "Delay before waiting for the service to start.",
	},
	"period_seconds": schema.Int64Attribute{
		Optional:    true,
		Description: "Polling check interval.",
	},
	"timeout_seconds": schema.Int64Attribute{
		Optional:    true,
		Description: "Check timeout duration.",
	},
	"failure_threshold": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of failures considered as detection failure.",
	},
	"success_threshold": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of successes considered as detection success, defaults to 3 for readiness and 1 for liveness/startup.",
	},
}

// tioneModelServiceNumOrPercentAttributes returns the attribute map shared by
// max_unavailable and max_surge of rolling_update.
var tioneModelServiceNumOrPercentAttributes = map[string]schema.Attribute{
	"type": schema.StringAttribute{
		Optional:    true,
		Description: "Num or Percent, indicating quantity and percentage respectively. Defaults to Num.",
	},
	"value": schema.Int64Attribute{
		Optional:    true,
		Description: "Value.",
	},
}

// tioneModelServiceImageInfoAttributes returns the attribute map of an image
// info object (shared by image_info and the sidecar image_info).
var tioneModelServiceImageInfoAttributes = map[string]schema.Attribute{
	"image_type": schema.StringAttribute{
		Required:    true,
		Description: "Image type: TCR (Tencent Cloud TCR image), CCR (Tencent Cloud TCR personal edition image), PreSet (platform preset image), CUSTOM (third-party custom image).",
	},
	"image_url": schema.StringAttribute{
		Required:    true,
		Description: "Image address.",
	},
	"registry_region": schema.StringAttribute{
		Optional:    true,
		Description: "Region of the TCR image.",
	},
	"registry_id": schema.StringAttribute{
		Optional:    true,
		Description: "Instance ID of the TCR image.",
	},
	"allow_save_all_content": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to allow exporting all content.",
	},
	"image_name": schema.StringAttribute{
		Optional:    true,
		Description: "Image name.",
	},
	"support_data_pipeline": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether data pipeline is supported.",
	},
	"image_secret": schema.SingleNestedAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Image repository username and password information, only required when ImageType is CUSTOM (third-party image).",
		Attributes: map[string]schema.Attribute{
			"key_id": schema.StringAttribute{
				Optional:    true,
				Description: "KMS key ID used to encrypt the password.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Description: "Username.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Description: "Password, base64 encoded; encrypted when KeyId is not empty.",
			},
			"secret_id": schema.StringAttribute{
				Optional:    true,
				Description: "User credential ID.",
			},
		},
	},
}

// tioneModelServiceVolumeMountAttributes holds the attribute map shared by
// volume_mount and the volume_mounts set elements.
var tioneModelServiceVolumeMountAttributes = map[string]schema.Attribute{
	"cfs_config": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "CFS configuration information.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "CFS instance ID.",
			},
			"path": schema.StringAttribute{
				Required:    true,
				Description: "Storage path.",
			},
			"mount_type": schema.StringAttribute{
				Optional:    true,
				Description: "CFS mount type, valid values: STORAGE (storage extension mode), SOURCE (data source mode). Defaults to STORAGE.",
			},
			"protocol": schema.StringAttribute{
				Optional:    true,
				Description: "Protocol: 1 (NFS), 2 (TURBO).",
			},
			"is_preset_storage": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether it is platform preset storage.",
			},
		},
	},
	"volume_source_type": schema.StringAttribute{
		Optional:    true,
		Description: "Mount source type: CFS, COS, PUBLIC_DATA_SOURCE. Defaults to CFS.",
	},
	"mount_path": schema.StringAttribute{
		Optional:    true,
		Description: "Custom mount path inside the container.",
	},
	"public_data_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Configuration information when mounting a data source.",
		Attributes: map[string]schema.Attribute{
			"data_source_id": schema.StringAttribute{
				Optional:    true,
				Description: "Data source ID.",
			},
			"sub_path": schema.StringAttribute{
				Optional:    true,
				Description: "Sub path relative to the data source.",
			},
		},
	},
}

// tioneModelServiceDescribeRequest builds the exact-query describe request
// from the tracked id plus the read-context fields of the model.
func tioneModelServiceDescribeRequest(m *TioneModelServiceResourceModel) *tionev20211111.DescribeModelServiceRequest {
	describeModelServiceRequest := tionev20211111.NewDescribeModelServiceRequest()
	describeModelServiceRequest.ServiceId = fwHelper.String(m.Id.ValueString())
	describeModelServiceRequest.TiProjectId = fwHelper.StringPointerFromValue(m.TiProjectId)
	describeModelServiceRequest.ServiceCategory = fwHelper.StringPointerFromValue(m.ServiceCategory)

	return describeModelServiceRequest
}

// Create handles `terraform apply` for new resources.
func (r *TioneModelServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneModelServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createModelServiceRequest := expandTioneModelServiceCreateRequest(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	serviceId, err := service.CreateModelService(ctx, createModelServiceRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE model service",
			fmt.Sprintf("CreateModelService failed: %v", err),
		)

		return
	}

	if serviceId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE model service",
			"CreateModelService returned an empty service id.",
		)

		return
	}

	plan.Id = types.StringValue(serviceId)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read-back to confirm the created service is readable.
	serviceItem, err := service.DescribeModelService(ctx, tioneModelServiceDescribeRequest(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE model service after create", err.Error())
		return
	}

	if serviceItem == nil {
		resp.Diagnostics.AddError(
			"TI-ONE model service not readable after create",
			fmt.Sprintf("model service %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TioneModelServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	// DescribeModelService is an exact query (single item): a nil item is the
	// confirmed not-found signal. Nothing else is refreshed: every attribute
	// besides `id` is user-configured (Computed minimalism), and the
	// create-only fields must never adopt cloud values (conventions section 2
	// rule 6).
	serviceItem, err := service.DescribeModelService(ctx, tioneModelServiceDescribeRequest(&state))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE model service", err.Error())
		return
	}

	if serviceItem == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TI-ONE model service %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TioneModelServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneModelServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TioneModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	// ModifyModelService covers every attribute below. Call it only when at
	// least one of them changed; a plan that differs in a replace-modifier
	// attribute alone never reaches Update.
	// TODO(human): the modify API also carries ServiceAction (one-time
	// behaviors STOP / RESUME / SCALE) and TargetProjectId (a one-shot
	// workspace migration), which are transient actions rather than persistent
	// configuration and are therefore not modelled as schema attributes.
	if tioneModelServiceModifyCovered(&plan, &state) {
		modifyModelServiceRequest := expandTioneModelServiceModifyRequest(ctx, &plan, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyModelService(ctx, modifyModelServiceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TI-ONE model service",
				fmt.Sprintf("ModifyModelService failed: %v", err),
			)

			return
		}
	}

	// The read-back always runs, confirming the updated service is readable.
	serviceItem, err := service.DescribeModelService(ctx, tioneModelServiceDescribeRequest(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE model service after update", err.Error())
		return
	}

	if serviceItem == nil {
		resp.Diagnostics.AddError(
			"TI-ONE model service not readable after update",
			fmt.Sprintf("model service %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TioneModelServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TioneModelServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteModelServiceRequest := tionev20211111.NewDeleteModelServiceRequest()
	deleteModelServiceRequest.ServiceId = fwHelper.String(state.Id.ValueString())
	deleteModelServiceRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)
	deleteModelServiceRequest.ServiceCategory = fwHelper.StringPointerFromValue(state.ServiceCategory)

	service := NewTioneService(r.Client())

	if err := service.DeleteModelService(ctx, deleteModelServiceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TI-ONE model service",
			fmt.Sprintf("DeleteModelService failed: %v", err),
		)

		return
	}
}

// tioneModelServiceModifyCovered reports whether any attribute covered by the
// ModifyModelService API differs between the plan and the state.
func tioneModelServiceModifyCovered(plan, state *TioneModelServiceResourceModel) bool {
	return !plan.ServiceDescription.Equal(state.ServiceDescription) ||
		!plan.ResourceGroupId.Equal(state.ResourceGroupId) ||
		!plan.ModelInfo.Equal(state.ModelInfo) ||
		!plan.ImageInfo.Equal(state.ImageInfo) ||
		!plan.Env.Equal(state.Env) ||
		!plan.Resources.Equal(state.Resources) ||
		!plan.InstanceType.Equal(state.InstanceType) ||
		!plan.ScaleMode.Equal(state.ScaleMode) ||
		!plan.Replicas.Equal(state.Replicas) ||
		!plan.HorizontalPodAutoscaler.Equal(state.HorizontalPodAutoscaler) ||
		!plan.LogEnable.Equal(state.LogEnable) ||
		!plan.LogConfig.Equal(state.LogConfig) ||
		!plan.CronScaleJobs.Equal(state.CronScaleJobs) ||
		!plan.ScaleStrategy.Equal(state.ScaleStrategy) ||
		!plan.HybridBillingPrepaidReplicas.Equal(state.HybridBillingPrepaidReplicas) ||
		!plan.ModelHotUpdateEnable.Equal(state.ModelHotUpdateEnable) ||
		!plan.ScheduledAction.Equal(state.ScheduledAction) ||
		!plan.ServiceLimit.Equal(state.ServiceLimit) ||
		!plan.VolumeMount.Equal(state.VolumeMount) ||
		!plan.ModelTurboEnable.Equal(state.ModelTurboEnable) ||
		!plan.Command.Equal(state.Command) ||
		!plan.ServiceEIP.Equal(state.ServiceEIP) ||
		!plan.CommandBase64.Equal(state.CommandBase64) ||
		!plan.ServicePort.Equal(state.ServicePort) ||
		!plan.InstancePerReplicas.Equal(state.InstancePerReplicas) ||
		!plan.TerminationGracePeriodSeconds.Equal(state.TerminationGracePeriodSeconds) ||
		!plan.PreStopCommand.Equal(state.PreStopCommand) ||
		!plan.GrpcEnable.Equal(state.GrpcEnable) ||
		!plan.HealthProbe.Equal(state.HealthProbe) ||
		!plan.RollingUpdate.Equal(state.RollingUpdate) ||
		!plan.Sidecar.Equal(state.Sidecar) ||
		!plan.VolumeMounts.Equal(state.VolumeMounts) ||
		!plan.SchedulingStrategy.Equal(state.SchedulingStrategy) ||
		!plan.InferTemplateId.Equal(state.InferTemplateId) ||
		!plan.Priority.Equal(state.Priority)
}

// expandTioneModelServiceCreateRequest builds the CreateModelService request
// from the plan (create carries every schema attribute).
func expandTioneModelServiceCreateRequest(ctx context.Context, plan *TioneModelServiceResourceModel, diags *diag.Diagnostics) *tionev20211111.CreateModelServiceRequest {
	createModelServiceRequest := tionev20211111.NewCreateModelServiceRequest()
	createModelServiceRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createModelServiceRequest.ServiceGroupId = fwHelper.StringPointerFromValue(plan.ServiceGroupId)
	createModelServiceRequest.ServiceGroupName = fwHelper.StringPointerFromValue(plan.ServiceGroupName)
	createModelServiceRequest.ServiceDescription = fwHelper.StringPointerFromValue(plan.ServiceDescription)
	createModelServiceRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	createModelServiceRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	createModelServiceRequest.ModelInfo = expandTioneModelServiceModelInfo(ctx, plan.ModelInfo, diags)
	createModelServiceRequest.ImageInfo = expandTioneModelServiceImageInfo(ctx, plan.ImageInfo, diags)
	createModelServiceRequest.Env = expandTioneModelServiceEnvVars(ctx, plan.Env, diags)
	createModelServiceRequest.Resources = expandTioneModelServiceResources(ctx, plan.Resources, diags)
	createModelServiceRequest.InstanceType = fwHelper.StringPointerFromValue(plan.InstanceType)
	createModelServiceRequest.ScaleMode = fwHelper.StringPointerFromValue(plan.ScaleMode)
	createModelServiceRequest.Replicas = fwHelper.Int64PointerFromValue(plan.Replicas)
	createModelServiceRequest.HorizontalPodAutoscaler = expandTioneModelServiceHorizontalPodAutoscaler(ctx, plan.HorizontalPodAutoscaler, diags)
	createModelServiceRequest.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	createModelServiceRequest.LogConfig = expandTioneModelServiceLogConfig(ctx, plan.LogConfig, diags)
	createModelServiceRequest.AuthorizationEnable = fwHelper.BoolPointerFromValue(plan.AuthorizationEnable)
	createModelServiceRequest.Tags = expandTioneModelServiceTags(ctx, plan.Tags, diags)
	createModelServiceRequest.NewVersion = fwHelper.BoolPointerFromValue(plan.NewVersion)
	createModelServiceRequest.CronScaleJobs = expandTioneModelServiceCronScaleJobs(ctx, plan.CronScaleJobs, diags)
	createModelServiceRequest.ScaleStrategy = fwHelper.StringPointerFromValue(plan.ScaleStrategy)
	createModelServiceRequest.HybridBillingPrepaidReplicas = fwHelper.Int64PointerFromValue(plan.HybridBillingPrepaidReplicas)
	createModelServiceRequest.CreateSource = fwHelper.StringPointerFromValue(plan.CreateSource)
	createModelServiceRequest.ModelHotUpdateEnable = fwHelper.BoolPointerFromValue(plan.ModelHotUpdateEnable)
	createModelServiceRequest.ScheduledAction = expandTioneModelServiceScheduledAction(ctx, plan.ScheduledAction, diags)
	createModelServiceRequest.VolumeMount = expandTioneModelServiceVolumeMount(ctx, plan.VolumeMount, diags)
	createModelServiceRequest.ServiceLimit = expandTioneModelServiceServiceLimit(ctx, plan.ServiceLimit, diags)
	createModelServiceRequest.CallbackUrl = fwHelper.StringPointerFromValue(plan.CallbackUrl)
	createModelServiceRequest.ModelTurboEnable = fwHelper.BoolPointerFromValue(plan.ModelTurboEnable)
	createModelServiceRequest.ServiceCategory = fwHelper.StringPointerFromValue(plan.ServiceCategory)
	createModelServiceRequest.Command = fwHelper.StringPointerFromValue(plan.Command)
	createModelServiceRequest.ServiceEIP = expandTioneModelServiceServiceEIP(ctx, plan.ServiceEIP, diags)
	createModelServiceRequest.CommandBase64 = fwHelper.StringPointerFromValue(plan.CommandBase64)
	createModelServiceRequest.ServicePort = fwHelper.Int64PointerFromValue(plan.ServicePort)
	createModelServiceRequest.DeployType = fwHelper.StringPointerFromValue(plan.DeployType)
	createModelServiceRequest.InstancePerReplicas = fwHelper.Int64PointerFromValue(plan.InstancePerReplicas)
	createModelServiceRequest.TerminationGracePeriodSeconds = fwHelper.Int64PointerFromValue(plan.TerminationGracePeriodSeconds)
	createModelServiceRequest.PreStopCommand = fwHelper.PointersFromList[string](ctx, plan.PreStopCommand, diags)
	createModelServiceRequest.GrpcEnable = fwHelper.BoolPointerFromValue(plan.GrpcEnable)
	createModelServiceRequest.HealthProbe = expandTioneModelServiceHealthProbe(ctx, plan.HealthProbe, diags)
	createModelServiceRequest.RollingUpdate = expandTioneModelServiceRollingUpdate(ctx, plan.RollingUpdate, diags)
	createModelServiceRequest.Sidecar = expandTioneModelServiceSidecar(ctx, plan.Sidecar, diags)
	createModelServiceRequest.VolumeMounts = expandTioneModelServiceVolumeMounts(ctx, plan.VolumeMounts, diags)
	createModelServiceRequest.SchedulingStrategy = fwHelper.StringPointerFromValue(plan.SchedulingStrategy)
	createModelServiceRequest.GatewayLogConfig = expandTioneModelServiceLogConfig(ctx, plan.GatewayLogConfig, diags)
	createModelServiceRequest.GatewayConfig = expandTioneModelServiceGatewayConfig(ctx, plan.GatewayConfig, diags)
	createModelServiceRequest.ResourceSupplyAttribute = expandTioneModelServiceResourceSupplyAttribute(ctx, plan.ResourceSupplyAttribute, diags)
	createModelServiceRequest.InferTemplateId = fwHelper.StringPointerFromValue(plan.InferTemplateId)
	createModelServiceRequest.Priority = fwHelper.Int64PointerFromValue(plan.Priority)

	return createModelServiceRequest
}

// expandTioneModelServiceModifyRequest builds the ModifyModelService request
// from the plan (only the attributes the modify API covers are sent).
func expandTioneModelServiceModifyRequest(ctx context.Context, plan *TioneModelServiceResourceModel, diags *diag.Diagnostics) *tionev20211111.ModifyModelServiceRequest {
	modifyModelServiceRequest := tionev20211111.NewModifyModelServiceRequest()
	modifyModelServiceRequest.ServiceId = fwHelper.String(plan.Id.ValueString())
	modifyModelServiceRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	modifyModelServiceRequest.ModelInfo = expandTioneModelServiceModelInfo(ctx, plan.ModelInfo, diags)
	modifyModelServiceRequest.ImageInfo = expandTioneModelServiceImageInfo(ctx, plan.ImageInfo, diags)
	modifyModelServiceRequest.Env = expandTioneModelServiceEnvVars(ctx, plan.Env, diags)
	modifyModelServiceRequest.Resources = expandTioneModelServiceResources(ctx, plan.Resources, diags)
	modifyModelServiceRequest.InstanceType = fwHelper.StringPointerFromValue(plan.InstanceType)
	modifyModelServiceRequest.ScaleMode = fwHelper.StringPointerFromValue(plan.ScaleMode)
	modifyModelServiceRequest.Replicas = fwHelper.Int64PointerFromValue(plan.Replicas)
	modifyModelServiceRequest.HorizontalPodAutoscaler = expandTioneModelServiceHorizontalPodAutoscaler(ctx, plan.HorizontalPodAutoscaler, diags)
	modifyModelServiceRequest.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	modifyModelServiceRequest.LogConfig = expandTioneModelServiceLogConfig(ctx, plan.LogConfig, diags)
	modifyModelServiceRequest.ServiceDescription = fwHelper.StringPointerFromValue(plan.ServiceDescription)
	modifyModelServiceRequest.ScaleStrategy = fwHelper.StringPointerFromValue(plan.ScaleStrategy)
	modifyModelServiceRequest.CronScaleJobs = expandTioneModelServiceCronScaleJobs(ctx, plan.CronScaleJobs, diags)
	modifyModelServiceRequest.HybridBillingPrepaidReplicas = fwHelper.Int64PointerFromValue(plan.HybridBillingPrepaidReplicas)
	modifyModelServiceRequest.ModelHotUpdateEnable = fwHelper.BoolPointerFromValue(plan.ModelHotUpdateEnable)
	modifyModelServiceRequest.ScheduledAction = expandTioneModelServiceScheduledAction(ctx, plan.ScheduledAction, diags)
	modifyModelServiceRequest.ServiceLimit = expandTioneModelServiceServiceLimit(ctx, plan.ServiceLimit, diags)
	modifyModelServiceRequest.VolumeMount = expandTioneModelServiceVolumeMount(ctx, plan.VolumeMount, diags)
	modifyModelServiceRequest.ModelTurboEnable = fwHelper.BoolPointerFromValue(plan.ModelTurboEnable)
	modifyModelServiceRequest.Command = fwHelper.StringPointerFromValue(plan.Command)
	modifyModelServiceRequest.ServiceEIP = expandTioneModelServiceServiceEIP(ctx, plan.ServiceEIP, diags)
	modifyModelServiceRequest.CommandBase64 = fwHelper.StringPointerFromValue(plan.CommandBase64)
	modifyModelServiceRequest.ServicePort = fwHelper.Int64PointerFromValue(plan.ServicePort)
	modifyModelServiceRequest.InstancePerReplicas = fwHelper.Int64PointerFromValue(plan.InstancePerReplicas)
	modifyModelServiceRequest.TerminationGracePeriodSeconds = fwHelper.Int64PointerFromValue(plan.TerminationGracePeriodSeconds)
	modifyModelServiceRequest.PreStopCommand = fwHelper.PointersFromList[string](ctx, plan.PreStopCommand, diags)
	modifyModelServiceRequest.GrpcEnable = fwHelper.BoolPointerFromValue(plan.GrpcEnable)
	modifyModelServiceRequest.HealthProbe = expandTioneModelServiceHealthProbe(ctx, plan.HealthProbe, diags)
	modifyModelServiceRequest.RollingUpdate = expandTioneModelServiceRollingUpdate(ctx, plan.RollingUpdate, diags)
	modifyModelServiceRequest.Sidecar = expandTioneModelServiceSidecar(ctx, plan.Sidecar, diags)
	modifyModelServiceRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	modifyModelServiceRequest.VolumeMounts = expandTioneModelServiceVolumeMounts(ctx, plan.VolumeMounts, diags)
	modifyModelServiceRequest.SchedulingStrategy = fwHelper.StringPointerFromValue(plan.SchedulingStrategy)
	modifyModelServiceRequest.InferTemplateId = fwHelper.StringPointerFromValue(plan.InferTemplateId)
	modifyModelServiceRequest.Priority = fwHelper.Int64PointerFromValue(plan.Priority)

	return modifyModelServiceRequest
}

// tioneModelServiceObjectModel receives the object.As result of a single
// nested attribute.
type tioneModelServiceModelInfoModel struct {
	ModelVersionId     types.String `tfsdk:"model_version_id"`
	ModelId            types.String `tfsdk:"model_id"`
	ModelName          types.String `tfsdk:"model_name"`
	ModelVersion       types.String `tfsdk:"model_version"`
	ModelSource        types.String `tfsdk:"model_source"`
	CosPathInfo        types.Object `tfsdk:"cos_path_info"`
	GooseFSx           types.Object `tfsdk:"goose_fsx"`
	AlgorithmFramework types.String `tfsdk:"algorithm_framework"`
	ModelType          types.String `tfsdk:"model_type"`
	ModelFormat        types.String `tfsdk:"model_format"`
	IsPrivateModel     types.Bool   `tfsdk:"is_private_model"`
	ModelCategory      types.String `tfsdk:"model_category"`
	PublicDataSource   types.Object `tfsdk:"public_data_source"`
}

func expandTioneModelServiceModelInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ModelInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceModelInfoModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ModelInfo{
		ModelVersionId:     fwHelper.StringPointerFromValue(model.ModelVersionId),
		ModelId:            fwHelper.StringPointerFromValue(model.ModelId),
		ModelName:          fwHelper.StringPointerFromValue(model.ModelName),
		ModelVersion:       fwHelper.StringPointerFromValue(model.ModelVersion),
		ModelSource:        fwHelper.StringPointerFromValue(model.ModelSource),
		CosPathInfo:        expandTioneModelServiceCosPathInfo(ctx, model.CosPathInfo, diags),
		GooseFSx:           expandTioneModelServiceGooseFSx(ctx, model.GooseFSx, diags),
		AlgorithmFramework: fwHelper.StringPointerFromValue(model.AlgorithmFramework),
		ModelType:          fwHelper.StringPointerFromValue(model.ModelType),
		ModelFormat:        fwHelper.StringPointerFromValue(model.ModelFormat),
		IsPrivateModel:     fwHelper.BoolPointerFromValue(model.IsPrivateModel),
		ModelCategory:      fwHelper.StringPointerFromValue(model.ModelCategory),
		PublicDataSource:   expandTioneModelServicePublicDataSource(ctx, model.PublicDataSource, diags),
	}
}

type tioneModelServiceCosPathInfoModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.Set    `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

func expandTioneModelServiceCosPathInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CosPathInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceCosPathInfoModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CosPathInfo{
		Bucket:      fwHelper.StringPointerFromValue(model.Bucket),
		Region:      fwHelper.StringPointerFromValue(model.Region),
		Paths:       fwHelper.PointersFromSet[string](ctx, model.Paths, diags),
		MountParams: fwHelper.StringPointerFromValue(model.MountParams),
	}
}

type tioneModelServiceGooseFSxModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

func expandTioneModelServiceGooseFSx(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFSx {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceGooseFSxModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.GooseFSx{
		Id:   fwHelper.StringPointerFromValue(model.Id),
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

type tioneModelServicePublicDataSourceModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

func expandTioneModelServicePublicDataSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.PublicDataSourceFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServicePublicDataSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.PublicDataSourceFS{
		DataSourceId: fwHelper.StringPointerFromValue(model.DataSourceId),
		SubPath:      fwHelper.StringPointerFromValue(model.SubPath),
	}
}

type tioneModelServiceImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
}

func expandTioneModelServiceImageInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceImageInfoModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ImageInfo{
		ImageType:           fwHelper.StringPointerFromValue(model.ImageType),
		ImageUrl:            fwHelper.StringPointerFromValue(model.ImageUrl),
		RegistryRegion:      fwHelper.StringPointerFromValue(model.RegistryRegion),
		RegistryId:          fwHelper.StringPointerFromValue(model.RegistryId),
		AllowSaveAllContent: fwHelper.BoolPointerFromValue(model.AllowSaveAllContent),
		ImageName:           fwHelper.StringPointerFromValue(model.ImageName),
		SupportDataPipeline: fwHelper.BoolPointerFromValue(model.SupportDataPipeline),
		ImageSecret:         expandTioneModelServiceImageSecret(ctx, model.ImageSecret, diags),
	}
}

type tioneModelServiceImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

func expandTioneModelServiceImageSecret(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageSecret {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceImageSecretModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ImageSecret{
		KeyId:    fwHelper.StringPointerFromValue(model.KeyId),
		Username: fwHelper.StringPointerFromValue(model.Username),
		Password: fwHelper.StringPointerFromValue(model.Password),
		SecretId: fwHelper.StringPointerFromValue(model.SecretId),
	}
}

type tioneModelServiceEnvVarModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

func expandTioneModelServiceEnvVars(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.EnvVar {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceEnvVarModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.EnvVar{}
	}

	envVars := make([]*tionev20211111.EnvVar, 0, len(models))
	for _, model := range models {
		envVars = append(envVars, &tionev20211111.EnvVar{
			Name:      fwHelper.StringPointerFromValue(model.Name),
			Value:     fwHelper.StringPointerFromValue(model.Value),
			IsPrivate: fwHelper.BoolPointerFromValue(model.IsPrivate),
		})
	}

	return envVars
}

type tioneModelServiceResourceInfoModel struct {
	Cpu              types.Int64  `tfsdk:"cpu"`
	Memory           types.Int64  `tfsdk:"memory"`
	Gpu              types.Int64  `tfsdk:"gpu"`
	GpuType          types.String `tfsdk:"gpu_type"`
	RealGpu          types.Int64  `tfsdk:"real_gpu"`
	RealGpuDetailSet types.Set    `tfsdk:"real_gpu_detail_set"`
	EnableRDMA       types.Bool   `tfsdk:"enable_rdma"`
	RdmaNumber       types.Int64  `tfsdk:"rdma_number"`
	RootDisk         types.Int64  `tfsdk:"root_disk"`
	DataDisk         types.Int64  `tfsdk:"data_disk"`
	Rdma             types.Int64  `tfsdk:"rdma"`
}

func expandTioneModelServiceResources(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceResourceInfoModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceInfo{
		Cpu:              fwHelper.Uint64PointerFromValue(model.Cpu),
		Memory:           fwHelper.Uint64PointerFromValue(model.Memory),
		Gpu:              fwHelper.Uint64PointerFromValue(model.Gpu),
		GpuType:          fwHelper.StringPointerFromValue(model.GpuType),
		RealGpu:          fwHelper.Uint64PointerFromValue(model.RealGpu),
		RealGpuDetailSet: expandTioneModelServiceGpuDetails(ctx, model.RealGpuDetailSet, diags),
		EnableRDMA:       fwHelper.BoolPointerFromValue(model.EnableRDMA),
		RdmaNumber:       fwHelper.Uint64PointerFromValue(model.RdmaNumber),
		RootDisk:         fwHelper.Uint64PointerFromValue(model.RootDisk),
		DataDisk:         fwHelper.Uint64PointerFromValue(model.DataDisk),
		Rdma:             fwHelper.Uint64PointerFromValue(model.Rdma),
	}
}

type tioneModelServiceGpuDetailModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.Int64  `tfsdk:"value"`
}

func expandTioneModelServiceGpuDetails(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.GpuDetail {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceGpuDetailModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.GpuDetail{}
	}

	gpuDetails := make([]*tionev20211111.GpuDetail, 0, len(models))
	for _, model := range models {
		gpuDetails = append(gpuDetails, &tionev20211111.GpuDetail{
			Name:  fwHelper.StringPointerFromValue(model.Name),
			Value: fwHelper.Uint64PointerFromValue(model.Value),
		})
	}

	return gpuDetails
}

type tioneModelServiceHorizontalPodAutoscalerModel struct {
	MinReplicas                         types.Int64 `tfsdk:"min_replicas"`
	MaxReplicas                         types.Int64 `tfsdk:"max_replicas"`
	HpaMetrics                          types.Set   `tfsdk:"hpa_metrics"`
	ScaleUpStabilizationWindowSeconds   types.Int64 `tfsdk:"scale_up_stabilization_window_seconds"`
	ScaleDownStabilizationWindowSeconds types.Int64 `tfsdk:"scale_down_stabilization_window_seconds"`
}

func expandTioneModelServiceHorizontalPodAutoscaler(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HorizontalPodAutoscaler {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceHorizontalPodAutoscalerModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HorizontalPodAutoscaler{
		MinReplicas:                         fwHelper.Int64PointerFromValue(model.MinReplicas),
		MaxReplicas:                         fwHelper.Int64PointerFromValue(model.MaxReplicas),
		HpaMetrics:                          expandTioneModelServiceHpaMetrics(ctx, model.HpaMetrics, diags),
		ScaleUpStabilizationWindowSeconds:   fwHelper.Int64PointerFromValue(model.ScaleUpStabilizationWindowSeconds),
		ScaleDownStabilizationWindowSeconds: fwHelper.Int64PointerFromValue(model.ScaleDownStabilizationWindowSeconds),
	}
}

type tioneModelServiceHpaMetricModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.Int64  `tfsdk:"value"`
}

func expandTioneModelServiceHpaMetrics(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.Option {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceHpaMetricModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.Option{}
	}

	options := make([]*tionev20211111.Option, 0, len(models))
	for _, model := range models {
		options = append(options, &tionev20211111.Option{
			Name:  fwHelper.StringPointerFromValue(model.Name),
			Value: fwHelper.Int64PointerFromValue(model.Value),
		})
	}

	return options
}

type tioneModelServiceLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

func expandTioneModelServiceLogConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceLogConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.LogConfig{
		LogsetId: fwHelper.StringPointerFromValue(model.LogsetId),
		TopicId:  fwHelper.StringPointerFromValue(model.TopicId),
	}
}

type tioneModelServiceTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

func expandTioneModelServiceTags(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceTagModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.Tag{}
	}

	tags := make([]*tionev20211111.Tag, 0, len(models))
	for _, model := range models {
		tags = append(tags, &tionev20211111.Tag{
			TagKey:   fwHelper.StringPointerFromValue(model.TagKey),
			TagValue: fwHelper.StringPointerFromValue(model.TagValue),
		})
	}

	return tags
}

type tioneModelServiceCronScaleJobModel struct {
	Schedule       types.String `tfsdk:"schedule"`
	Name           types.String `tfsdk:"name"`
	TargetReplicas types.Int64  `tfsdk:"target_replicas"`
	MinReplicas    types.Int64  `tfsdk:"min_replicas"`
	MaxReplicas    types.Int64  `tfsdk:"max_replicas"`
	ExcludeDates   types.Set    `tfsdk:"exclude_dates"`
}

func expandTioneModelServiceCronScaleJobs(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.CronScaleJob {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceCronScaleJobModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.CronScaleJob{}
	}

	cronScaleJobs := make([]*tionev20211111.CronScaleJob, 0, len(models))
	for _, model := range models {
		cronScaleJobs = append(cronScaleJobs, &tionev20211111.CronScaleJob{
			Schedule:       fwHelper.StringPointerFromValue(model.Schedule),
			Name:           fwHelper.StringPointerFromValue(model.Name),
			TargetReplicas: fwHelper.Int64PointerFromValue(model.TargetReplicas),
			MinReplicas:    fwHelper.Int64PointerFromValue(model.MinReplicas),
			MaxReplicas:    fwHelper.Int64PointerFromValue(model.MaxReplicas),
			ExcludeDates:   fwHelper.PointersFromSet[string](ctx, model.ExcludeDates, diags),
		})
	}

	return cronScaleJobs
}

type tioneModelServiceScheduledActionModel struct {
	ScheduleStop     types.Bool   `tfsdk:"schedule_stop"`
	ScheduleStopTime types.String `tfsdk:"schedule_stop_time"`
}

func expandTioneModelServiceScheduledAction(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ScheduledAction {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceScheduledActionModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ScheduledAction{
		ScheduleStop:     fwHelper.BoolPointerFromValue(model.ScheduleStop),
		ScheduleStopTime: fwHelper.StringPointerFromValue(model.ScheduleStopTime),
	}
}

type tioneModelServiceVolumeMountModel struct {
	CFSConfig        types.Object `tfsdk:"cfs_config"`
	VolumeSourceType types.String `tfsdk:"volume_source_type"`
	MountPath        types.String `tfsdk:"mount_path"`
	PublicDataSource types.Object `tfsdk:"public_data_source"`
}

func expandTioneModelServiceVolumeMount(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.VolumeMount {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceVolumeMountModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.VolumeMount{
		CFSConfig:        expandTioneModelServiceCFSConfig(ctx, model.CFSConfig, diags),
		VolumeSourceType: fwHelper.StringPointerFromValue(model.VolumeSourceType),
		MountPath:        fwHelper.StringPointerFromValue(model.MountPath),
		PublicDataSource: expandTioneModelServicePublicDataSource(ctx, model.PublicDataSource, diags),
	}
}

type tioneModelServiceCFSConfigModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

func expandTioneModelServiceCFSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceCFSConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CFSConfig{
		Id:              fwHelper.StringPointerFromValue(model.Id),
		Path:            fwHelper.StringPointerFromValue(model.Path),
		MountType:       fwHelper.StringPointerFromValue(model.MountType),
		Protocol:        fwHelper.StringPointerFromValue(model.Protocol),
		IsPresetStorage: fwHelper.BoolPointerFromValue(model.IsPresetStorage),
	}
}

func expandTioneModelServiceVolumeMounts(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.VolumeMount {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneModelServiceVolumeMountModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	if len(models) == 0 {
		return []*tionev20211111.VolumeMount{}
	}

	volumeMounts := make([]*tionev20211111.VolumeMount, 0, len(models))
	for _, model := range models {
		volumeMounts = append(volumeMounts, &tionev20211111.VolumeMount{
			CFSConfig:        expandTioneModelServiceCFSConfig(ctx, model.CFSConfig, diags),
			VolumeSourceType: fwHelper.StringPointerFromValue(model.VolumeSourceType),
			MountPath:        fwHelper.StringPointerFromValue(model.MountPath),
			PublicDataSource: expandTioneModelServicePublicDataSource(ctx, model.PublicDataSource, diags),
		})
	}

	return volumeMounts
}

type tioneModelServiceServiceLimitModel struct {
	EnableInstanceRpsLimit types.Bool  `tfsdk:"enable_instance_rps_limit"`
	InstanceRpsLimit       types.Int64 `tfsdk:"instance_rps_limit"`
	EnableInstanceReqLimit types.Bool  `tfsdk:"enable_instance_req_limit"`
	InstanceReqLimit       types.Int64 `tfsdk:"instance_req_limit"`
}

func expandTioneModelServiceServiceLimit(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ServiceLimit {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceServiceLimitModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ServiceLimit{
		EnableInstanceRpsLimit: fwHelper.BoolPointerFromValue(model.EnableInstanceRpsLimit),
		InstanceRpsLimit:       fwHelper.Int64PointerFromValue(model.InstanceRpsLimit),
		EnableInstanceReqLimit: fwHelper.BoolPointerFromValue(model.EnableInstanceReqLimit),
		InstanceReqLimit:       fwHelper.Int64PointerFromValue(model.InstanceReqLimit),
	}
}

type tioneModelServiceServiceEIPModel struct {
	EnableEIP types.Bool   `tfsdk:"enable_eip"`
	VpcId     types.String `tfsdk:"vpc_id"`
	SubnetId  types.String `tfsdk:"subnet_id"`
}

func expandTioneModelServiceServiceEIP(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ServiceEIP {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceServiceEIPModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ServiceEIP{
		EnableEIP: fwHelper.BoolPointerFromValue(model.EnableEIP),
		VpcId:     fwHelper.StringPointerFromValue(model.VpcId),
		SubnetId:  fwHelper.StringPointerFromValue(model.SubnetId),
	}
}

type tioneModelServiceHealthProbeModel struct {
	LivenessProbe  types.Object `tfsdk:"liveness_probe"`
	ReadinessProbe types.Object `tfsdk:"readiness_probe"`
	StartupProbe   types.Object `tfsdk:"startup_probe"`
}

func expandTioneModelServiceHealthProbe(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HealthProbe {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceHealthProbeModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HealthProbe{
		LivenessProbe:  expandTioneModelServiceProbe(ctx, model.LivenessProbe, diags),
		ReadinessProbe: expandTioneModelServiceProbe(ctx, model.ReadinessProbe, diags),
		StartupProbe:   expandTioneModelServiceProbe(ctx, model.StartupProbe, diags),
	}
}

type tioneModelServiceProbeModel struct {
	ProbeAction         types.Object `tfsdk:"probe_action"`
	InitialDelaySeconds types.Int64  `tfsdk:"initial_delay_seconds"`
	PeriodSeconds       types.Int64  `tfsdk:"period_seconds"`
	TimeoutSeconds      types.Int64  `tfsdk:"timeout_seconds"`
	FailureThreshold    types.Int64  `tfsdk:"failure_threshold"`
	SuccessThreshold    types.Int64  `tfsdk:"success_threshold"`
}

func expandTioneModelServiceProbe(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.Probe {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceProbeModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.Probe{
		ProbeAction:         expandTioneModelServiceProbeAction(ctx, model.ProbeAction, diags),
		InitialDelaySeconds: fwHelper.Int64PointerFromValue(model.InitialDelaySeconds),
		PeriodSeconds:       fwHelper.Int64PointerFromValue(model.PeriodSeconds),
		TimeoutSeconds:      fwHelper.Int64PointerFromValue(model.TimeoutSeconds),
		FailureThreshold:    fwHelper.Int64PointerFromValue(model.FailureThreshold),
		SuccessThreshold:    fwHelper.Int64PointerFromValue(model.SuccessThreshold),
	}
}

type tioneModelServiceProbeActionModel struct {
	HTTPGet    types.Object `tfsdk:"http_get"`
	Exec       types.Object `tfsdk:"exec"`
	TCPSocket  types.Object `tfsdk:"tcp_socket"`
	ActionType types.String `tfsdk:"action_type"`
}

func expandTioneModelServiceProbeAction(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ProbeAction {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceProbeActionModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ProbeAction{
		HTTPGet:    expandTioneModelServiceHTTPGetAction(ctx, model.HTTPGet, diags),
		Exec:       expandTioneModelServiceExecAction(ctx, model.Exec, diags),
		TCPSocket:  expandTioneModelServiceTCPSocketAction(ctx, model.TCPSocket, diags),
		ActionType: fwHelper.StringPointerFromValue(model.ActionType),
	}
}

type tioneModelServiceHTTPGetActionModel struct {
	Path types.String `tfsdk:"path"`
	Port types.Int64  `tfsdk:"port"`
}

func expandTioneModelServiceHTTPGetAction(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HTTPGetAction {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceHTTPGetActionModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HTTPGetAction{
		Path: fwHelper.StringPointerFromValue(model.Path),
		Port: fwHelper.Int64PointerFromValue(model.Port),
	}
}

type tioneModelServiceExecActionModel struct {
	Command types.List `tfsdk:"command"`
}

func expandTioneModelServiceExecAction(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ExecAction {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceExecActionModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ExecAction{
		Command: fwHelper.PointersFromList[string](ctx, model.Command, diags),
	}
}

type tioneModelServiceTCPSocketActionModel struct {
	Port types.Int64 `tfsdk:"port"`
}

func expandTioneModelServiceTCPSocketAction(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.TCPSocketAction {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceTCPSocketActionModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.TCPSocketAction{
		Port: fwHelper.Int64PointerFromValue(model.Port),
	}
}

type tioneModelServiceRollingUpdateModel struct {
	MaxUnavailable types.Object `tfsdk:"max_unavailable"`
	MaxSurge       types.Object `tfsdk:"max_surge"`
}

func expandTioneModelServiceRollingUpdate(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.RollingUpdate {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceRollingUpdateModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.RollingUpdate{
		MaxUnavailable: expandTioneModelServiceNumOrPercent(ctx, model.MaxUnavailable, diags),
		MaxSurge:       expandTioneModelServiceNumOrPercent(ctx, model.MaxSurge, diags),
	}
}

type tioneModelServiceNumOrPercentModel struct {
	Type  types.String `tfsdk:"type"`
	Value types.Int64  `tfsdk:"value"`
}

func expandTioneModelServiceNumOrPercent(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.NumOrPercent {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceNumOrPercentModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.NumOrPercent{
		Type:  fwHelper.StringPointerFromValue(model.Type),
		Value: fwHelper.Int64PointerFromValue(model.Value),
	}
}

type tioneModelServiceSidecarModel struct {
	ImageInfo types.Object `tfsdk:"image_info"`
}

func expandTioneModelServiceSidecar(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.SidecarSpec {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceSidecarModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.SidecarSpec{
		ImageInfo: expandTioneModelServiceImageInfo(ctx, model.ImageInfo, diags),
	}
}

type tioneModelServiceGatewayConfigModel struct {
	GatewayType         types.String `tfsdk:"gateway_type"`
	SchedulingAlgorithm types.String `tfsdk:"scheduling_algorithm"`
	HashHeaderKey       types.String `tfsdk:"hash_header_key"`
}

func expandTioneModelServiceGatewayConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.GatewayConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceGatewayConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.GatewayConfig{
		GatewayType:         fwHelper.StringPointerFromValue(model.GatewayType),
		SchedulingAlgorithm: fwHelper.StringPointerFromValue(model.SchedulingAlgorithm),
		HashHeaderKey:       fwHelper.StringPointerFromValue(model.HashHeaderKey),
	}
}

type tioneModelServiceResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

func expandTioneModelServiceResourceSupplyAttribute(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneModelServiceResourceSupplyAttributeModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceSupplyAttribute{
		SupplyType:  fwHelper.StringPointerFromValue(model.SupplyType),
		ClusterType: fwHelper.StringPointerFromValue(model.ClusterType),
	}
}
