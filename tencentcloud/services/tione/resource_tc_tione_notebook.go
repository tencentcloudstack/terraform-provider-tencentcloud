package tione

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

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

// TioneNotebookResourceModel maps the schema attributes; each attribute appears
// exactly once.
type TioneNotebookResourceModel struct {
	Id                      types.String           `tfsdk:"id"`
	Timeouts                resourcetimeouts.Value `tfsdk:"timeouts"`
	Name                    types.String           `tfsdk:"name"`
	ChargeType              types.String           `tfsdk:"charge_type"`
	ResourceConf            types.Object           `tfsdk:"resource_conf"`
	LogEnable               types.Bool             `tfsdk:"log_enable"`
	RootAccess              types.Bool             `tfsdk:"root_access"`
	AutoStopping            types.Bool             `tfsdk:"auto_stopping"`
	DirectInternetAccess    types.Bool             `tfsdk:"direct_internet_access"`
	TiProjectId             types.String           `tfsdk:"ti_project_id"`
	ResourceGroupId         types.String           `tfsdk:"resource_group_id"`
	VpcId                   types.String           `tfsdk:"vpc_id"`
	SubnetId                types.String           `tfsdk:"subnet_id"`
	VolumeSourceType        types.String           `tfsdk:"volume_source_type"`
	VolumeSizeInGB          types.Int64            `tfsdk:"volume_size_in_gb"`
	VolumeSourceCFS         types.Object           `tfsdk:"volume_source_cfs"`
	LogConfig               types.Object           `tfsdk:"log_config"`
	LifecycleScriptId       types.String           `tfsdk:"lifecycle_script_id"`
	DefaultCodeRepoId       types.String           `tfsdk:"default_code_repo_id"`
	AdditionalCodeRepoIds   types.List             `tfsdk:"additional_code_repo_ids"`
	AutomaticStopTime       types.Int64            `tfsdk:"automatic_stop_time"`
	Tags                    types.List             `tfsdk:"tags"`
	DataConfigs             types.List             `tfsdk:"data_configs"`
	ImageInfo               types.Object           `tfsdk:"image_info"`
	ImageType               types.String           `tfsdk:"image_type"`
	SSHConfig               types.Object           `tfsdk:"ssh_config"`
	VolumeSourceGooseFS     types.Object           `tfsdk:"volume_source_goose_fs"`
	Envs                    types.List             `tfsdk:"envs"`
	ExposePortConfig        types.Object           `tfsdk:"expose_port_config"`
	SystemDiskConfig        types.Object           `tfsdk:"system_disk_config"`
	Description             types.String           `tfsdk:"description"`
	IsaacSimConfig          types.Object           `tfsdk:"isaac_sim_config"`
	WorkerConfig            types.Object           `tfsdk:"worker_config"`
	ResourceSupplyAttribute types.Object           `tfsdk:"resource_supply_attribute"`
	Queues                  types.List             `tfsdk:"queues"`
	DesiredState            types.String           `tfsdk:"desired_state"`
	Status                  types.String           `tfsdk:"status"`
}

