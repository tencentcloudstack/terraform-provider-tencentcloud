package tione

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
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

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &TioneTrainingTaskResource{}
	_ resource.ResourceWithImportState = &TioneTrainingTaskResource{}
	_ resource.ResourceWithModifyPlan  = &TioneTrainingTaskResource{}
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
	// The state id is the single training task Id returned by
	// CreateTrainingTask, so the import id passes straight into state "id".
	fw.WithImportByID
}

// TioneTrainingTaskResourceModel maps every top-level schema attribute; each
// one appears exactly once. Nested object shapes are carried as types.Object
// / types.Set and converted through the TioneTrainingTask*Model structs.
type TioneTrainingTaskResourceModel struct {
	Id       types.String           `tfsdk:"id"`
	Timeouts resourcetimeouts.Value `tfsdk:"timeouts"`
	// User-facing attributes, mechanical snake_case conversions of the
	// CreateTrainingTask request field keys.
	Name                   types.String `tfsdk:"name"`
	ChargeType             types.String `tfsdk:"charge_type"`
	ResourceConfigInfos    types.Set    `tfsdk:"resource_config_infos"`
	TiProjectId            types.String `tfsdk:"ti_project_id"`
	FrameworkName          types.String `tfsdk:"framework_name"`
	FrameworkVersion       types.String `tfsdk:"framework_version"`
	FrameworkEnvironment   types.String `tfsdk:"framework_environment"`
	ResourceGroupId        types.String `tfsdk:"resource_group_id"`
	Tags                   types.Set    `tfsdk:"tags"`
	ImageInfo              types.Object `tfsdk:"image_info"`
	CodePackagePath        types.Object `tfsdk:"code_package_path"`
	StartCmdInfo           types.Object `tfsdk:"start_cmd_info"`
	TrainingMode           types.String `tfsdk:"training_mode"`
	DataConfigs            types.Set    `tfsdk:"data_configs"`
	VpcId                  types.String `tfsdk:"vpc_id"`
	SubnetId               types.String `tfsdk:"subnet_id"`
	Output                 types.Object `tfsdk:"output"`
	LogConfig              types.Object `tfsdk:"log_config"`
	TuningParameters       types.String `tfsdk:"tuning_parameters"`
	LogEnable              types.Bool   `tfsdk:"log_enable"`
	Remark                 types.String `tfsdk:"remark"`
	DataSource             types.String `tfsdk:"data_source"`
	CallbackUrl            types.String `tfsdk:"callback_url"`
	SchedulePolicy         types.Object `tfsdk:"schedule_policy"`
	EncodedStartCmdInfo    types.Object `tfsdk:"encoded_start_cmd_info"`
	CodeRepos              types.Set    `tfsdk:"code_repos"`
	ExposeNetworkConfig    types.Object `tfsdk:"expose_network_config"`
	Envs                   types.Set    `tfsdk:"envs"`
	TrainToolConfig        types.Object `tfsdk:"train_tool_config"`
	ResourceSupplyAttrType types.Object `tfsdk:"resource_supply_attribute"`
	Queues                 types.Set    `tfsdk:"queues"`
}

// TioneTrainingTaskResourceConfigInfoModel maps one entry of the
// resource_config_infos set attribute.
type TioneTrainingTaskResourceConfigInfoModel struct {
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

// TioneTrainingTaskRdmaConfigModel maps the rdma_config object attribute.
type TioneTrainingTaskRdmaConfigModel struct {
	Enable types.Bool `tfsdk:"enable"`
}

// TioneTrainingTaskTagModel maps one entry of the tags set attribute.
type TioneTrainingTaskTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TioneTrainingTaskImageInfoModel maps the image_info object attribute.
type TioneTrainingTaskImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
	ImageId             types.String `tfsdk:"image_id"`
}

