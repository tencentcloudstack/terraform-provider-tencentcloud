package tione

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TioneNotebookResourceConfModel maps the ResourceConf object.
type TioneNotebookResourceConfModel struct {
	Cpu            types.Int64  `tfsdk:"cpu"`
	Memory         types.Int64  `tfsdk:"memory"`
	Gpu            types.Int64  `tfsdk:"gpu"`
	GpuType        types.String `tfsdk:"gpu_type"`
	InstanceType   types.String `tfsdk:"instance_type"`
	SpecTemplateId types.String `tfsdk:"spec_template_id"`
}

// TioneNotebookResourceConfAttrTypes is the attribute type map of ResourceConf.
var TioneNotebookResourceConfAttrTypes = map[string]attr.Type{
	"cpu":              types.Int64Type,
	"memory":           types.Int64Type,
	"gpu":              types.Int64Type,
	"gpu_type":         types.StringType,
	"instance_type":    types.StringType,
	"spec_template_id": types.StringType,
}

// TioneNotebookCFSConfigModel maps the CFSConfig object.
type TioneNotebookCFSConfigModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// TioneNotebookCFSConfigAttrTypes is the attribute type map of CFSConfig.
var TioneNotebookCFSConfigAttrTypes = map[string]attr.Type{
	"id":                types.StringType,
	"path":              types.StringType,
	"mount_type":        types.StringType,
	"protocol":          types.StringType,
	"is_preset_storage": types.BoolType,
}

// TioneNotebookLogConfigModel maps the LogConfig object.
type TioneNotebookLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

// TioneNotebookLogConfigAttrTypes is the attribute type map of LogConfig.
var TioneNotebookLogConfigAttrTypes = map[string]attr.Type{
	"logset_id": types.StringType,
	"topic_id":  types.StringType,
}

// TioneNotebookTagModel maps the Tag object.
type TioneNotebookTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TioneNotebookTagAttrTypes is the attribute type map of Tag.
var TioneNotebookTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// TioneNotebookImageSecretModel maps the ImageSecret object.
type TioneNotebookImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// TioneNotebookImageSecretAttrTypes is the attribute type map of ImageSecret.
var TioneNotebookImageSecretAttrTypes = map[string]attr.Type{
	"key_id":    types.StringType,
	"username":  types.StringType,
	"password":  types.StringType,
	"secret_id": types.StringType,
}