func (r *TioneNotebookResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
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
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name. Up to 60 characters, only Chinese, English, digits, underscore \"_\" and hyphen \"-\" are supported, and it must start with Chinese, English or digits.",
			},
			"charge_type": schema.StringAttribute{
				Required:    true,
				Description: "Billing mode of the compute resource. Valid values: PREPAID (prepaid, i.e. monthly subscription) and POSTPAID_BY_HOUR (postpaid by hour).",
			},
			"resource_conf": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Compute resource configuration.",
				Attributes: map[string]schema.Attribute{
					"cpu": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Cpu resource, in 1/1000 core (for prepaid).",
					},
					"memory": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Memory resource, in 1 MB (for prepaid).",
					},
					"gpu": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "Gpu resource, in 1/100 card, e.g. when GpuType=T4, 1 Gpu = 1/100 T4 card (for prepaid).",
					},
					"gpu_type": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "GpuType card type, refer to the card types on the resource group. e.g. H800, A800, A100, T4, P4, V100, etc. (for prepaid).",
					},
					"instance_type": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Compute spec (for postpaid), valid values: TI.S.LARGE.POST: 4C8G, TI.S.2XLARGE16.POST: 8C16G, TI.S.2XLARGE32.POST: 8C32G, TI.S.4XLARGE32.POST: 16C32G, TI.S.4XLARGE64.POST: 16C64G, TI.S.6XLARGE48.POST: 24C48G, TI.S.6XLARGE96.POST: 24C96G, TI.S.8XLARGE64.POST: 32C64G, TI.S.8XLARGE128.POST: 32C128G, TI.GN10.2XLARGE40.POST: 8C40G V100*1, TI.GN10.5XLARGE80.POST: 18C80G V100*2, TI.GN10.10XLARGE160.POST: 32C160G V100*4, TI.GN10.20XLARGE320.POST: 72C320G V100*8, TI.GN7.8XLARGE128.POST: 32C128G T4*1, TI.GN7.10XLARGE160.POST: 40C160G T4*2, TI.GN7.20XLARGE320.POST: 80C320G T4*4.",
					},
					"spec_template_id": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Spec template id.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			"log_enable": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to report logs.",
			},
			"root_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to grant ROOT permission.",
			},
			"auto_stopping": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to stop automatically.",
			},
			"direct_internet_access": schema.BoolAttribute{
				Required:    true,
				Description: "Whether to access the public network.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "TI workspace ID. A non-default workspace must fill in the workspace ID, the default workspace does not need it.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Resource group ID (for prepaid).",
			},
			"vpc_id": schema.StringAttribute{
				Optional:    true,
				Description: "Vpc-Id.",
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
				Description: "Storage type. Valid values: FREE (free storage for prepaid), CLOUD_PREMIUM (premium cloud disk), CLOUD_SSD (SSD cloud disk), CFS (CFS storage), CFS_TURBO (CFS Turbo storage) and GooseFSx (GooseFSx storage).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"volume_size_in_gb": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Cloud disk storage volume size, in GB.",
			},
			"volume_source_cfs": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "CFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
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
						Computed:    true,
						Description: "Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"protocol": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Protocol. Valid values: NFS and TURBO.",
					},
					"is_preset_storage": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether it is a platform preset storage.",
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
			"additional_code_repo_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "IDs of other GIT repositories, up to 3.",
			},
			"automatic_stop_time": schema.Int64Attribute{
				Optional:    true,
				Description: "Automatic stop time, in hours.",
			},
			"tags": schema.ListNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag configuration.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
			"data_configs": schema.ListNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Data storage mount configuration.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"mapping_path": schema.StringAttribute{
							Required:    true,
							Description: "Mapping path.",
						},
						"data_source_usage": schema.StringAttribute{
							Optional:    true,
							Description: "Storage purpose. Valid values: BUILTIN_CODE, BUILTIN_DATA, BUILTIN_MODEL, USER_DATA, USER_CODE, USER_MODEL, OUTPUT, and OTHER. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"data_source_type": schema.StringAttribute{
							Required:    true,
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
									Description: "COSFS custom mount parameters, used to override the cosfs2 default configuration.",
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
									Description: "Protocol. Valid values: NFS and TURBO.",
								},
								"is_preset_storage": schema.BoolAttribute{
									Optional:    true,
									Description: "Whether it is a platform preset storage.",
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
									Description: "Mount parameters of the client, comma separated parameter names.",
								},
								"fuse_options": schema.StringAttribute{
									Optional:    true,
									Description: "GooseFS FUSE, custom configuration is supported, the input format is parameter names separated by \"space\".",
								},
							},
						},
						"cfs_turbo_source": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "TurboFS data. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Optional:    true,
									Description: "CFSTurbo instance ID.",
								},
								"path": schema.StringAttribute{
									Optional:    true,
									Description: "CFSTurbo path.",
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
									Description: "Storage size.",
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
							Description: "Preloaded file.",
							Attributes: map[string]schema.Attribute{
								"file_id": schema.StringAttribute{
									Optional:    true,
									Description: "File cache id.",
								},
								"preload_file_type": schema.StringAttribute{
									Optional:    true,
									Description: "Preloaded file type.",
								},
							},
						},
						"goose_fsx_client_cluster_id": schema.StringAttribute{
							Optional:    true,
							Description: "goosefsx client id.",
						},
						"read_only": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether it is a read-only storage.",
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
					"image_id": schema.StringAttribute{
						Optional:    true,
						Description: "Image ID.",
					},
					"image_secret": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Image repository username and password information (only required when ImageType is CUSTOM third-party image).",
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
								Description: "Password, base64 encoded. When keyId is not empty, the password is encrypted.",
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
				Description: "Image type, including SYSTEM, TCR and CCR.",
			},
			"ssh_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "SSH configuration information.",
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable SSH.",
					},
					"public_key": schema.StringAttribute{
						Optional:    true,
						Description: "Public key information. Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"port": schema.Int64Attribute{
						Optional:    true,
						Description: "Port number.",
					},
					"login_command": schema.StringAttribute{
						Optional:    true,
						Description: "Login command.",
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
						Description: "SSH credential list.",
					},
					"disable_shared_public_access": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to disable SSH shared public network access. Only effective when SSHConfig.Enable=true. false or not passed means using the shared public network entrance. true means only enabling task SSH and not applying for a shared public network entrance. Default value: false.",
					},
				},
			},
			"volume_source_goose_fs": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "GooseFS storage configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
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
						Description: "Mount parameters of the client, comma separated parameter names.",
					},
					"fuse_options": schema.StringAttribute{
						Optional:    true,
						Description: "GooseFS FUSE, custom configuration is supported, the input format is parameter names separated by \"space\".",
					},
				},
			},
			"envs": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Custom environment variables.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Environment variable key.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"is_private": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether it is invisible externally, true means the Value of this environment variable is a sensitive value.",
						},
					},
				},
			},
			"expose_port_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Information of the exposed development machine service ports.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
				},
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable exposing the container service ports.",
					},
					"vpc_id": schema.StringAttribute{
						Optional:    true,
						Description: "vpc id.",
					},
					"clb_id": schema.StringAttribute{
						Optional:    true,
						Description: "clb id.",
					},
					"clb_host": schema.StringAttribute{
						Optional:    true,
						Description: "clb domain.",
					},
					"port_elements": schema.ListNestedAttribute{
						Optional:    true,
						Description: "Single exposed port information.",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Optional:    true,
									Description: "Any string that meets the conditions.",
								},
								"service_listen_port": schema.Int64Attribute{
									Optional:    true,
									Description: "Container service listening port number.",
								},
								"public_visit_port": schema.Int64Attribute{
									Optional:    true,
									Description: "CLB listening exposed port number.",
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
									Description: "Whether to unbind Clb.",
								},
							},
						},
					},
				},
			},
			"system_disk_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "System disk information.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
				},
				Attributes: map[string]schema.Attribute{
					"system_disk_type": schema.Int64Attribute{
						Optional:    true,
						Description: "System disk type: 1-cloud disk, 0-temporary storage.",
					},
					"cbs_disk": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Cloud disk information.",
						Attributes: map[string]schema.Attribute{
							"volume_size_in_gb": schema.Int64Attribute{
								Optional:    true,
								Description: "CBS size.",
							},
							"disk_type": schema.StringAttribute{
								Optional:    true,
								Description: "CBS type.",
							},
						},
					},
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Description.",
			},
			"isaac_sim_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Isaac Sim GUI configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
				},
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable.",
					},
					"access_type": schema.StringAttribute{
						Optional:    true,
						Description: "Access method: BROWSER (browser access) / STREAMING (streaming access).",
					},
				},
			},
			"worker_config": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Development machine worker configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
				},
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{
						Optional:    true,
						Description: "Enable.",
					},
				},
			},
			"resource_supply_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Resource supply attribute.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
				},
				Attributes: map[string]schema.Attribute{
					"supply_type": schema.StringAttribute{
						Optional:    true,
						Description: "Resource supply type. TIDE: tidal, SPOT: spot, empty: regular postpaid by usage.",
					},
					"cluster_type": schema.StringAttribute{
						Optional:    true,
						Description: "Cluster type. Valid values: DEFAULT (default cluster) and THIRD (third-party cluster). Default value: DEFAULT.",
					},
				},
			},
			"queues": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Queue IDs.",
			},
			"desired_state": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Desired running state of the notebook managed by the provider. Valid values: START and STOP. START keeps the notebook running (StartNotebook), STOP keeps it stopped (StopNotebook).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Status of the notebook.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": tioneNotebookTimeoutsBlock(ctx),
		},
	}
}

