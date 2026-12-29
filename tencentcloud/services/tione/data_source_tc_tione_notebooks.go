package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TioneNotebooksDataSource{}

// NewTioneNotebooksDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneNotebooksDataSource() datasource.DataSource {
	return &TioneNotebooksDataSource{}
}

// TioneNotebooksDataSource implements datasource.DataSource for
// tencentcloud_tione_notebooks.
type TioneNotebooksDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneNotebooksDataSourceModel maps the schema attributes.
type TioneNotebooksDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	TiProjectId types.String `tfsdk:"ti_project_id"`
	Order       types.String `tfsdk:"order"`
	OrderField  types.String `tfsdk:"order_field"`
	Filters     types.List   `tfsdk:"filters"`
	TagFilters  types.List   `tfsdk:"tag_filters"`
	NotebookSet types.List   `tfsdk:"notebook_set"`
}

// TioneNotebooksFilterModel is the element type of filters.
type TioneNotebooksFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneNotebooksTagFilterModel is the element type of tag_filters.
type TioneNotebooksTagFilterModel struct {
	TagKey    types.String `tfsdk:"tag_key"`
	TagValues types.List   `tfsdk:"tag_values"`
}

// TioneNotebooksItemModel is the element type of notebook_set.
type TioneNotebooksItemModel struct {
	Id                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	ChargeType              types.String `tfsdk:"charge_type"`
	ResourceConf            types.Object `tfsdk:"resource_conf"`
	ResourceGroupId         types.String `tfsdk:"resource_group_id"`
	VolumeSizeInGB          types.Int64  `tfsdk:"volume_size_in_gb"`
	BillingInfos            types.List   `tfsdk:"billing_infos"`
	Tags                    types.List   `tfsdk:"tags"`
	CreateTime              types.String `tfsdk:"create_time"`
	StartTime               types.String `tfsdk:"start_time"`
	UpdateTime              types.String `tfsdk:"update_time"`
	RuntimeInSeconds        types.Int64  `tfsdk:"runtime_in_seconds"`
	ChargeStatus            types.String `tfsdk:"charge_status"`
	Status                  types.String `tfsdk:"status"`
	FailureReason           types.String `tfsdk:"failure_reason"`
	EndTime                 types.String `tfsdk:"end_time"`
	PodName                 types.String `tfsdk:"pod_name"`
	InstanceTypeAlias       types.String `tfsdk:"instance_type_alias"`
	ResourceGroupName       types.String `tfsdk:"resource_group_name"`
	AutoStopping            types.Bool   `tfsdk:"auto_stopping"`
	AutomaticStopTime       types.Int64  `tfsdk:"automatic_stop_time"`
	VolumeSourceType        types.String `tfsdk:"volume_source_type"`
	VolumeSourceCFS         types.Object `tfsdk:"volume_source_cfs"`
	Message                 types.String `tfsdk:"message"`
	UserTypes               types.List   `tfsdk:"user_types"`
	SSHConfig               types.Object `tfsdk:"ssh_config"`
	VolumeSourceGooseFS     types.Object `tfsdk:"volume_source_goose_fs"`
	SubUin                  types.String `tfsdk:"sub_uin"`
	SubUinName              types.String `tfsdk:"sub_uin_name"`
	AppId                   types.String `tfsdk:"app_id"`
	ExposePortConfig        types.Object `tfsdk:"expose_port_config"`
	Description             types.String `tfsdk:"description"`
	LatestOperatorInfo      types.Object `tfsdk:"latest_operator_info"`
	ResourceGroupInstanceId types.String `tfsdk:"resource_group_instance_id"`
}

// TioneNotebooksResourceConfModel maps the resource_conf object.
type TioneNotebooksResourceConfModel struct {
	Cpu          types.Int64  `tfsdk:"cpu"`
	Memory       types.Int64  `tfsdk:"memory"`
	Gpu          types.Int64  `tfsdk:"gpu"`
	GpuType      types.String `tfsdk:"gpu_type"`
	InstanceType types.String `tfsdk:"instance_type"`
}

