package tione

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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

var (
	_ resource.ResourceWithConfigure   = &TioneNotebookResource{}
	_ resource.ResourceWithImportState = &TioneNotebookResource{}
)

// NewTioneNotebookResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTioneNotebookResource() resource.Resource {
	return &TioneNotebookResource{}
}

// TioneNotebookResource implements resource.Resource for
// tencentcloud_tione_notebook.
type TioneNotebookResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// TioneNotebookResourceModel maps the schema attributes.
type TioneNotebookResourceModel struct {
	Id       types.String           `tfsdk:"id"`
	Timeouts resourcetimeouts.Value `tfsdk:"timeouts"`

	Name                    types.String `tfsdk:"name"`
	ChargeType              types.String `tfsdk:"charge_type"`
	ResourceConf            types.Object `tfsdk:"resource_conf"`
	LogEnable               types.Bool   `tfsdk:"log_enable"`
	RootAccess              types.Bool   `tfsdk:"root_access"`
	AutoStopping            types.Bool   `tfsdk:"auto_stopping"`
	DirectInternetAccess    types.Bool   `tfsdk:"direct_internet_access"`
	TiProjectId             types.String `tfsdk:"ti_project_id"`
	ResourceGroupId         types.String `tfsdk:"resource_group_id"`
	VpcId                   types.String `tfsdk:"vpc_id"`
	SubnetId                types.String `tfsdk:"subnet_id"`
	VolumeSourceType        types.String `tfsdk:"volume_source_type"`
	VolumeSizeInGB          types.Int64  `tfsdk:"volume_size_in_gb"`
	VolumeSourceCFS         types.Object `tfsdk:"volume_source_cfs"`
	LogConfig               types.Object `tfsdk:"log_config"`
	LifecycleScriptId       types.String `tfsdk:"lifecycle_script_id"`
	DefaultCodeRepoId       types.String `tfsdk:"default_code_repo_id"`
	AdditionalCodeRepoIds   types.Set    `tfsdk:"additional_code_repo_ids"`
	AutomaticStopTime       types.Int64  `tfsdk:"automatic_stop_time"`
	Tags                    types.Set    `tfsdk:"tags"`
	DataConfigs             types.Set    `tfsdk:"data_configs"`
	ImageInfo               types.Object `tfsdk:"image_info"`
	ImageType               types.String `tfsdk:"image_type"`
	SSHConfig               types.Object `tfsdk:"ssh_config"`
	VolumeSourceGooseFS     types.Object `tfsdk:"volume_source_goosefs"`
	Description             types.String `tfsdk:"description"`
	ResourceSupplyAttribute types.Object `tfsdk:"resource_supply_attribute"`
	Queues                  types.Set    `tfsdk:"queues"`
}

// tioneNotebookResourceConfModel maps the `resource_conf` nested object.
type tioneNotebookResourceConfModel struct {
	Cpu          types.Int64  `tfsdk:"cpu"`
	Memory       types.Int64  `tfsdk:"memory"`
	Gpu          types.Int64  `tfsdk:"gpu"`
	GpuType      types.String `tfsdk:"gpu_type"`
	InstanceType types.String `tfsdk:"instance_type"`
}

// tioneNotebookCFSConfigModel maps CFS-shaped nested objects
// (`volume_source_cfs` and `data_configs.*.cfs_source`).
type tioneNotebookCFSConfigModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// tioneNotebookLogConfigModel maps the `log_config` nested object.
type tioneNotebookLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

// tioneNotebookTagModel maps the `tags` nested set elements.
type tioneNotebookTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// tioneNotebookGooseFSModel maps GooseFS-shaped nested objects
// (`volume_source_goosefs` and `data_configs.*.goosefs_source`).
type tioneNotebookGooseFSModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// tioneNotebookDataSetConfigModel maps the `data_configs.*.data_set_source`
// nested object.
type tioneNotebookDataSetConfigModel struct {
	Id types.String `tfsdk:"id"`
}

