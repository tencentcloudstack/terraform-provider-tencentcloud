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

var _ datasource.DataSourceWithConfigure = &TioneTrainingTasksDataSource{}

// NewTioneTrainingTasksDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneTrainingTasksDataSource() datasource.DataSource {
	return &TioneTrainingTasksDataSource{}
}

// TioneTrainingTasksDataSource implements datasource.DataSource for
// tencentcloud_tione_training_tasks.
type TioneTrainingTasksDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneTrainingTasksDataSourceModel maps the schema attributes.
type TioneTrainingTasksDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	TiProjectId   types.String `tfsdk:"ti_project_id"`
	Filters       types.List   `tfsdk:"filters"`
	TagFilters    types.List   `tfsdk:"tag_filters"`
	Order         types.String `tfsdk:"order"`
	OrderField    types.String `tfsdk:"order_field"`
	TrainingTasks types.List   `tfsdk:"training_task_set"`
}

// TioneTrainingTasksFilterModel is the element type of filters.
type TioneTrainingTasksFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneTrainingTasksTagFilterModel is the element type of tag_filters.
type TioneTrainingTasksTagFilterModel struct {
	TagKey    types.String `tfsdk:"tag_key"`
	TagValues types.List   `tfsdk:"tag_values"`
}

// TioneTrainingTasksItemModel is the element type of training_task_set.
type TioneTrainingTasksItemModel struct {
	Id                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	FrameworkName        types.String `tfsdk:"framework_name"`
	FrameworkVersion     types.String `tfsdk:"framework_version"`
	FrameworkEnvironment types.String `tfsdk:"framework_environment"`
	ChargeType           types.String `tfsdk:"charge_type"`
	ChargeStatus         types.String `tfsdk:"charge_status"`
	ResourceGroupId      types.String `tfsdk:"resource_group_id"`
	ResourceConfigInfos  types.List   `tfsdk:"resource_config_infos"`
	TrainingMode         types.String `tfsdk:"training_mode"`
	Status               types.String `tfsdk:"status"`
	RuntimeInSeconds     types.Int64  `tfsdk:"runtime_in_seconds"`
	CreateTime           types.String `tfsdk:"create_time"`
	StartTime            types.String `tfsdk:"start_time"`
	EndTime              types.String `tfsdk:"end_time"`
	Output               types.Object `tfsdk:"output"`
	FailureReason        types.String `tfsdk:"failure_reason"`
	UpdateTime           types.String `tfsdk:"update_time"`
	BillingInfo          types.String `tfsdk:"billing_info"`
	ResourceGroupName    types.String `tfsdk:"resource_group_name"`
	ImageInfo            types.Object `tfsdk:"image_info"`
	Message              types.String `tfsdk:"message"`
	Tags                 types.List   `tfsdk:"tags"`
	CallbackUrl          types.String `tfsdk:"callback_url"`
	SubUin               types.String `tfsdk:"sub_uin"`
	SubUinName           types.String `tfsdk:"sub_uin_name"`
	AppId                types.String `tfsdk:"app_id"`
	Envs                 types.List   `tfsdk:"envs"`
	LatestOperatorInfo   types.Object `tfsdk:"latest_operator_info"`
}

// TioneTrainingTasksResourceConfigInfoModel is the element type of
// resource_config_infos.
type TioneTrainingTasksResourceConfigInfoModel struct {
	Role              types.String `tfsdk:"role"`
	Cpu               types.Int64  `tfsdk:"cpu"`
	Memory            types.Int64  `tfsdk:"memory"`
	GpuType           types.String `tfsdk:"gpu_type"`
	Gpu               types.Int64  `tfsdk:"gpu"`
	InstanceType      types.String `tfsdk:"instance_type"`
	InstanceNum       types.Int64  `tfsdk:"instance_num"`
	InstanceTypeAlias types.String `tfsdk:"instance_type_alias"`
	RDMAConfig        types.Object `tfsdk:"rdma_config"`
}

// TioneTrainingTasksRDMAConfigModel is the element type of rdma_config.
type TioneTrainingTasksRDMAConfigModel struct {
	Enable types.Bool `tfsdk:"enable"`
}

