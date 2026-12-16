// Resource: tencentcloud_tione_training_task
//
// A managed resource for a TI-ONE training task. The create flow follows the
// codegen JSON order: CreateTrainingTask produces the training task (its Id is
// the resource id), then CreateExport creates the log export task of that
// training task. The delete flow runs DeleteExport first and then
// StopTrainingTask. All APIs are synchronous (empty async_info), so no
// timeouts block is declared. No update API covers the resource: every
// configurable attribute carries a replace modifier and Update is a no-op.
package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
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

// Compile-time interface assertions. Only the extension interfaces are
// asserted; the base resource.Resource interface is checked implicitly by the
// factory return value. The single-value id is imported via fw.WithImportByID.
var (
	_ resource.ResourceWithConfigure   = &TioneTrainingTaskResource{}
	_ resource.ResourceWithImportState = &TioneTrainingTaskResource{}
)

// NewTioneTrainingTaskResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneTrainingTaskResource() resource.Resource {
	return &TioneTrainingTaskResource{}
}

// TioneTrainingTaskResource implements resource.Resource for
// tencentcloud_tione_training_task.
type TioneTrainingTaskResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// TioneTrainingTaskResourceModel maps the schema attributes; each attribute
// appears exactly once, in the schema order.
type TioneTrainingTaskResourceModel struct {
	Id                      types.String `tfsdk:"id"`
	ExportId                types.String `tfsdk:"export_id"`
	Name                    types.String `tfsdk:"name"`
	ChargeType              types.String `tfsdk:"charge_type"`
	ResourceConfigInfos     types.List   `tfsdk:"resource_config_infos"`
	TiProjectId             types.String `tfsdk:"ti_project_id"`
	FrameworkName           types.String `tfsdk:"framework_name"`
	FrameworkVersion        types.String `tfsdk:"framework_version"`
	FrameworkEnvironment    types.String `tfsdk:"framework_environment"`
	ResourceGroupId         types.String `tfsdk:"resource_group_id"`
	Tags                    types.Set    `tfsdk:"tags"`
	ImageInfo               types.Object `tfsdk:"image_info"`
	CodePackagePath         types.Object `tfsdk:"code_package_path"`
	StartCmdInfo            types.Object `tfsdk:"start_cmd_info"`
	TrainingMode            types.String `tfsdk:"training_mode"`
	DataConfigs             types.List   `tfsdk:"data_configs"`
	VpcId                   types.String `tfsdk:"vpc_id"`
	SubnetId                types.String `tfsdk:"subnet_id"`
	Output                  types.Object `tfsdk:"output"`
	LogConfig               types.Object `tfsdk:"log_config"`
	TuningParameters        types.String `tfsdk:"tuning_parameters"`
	LogEnable               types.Bool   `tfsdk:"log_enable"`
	Remark                  types.String `tfsdk:"remark"`
	DataSource              types.String `tfsdk:"data_source"`
	CallbackUrl             types.String `tfsdk:"callback_url"`
	SchedulePolicy          types.Object `tfsdk:"schedule_policy"`
	EncodedStartCmdInfo     types.Object `tfsdk:"encoded_start_cmd_info"`
	CodeRepos               types.List   `tfsdk:"code_repos"`
	ExposeNetworkConfig     types.Object `tfsdk:"expose_network_config"`
	Envs                    types.List   `tfsdk:"envs"`
	TrainToolConfig         types.Object `tfsdk:"train_tool_config"`
	ResourceSupplyAttribute types.Object `tfsdk:"resource_supply_attribute"`
	Queues                  types.Set    `tfsdk:"queues"`
	Service                 types.String `tfsdk:"service"`
	ServiceId               types.String `tfsdk:"service_id"`
	StartTime               types.String `tfsdk:"start_time"`
	EndTime                 types.String `tfsdk:"end_time"`
	Format                  types.String `tfsdk:"format"`
	PodName                 types.String `tfsdk:"pod_name"`
	JobCategory             types.String `tfsdk:"job_category"`
	InstanceType            types.String `tfsdk:"instance_type"`
	InstanceId              types.String `tfsdk:"instance_id"`
	Type                    types.String `tfsdk:"type"`
}

// tioneTrainingTaskRDMAConfigModel maps the nested RDMAConfig object declared by the schema.
type tioneTrainingTaskRDMAConfigModel struct {
	Enable types.Bool `tfsdk:"enable"`
}

// tioneTrainingTaskResourceConfigInfoModel maps the nested ResourceConfigInfo object declared by the schema.
type tioneTrainingTaskResourceConfigInfoModel struct {
	Role              types.String `tfsdk:"role"`
	Cpu               types.Int64  `tfsdk:"cpu"`
	Memory            types.Int64  `tfsdk:"memory"`
	GpuType           types.String `tfsdk:"gpu_type"`
	Gpu               types.Int64  `tfsdk:"gpu"`
	InstanceType      types.String `tfsdk:"instance_type"`
	InstanceNum       types.Int64  `tfsdk:"instance_num"`
	InstanceTypeAlias types.String `tfsdk:"instance_type_alias"`
	RdmaConfig        types.Object `tfsdk:"rdma_config"`
}

// tioneTrainingTaskTagModel maps the nested Tag object declared by the schema.
type tioneTrainingTaskTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// tioneTrainingTaskImageSecretModel maps the nested ImageSecret object declared by the schema.
type tioneTrainingTaskImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// tioneTrainingTaskImageInfoModel maps the nested ImageInfo object declared by the schema.
type tioneTrainingTaskImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
}