// TioneNotebookImageInfoModel maps the ImageInfo object.
type TioneNotebookImageInfoModel struct {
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

// TioneNotebookImageInfoAttrTypes is the attribute type map of ImageInfo.
var TioneNotebookImageInfoAttrTypes = map[string]attr.Type{
	"image_type":             types.StringType,
	"image_url":              types.StringType,
	"registry_region":        types.StringType,
	"registry_id":            types.StringType,
	"allow_save_all_content": types.BoolType,
	"image_name":             types.StringType,
	"support_data_pipeline":  types.BoolType,
	"image_secret":           types.ObjectType{AttrTypes: TioneNotebookImageSecretAttrTypes},
	"image_id":               types.StringType,
}

// TioneNotebookPodSSHInfoModel maps the PodSSHInfo object.
type TioneNotebookPodSSHInfoModel struct {
	Host         types.String `tfsdk:"host"`
	Port         types.Int64  `tfsdk:"port"`
	LoginCommand types.String `tfsdk:"login_command"`
}

// TioneNotebookPodSSHInfoAttrTypes is the attribute type map of PodSSHInfo.
var TioneNotebookPodSSHInfoAttrTypes = map[string]attr.Type{
	"host":          types.StringType,
	"port":          types.Int64Type,
	"login_command": types.StringType,
}

// TioneNotebookSSHConfigModel maps the SSHConfig object.
type TioneNotebookSSHConfigModel struct {
	Enable                    types.Bool   `tfsdk:"enable"`
	PublicKey                 types.String `tfsdk:"public_key"`
	Port                      types.Int64  `tfsdk:"port"`
	LoginCommand              types.String `tfsdk:"login_command"`
	IsAddressChanged          types.Bool   `tfsdk:"is_address_changed"`
	PodSSHInfo                types.Object `tfsdk:"pod_ssh_info"`
	UserCredentialIdList      types.List   `tfsdk:"user_credential_id_list"`
	DisableSharedPublicAccess types.Bool   `tfsdk:"disable_shared_public_access"`
}

// TioneNotebookSSHConfigAttrTypes is the attribute type map of SSHConfig.
var TioneNotebookSSHConfigAttrTypes = map[string]attr.Type{
	"enable":                       types.BoolType,
	"public_key":                   types.StringType,
	"port":                         types.Int64Type,
	"login_command":                types.StringType,
	"is_address_changed":           types.BoolType,
	"pod_ssh_info":                 types.ObjectType{AttrTypes: TioneNotebookPodSSHInfoAttrTypes},
	"user_credential_id_list":      types.ListType{ElemType: types.StringType},
	"disable_shared_public_access": types.BoolType,
}

// TioneNotebookGooseFSModel maps the GooseFS object.
type TioneNotebookGooseFSModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// TioneNotebookGooseFSAttrTypes is the attribute type map of GooseFS.
var TioneNotebookGooseFSAttrTypes = map[string]attr.Type{
	"id":            types.StringType,
	"type":          types.StringType,
	"path":          types.StringType,
	"name_space":    types.StringType,
	"mount_options": types.StringType,
	"fuse_options":  types.StringType,
}

// TioneNotebookEnvVarModel maps the EnvVar object.
type TioneNotebookEnvVarModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

// TioneNotebookEnvVarAttrTypes is the attribute type map of EnvVar.
var TioneNotebookEnvVarAttrTypes = map[string]attr.Type{
	"name":       types.StringType,
	"value":      types.StringType,
	"is_private": types.BoolType,
}

// TioneNotebookPortElementModel maps the PortElement object.
type TioneNotebookPortElementModel struct {
	Name              types.String `tfsdk:"name"`
	ServiceListenPort types.Int64  `tfsdk:"service_listen_port"`
	PublicVisitPort   types.Int64  `tfsdk:"public_visit_port"`
	BindStatus        types.String `tfsdk:"bind_status"`
	Protocol          types.String `tfsdk:"protocol"`
	UnbindClb         types.Bool   `tfsdk:"unbind_clb"`
}

// TioneNotebookExposePortConfigModel maps the ExposePortConfig object.
type TioneNotebookExposePortConfigModel struct {
	Enable       types.Bool   `tfsdk:"enable"`
	VpcId        types.String `tfsdk:"vpc_id"`
	ClbId        types.String `tfsdk:"clb_id"`
	ClbHost      types.String `tfsdk:"clb_host"`
	PortElements types.List   `tfsdk:"port_elements"`
}

// TioneNotebookCBSDiskModel maps the CBSDisk object.
type TioneNotebookCBSDiskModel struct {
	VolumeSizeInGB types.Int64  `tfsdk:"volume_size_in_gb"`
	DiskType       types.String `tfsdk:"disk_type"`
}

// TioneNotebookSystemDiskConfigModel maps the SystemDiskConfig object.
type TioneNotebookSystemDiskConfigModel struct {
	SystemDiskType types.Int64  `tfsdk:"system_disk_type"`
	CBSDisk        types.Object `tfsdk:"cbs_disk"`
}

// TioneNotebookIsaacSimConfigModel maps the IsaacSimConfig object.
type TioneNotebookIsaacSimConfigModel struct {
	Enable     types.Bool   `tfsdk:"enable"`
	AccessType types.String `tfsdk:"access_type"`
}

// TioneNotebookWorkerConfigModel maps the WorkerConfig object.
type TioneNotebookWorkerConfigModel struct {
	Enable types.Bool `tfsdk:"enable"`
}

// TioneNotebookResourceSupplyAttributeModel maps the ResourceSupplyAttribute
// object.
type TioneNotebookResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

// TioneNotebookDataSetConfigModel maps the DataSetConfig object.
type TioneNotebookDataSetConfigModel struct {
	Id types.String `tfsdk:"id"`
}

// TioneNotebookDataSetConfigAttrTypes is the attribute type map of
// DataSetConfig.
var TioneNotebookDataSetConfigAttrTypes = map[string]attr.Type{
	"id": types.StringType,
}

// TioneNotebookCosPathInfoModel maps the CosPathInfo object.
type TioneNotebookCosPathInfoModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.List   `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// TioneNotebookCosPathInfoAttrTypes is the attribute type map of CosPathInfo.
var TioneNotebookCosPathInfoAttrTypes = map[string]attr.Type{
	"bucket":       types.StringType,
	"region":       types.StringType,
	"paths":        types.ListType{ElemType: types.StringType},
	"mount_params": types.StringType,
}

// TioneNotebookHDFSConfigModel maps the HDFSConfig object.
type TioneNotebookHDFSConfigModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// TioneNotebookHDFSConfigAttrTypes is the attribute type map of HDFSConfig.
var TioneNotebookHDFSConfigAttrTypes = map[string]attr.Type{
	"id":   types.StringType,
	"path": types.StringType,
}

// TioneNotebookCFSTurboModel maps the CFSTurbo object.
type TioneNotebookCFSTurboModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// TioneNotebookCFSTurboAttrTypes is the attribute type map of CFSTurbo.
var TioneNotebookCFSTurboAttrTypes = map[string]attr.Type{
	"id":   types.StringType,
	"path": types.StringType,
}

// TioneNotebookLocalDiskModel maps the LocalDisk object.
type TioneNotebookLocalDiskModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	LocalPath  types.String `tfsdk:"local_path"`
}

// TioneNotebookLocalDiskAttrTypes is the attribute type map of LocalDisk.
var TioneNotebookLocalDiskAttrTypes = map[string]attr.Type{
	"instance_id": types.StringType,
	"local_path":  types.StringType,
}

// TioneNotebookCBSConfigModel maps the CBSConfig object.
type TioneNotebookCBSConfigModel struct {
	VolumeSizeInGB types.Int64 `tfsdk:"volume_size_in_gb"`
}

// TioneNotebookCBSConfigAttrTypes is the attribute type map of CBSConfig.
var TioneNotebookCBSConfigAttrTypes = map[string]attr.Type{
	"volume_size_in_gb": types.Int64Type,
}

// TioneNotebookHostPathModel maps the HostPath object.
type TioneNotebookHostPathModel struct {
	Path types.String `tfsdk:"path"`
}

// TioneNotebookHostPathAttrTypes is the attribute type map of HostPath.
var TioneNotebookHostPathAttrTypes = map[string]attr.Type{
	"path": types.StringType,
}

// TioneNotebookPublicDataSourceFSModel maps the PublicDataSourceFS object.
type TioneNotebookPublicDataSourceFSModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

// TioneNotebookPublicDataSourceFSAttrTypes is the attribute type map of
// PublicDataSourceFS.
var TioneNotebookPublicDataSourceFSAttrTypes = map[string]attr.Type{
	"data_source_id": types.StringType,
	"sub_path":       types.StringType,
}

// TioneNotebookPreloadFileSourceModel maps the PreloadFileSource object.
type TioneNotebookPreloadFileSourceModel struct {
	FileId          types.String `tfsdk:"file_id"`
	PreloadFileType types.String `tfsdk:"preload_file_type"`
}

// TioneNotebookPreloadFileSourceAttrTypes is the attribute type map of
// PreloadFileSource.
var TioneNotebookPreloadFileSourceAttrTypes = map[string]attr.Type{
	"file_id":           types.StringType,
	"preload_file_type": types.StringType,
}

// TioneNotebookDataConfigModel maps the DataConfig object.
type TioneNotebookDataConfigModel struct {
	MappingPath             types.String `tfsdk:"mapping_path"`
	DataSourceUsage         types.String `tfsdk:"data_source_usage"`
	DataSourceType          types.String `tfsdk:"data_source_type"`
	DataSetSource           types.Object `tfsdk:"data_set_source"`
	COSSource               types.Object `tfsdk:"cos_source"`
	CFSSource               types.Object `tfsdk:"cfs_source"`
	HDFSSource              types.Object `tfsdk:"hdfs_source"`
	GooseFSSource           types.Object `tfsdk:"goose_fs_source"`
	CFSTurboSource          types.Object `tfsdk:"cfs_turbo_source"`
	LocalDiskSource         types.Object `tfsdk:"local_disk_source"`
	CBSSource               types.Object `tfsdk:"cbs_source"`
	HostPathSource          types.Object `tfsdk:"host_path_source"`
	PublicDataSource        types.Object `tfsdk:"public_data_source"`
	PreloadFileSource       types.Object `tfsdk:"preload_file_source"`
	GooseFSxClientClusterId types.String `tfsdk:"goose_fsx_client_cluster_id"`
	ReadOnly                types.Bool   `tfsdk:"read_only"`
}

// TioneNotebookDataConfigAttrTypes is the attribute type map of DataConfig.
var TioneNotebookDataConfigAttrTypes = map[string]attr.Type{
	"mapping_path":                types.StringType,
	"data_source_usage":           types.StringType,
	"data_source_type":            types.StringType,
	"data_set_source":             types.ObjectType{AttrTypes: TioneNotebookDataSetConfigAttrTypes},
	"cos_source":                  types.ObjectType{AttrTypes: TioneNotebookCosPathInfoAttrTypes},
	"cfs_source":                  types.ObjectType{AttrTypes: TioneNotebookCFSConfigAttrTypes},
	"hdfs_source":                 types.ObjectType{AttrTypes: TioneNotebookHDFSConfigAttrTypes},
	"goose_fs_source":             types.ObjectType{AttrTypes: TioneNotebookGooseFSAttrTypes},
	"cfs_turbo_source":            types.ObjectType{AttrTypes: TioneNotebookCFSTurboAttrTypes},
	"local_disk_source":           types.ObjectType{AttrTypes: TioneNotebookLocalDiskAttrTypes},
	"cbs_source":                  types.ObjectType{AttrTypes: TioneNotebookCBSConfigAttrTypes},
	"host_path_source":            types.ObjectType{AttrTypes: TioneNotebookHostPathAttrTypes},
	"public_data_source":          types.ObjectType{AttrTypes: TioneNotebookPublicDataSourceFSAttrTypes},
	"preload_file_source":         types.ObjectType{AttrTypes: TioneNotebookPreloadFileSourceAttrTypes},
	"goose_fsx_client_cluster_id": types.StringType,
	"read_only":                   types.BoolType,
}

// TioneNotebookPortElementAttrTypes is the attribute type map of PortElement.
var TioneNotebookPortElementAttrTypes = map[string]attr.Type{
	"name":                types.StringType,
	"service_listen_port": types.Int64Type,
	"public_visit_port":   types.Int64Type,
	"bind_status":         types.StringType,
	"protocol":            types.StringType,
	"unbind_clb":          types.BoolType,
}

// TioneNotebookExposePortConfigAttrTypes is the attribute type map of
// ExposePortConfig.
var TioneNotebookExposePortConfigAttrTypes = map[string]attr.Type{
	"enable":        types.BoolType,
	"vpc_id":        types.StringType,
	"clb_id":        types.StringType,
	"clb_host":      types.StringType,
	"port_elements": types.ListType{ElemType: types.ObjectType{AttrTypes: TioneNotebookPortElementAttrTypes}},
}

// TioneNotebookCBSDiskAttrTypes is the attribute type map of CBSDisk.
var TioneNotebookCBSDiskAttrTypes = map[string]attr.Type{
	"volume_size_in_gb": types.Int64Type,
	"disk_type":         types.StringType,
}

// TioneNotebookSystemDiskConfigAttrTypes is the attribute type map of
// SystemDiskConfig.
var TioneNotebookSystemDiskConfigAttrTypes = map[string]attr.Type{
	"system_disk_type": types.Int64Type,
	"cbs_disk":         types.ObjectType{AttrTypes: TioneNotebookCBSDiskAttrTypes},
}

// TioneNotebookIsaacSimConfigAttrTypes is the attribute type map of
// IsaacSimConfig.
var TioneNotebookIsaacSimConfigAttrTypes = map[string]attr.Type{
	"enable":      types.BoolType,
	"access_type": types.StringType,
}

// TioneNotebookWorkerConfigAttrTypes is the attribute type map of WorkerConfig.
var TioneNotebookWorkerConfigAttrTypes = map[string]attr.Type{
	"enable": types.BoolType,
}

// TioneNotebookResourceSupplyAttributeAttrTypes is the attribute type map of
// ResourceSupplyAttribute.
var TioneNotebookResourceSupplyAttributeAttrTypes = map[string]attr.Type{
	"supply_type":  types.StringType,
	"cluster_type": types.StringType,
}