// TioneTrainingTasksOutputModel is the element type of output.
type TioneTrainingTasksOutputModel struct {
	Bucket      types.String `tfsdk:"bucket"`
	Region      types.String `tfsdk:"region"`
	Paths       types.List   `tfsdk:"paths"`
	MountParams types.String `tfsdk:"mount_params"`
}

// TioneTrainingTasksImageInfoModel is the element type of image_info.
type TioneTrainingTasksImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
}

// TioneTrainingTasksImageSecretModel is the element type of image_secret.
type TioneTrainingTasksImageSecretModel struct {
	KeyId    types.String `tfsdk:"key_id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	SecretId types.String `tfsdk:"secret_id"`
}

// TioneTrainingTasksTagModel is the element type of tags.
type TioneTrainingTasksTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TioneTrainingTasksEnvModel is the element type of envs.
type TioneTrainingTasksEnvModel struct {
	Name      types.String `tfsdk:"name"`
	Value     types.String `tfsdk:"value"`
	IsPrivate types.Bool   `tfsdk:"is_private"`
}

// TioneTrainingTasksOperatorInfoModel is the element type of
// latest_operator_info.
type TioneTrainingTasksOperatorInfoModel struct {
	SubUin             types.String `tfsdk:"sub_uin"`
	SubUinName         types.String `tfsdk:"sub_uin_name"`
	IsPlatformOperator types.Bool   `tfsdk:"is_platform_operator"`
	OperationType      types.String `tfsdk:"operation_type"`
}

var tioneTrainingTasksRDMAConfigAttributes = map[string]schema.Attribute{
	"enable": schema.BoolAttribute{
		Computed:    true,
		Description: "Whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var tioneTrainingTasksResourceConfigInfoAttributes = map[string]schema.Attribute{
	"role": schema.StringAttribute{
		Computed:    true,
		Description: "Role. For example, PS, WORKER, DRIVER, and EXECUTOR.",
	},
	"cpu": schema.Int64Attribute{
		Computed:    true,
		Description: "Number of CPU cores, which is required to be configured when resource groups are used. Unit: 1/1000, where 1000 represents 1 core.",
	},
	"memory": schema.Int64Attribute{
		Computed:    true,
		Description: "Memory size, in MB. This parameter needs to be configured when resource groups are used.",
	},
	"gpu_type": schema.StringAttribute{
		Computed:    true,
		Description: "GPU card type, which is required to be configured when resource groups are used.",
	},
	"gpu": schema.Int64Attribute{
		Computed:    true,
		Description: "Number of GPU cards, which is required to be configured when resource groups are used. Unit: 1/100, where 100 represents 1 card.",
	},
	"instance_type": schema.StringAttribute{
		Computed:    true,
		Description: "CVM instance specification ID. CVM instance specification (for postpaid billing). Valid values: TI.S.LARGE.POST: 4C8G TI.S.2XLARGE16.POST: 8C16G TI.S.2XLARGE32.POST: 8C32G TI.S.4XLARGE32.POST: 16C32G TI.S.4XLARGE64.POST: 16C64G TI.S.6XLARGE48.POST: 24C48G TI.S.6XLARGE96.POST: 24C96G TI.S.8XLARGE64.POST: 32C64G TI.S.8XLARGE128.POST: 32C128G TI.GN10.2XLARGE40.POST: 8C40G V100*1 TI.GN10.5XLARGE80.POST: 18C80G V100*2 TI.GN10.10XLARGE160.POST: 32C160G V100*4 TI.GN10.20XLARGE320.POST: 72C320G V100*8 TI.GN7.8XLARGE128.POST: 32C128G T4*1 TI.GN7.10XLARGE160.POST: 40C160G T4*2 TI.GN7.20XLARGE320.POST: 80C32.",
	},
	"instance_num": schema.Int64Attribute{
		Computed:    true,
		Description: "Number of compute nodes.",
	},
	"instance_type_alias": schema.StringAttribute{
		Computed:    true,
		Description: "CVM instance specification name. CVM instance specification (for postpaid billing). Valid values: 4C8G 8C16G 8C32G 16C32G 6C64G 24C48G 24C96G 32C64G 32C128G 8C40G V100*1 8C80G V100*2 32C160G V100*4 72C320G V100*8 32C128G T4*1 40C160G T4*2 80C32.",
	},
	"rdma_config": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  tioneTrainingTasksRDMAConfigAttributes,
		Description: "RDMA configuration. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var tioneTrainingTasksOutputAttributes = map[string]schema.Attribute{
	"bucket": schema.StringAttribute{
		Computed:    true,
		Description: "Bucket.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"region": schema.StringAttribute{
		Computed:    true,
		Description: "Region.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"paths": schema.ListAttribute{
		Computed:    true,
		ElementType: types.StringType,
		Description: "Path list. Only one path is supported.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"mount_params": schema.StringAttribute{
		Computed:    true,
		Description: "Custom COSFS mount parameters, used to override the default cosfs2 configuration.",
	},
}

var tioneTrainingTasksImageSecretAttributes = map[string]schema.Attribute{
	"key_id": schema.StringAttribute{
		Computed:    true,
		Description: "KMS public key ID used to encrypt the password. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"username": schema.StringAttribute{
		Computed:    true,
		Description: "Username. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"password": schema.StringAttribute{
		Computed:    true,
		Sensitive:   true,
		Description: "Password, base64 encoded; when keyId is not empty, the password is encrypted. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"secret_id": schema.StringAttribute{
		Computed:    true,
		Description: "User credential ID. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var tioneTrainingTasksImageInfoAttributes = map[string]schema.Attribute{
	"image_type": schema.StringAttribute{
		Computed:    true,
		Description: "Image type. Valid values: TCR ( which indicates a Tencent Container Registry (TCR) image), CCR (which indicates a TCR Personal Edition image), PreSet (which indicates a platform preset image), and CUSTOM (which indicates a third-party custom image).",
	},
	"image_url": schema.StringAttribute{
		Computed:    true,
		Description: "Image address.",
	},
	"registry_region": schema.StringAttribute{
		Computed:    true,
		Description: "Region corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"registry_id": schema.StringAttribute{
		Computed:    true,
		Description: "Instance ID corresponding to the TCR image.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"allow_save_all_content": schema.BoolAttribute{
		Computed:    true,
		Description: "Whether to allow exporting all content.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"image_name": schema.StringAttribute{
		Computed:    true,
		Description: "Image name.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"support_data_pipeline": schema.BoolAttribute{
		Computed:    true,
		Description: "Whether to support data generation.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"image_secret": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  tioneTrainingTasksImageSecretAttributes,
		Description: "Username and password information of the image repository (required only when ImageType is CUSTOM for a third-party image). Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var tioneTrainingTasksTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Computed:    true,
		Description: "Tag key.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"tag_value": schema.StringAttribute{
		Computed:    true,
		Description: "Tag value.Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var tioneTrainingTasksEnvAttributes = map[string]schema.Attribute{
	"name": schema.StringAttribute{
		Computed:    true,
		Description: "Environment variable key.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"value": schema.StringAttribute{
		Computed:    true,
		Description: "Environment variable value.Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"is_private": schema.BoolAttribute{
		Computed:    true,
		Description: "Whether it is invisible to the outside. When true, the Value of this environment variable is a sensitive value.",
	},
}

var tioneTrainingTasksOperatorInfoAttributes = map[string]schema.Attribute{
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
		Description: "Whether the operation is performed by the platform.",
	},
	"operation_type": schema.StringAttribute{
		Computed:    true,
		Description: "Operation type.",
	},
}

var tioneTrainingTasksItemAttributes = map[string]schema.Attribute{
	"id": schema.StringAttribute{
		Computed:    true,
		Description: "Training task ID.",
	},
	"name": schema.StringAttribute{
		Computed:    true,
		Description: "Training task name.",
	},
	"framework_name": schema.StringAttribute{
		Computed:    true,
		Description: "Framework name. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"framework_version": schema.StringAttribute{
		Computed:    true,
		Description: "Training framework version. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"framework_environment": schema.StringAttribute{
		Computed:    true,
		Description: "Framework runtime environment. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"charge_type": schema.StringAttribute{
		Computed:    true,
		Description: "Billing mode.",
	},
	"charge_status": schema.StringAttribute{
		Computed:    true,
		Description: "Billing status, e.g., BILLING (billing in progress), ARREARS_STOP (stopped due to arrears), NOT_BILLING (not billed).",
	},
	"resource_group_id": schema.StringAttribute{
		Computed:    true,
		Description: "Dedicated resource group for prepaid billing. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"resource_config_infos": schema.ListNestedAttribute{
		Computed:     true,
		NestedObject: schema.NestedAttributeObject{Attributes: tioneTrainingTasksResourceConfigInfoAttributes},
		Description:  "Resource configuration.",
	},
	"training_mode": schema.StringAttribute{
		Computed:    true,
		Description: "Training mode, e.g., PS_WORKER, DDP, MPI, HOROVOD. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"status": schema.StringAttribute{
		Computed:    true,
		Description: "Task status. Valid values: SUBMITTING (submitting), PENDING (waiting in queue), STARTING (starting), RUNNING (running), STOPPING (stopping), STOPPED (stopped), FAILED (failed), SUCCEED (completed), SUBMIT_FAILED (submission failed).",
	},
	"runtime_in_seconds": schema.Int64Attribute{
		Computed:    true,
		Description: "Runtime in seconds. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"create_time": schema.StringAttribute{
		Computed:    true,
		Description: "Creation time.",
	},
	"start_time": schema.StringAttribute{
		Computed:    true,
		Description: "Training start time. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"end_time": schema.StringAttribute{
		Computed:    true,
		Description: "Training end time. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"output": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  tioneTrainingTasksOutputAttributes,
		Description: "Training output.",
	},
	"failure_reason": schema.StringAttribute{
		Computed:    true,
		Description: "Failure reason. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"update_time": schema.StringAttribute{
		Computed:    true,
		Description: "Update time.",
	},
	"billing_info": schema.StringAttribute{
		Computed:    true,
		Description: "Billing amount information, e.g., 2.00 CNY/hour (pay-as-you-go).",
	},
	"resource_group_name": schema.StringAttribute{
		Computed:    true,
		Description: "Dedicated resource group name for prepaid billing.",
	},
	"image_info": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  tioneTrainingTasksImageInfoAttributes,
		Description: "Custom image information. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"message": schema.StringAttribute{
		Computed:    true,
		Description: "Task message. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"tags": schema.ListNestedAttribute{
		Computed:     true,
		NestedObject: schema.NestedAttributeObject{Attributes: tioneTrainingTasksTagAttributes},
		Description:  "Tag configuration. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"callback_url": schema.StringAttribute{
		Computed:    true,
		Description: "Callback URL. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"sub_uin": schema.StringAttribute{
		Computed:    true,
		Description: "Task sub-account UIN information. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"sub_uin_name": schema.StringAttribute{
		Computed:    true,
		Description: "Task creator name. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"app_id": schema.StringAttribute{
		Computed:    true,
		Description: "Task AppId.",
	},
	"envs": schema.ListNestedAttribute{
		Computed:     true,
		NestedObject: schema.NestedAttributeObject{Attributes: tioneTrainingTasksEnvAttributes},
		Description:  "Environment variables.",
	},
	"latest_operator_info": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  tioneTrainingTasksOperatorInfoAttributes,
		Description: "Operator information.",
	},
}

var (
	tioneTrainingTasksRDMAConfigAttrTypes         = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksRDMAConfigAttributes)
	tioneTrainingTasksResourceConfigInfoAttrTypes = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksResourceConfigInfoAttributes)
	tioneTrainingTasksOutputAttrTypes             = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksOutputAttributes)
	tioneTrainingTasksImageSecretAttrTypes        = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksImageSecretAttributes)
	tioneTrainingTasksImageInfoAttrTypes          = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksImageInfoAttributes)
	tioneTrainingTasksTagAttrTypes                = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksTagAttributes)
	tioneTrainingTasksEnvAttrTypes                = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksEnvAttributes)
	tioneTrainingTasksOperatorInfoAttrTypes       = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksOperatorInfoAttributes)
	tioneTrainingTasksItemAttrTypes               = tioneTrainingTasksAttributeTypesOf(tioneTrainingTasksItemAttributes)
)

// tioneTrainingTasksAttributeTypesOf mirrors the value types of a nested
// data source attribute map so the conversion helpers stay in sync with the
// schema definition.
func tioneTrainingTasksAttributeTypesOf(attributes map[string]schema.Attribute) map[string]attr.Type {
	result := make(map[string]attr.Type, len(attributes))
	for name, attribute := range attributes {
		result[name] = attribute.GetType()
	}
	return result
}

func (d *TioneTrainingTasksDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_training_tasks"
}

func (d *TioneTrainingTasksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TI-ONE training tasks.",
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
				Description: "TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions, e.g., [{ \"Name\": \"Id\", \"Values\": [\"train-23091792777383936\"] }]. Valid values: Name (name): task1; Id (task ID): train-23091792777383936; Status (status): SUBMITTING/PENDING/STARTING / RUNNING / STOPPING / STOPPED / FAILED / SUCCEED / SUBMIT_FAILED; ResourceGroupId (resource group Id): trsg-kvvfrwl7; Creator (creator uin): 100014761913; ChargeType (billing type): PREPAID (prepaid) / POSTPAID_BY_HOUR (postpaid); CHARGE_STATUS (billing status): NOT_BILLING (not billing) / BILLING (billing) / ARREARS_STOP (stopped for arrears).",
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
				Description: "Tag filters, e.g., [{ \"TagKey\": \"TagKeyA\", \"TagValue\": [\"TagValueA\"] }].",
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
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting order of the output list. Valid values: ASC (ascending) and DESC (descending). Default: DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "Sorting field. Valid values: \"CreateTime\", \"UpdateTime\", and \"StartTime\". Default: \"UpdateTime\".",
			},
			// ---- Query outputs: Computed ----
			"training_task_set": schema.ListNestedAttribute{
				Computed:     true,
				NestedObject: schema.NestedAttributeObject{Attributes: tioneTrainingTasksItemAttributes},
				Description:  "Training task set.",
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneTrainingTasksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneTrainingTasksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeTrainingTasksRequest := tionev20211111.NewDescribeTrainingTasksRequest()
	describeTrainingTasksRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeTrainingTasksRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeTrainingTasksRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneTrainingTasksFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*tionev20211111.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &tionev20211111.Filter{
				Name:     fwHelper.StringPointerFromValue(fm.Name),
				Negative: fwHelper.BoolPointerFromValue(fm.Negative),
				Fuzzy:    fwHelper.BoolPointerFromValue(fm.Fuzzy),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			filters = append(filters, filter)
		}
		describeTrainingTasksRequest.Filters = filters
	}

	if !config.TagFilters.IsNull() && !config.TagFilters.IsUnknown() {
		var tagFilterModels []TioneTrainingTasksTagFilterModel
		resp.Diagnostics.Append(config.TagFilters.ElementsAs(ctx, &tagFilterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		tagFilters := make([]*tionev20211111.TagFilter, 0, len(tagFilterModels))
		for _, tfm := range tagFilterModels {
			tagValues := fwHelper.PointersFromList[string](ctx, tfm.TagValues, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			tagFilters = append(tagFilters, &tionev20211111.TagFilter{
				TagKey:    fwHelper.StringPointerFromValue(tfm.TagKey),
				TagValues: tagValues,
			})
		}
		describeTrainingTasksRequest.TagFilters = tagFilters
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	trainingTasks, err := service.DescribeTrainingTasks(ctx, describeTrainingTasksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE training tasks",
			fmt.Sprintf("DescribeTrainingTasks failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneTrainingTasksItemModel, 0, len(trainingTasks))
	var diags diag.Diagnostics
	for _, task := range trainingTasks {
		if task == nil {
			continue
		}

		itemModel, itemDiags := flattenTioneTrainingTasksItem(ctx, task)
		diags.Append(itemDiags...)
		if diags.HasError() {
			break
		}
		items = append(items, itemModel)
	}
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: tioneTrainingTasksItemAttrTypes}, items)
	resp.Diagnostics.Append(listDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.TrainingTasks = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneTrainingTasksItem converts one SDK training task into its model.
func flattenTioneTrainingTasksItem(ctx context.Context, task *tionev20211111.TrainingTaskSetItem) (TioneTrainingTasksItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneTrainingTasksItemModel{
		Id:                   types.StringPointerValue(task.Id),
		Name:                 types.StringPointerValue(task.Name),
		FrameworkName:        fwHelper.StringPointerValueOrNull(task.FrameworkName),
		FrameworkVersion:     fwHelper.StringPointerValueOrNull(task.FrameworkVersion),
		FrameworkEnvironment: fwHelper.StringPointerValueOrNull(task.FrameworkEnvironment),
		ChargeType:           types.StringPointerValue(task.ChargeType),
		ChargeStatus:         types.StringPointerValue(task.ChargeStatus),
		ResourceGroupId:      fwHelper.StringPointerValueOrNull(task.ResourceGroupId),
		TrainingMode:         fwHelper.StringPointerValueOrNull(task.TrainingMode),
		Status:               types.StringPointerValue(task.Status),
		RuntimeInSeconds:     fwHelper.Int64ValueFromUint(task.RuntimeInSeconds),
		CreateTime:           types.StringPointerValue(task.CreateTime),
		StartTime:            fwHelper.StringPointerValueOrNull(task.StartTime),
		EndTime:              fwHelper.StringPointerValueOrNull(task.EndTime),
		FailureReason:        fwHelper.StringPointerValueOrNull(task.FailureReason),
		UpdateTime:           types.StringPointerValue(task.UpdateTime),
		BillingInfo:          types.StringPointerValue(task.BillingInfo),
		ResourceGroupName:    types.StringPointerValue(task.ResourceGroupName),
		Message:              fwHelper.StringPointerValueOrNull(task.Message),
		CallbackUrl:          fwHelper.StringPointerValueOrNull(task.CallbackUrl),
		SubUin:               fwHelper.StringPointerValueOrNull(task.SubUin),
		SubUinName:           fwHelper.StringPointerValueOrNull(task.SubUinName),
		AppId:                types.StringPointerValue(task.AppId),
	}

	resourceConfigInfos, resourceConfigInfosDiags := flattenTioneTrainingTasksResourceConfigInfos(ctx, task.ResourceConfigInfos)
	diags.Append(resourceConfigInfosDiags...)
	model.ResourceConfigInfos = resourceConfigInfos

	output, outputDiags := flattenTioneTrainingTasksOutput(ctx, task.Output)
	diags.Append(outputDiags...)
	model.Output = output

	imageInfo, imageInfoDiags := flattenTioneTrainingTasksImageInfo(ctx, task.ImageInfo)
	diags.Append(imageInfoDiags...)
	model.ImageInfo = imageInfo

	tags, tagsDiags := flattenTioneTrainingTasksTags(ctx, task.Tags)
	diags.Append(tagsDiags...)
	model.Tags = tags

	envs, envsDiags := flattenTioneTrainingTasksEnvs(ctx, task.Envs)
	diags.Append(envsDiags...)
	model.Envs = envs

	latestOperatorInfo, latestOperatorInfoDiags := flattenTioneTrainingTasksOperatorInfo(ctx, task.LatestOperatorInfo)
	diags.Append(latestOperatorInfoDiags...)
	model.LatestOperatorInfo = latestOperatorInfo

	return model, diags
}

// flattenTioneTrainingTasksResourceConfigInfos converts the SDK resource
// configuration list into a types.List (nil -> null list).
func flattenTioneTrainingTasksResourceConfigInfos(ctx context.Context, infos []*tionev20211111.ResourceConfigInfo) (types.List, diag.Diagnostics) {
	if infos == nil {
		return types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTasksResourceConfigInfoAttrTypes}), nil
	}

	var diags diag.Diagnostics
	models := make([]TioneTrainingTasksResourceConfigInfoModel, 0, len(infos))
	for _, info := range infos {
		if info == nil {
			continue
		}

		rdmaConfig, rdmaConfigDiags := flattenTioneTrainingTasksRDMAConfig(ctx, info.RDMAConfig)
		diags.Append(rdmaConfigDiags...)
		if diags.HasError() {
			break
		}

		models = append(models, TioneTrainingTasksResourceConfigInfoModel{
			Role:              fwHelper.StringPointerValueOrNull(info.Role),
			Cpu:               fwHelper.Int64ValueFromUint(info.Cpu),
			Memory:            fwHelper.Int64ValueFromUint(info.Memory),
			GpuType:           fwHelper.StringPointerValueOrNull(info.GpuType),
			Gpu:               fwHelper.Int64ValueFromUint(info.Gpu),
			InstanceType:      fwHelper.StringPointerValueOrNull(info.InstanceType),
			InstanceNum:       fwHelper.Int64ValueFromUint(info.InstanceNum),
			InstanceTypeAlias: fwHelper.StringPointerValueOrNull(info.InstanceTypeAlias),
			RDMAConfig:        rdmaConfig,
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: tioneTrainingTasksResourceConfigInfoAttrTypes}, models)
	diags.Append(listDiags...)

	return list, diags
}

// flattenTioneTrainingTasksRDMAConfig converts the SDK RDMA configuration into
// a types.Object (nil -> null object).
func flattenTioneTrainingTasksRDMAConfig(ctx context.Context, rdmaConfig *tionev20211111.RDMAConfig) (types.Object, diag.Diagnostics) {
	if rdmaConfig == nil {
		return types.ObjectNull(tioneTrainingTasksRDMAConfigAttrTypes), nil
	}

	model := TioneTrainingTasksRDMAConfigModel{
		Enable: fwHelper.BoolValueOrNull(rdmaConfig.Enable),
	}

	var diags diag.Diagnostics
	object, objectDiags := types.ObjectValueFrom(ctx, tioneTrainingTasksRDMAConfigAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenTioneTrainingTasksOutput converts the SDK training output into a
// types.Object (nil -> null object).
func flattenTioneTrainingTasksOutput(ctx context.Context, output *tionev20211111.CosPathInfo) (types.Object, diag.Diagnostics) {
	if output == nil {
		return types.ObjectNull(tioneTrainingTasksOutputAttrTypes), nil
	}

	var diags diag.Diagnostics
	model := TioneTrainingTasksOutputModel{
		Bucket:      fwHelper.StringPointerValueOrNull(output.Bucket),
		Region:      fwHelper.StringPointerValueOrNull(output.Region),
		Paths:       fwHelper.ListFromPointers(ctx, types.StringType, output.Paths, &diags),
		MountParams: fwHelper.StringPointerValueOrNull(output.MountParams),
	}

	object, objectDiags := types.ObjectValueFrom(ctx, tioneTrainingTasksOutputAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenTioneTrainingTasksImageInfo converts the SDK image information into a
// types.Object (nil -> null object).
func flattenTioneTrainingTasksImageInfo(ctx context.Context, imageInfo *tionev20211111.ImageInfo) (types.Object, diag.Diagnostics) {
	if imageInfo == nil {
		return types.ObjectNull(tioneTrainingTasksImageInfoAttrTypes), nil
	}

	var diags diag.Diagnostics
	imageSecret, imageSecretDiags := flattenTioneTrainingTasksImageSecret(ctx, imageInfo.ImageSecret)
	diags.Append(imageSecretDiags...)

	model := TioneTrainingTasksImageInfoModel{
		ImageType:           fwHelper.StringPointerValueOrNull(imageInfo.ImageType),
		ImageUrl:            fwHelper.StringPointerValueOrNull(imageInfo.ImageUrl),
		RegistryRegion:      fwHelper.StringPointerValueOrNull(imageInfo.RegistryRegion),
		RegistryId:          fwHelper.StringPointerValueOrNull(imageInfo.RegistryId),
		AllowSaveAllContent: fwHelper.BoolValueOrNull(imageInfo.AllowSaveAllContent),
		ImageName:           fwHelper.StringPointerValueOrNull(imageInfo.ImageName),
		SupportDataPipeline: fwHelper.BoolValueOrNull(imageInfo.SupportDataPipeline),
		ImageSecret:         imageSecret,
	}

	object, objectDiags := types.ObjectValueFrom(ctx, tioneTrainingTasksImageInfoAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenTioneTrainingTasksImageSecret converts the SDK image repository
// credential into a types.Object (nil -> null object).
func flattenTioneTrainingTasksImageSecret(ctx context.Context, imageSecret *tionev20211111.ImageSecret) (types.Object, diag.Diagnostics) {
	if imageSecret == nil {
		return types.ObjectNull(tioneTrainingTasksImageSecretAttrTypes), nil
	}

	model := TioneTrainingTasksImageSecretModel{
		KeyId:    fwHelper.StringPointerValueOrNull(imageSecret.KeyId),
		Username: fwHelper.StringPointerValueOrNull(imageSecret.Username),
		Password: fwHelper.StringPointerValueOrNull(imageSecret.Password),
		SecretId: fwHelper.StringPointerValueOrNull(imageSecret.SecretId),
	}

	var diags diag.Diagnostics
	object, objectDiags := types.ObjectValueFrom(ctx, tioneTrainingTasksImageSecretAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}

// flattenTioneTrainingTasksTags converts the SDK tag list into a types.List
// (nil -> null list).
func flattenTioneTrainingTasksTags(ctx context.Context, tags []*tionev20211111.Tag) (types.List, diag.Diagnostics) {
	if tags == nil {
		return types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTasksTagAttrTypes}), nil
	}

	var diags diag.Diagnostics
	models := make([]TioneTrainingTasksTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		models = append(models, TioneTrainingTasksTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: tioneTrainingTasksTagAttrTypes}, models)
	diags.Append(listDiags...)

	return list, diags
}

// flattenTioneTrainingTasksEnvs converts the SDK environment variable list into
// a types.List (nil -> null list).
func flattenTioneTrainingTasksEnvs(ctx context.Context, envs []*tionev20211111.EnvVar) (types.List, diag.Diagnostics) {
	if envs == nil {
		return types.ListNull(types.ObjectType{AttrTypes: tioneTrainingTasksEnvAttrTypes}), nil
	}

	var diags diag.Diagnostics
	models := make([]TioneTrainingTasksEnvModel, 0, len(envs))
	for _, env := range envs {
		if env == nil {
			continue
		}

		models = append(models, TioneTrainingTasksEnvModel{
			Name:      fwHelper.StringPointerValueOrNull(env.Name),
			Value:     fwHelper.StringPointerValueOrNull(env.Value),
			IsPrivate: fwHelper.BoolValueOrNull(env.IsPrivate),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: tioneTrainingTasksEnvAttrTypes}, models)
	diags.Append(listDiags...)

	return list, diags
}

// flattenTioneTrainingTasksOperatorInfo converts the SDK operator information
// into a types.Object (nil -> null object).
func flattenTioneTrainingTasksOperatorInfo(ctx context.Context, operatorInfo *tionev20211111.OperatorInfo) (types.Object, diag.Diagnostics) {
	if operatorInfo == nil {
		return types.ObjectNull(tioneTrainingTasksOperatorInfoAttrTypes), nil
	}

	model := TioneTrainingTasksOperatorInfoModel{
		SubUin:             fwHelper.StringPointerValueOrNull(operatorInfo.SubUin),
		SubUinName:         fwHelper.StringPointerValueOrNull(operatorInfo.SubUinName),
		IsPlatformOperator: fwHelper.BoolValueOrNull(operatorInfo.IsPlatformOperator),
		OperationType:      fwHelper.StringPointerValueOrNull(operatorInfo.OperationType),
	}

	var diags diag.Diagnostics
	object, objectDiags := types.ObjectValueFrom(ctx, tioneTrainingTasksOperatorInfoAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}
