package tione

import (
	"context"
	"fmt"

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

// TioneNotebookResourceModel maps the schema attributes; each attribute
// appears exactly once. Keep the fields in the schema order.
type TioneNotebookResourceModel struct {
	Id                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	ChargeType            types.String `tfsdk:"charge_type"`
	ResourceConf          types.Object `tfsdk:"resource_conf"`
	LogEnable             types.Bool   `tfsdk:"log_enable"`
	RootAccess            types.Bool   `tfsdk:"root_access"`
	AutoStopping          types.Bool   `tfsdk:"auto_stopping"`
	DirectInternetAccess  types.Bool   `tfsdk:"direct_internet_access"`
	TiProjectId           types.String `tfsdk:"ti_project_id"`
	ResourceGroupId       types.String `tfsdk:"resource_group_id"`
	VpcId                 types.String `tfsdk:"vpc_id"`
	SubnetId              types.String `tfsdk:"subnet_id"`
	VolumeSourceType      types.String `tfsdk:"volume_source_type"`
	VolumeSizeInGB        types.Int64  `tfsdk:"volume_size_in_gb"`
	VolumeSourceCFS       types.Object `tfsdk:"volume_source_cfs"`
	LogConfig             types.Object `tfsdk:"log_config"`
	LifecycleScriptId     types.String `tfsdk:"lifecycle_script_id"`
	DefaultCodeRepoId     types.String `tfsdk:"default_code_repo_id"`
	AdditionalCodeRepoIds types.Set    `tfsdk:"additional_code_repo_ids"`
	AutomaticStopTime     types.Int64  `tfsdk:"automatic_stop_time"`
	Tags                  types.Set    `tfsdk:"tags"`
	DataConfigs           types.Set    `tfsdk:"data_configs"`
	ImageInfo             types.Object `tfsdk:"image_info"`
	ImageType             types.String `tfsdk:"image_type"`
	SSHConfig             types.Object `tfsdk:"ssh_config"`
	VolumeSourceGooseFS   types.Object `tfsdk:"volume_source_goose_fs"`
	Description           types.String `tfsdk:"description"`
	ResourceSupplyAttr    types.Object `tfsdk:"resource_supply_attribute"`
	Queues                types.Set    `tfsdk:"queues"`
	Envs                  types.Set    `tfsdk:"envs"`
}

// tioneNotebookResourceConfModel maps the nested resource_conf object.
type tioneNotebookResourceConfModel struct {
	Cpu          types.Int64  `tfsdk:"cpu"`
	Memory       types.Int64  `tfsdk:"memory"`
	Gpu          types.Int64  `tfsdk:"gpu"`
	GpuType      types.String `tfsdk:"gpu_type"`
	InstanceType types.String `tfsdk:"instance_type"`
}

// tioneNotebookResourceConfAttrTypes mirrors the attribute types of the
// resource_conf object declared by the resource schema.
var tioneNotebookResourceConfAttrTypes = map[string]attr.Type{
	"cpu":           types.Int64Type,
	"memory":        types.Int64Type,
	"gpu":           types.Int64Type,
	"gpu_type":      types.StringType,
	"instance_type": types.StringType,
}

// tioneNotebookCFSConfigModel maps the nested CFS storage configuration
// object (volume_source_cfs and data_configs[].cfs_source).
type tioneNotebookCFSConfigModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// tioneNotebookCFSConfigAttrTypes mirrors the attribute types of the CFS
// storage configuration object.
var tioneNotebookCFSConfigAttrTypes = map[string]attr.Type{
	"id":                types.StringType,
	"path":              types.StringType,
	"mount_type":        types.StringType,
	"protocol":          types.StringType,
	"is_preset_storage": types.BoolType,
}

// tioneNotebookLogConfigModel maps the nested log_config object.
type tioneNotebookLogConfigModel struct {
	LogsetId types.String `tfsdk:"logset_id"`
	TopicId  types.String `tfsdk:"topic_id"`
}

// tioneNotebookLogConfigAttrTypes mirrors the attribute types of the
// log_config object.
var tioneNotebookLogConfigAttrTypes = map[string]attr.Type{
	"logset_id": types.StringType,
	"topic_id":  types.StringType,
}

// tioneNotebookTagModel maps the elements of the tags set.
type tioneNotebookTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// tioneNotebookTagAttrTypes mirrors the attribute types of a tags element.
var tioneNotebookTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// tioneNotebookGooseFSModel maps the nested GooseFS storage configuration
// object (volume_source_goose_fs and data_configs[].goosefs_source).
type tioneNotebookGooseFSModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// tioneNotebookGooseFSAttrTypes mirrors the attribute types of the GooseFS
// storage configuration object.
var tioneNotebookGooseFSAttrTypes = map[string]attr.Type{
	"id":            types.StringType,
	"type":          types.StringType,
	"path":          types.StringType,
	"name_space":    types.StringType,
	"mount_options": types.StringType,
	"fuse_options":  types.StringType,
}

// tioneNotebookDataSetSourceModel maps the nested data_set_source object.
type tioneNotebookDataSetSourceModel struct {
	Id types.String `tfsdk:"id"`
}

// tioneNotebookDataSetSourceAttrTypes mirrors the attribute types of the
// data_set_source object.
var tioneNotebookDataSetSourceAttrTypes = map[string]attr.Type{
	"id": types.StringType,
}

// tioneNotebookCOSSourceModel maps the nested cos_source object.
type tioneNotebookCOSSourceModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.List   `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// tioneNotebookCOSSourceAttrTypes mirrors the attribute types of the
// cos_source object.
var tioneNotebookCOSSourceAttrTypes = map[string]attr.Type{
	"bucket":       types.StringType,
	"region":       types.StringType,
	"paths":        types.ListType{ElemType: types.StringType},
	"mount_params": types.StringType,
}

// tioneNotebookHDFSSourceModel maps the nested hdfs_source object.
type tioneNotebookHDFSSourceModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneNotebookHDFSSourceAttrTypes mirrors the attribute types of the
// hdfs_source object.
var tioneNotebookHDFSSourceAttrTypes = map[string]attr.Type{
	"id":   types.StringType,
	"path": types.StringType,
}

// tioneNotebookCFSTurboSourceModel maps the nested cfs_turbo_source object.
type tioneNotebookCFSTurboSourceModel struct {
	Id   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
}

// tioneNotebookCFSTurboSourceAttrTypes mirrors the attribute types of the
// cfs_turbo_source object.
var tioneNotebookCFSTurboSourceAttrTypes = map[string]attr.Type{
	"id":   types.StringType,
	"path": types.StringType,
}

// tioneNotebookLocalDiskSourceModel maps the nested local_disk_source object.
type tioneNotebookLocalDiskSourceModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	LocalPath  types.String `tfsdk:"local_path"`
}

// tioneNotebookLocalDiskSourceAttrTypes mirrors the attribute types of the
// local_disk_source object.
var tioneNotebookLocalDiskSourceAttrTypes = map[string]attr.Type{
	"instance_id": types.StringType,
	"local_path":  types.StringType,
}

// tioneNotebookCBSSourceModel maps the nested cbs_source object.
type tioneNotebookCBSSourceModel struct {
	VolumeSizeInGB types.Int64 `tfsdk:"volume_size_in_gb"`
}

// tioneNotebookCBSSourceAttrTypes mirrors the attribute types of the
// cbs_source object.
var tioneNotebookCBSSourceAttrTypes = map[string]attr.Type{
	"volume_size_in_gb": types.Int64Type,
}

// tioneNotebookHostPathSourceModel maps the nested host_path_source object.
type tioneNotebookHostPathSourceModel struct {
	Path types.String `tfsdk:"path"`
}

// tioneNotebookHostPathSourceAttrTypes mirrors the attribute types of the
// host_path_source object.
var tioneNotebookHostPathSourceAttrTypes = map[string]attr.Type{
	"path": types.StringType,
}

// tioneNotebookPublicDataSourceModel maps the nested public_data_source
// object.
type tioneNotebookPublicDataSourceModel struct {
	DataSourceId types.String `tfsdk:"data_source_id"`
	SubPath      types.String `tfsdk:"sub_path"`
}

// tioneNotebookPublicDataSourceAttrTypes mirrors the attribute types of the
// public_data_source object.
var tioneNotebookPublicDataSourceAttrTypes = map[string]attr.Type{
	"data_source_id": types.StringType,
	"sub_path":       types.StringType,
}

// tioneNotebookDataConfigModel maps the elements of the data_configs set.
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

// tioneNotebookDataConfigAttrTypes mirrors the attribute types of a
// data_configs element.
var tioneNotebookDataConfigAttrTypes = map[string]attr.Type{
	"mapping_path":       types.StringType,
	"data_source_usage":  types.StringType,
	"data_source_type":   types.StringType,
	"data_set_source":    types.ObjectType{AttrTypes: tioneNotebookDataSetSourceAttrTypes},
	"cos_source":         types.ObjectType{AttrTypes: tioneNotebookCOSSourceAttrTypes},
	"cfs_source":         types.ObjectType{AttrTypes: tioneNotebookCFSConfigAttrTypes},
	"hdfs_source":        types.ObjectType{AttrTypes: tioneNotebookHDFSSourceAttrTypes},
	"goosefs_source":     types.ObjectType{AttrTypes: tioneNotebookGooseFSAttrTypes},
	"cfs_turbo_source":   types.ObjectType{AttrTypes: tioneNotebookCFSTurboSourceAttrTypes},
	"local_disk_source":  types.ObjectType{AttrTypes: tioneNotebookLocalDiskSourceAttrTypes},
	"cbs_source":         types.ObjectType{AttrTypes: tioneNotebookCBSSourceAttrTypes},
	"host_path_source":   types.ObjectType{AttrTypes: tioneNotebookHostPathSourceAttrTypes},
	"public_data_source": types.ObjectType{AttrTypes: tioneNotebookPublicDataSourceAttrTypes},
	"read_only":          types.BoolType,
}

// tioneNotebookImageSecretModel maps the nested image_secret object.
type tioneNotebookImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// tioneNotebookImageSecretAttrTypes mirrors the attribute types of the
// image_secret object.
var tioneNotebookImageSecretAttrTypes = map[string]attr.Type{
	"key_id":    types.StringType,
	"username":  types.StringType,
	"password":  types.StringType,
	"secret_id": types.StringType,
}

// tioneNotebookImageInfoModel maps the nested image_info object.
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

// tioneNotebookImageInfoAttrTypes mirrors the attribute types of the
// image_info object.
var tioneNotebookImageInfoAttrTypes = map[string]attr.Type{
	"image_type":             types.StringType,
	"image_url":              types.StringType,
	"registry_region":        types.StringType,
	"registry_id":            types.StringType,
	"allow_save_all_content": types.BoolType,
	"image_name":             types.StringType,
	"support_data_pipeline":  types.BoolType,
	"image_secret":           types.ObjectType{AttrTypes: tioneNotebookImageSecretAttrTypes},
}

// tioneNotebookSSHConfigModel maps the nested ssh_config object. Only the
// input-relevant subfields are exposed; login_command, is_address_changed
// and pod_ssh_info are describe-side outputs and are not part of the write
// requests.
type tioneNotebookSSHConfigModel struct {
	Enable    types.Bool   `tfsdk:"enable"`
	PublicKey types.String `tfsdk:"public_key"`
	Port      types.Int64  `tfsdk:"port"`
}

// tioneNotebookSSHConfigAttrTypes mirrors the attribute types of the
// ssh_config object.
var tioneNotebookSSHConfigAttrTypes = map[string]attr.Type{
	"enable":     types.BoolType,
	"public_key": types.StringType,
	"port":       types.Int64Type,
}

// tioneNotebookResourceSupplyAttributeModel maps the nested
// resource_supply_attribute object.
type tioneNotebookResourceSupplyAttributeModel struct {
	SupplyType  types.String `tfsdk:"supply_type"`
	ClusterType types.String `tfsdk:"cluster_type"`
}

// tioneNotebookEnvVarModel maps the elements of the envs set.
type tioneNotebookEnvVarModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

func (r *TioneNotebookResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_notebook"
}

func (r *TioneNotebookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TIONE notebook.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the notebook, up to 60 characters. Only Chinese and English characters, digits, underscore `_` and hyphen `-` are supported, and it can only start with a Chinese or English character or a digit.",
			},
			"charge_type": schema.StringAttribute{
				Required:    true,
				Description: "Billing mode of compute resources. Valid values: PREPAID (yearly/monthly subscription), POSTPAID_BY_HOUR (pay-as-you-go by hour).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_conf": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Compute resource configuration.",
				Attributes: map[string]schema.Attribute{
					"cpu": schema.Int64Attribute{
						Optional:    true,
						Description: "CPU resource in units of 1/1000 core (for prepaid).",
					},
					"memory": schema.Int64Attribute{
						Optional:    true,
						Description: "Memory resource in units of 1 MB (for prepaid).",
					},
					"gpu": schema.Int64Attribute{
						Optional:    true,
						Description: "GPU card resource in units of 1/100 card, e.g. 1 Gpu = 1/100 T4 card when GpuType=T4 (for prepaid).",
					},
					"gpu_type": schema.StringAttribute{
						Optional:    true,
						Description: "GPU card type, referring to the card type of the resource group, e.g. H800, A800, A100, T4, P4, V100 (for prepaid).",
					},
					"instance_type": schema.StringAttribute{
						Optional:    true,
						Description: "Compute specification (for postpaid). Valid values: TI.S.LARGE.POST: 4C8G, TI.S.2XLARGE16.POST: 8C16G, TI.S.2XLARGE32.POST: 8C32G, TI.S.4XLARGE32.POST: 16C32G, TI.S.4XLARGE64.POST: 16C64G, TI.S.6XLARGE48.POST: 24C48G, TI.S.6XLARGE96.POST: 24C96G, TI.S.8XLARGE64.POST: 32C64G, TI.S.8XLARGE128.POST: 32C128G, TI.GN10.2XLARGE40.POST: 8C40G V100*1, TI.GN10.5XLARGE80.POST: 18C80G V100*2, TI.GN10.10XLARGE160.POST: 32C160G V100*4, TI.GN10.20XLARGE320.POST: 72C320G V100*8, TI.GN7.8XLARGE128.POST: 32C128G T4*1, TI.GN7.10XLARGE160.POST: 40C160G T4*2, TI.GN7.20XLARGE320.POST: 80C320G T4*4.",
					},
				},
			},
			"log_enable": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to report logs.",
			},
			"root_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to have ROOT permission.",
			},
			"auto_stopping": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to stop automatically.",
			},
			"direct_internet_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to access the public internet.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. It must be filled in when using a non-default workspace, and does not need to be filled in when using the default workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Resource group ID (for prepaid).",
			},
			"vpc_id": schema.StringAttribute{
				Optional:    true,
				Description: "VPC ID.",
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
			"volume_source_type": schema.StringAttribute{
				Optional:    true,
				Description: "Type of the storage. Valid values: FREE (free storage for prepaid), CLOUD_PREMIUM (high-performance cloud disk), CLOUD_SSD (SSD cloud disk), CFS (CFS storage), CFS_TURBO (CFS Turbo storage), GooseFSx (GooseFSx storage).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"volume_size_in_gb": schema.Int64Attribute{
				Optional:    true,
				Description: "Size of the cloud disk storage volume, in GB.",
			},
			"volume_source_cfs": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "CFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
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
			"log_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Log configuration.",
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
			"lifecycle_script_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the lifecycle script.",
			},
			"default_code_repo_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the default GIT repository.",
			},
			"additional_code_repo_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "IDs of other GIT repositories, up to 3.",
			},
			"automatic_stop_time": schema.Int64Attribute{
				Optional:    true,
				Description: "Automatic stop time, in hours.",
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tag configuration.",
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
			"data_configs": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Data storage mount configuration.",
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
									Required:    true,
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
						"goosefs_source": schema.SingleNestedAttribute{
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
									Description: "Mount parameters of the client, parameter names separated by commas.",
								},
								"fuse_options": schema.StringAttribute{
									Optional:    true,
									Description: "GooseFS FUSE supports user-defined configuration, and the input format is parameter names separated by spaces.",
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
						"read_only": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether the storage is read-only.",
						},
					},
				},
			},
			"image_info": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Image information.",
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
						Description: "Username and password of the image repository, required only when ImageType is CUSTOM (a third-party image).",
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
				},
			},
			"image_type": schema.StringAttribute{
				Optional:    true,
				Description: "Image type, including SYSTEM, TCR, CCR.",
			},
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
				},
			},
			"volume_source_goose_fs": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "GooseFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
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
						Description: "Mount parameters of the client, parameter names separated by commas.",
					},
					"fuse_options": schema.StringAttribute{
						Optional:    true,
						Description: "GooseFS FUSE supports user-defined configuration, and the input format is parameter names separated by spaces.",
					},
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Description of the notebook.",
			},
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Resource supply attribute.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"supply_type": schema.StringAttribute{
						Optional:    true,
						Description: "Resource supply type. TIDE: tidal, SPOT: spot, empty: regular pay-as-you-go.",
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
				Description: "Queue IDs.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"envs": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Custom environment variables.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Sensitive:   true,
							Description: "Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"is_private": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether it is invisible externally. true indicates that the Value of this environment variable is a sensitive value.",
						},
					},
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *TioneNotebookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TioneNotebookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createNotebookRequest := tionev20211111.NewCreateNotebookRequest()
	buildTioneNotebookCreateRequest(ctx, &plan, createNotebookRequest, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	notebookId, err := service.CreateNotebook(ctx, createNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TIONE notebook",
			fmt.Sprintf("CreateNotebook failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if notebookId == "" {
		resp.Diagnostics.AddError(
			"Error creating TIONE notebook",
			"CreateNotebook returned an empty notebook id.",
		)

		return
	}

	plan.Id = types.StringValue(notebookId)

	// Persist the identity before any follow-up call so a partial failure
	// still leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO(human): envs is only accepted by ModifyNotebook (the create API
	// has no such parameter), so a create-time envs value is applied with an
	// immediate modify call right after the create, per the create-time apply
	// option. Confirm with the product whether a modify right after create
	// needs the notebook to reach a specific status first.
	if !plan.Envs.IsNull() {
		modifyNotebookRequest := tionev20211111.NewModifyNotebookRequest()
		buildTioneNotebookModifyRequest(ctx, &plan, notebookId, modifyNotebookRequest, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyNotebook(ctx, modifyNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error applying TIONE notebook envs after create",
				fmt.Sprintf("ModifyNotebook failed: %v", err),
			)

			return
		}
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	notebookDetail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TIONE notebook after create", err.Error())
		return
	}

	if notebookDetail == nil {
		resp.Diagnostics.AddError(
			"TIONE notebook not readable after create",
			fmt.Sprintf("notebook %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	// Every planned value is known (the only Computed attribute is id, which
	// was set above), so the final state is the plan itself; drift surfaces
	// through the next Read.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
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
		resp.Diagnostics.AddError("Error reading TIONE notebook", err.Error())
		return
	}

	// A nil NotebookDetail on an exact query is the structural not-found
	// signal: drop the resource from state so Terraform plans a recreation.
	if notebookDetail == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TIONE notebook %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTioneNotebookModel(ctx, &state, notebookDetail)...)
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

	// StopNotebook and StartNotebook carry no attribute scope of their own:
	// they are the state choreography around ModifyNotebook. The write APIs
	// are called only when an attribute covered by ModifyNotebook changed
	// (a plan differing in nothing but a null/unknown shape must not send a
	// no-change write request).
	if tioneNotebookHasModifiableChange(&plan, &state) {
		// TODO(human): the assessed update order is StopNotebook ->
		// StartNotebook -> ModifyNotebook (the given API array order). Verify
		// with the product whether ModifyNotebook requires the notebook to be
		// stopped (stop -> modify -> start) instead.
		stopNotebookRequest := tionev20211111.NewStopNotebookRequest()
		stopNotebookRequest.Id = fwHelper.String(notebookId)
		stopNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		if err := service.StopNotebook(ctx, stopNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error stopping TIONE notebook",
				fmt.Sprintf("StopNotebook failed: %v", err),
			)

			return
		}

		startNotebookRequest := tionev20211111.NewStartNotebookRequest()
		startNotebookRequest.Id = fwHelper.String(notebookId)
		startNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		if err := service.StartNotebook(ctx, startNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error starting TIONE notebook",
				fmt.Sprintf("StartNotebook failed: %v", err),
			)

			return
		}

		modifyNotebookRequest := tionev20211111.NewModifyNotebookRequest()
		buildTioneNotebookModifyRequest(ctx, &plan, notebookId, modifyNotebookRequest, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyNotebook(ctx, modifyNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TIONE notebook",
				fmt.Sprintf("ModifyNotebook failed: %v", err),
			)

			return
		}
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	notebookDetail, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TIONE notebook after update", err.Error())
		return
	}

	if notebookDetail == nil {
		resp.Diagnostics.AddError(
			"TIONE notebook not readable after update",
			fmt.Sprintf("notebook %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	// Every planned value is known, so the final state is the plan itself
	// (the plan-equality merge); drift surfaces through the next Read.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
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
			"Error deleting TIONE notebook",
			fmt.Sprintf("DeleteNotebook failed: %v", err),
		)

		return
	}
}

// tioneNotebookHasModifiableChange reports whether any attribute covered by
// ModifyNotebook differs between the plan and the state. Stop/Start have no
// attribute scope of their own, so they piggyback on this guard.
func tioneNotebookHasModifiableChange(plan, state *TioneNotebookResourceModel) bool {
	return !plan.Name.Equal(state.Name) ||
		!plan.ResourceConf.Equal(state.ResourceConf) ||
		!plan.LogEnable.Equal(state.LogEnable) ||
		!plan.RootAccess.Equal(state.RootAccess) ||
		!plan.AutoStopping.Equal(state.AutoStopping) ||
		!plan.DirectInternetAccess.Equal(state.DirectInternetAccess) ||
		!plan.ResourceGroupId.Equal(state.ResourceGroupId) ||
		!plan.VolumeSizeInGB.Equal(state.VolumeSizeInGB) ||
		!plan.LogConfig.Equal(state.LogConfig) ||
		!plan.LifecycleScriptId.Equal(state.LifecycleScriptId) ||
		!plan.DefaultCodeRepoId.Equal(state.DefaultCodeRepoId) ||
		!plan.AdditionalCodeRepoIds.Equal(state.AdditionalCodeRepoIds) ||
		!plan.AutomaticStopTime.Equal(state.AutomaticStopTime) ||
		!plan.Tags.Equal(state.Tags) ||
		!plan.DataConfigs.Equal(state.DataConfigs) ||
		!plan.ImageInfo.Equal(state.ImageInfo) ||
		!plan.ImageType.Equal(state.ImageType) ||
		!plan.SSHConfig.Equal(state.SSHConfig) ||
		!plan.Envs.Equal(state.Envs) ||
		!plan.Description.Equal(state.Description)
}

// buildTioneNotebookCreateRequest aggregates the planned attributes into the
// CreateNotebook request.
func buildTioneNotebookCreateRequest(ctx context.Context, plan *TioneNotebookResourceModel, request *tionev20211111.CreateNotebookRequest, diags *diag.Diagnostics) {
	request.Name = fwHelper.StringPointerFromValue(plan.Name)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.ResourceConf = expandTioneNotebookResourceConf(ctx, plan.ResourceConf, diags)
	request.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	request.RootAccess = fwHelper.BoolPointerFromValue(plan.RootAccess)
	request.AutoStopping = fwHelper.BoolPointerFromValue(plan.AutoStopping)
	request.DirectInternetAccess = fwHelper.BoolPointerFromValue(plan.DirectInternetAccess)
	request.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	request.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	request.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	request.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	request.VolumeSourceType = fwHelper.StringPointerFromValue(plan.VolumeSourceType)
	request.VolumeSizeInGB = fwHelper.Uint64PointerFromValue(plan.VolumeSizeInGB)
	request.VolumeSourceCFS = expandTioneNotebookCFSConfig(ctx, plan.VolumeSourceCFS, diags)
	request.LogConfig = expandTioneNotebookLogConfig(ctx, plan.LogConfig, diags)
	request.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
	request.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
	request.AdditionalCodeRepoIds = fwHelper.PointersFromSet[string](ctx, plan.AdditionalCodeRepoIds, diags)
	request.AutomaticStopTime = fwHelper.Uint64PointerFromValue(plan.AutomaticStopTime)
	request.Tags = expandTioneNotebookTags(ctx, plan.Tags, diags)
	request.DataConfigs = expandTioneNotebookDataConfigs(ctx, plan.DataConfigs, diags)
	request.ImageInfo = expandTioneNotebookImageInfo(ctx, plan.ImageInfo, diags)
	request.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
	request.SSHConfig = expandTioneNotebookSSHConfig(ctx, plan.SSHConfig, diags)
	request.VolumeSourceGooseFS = expandTioneNotebookGooseFS(ctx, plan.VolumeSourceGooseFS, diags)
	request.Description = fwHelper.StringPointerFromValue(plan.Description)
	request.ResourceSupplyAttribute = expandTioneNotebookResourceSupplyAttribute(ctx, plan.ResourceSupplyAttr, diags)
	request.Queues = fwHelper.PointersFromSet[string](ctx, plan.Queues, diags)
}

// buildTioneNotebookModifyRequest aggregates the planned attributes into the
// ModifyNotebook request. VolumeSourceGooseFS, ResourceSupplyAttribute and
// Queues are create-only parameters and are not part of the modify request.
func buildTioneNotebookModifyRequest(ctx context.Context, plan *TioneNotebookResourceModel, notebookId string, request *tionev20211111.ModifyNotebookRequest, diags *diag.Diagnostics) {
	request.Id = fwHelper.String(notebookId)
	request.Name = fwHelper.StringPointerFromValue(plan.Name)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.ResourceConf = expandTioneNotebookResourceConf(ctx, plan.ResourceConf, diags)
	request.AutoStopping = fwHelper.BoolPointerFromValue(plan.AutoStopping)
	request.DirectInternetAccess = fwHelper.BoolPointerFromValue(plan.DirectInternetAccess)
	request.RootAccess = fwHelper.BoolPointerFromValue(plan.RootAccess)
	request.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	request.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	request.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	request.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	request.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	request.VolumeSizeInGB = fwHelper.Uint64PointerFromValue(plan.VolumeSizeInGB)
	request.VolumeSourceType = fwHelper.StringPointerFromValue(plan.VolumeSourceType)
	request.VolumeSourceCFS = expandTioneNotebookCFSConfig(ctx, plan.VolumeSourceCFS, diags)
	request.LogConfig = expandTioneNotebookLogConfig(ctx, plan.LogConfig, diags)
	request.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
	request.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
	request.AdditionalCodeRepoIds = fwHelper.PointersFromSet[string](ctx, plan.AdditionalCodeRepoIds, diags)
	request.AutomaticStopTime = fwHelper.Int64PointerFromValue(plan.AutomaticStopTime)
	request.Tags = expandTioneNotebookTags(ctx, plan.Tags, diags)
	request.DataConfigs = expandTioneNotebookDataConfigs(ctx, plan.DataConfigs, diags)
	request.ImageInfo = expandTioneNotebookImageInfo(ctx, plan.ImageInfo, diags)
	request.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
	request.SSHConfig = expandTioneNotebookSSHConfig(ctx, plan.SSHConfig, diags)
	request.Envs = expandTioneNotebookEnvVars(ctx, plan.Envs, diags)
	request.Description = fwHelper.StringPointerFromValue(plan.Description)
}

// refreshTioneNotebookModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded, drift becomes visible.
// Attributes carrying a replace modifier with a plain Optional flag
// (ti_project_id, vpc_id, subnet_id, volume_source_type, volume_source_cfs,
// volume_source_goose_fs, resource_supply_attribute, queues) are NEVER
// refreshed: with the config omitting them the plan is null, so a cloud value
// in state would replace the resource on every plan. envs is not returned by
// DescribeNotebook and keeps its state value.
func refreshTioneNotebookModel(ctx context.Context, m *TioneNotebookResourceModel, item *tionev20211111.NotebookDetail) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Id = fwHelper.StringPointerValueOrNull(item.Id)
	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.ChargeType = fwHelper.StringValueOrPrev(item.ChargeType, m.ChargeType)
	m.ResourceConf = flattenTioneNotebookResourceConf(ctx, item.ResourceConf, m.ResourceConf, &diags)
	m.LogEnable = fwHelper.BoolValueOrPrev(item.LogEnable, m.LogEnable)
	m.RootAccess = fwHelper.BoolValueOrPrev(item.RootAccess, m.RootAccess)
	m.AutoStopping = fwHelper.BoolValueOrPrev(item.AutoStopping, m.AutoStopping)
	m.DirectInternetAccess = fwHelper.BoolValueOrPrev(item.DirectInternetAccess, m.DirectInternetAccess)
	m.ResourceGroupId = fwHelper.StringValueOrPrev(item.ResourceGroupId, m.ResourceGroupId)
	m.VolumeSizeInGB = fwHelper.Int64ValueFromUintOrPrev(item.VolumeSizeInGB, m.VolumeSizeInGB)
	m.LogConfig = flattenTioneNotebookLogConfig(ctx, item.LogConfig, m.LogConfig, &diags)
	m.LifecycleScriptId = fwHelper.StringValueOrPrev(item.LifecycleScriptId, m.LifecycleScriptId)
	m.DefaultCodeRepoId = fwHelper.StringValueOrPrev(item.DefaultCodeRepoId, m.DefaultCodeRepoId)
	m.AdditionalCodeRepoIds = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.AdditionalCodeRepoIds, m.AdditionalCodeRepoIds, &diags)
	m.AutomaticStopTime = fwHelper.Int64ValueOrPrev(item.AutomaticStopTime, m.AutomaticStopTime)
	m.Tags = flattenTioneNotebookTags(ctx, item.Tags, m.Tags, &diags)
	m.DataConfigs = flattenTioneNotebookDataConfigs(ctx, item.DataConfigs, m.DataConfigs, &diags)
	m.ImageInfo = flattenTioneNotebookImageInfo(ctx, item.ImageInfo, m.ImageInfo, &diags)
	m.ImageType = fwHelper.StringValueOrPrev(item.ImageType, m.ImageType)
	m.SSHConfig = flattenTioneNotebookSSHConfig(ctx, item.SSHConfig, m.SSHConfig, &diags)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)

	return diags
}

// expandTioneNotebookResourceConf converts the planned resource_conf object
// into the SDK request form. A null/unknown object is transmitted as absent.
func expandTioneNotebookResourceConf(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceConf {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookResourceConfModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceConf{
		Cpu:          fwHelper.Uint64PointerFromValue(model.Cpu),
		Memory:       fwHelper.Uint64PointerFromValue(model.Memory),
		Gpu:          fwHelper.Uint64PointerFromValue(model.Gpu),
		GpuType:      fwHelper.StringPointerFromValue(model.GpuType),
		InstanceType: fwHelper.StringPointerFromValue(model.InstanceType),
	}
}

// flattenTioneNotebookResourceConf converts the SDK resource configuration
// into the framework object form. A cloud-omitted configuration keeps the
// previous value; a cloud-reported one records the cloud leaves (an omitted
// cloud leaf keeps the previous leaf).
func flattenTioneNotebookResourceConf(ctx context.Context, item *tionev20211111.ResourceConf, prev types.Object, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return prev
	}

	var prevModel tioneNotebookResourceConfModel
	if !prev.IsNull() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}
	}

	value, valueDiags := types.ObjectValue(tioneNotebookResourceConfAttrTypes, map[string]attr.Value{
		"cpu":           fwHelper.Int64ValueFromUintOrPrev(item.Cpu, prevModel.Cpu),
		"memory":        fwHelper.Int64ValueFromUintOrPrev(item.Memory, prevModel.Memory),
		"gpu":           fwHelper.Int64ValueFromUintOrPrev(item.Gpu, prevModel.Gpu),
		"gpu_type":      fwHelper.StringValueOrPrev(item.GpuType, prevModel.GpuType),
		"instance_type": fwHelper.StringValueOrPrev(item.InstanceType, prevModel.InstanceType),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookCFSConfig converts the planned CFS storage configuration
// object into the SDK request form.
func expandTioneNotebookCFSConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookCFSConfigModel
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

// flattenTioneNotebookCFSConfig converts the SDK CFS storage configuration
// into the framework object form (used for the data_configs elements; the
// volume_source_cfs attribute itself is never refreshed).
func flattenTioneNotebookCFSConfig(ctx context.Context, item *tionev20211111.CFSConfig, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookCFSConfigAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookCFSConfigAttrTypes, map[string]attr.Value{
		"id":                fwHelper.StringPointerValueOrNull(item.Id),
		"path":              fwHelper.StringPointerValueOrNull(item.Path),
		"mount_type":        fwHelper.StringPointerValueOrNull(item.MountType),
		"protocol":          fwHelper.StringPointerValueOrNull(item.Protocol),
		"is_preset_storage": fwHelper.BoolValueOrNull(item.IsPresetStorage),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookLogConfig converts the planned log_config object into
// the SDK request form.
func expandTioneNotebookLogConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookLogConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.LogConfig{
		LogsetId: fwHelper.StringPointerFromValue(model.LogsetId),
		TopicId:  fwHelper.StringPointerFromValue(model.TopicId),
	}
}

// flattenTioneNotebookLogConfig converts the SDK log configuration into the
// framework object form.
func flattenTioneNotebookLogConfig(ctx context.Context, item *tionev20211111.LogConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return prev
	}

	var prevModel tioneNotebookLogConfigModel
	if !prev.IsNull() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}
	}

	value, valueDiags := types.ObjectValue(tioneNotebookLogConfigAttrTypes, map[string]attr.Value{
		"logset_id": fwHelper.StringValueOrPrev(item.LogsetId, prevModel.LogsetId),
		"topic_id":  fwHelper.StringValueOrPrev(item.TopicId, prevModel.TopicId),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookTags converts the planned tags set into the SDK request
// entries.
func expandTioneNotebookTags(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []tioneNotebookTagModel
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

// flattenTioneNotebookTags converts the SDK tag list into the framework set
// form. A cloud-omitted list keeps the previous value; a cloud-reported one
// is recorded as-is so drift shows up in the next plan.
func flattenTioneNotebookTags(ctx context.Context, items []*tionev20211111.Tag, prev types.Set, diags *diag.Diagnostics) types.Set {
	if items == nil {
		return prev
	}

	if len(items) == 0 && prev.IsNull() {
		return prev
	}

	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		value, valueDiags := types.ObjectValue(tioneNotebookTagAttrTypes, map[string]attr.Value{
			"tag_key":   fwHelper.StringPointerValueOrNull(item.TagKey),
			"tag_value": fwHelper.StringPointerValueOrNull(item.TagValue),
		})
		diags.Append(valueDiags...)
		values = append(values, value)
	}
	if diags.HasError() {
		return prev
	}

	set, setDiags := types.SetValue(types.ObjectType{AttrTypes: tioneNotebookTagAttrTypes}, values)
	diags.Append(setDiags...)

	return set
}

// expandTioneNotebookDataConfigs converts the planned data_configs set into
// the SDK request entries.
func expandTioneNotebookDataConfigs(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.DataConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []tioneNotebookDataConfigModel
	diags.Append(value.ElementsAs(ctx, &entries, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*tionev20211111.DataConfig, 0, len(entries))
	for _, entry := range entries {
		result = append(result, &tionev20211111.DataConfig{
			MappingPath:      fwHelper.StringPointerFromValue(entry.MappingPath),
			DataSourceUsage:  fwHelper.StringPointerFromValue(entry.DataSourceUsage),
			DataSourceType:   fwHelper.StringPointerFromValue(entry.DataSourceType),
			DataSetSource:    expandTioneNotebookDataSetSource(ctx, entry.DataSetSource, diags),
			COSSource:        expandTioneNotebookCOSSource(ctx, entry.COSSource, diags),
			CFSSource:        expandTioneNotebookCFSConfig(ctx, entry.CFSSource, diags),
			HDFSSource:       expandTioneNotebookHDFSSource(ctx, entry.HDFSSource, diags),
			GooseFSSource:    expandTioneNotebookGooseFS(ctx, entry.GooseFSSource, diags),
			CFSTurboSource:   expandTioneNotebookCFSTurboSource(ctx, entry.CFSTurboSource, diags),
			LocalDiskSource:  expandTioneNotebookLocalDiskSource(ctx, entry.LocalDiskSource, diags),
			CBSSource:        expandTioneNotebookCBSSource(ctx, entry.CBSSource, diags),
			HostPathSource:   expandTioneNotebookHostPathSource(ctx, entry.HostPathSource, diags),
			PublicDataSource: expandTioneNotebookPublicDataSource(ctx, entry.PublicDataSource, diags),
			ReadOnly:         fwHelper.BoolPointerFromValue(entry.ReadOnly),
		})
		if diags.HasError() {
			return nil
		}
	}

	return result
}

// flattenTioneNotebookDataConfigs converts the SDK data configuration list
// into the framework set form.
func flattenTioneNotebookDataConfigs(ctx context.Context, items []*tionev20211111.DataConfig, prev types.Set, diags *diag.Diagnostics) types.Set {
	if items == nil {
		return prev
	}

	if len(items) == 0 && prev.IsNull() {
		return prev
	}

	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		value, valueDiags := types.ObjectValue(tioneNotebookDataConfigAttrTypes, map[string]attr.Value{
			"mapping_path":       fwHelper.StringPointerValueOrNull(item.MappingPath),
			"data_source_usage":  fwHelper.StringPointerValueOrNull(item.DataSourceUsage),
			"data_source_type":   fwHelper.StringPointerValueOrNull(item.DataSourceType),
			"data_set_source":    flattenTioneNotebookDataSetSource(item.DataSetSource, diags),
			"cos_source":         flattenTioneNotebookCOSSource(ctx, item.COSSource, diags),
			"cfs_source":         flattenTioneNotebookCFSConfig(ctx, item.CFSSource, diags),
			"hdfs_source":        flattenTioneNotebookHDFSSource(item.HDFSSource, diags),
			"goosefs_source":     flattenTioneNotebookGooseFS(item.GooseFSSource, diags),
			"cfs_turbo_source":   flattenTioneNotebookCFSTurboSource(item.CFSTurboSource, diags),
			"local_disk_source":  flattenTioneNotebookLocalDiskSource(item.LocalDiskSource, diags),
			"cbs_source":         flattenTioneNotebookCBSSource(item.CBSSource, diags),
			"host_path_source":   flattenTioneNotebookHostPathSource(item.HostPathSource, diags),
			"public_data_source": flattenTioneNotebookPublicDataSource(item.PublicDataSource, diags),
			"read_only":          fwHelper.BoolValueOrNull(item.ReadOnly),
		})
		diags.Append(valueDiags...)
		values = append(values, value)
	}
	if diags.HasError() {
		return prev
	}

	set, setDiags := types.SetValue(types.ObjectType{AttrTypes: tioneNotebookDataConfigAttrTypes}, values)
	diags.Append(setDiags...)

	return set
}

// expandTioneNotebookDataSetSource converts the planned data_set_source
// object into the SDK request form.
func expandTioneNotebookDataSetSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.DataSetConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookDataSetSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.DataSetConfig{
		Id: fwHelper.StringPointerFromValue(model.Id),
	}
}

// flattenTioneNotebookDataSetSource converts the SDK data set source into
// the framework object form.
func flattenTioneNotebookDataSetSource(item *tionev20211111.DataSetConfig, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookDataSetSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookDataSetSourceAttrTypes, map[string]attr.Value{
		"id": fwHelper.StringPointerValueOrNull(item.Id),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookCOSSource converts the planned cos_source object into
// the SDK request form.
func expandTioneNotebookCOSSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CosPathInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookCOSSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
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

// flattenTioneNotebookCOSSource converts the SDK COS source into the
// framework object form.
func flattenTioneNotebookCOSSource(ctx context.Context, item *tionev20211111.CosPathInfo, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookCOSSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookCOSSourceAttrTypes, map[string]attr.Value{
		"bucket":       fwHelper.StringPointerValueOrNull(item.Bucket),
		"region":       fwHelper.StringPointerValueOrNull(item.Region),
		"paths":        fwHelper.ListFromPointers(ctx, types.StringType, item.Paths, diags),
		"mount_params": fwHelper.StringPointerValueOrNull(item.MountParams),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookHDFSSource converts the planned hdfs_source object into
// the SDK request form.
func expandTioneNotebookHDFSSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HDFSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookHDFSSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HDFSConfig{
		Id:   fwHelper.StringPointerFromValue(model.Id),
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// flattenTioneNotebookHDFSSource converts the SDK HDFS source into the
// framework object form.
func flattenTioneNotebookHDFSSource(item *tionev20211111.HDFSConfig, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookHDFSSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookHDFSSourceAttrTypes, map[string]attr.Value{
		"id":   fwHelper.StringPointerValueOrNull(item.Id),
		"path": fwHelper.StringPointerValueOrNull(item.Path),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookGooseFS converts the planned GooseFS storage
// configuration object into the SDK request form.
func expandTioneNotebookGooseFS(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookGooseFSModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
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

// flattenTioneNotebookGooseFS converts the SDK GooseFS storage configuration
// into the framework object form (used for the data_configs elements; the
// volume_source_goose_fs attribute itself is never refreshed).
func flattenTioneNotebookGooseFS(item *tionev20211111.GooseFS, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookGooseFSAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookGooseFSAttrTypes, map[string]attr.Value{
		"id":            fwHelper.StringPointerValueOrNull(item.Id),
		"type":          fwHelper.StringPointerValueOrNull(item.Type),
		"path":          fwHelper.StringPointerValueOrNull(item.Path),
		"name_space":    fwHelper.StringPointerValueOrNull(item.NameSpace),
		"mount_options": fwHelper.StringPointerValueOrNull(item.MountOptions),
		"fuse_options":  fwHelper.StringPointerValueOrNull(item.FuseOptions),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookCFSTurboSource converts the planned cfs_turbo_source
// object into the SDK request form.
func expandTioneNotebookCFSTurboSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CFSTurbo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookCFSTurboSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CFSTurbo{
		Id:   fwHelper.StringPointerFromValue(model.Id),
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// flattenTioneNotebookCFSTurboSource converts the SDK CFSTurbo source into
// the framework object form.
func flattenTioneNotebookCFSTurboSource(item *tionev20211111.CFSTurbo, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookCFSTurboSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookCFSTurboSourceAttrTypes, map[string]attr.Value{
		"id":   fwHelper.StringPointerValueOrNull(item.Id),
		"path": fwHelper.StringPointerValueOrNull(item.Path),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookLocalDiskSource converts the planned local_disk_source
// object into the SDK request form.
func expandTioneNotebookLocalDiskSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.LocalDisk {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookLocalDiskSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.LocalDisk{
		InstanceId: fwHelper.StringPointerFromValue(model.InstanceId),
		LocalPath:  fwHelper.StringPointerFromValue(model.LocalPath),
	}
}

// flattenTioneNotebookLocalDiskSource converts the SDK local disk source into
// the framework object form.
func flattenTioneNotebookLocalDiskSource(item *tionev20211111.LocalDisk, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookLocalDiskSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookLocalDiskSourceAttrTypes, map[string]attr.Value{
		"instance_id": fwHelper.StringPointerValueOrNull(item.InstanceId),
		"local_path":  fwHelper.StringPointerValueOrNull(item.LocalPath),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookCBSSource converts the planned cbs_source object into
// the SDK request form.
func expandTioneNotebookCBSSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.CBSConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookCBSSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.CBSConfig{
		VolumeSizeInGB: fwHelper.Int64PointerFromValue(model.VolumeSizeInGB),
	}
}

// flattenTioneNotebookCBSSource converts the SDK CBS source into the
// framework object form.
func flattenTioneNotebookCBSSource(item *tionev20211111.CBSConfig, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookCBSSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookCBSSourceAttrTypes, map[string]attr.Value{
		"volume_size_in_gb": fwHelper.Int64ValueOrNull(item.VolumeSizeInGB),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookHostPathSource converts the planned host_path_source
// object into the SDK request form.
func expandTioneNotebookHostPathSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.HostPath {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookHostPathSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.HostPath{
		Path: fwHelper.StringPointerFromValue(model.Path),
	}
}

// flattenTioneNotebookHostPathSource converts the SDK host path source into
// the framework object form.
func flattenTioneNotebookHostPathSource(item *tionev20211111.HostPath, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookHostPathSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookHostPathSourceAttrTypes, map[string]attr.Value{
		"path": fwHelper.StringPointerValueOrNull(item.Path),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookPublicDataSource converts the planned
// public_data_source object into the SDK request form.
func expandTioneNotebookPublicDataSource(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.PublicDataSourceFS {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookPublicDataSourceModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.PublicDataSourceFS{
		DataSourceId: fwHelper.StringPointerFromValue(model.DataSourceId),
		SubPath:      fwHelper.StringPointerFromValue(model.SubPath),
	}
}

// flattenTioneNotebookPublicDataSource converts the SDK public data source
// into the framework object form.
func flattenTioneNotebookPublicDataSource(item *tionev20211111.PublicDataSourceFS, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(tioneNotebookPublicDataSourceAttrTypes)
	}

	value, valueDiags := types.ObjectValue(tioneNotebookPublicDataSourceAttrTypes, map[string]attr.Value{
		"data_source_id": fwHelper.StringPointerValueOrNull(item.DataSourceId),
		"sub_path":       fwHelper.StringPointerValueOrNull(item.SubPath),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookImageInfo converts the planned image_info object into
// the SDK request form.
func expandTioneNotebookImageInfo(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookImageInfoModel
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
		ImageSecret:         expandTioneNotebookImageSecret(ctx, model.ImageSecret, diags),
	}
}

// flattenTioneNotebookImageInfo converts the SDK image information into the
// framework object form.
func flattenTioneNotebookImageInfo(ctx context.Context, item *tionev20211111.ImageInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return prev
	}

	var prevModel tioneNotebookImageInfoModel
	if !prev.IsNull() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}
	}

	value, valueDiags := types.ObjectValue(tioneNotebookImageInfoAttrTypes, map[string]attr.Value{
		"image_type":             fwHelper.StringValueOrPrev(item.ImageType, prevModel.ImageType),
		"image_url":              fwHelper.StringValueOrPrev(item.ImageUrl, prevModel.ImageUrl),
		"registry_region":        fwHelper.StringValueOrPrev(item.RegistryRegion, prevModel.RegistryRegion),
		"registry_id":            fwHelper.StringValueOrPrev(item.RegistryId, prevModel.RegistryId),
		"allow_save_all_content": fwHelper.BoolValueOrPrev(item.AllowSaveAllContent, prevModel.AllowSaveAllContent),
		"image_name":             fwHelper.StringValueOrPrev(item.ImageName, prevModel.ImageName),
		"support_data_pipeline":  fwHelper.BoolValueOrPrev(item.SupportDataPipeline, prevModel.SupportDataPipeline),
		"image_secret":           flattenTioneNotebookImageSecret(ctx, item.ImageSecret, prevModel.ImageSecret, diags),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookImageSecret converts the planned image_secret object
// into the SDK request form.
func expandTioneNotebookImageSecret(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ImageSecret {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookImageSecretModel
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

// flattenTioneNotebookImageSecret converts the SDK image secret into the
// framework object form.
func flattenTioneNotebookImageSecret(ctx context.Context, item *tionev20211111.ImageSecret, prev types.Object, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return prev
	}

	var prevModel tioneNotebookImageSecretModel
	if !prev.IsNull() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}
	}

	value, valueDiags := types.ObjectValue(tioneNotebookImageSecretAttrTypes, map[string]attr.Value{
		"key_id":    fwHelper.StringValueOrPrev(item.KeyId, prevModel.KeyId),
		"username":  fwHelper.StringValueOrPrev(item.Username, prevModel.Username),
		"password":  fwHelper.StringValueOrPrev(item.Password, prevModel.Password),
		"secret_id": fwHelper.StringValueOrPrev(item.SecretId, prevModel.SecretId),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookSSHConfig converts the planned ssh_config object into
// the SDK request form.
func expandTioneNotebookSSHConfig(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.SSHConfig {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookSSHConfigModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.SSHConfig{
		Enable:    fwHelper.BoolPointerFromValue(model.Enable),
		PublicKey: fwHelper.StringPointerFromValue(model.PublicKey),
		Port:      fwHelper.Int64PointerFromValue(model.Port),
	}
}

// flattenTioneNotebookSSHConfig converts the SDK SSH configuration into the
// framework object form.
func flattenTioneNotebookSSHConfig(ctx context.Context, item *tionev20211111.SSHConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return prev
	}

	var prevModel tioneNotebookSSHConfigModel
	if !prev.IsNull() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}
	}

	value, valueDiags := types.ObjectValue(tioneNotebookSSHConfigAttrTypes, map[string]attr.Value{
		"enable":     fwHelper.BoolValueOrPrev(item.Enable, prevModel.Enable),
		"public_key": fwHelper.StringValueOrPrev(item.PublicKey, prevModel.PublicKey),
		"port":       fwHelper.Int64ValueOrPrev(item.Port, prevModel.Port),
	})
	diags.Append(valueDiags...)

	return value
}

// expandTioneNotebookResourceSupplyAttribute converts the planned
// resource_supply_attribute object into the SDK request form.
func expandTioneNotebookResourceSupplyAttribute(ctx context.Context, object types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}

	var model tioneNotebookResourceSupplyAttributeModel
	diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tionev20211111.ResourceSupplyAttribute{
		SupplyType:  fwHelper.StringPointerFromValue(model.SupplyType),
		ClusterType: fwHelper.StringPointerFromValue(model.ClusterType),
	}
}

// expandTioneNotebookEnvVars converts the planned envs set into the SDK
// request entries.
func expandTioneNotebookEnvVars(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*tionev20211111.EnvVar {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var entries []tioneNotebookEnvVarModel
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