// tioneTrainingTaskCosPathInfoModel maps the nested CosPathInfo object declared by the schema.
type tioneTrainingTaskCosPathInfoModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.List   `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// tioneTrainingTaskStartCmdInfoModel maps the nested StartCmdInfo object declared by the schema.
type tioneTrainingTaskStartCmdInfoModel struct {
	StartCmd       types.String `tfsdk:"start_cmd"`
	PsStartCmd     types.String `tfsdk:"ps_start_cmd"`
	WorkerStartCmd types.String `tfsdk:"worker_start_cmd"`
}

// tioneTrainingTaskDataSetConfigModel maps the nested DataSetConfig object declared by the schema.
type tioneTrainingTaskDataSetConfigModel struct {
	Id types.String `tfsdk:"id"`
}

// tioneTrainingTaskCFSConfigModel maps the nested CFSConfig object declared by the schema.
type tioneTrainingTaskCFSConfigModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// tioneTrainingTaskHDFSConfigModel maps the nested HDFSConfig object declared by the schema.
type tioneTrainingTaskHDFSConfigModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneTrainingTaskGooseFSModel maps the nested GooseFS object declared by the schema.
type tioneTrainingTaskGooseFSModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// tioneTrainingTaskCFSTurboModel maps the nested CFSTurbo object declared by the schema.
type tioneTrainingTaskCFSTurboModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneTrainingTaskLocalDiskModel maps the nested LocalDisk object declared by the schema.
type tioneTrainingTaskLocalDiskModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	LocalPath  types.String `tfsdk:"local_path"`
}

// tioneTrainingTaskCBSConfigModel maps the nested CBSConfig object declared by the schema.
type tioneTrainingTaskCBSConfigModel struct {
	VolumeSizeInGb types.Int64 `tfsdk:"volume_size_in_gb"`
}

// tioneTrainingTaskHostPathModel maps the nested HostPath object declared by the schema.
type tioneTrainingTaskHostPathModel struct {
	Path types.String `tfsdk:"path"`
}

// tioneTrainingTaskPublicDataSourceFSModel maps the nested PublicDataSourceFS object declared by the schema.
type tioneTrainingTaskPublicDataSourceFSModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

// tioneTrainingTaskDataConfigModel maps the nested DataConfig object declared by the schema.
type tioneTrainingTaskDataConfigModel struct {
	MappingPath      types.String `tfsdk:"mapping_path"`
	DataSourceUsage  types.String `tfsdk:"data_source_usage"`
	DataSourceType   types.String `tfsdk:"data_source_type"`
	DataSetSource    types.Object `tfsdk:"data_set_source"`
	CosSource        types.Object `tfsdk:"cos_source"`
	CfsSource        types.Object `tfsdk:"cfs_source"`
	HdfsSource       types.Object `tfsdk:"hdfs_source"`
	GoosefsSource    types.Object `tfsdk:"goosefs_source"`
	CfsTurboSource   types.Object `tfsdk:"cfs_turbo_source"`
	LocalDiskSource  types.Object `tfsdk:"local_disk_source"`
	CbsSource        types.Object `tfsdk:"cbs_source"`
	HostPathSource   types.Object `tfsdk:"host_path_source"`
	PublicDataSource types.Object `tfsdk:"public_data_source"`
	ReadOnly         types.Bool   `tfsdk:"read_only"`
}

// tioneTrainingTaskLogConfigModel maps the nested LogConfig object declared by the schema.
type tioneTrainingTaskLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

// tioneTrainingTaskResourceReservationConfigModel maps the nested ResourceReservationConfig object declared by the schema.
type tioneTrainingTaskResourceReservationConfigModel struct {
	Enable                 types.Bool  `tfsdk:"enable"`
	ReserveDurationInHours types.Int64 `tfsdk:"reserve_duration_in_hours"`
}

// tioneTrainingTaskSchedulePolicyModel maps the nested SchedulePolicy object declared by the schema.
type tioneTrainingTaskSchedulePolicyModel struct {
	PriorityClass                      types.String `tfsdk:"priority_class"`
	BackOffLimit                       types.Int64  `tfsdk:"back_off_limit"`
	CrossResourceGroupScheduling       types.Bool   `tfsdk:"cross_resource_group_scheduling"`
	DisableTaskFailureAsRestartTrigger types.Bool   `tfsdk:"disable_task_failure_as_restart_trigger"`
	CheckNodeFailureAsRestartTrigger   types.Bool   `tfsdk:"check_node_failure_as_restart_trigger"`
	ResourceReservationConfig          types.Object `tfsdk:"resource_reservation_config"`
}

// tioneTrainingTaskEncodedStartCmdInfoModel maps the nested EncodedStartCmdInfo object declared by the schema.
type tioneTrainingTaskEncodedStartCmdInfoModel struct {
	StartCmdInfo types.String `tfsdk:"start_cmd_info"`
}

// tioneTrainingTaskCodeRepoConfigModel maps the nested CodeRepoConfig object declared by the schema.
type tioneTrainingTaskCodeRepoConfigModel struct {
	Id         types.String `tfsdk:"id"`
	TargetPath types.String `tfsdk:"target_path"`
}

// tioneTrainingTaskSSHConfigModel maps the nested SSHConfig object declared by the schema.
type tioneTrainingTaskSSHConfigModel struct {
	Enable           types.Bool   `tfsdk:"enable"`
	PublicKey        types.String `tfsdk:"public_key"`
	Port             types.Int64  `tfsdk:"port"`
	LoginCommand     types.String `tfsdk:"login_command"`
	IsAddressChanged types.Bool   `tfsdk:"is_address_changed"`
}

// tioneTrainingTaskExposePortConfigModel maps the nested ExposePortConfig object declared by the schema.
type tioneTrainingTaskExposePortConfigModel struct {
	Enable  types.Bool   `tfsdk:"enable"`
	VpcId   types.String `tfsdk:"vpc_id"`
	ClbId   types.String `tfsdk:"clb_id"`
	ClbHost types.String `tfsdk:"clb_host"`
}

// tioneTrainingTaskExposeNetworkConfigModel maps the nested ExposeNetworkConfig object declared by the schema.
type tioneTrainingTaskExposeNetworkConfigModel struct {
	SshConfig        types.Object `tfsdk:"ssh_config"`
	ExposePortConfig types.Object `tfsdk:"expose_port_config"`
}

// tioneTrainingTaskEnvVarModel maps the nested EnvVar object declared by the schema.
type tioneTrainingTaskEnvVarModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

// tioneTrainingTaskTrainToolConfigModel maps the nested TrainToolConfig object declared by the schema.
type tioneTrainingTaskTrainToolConfigModel struct {
	EnableHangMonitor      types.Bool  `tfsdk:"enable_hang_monitor"`
	HangMonitorNodes       types.List  `tfsdk:"hang_monitor_nodes"`
	LogHangTimeoutInMinute types.Int64 `tfsdk:"log_hang_timeout_in_minute"`
}

// tioneTrainingTaskResourceSupplyAttributeModel maps the nested ResourceSupplyAttribute object declared by the schema.
type tioneTrainingTaskResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

func (r *TioneTrainingTaskResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_training_task"
}

func (r *TioneTrainingTaskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE training task.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Training task ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// export_id is the id of the log export task created together with the
			// training task. It is Computed-only and is kept in state because the
			// delete flow needs it to address DeleteExport.
			"export_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the log export task.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Training task name. The name cannot exceed 60 characters in length, and can contain only Chinese characters, letters, digits, underscores (_), and hyphens (-). It must start with a Chinese character, letter, or digit.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"charge_type": schema.StringAttribute{
				Required:    true,
				Description: "Billing mode. For example, PREPAID indicates yearly/monthly subscription (resource group). POSTPAID_BY_HOUR indicates pay-as-you-go mode.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_config_infos": schema.ListNestedAttribute{
				Required:    true,
				Description: "Resource configuration. Specify the CVM instance specification ID and number of nodes. The API for querying the CVM instance specification ID is DescribeBillingSpecsPrice. For example, [{\"Role\":\"WORKER\", \"InstanceType\": \"TI.S.MEDIUM.POST\", \"InstanceNum\": 1}].",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneTrainingTaskResourceConfigInfoAttributes,
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI Workspace ID. Used solely for the \"Workspace\" allowlist feature. To use this feature, please contact a TI administrator to enable allowlisting.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"framework_name": schema.StringAttribute{
				Optional:    true,
				Description: "Training framework name, which can be queried via the DescribeTrainingFrameworks API. For example, SPARK, PYSPARK, TENSORFLOW, and PYTORCH.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"framework_version": schema.StringAttribute{
				Optional:    true,
				Description: "Training framework version, which can be queried via the DescribeTrainingFrameworks API. For example, 1.15 and 1.9.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"framework_environment": schema.StringAttribute{
				Optional:    true,
				Description: "Training framework environment, which can be queried via the DescribeTrainingFrameworks API. For example, tf1.15-py3.7-cpu and torch1.9-py3.8-cuda11.1-gpu.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the prepaid dedicated resource group, which can be queried via the DescribeBillingResourceGroups API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tag configuration.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneTrainingTaskTagAttributes,
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"image_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Custom image information.",
				Attributes:  tioneTrainingTaskImageInfoAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"code_package_path": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "COS code package path.",
				Attributes:  tioneTrainingTaskCosPathInfoAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"start_cmd_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Task startup command. Specify this parameter based on the task training mode. If the configuration fails due to special characters, use the EncodedStartCmdInfo parameter instead.",
				Attributes:  tioneTrainingTaskStartCmdInfoAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"training_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Training mode, which can be queried via the DescribeTrainingFrameworks API. For example, PS_WORKER, DDP, MPI, and HOROVOD.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"data_configs": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Data configurations. This parameter depends on the DataSource field. The maximum number of configurations is 10.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneTrainingTaskDataConfigAttributes,
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"vpc_id": schema.StringAttribute{
				Optional:    true,
				Description: "VPC Id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subnet_id": schema.StringAttribute{
				Optional:    true,
				Description: "Subnet ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"output": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "COS training output path.",
				Attributes:  tioneTrainingTaskCosPathInfoAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "CLS logging configuration.",
				Attributes:  tioneTrainingTaskLogConfigAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"tuning_parameters": schema.StringAttribute{
				Optional:    true,
				Description: "Tuning parameters. The value of this parameter cannot exceed 2048 characters in length.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"log_enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Indicates whether to report logs.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Description: "Remarks. The value of this parameter cannot exceed 1024 characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"data_source": schema.StringAttribute{
				Optional:    true,
				Description: "Data source. For example, DATASET, COS, CFS, CFSTurbo, HDFS, and GooseFSx.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"callback_url": schema.StringAttribute{
				Optional:    true,
				Description: "Callback URL. This parameter is used for the asynchronous callback to create, start, or stop training tasks. For the callback format and content, see [[TI-ONE API Callback Description]](https://www.tencentcloud.com/document/product/851/84292?from_cn_redirect=1).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"schedule_policy": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Scheduling policy configuration.",
				Attributes:  tioneTrainingTaskSchedulePolicyAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"encoded_start_cmd_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Encoded task startup command. If StartCmdInfo is also configured, only this parameter takes effect.",
				Attributes:  tioneTrainingTaskEncodedStartCmdInfoAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"code_repos": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Code repository configuration.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneTrainingTaskCodeRepoConfigAttributes,
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"expose_network_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Network exposure configuration.",
				Attributes:  tioneTrainingTaskExposeNetworkConfigAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"envs": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Environment Variables.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: tioneTrainingTaskEnvVarAttributes,
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"train_tool_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Train tool configuration.",
				Attributes:  tioneTrainingTaskTrainToolConfigAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Training Diagnostic Tool Configuration.",
				Attributes:  tioneTrainingTaskResourceSupplyAttributeAttributes,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"queues": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Queue ID.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"service": schema.StringAttribute{
				Required:    true,
				Description: "Service type. TRAIN indicates task-based modeling, NOTEBOOK indicates Notebook, INFER indicates an online service, and BATCH indicates batch prediction. Valid values: TRAIN, NOTEBOOK, INFER, BATCH.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// desc-override: provider-specific semantics: the value is derived from the training task when omitted, and the doc links of the official text are dropped
			"service_id": schema.StringAttribute{
				Optional:    true,
				Description: "Service ID, corresponding to the Service parameter. ServiceId is obtained in different ways depending on the Service type: for TRAIN, call DescribeTrainingTask to query the training task details, and ServiceId is Response.TrainingTaskDetail.LatestInstanceId; for NOTEBOOK, call DescribeNotebook and ServiceId is Response.NotebookDetail.PodName; for INFER, call DescribeModelServiceGroup and ServiceId is Response.ServiceGroup.Services.ServiceId; for BATCH, call DescribeBatchTask and ServiceId is Response.BatchTaskDetail.LatestInstanceId. When it is omitted, the provider derives it from the latest instance ID of the training task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query start time (an RFC3339-format time string). The default value is one hour before the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Log query end time (an RFC3339-format time string). The start time and the end time must be both specified or both left empty. The default value is the current time.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"format": schema.StringAttribute{
				Optional:    true,
				Description: "Log export data format. Valid values: json and csv. The default value is csv.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"pod_name": schema.StringAttribute{
				Optional:    true,
				Description: "Name of the Pod, that is, the Pod corresponding to the service to query. It corresponds to the Service parameter, and PodName is obtained in different ways depending on the Service type: for TRAIN, call the [DescribeTrainingTaskPods API](/document/product/851/75088) to query the training task pod list, and PodName is Response.PodNames; for NOTEBOOK, call the [DescribeNotebook API](/document/product/851/95662) to query the Notebook details, and PodName is Response.NotebookDetail.PodName; for INFER, call the [DescribeModelService API](/document/product/851/82287) to query the service details, and PodName is Response.Service.ServiceInfo.PodInfos; for BATCH, call the [DescribeBatchTask API](/document/product/851/80180) to query the batch task details, and PodName is Response.BatchTaskDetail.PodList. Note: a trailing wildcard * is supported.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"job_category": schema.StringAttribute{
				Optional:    true,
				Description: "Type of the task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_type": schema.StringAttribute{
				Optional:    true,
				Description: "Instance type.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "Instance ID to query.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Log type. Valid values: PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// tioneTrainingTaskRDMAConfigAttributes declares the nested attributes of the rdma_config object.
var tioneTrainingTaskRDMAConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskResourceConfigInfoAttributes declares the nested attributes of the resource_config_info object.
var tioneTrainingTaskResourceConfigInfoAttributes = map[string]schema.Attribute{
	"role": schema.StringAttribute{
		Required:    true,
		Description: "Role. For example, PS, WORKER, DRIVER, and EXECUTOR.",
	},
	"cpu": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of CPU cores, which is required to be configured when resource groups are used. Unit: 1/1000, where 1000 represents 1 core.",
	},
	"memory": schema.Int64Attribute{
		Optional:    true,
		Description: "Memory size, in MB. This parameter needs to be configured when resource groups are used.",
	},
	"gpu_type": schema.StringAttribute{
		Optional:    true,
		Description: "GPU card type, which is required to be configured when resource groups are used.",
	},
	"gpu": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of GPU cards, which is required to be configured when resource groups are used. Unit: 1/100, where 100 represents 1 card.",
	},
	"instance_type": schema.StringAttribute{
		Optional:    true,
		Description: "CVM instance specification ID. CVM instance specification (for postpaid billing). Valid values: TI.S.LARGE.POST: 4C8G TI.S.2XLARGE16.POST: 8C16G TI.S.2XLARGE32.POST: 8C32G TI.S.4XLARGE32.POST: 16C32G TI.S.4XLARGE64.POST: 16C64G TI.S.6XLARGE48.POST: 24C48G TI.S.6XLARGE96.POST: 24C96G TI.S.8XLARGE64.POST: 32C64G TI.S.8XLARGE128.POST: 32C128G TI.GN10.2XLARGE40.POST: 8C40G V100*1 TI.GN10.5XLARGE80.POST: 18C80G V100*2 TI.GN10.10XLARGE160.POST: 32C160G V100*4 TI.GN10.20XLARGE320.POST: 72C320G V100*8 TI.GN7.8XLARGE128.POST: 32C128G T4*1 TI.GN7.10XLARGE160.POST: 40C160G T4*2 TI.GN7.20XLARGE320.POST: 80C32.",
	},
	"instance_num": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of compute nodes.",
	},
	"instance_type_alias": schema.StringAttribute{
		Optional:    true,
		Description: "CVM instance specification name. CVM instance specification (for postpaid billing). Valid values: 4C8G 8C16G 8C32G 16C32G 6C64G 24C48G 24C96G 32C64G 32C128G 8C40G V100*1 8C80G V100*2 32C160G V100*4 72C320G V100*8 32C128G T4*1 40C160G T4*2 80C32.",
	},
	"rdma_config": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "RDMA configuration. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskRDMAConfigAttributes,
	},
}

// tioneTrainingTaskTagAttributes declares the nested attributes of the tag object.
var tioneTrainingTaskTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Required:    true,
		Description: "Tag key.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"tag_value": schema.StringAttribute{
		Required:    true,
		Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskImageSecretAttributes declares the nested attributes of the image_secret object.
var tioneTrainingTaskImageSecretAttributes = map[string]schema.Attribute{
	"key_id": schema.StringAttribute{
		Optional:    true,
		Description: "KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"username": schema.StringAttribute{
		Optional:    true,
		Description: "Username. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"password": schema.StringAttribute{
		Optional:    true,
		Sensitive:   true,
		Description: "Password, base64-encoded. When keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"secret_id": schema.StringAttribute{
		Optional:    true,
		Description: "User credential ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskImageInfoAttributes declares the nested attributes of the image_info object.
var tioneTrainingTaskImageInfoAttributes = map[string]schema.Attribute{
	"image_type": schema.StringAttribute{
		Required:    true,
		Description: "Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).",
	},
	"image_url": schema.StringAttribute{
		Required:    true,
		Description: "Image address.",
	},
	"registry_region": schema.StringAttribute{
		Optional:    true,
		Description: "Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"registry_id": schema.StringAttribute{
		Optional:    true,
		Description: "Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"allow_save_all_content": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"image_name": schema.StringAttribute{
		Optional:    true,
		Description: "Image name.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"support_data_pipeline": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"image_secret": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Image repository username and password information, required only when ImageType is CUSTOM (a third-party image). Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskImageSecretAttributes,
	},
}

// tioneTrainingTaskCosPathInfoAttributes declares the nested attributes of the cos_path_info object.
var tioneTrainingTaskCosPathInfoAttributes = map[string]schema.Attribute{
	"bucket": schema.StringAttribute{
		Required:    true,
		Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"region": schema.StringAttribute{
		Required:    true,
		Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"paths": schema.ListAttribute{
		Required:    true,
		ElementType: types.StringType,
		Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"mount_params": schema.StringAttribute{
		Optional:    true,
		Description: "COSFS custom mount parameters, used to override the default cosfs2 configuration.",
	},
}

// tioneTrainingTaskStartCmdInfoAttributes declares the nested attributes of the start_cmd_info object.
var tioneTrainingTaskStartCmdInfoAttributes = map[string]schema.Attribute{
	"start_cmd": schema.StringAttribute{
		Optional:    true,
		Description: "Startup command.",
	},
	"ps_start_cmd": schema.StringAttribute{
		Optional:    true,
		Description: "Startup command for ps nodes.",
	},
	"worker_start_cmd": schema.StringAttribute{
		Optional:    true,
		Description: "Startup command for Worker nodes.",
	},
}

// tioneTrainingTaskDataSetConfigAttributes declares the nested attributes of the data_set_config object.
var tioneTrainingTaskDataSetConfigAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Required:    true,
		Description: "Data set ID.",
	},
}

// tioneTrainingTaskCFSConfigAttributes declares the nested attributes of the cfs_config object.
var tioneTrainingTaskCFSConfigAttributes = map[string]schema.Attribute{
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
		Description: "Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"protocol": schema.StringAttribute{
		Optional:    true,
		Description: "Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"is_preset_storage": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether it is platform preset storage.",
	},
}

// tioneTrainingTaskHDFSConfigAttributes declares the nested attributes of the hdfs_config object.
var tioneTrainingTaskHDFSConfigAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Required:    true,
		Description: "Cluster instance ID, such as emr-xxxxxxxx.",
	},
	"path": schema.StringAttribute{
		Required:    true,
		Description: "Path.",
	},
}

// tioneTrainingTaskGooseFSAttributes declares the nested attributes of the goosefs object.
var tioneTrainingTaskGooseFSAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Optional:    true,
		Description: "GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"type": schema.StringAttribute{
		Optional:    true,
		Description: "GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"path": schema.StringAttribute{
		Optional:    true,
		Description: "Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"name_space": schema.StringAttribute{
		Optional:    true,
		Description: "GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"mount_options": schema.StringAttribute{
		Optional:    true,
		Description: "Client mount parameters, which are parameter names separated by commas.",
	},
	"fuse_options": schema.StringAttribute{
		Optional:    true,
		Description: "GooseFS FUSE, which supports user-defined configuration. The input format is parameter names separated by spaces.",
	},
}

// tioneTrainingTaskCFSTurboAttributes declares the nested attributes of the cfs_turbo object.
var tioneTrainingTaskCFSTurboAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Optional:    true,
		Description: "CFSTurbo instance ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"path": schema.StringAttribute{
		Optional:    true,
		Description: "CFSTurbo path. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskLocalDiskAttributes declares the nested attributes of the local_disk object.
var tioneTrainingTaskLocalDiskAttributes = map[string]schema.Attribute{
	"instance_id": schema.StringAttribute{
		Required:    true,
		Description: "Node ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"local_path": schema.StringAttribute{
		Optional:    true,
		Description: "Local path. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskCBSConfigAttributes declares the nested attributes of the cbs_config object.
var tioneTrainingTaskCBSConfigAttributes = map[string]schema.Attribute{
	"volume_size_in_gb": schema.Int64Attribute{
		Required:    true,
		Description: "Storage size. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskHostPathAttributes declares the nested attributes of the host_path object.
var tioneTrainingTaskHostPathAttributes = map[string]schema.Attribute{
	"path": schema.StringAttribute{
		Optional:    true,
		Description: "Host path to be mounted.",
	},
}

// tioneTrainingTaskPublicDataSourceFSAttributes declares the nested attributes of the public_data_source_fs object.
var tioneTrainingTaskPublicDataSourceFSAttributes = map[string]schema.Attribute{
	"data_source_id": schema.StringAttribute{
		Optional:    true,
		Description: "Data source ID.",
	},
	"sub_path": schema.StringAttribute{
		Optional:    true,
		Description: "Relative subpath to the data source.",
	},
}

// tioneTrainingTaskDataConfigAttributes declares the nested attributes of the data_config object.
var tioneTrainingTaskDataConfigAttributes = map[string]schema.Attribute{
	"mapping_path": schema.StringAttribute{
		Optional:    true,
		Description: "Mapping path.",
	},
	"data_source_usage": schema.StringAttribute{
		Optional:    true,
		Description: "Storage purpose. Valid values: BUILTIN_CODE, BUILTIN_DATA, BUILTIN_MODEL, USER_DATA, USER_CODE, USER_MODEL, OUTPUT, and OTHER. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"data_source_type": schema.StringAttribute{
		Optional:    true,
		Description: "DATASET, COS, CFS, CFSTurbo, GooseFSx, HDFS, and WEDATA_HDFS Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"data_set_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Data from the data set. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskDataSetConfigAttributes,
	},
	"cos_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Data from COS. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskCosPathInfoAttributes,
	},
	"cfs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Data from CFS. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskCFSConfigAttributes,
	},
	"hdfs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskHDFSConfigAttributes,
	},
	"goosefs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskGooseFSAttributes,
	},
	"cfs_turbo_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskCFSTurboAttributes,
	},
	"local_disk_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskLocalDiskAttributes,
	},
	"cbs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "CBS configuration information. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskCBSConfigAttributes,
	},
	"host_path_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Host path information.",
		Attributes:  tioneTrainingTaskHostPathAttributes,
	},
	"public_data_source": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Public cloud data source. Note: This field may return null, indicating that no valid values can be obtained.",
		Attributes:  tioneTrainingTaskPublicDataSourceFSAttributes,
	},
	"read_only": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether it is read-only storage.",
	},
}

// tioneTrainingTaskLogConfigAttributes declares the nested attributes of the log_config object.
var tioneTrainingTaskLogConfigAttributes = map[string]schema.Attribute{
	"logset_id": schema.StringAttribute{
		Required:    true,
		Description: "Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"topic_id": schema.StringAttribute{
		Required:    true,
		Description: "Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskResourceReservationConfigAttributes declares the nested attributes of the resource_reservation_config object.
var tioneTrainingTaskResourceReservationConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Required:    true,
		Description: "Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"reserve_duration_in_hours": schema.Int64Attribute{
		Optional:    true,
		Description: "Retention duration of the reserved resources. Value range: [1, 9999], in hours. It takes effect only when Enable is true; when Enable is true, this value must be greater than 0.",
	},
}

// tioneTrainingTaskSchedulePolicyAttributes declares the nested attributes of the schedule_policy object.
var tioneTrainingTaskSchedulePolicyAttributes = map[string]schema.Attribute{
	"priority_class": schema.StringAttribute{
		Optional:    true,
		Description: "Task priority. Valid values: p0~p9, where p0 is the highest and p9 is the lowest. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"back_off_limit": schema.Int64Attribute{
		Optional:    true,
		Description: "Number of abnormal restarts. Value range: [0, 100]. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cross_resource_group_scheduling": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to support cross-resource-group scheduling. The default value is false. When enabled, the task scheduling policy carries the cross-resource-group scheduling flag.",
	},
	"disable_task_failure_as_restart_trigger": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to disable task failure as a restart trigger. The default value is false. When it is set to true, task failure no longer triggers a restart; when it is false (default), the task restarts upon failure. Setting this field to true alone does not disable the restart; the task still restarts upon failure. Only when it is true together with CheckNodeFailureAsRestartTrigger does the behavior change to node-failure triggering (see that field for the rule).",
	},
	"check_node_failure_as_restart_trigger": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable node failure as a restart trigger. The default value is false. When it is set to true, node failure triggers a restart; when it is set to false, this trigger is disabled (default). It takes effect only when DisableTaskFailureAsRestartTrigger is also true. After it takes effect, when a task fails, the system first checks for node failure and restarts the task only after the failure is confirmed; if the check times out, the task is not restarted. When both fields are not true at the same time (including when this field is true alone), the task restarts immediately upon failure.",
	},
	"resource_reservation_config": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Resource reservation configuration for restarts.",
		Attributes:  tioneTrainingTaskResourceReservationConfigAttributes,
	},
}

// tioneTrainingTaskEncodedStartCmdInfoAttributes declares the nested attributes of the encoded_start_cmd_info object.
var tioneTrainingTaskEncodedStartCmdInfoAttributes = map[string]schema.Attribute{
	"start_cmd_info": schema.StringAttribute{
		Optional:    true,
		Description: "Startup command of the task, which is input in base64 format. Note that the complete input of {\"StartCmd\":\"\",\"PsStartCmd\":\"\",\"WorkerStartCmd\":\"\"} is required for conversion.",
	},
}

// tioneTrainingTaskCodeRepoConfigAttributes declares the nested attributes of the code_repo_config object.
var tioneTrainingTaskCodeRepoConfigAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Required:    true,
		Description: "Code repository ID.",
	},
	"target_path": schema.StringAttribute{
		Required:    true,
		Description: "Target address for the code repository download.",
	},
}

// tioneTrainingTaskSSHConfigAttributes declares the nested attributes of the ssh_config object.
var tioneTrainingTaskSSHConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"public_key": schema.StringAttribute{
		Optional:    true,
		Description: "Public key information. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"port": schema.Int64Attribute{
		Optional:    true,
		Description: "Port number. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"login_command": schema.StringAttribute{
		Optional:    true,
		Description: "Login command. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"is_address_changed": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskExposePortConfigAttributes declares the nested attributes of the expose_port_config object.
var tioneTrainingTaskExposePortConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"vpc_id": schema.StringAttribute{
		Optional:    true,
		Description: "VPC Id.",
	},
	"clb_id": schema.StringAttribute{
		Optional:    true,
		Description: "CLB ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"clb_host": schema.StringAttribute{
		Optional:    true,
		Description: "CLB domain. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneTrainingTaskExposeNetworkConfigAttributes declares the nested attributes of the expose_network_config object.
var tioneTrainingTaskExposeNetworkConfigAttributes = map[string]schema.Attribute{
	"ssh_config": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "SSH configuration.",
		Attributes:  tioneTrainingTaskSSHConfigAttributes,
	},
	"expose_port_config": schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Configuration for exposing container ports to the public network.",
		Attributes:  tioneTrainingTaskExposePortConfigAttributes,
	},
}

// tioneTrainingTaskEnvVarAttributes declares the nested attributes of the env_var object.
var tioneTrainingTaskEnvVarAttributes = map[string]schema.Attribute{
	"name": schema.StringAttribute{
		Optional:    true,
		Description: "Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"value": schema.StringAttribute{
		Optional:    true,
		Description: "Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"is_private": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether it is invisible externally. true indicates that the Value of this environment variable is a sensitive value.",
	},
}

// tioneTrainingTaskTrainToolConfigAttributes declares the nested attributes of the train_tool_config object.
var tioneTrainingTaskTrainToolConfigAttributes = map[string]schema.Attribute{
	"enable_hang_monitor": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether to enable Hang detection. The default value is false.",
	},
	"hang_monitor_nodes": schema.ListAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: "Node list for Hang detection.",
	},
	"log_hang_timeout_in_minute": schema.Int64Attribute{
		Optional:    true,
		Description: "Hang timeout. Value range: [1, 14400], in minutes.",
	},
}

// tioneTrainingTaskResourceSupplyAttributeAttributes declares the nested attributes of the resource_supply_attribute object.
var tioneTrainingTaskResourceSupplyAttributeAttributes = map[string]schema.Attribute{
	"supply_type": schema.StringAttribute{
		Optional:    true,
		Description: "Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.",
	},
	"cluster_type": schema.StringAttribute{
		Optional:    true,
		Description: "Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). The default value is DEFAULT.",
	},
}

// Create handles `terraform apply` for new resources: CreateTrainingTask first,
// then the follow-up CreateExport (the codegen JSON create order).
func (r *TioneTrainingTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTrainingTaskRequest := tionev20211111.NewCreateTrainingTaskRequest()
	createTrainingTaskRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createTrainingTaskRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	createTrainingTaskRequest.ResourceConfigInfos = expandTioneTrainingTaskResourceConfigInfo(ctx, plan.ResourceConfigInfos, &resp.Diagnostics)
	createTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createTrainingTaskRequest.FrameworkName = fwHelper.StringPointerFromValue(plan.FrameworkName)
	createTrainingTaskRequest.FrameworkVersion = fwHelper.StringPointerFromValue(plan.FrameworkVersion)
	createTrainingTaskRequest.FrameworkEnvironment = fwHelper.StringPointerFromValue(plan.FrameworkEnvironment)
	createTrainingTaskRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	createTrainingTaskRequest.Tags = expandTioneTrainingTaskTag(ctx, plan.Tags, &resp.Diagnostics)
	createTrainingTaskRequest.ImageInfo = expandTioneTrainingTaskImageInfo(ctx, plan.ImageInfo, &resp.Diagnostics)
	createTrainingTaskRequest.CodePackagePath = expandTioneTrainingTaskCosPathInfo(ctx, plan.CodePackagePath, &resp.Diagnostics)
	createTrainingTaskRequest.StartCmdInfo = expandTioneTrainingTaskStartCmdInfo(ctx, plan.StartCmdInfo, &resp.Diagnostics)
	createTrainingTaskRequest.TrainingMode = fwHelper.StringPointerFromValue(plan.TrainingMode)
	createTrainingTaskRequest.DataConfigs = expandTioneTrainingTaskDataConfig(ctx, plan.DataConfigs, &resp.Diagnostics)
	createTrainingTaskRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	createTrainingTaskRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	createTrainingTaskRequest.Output = expandTioneTrainingTaskCosPathInfo(ctx, plan.Output, &resp.Diagnostics)
	createTrainingTaskRequest.LogConfig = expandTioneTrainingTaskLogConfig(ctx, plan.LogConfig, &resp.Diagnostics)
	createTrainingTaskRequest.TuningParameters = fwHelper.StringPointerFromValue(plan.TuningParameters)
	createTrainingTaskRequest.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	createTrainingTaskRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)
	createTrainingTaskRequest.DataSource = fwHelper.StringPointerFromValue(plan.DataSource)
	createTrainingTaskRequest.CallbackUrl = fwHelper.StringPointerFromValue(plan.CallbackUrl)
	createTrainingTaskRequest.SchedulePolicy = expandTioneTrainingTaskSchedulePolicy(ctx, plan.SchedulePolicy, &resp.Diagnostics)
	createTrainingTaskRequest.EncodedStartCmdInfo = expandTioneTrainingTaskEncodedStartCmdInfo(ctx, plan.EncodedStartCmdInfo, &resp.Diagnostics)
	createTrainingTaskRequest.CodeRepos = expandTioneTrainingTaskCodeRepoConfig(ctx, plan.CodeRepos, &resp.Diagnostics)
	createTrainingTaskRequest.ExposeNetworkConfig = expandTioneTrainingTaskExposeNetworkConfig(ctx, plan.ExposeNetworkConfig, &resp.Diagnostics)
	createTrainingTaskRequest.Envs = expandTioneTrainingTaskEnvVar(ctx, plan.Envs, &resp.Diagnostics)
	createTrainingTaskRequest.TrainToolConfig = expandTioneTrainingTaskTrainToolConfig(ctx, plan.TrainToolConfig, &resp.Diagnostics)
	createTrainingTaskRequest.ResourceSupplyAttribute = expandTioneTrainingTaskResourceSupplyAttribute(ctx, plan.ResourceSupplyAttribute, &resp.Diagnostics)
	createTrainingTaskRequest.Queues = fwHelper.PointersFromSet[string](ctx, plan.Queues, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	trainingTaskId, err := service.CreateTrainingTask(ctx, createTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE training task",
			fmt.Sprintf("CreateTrainingTask failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if trainingTaskId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE training task",
			"CreateTrainingTask returned an empty training task id.",
		)

		return
	}

	plan.Id = types.StringValue(trainingTaskId)

	planned := plan
	if planned.ExportId.IsUnknown() {
		planned.ExportId = types.StringNull()
	}

	// Persist the identity before the follow-up create API so a partial
	// failure still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read the task back to resolve the ServiceId of the log export task
	// (the TRAIN service id is the latest instance id of the task).
	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading TI-ONE training task after create",
			fmt.Sprintf("DescribeTrainingTask failed: %v", err),
		)

		return
	}

	if trainingTaskDetail == nil {
		resp.Diagnostics.AddError(
			"TI-ONE training task not readable after create",
			fmt.Sprintf("training task %s was created but cannot be read back", trainingTaskId),
		)

		return
	}

	createExportRequest := tionev20211111.NewCreateExportRequest()
	createExportRequest.Service = fwHelper.StringPointerFromValue(plan.Service)
	createExportRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createExportRequest.ServiceId = fwHelper.StringPointerFromValue(plan.ServiceId)
	// TODO(human): right after CreateTrainingTask the task may still be SUBMITTING
	// and LatestInstanceId may be nil, in which case ServiceId cannot be derived and
	// CreateExport fails. Confirm with the product team whether the log export should
	// wait for the training instance to be running.
	if createExportRequest.ServiceId == nil && trainingTaskDetail.LatestInstanceId != nil {
		createExportRequest.ServiceId = fwHelper.String(*trainingTaskDetail.LatestInstanceId)
	}
	createExportRequest.StartTime = fwHelper.StringPointerFromValue(plan.StartTime)
	createExportRequest.EndTime = fwHelper.StringPointerFromValue(plan.EndTime)
	createExportRequest.Format = fwHelper.StringPointerFromValue(plan.Format)
	createExportRequest.PodName = fwHelper.StringPointerFromValue(plan.PodName)
	createExportRequest.JobCategory = fwHelper.StringPointerFromValue(plan.JobCategory)
	createExportRequest.InstanceType = fwHelper.StringPointerFromValue(plan.InstanceType)
	createExportRequest.InstanceId = fwHelper.StringPointerFromValue(plan.InstanceId)
	createExportRequest.Type = fwHelper.StringPointerFromValue(plan.Type)

	exportId, err := service.CreateExport(ctx, createExportRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE training task log export",
			fmt.Sprintf("CreateExport failed: %v", err),
		)

		return
	}

	if exportId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE training task log export",
			"CreateExport returned an empty export id.",
		)

		return
	}

	planned.ExportId = types.StringValue(exportId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh. DescribeTrainingTask
// is an exact lookup, so a nil detail is the confirmed not-found signal. No
// configurable attribute is refreshed: they all carry a replace modifier and no
// update API covers them, so the state keeps the user configuration verbatim
// (conventions section 2 rule 6).
func (r *TioneTrainingTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := state.Id.ValueString()

	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading TI-ONE training task",
			fmt.Sprintf("DescribeTrainingTask failed: %v", err),
		)

		return
	}

	// TODO(human): the codegen input also lists DescribeTrainingTasks, DescribeLogs and
	// DescribeExport in the read set. They are not consumed by this resource: the exact
	// lookup above already covers the read, and neither the logs nor the export status map
	// to a schema attribute. Wire them up if such outputs are needed.
	if trainingTaskDetail == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TI-ONE training task %s not found, removing from state.", trainingTaskId),
		)

		resp.State.RemoveResource(ctx)
		return
	}
}

// Update is a no-op: no update API covers this resource, so every configurable
// attribute carries a replace modifier and Terraform plans a replacement
// instead of an in-place update. Update is only reached for a no-change plan.
func (r *TioneTrainingTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion: DeleteExport first (when an export task was
// created and recorded), then StopTrainingTask (the codegen JSON delete order).
func (r *TioneTrainingTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := state.Id.ValueString()

	service := NewTioneService(r.Client())

	// An imported resource carries no export id; the export deletion is skipped.
	if !state.ExportId.IsNull() && !state.ExportId.IsUnknown() && state.ExportId.ValueString() != "" {
		deleteExportRequest := tionev20211111.NewDeleteExportRequest()
		deleteExportRequest.ExportId = fwHelper.String(state.ExportId.ValueString())
		deleteExportRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

		if err := service.DeleteExport(ctx, deleteExportRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error deleting TI-ONE training task log export",
				fmt.Sprintf("DeleteExport failed: %v", err),
			)

			return
		}
	}

	stopTrainingTaskRequest := tionev20211111.NewStopTrainingTaskRequest()
	stopTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	stopTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	if err := service.StopTrainingTask(ctx, stopTrainingTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error stopping TI-ONE training task",
			fmt.Sprintf("StopTrainingTask failed: %v", err),
		)

		return
	}
}

// expandTioneTrainingTaskRDMAConfig converts the framework nested object into the SDK RDMAConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskRDMAConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.RDMAConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskRDMAConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.RDMAConfig{
		Enable: fwHelper.BoolPointerFromValue(m.Enable),
	}

	return item
}

// expandTioneTrainingTaskImageSecret converts the framework nested object into the SDK ImageSecret struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskImageSecret(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageSecret {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskImageSecretModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ImageSecret{
		KeyId:    fwHelper.StringPointerFromValue(m.KeyId),
		Username: fwHelper.StringPointerFromValue(m.Username),
		Password: fwHelper.StringPointerFromValue(m.Password),
		SecretId: fwHelper.StringPointerFromValue(m.SecretId),
	}

	return item
}

// expandTioneTrainingTaskImageInfo converts the framework nested object into the SDK ImageInfo struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskImageInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskImageInfoModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ImageInfo{
		ImageType:           fwHelper.StringPointerFromValue(m.ImageType),
		ImageUrl:            fwHelper.StringPointerFromValue(m.ImageUrl),
		RegistryRegion:      fwHelper.StringPointerFromValue(m.RegistryRegion),
		RegistryId:          fwHelper.StringPointerFromValue(m.RegistryId),
		AllowSaveAllContent: fwHelper.BoolPointerFromValue(m.AllowSaveAllContent),
		ImageName:           fwHelper.StringPointerFromValue(m.ImageName),
		SupportDataPipeline: fwHelper.BoolPointerFromValue(m.SupportDataPipeline),
		ImageSecret:         expandTioneTrainingTaskImageSecret(ctx, m.ImageSecret, diags),
	}

	return item
}

// expandTioneTrainingTaskCosPathInfo converts the framework nested object into the SDK CosPathInfo struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskCosPathInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CosPathInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskCosPathInfoModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.CosPathInfo{
		Bucket:      fwHelper.StringPointerFromValue(m.Bucket),
		Region:      fwHelper.StringPointerFromValue(m.Region),
		Paths:       fwHelper.PointersFromList[string](ctx, m.Paths, diags),
		MountParams: fwHelper.StringPointerFromValue(m.MountParams),
	}

	return item
}

// expandTioneTrainingTaskStartCmdInfo converts the framework nested object into the SDK StartCmdInfo struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskStartCmdInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.StartCmdInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskStartCmdInfoModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.StartCmdInfo{
		StartCmd:       fwHelper.StringPointerFromValue(m.StartCmd),
		PsStartCmd:     fwHelper.StringPointerFromValue(m.PsStartCmd),
		WorkerStartCmd: fwHelper.StringPointerFromValue(m.WorkerStartCmd),
	}

	return item
}

// expandTioneTrainingTaskDataSetConfig converts the framework nested object into the SDK DataSetConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskDataSetConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.DataSetConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskDataSetConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.DataSetConfig{
		Id: fwHelper.StringPointerFromValue(m.Id),
	}

	return item
}

// expandTioneTrainingTaskCFSConfig converts the framework nested object into the SDK CFSConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskCFSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskCFSConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.CFSConfig{
		Id:              fwHelper.StringPointerFromValue(m.Id),
		Path:            fwHelper.StringPointerFromValue(m.Path),
		MountType:       fwHelper.StringPointerFromValue(m.MountType),
		Protocol:        fwHelper.StringPointerFromValue(m.Protocol),
		IsPresetStorage: fwHelper.BoolPointerFromValue(m.IsPresetStorage),
	}

	return item
}

// expandTioneTrainingTaskHDFSConfig converts the framework nested object into the SDK HDFSConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskHDFSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HDFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskHDFSConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.HDFSConfig{
		Id:   fwHelper.StringPointerFromValue(m.Id),
		Path: fwHelper.StringPointerFromValue(m.Path),
	}

	return item
}

// expandTioneTrainingTaskGooseFS converts the framework nested object into the SDK GooseFS struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskGooseFS(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskGooseFSModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.GooseFS{
		Id:           fwHelper.StringPointerFromValue(m.Id),
		Type:         fwHelper.StringPointerFromValue(m.Type),
		Path:         fwHelper.StringPointerFromValue(m.Path),
		NameSpace:    fwHelper.StringPointerFromValue(m.NameSpace),
		MountOptions: fwHelper.StringPointerFromValue(m.MountOptions),
		FuseOptions:  fwHelper.StringPointerFromValue(m.FuseOptions),
	}

	return item
}

// expandTioneTrainingTaskCFSTurbo converts the framework nested object into the SDK CFSTurbo struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskCFSTurbo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSTurbo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskCFSTurboModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.CFSTurbo{
		Id:   fwHelper.StringPointerFromValue(m.Id),
		Path: fwHelper.StringPointerFromValue(m.Path),
	}

	return item
}

// expandTioneTrainingTaskLocalDisk converts the framework nested object into the SDK LocalDisk struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskLocalDisk(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LocalDisk {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskLocalDiskModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.LocalDisk{
		InstanceId: fwHelper.StringPointerFromValue(m.InstanceId),
		LocalPath:  fwHelper.StringPointerFromValue(m.LocalPath),
	}

	return item
}

// expandTioneTrainingTaskCBSConfig converts the framework nested object into the SDK CBSConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskCBSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CBSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskCBSConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.CBSConfig{
		VolumeSizeInGB: fwHelper.Int64PointerFromValue(m.VolumeSizeInGb),
	}

	return item
}

// expandTioneTrainingTaskHostPath converts the framework nested object into the SDK HostPath struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskHostPath(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HostPath {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskHostPathModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.HostPath{
		Path: fwHelper.StringPointerFromValue(m.Path),
	}

	return item
}

// expandTioneTrainingTaskPublicDataSourceFS converts the framework nested object into the SDK PublicDataSourceFS struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskPublicDataSourceFS(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.PublicDataSourceFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskPublicDataSourceFSModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.PublicDataSourceFS{
		DataSourceId: fwHelper.StringPointerFromValue(m.DataSourceId),
		SubPath:      fwHelper.StringPointerFromValue(m.SubPath),
	}

	return item
}

// expandTioneTrainingTaskLogConfig converts the framework nested object into the SDK LogConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskLogConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskLogConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.LogConfig{
		LogsetId: fwHelper.StringPointerFromValue(m.LogsetId),
		TopicId:  fwHelper.StringPointerFromValue(m.TopicId),
	}

	return item
}

// expandTioneTrainingTaskResourceReservationConfig converts the framework nested object into the SDK ResourceReservationConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskResourceReservationConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceReservationConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskResourceReservationConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ResourceReservationConfig{
		Enable:                 fwHelper.BoolPointerFromValue(m.Enable),
		ReserveDurationInHours: fwHelper.Uint64PointerFromValue(m.ReserveDurationInHours),
	}

	return item
}

// expandTioneTrainingTaskSchedulePolicy converts the framework nested object into the SDK SchedulePolicy struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskSchedulePolicy(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.SchedulePolicy {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskSchedulePolicyModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.SchedulePolicy{
		PriorityClass:                      fwHelper.StringPointerFromValue(m.PriorityClass),
		BackOffLimit:                       fwHelper.Int64PointerFromValue(m.BackOffLimit),
		CrossResourceGroupScheduling:       fwHelper.BoolPointerFromValue(m.CrossResourceGroupScheduling),
		DisableTaskFailureAsRestartTrigger: fwHelper.BoolPointerFromValue(m.DisableTaskFailureAsRestartTrigger),
		CheckNodeFailureAsRestartTrigger:   fwHelper.BoolPointerFromValue(m.CheckNodeFailureAsRestartTrigger),
		ResourceReservationConfig:          expandTioneTrainingTaskResourceReservationConfig(ctx, m.ResourceReservationConfig, diags),
	}

	return item
}

// expandTioneTrainingTaskEncodedStartCmdInfo converts the framework nested object into the SDK EncodedStartCmdInfo struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskEncodedStartCmdInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.EncodedStartCmdInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskEncodedStartCmdInfoModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.EncodedStartCmdInfo{
		StartCmdInfo: fwHelper.StringPointerFromValue(m.StartCmdInfo),
	}

	return item
}

// expandTioneTrainingTaskSSHConfig converts the framework nested object into the SDK SSHConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskSSHConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.SSHConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskSSHConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.SSHConfig{
		Enable:           fwHelper.BoolPointerFromValue(m.Enable),
		PublicKey:        fwHelper.StringPointerFromValue(m.PublicKey),
		Port:             fwHelper.Int64PointerFromValue(m.Port),
		LoginCommand:     fwHelper.StringPointerFromValue(m.LoginCommand),
		IsAddressChanged: fwHelper.BoolPointerFromValue(m.IsAddressChanged),
	}

	return item
}

// expandTioneTrainingTaskExposePortConfig converts the framework nested object into the SDK ExposePortConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskExposePortConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ExposePortConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskExposePortConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ExposePortConfig{
		Enable:  fwHelper.BoolPointerFromValue(m.Enable),
		VpcId:   fwHelper.StringPointerFromValue(m.VpcId),
		ClbId:   fwHelper.StringPointerFromValue(m.ClbId),
		ClbHost: fwHelper.StringPointerFromValue(m.ClbHost),
	}

	return item
}

// expandTioneTrainingTaskExposeNetworkConfig converts the framework nested object into the SDK ExposeNetworkConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskExposeNetworkConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ExposeNetworkConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskExposeNetworkConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ExposeNetworkConfig{
		SSHConfig:        expandTioneTrainingTaskSSHConfig(ctx, m.SshConfig, diags),
		ExposePortConfig: expandTioneTrainingTaskExposePortConfig(ctx, m.ExposePortConfig, diags),
	}

	return item
}

// expandTioneTrainingTaskTrainToolConfig converts the framework nested object into the SDK TrainToolConfig struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskTrainToolConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.TrainToolConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskTrainToolConfigModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.TrainToolConfig{
		EnableHangMonitor:      fwHelper.BoolPointerFromValue(m.EnableHangMonitor),
		HangMonitorNodes:       fwHelper.PointersFromList[string](ctx, m.HangMonitorNodes, diags),
		LogHangTimeoutInMinute: fwHelper.Uint64PointerFromValue(m.LogHangTimeoutInMinute),
	}

	return item
}

// expandTioneTrainingTaskResourceSupplyAttribute converts the framework nested object into the SDK ResourceSupplyAttribute struct;
// a null/unknown object yields nil ("do not send this field").
func expandTioneTrainingTaskResourceSupplyAttribute(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var m tioneTrainingTaskResourceSupplyAttributeModel
	odiags := object.As(ctx, &m, basetypes.ObjectAsOptions{})
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	item := &tionev20211111.ResourceSupplyAttribute{
		SupplyType:  fwHelper.StringPointerFromValue(m.SupplyType),
		ClusterType: fwHelper.StringPointerFromValue(m.ClusterType),
	}

	return item
}

// expandTioneTrainingTaskResourceConfigInfo converts the framework nested list into the SDK ResourceConfigInfo slice; a null/unknown
// collection yields nil ("do not send this field").
func expandTioneTrainingTaskResourceConfigInfo(ctx context.Context, collection types.List, diags *diag.Diagnostics) []*tionev20211111.ResourceConfigInfo {
	if collection.IsNull() || collection.IsUnknown() {
		return nil
	}

	var models []tioneTrainingTaskResourceConfigInfoModel
	odiags := collection.ElementsAs(ctx, &models, false)
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	items := make([]*tionev20211111.ResourceConfigInfo, 0, len(models))
	for _, m := range models {
		items = append(items, &tionev20211111.ResourceConfigInfo{
			Role:              fwHelper.StringPointerFromValue(m.Role),
			Cpu:               fwHelper.Uint64PointerFromValue(m.Cpu),
			Memory:            fwHelper.Uint64PointerFromValue(m.Memory),
			GpuType:           fwHelper.StringPointerFromValue(m.GpuType),
			Gpu:               fwHelper.Uint64PointerFromValue(m.Gpu),
			InstanceType:      fwHelper.StringPointerFromValue(m.InstanceType),
			InstanceNum:       fwHelper.Uint64PointerFromValue(m.InstanceNum),
			InstanceTypeAlias: fwHelper.StringPointerFromValue(m.InstanceTypeAlias),
			RDMAConfig:        expandTioneTrainingTaskRDMAConfig(ctx, m.RdmaConfig, diags),
		})
	}

	return items
}

// expandTioneTrainingTaskTag converts the framework nested set into the SDK Tag slice; a null/unknown
// collection yields nil ("do not send this field").
func expandTioneTrainingTaskTag(ctx context.Context, collection types.Set, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if collection.IsNull() || collection.IsUnknown() {
		return nil
	}

	var models []tioneTrainingTaskTagModel
	odiags := collection.ElementsAs(ctx, &models, false)
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	items := make([]*tionev20211111.Tag, 0, len(models))
	for _, m := range models {
		items = append(items, &tionev20211111.Tag{
			TagKey:   fwHelper.StringPointerFromValue(m.TagKey),
			TagValue: fwHelper.StringPointerFromValue(m.TagValue),
		})
	}

	return items
}

// expandTioneTrainingTaskDataConfig converts the framework nested list into the SDK DataConfig slice; a null/unknown
// collection yields nil ("do not send this field").
func expandTioneTrainingTaskDataConfig(ctx context.Context, collection types.List, diags *diag.Diagnostics) []*tionev20211111.DataConfig {
	if collection.IsNull() || collection.IsUnknown() {
		return nil
	}

	var models []tioneTrainingTaskDataConfigModel
	odiags := collection.ElementsAs(ctx, &models, false)
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	items := make([]*tionev20211111.DataConfig, 0, len(models))
	for _, m := range models {
		items = append(items, &tionev20211111.DataConfig{
			MappingPath:      fwHelper.StringPointerFromValue(m.MappingPath),
			DataSourceUsage:  fwHelper.StringPointerFromValue(m.DataSourceUsage),
			DataSourceType:   fwHelper.StringPointerFromValue(m.DataSourceType),
			ReadOnly:         fwHelper.BoolPointerFromValue(m.ReadOnly),
			DataSetSource:    expandTioneTrainingTaskDataSetConfig(ctx, m.DataSetSource, diags),
			COSSource:        expandTioneTrainingTaskCosPathInfo(ctx, m.CosSource, diags),
			CFSSource:        expandTioneTrainingTaskCFSConfig(ctx, m.CfsSource, diags),
			HDFSSource:       expandTioneTrainingTaskHDFSConfig(ctx, m.HdfsSource, diags),
			GooseFSSource:    expandTioneTrainingTaskGooseFS(ctx, m.GoosefsSource, diags),
			CFSTurboSource:   expandTioneTrainingTaskCFSTurbo(ctx, m.CfsTurboSource, diags),
			LocalDiskSource:  expandTioneTrainingTaskLocalDisk(ctx, m.LocalDiskSource, diags),
			CBSSource:        expandTioneTrainingTaskCBSConfig(ctx, m.CbsSource, diags),
			HostPathSource:   expandTioneTrainingTaskHostPath(ctx, m.HostPathSource, diags),
			PublicDataSource: expandTioneTrainingTaskPublicDataSourceFS(ctx, m.PublicDataSource, diags),
		})
	}

	return items
}

// expandTioneTrainingTaskCodeRepoConfig converts the framework nested list into the SDK CodeRepoConfig slice; a null/unknown
// collection yields nil ("do not send this field").
func expandTioneTrainingTaskCodeRepoConfig(ctx context.Context, collection types.List, diags *diag.Diagnostics) []*tionev20211111.CodeRepoConfig {
	if collection.IsNull() || collection.IsUnknown() {
		return nil
	}

	var models []tioneTrainingTaskCodeRepoConfigModel
	odiags := collection.ElementsAs(ctx, &models, false)
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	items := make([]*tionev20211111.CodeRepoConfig, 0, len(models))
	for _, m := range models {
		items = append(items, &tionev20211111.CodeRepoConfig{
			Id:         fwHelper.StringPointerFromValue(m.Id),
			TargetPath: fwHelper.StringPointerFromValue(m.TargetPath),
		})
	}

	return items
}

// expandTioneTrainingTaskEnvVar converts the framework nested list into the SDK EnvVar slice; a null/unknown
// collection yields nil ("do not send this field").
func expandTioneTrainingTaskEnvVar(ctx context.Context, collection types.List, diags *diag.Diagnostics) []*tionev20211111.EnvVar {
	if collection.IsNull() || collection.IsUnknown() {
		return nil
	}

	var models []tioneTrainingTaskEnvVarModel
	odiags := collection.ElementsAs(ctx, &models, false)
	diags.Append(odiags...)
	if odiags.HasError() {
		return nil
	}

	items := make([]*tionev20211111.EnvVar, 0, len(models))
	for _, m := range models {
		items = append(items, &tionev20211111.EnvVar{
			Name:      fwHelper.StringPointerFromValue(m.Name),
			Value:     fwHelper.StringPointerFromValue(m.Value),
			IsPrivate: fwHelper.BoolPointerFromValue(m.IsPrivate),
		})
	}

	return items
}