// TioneNotebooksTagModel is the element type of tags.
type TioneNotebooksTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TioneNotebooksVolumeSourceCFSModel maps the volume_source_cfs object.
type TioneNotebooksVolumeSourceCFSModel struct {
	Id              types.String `tfsdk:"id"`
	Path            types.String `tfsdk:"path"`
	MountType       types.String `tfsdk:"mount_type"`
	Protocol        types.String `tfsdk:"protocol"`
	IsPresetStorage types.Bool   `tfsdk:"is_preset_storage"`
}

// TioneNotebooksSSHConfigModel maps the ssh_config object.
type TioneNotebooksSSHConfigModel struct {
	Enable                    types.Bool   `tfsdk:"enable"`
	PublicKey                 types.String `tfsdk:"public_key"`
	Port                      types.Int64  `tfsdk:"port"`
	LoginCommand              types.String `tfsdk:"login_command"`
	IsAddressChanged          types.Bool   `tfsdk:"is_address_changed"`
	DisableSharedPublicAccess types.Bool   `tfsdk:"disable_shared_public_access"`
	PodSSHInfo                types.Object `tfsdk:"pod_ssh_info"`
}

// TioneNotebooksPodSSHInfoModel maps the pod_ssh_info object.
type TioneNotebooksPodSSHInfoModel struct {
	Host         types.String `tfsdk:"host"`
	Port         types.Int64  `tfsdk:"port"`
	LoginCommand types.String `tfsdk:"login_command"`
}

// TioneNotebooksVolumeSourceGooseFSModel maps the volume_source_goose_fs object.
type TioneNotebooksVolumeSourceGooseFSModel struct {
	Id           types.String `tfsdk:"id"`
	Type         types.String `tfsdk:"type"`
	Path         types.String `tfsdk:"path"`
	NameSpace    types.String `tfsdk:"name_space"`
	MountOptions types.String `tfsdk:"mount_options"`
	FuseOptions  types.String `tfsdk:"fuse_options"`
}

// TioneNotebooksExposePortConfigModel maps the expose_port_config object.
type TioneNotebooksExposePortConfigModel struct {
	Enable  types.Bool   `tfsdk:"enable"`
	VpcId   types.String `tfsdk:"vpc_id"`
	ClbId   types.String `tfsdk:"clb_id"`
	ClbHost types.String `tfsdk:"clb_host"`
}

// TioneNotebooksLatestOperatorInfoModel maps the latest_operator_info object.
type TioneNotebooksLatestOperatorInfoModel struct {
	SubUin             types.String `tfsdk:"sub_uin"`
	SubUinName         types.String `tfsdk:"sub_uin_name"`
	IsPlatformOperator types.Bool   `tfsdk:"is_platform_operator"`
	OperationType      types.String `tfsdk:"operation_type"`
}

// TioneNotebooksResourceConfAttrTypes is the object type of resource_conf.
var TioneNotebooksResourceConfAttrTypes = map[string]attr.Type{
	"cpu":           types.Int64Type,
	"memory":        types.Int64Type,
	"gpu":           types.Int64Type,
	"gpu_type":      types.StringType,
	"instance_type": types.StringType,
}

// TioneNotebooksTagAttrTypes is the object type of the tags elements.
var TioneNotebooksTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// TioneNotebooksVolumeSourceCFSAttrTypes is the object type of volume_source_cfs.
var TioneNotebooksVolumeSourceCFSAttrTypes = map[string]attr.Type{
	"id":                types.StringType,
	"path":              types.StringType,
	"mount_type":        types.StringType,
	"protocol":          types.StringType,
	"is_preset_storage": types.BoolType,
}

// TioneNotebooksPodSSHInfoAttrTypes is the object type of pod_ssh_info.
var TioneNotebooksPodSSHInfoAttrTypes = map[string]attr.Type{
	"host":          types.StringType,
	"port":          types.Int64Type,
	"login_command": types.StringType,
}