// tioneNotebookDesiredStateStart keeps the notebook running.
const tioneNotebookDesiredStateStart = "START"

// tioneNotebookDesiredStateStop keeps the notebook stopped.
const tioneNotebookDesiredStateStop = "STOP"

// tioneNotebookStatusesRunning is the set of statuses meaning the notebook
// is running.
var tioneNotebookStatusesRunning = []string{TioneNotebookStatusRunning}

// tioneNotebookStatusesStopped is the set of statuses meaning the notebook
// is stopped.
var tioneNotebookStatusesStopped = []string{TioneNotebookStatusStopped}

// tioneNotebookStatusesSettled is the set of statuses meaning no transient
// start/stop operation is in progress.
var tioneNotebookStatusesSettled = []string{TioneNotebookStatusStopped, TioneNotebookStatusRunning}

// defaultTioneNotebookAsyncTimeout is the built-in maximum duration to wait
// for an asynchronous notebook operation when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "30m" }`.
const defaultTioneNotebookAsyncTimeout = 30 * time.Minute

// tioneNotebookTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module.
func tioneNotebookTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous update task. Default is `30m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous deletion task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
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

	createNotebookRequest := tionev20211111.NewCreateNotebookRequest()
	resp.Diagnostics.Append(expandTioneNotebookCreateRequest(ctx, &plan, createNotebookRequest)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(r.Client())

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultTioneNotebookAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	notebookId, err := service.CreateNotebook(ctx, createNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE notebook",
			fmt.Sprintf("CreateNotebook failed: %v", err),
		)

		return
	}

	if notebookId == "" {
		resp.Diagnostics.AddError(
			"Error creating TI-ONE notebook",
			"CreateNotebook returned an empty notebook id.",
		)

		return
	}

	plan.Id = types.StringValue(notebookId)

	planned := plan
	normalizeTioneNotebookComputedUnknowns(ctx, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateNotebook is asynchronous: the notebook is created in the Stopped
	// state and must become readable before the desired state can be applied.
	if err := service.WaitTioneNotebookResult(ctx, notebookId, plan.TiProjectId.ValueString(), tioneNotebookStatusesSettled, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE notebook creation",
			fmt.Sprintf("notebook creation wait failed: %v", err),
		)

		return
	}

	// Apply the desired running state: the notebook is created in the Stopped
	// state and must settle before the desired state is applied. Only a
	// transition that differs from the current cloud status is issued.
	switch plan.DesiredState.ValueString() {
	case tioneNotebookDesiredStateStart:
		if diags := startTioneNotebook(ctx, service, notebookId, plan.TiProjectId, timeout); diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}
	case tioneNotebookDesiredStateStop:
		if diags := stopTioneNotebook(ctx, service, notebookId, plan.TiProjectId, timeout); diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	notebook, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE notebook after create", err.Error())
		return
	}

	applyTioneNotebookReadBack(ctx, &planned, notebook, &resp.Diagnostics)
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

	notebook, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		// Confirmed "not found" on the cloud side => drop it from state so
		// Terraform plans a recreation. The judgement stays inline in Read.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("TI-ONE notebook %s not found, removing from state.", notebookId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading TI-ONE notebook", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshTioneNotebookModel(ctx, &state, notebook)...)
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
	tiProjectId := plan.TiProjectId.ValueString()

	service := NewTioneService(r.Client())

	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultTioneNotebookAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// desired_state drives StartNotebook / StopNotebook: call one of them
	// only when the user changed it (a cloud-side drift of `status` is not a
	// desired_state change and must not trigger a start/stop).
	if !plan.DesiredState.IsUnknown() && !plan.DesiredState.Equal(state.DesiredState) {
		if diags := applyTioneNotebookDesiredState(ctx, service, notebookId, plan.TiProjectId, plan.DesiredState.ValueString(), timeout); diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}
	}

	// ModifyNotebook covers every configurable attribute except the tags, the
	// create-only attributes (replace modifiers) and the desired state, so
	// it is called when any of them changed. A planned UNKNOWN value is NOT
	// a change.
	if tioneNotebookModifyNeeded(ctx, &plan, &state) {
		modifyNotebookRequest := tionev20211111.NewModifyNotebookRequest()
		resp.Diagnostics.Append(expandTioneNotebookModifyRequest(ctx, &plan, modifyNotebookRequest)...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyNotebookRequest.Id = fwHelper.String(notebookId)

		if err := service.ModifyNotebook(ctx, modifyNotebookRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TI-ONE notebook",
				fmt.Sprintf("ModifyNotebook failed: %v", err),
			)

			return
		}

		// ModifyNotebook is asynchronous: wait until the notebook settles.
		if err := service.WaitTioneNotebookResult(ctx, notebookId, tiProjectId, tioneNotebookStatusesSettled, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for TI-ONE notebook update",
				fmt.Sprintf("notebook update wait failed: %v", err),
			)

			return
		}
	}

	// ModifyNotebookTags is a synchronous API dedicated to the tags.
	if !plan.Tags.IsUnknown() && !plan.Tags.Equal(state.Tags) {
		modifyNotebookTagsRequest := tionev20211111.NewModifyNotebookTagsRequest()
		modifyNotebookTagsRequest.Id = fwHelper.String(notebookId)
		modifyNotebookTagsRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
		modifyNotebookTagsRequest.Tags = expandTioneNotebookTags(ctx, plan.Tags, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyNotebookTags(ctx, modifyNotebookTagsRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TI-ONE notebook tags",
				fmt.Sprintf("ModifyNotebookTags failed: %v", err),
			)

			return
		}
	}

	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)

	notebook, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading TI-ONE notebook after update", err.Error())
		return
	}

	plan.Id = state.Id
	applyTioneNotebookReadBack(ctx, &plan, notebook, &resp.Diagnostics)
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
	tiProjectId := state.TiProjectId.ValueString()

	service := NewTioneService(r.Client())

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultTioneNotebookAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The cloud only deletes a stopped notebook: stopTioneNotebook checks the
	// current status and stops a running one first, so a destroy never
	// deadlocks on a billing instance (a stopped notebook is left alone).
	if diags := stopTioneNotebook(ctx, service, notebookId, state.TiProjectId, timeout); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	deleteNotebookRequest := tionev20211111.NewDeleteNotebookRequest()
	deleteNotebookRequest.Id = fwHelper.String(notebookId)
	deleteNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(state.TiProjectId)

	if err := service.DeleteNotebook(ctx, deleteNotebookRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TI-ONE notebook",
			fmt.Sprintf("DeleteNotebook failed: %v", err),
		)

		return
	}

	// DeleteNotebook is asynchronous: the instance-status wait polls
	// DescribeNotebook until the notebook no longer exists.
	if err := service.WaitTioneNotebookDestroyed(ctx, notebookId, tiProjectId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for TI-ONE notebook deletion",
			fmt.Sprintf("notebook deletion wait failed: %v", err),
		)

		return
	}
}

// startTioneNotebook issues StartNotebook and waits for the Running status.
func startTioneNotebook(ctx context.Context, service TioneService, notebookId string, tiProjectId types.String, timeout time.Duration) diag.Diagnostics {
	var diags diag.Diagnostics

	// Already running: nothing to start (the cloud rejects a redundant start).
	// A failed status read falls through so the real error surfaces from StartNotebook.
	if status, err := describeTioneNotebookStatus(ctx, service, notebookId, tiProjectId); err == nil && status == TioneNotebookStatusRunning {
		return diags
	}

	startNotebookRequest := tionev20211111.NewStartNotebookRequest()
	startNotebookRequest.Id = fwHelper.String(notebookId)
	startNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(tiProjectId)

	if err := service.StartNotebook(ctx, startNotebookRequest); err != nil {
		diags.AddError(
			"Error starting TI-ONE notebook",
			fmt.Sprintf("StartNotebook failed: %v", err),
		)

		return diags
	}

	if err := service.WaitTioneNotebookResult(ctx, notebookId, tiProjectId.ValueString(), tioneNotebookStatusesRunning, timeout); err != nil {
		diags.AddError(
			"Error waiting for TI-ONE notebook to start",
			fmt.Sprintf("notebook start wait failed: %v", err),
		)
	}

	return diags
}

// stopTioneNotebook issues StopNotebook and waits for the Stopped status.
func stopTioneNotebook(ctx context.Context, service TioneService, notebookId string, tiProjectId types.String, timeout time.Duration) diag.Diagnostics {
	var diags diag.Diagnostics

	// Already stopped (e.g. freshly created) or gone: nothing to stop (the
	// cloud rejects StopNotebook on a stopped notebook and on a missing one).
	if status, err := describeTioneNotebookStatus(ctx, service, notebookId, tiProjectId); err != nil || status == TioneNotebookStatusStopped {
		return diags
	}

	stopNotebookRequest := tionev20211111.NewStopNotebookRequest()
	stopNotebookRequest.Id = fwHelper.String(notebookId)
	stopNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(tiProjectId)

	if err := service.StopNotebook(ctx, stopNotebookRequest); err != nil {
		diags.AddError(
			"Error stopping TI-ONE notebook",
			fmt.Sprintf("StopNotebook failed: %v", err),
		)

		return diags
	}

	if err := service.WaitTioneNotebookResult(ctx, notebookId, tiProjectId.ValueString(), tioneNotebookStatusesStopped, timeout); err != nil {
		diags.AddError(
			"Error waiting for TI-ONE notebook to stop",
			fmt.Sprintf("notebook stop wait failed: %v", err),
		)
	}

	return diags
}

// describeTioneNotebookStatus reads the current cloud status of a notebook. A
// read failure is returned as-is and treated as "unknown" by the callers,
// which then fall through to the write call so the real error surfaces.
func describeTioneNotebookStatus(ctx context.Context, service TioneService, notebookId string, tiProjectId types.String) (string, error) {
	describeNotebookRequest := tionev20211111.NewDescribeNotebookRequest()
	describeNotebookRequest.Id = fwHelper.String(notebookId)
	describeNotebookRequest.TiProjectId = fwHelper.StringPointerFromValue(tiProjectId)

	notebook, err := service.DescribeNotebook(ctx, describeNotebookRequest)
	if err != nil {
		return "", err
	}

	return fwHelper.StringOrEmpty(notebook.Status), nil
}

// applyTioneNotebookDesiredState issues the StartNotebook / StopNotebook call
// matching the desired state.
func applyTioneNotebookDesiredState(ctx context.Context, service TioneService, notebookId string, tiProjectId types.String, desiredState string, timeout time.Duration) diag.Diagnostics {
	switch desiredState {
	case tioneNotebookDesiredStateStart:
		return startTioneNotebook(ctx, service, notebookId, tiProjectId, timeout)
	case tioneNotebookDesiredStateStop:
		return stopTioneNotebook(ctx, service, notebookId, tiProjectId, timeout)
	default:
		var diags diag.Diagnostics
		diags.AddError(
			"Invalid desired_state",
			fmt.Sprintf("desired_state %q is not supported, valid values are %s and %s", desiredState, tioneNotebookDesiredStateStart, tioneNotebookDesiredStateStop),
		)

		return diags
	}
}

// expandTioneNotebookCreateRequest fills the CreateNotebook request from the
// planned model.
func expandTioneNotebookCreateRequest(ctx context.Context, plan *TioneNotebookResourceModel, request *tionev20211111.CreateNotebookRequest) diag.Diagnostics {
	var diags diag.Diagnostics

	request.Name = fwHelper.StringPointerFromValue(plan.Name)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.ResourceConf = expandTioneNotebookResourceConf(ctx, plan.ResourceConf, &diags)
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
	request.VolumeSourceCFS = expandTioneNotebookCFSConfig(ctx, plan.VolumeSourceCFS, &diags)
	request.LogConfig = expandTioneNotebookLogConfig(ctx, plan.LogConfig, &diags)
	request.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
	request.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
	request.AdditionalCodeRepoIds = fwHelper.PointersFromList[string](ctx, plan.AdditionalCodeRepoIds, &diags)
	request.AutomaticStopTime = fwHelper.Uint64PointerFromValue(plan.AutomaticStopTime)
	request.Tags = expandTioneNotebookTags(ctx, plan.Tags, &diags)
	request.DataConfigs = expandTioneNotebookDataConfigs(ctx, plan.DataConfigs, &diags)
	request.ImageInfo = expandTioneNotebookImageInfo(ctx, plan.ImageInfo, &diags)
	request.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
	request.SSHConfig = expandTioneNotebookSSHConfig(ctx, plan.SSHConfig, &diags)
	request.VolumeSourceGooseFS = expandTioneNotebookGooseFS(ctx, plan.VolumeSourceGooseFS, &diags)
	request.Envs = expandTioneNotebookEnvs(ctx, plan.Envs, &diags)
	request.ExposePortConfig = expandTioneNotebookExposePortConfig(ctx, plan.ExposePortConfig, &diags)
	request.SystemDiskConfig = expandTioneNotebookSystemDiskConfig(ctx, plan.SystemDiskConfig, &diags)
	request.Description = fwHelper.StringPointerFromValue(plan.Description)
	request.IsaacSimConfig = expandTioneNotebookIsaacSimConfig(ctx, plan.IsaacSimConfig, &diags)
	request.WorkerConfig = expandTioneNotebookWorkerConfig(ctx, plan.WorkerConfig, &diags)
	request.ResourceSupplyAttribute = expandTioneNotebookResourceSupplyAttribute(ctx, plan.ResourceSupplyAttribute, &diags)
	request.Queues = fwHelper.PointersFromList[string](ctx, plan.Queues, &diags)

	return diags
}

// expandTioneNotebookModifyRequest fills the ModifyNotebook request from the
// planned model. ModifyNotebook does not accept the create-only attributes
// (vpc_id, subnet_id, volume_source_type, volume_source_cfs,
// volume_source_goose_fs, expose_port_config, system_disk_config,
// isaac_sim_config, worker_config, resource_supply_attribute, queues) nor the
// tags (ModifyNotebookTags is dedicated to them).
func expandTioneNotebookModifyRequest(ctx context.Context, plan *TioneNotebookResourceModel, request *tionev20211111.ModifyNotebookRequest) diag.Diagnostics {
	var diags diag.Diagnostics

	request.Name = fwHelper.StringPointerFromValue(plan.Name)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.ResourceConf = expandTioneNotebookResourceConf(ctx, plan.ResourceConf, &diags)
	request.AutoStopping = fwHelper.BoolPointerFromValue(plan.AutoStopping)
	request.DirectInternetAccess = fwHelper.BoolPointerFromValue(plan.DirectInternetAccess)
	request.RootAccess = fwHelper.BoolPointerFromValue(plan.RootAccess)
	request.LogEnable = fwHelper.BoolPointerFromValue(plan.LogEnable)
	request.TiProjectId = fwHelper.StringPointerFromValue(plan.TiProjectId)
	request.ResourceGroupId = fwHelper.StringPointerFromValue(plan.ResourceGroupId)
	request.VolumeSizeInGB = fwHelper.Uint64PointerFromValue(plan.VolumeSizeInGB)
	request.LifecycleScriptId = fwHelper.StringPointerFromValue(plan.LifecycleScriptId)
	request.DefaultCodeRepoId = fwHelper.StringPointerFromValue(plan.DefaultCodeRepoId)
	request.AdditionalCodeRepoIds = fwHelper.PointersFromList[string](ctx, plan.AdditionalCodeRepoIds, &diags)
	request.AutomaticStopTime = fwHelper.Int64PointerFromValue(plan.AutomaticStopTime)
	request.DataConfigs = expandTioneNotebookDataConfigs(ctx, plan.DataConfigs, &diags)
	request.ImageInfo = expandTioneNotebookImageInfo(ctx, plan.ImageInfo, &diags)
	request.ImageType = fwHelper.StringPointerFromValue(plan.ImageType)
	request.SSHConfig = expandTioneNotebookSSHConfig(ctx, plan.SSHConfig, &diags)
	request.Envs = expandTioneNotebookEnvs(ctx, plan.Envs, &diags)
	request.Description = fwHelper.StringPointerFromValue(plan.Description)
	request.LogConfig = expandTioneNotebookLogConfig(ctx, plan.LogConfig, &diags)

	return diags
}

// tioneNotebookModifyNeeded reports whether any attribute covered by
// ModifyNotebook changed between the plan and the state. A planned UNKNOWN
// value is not a change.
func tioneNotebookModifyNeeded(ctx context.Context, plan, state *TioneNotebookResourceModel) bool {
	if !plan.Name.Equal(state.Name) {
		return true
	}
	if !plan.ChargeType.Equal(state.ChargeType) {
		return true
	}
	if !plan.LogEnable.Equal(state.LogEnable) || !plan.RootAccess.Equal(state.RootAccess) || !plan.AutoStopping.Equal(state.AutoStopping) || !plan.DirectInternetAccess.Equal(state.DirectInternetAccess) {
		return true
	}
	if !plan.ResourceGroupId.Equal(state.ResourceGroupId) {
		return true
	}
	if !plan.VolumeSizeInGB.IsUnknown() && !plan.VolumeSizeInGB.Equal(state.VolumeSizeInGB) {
		return true
	}
	if !plan.LifecycleScriptId.Equal(state.LifecycleScriptId) || !plan.DefaultCodeRepoId.Equal(state.DefaultCodeRepoId) {
		return true
	}
	if !plan.AutomaticStopTime.IsUnknown() && !plan.AutomaticStopTime.Equal(state.AutomaticStopTime) {
		return true
	}
	if !plan.Description.Equal(state.Description) || !plan.ImageType.Equal(state.ImageType) {
		return true
	}
	if !plan.ResourceConf.IsUnknown() && !plan.ResourceConf.Equal(state.ResourceConf) {
		return true
	}
	if !plan.LogConfig.IsUnknown() && !plan.LogConfig.Equal(state.LogConfig) {
		return true
	}
	if !plan.ImageInfo.IsUnknown() && !plan.ImageInfo.Equal(state.ImageInfo) {
		return true
	}
	if !plan.SSHConfig.IsUnknown() && !plan.SSHConfig.Equal(state.SSHConfig) {
		return true
	}
	if !plan.AdditionalCodeRepoIds.IsUnknown() && !plan.AdditionalCodeRepoIds.Equal(state.AdditionalCodeRepoIds) {
		return true
	}
	if !plan.DataConfigs.IsUnknown() && !plan.DataConfigs.Equal(state.DataConfigs) {
		return true
	}
	if !plan.Envs.IsUnknown() && !plan.Envs.Equal(state.Envs) {
		return true
	}

	return false
}