// TioneTrainingTaskImageSecretModel maps the image_secret object attribute.
type TioneTrainingTaskImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// TioneTrainingTaskCosPathInfoModel maps the code_package_path / output /
// data_configs[].cos_source object attributes (the SDK CosPathInfo shape).
type TioneTrainingTaskCosPathInfoModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.List   `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// TioneTrainingTaskStartCmdInfoModel maps the start_cmd_info object
// attribute.
type TioneTrainingTaskStartCmdInfoModel struct {
	StartCmd       types.String `tfsdk:"start_cmd"`
	PsStartCmd     types.String `tfsdk:"ps_start_cmd"`
	WorkerStartCmd types.String `tfsdk:"worker_start_cmd"`
}

// TioneTrainingTaskDataConfigModel maps one entry of the data_configs set
// attribute.
type TioneTrainingTaskDataConfigModel struct {
	MappingPath             types.String `tfsdk:"mapping_path"`
	DataSourceUsage         types.String `tfsdk:"data_source_usage"`
	DataSourceType          types.String `tfsdk:"data_source_type"`
	DataSetSource           types.Object `tfsdk:"data_set_source"`
	CosSource               types.Object `tfsdk:"cos_source"`
	CfsSource               types.Object `tfsdk:"cfs_source"`
	HdfsSource              types.Object `tfsdk:"hdfs_source"`
	GooseFsSource           types.Object `tfsdk:"goose_fs_source"`
	CfsTurboSource          types.Object `tfsdk:"cfs_turbo_source"`
	LocalDiskSource         types.Object `tfsdk:"local_disk_source"`
	CbsSource               types.Object `tfsdk:"cbs_source"`
	HostPathSource          types.Object `tfsdk:"host_path_source"`
	PublicDataSource        types.Object `tfsdk:"public_data_source"`
	PreloadFileSource       types.Object `tfsdk:"preload_file_source"`
	GooseFSxClientClusterId types.String `tfsdk:"goosefsx_client_cluster_id"`
	ReadOnly                types.Bool   `tfsdk:"read_only"`
}

// TioneTrainingTaskDataSetSourceModel maps the data_set_source object.
type TioneTrainingTaskDataSetSourceModel struct {
	Id types.String `tfsdk:"id"`
}

// TioneTrainingTaskCFSSourceModel maps the cfs_source object.
type TioneTrainingTaskCFSSourceModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// TioneTrainingTaskHDFSSourceModel maps the hdfs_source object.
type TioneTrainingTaskHDFSSourceModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// TioneTrainingTaskGooseFSSourceModel maps the goose_fs_source object.
type TioneTrainingTaskGooseFSSourceModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// TioneTrainingTaskCFSTurboSourceModel maps the cfs_turbo_source object.
type TioneTrainingTaskCFSTurboSourceModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// TioneTrainingTaskLocalDiskSourceModel maps the local_disk_source object.
type TioneTrainingTaskLocalDiskSourceModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	LocalPath  types.String `tfsdk:"local_path"`
}

// TioneTrainingTaskCBSSourceModel maps the cbs_source object.
type TioneTrainingTaskCBSSourceModel struct {
	VolumeSizeInGB types.Int64 `tfsdk:"volume_size_in_gb"`
}

// TioneTrainingTaskHostPathSourceModel maps the host_path_source object.
type TioneTrainingTaskHostPathSourceModel struct {
	Path types.String `tfsdk:"path"`
}

// TioneTrainingTaskPublicDataSourceModel maps the public_data_source object.
type TioneTrainingTaskPublicDataSourceModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

// TioneTrainingTaskPreloadFileSourceModel maps the preload_file_source
// object of one data_configs entry.
type TioneTrainingTaskPreloadFileSourceModel struct {
	FileId          types.String `tfsdk:"file_id"`
	PreloadFileType types.String `tfsdk:"preload_file_type"`
}

// TioneTrainingTaskLogConfigModel maps the log_config object attribute.
type TioneTrainingTaskLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

// TioneTrainingTaskSchedulePolicyModel maps the schedule_policy object
// attribute.
type TioneTrainingTaskSchedulePolicyModel struct {
	PriorityClass                      types.String `tfsdk:"priority_class"`
	BackOffLimit                       types.Int64  `tfsdk:"back_off_limit"`
	CrossResourceGroupScheduling       types.Bool   `tfsdk:"cross_resource_group_scheduling"`
	DisableTaskFailureAsRestartTrigger types.Bool   `tfsdk:"disable_task_failure_as_restart_trigger"`
	CheckNodeFailureAsRestartTrigger   types.Bool   `tfsdk:"check_node_failure_as_restart_trigger"`
	ResourceReservationConfig          types.Object `tfsdk:"resource_reservation_config"`
}

// TioneTrainingTaskResourceReservationConfigModel maps the
// resource_reservation_config object.
type TioneTrainingTaskResourceReservationConfigModel struct {
	Enable                 types.Bool  `tfsdk:"enable"`
	ReserveDurationInHours types.Int64 `tfsdk:"reserve_duration_in_hours"`
}

// TioneTrainingTaskEncodedStartCmdInfoModel maps the encoded_start_cmd_info
// object attribute.
type TioneTrainingTaskEncodedStartCmdInfoModel struct {
	StartCmdInfo types.String `tfsdk:"start_cmd_info"`
}

// TioneTrainingTaskCodeRepoModel maps one entry of the code_repos set
// attribute.
type TioneTrainingTaskCodeRepoModel struct {
	Id         types.String `tfsdk:"id"`
	TargetPath types.String `tfsdk:"target_path"`
}

// TioneTrainingTaskExposeNetworkConfigModel maps the expose_network_config
// object attribute.
type TioneTrainingTaskExposeNetworkConfigModel struct {
	SSHConfig        types.Object `tfsdk:"ssh_config"`
	ExposePortConfig types.Object `tfsdk:"expose_port_config"`
}

// TioneTrainingTaskSSHConfigModel maps the ssh_config object.
type TioneTrainingTaskSSHConfigModel struct {
	Enable                    types.Bool   `tfsdk:"enable"`
	PublicKey                 types.String `tfsdk:"public_key"`
	Port                      types.Int64  `tfsdk:"port"`
	LoginCommand              types.String `tfsdk:"login_command"`
	IsAddressChanged          types.Bool   `tfsdk:"is_address_changed"`
	PodSSHInfo                types.Object `tfsdk:"pod_ssh_info"`
	UserCredentialIdList      types.List   `tfsdk:"user_credential_id_list"`
	DisableSharedPublicAccess types.Bool   `tfsdk:"disable_shared_public_access"`
}

// TioneTrainingTaskPodSSHInfoModel maps the pod_ssh_info object.
type TioneTrainingTaskPodSSHInfoModel struct {
	Host         types.String `tfsdk:"host"`
	Port         types.Int64  `tfsdk:"port"`
	LoginCommand types.String `tfsdk:"login_command"`
}

// TioneTrainingTaskExposePortConfigModel maps the expose_port_config object.
type TioneTrainingTaskExposePortConfigModel struct {
	Enable       types.Bool   `tfsdk:"enable"`
	VpcId        types.String `tfsdk:"vpc_id"`
	ClbId        types.String `tfsdk:"clb_id"`
	ClbHost      types.String `tfsdk:"clb_host"`
	PortElements types.Set    `tfsdk:"port_elements"`
}

// TioneTrainingTaskPortElementModel maps one entry of the port_elements set
// attribute.
type TioneTrainingTaskPortElementModel struct {
	Name              types.String `tfsdk:"name"`
	ServiceListenPort types.Int64  `tfsdk:"service_listen_port"`
	PublicVisitPort   types.Int64  `tfsdk:"public_visit_port"`
	BindStatus        types.String `tfsdk:"bind_status"`
	Protocol          types.String `tfsdk:"protocol"`
	UnbindClb         types.Bool   `tfsdk:"unbind_clb"`
}

// TioneTrainingTaskEnvModel maps one entry of the envs set attribute.
type TioneTrainingTaskEnvModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

// TioneTrainingTaskTrainToolConfigModel maps the train_tool_config object
// attribute.
type TioneTrainingTaskTrainToolConfigModel struct {
	EnableHangMonitor      types.Bool  `tfsdk:"enable_hang_monitor"`
	HangMonitorNodes       types.List  `tfsdk:"hang_monitor_nodes"`
	LogHangTimeoutInMinute types.Int64 `tfsdk:"log_hang_timeout_in_minute"`
	EnableProfiling        types.Bool  `tfsdk:"enable_profiling"`
}

// TioneTrainingTaskResourceSupplyAttributeModel maps the
// resource_supply_attribute object attribute.
type TioneTrainingTaskResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

// TioneTrainingTaskRdmaConfigAttrTypes returns the attribute types of the
// rdma_config object. Shared by every conversion so the schema-facing shape
// never drifts, and exported so the external test package can build the same
// object value.
func TioneTrainingTaskRdmaConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable": types.BoolType,
	}
}

// TioneTrainingTaskResourceConfigInfoAttrTypes returns the attribute types
// of one resource_config_infos entry.
func TioneTrainingTaskResourceConfigInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"role":                types.StringType,
		"cpu":                 types.Int64Type,
		"memory":              types.Int64Type,
		"gpu_type":            types.StringType,
		"gpu":                 types.Int64Type,
		"instance_type":       types.StringType,
		"instance_num":        types.Int64Type,
		"instance_type_alias": types.StringType,
		"rdma_config":         types.ObjectType{AttrTypes: TioneTrainingTaskRdmaConfigAttrTypes()},
	}
}

// TioneTrainingTaskTagAttrTypes returns the attribute types of one tags
// entry.
func TioneTrainingTaskTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// TioneTrainingTaskImageSecretAttrTypes returns the attribute types of the
// image_secret object.
func TioneTrainingTaskImageSecretAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key_id":    types.StringType,
		"username":  types.StringType,
		"password":  types.StringType,
		"secret_id": types.StringType,
	}
}

// TioneTrainingTaskImageInfoAttrTypes returns the attribute types of the
// image_info object.
func TioneTrainingTaskImageInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"image_type":             types.StringType,
		"image_url":              types.StringType,
		"registry_region":        types.StringType,
		"registry_id":            types.StringType,
		"allow_save_all_content": types.BoolType,
		"image_name":             types.StringType,
		"support_data_pipeline":  types.BoolType,
		"image_secret":           types.ObjectType{AttrTypes: TioneTrainingTaskImageSecretAttrTypes()},
		"image_id":               types.StringType,
	}
}

// TioneTrainingTaskPreloadFileSourceAttrTypes returns the attribute types of
// the preload_file_source object.
func TioneTrainingTaskPreloadFileSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"file_id":           types.StringType,
		"preload_file_type": types.StringType,
	}
}

// TioneTrainingTaskCosPathInfoAttrTypes returns the attribute types of the
// code_package_path / output / cos_source objects (SDK CosPathInfo shape).
func TioneTrainingTaskCosPathInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"bucket":       types.StringType,
		"region":       types.StringType,
		"paths":        types.ListType{ElemType: types.StringType},
		"mount_params": types.StringType,
	}
}

// TioneTrainingTaskStartCmdInfoAttrTypes returns the attribute types of the
// start_cmd_info object.
func TioneTrainingTaskStartCmdInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_cmd":        types.StringType,
		"ps_start_cmd":     types.StringType,
		"worker_start_cmd": types.StringType,
	}
}

// TioneTrainingTaskDataSetSourceAttrTypes returns the attribute types of the
// data_set_source object.
func TioneTrainingTaskDataSetSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id": types.StringType,
	}
}

// TioneTrainingTaskCFSSourceAttrTypes returns the attribute types of the
// cfs_source object.
func TioneTrainingTaskCFSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                types.StringType,
		"path":              types.StringType,
		"mount_type":        types.StringType,
		"protocol":          types.StringType,
		"is_preset_storage": types.BoolType,
	}
}

// TioneTrainingTaskHDFSSourceAttrTypes returns the attribute types of the
// hdfs_source object.
func TioneTrainingTaskHDFSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// TioneTrainingTaskGooseFSSourceAttrTypes returns the attribute types of the
// goose_fs_source object.
func TioneTrainingTaskGooseFSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":            types.StringType,
		"type":          types.StringType,
		"path":          types.StringType,
		"name_space":    types.StringType,
		"mount_options": types.StringType,
		"fuse_options":  types.StringType,
	}
}

// TioneTrainingTaskCFSTurboSourceAttrTypes returns the attribute types of
// the cfs_turbo_source object.
func TioneTrainingTaskCFSTurboSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// TioneTrainingTaskLocalDiskSourceAttrTypes returns the attribute types of
// the local_disk_source object.
func TioneTrainingTaskLocalDiskSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"instance_id": types.StringType,
		"local_path":  types.StringType,
	}
}

// TioneTrainingTaskCBSSourceAttrTypes returns the attribute types of the
// cbs_source object.
func TioneTrainingTaskCBSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"volume_size_in_gb": types.Int64Type,
	}
}

// TioneTrainingTaskHostPathSourceAttrTypes returns the attribute types of
// the host_path_source object.
func TioneTrainingTaskHostPathSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"path": types.StringType,
	}
}

// TioneTrainingTaskPublicDataSourceAttrTypes returns the attribute types of
// the public_data_source object.
func TioneTrainingTaskPublicDataSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"data_source_id": types.StringType,
		"sub_path":       types.StringType,
	}
}

// TioneTrainingTaskDataConfigAttrTypes returns the attribute types of one
// data_configs entry.
func TioneTrainingTaskDataConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mapping_path":               types.StringType,
		"data_source_usage":          types.StringType,
		"data_source_type":           types.StringType,
		"data_set_source":            types.ObjectType{AttrTypes: TioneTrainingTaskDataSetSourceAttrTypes()},
		"cos_source":                 types.ObjectType{AttrTypes: TioneTrainingTaskCosPathInfoAttrTypes()},
		"cfs_source":                 types.ObjectType{AttrTypes: TioneTrainingTaskCFSSourceAttrTypes()},
		"hdfs_source":                types.ObjectType{AttrTypes: TioneTrainingTaskHDFSSourceAttrTypes()},
		"goose_fs_source":            types.ObjectType{AttrTypes: TioneTrainingTaskGooseFSSourceAttrTypes()},
		"cfs_turbo_source":           types.ObjectType{AttrTypes: TioneTrainingTaskCFSTurboSourceAttrTypes()},
		"local_disk_source":          types.ObjectType{AttrTypes: TioneTrainingTaskLocalDiskSourceAttrTypes()},
		"cbs_source":                 types.ObjectType{AttrTypes: TioneTrainingTaskCBSSourceAttrTypes()},
		"host_path_source":           types.ObjectType{AttrTypes: TioneTrainingTaskHostPathSourceAttrTypes()},
		"public_data_source":         types.ObjectType{AttrTypes: TioneTrainingTaskPublicDataSourceAttrTypes()},
		"preload_file_source":        types.ObjectType{AttrTypes: TioneTrainingTaskPreloadFileSourceAttrTypes()},
		"goosefsx_client_cluster_id": types.StringType,
		"read_only":                  types.BoolType,
	}
}

// TioneTrainingTaskLogConfigAttrTypes returns the attribute types of the
// log_config object.
func TioneTrainingTaskLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"logset_id": types.StringType,
		"topic_id":  types.StringType,
	}
}

// TioneTrainingTaskResourceReservationConfigAttrTypes returns the attribute
// types of the resource_reservation_config object.
func TioneTrainingTaskResourceReservationConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":                    types.BoolType,
		"reserve_duration_in_hours": types.Int64Type,
	}
}

// TioneTrainingTaskSchedulePolicyAttrTypes returns the attribute types of
// the schedule_policy object.
func TioneTrainingTaskSchedulePolicyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"priority_class":                          types.StringType,
		"back_off_limit":                          types.Int64Type,
		"cross_resource_group_scheduling":         types.BoolType,
		"disable_task_failure_as_restart_trigger": types.BoolType,
		"check_node_failure_as_restart_trigger":   types.BoolType,
		"resource_reservation_config":             types.ObjectType{AttrTypes: TioneTrainingTaskResourceReservationConfigAttrTypes()},
	}
}

// TioneTrainingTaskEncodedStartCmdInfoAttrTypes returns the attribute types
// of the encoded_start_cmd_info object.
func TioneTrainingTaskEncodedStartCmdInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_cmd_info": types.StringType,
	}
}

// TioneTrainingTaskCodeRepoAttrTypes returns the attribute types of one
// code_repos entry.
func TioneTrainingTaskCodeRepoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":          types.StringType,
		"target_path": types.StringType,
	}
}

// TioneTrainingTaskPodSSHInfoAttrTypes returns the attribute types of the
// pod_ssh_info object.
func TioneTrainingTaskPodSSHInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host":          types.StringType,
		"port":          types.Int64Type,
		"login_command": types.StringType,
	}
}

// TioneTrainingTaskSSHConfigAttrTypes returns the attribute types of the
// ssh_config object.
func TioneTrainingTaskSSHConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":                       types.BoolType,
		"public_key":                   types.StringType,
		"port":                         types.Int64Type,
		"login_command":                types.StringType,
		"is_address_changed":           types.BoolType,
		"pod_ssh_info":                 types.ObjectType{AttrTypes: TioneTrainingTaskPodSSHInfoAttrTypes()},
		"user_credential_id_list":      types.ListType{ElemType: types.StringType},
		"disable_shared_public_access": types.BoolType,
	}
}

// TioneTrainingTaskPortElementAttrTypes returns the attribute types of one
// port_elements entry.
func TioneTrainingTaskPortElementAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":                types.StringType,
		"service_listen_port": types.Int64Type,
		"public_visit_port":   types.Int64Type,
		"bind_status":         types.StringType,
		"protocol":            types.StringType,
		"unbind_clb":          types.BoolType,
	}
}

// TioneTrainingTaskExposePortConfigAttrTypes returns the attribute types of
// the expose_port_config object.
func TioneTrainingTaskExposePortConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":        types.BoolType,
		"vpc_id":        types.StringType,
		"clb_id":        types.StringType,
		"clb_host":      types.StringType,
		"port_elements": types.SetType{ElemType: types.ObjectType{AttrTypes: TioneTrainingTaskPortElementAttrTypes()}},
	}
}

// TioneTrainingTaskExposeNetworkConfigAttrTypes returns the attribute types
// of the expose_network_config object.
func TioneTrainingTaskExposeNetworkConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"ssh_config":         types.ObjectType{AttrTypes: TioneTrainingTaskSSHConfigAttrTypes()},
		"expose_port_config": types.ObjectType{AttrTypes: TioneTrainingTaskExposePortConfigAttrTypes()},
	}
}

// TioneTrainingTaskEnvAttrTypes returns the attribute types of one envs
// entry.
func TioneTrainingTaskEnvAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":       types.StringType,
		"value":      types.StringType,
		"is_private": types.BoolType,
	}
}

// TioneTrainingTaskTrainToolConfigAttrTypes returns the attribute types of
// the train_tool_config object.
func TioneTrainingTaskTrainToolConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable_hang_monitor":        types.BoolType,
		"hang_monitor_nodes":         types.ListType{ElemType: types.StringType},
		"log_hang_timeout_in_minute": types.Int64Type,
		"enable_profiling":           types.BoolType,
	}
}

// TioneTrainingTaskResourceSupplyAttributeAttrTypes returns the attribute
// types of the resource_supply_attribute object.
func TioneTrainingTaskResourceSupplyAttributeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"supply_type":  types.StringType,
		"cluster_type": types.StringType,
	}
}

// Metadata reports the Terraform type name; it must equal the registry key
// character-for-character (registry_test.go enforces this at CI time).
func (r *TioneTrainingTaskResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_training_task"
}

// Schema declares the CreateTrainingTask write API input parameters. The
// cloud has no update API for a training task, so every configurable
// attribute carries a replace modifier chosen by flags (conventions section
// 2 rule 9): Required / plain Optional -> RequiresReplace(). Read never
// refreshes these attributes (their state stays the user-configured value),
// so no plan noise can trigger a perpetual replacement.
func (r *TioneTrainingTaskResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE training task. " +
			"Creation polls DescribeTrainingTask until the task reaches a running or terminal state; " +
			"the cloud has no update API, so every configuration change replaces the task; " +
			"destroy calls DeleteTrainingTask.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Training task ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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
			"resource_config_infos": schema.SetNestedAttribute{
				Required:    true,
				Description: "Resource configuration. Specify the CVM instance specification ID and number of nodes. The API for querying the CVM instance specification ID is DescribeBillingSpecsPrice. For example, [{\"Role\":\"WORKER\", \"InstanceType\": \"TI.S.MEDIUM.POST\", \"InstanceNum\": 1}].",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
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
							Attributes: map[string]schema.Attribute{
								"enable": schema.BoolAttribute{
									Optional:    true,
									Description: "Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
								},
							},
						},
					},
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
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
			"image_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Custom image information.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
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
						Description: "Image repository username and password information, which is required only when ImageType is CUSTOM (third-party image).",
						Attributes: map[string]schema.Attribute{
							"key_id": schema.StringAttribute{
								Optional:    true,
								Description: "KMS public key ID used to encrypt the password.",
							},
							"username": schema.StringAttribute{
								Optional:    true,
								Description: "Username.",
							},
							"password": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Password, base64-encoded. When keyId is not empty, the password is encrypted.",
							},
							"secret_id": schema.StringAttribute{
								Optional:    true,
								Description: "User credential ID.",
							},
						},
					},
					"image_id": schema.StringAttribute{
						Optional:    true,
						Description: "Image ID.Note: This field may return null, indicating that no valid values can be obtained.",
					},
				},
			},
			"code_package_path": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "COS code package path.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"bucket": schema.StringAttribute{
						Required:    true,
						Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"region": schema.StringAttribute{
						Required:    true,
						Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"paths": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"mount_params": schema.StringAttribute{
						Optional:    true,
						Description: "Custom COSFS mount parameters, used to override the default cosfs2 configuration.",
					},
				},
			},
			"start_cmd_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Task startup command. Specify this parameter based on the task training mode. If the configuration fails due to special characters, use the EncodedStartCmdInfo parameter instead.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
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
				},
			},
			"training_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Training mode, which can be queried via the DescribeTrainingFrameworks API. For example, PS_WORKER, DDP, MPI, and HOROVOD.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"data_configs": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Data configurations. This parameter depends on the DataSource field. The maximum number of configurations is 10.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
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
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Required:    true,
									Description: "Data set ID.",
								},
							},
						},
						"cos_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Data from COS. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"bucket": schema.StringAttribute{
									Required:    true,
									Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"region": schema.StringAttribute{
									Required:    true,
									Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"paths": schema.ListAttribute{
									Optional:    true,
									ElementType: types.StringType,
									Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"mount_params": schema.StringAttribute{
									Optional:    true,
									Description: "Custom COSFS mount parameters, used to override the default cosfs2 configuration.",
								},
							},
						},
						"cfs_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Data from CFS. Note: This field may return null, indicating that no valid values can be obtained.",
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
							},
						},
						"hdfs_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Required:    true,
									Description: "Cluster instance ID, such as emr-xxxxxxxx.",
								},
								"path": schema.StringAttribute{
									Required:    true,
									Description: "Path.",
								},
							},
						},
						"goose_fs_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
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
									Description: "Client mount parameters, comma-separated parameter names.",
								},
								"fuse_options": schema.StringAttribute{
									Optional:    true,
									Description: "GooseFS FUSE supports custom configuration; the input format is parameter names separated by spaces.",
								},
							},
						},
						"cfs_turbo_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Optional:    true,
									Description: "CFSTurbo instance ID. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"path": schema.StringAttribute{
									Optional:    true,
									Description: "CFSTurbo path. Note: This field may return null, indicating that no valid values can be obtained.",
								},
							},
						},
						"local_disk_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"instance_id": schema.StringAttribute{
									Required:    true,
									Description: "Node ID. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"local_path": schema.StringAttribute{
									Optional:    true,
									Description: "Local path. Note: This field may return null, indicating that no valid values can be obtained.",
								},
							},
						},
						"cbs_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "CBS configuration information. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"volume_size_in_gb": schema.Int64Attribute{
									Required:    true,
									Description: "Storage size. Note: This field may return null, indicating that no valid values can be obtained.",
								},
							},
						},
						"host_path_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Host path information.",
							Attributes: map[string]schema.Attribute{
								"path": schema.StringAttribute{
									Optional:    true,
									Description: "Host path to be mounted.",
								},
							},
						},
						"public_data_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Public cloud data source.",
							Attributes: map[string]schema.Attribute{
								"data_source_id": schema.StringAttribute{
									Optional:    true,
									Description: "Data source ID.",
								},
								"sub_path": schema.StringAttribute{
									Optional:    true,
									Description: "Relative subpath to the data source.",
								},
							},
						},
						"preload_file_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "Preload file.",
							Attributes: map[string]schema.Attribute{
								"file_id": schema.StringAttribute{
									Optional:    true,
									Description: "File cache ID.",
								},
								"preload_file_type": schema.StringAttribute{
									Optional:    true,
									Description: "Preload file type.",
								},
							},
						},
						"goosefsx_client_cluster_id": schema.StringAttribute{
							Optional:    true,
							Description: "goosefsx client ID.",
						},
						"read_only": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether the storage is read-only.",
						},
					},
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
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"bucket": schema.StringAttribute{
						Required:    true,
						Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"region": schema.StringAttribute{
						Required:    true,
						Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"paths": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"mount_params": schema.StringAttribute{
						Optional:    true,
						Description: "Custom COSFS mount parameters, used to override the default cosfs2 configuration.",
					},
				},
			},
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "CLS logging configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"logset_id": schema.StringAttribute{
						Required:    true,
						Description: "Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"topic_id": schema.StringAttribute{
						Required:    true,
						Description: "Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.",
					},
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
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"priority_class": schema.StringAttribute{
						Optional:    true,
						Description: "Task priority. Valid values: p0~p9, where p0 is the highest and p9 is the lowest. Note: this field may return null, indicating that no valid values can be obtained.",
					},
					"back_off_limit": schema.Int64Attribute{
						Optional:    true,
						Description: "Number of abnormal restarts. Value range: [0, 100]. Note: this field may return null, indicating that no valid values can be obtained.",
					},
					"cross_resource_group_scheduling": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to support cross-resource-group scheduling. Default value: false. When enabled, the task scheduling policy carries the cross-resource-group scheduling flag.",
					},
					"disable_task_failure_as_restart_trigger": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to disable task failure as a restart trigger. Default value: false. true means task-failure-triggered restart is disabled; false means enabled (default: the task restarts on failure). Setting this field alone to true does not disable the restart; the task still restarts on failure. Only when both this field and CheckNodeFailureAsRestartTrigger are true does the trigger change to node failure (see that field for the rule).",
					},
					"check_node_failure_as_restart_trigger": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable node failure as a restart trigger. Default value: false. true means node-failure triggering is enabled; false means disabled (default). Effective condition: it must be true together with DisableTaskFailureAsRestartTrigger. Behavior once effective: on task failure the node failure is confirmed first, and the task restarts only after the confirmation; if the confirmation times out, no restart happens. When not both true (including this field alone being true), the task restarts on failure.",
					},
					"resource_reservation_config": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Resource reservation configuration for restarts.",
						Attributes: map[string]schema.Attribute{
							// desc-override: the IACP intl-en candidate
							// for this path carries a mismatched
							// description (RDMA/SSH); translated from
							// the official Chinese Document instead.
							"enable": schema.BoolAttribute{
								Required:    true,
								Description: "Whether to enable reserving resources on restart. Default value: false. When enabled, the nodes occupied by the original task are reserved for the new task on automatic restart, for the duration specified by ReserveDurationInHours; the reservation is released automatically once the new task starts scheduling.",
							},
							"reserve_duration_in_hours": schema.Int64Attribute{
								Optional:    true,
								Description: "Retention duration of the reserved resources. Value range: [1, 9999]. Unit: hours. Effective only when Enable is true; when Enable is true, this value must be greater than 0.",
							},
						},
					},
				},
			},
			"encoded_start_cmd_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Encoded task startup command. If StartCmdInfo is also configured, only this parameter takes effect.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"start_cmd_info": schema.StringAttribute{
						Optional:    true,
						Description: "Startup command of the task, which is input in base64 format. Note that the complete input of {\"StartCmd\":\"\",\"PsStartCmd\":\"\",\"WorkerStartCmd\":\"\"} is required for conversion.",
					},
				},
			},
			"code_repos": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Code repository configuration.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Required:    true,
							Description: "Code repository ID.",
						},
						"target_path": schema.StringAttribute{
							Required:    true,
							Description: "Target address for the code repository download.",
						},
					},
				},
			},
			"expose_network_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Network exposure configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"ssh_config": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "SSH configuration.",
						Attributes: map[string]schema.Attribute{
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
							"pod_ssh_info": schema.SingleNestedAttribute{
								Optional:    true,
								Description: "Pod access information. Note: This field may return null, indicating that no valid values can be obtained.",
								Attributes: map[string]schema.Attribute{
									"host": schema.StringAttribute{
										Optional:    true,
										Description: "IP address of the Pod.",
									},
									"port": schema.Int64Attribute{
										Optional:    true,
										Description: "SSH port of the Pod.",
									},
									"login_command": schema.StringAttribute{
										Optional:    true,
										Description: "SSH access command.",
									},
								},
							},
							"user_credential_id_list": schema.ListAttribute{
								Optional:    true,
								ElementType: types.StringType,
								Description: "List of SSH credentials.",
							},
							"disable_shared_public_access": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to disable SSH shared public network access. It takes effect only when SSHConfig.Enable=true. false or unset means the shared public network entrance is used; true means only the task SSH is enabled without applying for a shared public network entrance. Default value: false.",
							},
						},
					},
					"expose_port_config": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Configuration for exposing container ports to the public network.",
						Attributes: map[string]schema.Attribute{
							"enable": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to enable exposing container service ports. Note: this field may return null, indicating that no valid values can be obtained.",
							},
							"vpc_id": schema.StringAttribute{
								Optional:    true,
								Description: "VPC Id.",
							},
							"clb_id": schema.StringAttribute{
								Optional:    true,
								Description: "CLB id.",
							},
							"clb_host": schema.StringAttribute{
								Optional:    true,
								Description: "CLB domain.",
							},
							"port_elements": schema.SetNestedAttribute{
								Optional:    true,
								Description: "Single exposed port information.Note: This field may return null, indicating that no valid values can be obtained.",
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"name": schema.StringAttribute{
											Optional:    true,
											Description: "Any string that meets the conditions.Note: This field may return null, indicating that no valid values can be obtained.",
										},
										"service_listen_port": schema.Int64Attribute{
											Optional:    true,
											Description: "Container service listening port.Note: This field may return null, indicating that no valid values can be obtained.",
										},
										"public_visit_port": schema.Int64Attribute{
											Optional:    true,
											Description: "CLB listening exposed port.Note: This field may return null, indicating that no valid values can be obtained.",
										},
										"bind_status": schema.StringAttribute{
											Optional:    true,
											Description: "Port binding status.",
										},
										"protocol": schema.StringAttribute{
											Optional:    true,
											Description: "Protocol.",
										},
										"unbind_clb": schema.BoolAttribute{
											Optional:    true,
											Description: "Whether to unbind the CLB.",
										},
									},
								},
							},
						},
					},
				},
			},
			"envs": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Environment Variables.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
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
							Description: "Whether the environment variable is invisible externally; true means the Value of this environment variable is a sensitive value.",
						},
					},
				},
			},
			"train_tool_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Train tool configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"enable_hang_monitor": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable Hang detection. Default value: false.",
					},
					"hang_monitor_nodes": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "Node list for Hang detection.",
					},
					"log_hang_timeout_in_minute": schema.Int64Attribute{
						Optional:    true,
						Description: "Hang timeout. Value range: [1, 14400]. Unit: minutes.",
					},
					"enable_profiling": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable training profiling. Default value: false. It can only be specified when the task is created and cannot be modified while the task is running; task restarts reuse the value specified at creation.",
					},
				},
			},
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Training Diagnostic Tool Configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"supply_type": schema.StringAttribute{
						Optional:    true,
						Description: "Resource supply type. TIDE: tidal; SPOT: spot; empty: regular pay-as-you-go.",
					},
					"cluster_type": schema.StringAttribute{
						Optional:    true,
						Description: "Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.",
					},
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
		},
		// The create API is async (async_info -> DescribeTrainingTask), so
		// the timeouts block declares the create stage only: delete is
		// synchronous and there is no update API.
		Blocks: map[string]schema.Block{
			"timeouts": tioneTrainingTaskTimeoutsBlock(ctx),
		},
	}
}

// defaultTioneTrainingTaskCreateTimeout is the built-in maximum duration to
// wait for the asynchronous training task creation when the user does not
// override it through the `timeouts` block, e.g.
// `timeouts { create = "30m" }`.
const defaultTioneTrainingTaskCreateTimeout = 30 * time.Minute

// tioneTrainingTaskTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module. That module leaves
// the block itself undescribed (only the attributes carry descriptions), so
// the block description is restored here to keep the schema
// self-explanatory.
func tioneTrainingTaskTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create operation."
		return nested
	}

	return block
}

// ModifyPlan reconciles the `timeouts` block of a planned training task.
// The block comes from the official terraform-plugin-framework-timeouts
// module, whose stage attributes are pure Optional: the built-in default is
// applied in code (Create passes plan.Timeouts.Create the default) and
// ImportState leaves the block null in state. That shape surfaces the
// import-driven timeouts drift: a configuration that spells the same wait
// budget differently from the value recorded in state (e.g. `30m` vs
// `30m0s` vs `1800s`) plans a perpetual in-place `~ timeouts` update. The
// shared fw.TimeoutsModifyPlan helper rewrites such a plan value to the
// state spelling so no change is reported; a genuinely different duration
// keeps the normal diff. Create and destroy plans (null prior state / null
// plan) are no-ops inside the helper, so it is safe to call unconditionally.
func (r *TioneTrainingTaskResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
}

// Create handles `terraform apply` for new resources.
func (r *TioneTrainingTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTrainingTaskRequest := tionev20211111.NewCreateTrainingTaskRequest()
	createTrainingTaskRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createTrainingTaskRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	createTrainingTaskRequest.ResourceConfigInfos = expandTioneTrainingTaskResourceConfigInfos(ctx, plan.ResourceConfigInfos, &resp.Diagnostics)
	createTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createTrainingTaskRequest.FrameworkName = fwHelper.StringPointerFromValue(plan.FrameworkName)
	createTrainingTaskRequest.FrameworkVersion = fwHelper.StringPointerFromValue(plan.FrameworkVersion)
	createTrainingTaskRequest.FrameworkEnvironment = fwHelper.StringPointerFromValue(plan.FrameworkEnvironment)
	createTrainingTaskRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	createTrainingTaskRequest.Tags = expandTioneTrainingTaskTags(ctx, plan.Tags, &resp.Diagnostics)
	createTrainingTaskRequest.ImageInfo = expandTioneTrainingTaskImageInfo(ctx, plan.ImageInfo, &resp.Diagnostics)
	createTrainingTaskRequest.CodePackagePath = expandTioneTrainingTaskCosPathInfo(ctx, plan.CodePackagePath, &resp.Diagnostics)
	createTrainingTaskRequest.StartCmdInfo = expandTioneTrainingTaskStartCmdInfo(ctx, plan.StartCmdInfo, &resp.Diagnostics)
	createTrainingTaskRequest.TrainingMode = fwHelper.StringPointerFromValue(plan.TrainingMode)
	createTrainingTaskRequest.DataConfigs = expandTioneTrainingTaskDataConfigs(ctx, plan.DataConfigs, &resp.Diagnostics)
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
	createTrainingTaskRequest.CodeRepos = expandTioneTrainingTaskCodeRepos(ctx, plan.CodeRepos, &resp.Diagnostics)
	createTrainingTaskRequest.ExposeNetworkConfig = expandTioneTrainingTaskExposeNetworkConfig(ctx, plan.ExposeNetworkConfig, &resp.Diagnostics)
	createTrainingTaskRequest.Envs = expandTioneTrainingTaskEnvs(ctx, plan.Envs, &resp.Diagnostics)
	createTrainingTaskRequest.TrainToolConfig = expandTioneTrainingTaskTrainToolConfig(ctx, plan.TrainToolConfig, &resp.Diagnostics)
	createTrainingTaskRequest.ResourceSupplyAttribute = expandTioneTrainingTaskResourceSupplyAttribute(ctx, plan.ResourceSupplyAttrType, &resp.Diagnostics)
	createTrainingTaskRequest.Queues = fwHelper.PointersFromSet[string](ctx, plan.Queues, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneTrainingTaskCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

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

	// Persist the identity before the async wait so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The create API is async and its response carries no task id, so the
	// wait polls the training task instance status through
	// DescribeTrainingTask (the async_info polling API).
	if err := service.WaitTioneTrainingTaskCreateResult(ctx, trainingTaskId, plan.TiProjectId.ValueString(), timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE training task creation",
			fmt.Sprintf("training task creation wait failed: %v", err),
		)

		return
	}

	// Read-back: every planned attribute value is KNOWN (plain
	// Optional/Required, no Optional+Computed echo), so the state equals the
	// plan verbatim; the read-back only confirms the task is readable.
	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE training task after create", err.Error())
		return
	}

	if trainingTaskDetail == nil {
		resp.Diagnostics.AddError(
			"TI-ONE training task not readable after create",
			fmt.Sprintf("training task %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	resp.Diagnostics.Append(applyTioneTrainingTaskReadBack(ctx, &plan, trainingTaskDetail, &resp.Diagnostics)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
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

	// DescribeTrainingTask is an EXACT lookup: it returns the single
	// TrainingTaskDetail of the id, so no list-picking helper exists. A nil
	// detail means the task is gone; otherwise the cloud-reported fields are
	// refreshed into state (the same pattern as tencentcloud_antiddos_protection).
	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE training task", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The not-found judgement stays INLINE in
	// Read (RemoveResource followed by an immediate return).
	if trainingTaskDetail == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TI-ONE training task %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTioneTrainingTaskModel(ctx, &state, trainingTaskDetail, &resp.Diagnostics)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The cloud has no update API for a
// training task: every configurable attribute carries a replace modifier,
// so a configuration change never reaches this method — only a plan that
// differs in the `timeouts` block alone does. No write API is called (a
// no-change request would be rejected); the planned model is simply
// persisted.
func (r *TioneTrainingTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The id cannot change here: every attribute RequiresReplace.
	plan.Id = state.Id

	describeTrainingTaskRequest := tionev20211111.NewDescribeTrainingTaskRequest()
	describeTrainingTaskRequest.Id = fwHelper.String(state.Id.ValueString())
	describeTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())
	trainingTaskDetail, err := service.DescribeTrainingTask(ctx, describeTrainingTaskRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE training task after update", err.Error())
		return
	}
	if trainingTaskDetail == nil {
		resp.Diagnostics.AddError(
			"TI-ONE training task not readable after update",
			fmt.Sprintf("training task %s was updated but cannot be read back", state.Id.ValueString()),
		)
		return
	}

	resp.Diagnostics.Append(applyTioneTrainingTaskReadBack(ctx, &plan, trainingTaskDetail, &resp.Diagnostics)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. DeleteTrainingTask is synchronous
// (async_info is empty), so no wait follows.
func (r *TioneTrainingTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TioneTrainingTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trainingTaskId := state.Id.ValueString()

	deleteTrainingTaskRequest := tionev20211111.NewDeleteTrainingTaskRequest()
	deleteTrainingTaskRequest.Id = fwHelper.String(trainingTaskId)
	deleteTrainingTaskRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	if err := service.DeleteTrainingTask(ctx, deleteTrainingTaskRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TI-ONE training task",
			fmt.Sprintf("DeleteTrainingTask failed: %v", err),
		)

		return
	}
}

// tioneTrainingTaskAsModel decodes a previous nested object into its typed
// model; null/unknown objects yield the zero model so callers can keep
// previous values via the *OrPrev helpers.
func tioneTrainingTaskAsModel[T any](ctx context.Context, object types.Object, diags *diag.Diagnostics) T {
	var model T
	if object.IsNull() || object.IsUnknown() {
		return model
	}

	if asDiags := object.As(ctx, &model, basetypes.ObjectAsOptions{}); asDiags.HasError() {
		diags.Append(asDiags...)
	}

	return model
}

// tioneTrainingTaskPrevObject returns the previous typed object or a typed
// null when the previous value was missing, so zero-value models never leak
// untyped object values into a types.Object attribute.
func tioneTrainingTaskPrevObject(value types.Object, attrTypes map[string]attr.Type) types.Object {
	if value.IsNull() || value.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}

	return value
}

// tioneTrainingTaskObjectOrNull builds the object value and records an
// all-null object as null so a configuration that omits it does not plan a
// `{}` diff.
func tioneTrainingTaskObjectOrNull(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
	value, valueDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() || value.IsNull() || value.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}
	for _, leaf := range value.Attributes() {
		if !leaf.IsNull() {
			return value
		}
	}

	return types.ObjectNull(attrTypes)
}

// tioneTrainingTaskPrevObjects decodes the elements of a previous set into
// models so flattens can keep omitted cloud leaves.
func tioneTrainingTaskPrevSetModels[T any](ctx context.Context, set types.Set, diags *diag.Diagnostics) []T {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}
	var models []T
	diags.Append(set.ElementsAs(ctx, &models, false)...)

	return models
}

// applyTioneTrainingTaskReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. Terraform core requires the final
// state to equal the plan wherever the plan was KNOWN, so a known planned
// value (user-set, including every nested object the user configured) stays
// VERBATIM; only an UNKNOWN planned value (Computed, or an Optional+Computed
// attribute omitted from the configuration) adopts the cloud value through
// the regular refresh. The read-time refresh itself must never run on the
// apply path: it adopts cloud values unconditionally (e.g. the pod SSH
// address the cloud assigns to an ssh_config) and would fail the apply with
// "inconsistent result after apply".
func applyTioneTrainingTaskReadBack(ctx context.Context, m *TioneTrainingTaskResourceModel, detail *tionev20211111.TrainingTaskDetail, diags *diag.Diagnostics) diag.Diagnostics {
	if detail == nil {
		return nil
	}

	// `m` IS the plan: refresh a copy, then restore every known planned field.
	refreshed := *m
	refreshDiags := refreshTioneTrainingTaskModel(ctx, &refreshed, detail, diags)
	if diags.HasError() {
		return refreshDiags
	}

	planValue := reflect.ValueOf(m).Elem()
	refreshedValue := reflect.ValueOf(&refreshed).Elem()
	planType := planValue.Type()
	for i := 0; i < planType.NumField(); i++ {
		field := planType.Field(i)
		if !field.IsExported() {
			continue
		}

		planned := planValue.Field(i)
		if isTioneTrainingTaskValueKnown(planned) {
			refreshedValue.Field(i).Set(planned)
		}
	}

	*m = refreshed

	return refreshDiags
}

// isTioneTrainingTaskValueKnown reports whether a model field (a framework
// types.* value) holds a known, non-null planned value.
func isTioneTrainingTaskValueKnown(v reflect.Value) bool {
	type nullUnknown interface {
		IsNull() bool
		IsUnknown() bool
	}
	if !v.CanInterface() {
		return false
	}

	value, ok := v.Interface().(nullUnknown)
	if !ok {
		// resourcetimeouts.Value and non-framework fields are user-owned
		return true
	}

	return !value.IsNull() && !value.IsUnknown()
}

// refreshTioneTrainingTaskModel copies the cloud-owned fields from the
// DescribeTrainingTask detail into the model, keeping previous values for
// fields the cloud omits (OrPrev semantics). Fields that the describe
// response does not carry (ti_project_id, schedule_policy,
// encoded_start_cmd_info, envs, train_tool_config,
// resource_supply_attribute, queues) stay exactly as recorded in state.
func refreshTioneTrainingTaskModel(ctx context.Context, m *TioneTrainingTaskResourceModel, detail *tionev20211111.TrainingTaskDetail, diags *diag.Diagnostics) diag.Diagnostics {
	if detail == nil {
		return nil
	}
	var localDiags diag.Diagnostics

	m.Name = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.Name, m.Name).ValueString())
	m.ChargeType = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.ChargeType, m.ChargeType).ValueString())
	m.FrameworkName = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.FrameworkName, m.FrameworkName).ValueString())
	m.FrameworkVersion = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.FrameworkVersion, m.FrameworkVersion).ValueString())
	m.FrameworkEnvironment = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.FrameworkEnvironment, m.FrameworkEnvironment).ValueString())
	m.ResourceGroupId = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.ResourceGroupId, m.ResourceGroupId).ValueString())
	m.TrainingMode = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.TrainingMode, m.TrainingMode).ValueString())
	m.DataSource = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.DataSource, m.DataSource).ValueString())
	m.TuningParameters = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.TuningParameters, m.TuningParameters).ValueString())
	m.LogEnable = fwHelper.BoolValueOrPrev(detail.LogEnable, m.LogEnable)
	m.VpcId = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.VpcId, m.VpcId).ValueString())
	m.SubnetId = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.SubnetId, m.SubnetId).ValueString())
	m.Remark = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.Remark, m.Remark).ValueString())
	m.CallbackUrl = fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(detail.CallbackUrl, m.CallbackUrl).ValueString())
	m.ResourceConfigInfos = flattenTioneTrainingTaskResourceConfigInfos(ctx, detail.ResourceConfigInfos, m.ResourceConfigInfos, &localDiags)
	m.Tags = flattenTioneTrainingTaskTags(ctx, detail.Tags, m.Tags, &localDiags)
	m.ImageInfo = flattenTioneTrainingTaskImageInfo(ctx, detail.ImageInfo, m.ImageInfo, &localDiags)
	m.CodePackagePath = flattenTioneTrainingTaskCosPathInfo(ctx, detail.CodePackagePath, m.CodePackagePath, &localDiags)
	m.StartCmdInfo = flattenTioneTrainingTaskStartCmdInfo(ctx, detail.StartCmdInfo, m.StartCmdInfo, &localDiags)
	m.DataConfigs = flattenTioneTrainingTaskDataConfigs(ctx, detail.DataConfigs, m.DataConfigs, &localDiags)
	m.Output = flattenTioneTrainingTaskCosPathInfo(ctx, detail.Output, m.Output, &localDiags)
	m.LogConfig = flattenTioneTrainingTaskLogConfig(ctx, detail.LogConfig, m.LogConfig, &localDiags)
	m.CodeRepos = flattenTioneTrainingTaskCodeRepos(ctx, detail.CodeRepos, m.CodeRepos, &localDiags)
	m.ExposeNetworkConfig = flattenTioneTrainingTaskExposeNetworkConfig(ctx, detail.ExposeNetworkConfig, m.ExposeNetworkConfig, &localDiags)

	return localDiags
}

// flattenTioneTrainingTaskResourceConfigInfos converts the cloud resource
// configuration entries into the resource_config_infos set.
func flattenTioneTrainingTaskResourceConfigInfos(ctx context.Context, cloud []*tionev20211111.ResourceConfigInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: TioneTrainingTaskResourceConfigInfoAttrTypes()}
	if cloud == nil {
		return prev
	}
	if len(cloud) == 0 && !prev.IsNull() && !prev.IsUnknown() {
		return prev
	}

	prevModels := tioneTrainingTaskPrevSetModels[TioneTrainingTaskResourceConfigInfoModel](ctx, prev, diags)
	values := make([]attr.Value, 0, len(cloud))
	for i, item := range cloud {
		if item == nil {
			continue
		}
		var prevModel TioneTrainingTaskResourceConfigInfoModel
		if i < len(prevModels) {
			prevModel = prevModels[i]
		}
		rdmaConfig := tioneTrainingTaskPrevObject(prevModel.RdmaConfig, TioneTrainingTaskRdmaConfigAttrTypes())
		if item.RDMAConfig != nil {
			prevRdma := tioneTrainingTaskAsModel[TioneTrainingTaskRdmaConfigModel](ctx, prevModel.RdmaConfig, diags)
			rdmaConfig = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskRdmaConfigAttrTypes(), TioneTrainingTaskRdmaConfigModel{
				Enable: fwHelper.BoolValueOrPrev(item.RDMAConfig.Enable, prevRdma.Enable),
			}, diags)
		}
		values = append(values, tioneTrainingTaskObjectOrNull(ctx, elemType.AttrTypes, TioneTrainingTaskResourceConfigInfoModel{
			Role:              fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(item.Role, prevModel.Role).ValueString()),
			Cpu:               fwHelper.Int64ValueFromUintOrPrev(item.Cpu, prevModel.Cpu),
			Memory:            fwHelper.Int64ValueFromUintOrPrev(item.Memory, prevModel.Memory),
			GpuType:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(item.GpuType, prevModel.GpuType).ValueString()),
			Gpu:               fwHelper.Int64ValueFromUintOrPrev(item.Gpu, prevModel.Gpu),
			InstanceType:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(item.InstanceType, prevModel.InstanceType).ValueString()),
			InstanceNum:       fwHelper.Int64ValueFromUintOrPrev(item.InstanceNum, prevModel.InstanceNum),
			InstanceTypeAlias: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(item.InstanceTypeAlias, prevModel.InstanceTypeAlias).ValueString()),
			RdmaConfig:        rdmaConfig,
		}, diags))
	}
	if len(values) == 0 {
		if !prev.IsNull() && !prev.IsUnknown() {
			return prev
		}

		return types.SetNull(elemType)
	}

	setValue, setDiags := types.SetValue(elemType, values)
	diags.Append(setDiags...)

	return setValue
}

// flattenTioneTrainingTaskTags converts the cloud tag list into the `tags` set.
func flattenTioneTrainingTaskTags(ctx context.Context, cloud []*tionev20211111.Tag, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: TioneTrainingTaskTagAttrTypes()}
	if cloud == nil {
		return prev
	}
	if len(cloud) == 0 && !prev.IsNull() && !prev.IsUnknown() {
		return prev
	}

	prevModels := tioneTrainingTaskPrevSetModels[TioneTrainingTaskTagModel](ctx, prev, diags)
	values := make([]attr.Value, 0, len(cloud))
	for i, tag := range cloud {
		if tag == nil {
			continue
		}
		var prevModel TioneTrainingTaskTagModel
		if i < len(prevModels) {
			prevModel = prevModels[i]
		}
		values = append(values, tioneTrainingTaskObjectOrNull(ctx, elemType.AttrTypes, TioneTrainingTaskTagModel{
			TagKey:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(tag.TagKey, prevModel.TagKey).ValueString()),
			TagValue: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(tag.TagValue, prevModel.TagValue).ValueString()),
		}, diags))
	}
	if len(values) == 0 {
		if !prev.IsNull() && !prev.IsUnknown() {
			return prev
		}

		return types.SetNull(elemType)
	}

	setValue, setDiags := types.SetValue(elemType, values)
	diags.Append(setDiags...)

	return setValue
}

// flattenTioneTrainingTaskImageInfo converts the SDK ImageInfo into the nested
// object, keeping previous leaves where the cloud omits them.
func flattenTioneTrainingTaskImageInfo(ctx context.Context, cloud *tionev20211111.ImageInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := TioneTrainingTaskImageInfoAttrTypes()
	if cloud == nil {
		return prev
	}
	prevModel := tioneTrainingTaskAsModel[TioneTrainingTaskImageInfoModel](ctx, prev, diags)

	imageSecret := tioneTrainingTaskPrevObject(prevModel.ImageSecret, TioneTrainingTaskImageSecretAttrTypes())
	if cloud.ImageSecret != nil {
		prevSecret := tioneTrainingTaskAsModel[TioneTrainingTaskImageSecretModel](ctx, prevModel.ImageSecret, diags)
		imageSecret = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskImageSecretAttrTypes(), TioneTrainingTaskImageSecretModel{
			KeyId:    fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageSecret.KeyId, prevSecret.KeyId).ValueString()),
			Username: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageSecret.Username, prevSecret.Username).ValueString()),
			Password: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageSecret.Password, prevSecret.Password).ValueString()),
			SecretId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageSecret.SecretId, prevSecret.SecretId).ValueString()),
		}, diags)
	}

	return tioneTrainingTaskObjectOrNull(ctx, attrTypes, TioneTrainingTaskImageInfoModel{
		ImageType:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageType, prevModel.ImageType).ValueString()),
		ImageUrl:            fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageUrl, prevModel.ImageUrl).ValueString()),
		RegistryRegion:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.RegistryRegion, prevModel.RegistryRegion).ValueString()),
		RegistryId:          fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.RegistryId, prevModel.RegistryId).ValueString()),
		AllowSaveAllContent: fwHelper.BoolValueOrPrev(cloud.AllowSaveAllContent, prevModel.AllowSaveAllContent),
		ImageName:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageName, prevModel.ImageName).ValueString()),
		SupportDataPipeline: fwHelper.BoolValueOrPrev(cloud.SupportDataPipeline, prevModel.SupportDataPipeline),
		ImageSecret:         imageSecret,
		ImageId:             fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ImageId, prevModel.ImageId).ValueString()),
	}, diags)
}

// flattenTioneTrainingTaskCosPathInfo converts the SDK CosPathInfo into the
// nested object.
func flattenTioneTrainingTaskCosPathInfo(ctx context.Context, cloud *tionev20211111.CosPathInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := TioneTrainingTaskCosPathInfoAttrTypes()
	if cloud == nil {
		return prev
	}
	prevModel := tioneTrainingTaskAsModel[TioneTrainingTaskCosPathInfoModel](ctx, prev, diags)

	prevPaths := prevModel.Paths
	if prevPaths.IsNull() || prevPaths.IsUnknown() {
		prevPaths = types.ListNull(types.StringType)
	}

	return tioneTrainingTaskObjectOrNull(ctx, attrTypes, TioneTrainingTaskCosPathInfoModel{
		Bucket:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.Bucket, prevModel.Bucket).ValueString()),
		Region:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.Region, prevModel.Region).ValueString()),
		Paths:       fwHelper.ListFromPointersOrPrev[string](ctx, types.StringType, cloud.Paths, prevPaths, diags),
		MountParams: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.MountParams, prevModel.MountParams).ValueString()),
	}, diags)
}

// flattenTioneTrainingTaskStartCmdInfo converts the SDK StartCmdInfo into the
// nested object.
func flattenTioneTrainingTaskStartCmdInfo(ctx context.Context, cloud *tionev20211111.StartCmdInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := TioneTrainingTaskStartCmdInfoAttrTypes()
	if cloud == nil {
		return prev
	}
	prevModel := tioneTrainingTaskAsModel[TioneTrainingTaskStartCmdInfoModel](ctx, prev, diags)

	return tioneTrainingTaskObjectOrNull(ctx, attrTypes, TioneTrainingTaskStartCmdInfoModel{
		StartCmd:       fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.StartCmd, prevModel.StartCmd).ValueString()),
		PsStartCmd:     fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.PsStartCmd, prevModel.PsStartCmd).ValueString()),
		WorkerStartCmd: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.WorkerStartCmd, prevModel.WorkerStartCmd).ValueString()),
	}, diags)
}

// flattenTioneTrainingTaskDataConfigs converts the cloud data configs into the
// data_configs set, flattening every supported storage source.
func flattenTioneTrainingTaskDataConfigs(ctx context.Context, cloud []*tionev20211111.DataConfig, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: TioneTrainingTaskDataConfigAttrTypes()}
	if cloud == nil {
		return prev
	}
	if len(cloud) == 0 && !prev.IsNull() && !prev.IsUnknown() {
		return prev
	}

	prevModels := tioneTrainingTaskPrevSetModels[TioneTrainingTaskDataConfigModel](ctx, prev, diags)
	values := make([]attr.Value, 0, len(cloud))
	for i, cfg := range cloud {
		if cfg == nil {
			continue
		}
		var prevModel TioneTrainingTaskDataConfigModel
		if i < len(prevModels) {
			prevModel = prevModels[i]
		}

		dataSetSource := tioneTrainingTaskPrevObject(prevModel.DataSetSource, TioneTrainingTaskDataSetSourceAttrTypes())
		if cfg.DataSetSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskDataSetSourceModel](ctx, prevModel.DataSetSource, diags)
			dataSetSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskDataSetSourceAttrTypes(), TioneTrainingTaskDataSetSourceModel{
				Id: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.DataSetSource.Id, prevSub.Id).ValueString()),
			}, diags)
		}

		cosSource := tioneTrainingTaskPrevObject(prevModel.CosSource, TioneTrainingTaskCosPathInfoAttrTypes())
		if cfg.COSSource != nil {
			cosSource = flattenTioneTrainingTaskCosPathInfo(ctx, cfg.COSSource, prevModel.CosSource, diags)
		}

		cfsSource := tioneTrainingTaskPrevObject(prevModel.CfsSource, TioneTrainingTaskCFSSourceAttrTypes())
		if cfg.CFSSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskCFSSourceModel](ctx, prevModel.CfsSource, diags)
			cfsSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskCFSSourceAttrTypes(), TioneTrainingTaskCFSSourceModel{
				Id:              fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSSource.Id, prevSub.Id).ValueString()),
				Path:            fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSSource.Path, prevSub.Path).ValueString()),
				MountType:       fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSSource.MountType, prevSub.MountType).ValueString()),
				Protocol:        fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSSource.Protocol, prevSub.Protocol).ValueString()),
				IsPresetStorage: fwHelper.BoolValueOrPrev(cfg.CFSSource.IsPresetStorage, prevSub.IsPresetStorage),
			}, diags)
		}

		hdfsSource := tioneTrainingTaskPrevObject(prevModel.HdfsSource, TioneTrainingTaskHDFSSourceAttrTypes())
		if cfg.HDFSSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskHDFSSourceModel](ctx, prevModel.HdfsSource, diags)
			hdfsSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskHDFSSourceAttrTypes(), TioneTrainingTaskHDFSSourceModel{
				Id:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.HDFSSource.Id, prevSub.Id).ValueString()),
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.HDFSSource.Path, prevSub.Path).ValueString()),
			}, diags)
		}

		gooseFsSource := tioneTrainingTaskPrevObject(prevModel.GooseFsSource, TioneTrainingTaskGooseFSSourceAttrTypes())
		if cfg.GooseFSSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskGooseFSSourceModel](ctx, prevModel.GooseFsSource, diags)
			gooseFsSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskGooseFSSourceAttrTypes(), TioneTrainingTaskGooseFSSourceModel{
				Id:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.Id, prevSub.Id).ValueString()),
				Type:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.Type, prevSub.Type).ValueString()),
				Path:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.Path, prevSub.Path).ValueString()),
				NameSpace:    fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.NameSpace, prevSub.NameSpace).ValueString()),
				MountOptions: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.MountOptions, prevSub.MountOptions).ValueString()),
				FuseOptions:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSSource.FuseOptions, prevSub.FuseOptions).ValueString()),
			}, diags)
		}

		cfsTurboSource := tioneTrainingTaskPrevObject(prevModel.CfsTurboSource, TioneTrainingTaskCFSTurboSourceAttrTypes())
		if cfg.CFSTurboSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskCFSTurboSourceModel](ctx, prevModel.CfsTurboSource, diags)
			cfsTurboSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskCFSTurboSourceAttrTypes(), TioneTrainingTaskCFSTurboSourceModel{
				Id:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSTurboSource.Id, prevSub.Id).ValueString()),
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.CFSTurboSource.Path, prevSub.Path).ValueString()),
			}, diags)
		}

		localDiskSource := tioneTrainingTaskPrevObject(prevModel.LocalDiskSource, TioneTrainingTaskLocalDiskSourceAttrTypes())
		if cfg.LocalDiskSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskLocalDiskSourceModel](ctx, prevModel.LocalDiskSource, diags)
			localDiskSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskLocalDiskSourceAttrTypes(), TioneTrainingTaskLocalDiskSourceModel{
				InstanceId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.LocalDiskSource.InstanceId, prevSub.InstanceId).ValueString()),
				LocalPath:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.LocalDiskSource.LocalPath, prevSub.LocalPath).ValueString()),
			}, diags)
		}

		cbsSource := tioneTrainingTaskPrevObject(prevModel.CbsSource, TioneTrainingTaskCBSSourceAttrTypes())
		if cfg.CBSSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskCBSSourceModel](ctx, prevModel.CbsSource, diags)
			cbsSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskCBSSourceAttrTypes(), TioneTrainingTaskCBSSourceModel{
				VolumeSizeInGB: fwHelper.Int64ValueOrPrev(cfg.CBSSource.VolumeSizeInGB, prevSub.VolumeSizeInGB),
			}, diags)
		}

		hostPathSource := tioneTrainingTaskPrevObject(prevModel.HostPathSource, TioneTrainingTaskHostPathSourceAttrTypes())
		if cfg.HostPathSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskHostPathSourceModel](ctx, prevModel.HostPathSource, diags)
			hostPathSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskHostPathSourceAttrTypes(), TioneTrainingTaskHostPathSourceModel{
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.HostPathSource.Path, prevSub.Path).ValueString()),
			}, diags)
		}

		publicDataSource := tioneTrainingTaskPrevObject(prevModel.PublicDataSource, TioneTrainingTaskPublicDataSourceAttrTypes())
		if cfg.PublicDataSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskPublicDataSourceModel](ctx, prevModel.PublicDataSource, diags)
			publicDataSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskPublicDataSourceAttrTypes(), TioneTrainingTaskPublicDataSourceModel{
				DataSourceId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.PublicDataSource.DataSourceId, prevSub.DataSourceId).ValueString()),
				SubPath:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.PublicDataSource.SubPath, prevSub.SubPath).ValueString()),
			}, diags)
		}

		preloadFileSource := tioneTrainingTaskPrevObject(prevModel.PreloadFileSource, TioneTrainingTaskPreloadFileSourceAttrTypes())
		if cfg.PreloadFileSource != nil {
			prevSub := tioneTrainingTaskAsModel[TioneTrainingTaskPreloadFileSourceModel](ctx, prevModel.PreloadFileSource, diags)
			preloadFileSource = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskPreloadFileSourceAttrTypes(), TioneTrainingTaskPreloadFileSourceModel{
				FileId:          fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.PreloadFileSource.FileId, prevSub.FileId).ValueString()),
				PreloadFileType: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.PreloadFileSource.PreloadFileType, prevSub.PreloadFileType).ValueString()),
			}, diags)
		}

		values = append(values, tioneTrainingTaskObjectOrNull(ctx, elemType.AttrTypes, TioneTrainingTaskDataConfigModel{
			MappingPath:             fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.MappingPath, prevModel.MappingPath).ValueString()),
			DataSourceUsage:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.DataSourceUsage, prevModel.DataSourceUsage).ValueString()),
			DataSourceType:          fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.DataSourceType, prevModel.DataSourceType).ValueString()),
			DataSetSource:           dataSetSource,
			CosSource:               cosSource,
			CfsSource:               cfsSource,
			HdfsSource:              hdfsSource,
			GooseFsSource:           gooseFsSource,
			CfsTurboSource:          cfsTurboSource,
			LocalDiskSource:         localDiskSource,
			CbsSource:               cbsSource,
			HostPathSource:          hostPathSource,
			PublicDataSource:        publicDataSource,
			PreloadFileSource:       preloadFileSource,
			GooseFSxClientClusterId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cfg.GooseFSxClientClusterId, prevModel.GooseFSxClientClusterId).ValueString()),
			ReadOnly:                fwHelper.BoolValueOrPrev(cfg.ReadOnly, prevModel.ReadOnly),
		}, diags))
	}
	if len(values) == 0 {
		if !prev.IsNull() && !prev.IsUnknown() {
			return prev
		}

		return types.SetNull(elemType)
	}

	setValue, setDiags := types.SetValue(elemType, values)
	diags.Append(setDiags...)

	return setValue
}

// flattenTioneTrainingTaskLogConfig converts the SDK LogConfig into the nested
// object.
func flattenTioneTrainingTaskLogConfig(ctx context.Context, cloud *tionev20211111.LogConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := TioneTrainingTaskLogConfigAttrTypes()
	if cloud == nil {
		return prev
	}
	prevModel := tioneTrainingTaskAsModel[TioneTrainingTaskLogConfigModel](ctx, prev, diags)

	return tioneTrainingTaskObjectOrNull(ctx, attrTypes, TioneTrainingTaskLogConfigModel{
		LogsetId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.LogsetId, prevModel.LogsetId).ValueString()),
		TopicId:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.TopicId, prevModel.TopicId).ValueString()),
	}, diags)
}

// flattenTioneTrainingTaskCodeRepos converts the cloud code repos into the
// code_repos set.
func flattenTioneTrainingTaskCodeRepos(ctx context.Context, cloud []*tionev20211111.CodeRepoConfig, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := types.ObjectType{AttrTypes: TioneTrainingTaskCodeRepoAttrTypes()}
	if cloud == nil {
		return prev
	}
	if len(cloud) == 0 && !prev.IsNull() && !prev.IsUnknown() {
		return prev
	}

	prevModels := tioneTrainingTaskPrevSetModels[TioneTrainingTaskCodeRepoModel](ctx, prev, diags)
	values := make([]attr.Value, 0, len(cloud))
	for i, repo := range cloud {
		if repo == nil {
			continue
		}
		var prevModel TioneTrainingTaskCodeRepoModel
		if i < len(prevModels) {
			prevModel = prevModels[i]
		}
		values = append(values, tioneTrainingTaskObjectOrNull(ctx, elemType.AttrTypes, TioneTrainingTaskCodeRepoModel{
			Id:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(repo.Id, prevModel.Id).ValueString()),
			TargetPath: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(repo.TargetPath, prevModel.TargetPath).ValueString()),
		}, diags))
	}
	if len(values) == 0 {
		if !prev.IsNull() && !prev.IsUnknown() {
			return prev
		}

		return types.SetNull(elemType)
	}

	setValue, setDiags := types.SetValue(elemType, values)
	diags.Append(setDiags...)

	return setValue
}

// flattenTioneTrainingTaskExposeNetworkConfig converts the SDK
// ExposeNetworkConfig into the nested object.
func flattenTioneTrainingTaskExposeNetworkConfig(ctx context.Context, cloud *tionev20211111.ExposeNetworkConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := TioneTrainingTaskExposeNetworkConfigAttrTypes()
	if cloud == nil {
		return prev
	}
	prevModel := tioneTrainingTaskAsModel[TioneTrainingTaskExposeNetworkConfigModel](ctx, prev, diags)

	sshConfig := tioneTrainingTaskPrevObject(prevModel.SSHConfig, TioneTrainingTaskSSHConfigAttrTypes())
	if cloud.SSHConfig != nil {
		prevSSH := tioneTrainingTaskAsModel[TioneTrainingTaskSSHConfigModel](ctx, prevModel.SSHConfig, diags)
		podSSHInfo := tioneTrainingTaskPrevObject(prevSSH.PodSSHInfo, TioneTrainingTaskPodSSHInfoAttrTypes())
		if cloud.SSHConfig.PodSSHInfo != nil {
			prevPod := tioneTrainingTaskAsModel[TioneTrainingTaskPodSSHInfoModel](ctx, prevSSH.PodSSHInfo, diags)
			podSSHInfo = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskPodSSHInfoAttrTypes(), TioneTrainingTaskPodSSHInfoModel{
				Host:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.SSHConfig.PodSSHInfo.Host, prevPod.Host).ValueString()),
				Port:         fwHelper.Int64ValueOrPrev(cloud.SSHConfig.PodSSHInfo.Port, prevPod.Port),
				LoginCommand: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.SSHConfig.PodSSHInfo.LoginCommand, prevPod.LoginCommand).ValueString()),
			}, diags)
		}
		prevCredentialIds := prevSSH.UserCredentialIdList
		if prevCredentialIds.IsNull() || prevCredentialIds.IsUnknown() {
			prevCredentialIds = types.ListNull(types.StringType)
		}
		sshConfig = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskSSHConfigAttrTypes(), TioneTrainingTaskSSHConfigModel{
			Enable:                    fwHelper.BoolValueOrPrev(cloud.SSHConfig.Enable, prevSSH.Enable),
			PublicKey:                 fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.SSHConfig.PublicKey, prevSSH.PublicKey).ValueString()),
			Port:                      fwHelper.Int64ValueOrPrev(cloud.SSHConfig.Port, prevSSH.Port),
			LoginCommand:              fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.SSHConfig.LoginCommand, prevSSH.LoginCommand).ValueString()),
			IsAddressChanged:          fwHelper.BoolValueOrPrev(cloud.SSHConfig.IsAddressChanged, prevSSH.IsAddressChanged),
			PodSSHInfo:                podSSHInfo,
			UserCredentialIdList:      fwHelper.ListFromPointersOrPrev[string](ctx, types.StringType, cloud.SSHConfig.UserCredentialIdList, prevCredentialIds, diags),
			DisableSharedPublicAccess: fwHelper.BoolValueOrPrev(cloud.SSHConfig.DisableSharedPublicAccess, prevSSH.DisableSharedPublicAccess),
		}, diags)
	}

	exposePortConfig := tioneTrainingTaskPrevObject(prevModel.ExposePortConfig, TioneTrainingTaskExposePortConfigAttrTypes())
	if cloud.ExposePortConfig != nil {
		prevPort := tioneTrainingTaskAsModel[TioneTrainingTaskExposePortConfigModel](ctx, prevModel.ExposePortConfig, diags)
		portElements := prevPort.PortElements
		if cloud.ExposePortConfig.PortElements != nil {
			elemType := types.ObjectType{AttrTypes: TioneTrainingTaskPortElementAttrTypes()}
			prevElements := tioneTrainingTaskPrevSetModels[TioneTrainingTaskPortElementModel](ctx, prevPort.PortElements, diags)
			values := make([]attr.Value, 0, len(cloud.ExposePortConfig.PortElements))
			for i, elem := range cloud.ExposePortConfig.PortElements {
				if elem == nil {
					continue
				}
				var prevElem TioneTrainingTaskPortElementModel
				if i < len(prevElements) {
					prevElem = prevElements[i]
				}
				values = append(values, tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskPortElementAttrTypes(), TioneTrainingTaskPortElementModel{
					Name:              fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(elem.Name, prevElem.Name).ValueString()),
					ServiceListenPort: fwHelper.Int64ValueOrPrev(elem.ServiceListenPort, prevElem.ServiceListenPort),
					PublicVisitPort:   fwHelper.Int64ValueOrPrev(elem.PublicVisitPort, prevElem.PublicVisitPort),
					BindStatus:        fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(elem.BindStatus, prevElem.BindStatus).ValueString()),
					Protocol:          fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(elem.Protocol, prevElem.Protocol).ValueString()),
					UnbindClb:         fwHelper.BoolValueOrPrev(elem.UnbindClb, prevElem.UnbindClb),
				}, diags))
			}
			if len(values) > 0 {
				setValue, setDiags := types.SetValue(elemType, values)
				diags.Append(setDiags...)
				portElements = setValue
			} else if prevPort.PortElements.IsNull() || prevPort.PortElements.IsUnknown() {
				portElements = types.SetNull(elemType)
			}
		}
		exposePortConfig = tioneTrainingTaskObjectOrNull(ctx, TioneTrainingTaskExposePortConfigAttrTypes(), TioneTrainingTaskExposePortConfigModel{
			Enable:       fwHelper.BoolValueOrPrev(cloud.ExposePortConfig.Enable, prevPort.Enable),
			VpcId:        fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ExposePortConfig.VpcId, prevPort.VpcId).ValueString()),
			ClbId:        fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ExposePortConfig.ClbId, prevPort.ClbId).ValueString()),
			ClbHost:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(cloud.ExposePortConfig.ClbHost, prevPort.ClbHost).ValueString()),
			PortElements: portElements,
		}, diags)
	}

	return tioneTrainingTaskObjectOrNull(ctx, attrTypes, TioneTrainingTaskExposeNetworkConfigModel{
		SSHConfig:        sshConfig,
		ExposePortConfig: exposePortConfig,
	}, diags)
}

// expandTioneTrainingTaskResourceConfigInfos converts the planned
// resource_config_infos set into the SDK request entries.
func expandTioneTrainingTaskResourceConfigInfos(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.ResourceConfigInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskResourceConfigInfoModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.ResourceConfigInfo, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.ResourceConfigInfo{
			Role:              fwHelper.StringPointerFromValue(entry.Role),
			Cpu:               fwHelper.Uint64PointerFromValue(entry.Cpu),
			Memory:            fwHelper.Uint64PointerFromValue(entry.Memory),
			GpuType:           fwHelper.StringPointerFromValue(entry.GpuType),
			Gpu:               fwHelper.Uint64PointerFromValue(entry.Gpu),
			InstanceType:      fwHelper.StringPointerFromValue(entry.InstanceType),
			InstanceNum:       fwHelper.Uint64PointerFromValue(entry.InstanceNum),
			InstanceTypeAlias: fwHelper.StringPointerFromValue(entry.InstanceTypeAlias),
			RDMAConfig:        expandTioneTrainingTaskRdmaConfig(ctx, entry.RdmaConfig, diags),
		})
		if diags.HasError() {
			return nil
		}
	}

	return result
}

// expandTioneTrainingTaskRdmaConfig converts the planned rdma_config object
// into the SDK request value.
func expandTioneTrainingTaskRdmaConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.RDMAConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskRdmaConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.RDMAConfig{
		Enable: fwHelper.BoolPointerFromValue(model.Enable),
	}
}

// expandTioneTrainingTaskTags converts the planned tags set into the SDK
// request entries.
func expandTioneTrainingTaskTags(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskTagModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.Tag, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.Tag{
			TagKey:   fwHelper.StringPointerFromValue(entry.TagKey),
			TagValue: fwHelper.StringPointerFromValue(entry.TagValue),
		})
	}

	return result
}

// expandTioneTrainingTaskImageInfo converts the planned image_info object
// into the SDK request value.
func expandTioneTrainingTaskImageInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskImageInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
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
		ImageSecret:         expandTioneTrainingTaskImageSecret(ctx, model.ImageSecret, diags),
		ImageId:             fwHelper.StringPointerFromValue(model.ImageId),
	}
}

// expandTioneTrainingTaskImageSecret converts the planned image_secret
// object into the SDK request value.
func expandTioneTrainingTaskImageSecret(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ImageSecret {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskImageSecretModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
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

// expandTioneTrainingTaskCosPathInfo converts a planned CosPathInfo-shaped
// object (code_package_path / output / data_configs[].cos_source) into the
// SDK request value.
func expandTioneTrainingTaskCosPathInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.CosPathInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskCosPathInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CosPathInfo{
		Bucket:      fwHelper.StringPointerFromValue(model.Bucket),
		Region:      fwHelper.StringPointerFromValue(model.Region),
		Paths:       fwHelper.PointersFromList[string](ctx, model.Paths, diags),
		MountParams: fwHelper.StringPointerFromValue(model.MountParams),
	}
}

// expandTioneTrainingTaskStartCmdInfo converts the planned start_cmd_info
// object into the SDK request value.
func expandTioneTrainingTaskStartCmdInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.StartCmdInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskStartCmdInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.StartCmdInfo{
		StartCmd:       fwHelper.StringPointerFromValue(model.StartCmd),
		PsStartCmd:     fwHelper.StringPointerFromValue(model.PsStartCmd),
		WorkerStartCmd: fwHelper.StringPointerFromValue(model.WorkerStartCmd),
	}
}

// expandTioneTrainingTaskDataConfigs converts the planned data_configs set
// into the SDK request entries.
func expandTioneTrainingTaskDataConfigs(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.DataConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskDataConfigModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.DataConfig, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.DataConfig{
			MappingPath:             fwHelper.StringPointerFromValue(entry.MappingPath),
			DataSourceUsage:         fwHelper.StringPointerFromValue(entry.DataSourceUsage),
			DataSourceType:          fwHelper.StringPointerFromValue(entry.DataSourceType),
			DataSetSource:           expandTioneTrainingTaskDataSetSource(ctx, entry.DataSetSource, diags),
			COSSource:               expandTioneTrainingTaskCosPathInfo(ctx, entry.CosSource, diags),
			CFSSource:               expandTioneTrainingTaskCFSSource(ctx, entry.CfsSource, diags),
			HDFSSource:              expandTioneTrainingTaskHDFSSource(ctx, entry.HdfsSource, diags),
			GooseFSSource:           expandTioneTrainingTaskGooseFSSource(ctx, entry.GooseFsSource, diags),
			CFSTurboSource:          expandTioneTrainingTaskCFSTurboSource(ctx, entry.CfsTurboSource, diags),
			LocalDiskSource:         expandTioneTrainingTaskLocalDiskSource(ctx, entry.LocalDiskSource, diags),
			CBSSource:               expandTioneTrainingTaskCBSSource(ctx, entry.CbsSource, diags),
			HostPathSource:          expandTioneTrainingTaskHostPathSource(ctx, entry.HostPathSource, diags),
			PublicDataSource:        expandTioneTrainingTaskPublicDataSource(ctx, entry.PublicDataSource, diags),
			PreloadFileSource:       expandTioneTrainingTaskPreloadFileSource(ctx, entry.PreloadFileSource, diags),
			GooseFSxClientClusterId: fwHelper.StringPointerFromValue(entry.GooseFSxClientClusterId),
			ReadOnly:                fwHelper.BoolPointerFromValue(entry.ReadOnly),
		})
		if diags.HasError() {
			return nil
		}
	}

	return result
}

// expandTioneTrainingTaskDataSetSource converts the planned data_set_source
// object into the SDK request value.
func expandTioneTrainingTaskDataSetSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.DataSetConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskDataSetSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.DataSetConfig{
		Id: fwHelper.StringPointerFromValue(model.Id),
	}
}

// expandTioneTrainingTaskCFSSource converts the planned cfs_source object
// into the SDK request value.
func expandTioneTrainingTaskCFSSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskCFSSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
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

// expandTioneTrainingTaskHDFSSource converts the planned hdfs_source object
// into the SDK request value.
func expandTioneTrainingTaskHDFSSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.HDFSConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskHDFSSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HDFSConfig{
		Id:   fwHelper.StringPointerFromValue(model.Id),
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// expandTioneTrainingTaskGooseFSSource converts the planned goose_fs_source
// object into the SDK request value.
func expandTioneTrainingTaskGooseFSSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFS {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskGooseFSSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.GooseFS{
		Id:           fwHelper.StringPointerFromValue(model.Id),
		Type:         fwHelper.StringPointerFromValue(model.Type),
		Path:         fwHelper.StringPointerFromValue(model.Path),
		NameSpace:    fwHelper.StringPointerFromValue(model.NameSpace),
		MountOptions: fwHelper.StringPointerFromValue(model.MountOptions),
		FuseOptions:  fwHelper.StringPointerFromValue(model.FuseOptions),
	}
}

// expandTioneTrainingTaskCFSTurboSource converts the planned
// cfs_turbo_source object into the SDK request value.
func expandTioneTrainingTaskCFSTurboSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.CFSTurbo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskCFSTurboSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CFSTurbo{
		Id:   fwHelper.StringPointerFromValue(model.Id),
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// expandTioneTrainingTaskLocalDiskSource converts the planned
// local_disk_source object into the SDK request value.
func expandTioneTrainingTaskLocalDiskSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.LocalDisk {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskLocalDiskSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.LocalDisk{
		InstanceId: fwHelper.StringPointerFromValue(model.InstanceId),
		LocalPath:  fwHelper.StringPointerFromValue(model.LocalPath),
	}
}

// expandTioneTrainingTaskCBSSource converts the planned cbs_source object
// into the SDK request value.
func expandTioneTrainingTaskCBSSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.CBSConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskCBSSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CBSConfig{
		VolumeSizeInGB: fwHelper.Int64PointerFromValue(model.VolumeSizeInGB),
	}
}

// expandTioneTrainingTaskHostPathSource converts the planned
// host_path_source object into the SDK request value.
func expandTioneTrainingTaskHostPathSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.HostPath {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskHostPathSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HostPath{
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// expandTioneTrainingTaskPublicDataSource converts the planned
// public_data_source object into the SDK request value.
func expandTioneTrainingTaskPublicDataSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.PublicDataSourceFS {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskPublicDataSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.PublicDataSourceFS{
		DataSourceId: fwHelper.StringPointerFromValue(model.DataSourceId),
		SubPath:      fwHelper.StringPointerFromValue(model.SubPath),
	}
}

// expandTioneTrainingTaskPreloadFileSource converts the planned
// preload_file_source object into the SDK request value.
func expandTioneTrainingTaskPreloadFileSource(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.PreloadFileSource {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskPreloadFileSourceModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.PreloadFileSource{
		FileId:          fwHelper.StringPointerFromValue(model.FileId),
		PreloadFileType: fwHelper.StringPointerFromValue(model.PreloadFileType),
	}
}

// expandTioneTrainingTaskLogConfig converts the planned log_config object
// into the SDK request value.
func expandTioneTrainingTaskLogConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskLogConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.LogConfig{
		LogsetId: fwHelper.StringPointerFromValue(model.LogsetId),
		TopicId:  fwHelper.StringPointerFromValue(model.TopicId),
	}
}

// expandTioneTrainingTaskSchedulePolicy converts the planned schedule_policy
// object into the SDK request value.
func expandTioneTrainingTaskSchedulePolicy(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.SchedulePolicy {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskSchedulePolicyModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.SchedulePolicy{
		PriorityClass:                      fwHelper.StringPointerFromValue(model.PriorityClass),
		BackOffLimit:                       fwHelper.Int64PointerFromValue(model.BackOffLimit),
		CrossResourceGroupScheduling:       fwHelper.BoolPointerFromValue(model.CrossResourceGroupScheduling),
		DisableTaskFailureAsRestartTrigger: fwHelper.BoolPointerFromValue(model.DisableTaskFailureAsRestartTrigger),
		CheckNodeFailureAsRestartTrigger:   fwHelper.BoolPointerFromValue(model.CheckNodeFailureAsRestartTrigger),
		ResourceReservationConfig:          expandTioneTrainingTaskResourceReservationConfig(ctx, model.ResourceReservationConfig, diags),
	}
}

// expandTioneTrainingTaskResourceReservationConfig converts the planned
// resource_reservation_config object into the SDK request value.
func expandTioneTrainingTaskResourceReservationConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceReservationConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskResourceReservationConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceReservationConfig{
		Enable:                 fwHelper.BoolPointerFromValue(model.Enable),
		ReserveDurationInHours: fwHelper.Uint64PointerFromValue(model.ReserveDurationInHours),
	}
}

// expandTioneTrainingTaskEncodedStartCmdInfo converts the planned
// encoded_start_cmd_info object into the SDK request value.
func expandTioneTrainingTaskEncodedStartCmdInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.EncodedStartCmdInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskEncodedStartCmdInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.EncodedStartCmdInfo{
		StartCmdInfo: fwHelper.StringPointerFromValue(model.StartCmdInfo),
	}
}

// expandTioneTrainingTaskCodeRepos converts the planned code_repos set into
// the SDK request entries.
func expandTioneTrainingTaskCodeRepos(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.CodeRepoConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskCodeRepoModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.CodeRepoConfig, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.CodeRepoConfig{
			Id:         fwHelper.StringPointerFromValue(entry.Id),
			TargetPath: fwHelper.StringPointerFromValue(entry.TargetPath),
		})
	}

	return result
}

// expandTioneTrainingTaskExposeNetworkConfig converts the planned
// expose_network_config object into the SDK request value.
func expandTioneTrainingTaskExposeNetworkConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ExposeNetworkConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskExposeNetworkConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ExposeNetworkConfig{
		SSHConfig:        expandTioneTrainingTaskSSHConfig(ctx, model.SSHConfig, diags),
		ExposePortConfig: expandTioneTrainingTaskExposePortConfig(ctx, model.ExposePortConfig, diags),
	}
}

// expandTioneTrainingTaskSSHConfig converts the planned ssh_config object
// into the SDK request value.
func expandTioneTrainingTaskSSHConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.SSHConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskSSHConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.SSHConfig{
		Enable:                    fwHelper.BoolPointerFromValue(model.Enable),
		PublicKey:                 fwHelper.StringPointerFromValue(model.PublicKey),
		Port:                      fwHelper.Int64PointerFromValue(model.Port),
		LoginCommand:              fwHelper.StringPointerFromValue(model.LoginCommand),
		IsAddressChanged:          fwHelper.BoolPointerFromValue(model.IsAddressChanged),
		PodSSHInfo:                expandTioneTrainingTaskPodSSHInfo(ctx, model.PodSSHInfo, diags),
		UserCredentialIdList:      fwHelper.PointersFromList[string](ctx, model.UserCredentialIdList, diags),
		DisableSharedPublicAccess: fwHelper.BoolPointerFromValue(model.DisableSharedPublicAccess),
	}
}

// expandTioneTrainingTaskPodSSHInfo converts the planned pod_ssh_info object
// into the SDK request value.
func expandTioneTrainingTaskPodSSHInfo(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.PodSSHInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskPodSSHInfoModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.PodSSHInfo{
		Host:         fwHelper.StringPointerFromValue(model.Host),
		Port:         fwHelper.Int64PointerFromValue(model.Port),
		LoginCommand: fwHelper.StringPointerFromValue(model.LoginCommand),
	}
}

// expandTioneTrainingTaskExposePortConfig converts the planned
// expose_port_config object into the SDK request value.
func expandTioneTrainingTaskExposePortConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ExposePortConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskExposePortConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ExposePortConfig{
		Enable:       fwHelper.BoolPointerFromValue(model.Enable),
		VpcId:        fwHelper.StringPointerFromValue(model.VpcId),
		ClbId:        fwHelper.StringPointerFromValue(model.ClbId),
		ClbHost:      fwHelper.StringPointerFromValue(model.ClbHost),
		PortElements: expandTioneTrainingTaskPortElements(ctx, model.PortElements, diags),
	}
}

// expandTioneTrainingTaskPortElements converts the planned port_elements set
// into the SDK request entries.
func expandTioneTrainingTaskPortElements(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.PortElement {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskPortElementModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.PortElement, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.PortElement{
			Name:              fwHelper.StringPointerFromValue(entry.Name),
			ServiceListenPort: fwHelper.Int64PointerFromValue(entry.ServiceListenPort),
			PublicVisitPort:   fwHelper.Int64PointerFromValue(entry.PublicVisitPort),
			BindStatus:        fwHelper.StringPointerFromValue(entry.BindStatus),
			Protocol:          fwHelper.StringPointerFromValue(entry.Protocol),
			UnbindClb:         fwHelper.BoolPointerFromValue(entry.UnbindClb),
		})
	}

	return result
}

// expandTioneTrainingTaskEnvs converts the planned envs set into the SDK
// request entries.
func expandTioneTrainingTaskEnvs(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.EnvVar {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []TioneTrainingTaskEnvModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.EnvVar, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.EnvVar{
			Name:      fwHelper.StringPointerFromValue(entry.Name),
			Value:     fwHelper.StringPointerFromValue(entry.Value),
			IsPrivate: fwHelper.BoolPointerFromValue(entry.IsPrivate),
		})
	}

	return result
}

// expandTioneTrainingTaskTrainToolConfig converts the planned
// train_tool_config object into the SDK request value.
func expandTioneTrainingTaskTrainToolConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.TrainToolConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskTrainToolConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.TrainToolConfig{
		EnableHangMonitor:      fwHelper.BoolPointerFromValue(model.EnableHangMonitor),
		HangMonitorNodes:       fwHelper.PointersFromList[string](ctx, model.HangMonitorNodes, diags),
		LogHangTimeoutInMinute: fwHelper.Uint64PointerFromValue(model.LogHangTimeoutInMinute),
		EnableProfiling:        fwHelper.BoolPointerFromValue(model.EnableProfiling),
	}
}

// expandTioneTrainingTaskResourceSupplyAttribute converts the planned
// resource_supply_attribute object into the SDK request value.
func expandTioneTrainingTaskResourceSupplyAttribute(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model TioneTrainingTaskResourceSupplyAttributeModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceSupplyAttribute{
		SupplyType:  fwHelper.StringPointerFromValue(model.SupplyType),
		ClusterType: fwHelper.StringPointerFromValue(model.ClusterType),
	}
}