// TioneNotebooksSSHConfigAttrTypes is the object type of ssh_config.
var TioneNotebooksSSHConfigAttrTypes = map[string]attr.Type{
	"enable":                       types.BoolType,
	"public_key":                   types.StringType,
	"port":                         types.Int64Type,
	"login_command":                types.StringType,
	"is_address_changed":           types.BoolType,
	"disable_shared_public_access": types.BoolType,
	"pod_ssh_info":                 types.ObjectType{AttrTypes: TioneNotebooksPodSSHInfoAttrTypes},
}

// TioneNotebooksVolumeSourceGooseFSAttrTypes is the object type of volume_source_goose_fs.
var TioneNotebooksVolumeSourceGooseFSAttrTypes = map[string]attr.Type{
	"id":            types.StringType,
	"type":          types.StringType,
	"path":          types.StringType,
	"name_space":    types.StringType,
	"mount_options": types.StringType,
	"fuse_options":  types.StringType,
}

// TioneNotebooksExposePortConfigAttrTypes is the object type of expose_port_config.
var TioneNotebooksExposePortConfigAttrTypes = map[string]attr.Type{
	"enable":   types.BoolType,
	"vpc_id":   types.StringType,
	"clb_id":   types.StringType,
	"clb_host": types.StringType,
}

// TioneNotebooksLatestOperatorInfoAttrTypes is the object type of latest_operator_info.
var TioneNotebooksLatestOperatorInfoAttrTypes = map[string]attr.Type{
	"sub_uin":              types.StringType,
	"sub_uin_name":         types.StringType,
	"is_platform_operator": types.BoolType,
	"operation_type":       types.StringType,
}

// TioneNotebooksItemAttrTypes is the object type of the notebook_set elements.
var TioneNotebooksItemAttrTypes = map[string]attr.Type{
	"id":                         types.StringType,
	"name":                       types.StringType,
	"charge_type":                types.StringType,
	"resource_conf":              types.ObjectType{AttrTypes: TioneNotebooksResourceConfAttrTypes},
	"resource_group_id":          types.StringType,
	"volume_size_in_gb":          types.Int64Type,
	"billing_infos":              types.ListType{ElemType: types.StringType},
	"tags":                       types.ListType{ElemType: types.ObjectType{AttrTypes: TioneNotebooksTagAttrTypes}},
	"create_time":                types.StringType,
	"start_time":                 types.StringType,
	"update_time":                types.StringType,
	"runtime_in_seconds":         types.Int64Type,
	"charge_status":              types.StringType,
	"status":                     types.StringType,
	"failure_reason":             types.StringType,
	"end_time":                   types.StringType,
	"pod_name":                   types.StringType,
	"instance_type_alias":        types.StringType,
	"resource_group_name":        types.StringType,
	"auto_stopping":              types.BoolType,
	"automatic_stop_time":        types.Int64Type,
	"volume_source_type":         types.StringType,
	"volume_source_cfs":          types.ObjectType{AttrTypes: TioneNotebooksVolumeSourceCFSAttrTypes},
	"message":                    types.StringType,
	"user_types":                 types.ListType{ElemType: types.StringType},
	"ssh_config":                 types.ObjectType{AttrTypes: TioneNotebooksSSHConfigAttrTypes},
	"volume_source_goose_fs":     types.ObjectType{AttrTypes: TioneNotebooksVolumeSourceGooseFSAttrTypes},
	"sub_uin":                    types.StringType,
	"sub_uin_name":               types.StringType,
	"app_id":                     types.StringType,
	"expose_port_config":         types.ObjectType{AttrTypes: TioneNotebooksExposePortConfigAttrTypes},
	"description":                types.StringType,
	"latest_operator_info":       types.ObjectType{AttrTypes: TioneNotebooksLatestOperatorInfoAttrTypes},
	"resource_group_instance_id": types.StringType,
}

func (d *TioneNotebooksDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_notebooks"
}