// tioneNotebookCosPathInfoModel maps the `data_configs.*.cos_source` nested
// object.
type tioneNotebookCosPathInfoModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.Set    `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// tioneNotebookHDFSConfigModel maps the `data_configs.*.hdfs_source` nested
// object.
type tioneNotebookHDFSConfigModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneNotebookCFSTurboModel maps the `data_configs.*.cfs_turbo_source`
// nested object.
type tioneNotebookCFSTurboModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneNotebookLocalDiskModel maps the `data_configs.*.local_disk_source`
// nested object.
type tioneNotebookLocalDiskModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	LocalPath  types.String `tfsdk:"local_path"`
}

// tioneNotebookCBSConfigModel maps the `data_configs.*.cbs_source` nested
// object.
type tioneNotebookCBSConfigModel struct {
	VolumeSizeInGB types.Int64 `tfsdk:"volume_size_in_gb"`
}

// tioneNotebookHostPathModel maps the `data_configs.*.host_path_source`
// nested object.
type tioneNotebookHostPathModel struct {
	Path types.String `tfsdk:"path"`
}

// tioneNotebookPublicDataSourceModel maps the
// `data_configs.*.public_data_source` nested object.
type tioneNotebookPublicDataSourceModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

// tioneNotebookDataConfigModel maps the `data_configs` nested set elements.
type tioneNotebookDataConfigModel struct {
	MappingPath      types.String `tfsdk:"mapping_path"`
	DataSourceUsage  types.String `tfsdk:"data_source_usage"`
	DataSourceType   types.String `tfsdk:"data_source_type"`
	DataSetSource    types.Object `tfsdk:"data_set_source"`
	COSSource        types.Object `tfsdk:"cos_source"`
	CFSSource        types.Object `tfsdk:"cfs_source"`
	HDFSSource       types.Object `tfsdk:"hdfs_source"`
	GooseFSSource    types.Object `tfsdk:"goosefs_source"`
	CFSTurboSource   types.Object `tfsdk:"cfs_turbo_source"`
	LocalDiskSource  types.Object `tfsdk:"local_disk_source"`
	CBSSource        types.Object `tfsdk:"cbs_source"`
	HostPathSource   types.Object `tfsdk:"host_path_source"`
	PublicDataSource types.Object `tfsdk:"public_data_source"`
	ReadOnly         types.Bool   `tfsdk:"read_only"`
}

// tioneNotebookImageSecretModel maps the `image_info.image_secret` nested
// object.
type tioneNotebookImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// tioneNotebookImageInfoModel maps the `image_info` nested object.
type tioneNotebookImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
}

// tioneNotebookSSHConfigModel maps the `ssh_config` nested object. Only the
// user-configurable sub fields are exposed; LoginCommand, IsAddressChanged
// and PodSSHInfo are runtime echoes of the cloud side.
type tioneNotebookSSHConfigModel struct {
	Enable    types.Bool   `tfsdk:"enable"`
	PublicKey types.String `tfsdk:"public_key"`
	Port      types.Int64  `tfsdk:"port"`
}

// tioneNotebookResourceSupplyAttributeModel maps the
// `resource_supply_attribute` nested object.
type tioneNotebookResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

// tioneNotebookResourceConfAttributes is the attribute map of the
// `resource_conf` nested object.
var tioneNotebookResourceConfAttributes = map[string]schema.Attribute{
	"cpu": schema.Int64Attribute{
		Optional:    true,
		Description: "CPU resource, in 1/1000 core (for prepaid).",
	},
	"memory": schema.Int64Attribute{
		Optional:    true,
		Description: "Memory resource, in 1M (for prepaid).",
	},
	"gpu": schema.Int64Attribute{
		Optional:    true,
		Description: "GPU card resource, in 1/100 card. For example, when GpuType=T4, 1 Gpu = 1/100 T4 card (for prepaid).",
	},
	"gpu_type": schema.StringAttribute{
		Optional:    true,
		Description: "GpuType card type, referring to the card type on the resource group. eg: H800, A800, A100, T4, P4, V100, etc. (for prepaid).",
	},
	"instance_type": schema.StringAttribute{
		Optional: true,
		Description: "Compute specification (for postpaid). Valid values: TI.S.LARGE.POST: 4C8G, TI.S.2XLARGE16.POST: 8C16G, " +
			"TI.S.2XLARGE32.POST: 8C32G, TI.S.4XLARGE32.POST: 16C32G, TI.S.4XLARGE64.POST: 16C64G, TI.S.6XLARGE48.POST: 24C48G, " +
			"TI.S.6XLARGE96.POST: 24C96G, TI.S.8XLARGE64.POST: 32C64G, TI.S.8XLARGE128.POST: 32C128G, " +
			"TI.GN10.2XLARGE40.POST: 8C40G V100*1, TI.GN10.5XLARGE80.POST: 18C80G V100*2, TI.GN10.10XLARGE160.POST: 32C160G V100*4, " +
			"TI.GN10.20XLARGE320.POST: 72C320G V100*8, TI.GN7.8XLARGE128.POST: 32C128G T4*1, TI.GN7.10XLARGE160.POST: 40C160G T4*2, " +
			"TI.GN7.20XLARGE320.POST: 80C320G T4*4. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookCFSConfigAttributes is the attribute map of the CFS-shaped
// nested objects (`volume_source_cfs` and `data_configs.*.cfs_source`).
var tioneNotebookCFSConfigAttributes = map[string]schema.Attribute{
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

// tioneNotebookLogConfigAttributes is the attribute map of the `log_config`
// nested object.
var tioneNotebookLogConfigAttributes = map[string]schema.Attribute{
	"logset_id": schema.StringAttribute{
		Required:    true,
		Description: "Logs should be shipped to a Cloud Log Service (CLS) log set.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"topic_id": schema.StringAttribute{
		Required:    true,
		Description: "Logs should be shipped to a CLS topic.Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookTagAttributes is the attribute map of the `tags` nested set.
var tioneNotebookTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Required:    true,
		Description: "Tag key.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"tag_value": schema.StringAttribute{
		Required:    true,
		Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookGooseFSAttributes is the attribute map of the GooseFS-shaped
// nested objects (`volume_source_goosefs` and
// `data_configs.*.goosefs_source`).
var tioneNotebookGooseFSAttributes = map[string]schema.Attribute{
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
		Description: "Mount parameters of the client, parameter names separated by commas.",
	},
	"fuse_options": schema.StringAttribute{
		Optional:    true,
		Description: "GooseFS FUSE supports user-defined configuration, and the input format is parameter names separated by spaces.",
	},
}

// tioneNotebookDataSetConfigAttributes is the attribute map of the
// `data_configs.*.data_set_source` nested object.
var tioneNotebookDataSetConfigAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Required:    true,
		Description: "Data set ID.",
	},
}

// tioneNotebookCosPathInfoAttributes is the attribute map of the
// `data_configs.*.cos_source` nested object.
var tioneNotebookCosPathInfoAttributes = map[string]schema.Attribute{
	"bucket": schema.StringAttribute{
		Required:    true,
		Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"region": schema.StringAttribute{
		Required:    true,
		Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"paths": schema.SetAttribute{
		Required:    true,
		ElementType: types.StringType,
		Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"mount_params": schema.StringAttribute{
		Optional:    true,
		Description: "Custom COSFS mount parameters, used to override the default cosfs2 configuration.",
	},
}

// tioneNotebookHDFSConfigAttributes is the attribute map of the
// `data_configs.*.hdfs_source` nested object.
var tioneNotebookHDFSConfigAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Required:    true,
		Description: "Cluster instance ID, such as emr-xxxxxxxx.",
	},
	"path": schema.StringAttribute{
		Required:    true,
		Description: "Path.",
	},
}

// tioneNotebookCFSTurboAttributes is the attribute map of the
// `data_configs.*.cfs_turbo_source` nested object.
var tioneNotebookCFSTurboAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Optional:    true,
		Description: "CFSTurbo instance ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"path": schema.StringAttribute{
		Optional:    true,
		Description: "CFSTurbo path. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookLocalDiskAttributes is the attribute map of the
// `data_configs.*.local_disk_source` nested object.
var tioneNotebookLocalDiskAttributes = map[string]schema.Attribute{
	"instance_id": schema.StringAttribute{
		Required:    true,
		Description: "Node ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"local_path": schema.StringAttribute{
		Optional:    true,
		Description: "Local path. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookCBSConfigAttributes is the attribute map of the
// `data_configs.*.cbs_source` nested object.
var tioneNotebookCBSConfigAttributes = map[string]schema.Attribute{
	"volume_size_in_gb": schema.Int64Attribute{
		Required:    true,
		Description: "Storage size. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

// tioneNotebookHostPathAttributes is the attribute map of the
// `data_configs.*.host_path_source` nested object.
var tioneNotebookHostPathAttributes = map[string]schema.Attribute{
	"path": schema.StringAttribute{
		Optional:    true,
		Description: "Host path to be mounted.",
	},
}

// tioneNotebookPublicDataSourceAttributes is the attribute map of the
// `data_configs.*.public_data_source` nested object.
var tioneNotebookPublicDataSourceAttributes = map[string]schema.Attribute{
	"data_source_id": schema.StringAttribute{
		Optional:    true,
		Description: "Data source ID.",
	},
	"sub_path": schema.StringAttribute{
		Optional:    true,
		Description: "Relative subpath to the data source.",
	},
}

// tioneNotebookDataConfigAttributes is the attribute map of the
// `data_configs` nested set elements.
var tioneNotebookDataConfigAttributes = map[string]schema.Attribute{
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
		Attributes:  tioneNotebookDataSetConfigAttributes,
		Description: "Data from the data set. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cos_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookCosPathInfoAttributes,
		Description: "Data from COS. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cfs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookCFSConfigAttributes,
		Description: "Data from CFS. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"hdfs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookHDFSConfigAttributes,
		Description: "Data from HDFS. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"goosefs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookGooseFSAttributes,
		Description: "GooseFS data. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cfs_turbo_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookCFSTurboAttributes,
		Description: "TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"local_disk_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookLocalDiskAttributes,
		Description: "Information from local disks. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cbs_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookCBSConfigAttributes,
		Description: "CBS configuration information. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"host_path_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookHostPathAttributes,
		Description: "Host path information.",
	},
	"public_data_source": schema.SingleNestedAttribute{
		Optional:    true,
		Attributes:  tioneNotebookPublicDataSourceAttributes,
		Description: "Public cloud data source.",
	},
	"read_only": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether it is read-only storage.",
	},
}

// tioneNotebookImageSecretAttributes is the attribute map of the
// `image_info.image_secret` nested object.
var tioneNotebookImageSecretAttributes = map[string]schema.Attribute{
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
		Description: "Password, base64 encoded. When keyId is not empty, the password is encrypted.",
	},
	"secret_id": schema.StringAttribute{
		Optional:    true,
		Description: "User credential ID.",
	},
}

// tioneNotebookImageInfoAttributes is the attribute map of the `image_info`
// nested object.
var tioneNotebookImageInfoAttributes = map[string]schema.Attribute{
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
		Attributes:  tioneNotebookImageSecretAttributes,
		Description: "Image repository username and password information (only required when ImageType is CUSTOM third-party image).",
	},
}

// tioneNotebookSSHConfigAttributes is the attribute map of the `ssh_config`
// nested object.
var tioneNotebookSSHConfigAttributes = map[string]schema.Attribute{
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
}

// tioneNotebookResourceSupplyAttributeAttributes is the attribute map of the
// `resource_supply_attribute` nested object.
var tioneNotebookResourceSupplyAttributeAttributes = map[string]schema.Attribute{
	"supply_type": schema.StringAttribute{
		Optional:    true,
		Description: "Resource supply type. TIDE: tidal; SPOT: spot; empty: regular postpaid by amount.",
	},
	"cluster_type": schema.StringAttribute{
		Optional:    true,
		Description: "Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.",
	},
}

var (
	tioneNotebookResourceConfAttrTypes     = tioneNotebookAttrTypesOf(tioneNotebookResourceConfAttributes)
	tioneNotebookCFSConfigAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookCFSConfigAttributes)
	tioneNotebookLogConfigAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookLogConfigAttributes)
	tioneNotebookTagAttrTypes              = tioneNotebookAttrTypesOf(tioneNotebookTagAttributes)
	tioneNotebookGooseFSAttrTypes          = tioneNotebookAttrTypesOf(tioneNotebookGooseFSAttributes)
	tioneNotebookDataSetConfigAttrTypes    = tioneNotebookAttrTypesOf(tioneNotebookDataSetConfigAttributes)
	tioneNotebookCosPathInfoAttrTypes      = tioneNotebookAttrTypesOf(tioneNotebookCosPathInfoAttributes)
	tioneNotebookHDFSConfigAttrTypes       = tioneNotebookAttrTypesOf(tioneNotebookHDFSConfigAttributes)
	tioneNotebookCFSTurboAttrTypes         = tioneNotebookAttrTypesOf(tioneNotebookCFSTurboAttributes)
	tioneNotebookLocalDiskAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookLocalDiskAttributes)
	tioneNotebookCBSConfigAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookCBSConfigAttributes)
	tioneNotebookHostPathAttrTypes         = tioneNotebookAttrTypesOf(tioneNotebookHostPathAttributes)
	tioneNotebookPublicDataSourceAttrTypes = tioneNotebookAttrTypesOf(tioneNotebookPublicDataSourceAttributes)
	tioneNotebookDataConfigAttrTypes       = tioneNotebookAttrTypesOf(tioneNotebookDataConfigAttributes)
	tioneNotebookImageSecretAttrTypes      = tioneNotebookAttrTypesOf(tioneNotebookImageSecretAttributes)
	tioneNotebookImageInfoAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookImageInfoAttributes)
	tioneNotebookSSHConfigAttrTypes        = tioneNotebookAttrTypesOf(tioneNotebookSSHConfigAttributes)

	tioneNotebookTagObjectType        = types.ObjectType{AttrTypes: tioneNotebookTagAttrTypes}
	tioneNotebookDataConfigObjectType = types.ObjectType{AttrTypes: tioneNotebookDataConfigAttrTypes}
)

// tioneNotebookAttrTypesOf mirrors the value types of a nested attribute map
// so the conversion helpers stay in sync with the schema definition.
func tioneNotebookAttrTypesOf(attributes map[string]schema.Attribute) map[string]attr.Type {
	result := make(map[string]attr.Type, len(attributes))
	for name, attribute := range attributes {
		result[name] = attribute.GetType()
	}
	return result
}

func (r *TioneNotebookResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	// The type name must equal the registry key character-for-character;
	// registry_test.go enforces this at CI time.
	resp.TypeName = "tencentcloud_tione_notebook"
}

func (r *TioneNotebookResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TI-ONE notebook.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// `name` is covered by ModifyNotebook, so it carries NO replace
			// modifier: one here would turn an in-place rename into a
			// replacement.
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the notebook. It can contain up to 60 characters, only supports Chinese and English letters, digits, underscore \"_\" and hyphen \"-\", and must start with a Chinese or English letter or a digit.",
			},
			// ChargeType is required by ModifyNotebook only as addressing
			// context (the API marks it as not modifiable), so changing it
			// replaces the resource.
			"charge_type": schema.StringAttribute{
				Required:    true,
				Description: "Billing mode of the compute resource. Valid values: PREPAID (prepaid, i.e. yearly/monthly subscription) and POSTPAID_BY_HOUR (postpaid by hour).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_conf": schema.SingleNestedAttribute{
				Required:    true,
				Attributes:  tioneNotebookResourceConfAttributes,
				Description: "Compute resource configuration.",
			},
			"log_enable": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to report logs.",
			},
			"root_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to have root permission.",
			},
			"auto_stopping": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to stop automatically.",
			},
			"direct_internet_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to access the public network.",
			},
			// TiProjectId scopes every CRUD call of the notebook (a locator):
			// changing it addresses another workspace and replaces the
			// resource. It is a plain Optional attribute with a replace
			// modifier, so Read never refreshes it.
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. It must be filled in when using a non-default workspace, and does not need to be filled in when using the default workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Resource group ID (for prepaid).",
			},
			// VpcId / SubnetId / VolumeSourceType / VolumeSourceCFS appear in
			// ModifyNotebook only as addressing context marked "not
			// modifiable"; a user-configured change replaces the resource,
			// while an omitted value is still echoed by DescribeNotebook.
			"vpc_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "VPC ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subnet_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Subnet ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"volume_source_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Type of the storage. Valid values: FREE: free storage for prepaid, CLOUD_PREMIUM: high-performance cloud disk, CLOUD_SSD: SSD cloud disk, CFS: CFS storage, CFS_TURBO: CFS Turbo storage, GooseFSx: GooseFSx storage.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"volume_size_in_gb": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Cloud disk storage volume size, in GB.",
			},
			"volume_source_cfs": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  tioneNotebookCFSConfigAttributes,
				Description: "CFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  tioneNotebookLogConfigAttributes,
				Description: "Log configuration.",
			},
			"lifecycle_script_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "ID of the lifecycle script.",
			},
			"default_code_repo_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "ID of the default GIT repository.",
			},
			"additional_code_repo_ids": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "IDs of other GIT repositories, up to 3.",
			},
			"automatic_stop_time": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Automatic stop time, in hours.",
			},
			"tags": schema.SetNestedAttribute{
				Optional:     true,
				Computed:     true,
				NestedObject: schema.NestedAttributeObject{Attributes: tioneNotebookTagAttributes},
				Description:  "Tag list.",
			},
			"data_configs": schema.SetNestedAttribute{
				Optional:     true,
				Computed:     true,
				NestedObject: schema.NestedAttributeObject{Attributes: tioneNotebookDataConfigAttributes},
				Description:  "Data storage mount configuration.",
			},
			"image_info": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  tioneNotebookImageInfoAttributes,
				Description: "Image information.",
			},
			"image_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Image type, including SYSTEM, TCR and CCR.",
			},
			"ssh_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  tioneNotebookSSHConfigAttributes,
				Description: "SSH configuration information.",
			},
			// VolumeSourceGooseFS has no ModifyNotebook coverage, so a
			// user-configured change replaces the resource; an omitted value
			// is still echoed by DescribeNotebook.
			"volume_source_goosefs": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  tioneNotebookGooseFSAttributes,
				Description: "GooseFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description.",
			},
			// ResourceSupplyAttribute and Queues are create-only (no
			// ModifyNotebook coverage and no read-back), so they are plain
			// Optional attributes with replace modifiers that Read never
			// refreshes.
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Attributes:  tioneNotebookResourceSupplyAttributeAttributes,
				Description: "Resource supply attribute.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"queues": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Queue ID list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
		// The `timeouts` block is declared because CreateNotebook is async:
		// its async_info points at DescribeNotebook, which is polled until
		// the notebook reaches the running state. Only the create stage
		// waits.
		Blocks: map[string]schema.Block{
			"timeouts": tioneNotebookTimeoutsBlock(ctx),
		},
	}
}

// defaultTioneNotebookCreateTimeout is the built-in maximum duration to wait
// for a notebook to reach the running state when the user does not override
// it through the `timeouts` block, e.g. `timeouts { create = "30m" }`.
const defaultTioneNotebookCreateTimeout = 30 * time.Minute

// tioneNotebookTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed, so the block description is restored here.
func tioneNotebookTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the notebook to reach the running state. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create operation."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *TioneNotebookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneNotebookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The timeout is resolved BEFORE the write API, so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneNotebookCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createNotebookRequest := tionev20211111.NewCreateNotebookRequest()
	createNotebookRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createNotebookRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	createNotebookRequest.ResourceConf = tioneNotebookExpandResourceConf(ctx, plan.ResourceConf, &resp.Diagnostics)
	createNotebookRequest.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	createNotebookRequest.RootAccess = fwHelper.BoolPointerFromValue(plan.RootAccess)
	createNotebookRequest.AutoStopping = fwHelper.BoolPointerFromValue(plan.AutoStopping)
	createNotebookRequest.DirectInternetAccess = fwHelper.BoolPointerFromValue(plan.DirectInternetAccess)
	createNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	createNotebookRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	createNotebookRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	createNotebookRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	createNotebookRequest.VolumeSourceType = fwHelper.StringPointerFromValue(plan.VolumeSourceType)
	createNotebookRequest.VolumeSizeInGB = fwHelper.Uint64PointerFromValue(plan.VolumeSizeInGB)
	createNotebookRequest.VolumeSourceCFS = tioneNotebookExpandCFSConfig(ctx, plan.VolumeSourceCFS, &resp.Diagnostics)
	createNotebookRequest.LogConfig = tioneNotebookExpandLogConfig(ctx, plan.LogConfig, &resp.Diagnostics)
	createNotebookRequest.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
	createNotebookRequest.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
	createNotebookRequest.AdditionalCodeRepoIds = fwHelper.PointersFromSet[string](ctx, plan.AdditionalCodeRepoIds, &resp.Diagnostics)
	createNotebookRequest.AutomaticStopTime = fwHelper.Uint64PointerFromValue(plan.AutomaticStopTime)
	createNotebookRequest.Tags = tioneNotebookExpandTags(ctx, plan.Tags, &resp.Diagnostics)
	createNotebookRequest.DataConfigs = tioneNotebookExpandDataConfigs(ctx, plan.DataConfigs, &resp.Diagnostics)
	createNotebookRequest.ImageInfo = tioneNotebookExpandImageInfo(ctx, plan.ImageInfo, &resp.Diagnostics)
	createNotebookRequest.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
	createNotebookRequest.SSHConfig = tioneNotebookExpandSSHConfig(ctx, plan.SSHConfig, &resp.Diagnostics)
	createNotebookRequest.VolumeSourceGooseFS = tioneNotebookExpandGooseFS(ctx, plan.VolumeSourceGooseFS, &resp.Diagnostics)
	createNotebookRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createNotebookRequest.ResourceSupplyAttribute = tioneNotebookExpandResourceSupplyAttribute(ctx, plan.ResourceSupplyAttribute, &resp.Diagnostics)
	createNotebookRequest.Queues = fwHelper.PointersFromSet[string](ctx, plan.Queues, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	notebookId, err := service.CreateNotebook(ctx, createNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE notebook",
			fmt.Sprintf("CreateNotebook failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if notebookId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE notebook",
			"CreateNotebook returned an empty notebook id.",
		)

		return
	}

	plan.Id = types.StringValue(notebookId)

	// Computed attributes are unknown at this point and a state cannot hold
	// unknown values. Two copies: `plan` is normalized (unknown -> null) and
	// persisted below ONLY to leave a destroyable resource in state on a
	// partial failure; the final state is written from `planned` after
	// applyTioneNotebookReadBack fills the unknowns from the read-back.
	planned := plan
	tioneNotebookNormalizeComputedUnknowns(&plan)

	// Persist the identity before waiting so a partial failure still leaves a
	// destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateNotebook is async: the write API returns the notebook id only,
	// and DescribeNotebook (the polling API named by async_info) is polled
	// until the notebook reaches the running state.
	if err := service.WaitNotebookRunning(ctx, notebookId, fwHelper.StringPointerFromValue(plan.TiProjectId), timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE notebook creation",
			fmt.Sprintf("notebook creation wait failed: %v", err),
		)

		return
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(planned.TiProjectId)

	notebookDetail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE notebook after create", err.Error())
		return
	}

	if notebookDetail == nil {
		resp.Diagnostics.AddError(
			"TI-ONE notebook not readable after create",
			fmt.Sprintf("notebook %s was created but cannot be read back", notebookId),
		)

		return
	}

	tioneNotebookApplyReadBack(ctx, &planned, notebookDetail, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TioneNotebookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TioneNotebookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	notebookId := state.Id.ValueString()

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	notebookDetail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE notebook", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The not-found judgement stays INLINE in
	// Read (RemoveResource followed by an immediate return).
	if notebookDetail == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TI-ONE notebook %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(tioneNotebookRefreshModel(ctx, &state, notebookDetail)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TioneNotebookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TioneNotebookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TioneNotebookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	notebookId := state.Id.ValueString()

	service := NewTioneService(r.Client())

	// Call ModifyNotebook only when an attribute it covers changed. A plan
	// that differs from the state in the `timeouts` block alone also reaches
	// Update; sending the write API then is a pointless no-change request.
	if tioneNotebookUpdateNeeded(&plan, &state) {
		// ModifyNotebook is an upsert-style API: every covered attribute is
		// part of the request, so a field the configuration omits (planned
		// unknown) must carry the prior state value to keep its current
		// cloud-side setting instead of silently clearing it.
		plan = tioneNotebookEffectivePlan(plan, state)

		modifyNotebookRequest := tionev20211111.NewModifyNotebookRequest()
		modifyNotebookRequest.Id = fwHelper.String(notebookId)
		modifyNotebookRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyNotebookRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
		modifyNotebookRequest.ResourceConf = tioneNotebookExpandResourceConf(ctx, plan.ResourceConf, &resp.Diagnostics)
		modifyNotebookRequest.AutoStopping = fwHelper.BoolPointerFromValue(plan.AutoStopping)
		modifyNotebookRequest.DirectInternetAccess = fwHelper.BoolPointerFromValue(plan.DirectInternetAccess)
		modifyNotebookRequest.RootAccess = fwHelper.BoolPointerFromValue(plan.RootAccess)
		modifyNotebookRequest.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
		modifyNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		modifyNotebookRequest.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
		modifyNotebookRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
		modifyNotebookRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
		modifyNotebookRequest.VolumeSizeInGB = fwHelper.Uint64PointerFromValue(plan.VolumeSizeInGB)
		modifyNotebookRequest.VolumeSourceType = fwHelper.StringPointerFromValue(plan.VolumeSourceType)
		modifyNotebookRequest.VolumeSourceCFS = tioneNotebookExpandCFSConfig(ctx, plan.VolumeSourceCFS, &resp.Diagnostics)
		modifyNotebookRequest.LogConfig = tioneNotebookExpandLogConfig(ctx, plan.LogConfig, &resp.Diagnostics)
		modifyNotebookRequest.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
		modifyNotebookRequest.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
		modifyNotebookRequest.AdditionalCodeRepoIds = fwHelper.PointersFromSet[string](ctx, plan.AdditionalCodeRepoIds, &resp.Diagnostics)
		// ModifyNotebook takes AutomaticStopTime as int64 (CreateNotebook as
		// uint64), so the int64 pointer helper is used here.
		modifyNotebookRequest.AutomaticStopTime = fwHelper.Int64PointerFromValue(plan.AutomaticStopTime)
		modifyNotebookRequest.Tags = tioneNotebookExpandTags(ctx, plan.Tags, &resp.Diagnostics)
		modifyNotebookRequest.DataConfigs = tioneNotebookExpandDataConfigs(ctx, plan.DataConfigs, &resp.Diagnostics)
		modifyNotebookRequest.ImageInfo = tioneNotebookExpandImageInfo(ctx, plan.ImageInfo, &resp.Diagnostics)
		modifyNotebookRequest.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
		modifyNotebookRequest.SSHConfig = tioneNotebookExpandSSHConfig(ctx, plan.SSHConfig, &resp.Diagnostics)
		modifyNotebookRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyNotebook(ctx, modifyNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TI-ONE notebook",
				fmt.Sprintf("ModifyNotebook failed: %v", err),
			)

			return
		}
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	notebookDetail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE notebook after update", err.Error())
		return
	}

	if notebookDetail == nil {
		resp.Diagnostics.AddError(
			"TI-ONE notebook not readable after update",
			fmt.Sprintf("notebook %s was updated but cannot be read back", notebookId),
		)

		return
	}

	plan.Id = state.Id
	tioneNotebookApplyReadBack(ctx, &plan, notebookDetail, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. DeleteNotebook is synchronous (no
// async_info), so there is no wait after the call.
func (r *TioneNotebookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TioneNotebookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	notebookId := state.Id.ValueString()

	deleteNotebookRequest := tionev20211111.NewDeleteNotebookRequest()
	deleteNotebookRequest.Id = fwHelper.String(notebookId)
	deleteNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	service := NewTioneService(r.Client())

	if err := service.DeleteNotebook(ctx, deleteNotebookRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TI-ONE notebook",
			fmt.Sprintf("DeleteNotebook failed: %v", err),
		)

		return
	}
}

// tioneNotebookUpdateNeeded reports whether any attribute covered by
// ModifyNotebook changed between the plan and the state. A planned UNKNOWN
// value is NOT a change: unknown never Equal()s the known prior state.
func tioneNotebookUpdateNeeded(plan, state *TioneNotebookResourceModel) bool {
	changed := func(a, b attr.Value) bool {
		return !a.IsUnknown() && !a.Equal(b)
	}

	return !plan.Name.Equal(state.Name) ||
		!plan.ResourceConf.Equal(state.ResourceConf) ||
		!plan.LogEnable.Equal(state.LogEnable) ||
		!plan.RootAccess.Equal(state.RootAccess) ||
		!plan.AutoStopping.Equal(state.AutoStopping) ||
		!plan.DirectInternetAccess.Equal(state.DirectInternetAccess) ||
		changed(plan.ResourceGroupId, state.ResourceGroupId) ||
		changed(plan.VolumeSizeInGB, state.VolumeSizeInGB) ||
		changed(plan.LogConfig, state.LogConfig) ||
		changed(plan.LifecycleScriptId, state.LifecycleScriptId) ||
		changed(plan.DefaultCodeRepoId, state.DefaultCodeRepoId) ||
		changed(plan.AdditionalCodeRepoIds, state.AdditionalCodeRepoIds) ||
		changed(plan.AutomaticStopTime, state.AutomaticStopTime) ||
		changed(plan.Tags, state.Tags) ||
		changed(plan.DataConfigs, state.DataConfigs) ||
		changed(plan.ImageInfo, state.ImageInfo) ||
		changed(plan.ImageType, state.ImageType) ||
		changed(plan.SSHConfig, state.SSHConfig) ||
		changed(plan.Description, state.Description)
}

// tioneNotebookEffectivePlan returns a copy of the plan where every
// Optional+Computed attribute planned unknown (the configuration omits it
// while the plan changed) is resolved to the prior state value, so the
// upsert-style ModifyNotebook request carries "keep" semantics for omitted
// fields instead of silently clearing them.
func tioneNotebookEffectivePlan(plan, state TioneNotebookResourceModel) TioneNotebookResourceModel {
	effective := plan

	if effective.ResourceGroupId.IsUnknown() {
		effective.ResourceGroupId = state.ResourceGroupId
	}
	if effective.VpcId.IsUnknown() {
		effective.VpcId = state.VpcId
	}
	if effective.SubnetId.IsUnknown() {
		effective.SubnetId = state.SubnetId
	}
	if effective.VolumeSourceType.IsUnknown() {
		effective.VolumeSourceType = state.VolumeSourceType
	}
	if effective.VolumeSizeInGB.IsUnknown() {
		effective.VolumeSizeInGB = state.VolumeSizeInGB
	}
	if effective.VolumeSourceCFS.IsUnknown() {
		effective.VolumeSourceCFS = state.VolumeSourceCFS
	}
	if effective.LogConfig.IsUnknown() {
		effective.LogConfig = state.LogConfig
	}
	if effective.LifecycleScriptId.IsUnknown() {
		effective.LifecycleScriptId = state.LifecycleScriptId
	}
	if effective.DefaultCodeRepoId.IsUnknown() {
		effective.DefaultCodeRepoId = state.DefaultCodeRepoId
	}
	if effective.AdditionalCodeRepoIds.IsUnknown() {
		effective.AdditionalCodeRepoIds = state.AdditionalCodeRepoIds
	}
	if effective.AutomaticStopTime.IsUnknown() {
		effective.AutomaticStopTime = state.AutomaticStopTime
	}
	if effective.Tags.IsUnknown() {
		effective.Tags = state.Tags
	}
	if effective.DataConfigs.IsUnknown() {
		effective.DataConfigs = state.DataConfigs
	}
	if effective.ImageInfo.IsUnknown() {
		effective.ImageInfo = state.ImageInfo
	}
	if effective.ImageType.IsUnknown() {
		effective.ImageType = state.ImageType
	}
	if effective.SSHConfig.IsUnknown() {
		effective.SSHConfig = state.SSHConfig
	}
	if effective.VolumeSourceGooseFS.IsUnknown() {
		effective.VolumeSourceGooseFS = state.VolumeSourceGooseFS
	}
	if effective.Description.IsUnknown() {
		effective.Description = state.Description
	}

	return effective
}

// tioneNotebookRefreshModel copies cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes
// visible. It is NEVER called from the apply path.
func tioneNotebookRefreshModel(ctx context.Context, m *TioneNotebookResourceModel, detail *tionev20211111.NotebookDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(detail.Name, m.Name)
	m.ChargeType = fwHelper.StringValueOrPrev(detail.ChargeType, m.ChargeType)
	m.LogEnable = fwHelper.BoolValueOrPrev(detail.LogEnable, m.LogEnable)
	m.RootAccess = fwHelper.BoolValueOrPrev(detail.RootAccess, m.RootAccess)
	m.AutoStopping = fwHelper.BoolValueOrPrev(detail.AutoStopping, m.AutoStopping)
	m.DirectInternetAccess = fwHelper.BoolValueOrPrev(detail.DirectInternetAccess, m.DirectInternetAccess)

	m.ResourceConf = tioneNotebookFlattenResourceConfOrPrev(ctx, detail.ResourceConf, m.ResourceConf, &diags)
	m.ResourceGroupId = fwHelper.StringValueOrPrev(detail.ResourceGroupId, m.ResourceGroupId)
	m.VpcId = fwHelper.StringValueOrPrev(detail.VpcId, m.VpcId)
	m.SubnetId = fwHelper.StringValueOrPrev(detail.SubnetId, m.SubnetId)
	m.VolumeSourceType = fwHelper.StringValueOrPrev(detail.VolumeSourceType, m.VolumeSourceType)
	m.VolumeSizeInGB = fwHelper.Int64ValueFromUintOrPrev(detail.VolumeSizeInGB, m.VolumeSizeInGB)
	m.VolumeSourceCFS = tioneNotebookFlattenCFSConfigOrPrev(ctx, detail.VolumeSourceCFS, m.VolumeSourceCFS, &diags)
	m.LogConfig = tioneNotebookFlattenLogConfigOrPrev(ctx, detail.LogConfig, m.LogConfig, &diags)
	m.LifecycleScriptId = fwHelper.StringValueOrPrev(detail.LifecycleScriptId, m.LifecycleScriptId)
	m.DefaultCodeRepoId = fwHelper.StringValueOrPrev(detail.DefaultCodeRepoId, m.DefaultCodeRepoId)
	m.AdditionalCodeRepoIds = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, detail.AdditionalCodeRepoIds, m.AdditionalCodeRepoIds, &diags)
	m.AutomaticStopTime = fwHelper.Int64ValueOrPrev(detail.AutomaticStopTime, m.AutomaticStopTime)
	m.Tags = tioneNotebookFlattenTagsOrPrev(ctx, detail.Tags, m.Tags, &diags)
	m.DataConfigs = tioneNotebookFlattenDataConfigsOrPrev(ctx, detail.DataConfigs, m.DataConfigs, &diags)
	m.ImageInfo = tioneNotebookFlattenImageInfoOrPrev(ctx, detail.ImageInfo, m.ImageInfo, &diags)
	m.ImageType = fwHelper.StringValueOrPrev(detail.ImageType, m.ImageType)
	m.SSHConfig = tioneNotebookFlattenSSHConfigOrPrev(ctx, detail.SSHConfig, m.SSHConfig, &diags)
	m.VolumeSourceGooseFS = tioneNotebookFlattenGooseFSOrPrev(ctx, detail.VolumeSourceGooseFS, m.VolumeSourceGooseFS, &diags)
	m.Description = fwHelper.StringValueOrPrev(detail.Description, m.Description)

	// TiProjectId (locator) and the create-only ResourceSupplyAttribute /
	// Queues are never refreshed: their state stays the user configuration.

	return diags
}

// tioneNotebookApplyReadBack merges the post-write read-back into the
// PLANNED model for Create and Update. Terraform core requires the final
// state to equal the plan wherever the plan was KNOWN, so a KNOWN planned
// value stays VERBATIM; an UNKNOWN planned value adopts the cloud value and
// is always resolved to a known value or null.
func tioneNotebookApplyReadBack(ctx context.Context, m *TioneNotebookResourceModel, detail *tionev20211111.NotebookDetail, diags *diag.Diagnostics) {
	if m.ResourceGroupId.IsUnknown() {
		m.ResourceGroupId = fwHelper.StringPointerValueOrNull(detail.ResourceGroupId)
	}
	if m.VpcId.IsUnknown() {
		m.VpcId = fwHelper.StringPointerValueOrNull(detail.VpcId)
	}
	if m.SubnetId.IsUnknown() {
		m.SubnetId = fwHelper.StringPointerValueOrNull(detail.SubnetId)
	}
	if m.VolumeSourceType.IsUnknown() {
		m.VolumeSourceType = fwHelper.StringPointerValueOrNull(detail.VolumeSourceType)
	}
	if m.VolumeSizeInGB.IsUnknown() {
		m.VolumeSizeInGB = fwHelper.Int64ValueFromUint(detail.VolumeSizeInGB)
	}
	if m.VolumeSourceCFS.IsUnknown() {
		m.VolumeSourceCFS = tioneNotebookFlattenCFSConfigOrPrev(ctx, detail.VolumeSourceCFS, types.ObjectNull(tioneNotebookCFSConfigAttrTypes), diags)
	}
	if m.LogConfig.IsUnknown() {
		m.LogConfig = tioneNotebookFlattenLogConfigOrPrev(ctx, detail.LogConfig, types.ObjectNull(tioneNotebookLogConfigAttrTypes), diags)
	}
	if m.LifecycleScriptId.IsUnknown() {
		m.LifecycleScriptId = fwHelper.StringPointerValueOrNull(detail.LifecycleScriptId)
	}
	if m.DefaultCodeRepoId.IsUnknown() {
		m.DefaultCodeRepoId = fwHelper.StringPointerValueOrNull(detail.DefaultCodeRepoId)
	}
	if m.AdditionalCodeRepoIds.IsUnknown() {
		m.AdditionalCodeRepoIds = fwHelper.SetFromPointers[string](ctx, types.StringType, detail.AdditionalCodeRepoIds, diags)
	}
	if m.AutomaticStopTime.IsUnknown() {
		m.AutomaticStopTime = fwHelper.Int64ValueOrNull(detail.AutomaticStopTime)
	}
	if m.Tags.IsUnknown() {
		m.Tags = tioneNotebookFlattenTagsOrPrev(ctx, detail.Tags, types.SetNull(tioneNotebookTagObjectType), diags)
	}
	if m.DataConfigs.IsUnknown() {
		m.DataConfigs = tioneNotebookFlattenDataConfigsOrPrev(ctx, detail.DataConfigs, types.SetNull(tioneNotebookDataConfigObjectType), diags)
	}
	if m.ImageInfo.IsUnknown() {
		m.ImageInfo = tioneNotebookFlattenImageInfoOrPrev(ctx, detail.ImageInfo, types.ObjectNull(tioneNotebookImageInfoAttrTypes), diags)
	}
	if m.ImageType.IsUnknown() {
		m.ImageType = fwHelper.StringPointerValueOrNull(detail.ImageType)
	}
	if m.SSHConfig.IsUnknown() {
		m.SSHConfig = tioneNotebookFlattenSSHConfigOrPrev(ctx, detail.SSHConfig, types.ObjectNull(tioneNotebookSSHConfigAttrTypes), diags)
	}
	if m.VolumeSourceGooseFS.IsUnknown() {
		m.VolumeSourceGooseFS = tioneNotebookFlattenGooseFSOrPrev(ctx, detail.VolumeSourceGooseFS, types.ObjectNull(tioneNotebookGooseFSAttrTypes), diags)
	}
	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(detail.Description)
	}
}

// tioneNotebookNormalizeComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func tioneNotebookNormalizeComputedUnknowns(m *TioneNotebookResourceModel) {
	if m.ResourceGroupId.IsUnknown() {
		m.ResourceGroupId = types.StringNull()
	}
	if m.VpcId.IsUnknown() {
		m.VpcId = types.StringNull()
	}
	if m.SubnetId.IsUnknown() {
		m.SubnetId = types.StringNull()
	}
	if m.VolumeSourceType.IsUnknown() {
		m.VolumeSourceType = types.StringNull()
	}
	if m.VolumeSizeInGB.IsUnknown() {
		m.VolumeSizeInGB = types.Int64Null()
	}
	if m.VolumeSourceCFS.IsUnknown() {
		m.VolumeSourceCFS = types.ObjectNull(tioneNotebookCFSConfigAttrTypes)
	}
	if m.LogConfig.IsUnknown() {
		m.LogConfig = types.ObjectNull(tioneNotebookLogConfigAttrTypes)
	}
	if m.LifecycleScriptId.IsUnknown() {
		m.LifecycleScriptId = types.StringNull()
	}
	if m.DefaultCodeRepoId.IsUnknown() {
		m.DefaultCodeRepoId = types.StringNull()
	}
	if m.AdditionalCodeRepoIds.IsUnknown() {
		m.AdditionalCodeRepoIds = types.SetNull(types.StringType)
	}
	if m.AutomaticStopTime.IsUnknown() {
		m.AutomaticStopTime = types.Int64Null()
	}
	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(tioneNotebookTagObjectType)
	}
	if m.DataConfigs.IsUnknown() {
		m.DataConfigs = types.SetNull(tioneNotebookDataConfigObjectType)
	}
	if m.ImageInfo.IsUnknown() {
		m.ImageInfo = types.ObjectNull(tioneNotebookImageInfoAttrTypes)
	}
	if m.ImageType.IsUnknown() {
		m.ImageType = types.StringNull()
	}
	if m.SSHConfig.IsUnknown() {
		m.SSHConfig = types.ObjectNull(tioneNotebookSSHConfigAttrTypes)
	}
	if m.VolumeSourceGooseFS.IsUnknown() {
		m.VolumeSourceGooseFS = types.ObjectNull(tioneNotebookGooseFSAttrTypes)
	}
	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
}

// tioneNotebookPrevObjectOrTypedNull returns prev when it carries a usable
// value and a typed null object otherwise. The zero types.Object leaked by
// zero sub models (built when the previous object was null or unknown) is
// null but carries NO attribute types (ObjectType[]), which fails the schema
// type verification with a value conversion error, so it is replaced with a
// properly typed null object.
func tioneNotebookPrevObjectOrTypedNull(prev types.Object, attrTypes map[string]attr.Type) types.Object {
	if prev.IsNull() || prev.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}

	return prev
}

// tioneNotebookAsModel decodes a nested object into its sub model; a null or
// unknown object yields the zero sub model.
// tioneNotebookNullIfAllNull records an all-null nested object as null so a
// configuration that omits the object does not plan a `{}` diff.
func tioneNotebookNullIfAllNull(value types.Object, attrTypes map[string]attr.Type) types.Object {
	if value.IsNull() || value.IsUnknown() {
		return value
	}
	for _, leaf := range value.Attributes() {
		if !leaf.IsNull() {
			return value
		}
	}

	return types.ObjectNull(attrTypes)
}

func tioneNotebookAsModel[T any](ctx context.Context, object types.Object, diags *diag.Diagnostics) T {
	var model T
	if object.IsNull() || object.IsUnknown() {
		return model
	}

	if asDiags := object.As(ctx, &model, basetypes.ObjectAsOptions{}); asDiags.HasError() {
		diags.Append(asDiags...)
	}

	return model
}

// tioneNotebookExpandResourceConf maps the `resource_conf` model onto the
// SDK struct. A null or unknown object yields nil ("do not send").
func tioneNotebookExpandResourceConf(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceConf {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookResourceConfModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	conf := &tionev20211111.ResourceConf{}
	conf.Cpu = fwHelper.Uint64PointerFromValue(model.Cpu)
	conf.Memory = fwHelper.Uint64PointerFromValue(model.Memory)
	conf.Gpu = fwHelper.Uint64PointerFromValue(model.Gpu)
	conf.GpuType = fwHelper.StringPointerFromValue(model.GpuType)
	conf.InstanceType = fwHelper.StringPointerFromValue(model.InstanceType)

	return conf
}

// tioneNotebookExpandCFSConfig maps a CFS-shaped model onto the SDK struct.
func tioneNotebookExpandCFSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookCFSConfigModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	conf := &tionev20211111.CFSConfig{}
	conf.Id = fwHelper.StringPointerFromValue(model.Id)
	conf.Path = fwHelper.StringPointerFromValue(model.Path)
	conf.MountType = fwHelper.StringPointerFromValue(model.MountType)
	conf.Protocol = fwHelper.StringPointerFromValue(model.Protocol)
	conf.IsPresetStorage = fwHelper.BoolPointerFromValue(model.IsPresetStorage)

	return conf
}

// tioneNotebookExpandLogConfig maps the `log_config` model onto the SDK
// struct.
func tioneNotebookExpandLogConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookLogConfigModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	conf := &tionev20211111.LogConfig{}
	conf.LogsetId = fwHelper.StringPointerFromValue(model.LogsetId)
	conf.TopicId = fwHelper.StringPointerFromValue(model.TopicId)

	return conf
}

// tioneNotebookExpandTags maps the `tags` set onto the SDK tag list.
func tioneNotebookExpandTags(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneNotebookTagModel
	if asDiags := set.ElementsAs(ctx, &models, false); asDiags.HasError() {
		diags.Append(asDiags...)
		return nil
	}

	tags := make([]*tionev20211111.Tag, 0, len(models))
	for _, model := range models {
		tag := &tionev20211111.Tag{}
		tag.TagKey = fwHelper.StringPointerFromValue(model.TagKey)
		tag.TagValue = fwHelper.StringPointerFromValue(model.TagValue)
		tags = append(tags, tag)
	}

	return tags
}

// tioneNotebookExpandGooseFS maps a GooseFS-shaped model onto the SDK
// struct.
func tioneNotebookExpandGooseFS(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookGooseFSModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	conf := &tionev20211111.GooseFS{}
	conf.Id = fwHelper.StringPointerFromValue(model.Id)
	conf.Type = fwHelper.StringPointerFromValue(model.Type)
	conf.Path = fwHelper.StringPointerFromValue(model.Path)
	conf.NameSpace = fwHelper.StringPointerFromValue(model.NameSpace)
	conf.MountOptions = fwHelper.StringPointerFromValue(model.MountOptions)
	conf.FuseOptions = fwHelper.StringPointerFromValue(model.FuseOptions)

	return conf
}

// tioneNotebookExpandDataConfigs maps the `data_configs` set onto the SDK
// data config list.
func tioneNotebookExpandDataConfigs(ctx context.Context, set types.Set, diags *diag.Diagnostics) []*tionev20211111.DataConfig {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}

	var models []tioneNotebookDataConfigModel
	if asDiags := set.ElementsAs(ctx, &models, false); asDiags.HasError() {
		diags.Append(asDiags...)
		return nil
	}

	dataConfigs := make([]*tionev20211111.DataConfig, 0, len(models))
	for _, model := range models {
		dataConfig := &tionev20211111.DataConfig{}
		dataConfig.MappingPath = fwHelper.StringPointerFromValue(model.MappingPath)
		dataConfig.DataSourceUsage = fwHelper.StringPointerFromValue(model.DataSourceUsage)
		dataConfig.DataSourceType = fwHelper.StringPointerFromValue(model.DataSourceType)
		if !model.DataSetSource.IsNull() && !model.DataSetSource.IsUnknown() {
			dataSetModel := tioneNotebookAsModel[tioneNotebookDataSetConfigModel](ctx, model.DataSetSource, diags)
			dataConfig.DataSetSource = &tionev20211111.DataSetConfig{
				Id: fwHelper.StringPointerFromValue(dataSetModel.Id),
			}
		}
		if !model.COSSource.IsNull() && !model.COSSource.IsUnknown() {
			cosModel := tioneNotebookAsModel[tioneNotebookCosPathInfoModel](ctx, model.COSSource, diags)
			dataConfig.COSSource = &tionev20211111.CosPathInfo{
				Bucket:      fwHelper.StringPointerFromValue(cosModel.Bucket),
				Region:      fwHelper.StringPointerFromValue(cosModel.Region),
				Paths:       fwHelper.PointersFromSet[string](ctx, cosModel.Paths, diags),
				MountParams: fwHelper.StringPointerFromValue(cosModel.MountParams),
			}
		}
		dataConfig.CFSSource = tioneNotebookExpandCFSConfig(ctx, model.CFSSource, diags)
		if !model.HDFSSource.IsNull() && !model.HDFSSource.IsUnknown() {
			hdfsModel := tioneNotebookAsModel[tioneNotebookHDFSConfigModel](ctx, model.HDFSSource, diags)
			dataConfig.HDFSSource = &tionev20211111.HDFSConfig{
				Id:   fwHelper.StringPointerFromValue(hdfsModel.Id),
				Path: fwHelper.StringPointerFromValue(hdfsModel.Path),
			}
		}
		dataConfig.GooseFSSource = tioneNotebookExpandGooseFS(ctx, model.GooseFSSource, diags)
		if !model.CFSTurboSource.IsNull() && !model.CFSTurboSource.IsUnknown() {
			cfsTurboModel := tioneNotebookAsModel[tioneNotebookCFSTurboModel](ctx, model.CFSTurboSource, diags)
			dataConfig.CFSTurboSource = &tionev20211111.CFSTurbo{
				Id:   fwHelper.StringPointerFromValue(cfsTurboModel.Id),
				Path: fwHelper.StringPointerFromValue(cfsTurboModel.Path),
			}
		}
		if !model.LocalDiskSource.IsNull() && !model.LocalDiskSource.IsUnknown() {
			localDiskModel := tioneNotebookAsModel[tioneNotebookLocalDiskModel](ctx, model.LocalDiskSource, diags)
			dataConfig.LocalDiskSource = &tionev20211111.LocalDisk{
				InstanceId: fwHelper.StringPointerFromValue(localDiskModel.InstanceId),
				LocalPath:  fwHelper.StringPointerFromValue(localDiskModel.LocalPath),
			}
		}
		if !model.CBSSource.IsNull() && !model.CBSSource.IsUnknown() {
			cbsModel := tioneNotebookAsModel[tioneNotebookCBSConfigModel](ctx, model.CBSSource, diags)
			dataConfig.CBSSource = &tionev20211111.CBSConfig{
				VolumeSizeInGB: fwHelper.Int64PointerFromValue(cbsModel.VolumeSizeInGB),
			}
		}
		if !model.HostPathSource.IsNull() && !model.HostPathSource.IsUnknown() {
			hostPathModel := tioneNotebookAsModel[tioneNotebookHostPathModel](ctx, model.HostPathSource, diags)
			dataConfig.HostPathSource = &tionev20211111.HostPath{
				Path: fwHelper.StringPointerFromValue(hostPathModel.Path),
			}
		}
		if !model.PublicDataSource.IsNull() && !model.PublicDataSource.IsUnknown() {
			publicModel := tioneNotebookAsModel[tioneNotebookPublicDataSourceModel](ctx, model.PublicDataSource, diags)
			dataConfig.PublicDataSource = &tionev20211111.PublicDataSourceFS{
				DataSourceId: fwHelper.StringPointerFromValue(publicModel.DataSourceId),
				SubPath:      fwHelper.StringPointerFromValue(publicModel.SubPath),
			}
		}
		dataConfig.ReadOnly = fwHelper.BoolPointerFromValue(model.ReadOnly)
		dataConfigs = append(dataConfigs, dataConfig)
	}

	if diags.HasError() {
		return nil
	}

	return dataConfigs
}

// tioneNotebookExpandImageInfo maps the `image_info` model onto the SDK
// struct.
func tioneNotebookExpandImageInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookImageInfoModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	imageInfo := &tionev20211111.ImageInfo{}
	imageInfo.ImageType = fwHelper.StringPointerFromValue(model.ImageType)
	imageInfo.ImageUrl = fwHelper.StringPointerFromValue(model.ImageUrl)
	imageInfo.RegistryRegion = fwHelper.StringPointerFromValue(model.RegistryRegion)
	imageInfo.RegistryId = fwHelper.StringPointerFromValue(model.RegistryId)
	imageInfo.AllowSaveAllContent = fwHelper.BoolPointerFromValue(model.AllowSaveAllContent)
	imageInfo.ImageName = fwHelper.StringPointerFromValue(model.ImageName)
	imageInfo.SupportDataPipeline = fwHelper.BoolPointerFromValue(model.SupportDataPipeline)
	if !model.ImageSecret.IsNull() && !model.ImageSecret.IsUnknown() {
		secretModel := tioneNotebookAsModel[tioneNotebookImageSecretModel](ctx, model.ImageSecret, diags)
		imageInfo.ImageSecret = &tionev20211111.ImageSecret{
			KeyId:    fwHelper.StringPointerFromValue(secretModel.KeyId),
			Username: fwHelper.StringPointerFromValue(secretModel.Username),
			Password: fwHelper.StringPointerFromValue(secretModel.Password),
			SecretId: fwHelper.StringPointerFromValue(secretModel.SecretId),
		}
	}

	return imageInfo
}

// tioneNotebookExpandSSHConfig maps the `ssh_config` model onto the SDK
// struct.
func tioneNotebookExpandSSHConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.SSHConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookSSHConfigModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	sshConfig := &tionev20211111.SSHConfig{}
	sshConfig.Enable = fwHelper.BoolPointerFromValue(model.Enable)
	sshConfig.PublicKey = fwHelper.StringPointerFromValue(model.PublicKey)
	sshConfig.Port = fwHelper.Int64PointerFromValue(model.Port)

	return sshConfig
}

// tioneNotebookExpandResourceSupplyAttribute maps the
// `resource_supply_attribute` model onto the SDK struct.
func tioneNotebookExpandResourceSupplyAttribute(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	model := tioneNotebookAsModel[tioneNotebookResourceSupplyAttributeModel](ctx, object, diags)
	if diags.HasError() {
		return nil
	}

	attribute := &tionev20211111.ResourceSupplyAttribute{}
	attribute.SupplyType = fwHelper.StringPointerFromValue(model.SupplyType)
	attribute.ClusterType = fwHelper.StringPointerFromValue(model.ClusterType)

	return attribute
}

// tioneNotebookFlattenResourceConfOrPrev flattens the SDK ResourceConf into
// the nested object. A cloud-omitted value keeps the previous state value;
// the apply path passes a null prev so the cloud omission becomes null.
func tioneNotebookFlattenResourceConfOrPrev(ctx context.Context, conf *tionev20211111.ResourceConf, prev types.Object, diags *diag.Diagnostics) types.Object {
	if conf == nil {
		return prev
	}

	prevModel := tioneNotebookAsModel[tioneNotebookResourceConfModel](ctx, prev, diags)

	model := tioneNotebookResourceConfModel{
		Cpu:          fwHelper.Int64ValueFromUintOrPrev(conf.Cpu, prevModel.Cpu),
		Memory:       fwHelper.Int64ValueFromUintOrPrev(conf.Memory, prevModel.Memory),
		Gpu:          fwHelper.Int64ValueFromUintOrPrev(conf.Gpu, prevModel.Gpu),
		GpuType:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.GpuType, prevModel.GpuType).ValueString()),
		InstanceType: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.InstanceType, prevModel.InstanceType).ValueString()),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookResourceConfAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookResourceConfAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookResourceConfAttrTypes)
}

// tioneNotebookFlattenCFSConfigOrPrev flattens a CFS-shaped SDK struct into
// the nested object.
func tioneNotebookFlattenCFSConfigOrPrev(ctx context.Context, conf *tionev20211111.CFSConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if conf == nil {
		return tioneNotebookPrevObjectOrTypedNull(prev, tioneNotebookCFSConfigAttrTypes)
	}

	prevModel := tioneNotebookAsModel[tioneNotebookCFSConfigModel](ctx, prev, diags)

	model := tioneNotebookCFSConfigModel{
		Id:              fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Id, prevModel.Id).ValueString()),
		Path:            fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Path, prevModel.Path).ValueString()),
		MountType:       fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.MountType, prevModel.MountType).ValueString()),
		Protocol:        fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Protocol, prevModel.Protocol).ValueString()),
		IsPresetStorage: fwHelper.BoolValueOrPrev(conf.IsPresetStorage, prevModel.IsPresetStorage),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookCFSConfigAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookCFSConfigAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookCFSConfigAttrTypes)
}

// tioneNotebookFlattenLogConfigOrPrev flattens the SDK LogConfig into the
// nested object.
func tioneNotebookFlattenLogConfigOrPrev(ctx context.Context, conf *tionev20211111.LogConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if conf == nil {
		return prev
	}

	prevModel := tioneNotebookAsModel[tioneNotebookLogConfigModel](ctx, prev, diags)

	model := tioneNotebookLogConfigModel{
		LogsetId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.LogsetId, prevModel.LogsetId).ValueString()),
		TopicId:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.TopicId, prevModel.TopicId).ValueString()),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookLogConfigAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookLogConfigAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookLogConfigAttrTypes)
}

// tioneNotebookFlattenTagsOrPrev flattens the SDK tag list into the nested
// set. Cloud omission keeps the previous state value; an empty cloud answer
// with an unset previous value stays null to avoid "was null, but now []".
func tioneNotebookFlattenTagsOrPrev(ctx context.Context, tags []*tionev20211111.Tag, prev types.Set, diags *diag.Diagnostics) types.Set {
	if tags == nil {
		return prev
	}

	var prevModels []tioneNotebookTagModel
	if !prev.IsNull() && !prev.IsUnknown() {
		if asDiags := prev.ElementsAs(ctx, &prevModels, false); asDiags.HasError() {
			diags.Append(asDiags...)
			return types.SetNull(tioneNotebookTagObjectType)
		}
	}

	if len(tags) == 0 && len(prevModels) == 0 {
		return types.SetNull(tioneNotebookTagObjectType)
	}

	models := make([]tioneNotebookTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		var prevModel tioneNotebookTagModel
		if tag.TagKey != nil {
			for _, candidate := range prevModels {
				if candidate.TagKey.Equal(fwHelper.StringPointerValueOrNull(tag.TagKey)) {
					prevModel = candidate
					break
				}
			}
		}

		models = append(models, tioneNotebookTagModel{
			TagKey:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(tag.TagKey, prevModel.TagKey).ValueString()),
			TagValue: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(tag.TagValue, prevModel.TagValue).ValueString()),
		})
	}

	value, valueDiags := types.SetValueFrom(ctx, tioneNotebookTagObjectType, models)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.SetNull(tioneNotebookTagObjectType)
	}

	return value
}

// tioneNotebookFlattenGooseFSOrPrev flattens a GooseFS-shaped SDK struct
// into the nested object.
func tioneNotebookFlattenGooseFSOrPrev(ctx context.Context, conf *tionev20211111.GooseFS, prev types.Object, diags *diag.Diagnostics) types.Object {
	if conf == nil {
		return tioneNotebookPrevObjectOrTypedNull(prev, tioneNotebookGooseFSAttrTypes)
	}

	prevModel := tioneNotebookAsModel[tioneNotebookGooseFSModel](ctx, prev, diags)

	model := tioneNotebookGooseFSModel{
		Id:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Id, prevModel.Id).ValueString()),
		Type:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Type, prevModel.Type).ValueString()),
		Path:         fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.Path, prevModel.Path).ValueString()),
		NameSpace:    fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.NameSpace, prevModel.NameSpace).ValueString()),
		MountOptions: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.MountOptions, prevModel.MountOptions).ValueString()),
		FuseOptions:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(conf.FuseOptions, prevModel.FuseOptions).ValueString()),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookGooseFSAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookGooseFSAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookGooseFSAttrTypes)
}

// tioneNotebookFlattenDataConfigsOrPrev flattens the SDK data config list
// into the nested set, mirroring the tag flatten semantics.
func tioneNotebookFlattenDataConfigsOrPrev(ctx context.Context, dataConfigs []*tionev20211111.DataConfig, prev types.Set, diags *diag.Diagnostics) types.Set {
	if dataConfigs == nil {
		return prev
	}

	var prevModels []tioneNotebookDataConfigModel
	if !prev.IsNull() && !prev.IsUnknown() {
		if asDiags := prev.ElementsAs(ctx, &prevModels, false); asDiags.HasError() {
			diags.Append(asDiags...)
			return types.SetNull(tioneNotebookDataConfigObjectType)
		}
	}

	if len(dataConfigs) == 0 && len(prevModels) == 0 {
		return types.SetNull(tioneNotebookDataConfigObjectType)
	}

	models := make([]tioneNotebookDataConfigModel, 0, len(dataConfigs))
	for _, dataConfig := range dataConfigs {
		if dataConfig == nil {
			continue
		}

		var prevModel tioneNotebookDataConfigModel
		if dataConfig.MappingPath != nil {
			for _, candidate := range prevModels {
				if candidate.MappingPath.Equal(fwHelper.StringPointerValueOrNull(dataConfig.MappingPath)) {
					prevModel = candidate
					break
				}
			}
		}

		model := tioneNotebookDataConfigModel{
			MappingPath:     fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.MappingPath, prevModel.MappingPath).ValueString()),
			DataSourceUsage: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.DataSourceUsage, prevModel.DataSourceUsage).ValueString()),
			DataSourceType:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.DataSourceType, prevModel.DataSourceType).ValueString()),
			ReadOnly:        fwHelper.BoolValueOrPrev(dataConfig.ReadOnly, prevModel.ReadOnly),
		}

		if dataConfig.DataSetSource != nil {
			var prevSubModel tioneNotebookDataSetConfigModel
			if !prevModel.DataSetSource.IsNull() && !prevModel.DataSetSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookDataSetConfigModel](ctx, prevModel.DataSetSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookDataSetConfigAttrTypes, tioneNotebookDataSetConfigModel{
				Id: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.DataSetSource.Id, prevSubModel.Id).ValueString()),
			})
			diags.Append(subDiags...)
			model.DataSetSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookDataSetConfigAttrTypes)
		} else {
			model.DataSetSource = tioneNotebookPrevObjectOrTypedNull(prevModel.DataSetSource, tioneNotebookDataSetConfigAttrTypes)
		}

		if dataConfig.COSSource != nil {
			var prevSubModel tioneNotebookCosPathInfoModel
			if !prevModel.COSSource.IsNull() && !prevModel.COSSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookCosPathInfoModel](ctx, prevModel.COSSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookCosPathInfoAttrTypes, tioneNotebookCosPathInfoModel{
				Bucket:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.COSSource.Bucket, prevSubModel.Bucket).ValueString()),
				Region:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.COSSource.Region, prevSubModel.Region).ValueString()),
				Paths:       fwHelper.SetFromPointersOrPrev(ctx, types.StringType, dataConfig.COSSource.Paths, prevSubModel.Paths, diags),
				MountParams: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.COSSource.MountParams, prevSubModel.MountParams).ValueString()),
			})
			diags.Append(subDiags...)
			model.COSSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookCosPathInfoAttrTypes)
		} else {
			model.COSSource = tioneNotebookPrevObjectOrTypedNull(prevModel.COSSource, tioneNotebookCosPathInfoAttrTypes)
		}

		model.CFSSource = tioneNotebookFlattenCFSConfigOrPrev(ctx, dataConfig.CFSSource, prevModel.CFSSource, diags)

		if dataConfig.HDFSSource != nil {
			var prevSubModel tioneNotebookHDFSConfigModel
			if !prevModel.HDFSSource.IsNull() && !prevModel.HDFSSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookHDFSConfigModel](ctx, prevModel.HDFSSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookHDFSConfigAttrTypes, tioneNotebookHDFSConfigModel{
				Id:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.HDFSSource.Id, prevSubModel.Id).ValueString()),
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.HDFSSource.Path, prevSubModel.Path).ValueString()),
			})
			diags.Append(subDiags...)
			model.HDFSSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookHDFSConfigAttrTypes)
		} else {
			model.HDFSSource = tioneNotebookPrevObjectOrTypedNull(prevModel.HDFSSource, tioneNotebookHDFSConfigAttrTypes)
		}

		model.GooseFSSource = tioneNotebookFlattenGooseFSOrPrev(ctx, dataConfig.GooseFSSource, prevModel.GooseFSSource, diags)

		if dataConfig.CFSTurboSource != nil {
			var prevSubModel tioneNotebookCFSTurboModel
			if !prevModel.CFSTurboSource.IsNull() && !prevModel.CFSTurboSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookCFSTurboModel](ctx, prevModel.CFSTurboSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookCFSTurboAttrTypes, tioneNotebookCFSTurboModel{
				Id:   fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.CFSTurboSource.Id, prevSubModel.Id).ValueString()),
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.CFSTurboSource.Path, prevSubModel.Path).ValueString()),
			})
			diags.Append(subDiags...)
			model.CFSTurboSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookCFSTurboAttrTypes)
		} else {
			model.CFSTurboSource = tioneNotebookPrevObjectOrTypedNull(prevModel.CFSTurboSource, tioneNotebookCFSTurboAttrTypes)
		}

		if dataConfig.LocalDiskSource != nil {
			var prevSubModel tioneNotebookLocalDiskModel
			if !prevModel.LocalDiskSource.IsNull() && !prevModel.LocalDiskSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookLocalDiskModel](ctx, prevModel.LocalDiskSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookLocalDiskAttrTypes, tioneNotebookLocalDiskModel{
				InstanceId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.LocalDiskSource.InstanceId, prevSubModel.InstanceId).ValueString()),
				LocalPath:  fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.LocalDiskSource.LocalPath, prevSubModel.LocalPath).ValueString()),
			})
			diags.Append(subDiags...)
			model.LocalDiskSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookLocalDiskAttrTypes)
		} else {
			model.LocalDiskSource = tioneNotebookPrevObjectOrTypedNull(prevModel.LocalDiskSource, tioneNotebookLocalDiskAttrTypes)
		}

		if dataConfig.CBSSource != nil {
			var prevSubModel tioneNotebookCBSConfigModel
			if !prevModel.CBSSource.IsNull() && !prevModel.CBSSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookCBSConfigModel](ctx, prevModel.CBSSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookCBSConfigAttrTypes, tioneNotebookCBSConfigModel{
				VolumeSizeInGB: fwHelper.Int64ValueOrPrev(dataConfig.CBSSource.VolumeSizeInGB, prevSubModel.VolumeSizeInGB),
			})
			diags.Append(subDiags...)
			model.CBSSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookCBSConfigAttrTypes)
		} else {
			model.CBSSource = tioneNotebookPrevObjectOrTypedNull(prevModel.CBSSource, tioneNotebookCBSConfigAttrTypes)
		}

		if dataConfig.HostPathSource != nil {
			var prevSubModel tioneNotebookHostPathModel
			if !prevModel.HostPathSource.IsNull() && !prevModel.HostPathSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookHostPathModel](ctx, prevModel.HostPathSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookHostPathAttrTypes, tioneNotebookHostPathModel{
				Path: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.HostPathSource.Path, prevSubModel.Path).ValueString()),
			})
			diags.Append(subDiags...)
			model.HostPathSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookHostPathAttrTypes)
		} else {
			model.HostPathSource = tioneNotebookPrevObjectOrTypedNull(prevModel.HostPathSource, tioneNotebookHostPathAttrTypes)
		}

		if dataConfig.PublicDataSource != nil {
			var prevSubModel tioneNotebookPublicDataSourceModel
			if !prevModel.PublicDataSource.IsNull() && !prevModel.PublicDataSource.IsUnknown() {
				prevSubModel = tioneNotebookAsModel[tioneNotebookPublicDataSourceModel](ctx, prevModel.PublicDataSource, diags)
			}
			subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookPublicDataSourceAttrTypes, tioneNotebookPublicDataSourceModel{
				DataSourceId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.PublicDataSource.DataSourceId, prevSubModel.DataSourceId).ValueString()),
				SubPath:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(dataConfig.PublicDataSource.SubPath, prevSubModel.SubPath).ValueString()),
			})
			diags.Append(subDiags...)
			model.PublicDataSource = tioneNotebookNullIfAllNull(subValue, tioneNotebookPublicDataSourceAttrTypes)
		} else {
			model.PublicDataSource = tioneNotebookPrevObjectOrTypedNull(prevModel.PublicDataSource, tioneNotebookPublicDataSourceAttrTypes)
		}

		models = append(models, model)
	}

	if diags.HasError() {
		return types.SetNull(tioneNotebookDataConfigObjectType)
	}

	value, valueDiags := types.SetValueFrom(ctx, tioneNotebookDataConfigObjectType, models)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.SetNull(tioneNotebookDataConfigObjectType)
	}

	return value
}

// tioneNotebookFlattenImageInfoOrPrev flattens the SDK ImageInfo into the
// nested object.
func tioneNotebookFlattenImageInfoOrPrev(ctx context.Context, imageInfo *tionev20211111.ImageInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if imageInfo == nil {
		return prev
	}

	prevModel := tioneNotebookAsModel[tioneNotebookImageInfoModel](ctx, prev, diags)

	model := tioneNotebookImageInfoModel{
		ImageType:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageType, prevModel.ImageType).ValueString()),
		ImageUrl:            fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageUrl, prevModel.ImageUrl).ValueString()),
		RegistryRegion:      fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.RegistryRegion, prevModel.RegistryRegion).ValueString()),
		RegistryId:          fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.RegistryId, prevModel.RegistryId).ValueString()),
		AllowSaveAllContent: fwHelper.BoolValueOrPrev(imageInfo.AllowSaveAllContent, prevModel.AllowSaveAllContent),
		ImageName:           fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageName, prevModel.ImageName).ValueString()),
		SupportDataPipeline: fwHelper.BoolValueOrPrev(imageInfo.SupportDataPipeline, prevModel.SupportDataPipeline),
	}

	if imageInfo.ImageSecret != nil {
		var prevSubModel tioneNotebookImageSecretModel
		if !prevModel.ImageSecret.IsNull() && !prevModel.ImageSecret.IsUnknown() {
			prevSubModel = tioneNotebookAsModel[tioneNotebookImageSecretModel](ctx, prevModel.ImageSecret, diags)
		}
		subValue, subDiags := types.ObjectValueFrom(ctx, tioneNotebookImageSecretAttrTypes, tioneNotebookImageSecretModel{
			KeyId:    fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageSecret.KeyId, prevSubModel.KeyId).ValueString()),
			Username: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageSecret.Username, prevSubModel.Username).ValueString()),
			Password: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageSecret.Password, prevSubModel.Password).ValueString()),
			SecretId: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(imageInfo.ImageSecret.SecretId, prevSubModel.SecretId).ValueString()),
		})
		diags.Append(subDiags...)
		model.ImageSecret = tioneNotebookNullIfAllNull(subValue, tioneNotebookImageSecretAttrTypes)
	} else {
		model.ImageSecret = tioneNotebookPrevObjectOrTypedNull(prevModel.ImageSecret, tioneNotebookImageSecretAttrTypes)
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookImageInfoAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookImageInfoAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookImageInfoAttrTypes)
}

// tioneNotebookFlattenSSHConfigOrPrev flattens the SDK SSHConfig into the
// nested object. Only the user-configurable sub fields are exposed.
func tioneNotebookFlattenSSHConfigOrPrev(ctx context.Context, sshConfig *tionev20211111.SSHConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if sshConfig == nil {
		return prev
	}

	prevModel := tioneNotebookAsModel[tioneNotebookSSHConfigModel](ctx, prev, diags)

	model := tioneNotebookSSHConfigModel{
		Enable:    fwHelper.BoolValueOrPrev(sshConfig.Enable, prevModel.Enable),
		PublicKey: fwHelper.StringValueOrNull(fwHelper.StringValueOrPrev(sshConfig.PublicKey, prevModel.PublicKey).ValueString()),
		Port:      fwHelper.Int64ValueOrPrev(sshConfig.Port, prevModel.Port),
	}

	value, valueDiags := types.ObjectValueFrom(ctx, tioneNotebookSSHConfigAttrTypes, model)
	diags.Append(valueDiags...)
	if diags.HasError() {
		return types.ObjectNull(tioneNotebookSSHConfigAttrTypes)
	}

	return tioneNotebookNullIfAllNull(value, tioneNotebookSSHConfigAttrTypes)
}