func (d *TioneNotebooksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TI-ONE notebooks.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order of the output list. Valid values: ASC (ascending order), DESC (descending order). Default value: DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "Field to sort by, such as CreateTime and UpdateTime. Default value: UpdateTime.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filters, e.g. [{ \"Name\": \"Id\", \"Values\": [\"nb-123456789\"] }]. Value range: Name (name): notebook1; Id (notebook ID): nb-123456789; Status (status): Starting / Running / Stopped / Stopping / Failed / SubmitFailed; Creator (creator uin): 100014761913; ChargeType (billing type): PREPAID (prepaid) / POSTPAID_BY_HOUR (postpaid); ChargeStatus (billing status): NOT_BILLING (not billed) / BILLING (billing) / BILLING_STORAGE (storage billing) / ARREARS_STOP (stopped for arrears); DefaultCodeRepoId (default code repository ID): cr-123456789; AdditionalCodeRepoId (associated code repository ID): cr-123456789; LifecycleScriptId (lifecycle ID): ls-12312312311312.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Filter field name.",
						},
						"values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Filter field values.",
						},
						"negative": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable reverse query.",
						},
						"fuzzy": schema.BoolAttribute{
							Optional:    true,
							Description: "Whether to enable fuzzy matching.",
						},
					},
				},
			},
			"tag_filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Tag filter, e.g. [{ \"TagKey\": \"TagKeyA\", \"TagValue\": [\"TagValueA\"] }].",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Optional:    true,
							Description: "Tag key.",
						},
						"tag_values": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Multiple tag values.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"notebook_set": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Notebook details.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "Notebook ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Notebook name.",
						},
						"charge_type": schema.StringAttribute{
							Computed:    true,
							Description: "Billing mode.",
						},
						"resource_conf": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Resource configuration.",
							Attributes: map[string]schema.Attribute{
								"cpu": schema.Int64Attribute{
									Computed:    true,
									Description: "CPU processor resource, in units of 1/1000 core (for prepaid).",
								},
								"memory": schema.Int64Attribute{
									Computed:    true,
									Description: "Memory resource, in units of 1M (for prepaid).",
								},
								"gpu": schema.Int64Attribute{
									Computed:    true,
									Description: "GPU card resource, in units of 1/100 card; for example, when GpuType=T4, 1 GPU = 1/100 T4 card (for prepaid).",
								},
								"gpu_type": schema.StringAttribute{
									Computed:    true,
									Description: "GpuType card type. Refer to the corresponding card type on the resource group, e.g. H800, A800, A100, T4, P4, V100 (for prepaid).",
								},
								"instance_type": schema.StringAttribute{
									Computed:    true,
									Description: "Compute specification (for postpaid). Valid values: TI.S.LARGE.POST: 4C8G; TI.S.2XLARGE16.POST: 8C16G; TI.S.2XLARGE32.POST: 8C32G; TI.S.4XLARGE32.POST: 16C32G; TI.S.4XLARGE64.POST: 16C64G; TI.S.6XLARGE48.POST: 24C48G; TI.S.6XLARGE96.POST: 24C96G; TI.S.8XLARGE64.POST: 32C64G; TI.S.8XLARGE128.POST: 32C128G; TI.GN10.2XLARGE40.POST: 8C40G V100*1; TI.GN10.5XLARGE80.POST: 18C80G V100*2; TI.GN10.10XLARGE160.POST: 32C160G V100*4; TI.GN10.20XLARGE320.POST: 72C320G V100*8; TI.GN7.8XLARGE128.POST: 32C128G T4*1; TI.GN7.10XLARGE160.POST: 40C160G T4*2; TI.GN7.20XLARGE320.POST: 80C320G T4*4. Note: This field may return null, indicating that no valid values can be obtained.",
								},
							},
						},
						"resource_group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Prepaid resource group.",
						},
						"volume_size_in_gb": schema.Int64Attribute{
							Computed:    true,
							Description: "Storage volume size.",
						},
						"billing_infos": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Billing amount information, e.g. 2.00 CNY/hour (for postpaid).",
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Tag configuration.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Tag key.Note: This field may return null, indicating that no valid values can be obtained.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
									},
								},
							},
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"start_time": schema.StringAttribute{
							Computed:    true,
							Description: "Start time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Update time.",
						},
						"runtime_in_seconds": schema.Int64Attribute{
							Computed:    true,
							Description: "Running time.",
						},
						"charge_status": schema.StringAttribute{
							Computed:    true,
							Description: "Billing status.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Status.",
						},
						"failure_reason": schema.StringAttribute{
							Computed:    true,
							Description: "Failure reason.",
						},
						"end_time": schema.StringAttribute{
							Computed:    true,
							Description: "End time.",
						},
						"pod_name": schema.StringAttribute{
							Computed:    true,
							Description: "Pod name.",
						},
						"instance_type_alias": schema.StringAttribute{
							Computed:    true,
							Description: "Postpaid resource specification name.",
						},
						"resource_group_name": schema.StringAttribute{
							Computed:    true,
							Description: "Prepaid resource group name.",
						},
						"auto_stopping": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether to enable automatic termination.",
						},
						"automatic_stop_time": schema.Int64Attribute{
							Computed:    true,
							Description: "Automatic stop time.",
						},
						"volume_source_type": schema.StringAttribute{
							Computed:    true,
							Description: "Storage type. Valid values: FREE: free storage for prepaid; CLOUD_PREMIUM: high-performance cloud disk; CLOUD_SSD: SSD cloud disk; CFS: CFS storage, including NFS and turbo.",
						},
						"volume_source_cfs": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "CFS storage configuration.",
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Computed:    true,
									Description: "CFS instance ID.",
								},
								"path": schema.StringAttribute{
									Computed:    true,
									Description: "Storage path.",
								},
								"mount_type": schema.StringAttribute{
									Computed:    true,
									Description: "Mounting type of CFS. Valid values: STORAGE and SOURCE, which respectively indicate the storage expansion mode and the data source mode. The default value is STORAGE.Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"protocol": schema.StringAttribute{
									Computed:    true,
									Description: "Protocol. Valid values: NFS and TURBO.Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"is_preset_storage": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether the storage is platform preset.",
								},
							},
						},
						"message": schema.StringAttribute{
							Computed:    true,
							Description: "Notebook information.",
						},
						"user_types": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Notebook user type.",
						},
						"ssh_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "SSH configuration.",
							Attributes: map[string]schema.Attribute{
								"enable": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to enable SSH. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"public_key": schema.StringAttribute{
									Computed:    true,
									Description: "Public key information. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"port": schema.Int64Attribute{
									Computed:    true,
									Description: "Port number. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"login_command": schema.StringAttribute{
									Computed:    true,
									Description: "Login command. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"is_address_changed": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to change the login address. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"disable_shared_public_access": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to disable shared public network access for SSH. Takes effect only when SSHConfig.Enable is true. false or not specified means using the shared public network entry; true means enabling only task SSH without applying for a shared public network entry. Default: false.",
								},
								"pod_ssh_info": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Pod access information. Note: This field may return null, indicating that no valid values can be obtained.",
									Attributes: map[string]schema.Attribute{
										"host": schema.StringAttribute{
											Computed:    true,
											Description: "IP address of the Pod.",
										},
										"port": schema.Int64Attribute{
											Computed:    true,
											Description: "SSH port of the Pod.",
										},
										"login_command": schema.StringAttribute{
											Computed:    true,
											Description: "SSH access command.",
										},
									},
								},
							},
						},
						"volume_source_goose_fs": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "GooseFS storage configuration.",
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Computed:    true,
									Description: "GooseFS instance ID. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"type": schema.StringAttribute{
									Computed:    true,
									Description: "GooseFS type, including GooseFS and GooseFSx. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"path": schema.StringAttribute{
									Computed:    true,
									Description: "Path to mount the GooseFSx instance. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"name_space": schema.StringAttribute{
									Computed:    true,
									Description: "GooseFS namespace. Note: This field may return null, indicating that no valid values can be obtained.",
								},
								"mount_options": schema.StringAttribute{
									Computed:    true,
									Description: "Mount parameters of the client, comma-separated parameter names.",
								},
								"fuse_options": schema.StringAttribute{
									Computed:    true,
									Description: "GooseFS FUSE, supports user-defined configuration; the input format is parameter names separated by spaces.",
								},
							},
						},
						"sub_uin": schema.StringAttribute{
							Computed:    true,
							Description: "Sub-user ID.",
						},
						"sub_uin_name": schema.StringAttribute{
							Computed:    true,
							Description: "Sub-user name.",
						},
						"app_id": schema.StringAttribute{
							Computed:    true,
							Description: "AppId.",
						},
						"expose_port_config": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Container service exposed port configuration.",
							Attributes: map[string]schema.Attribute{
								"enable": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether to enable exposing container service ports.",
								},
								"vpc_id": schema.StringAttribute{
									Computed:    true,
									Description: "VPC ID.",
								},
								"clb_id": schema.StringAttribute{
									Computed:    true,
									Description: "CLB ID.",
								},
								"clb_host": schema.StringAttribute{
									Computed:    true,
									Description: "CLB domain.",
								},
							},
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Description.",
						},
						"latest_operator_info": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Operator information.",
							Attributes: map[string]schema.Attribute{
								"sub_uin": schema.StringAttribute{
									Computed:    true,
									Description: "Operator sub-account UIN.",
								},
								"sub_uin_name": schema.StringAttribute{
									Computed:    true,
									Description: "Operator sub-account name.",
								},
								"is_platform_operator": schema.BoolAttribute{
									Computed:    true,
									Description: "Whether it is a platform operation.",
								},
								"operation_type": schema.StringAttribute{
									Computed:    true,
									Description: "Operation type.",
								},
							},
						},
						"resource_group_instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Prepaid dedicated resource group.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneNotebooksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneNotebooksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeNotebooksRequest := tionev20211111.NewDescribeNotebooksRequest()
	describeNotebooksRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeNotebooksRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeNotebooksRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneNotebooksFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		filters := make([]*tionev20211111.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &tionev20211111.Filter{
				Name:     fwHelper.StringPointerFromValue(fm.Name),
				Negative: fm.Negative.ValueBoolPointer(),
				Fuzzy:    fm.Fuzzy.ValueBoolPointer(),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			filters = append(filters, filter)
		}
		describeNotebooksRequest.Filters = filters
	}

	if !config.TagFilters.IsNull() && !config.TagFilters.IsUnknown() {
		var tagFilterModels []TioneNotebooksTagFilterModel
		resp.Diagnostics.Append(config.TagFilters.ElementsAs(ctx, &tagFilterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		tagFilters := make([]*tionev20211111.TagFilter, 0, len(tagFilterModels))
		for _, tm := range tagFilterModels {
			tagFilter := &tionev20211111.TagFilter{
				TagKey: fwHelper.StringPointerFromValue(tm.TagKey),
			}
			tagFilter.TagValues = fwHelper.PointersFromList[string](ctx, tm.TagValues, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			tagFilters = append(tagFilters, tagFilter)
		}
		describeNotebooksRequest.TagFilters = tagFilters
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	notebooks, err := service.DescribeNotebooks(ctx, describeNotebooksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE notebooks",
			fmt.Sprintf("DescribeNotebooks failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneNotebooksItemModel, 0, len(notebooks))
	var itemDiags diag.Diagnostics
	for _, notebook := range notebooks {
		if notebook == nil {
			continue
		}

		item, d := flattenTioneNotebookItem(ctx, notebook)
		itemDiags.Append(d...)
		if itemDiags.HasError() {
			break
		}
		items = append(items, item)
	}
	resp.Diagnostics.Append(itemDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneNotebooksItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.NotebookSet = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneNotebookItem converts one SDK notebook item into its model.
func flattenTioneNotebookItem(ctx context.Context, notebook *tionev20211111.NotebookSetItem) (TioneNotebooksItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneNotebooksItemModel{
		Id:                      types.StringPointerValue(notebook.Id),
		Name:                    types.StringPointerValue(notebook.Name),
		ChargeType:              types.StringPointerValue(notebook.ChargeType),
		ResourceConf:            flattenTioneNotebookResourceConf(ctx, notebook.ResourceConf, &diags),
		ResourceGroupId:         types.StringPointerValue(notebook.ResourceGroupId),
		VolumeSizeInGB:          fwHelper.Int64ValueFromUint(notebook.VolumeSizeInGB),
		BillingInfos:            fwHelper.ListFromPointers(ctx, types.StringType, notebook.BillingInfos, &diags),
		Tags:                    flattenTioneNotebookTags(ctx, notebook.Tags, &diags),
		CreateTime:              types.StringPointerValue(notebook.CreateTime),
		StartTime:               types.StringPointerValue(notebook.StartTime),
		UpdateTime:              types.StringPointerValue(notebook.UpdateTime),
		RuntimeInSeconds:        fwHelper.Int64ValueFromUint(notebook.RuntimeInSeconds),
		ChargeStatus:            types.StringPointerValue(notebook.ChargeStatus),
		Status:                  types.StringPointerValue(notebook.Status),
		FailureReason:           types.StringPointerValue(notebook.FailureReason),
		EndTime:                 types.StringPointerValue(notebook.EndTime),
		PodName:                 types.StringPointerValue(notebook.PodName),
		InstanceTypeAlias:       types.StringPointerValue(notebook.InstanceTypeAlias),
		ResourceGroupName:       types.StringPointerValue(notebook.ResourceGroupName),
		AutoStopping:            types.BoolPointerValue(notebook.AutoStopping),
		AutomaticStopTime:       fwHelper.Int64ValueFromUint(notebook.AutomaticStopTime),
		VolumeSourceType:        types.StringPointerValue(notebook.VolumeSourceType),
		VolumeSourceCFS:         flattenTioneNotebookVolumeSourceCFS(ctx, notebook.VolumeSourceCFS, &diags),
		Message:                 types.StringPointerValue(notebook.Message),
		UserTypes:               fwHelper.ListFromPointers(ctx, types.StringType, notebook.UserTypes, &diags),
		SSHConfig:               flattenTioneNotebookSSHConfig(ctx, notebook.SSHConfig, &diags),
		VolumeSourceGooseFS:     flattenTioneNotebookVolumeSourceGooseFS(ctx, notebook.VolumeSourceGooseFS, &diags),
		SubUin:                  types.StringPointerValue(notebook.SubUin),
		SubUinName:              types.StringPointerValue(notebook.SubUinName),
		AppId:                   types.StringPointerValue(notebook.AppId),
		ExposePortConfig:        flattenTioneNotebookExposePortConfig(ctx, notebook.ExposePortConfig, &diags),
		Description:             types.StringPointerValue(notebook.Description),
		LatestOperatorInfo:      flattenTioneNotebookLatestOperatorInfo(ctx, notebook.LatestOperatorInfo, &diags),
		ResourceGroupInstanceId: types.StringPointerValue(notebook.ResourceGroupInstanceId),
	}

	return model, diags
}

// flattenTioneNotebookResourceConf converts the SDK resource configuration
// into a types.Object (nil -> null object).
func flattenTioneNotebookResourceConf(ctx context.Context, cloud *tionev20211111.ResourceConf, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksResourceConfAttrTypes)
	}

	model := TioneNotebooksResourceConfModel{
		Cpu:          fwHelper.Int64ValueFromUint(cloud.Cpu),
		Memory:       fwHelper.Int64ValueFromUint(cloud.Memory),
		Gpu:          fwHelper.Int64ValueFromUint(cloud.Gpu),
		GpuType:      types.StringPointerValue(cloud.GpuType),
		InstanceType: types.StringPointerValue(cloud.InstanceType),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksResourceConfAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookTags converts the SDK tag list into a types.List of
// TioneNotebooksTagModel (nil -> null list).
func flattenTioneNotebookTags(ctx context.Context, tags []*tionev20211111.Tag, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneNotebooksTagAttrTypes})
	}

	items := make([]TioneNotebooksTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		items = append(items, TioneNotebooksTagModel{
			TagKey:   types.StringPointerValue(tag.TagKey),
			TagValue: types.StringPointerValue(tag.TagValue),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneNotebooksTagAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneNotebookVolumeSourceCFS converts the SDK CFS configuration into
// a types.Object (nil -> null object).
func flattenTioneNotebookVolumeSourceCFS(ctx context.Context, cloud *tionev20211111.CFSConfig, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksVolumeSourceCFSAttrTypes)
	}

	model := TioneNotebooksVolumeSourceCFSModel{
		Id:              types.StringPointerValue(cloud.Id),
		Path:            types.StringPointerValue(cloud.Path),
		MountType:       types.StringPointerValue(cloud.MountType),
		Protocol:        types.StringPointerValue(cloud.Protocol),
		IsPresetStorage: types.BoolPointerValue(cloud.IsPresetStorage),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksVolumeSourceCFSAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookPodSSHInfo converts the SDK Pod SSH access information
// into a types.Object (nil -> null object).
func flattenTioneNotebookPodSSHInfo(ctx context.Context, cloud *tionev20211111.PodSSHInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksPodSSHInfoAttrTypes)
	}

	model := TioneNotebooksPodSSHInfoModel{
		Host:         types.StringPointerValue(cloud.Host),
		Port:         fwHelper.Int64ValueOrNull(cloud.Port),
		LoginCommand: types.StringPointerValue(cloud.LoginCommand),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksPodSSHInfoAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookSSHConfig converts the SDK SSH configuration into a
// types.Object (nil -> null object).
func flattenTioneNotebookSSHConfig(ctx context.Context, cloud *tionev20211111.SSHConfig, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksSSHConfigAttrTypes)
	}

	model := TioneNotebooksSSHConfigModel{
		Enable:                    types.BoolPointerValue(cloud.Enable),
		PublicKey:                 types.StringPointerValue(cloud.PublicKey),
		Port:                      fwHelper.Int64ValueOrNull(cloud.Port),
		LoginCommand:              types.StringPointerValue(cloud.LoginCommand),
		IsAddressChanged:          types.BoolPointerValue(cloud.IsAddressChanged),
		DisableSharedPublicAccess: types.BoolPointerValue(cloud.DisableSharedPublicAccess),
		PodSSHInfo:                flattenTioneNotebookPodSSHInfo(ctx, cloud.PodSSHInfo, diags),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksSSHConfigAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookVolumeSourceGooseFS converts the SDK GooseFS
// configuration into a types.Object (nil -> null object).
func flattenTioneNotebookVolumeSourceGooseFS(ctx context.Context, cloud *tionev20211111.GooseFS, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksVolumeSourceGooseFSAttrTypes)
	}

	model := TioneNotebooksVolumeSourceGooseFSModel{
		Id:           types.StringPointerValue(cloud.Id),
		Type:         types.StringPointerValue(cloud.Type),
		Path:         types.StringPointerValue(cloud.Path),
		NameSpace:    types.StringPointerValue(cloud.NameSpace),
		MountOptions: types.StringPointerValue(cloud.MountOptions),
		FuseOptions:  types.StringPointerValue(cloud.FuseOptions),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksVolumeSourceGooseFSAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookExposePortConfig converts the SDK exposed port
// configuration into a types.Object (nil -> null object).
func flattenTioneNotebookExposePortConfig(ctx context.Context, cloud *tionev20211111.ExposePortConfig, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksExposePortConfigAttrTypes)
	}

	model := TioneNotebooksExposePortConfigModel{
		Enable:  types.BoolPointerValue(cloud.Enable),
		VpcId:   types.StringPointerValue(cloud.VpcId),
		ClbId:   types.StringPointerValue(cloud.ClbId),
		ClbHost: types.StringPointerValue(cloud.ClbHost),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksExposePortConfigAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneNotebookLatestOperatorInfo converts the SDK operator information
// into a types.Object (nil -> null object).
func flattenTioneNotebookLatestOperatorInfo(ctx context.Context, cloud *tionev20211111.OperatorInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneNotebooksLatestOperatorInfoAttrTypes)
	}

	model := TioneNotebooksLatestOperatorInfoModel{
		SubUin:             types.StringPointerValue(cloud.SubUin),
		SubUinName:         types.StringPointerValue(cloud.SubUinName),
		IsPlatformOperator: types.BoolPointerValue(cloud.IsPlatformOperator),
		OperationType:      types.StringPointerValue(cloud.OperationType),
	}

	object, d := types.ObjectValueFrom(ctx, TioneNotebooksLatestOperatorInfoAttrTypes, model)
	diags.Append(d...)

	return object
}
