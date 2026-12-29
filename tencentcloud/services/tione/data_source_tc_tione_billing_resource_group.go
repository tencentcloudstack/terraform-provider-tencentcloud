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

var _ datasource.DataSourceWithConfigure = &TioneBillingResourceGroupDataSource{}

// NewTioneBillingResourceGroupDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneBillingResourceGroupDataSource() datasource.DataSource {
	return &TioneBillingResourceGroupDataSource{}
}

// TioneBillingResourceGroupDataSource implements datasource.DataSource for
// tencentcloud_tione_billing_resource_group.
type TioneBillingResourceGroupDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneBillingResourceGroupDataSourceModel maps the schema attributes.
type TioneBillingResourceGroupDataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	ResourceGroupId     types.String `tfsdk:"resource_group_id"`
	TiProjectId         types.String `tfsdk:"ti_project_id"`
	Order               types.String `tfsdk:"order"`
	OrderField          types.String `tfsdk:"order_field"`
	Filters             types.List   `tfsdk:"filters"`
	InstanceSet         types.List   `tfsdk:"instance_set"`
	ResourceGroupSWType types.String `tfsdk:"resource_group_sw_type"`
}

// TioneBillingResourceGroupFilterModel is the element type of filters.
type TioneBillingResourceGroupFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneBillingResourceGroupItemModel is the element type of instance_set.
type TioneBillingResourceGroupItemModel struct {
	InstanceId        types.String `tfsdk:"instance_id"`
	UsedResource      types.Object `tfsdk:"used_resource"`
	TotalResource     types.Object `tfsdk:"total_resource"`
	InstanceStatus    types.String `tfsdk:"instance_status"`
	SubUin            types.String `tfsdk:"sub_uin"`
	CreateTime        types.String `tfsdk:"create_time"`
	ExpireTime        types.String `tfsdk:"expire_time"`
	AutoRenewFlag     types.String `tfsdk:"auto_renew_flag"`
	SpecId            types.String `tfsdk:"spec_id"`
	SpecAlias         types.String `tfsdk:"spec_alias"`
	SpecFeatures      types.List   `tfsdk:"spec_features"`
	CvmInstanceId     types.String `tfsdk:"cvm_instance_id"`
	ErrCode           types.String `tfsdk:"err_code"`
	ErrMsg            types.String `tfsdk:"err_msg"`
	AvailableResource types.Object `tfsdk:"available_resource"`
	InstanceIP        types.String `tfsdk:"instance_ip"`
	InstanceName      types.String `tfsdk:"instance_name"`
	CvmInstanceType   types.String `tfsdk:"cvm_instance_type"`
	AutoRenew         types.Bool   `tfsdk:"auto_renew"`
	Isolated          types.Bool   `tfsdk:"isolated"`
	RepairTaskInfo    types.Object `tfsdk:"repair_task_info"`
	ZoneName          types.String `tfsdk:"zone_name"`
}

// TioneBillingResourceGroupResourceInfoModel maps the used/total/available
// resource objects.
type TioneBillingResourceGroupResourceInfoModel struct {
	Cpu              types.Int64  `tfsdk:"cpu"`
	Memory           types.Int64  `tfsdk:"memory"`
	Gpu              types.Int64  `tfsdk:"gpu"`
	GpuType          types.String `tfsdk:"gpu_type"`
	RealGpu          types.Int64  `tfsdk:"real_gpu"`
	RealGpuDetailSet types.List   `tfsdk:"real_gpu_detail_set"`
	EnableRDMA       types.Bool   `tfsdk:"enable_rdma"`
	RdmaNumber       types.Int64  `tfsdk:"rdma_number"`
	RootDisk         types.Int64  `tfsdk:"root_disk"`
	DataDisk         types.Int64  `tfsdk:"data_disk"`
	Rdma             types.Int64  `tfsdk:"rdma"`
}

// TioneBillingResourceGroupGpuDetailModel is the element type of the
// real_gpu_detail_set list.
type TioneBillingResourceGroupGpuDetailModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.Int64  `tfsdk:"value"`
}

// TioneBillingResourceGroupRepairTaskInfoModel maps the repair_task_info
// object.
type TioneBillingResourceGroupRepairTaskInfoModel struct {
	TaskId       types.String `tfsdk:"task_id"`
	TaskTypeId   types.Int64  `tfsdk:"task_type_id"`
	TaskTypeName types.String `tfsdk:"task_type_name"`
	CreateTime   types.String `tfsdk:"create_time"`
	TaskDetail   types.String `tfsdk:"task_detail"`
	Product      types.String `tfsdk:"product"`
}

// TioneBillingResourceGroupResourceInfoAttrTypes is the object type of the
// used/total/available resource objects.
var TioneBillingResourceGroupResourceInfoAttrTypes = map[string]attr.Type{
	"cpu":                 types.Int64Type,
	"memory":              types.Int64Type,
	"gpu":                 types.Int64Type,
	"gpu_type":            types.StringType,
	"real_gpu":            types.Int64Type,
	"real_gpu_detail_set": types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupGpuDetailAttrTypes}},
	"enable_rdma":         types.BoolType,
	"rdma_number":         types.Int64Type,
	"root_disk":           types.Int64Type,
	"data_disk":           types.Int64Type,
	"rdma":                types.Int64Type,
}

// TioneBillingResourceGroupGpuDetailAttrTypes is the object type of the
// real_gpu_detail_set elements.
var TioneBillingResourceGroupGpuDetailAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.Int64Type,
}

// TioneBillingResourceGroupRepairTaskInfoAttrTypes is the object type of
// repair_task_info.
var TioneBillingResourceGroupRepairTaskInfoAttrTypes = map[string]attr.Type{
	"task_id":        types.StringType,
	"task_type_id":   types.Int64Type,
	"task_type_name": types.StringType,
	"create_time":    types.StringType,
	"task_detail":    types.StringType,
	"product":        types.StringType,
}

// TioneBillingResourceGroupItemAttrTypes is the object type of the
// instance_set elements.
var TioneBillingResourceGroupItemAttrTypes = map[string]attr.Type{
	"instance_id":        types.StringType,
	"used_resource":      types.ObjectType{AttrTypes: TioneBillingResourceGroupResourceInfoAttrTypes},
	"total_resource":     types.ObjectType{AttrTypes: TioneBillingResourceGroupResourceInfoAttrTypes},
	"instance_status":    types.StringType,
	"sub_uin":            types.StringType,
	"create_time":        types.StringType,
	"expire_time":        types.StringType,
	"auto_renew_flag":    types.StringType,
	"spec_id":            types.StringType,
	"spec_alias":         types.StringType,
	"spec_features":      types.ListType{ElemType: types.StringType},
	"cvm_instance_id":    types.StringType,
	"err_code":           types.StringType,
	"err_msg":            types.StringType,
	"available_resource": types.ObjectType{AttrTypes: TioneBillingResourceGroupResourceInfoAttrTypes},
	"instance_ip":        types.StringType,
	"instance_name":      types.StringType,
	"cvm_instance_type":  types.StringType,
	"auto_renew":         types.BoolType,
	"isolated":           types.BoolType,
	"repair_task_info":   types.ObjectType{AttrTypes: TioneBillingResourceGroupRepairTaskInfoAttrTypes},
	"zone_name":          types.StringType,
}

func (d *TioneBillingResourceGroupDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_billing_resource_group"
}

func (d *TioneBillingResourceGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the nodes of a TI-ONE billing resource group.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"resource_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Resource group ID, which is the value of ResourceGroupId in the response of the CreateBillingResourceGroup API.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. The workspace ID must be specified when using a non-default workspace, and is not required when using the default workspace.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "Sort order. Valid values: ASC, DESC. Default value: DESC.",
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "Field to sort by. Valid values: CreateTime (creation time), ExpireTime (expiration time). Default value: CreateTime.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. Note: 1. Filter.Name only supports the following enum values: InstanceId (resource group node ID), InstanceStatus (resource group node status). 2. Filter.Values: when the length is 1 and Filter.Fuzzy is true, fuzzy query is supported; otherwise, exact query is used. 3. Filter.Negative: whether to reverse the query. Default value: false. 4. Filter.Fuzzy: whether to enable fuzzy query. Default value: false. 5. Up to 10 Filters per request, and up to 100 Filter.Values.",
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
			// ---- Query outputs: Computed ----
			"resource_group_sw_type": schema.StringAttribute{
				Computed:    true,
				Description: "Resource group management type.",
			},
			"instance_set": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Resource group node information. Note: This field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource group node ID.",
						},
						"used_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Used resources of the node. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes:  tioneBillingResourceGroupResourceInfoAttributes(),
						},
						"total_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Total resources of the node. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes:  tioneBillingResourceGroupResourceInfoAttributes(),
						},
						"instance_status": schema.StringAttribute{
							Computed:    true,
							Description: "Node status. Valid values: DEPLOYING (deploying), RUNNING (running), DEPLOY_FAILED (deployment failed), RELEASING (releasing), RELEASED (released), EXCEPTION (exception), DEBT_OR_EXPIRED (overdue or expired). Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"sub_uin": schema.StringAttribute{
							Computed:    true,
							Description: "Creator.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time. Note: Beijing time, e.g., 2021-12-01 12:00:00. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"expire_time": schema.StringAttribute{
							Computed:    true,
							Description: "Expiration time. Note: Beijing time, e.g., 2021-12-11 12:00:00. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"auto_renew_flag": schema.StringAttribute{
							Computed:    true,
							Description: "Auto-renewal flag. Valid values: NOTIFY_AND_MANUAL_RENEW (manual renewal with expiration notification), NOTIFY_AND_AUTO_RENEW (auto-renewal with expiration notification), DISABLE_NOTIFY_AND_MANUAL_RENEW (manual renewal without expiration notification). Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"spec_id": schema.StringAttribute{
							Computed:    true,
							Description: "Billing item ID.",
						},
						"spec_alias": schema.StringAttribute{
							Computed:    true,
							Description: "Billing item alias.",
						},
						"spec_features": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Billing item feature list. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"cvm_instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Managed CVM ID.",
						},
						"err_code": schema.StringAttribute{
							Computed:    true,
							Description: "Deployment failure error code. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"err_msg": schema.StringAttribute{
							Computed:    true,
							Description: "Deployment failure error message. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"available_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Available resources of the node. Note: This field may return null, indicating that no valid values can be obtained.",
							Attributes:  tioneBillingResourceGroupResourceInfoAttributes(),
						},
						"instance_ip": schema.StringAttribute{
							Computed:    true,
							Description: "IP address of the resource group node. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"instance_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the resource group node. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"cvm_instance_type": schema.StringAttribute{
							Computed:    true,
							Description: "CVM instance type. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"auto_renew": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether to enable auto-renewal. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"isolated": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the node is isolated.",
						},
						"repair_task_info": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Repair task information.",
							Attributes: map[string]schema.Attribute{
								"task_id": schema.StringAttribute{
									Computed:    true,
									Description: "Repair task ID.",
								},
								"task_type_id": schema.Int64Attribute{
									Computed:    true,
									Description: "Task type ID. Valid values: 101: instance running hidden risk; 102: instance running exception; 103: instance disk exception; 104: instance network connection exception; 105: instance running warning; 106: instance disk warning; 107: instance maintenance upgrade.",
								},
								"task_type_name": schema.StringAttribute{
									Computed:    true,
									Description: "Chinese name of the task type.",
								},
								"create_time": schema.StringAttribute{
									Computed:    true,
									Description: "Task creation time.",
								},
								"task_detail": schema.StringAttribute{
									Computed:    true,
									Description: "Task details.",
								},
								"product": schema.StringAttribute{
									Computed:    true,
									Description: "Product type. Valid values: CVM (cloud server), CDH (dedicated host), CPM2.0 (bare metal cloud server).",
								},
							},
						},
						"zone_name": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone name of the node.",
						},
					},
				},
			},
		},
	}
}

// tioneBillingResourceGroupResourceInfoAttributes returns the schema
// attributes shared by the used/total/available resource objects — the three
// objects have identical official field descriptions (see the desc-map
// candidates of the corresponding paths).
func tioneBillingResourceGroupResourceInfoAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cpu": schema.Int64Attribute{
			Computed:    true,
			Description: "Processor resource, in 1/1000 cores.Note: This field may return null, indicating that no valid values can be obtained.",
		},
		"memory": schema.Int64Attribute{
			Computed:    true,
			Description: "Memory resource, in MB.Note: This field may return null, indicating that no valid values can be obtained.",
		},
		"gpu": schema.Int64Attribute{
			Computed:    true,
			Description: "Number of GPU card resources, in 0.01 units of GpuType.Gpu=100 indicates the use of \"1\" GPU card. However, this \"1\" card could refer to a virtualized 1/4 card or a full physical card, depending on the instance type.Example 1: If the instance type includes 1 virtual GPU card, and each virtual GPU card corresponds to 1/4 of a physical T4 card, then GpuType=T4, Gpu=100, and RealGpu=25.Example 2: If the instance type includes 4 full GPU cards, and each card corresponds to 1 physical T4 card, then GpuType=T4, Gpu=400, and RealGpu=400.Note: This field may return null, indicating that no valid values can be obtained.",
		},
		"gpu_type": schema.StringAttribute{
			Computed:    true,
			Description: "GPU card model. Valid values: T4 and V100. It only displays the current GPU card model. If multiple types of cards are used simultaneously, see the value of RealGpuDetailSet.Note: This field may return null, indicating that no valid values can be obtained.",
		},
		"real_gpu": schema.Int64Attribute{
			Computed:    true,
			Description: "It is not required for creation or update operations. This field is used for display only.The actual GPU card resources for postpaid instances using fractional GPU cards. This value represents the total number of actual physical GPU cards consumed.RealGpu=100 indicates the consumption of 1 GPU card. Depending on the actual instance type, this may represent: 4 instances each using a 1/4 card, 2 instances each using a 1/2 card, or 1 instance using a full card.",
		},
		"real_gpu_detail_set": schema.ListNestedAttribute{
			Computed:    true,
			Description: "It is not required for creation or update operations. This field is used for display only. It involves detailed GPU usage information.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Computed:    true,
						Description: "GPU card type. Enumeration values: V100, A100, T4.Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"value": schema.Int64Attribute{
						Computed:    true,
						Description: "GPU card quantity, in 1/100 cards. For example, 100 represents 1 card.Note: This field may return null, indicating that no valid values can be obtained.",
					},
				},
			},
		},
		"enable_rdma": schema.BoolAttribute{
			Computed:    true,
			Description: "Indicates whether to enable RDMA. Note: This field may return null, indicating that no valid values can be obtained.",
		},
		"rdma_number": schema.Int64Attribute{
			Computed:    true,
			Description: "RDMA number.",
		},
		"root_disk": schema.Int64Attribute{
			Computed:    true,
			Description: "Root disk size (GB).",
		},
		"data_disk": schema.Int64Attribute{
			Computed:    true,
			Description: "Data disk size (GB).",
		},
		"rdma": schema.Int64Attribute{
			Computed:    true,
			Description: "RDMA. Value range: [0, 99].",
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneBillingResourceGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneBillingResourceGroupDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeBillingResourceGroupRequest := tionev20211111.NewDescribeBillingResourceGroupRequest()
	describeBillingResourceGroupRequest.ResourceGroupId = fwHelper.StringPointerFromValue(config.ResourceGroupId)
	describeBillingResourceGroupRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeBillingResourceGroupRequest.Order = fwHelper.StringPointerFromValue(config.Order)
	describeBillingResourceGroupRequest.OrderField = fwHelper.StringPointerFromValue(config.OrderField)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneBillingResourceGroupFilterModel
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
		describeBillingResourceGroupRequest.Filters = filters
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	instances, resourceGroupSWType, err := service.DescribeBillingResourceGroup(ctx, describeBillingResourceGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE billing resource group",
			fmt.Sprintf("DescribeBillingResourceGroup failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneBillingResourceGroupItemModel, 0, len(instances))
	var itemDiags diag.Diagnostics
	for _, instance := range instances {
		if instance == nil {
			continue
		}

		item, d := flattenTioneBillingResourceGroupItem(ctx, instance)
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

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.InstanceSet = list
	config.ResourceGroupSWType = types.StringPointerValue(resourceGroupSWType)

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneBillingResourceGroupItem converts one SDK instance item into its
// model.
func flattenTioneBillingResourceGroupItem(ctx context.Context, instance *tionev20211111.Instance) (TioneBillingResourceGroupItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneBillingResourceGroupItemModel{
		InstanceId:        types.StringPointerValue(instance.InstanceId),
		UsedResource:      flattenTioneBillingResourceGroupResourceInfo(ctx, instance.UsedResource, &diags),
		TotalResource:     flattenTioneBillingResourceGroupResourceInfo(ctx, instance.TotalResource, &diags),
		InstanceStatus:    types.StringPointerValue(instance.InstanceStatus),
		SubUin:            types.StringPointerValue(instance.SubUin),
		CreateTime:        types.StringPointerValue(instance.CreateTime),
		ExpireTime:        types.StringPointerValue(instance.ExpireTime),
		AutoRenewFlag:     types.StringPointerValue(instance.AutoRenewFlag),
		SpecId:            types.StringPointerValue(instance.SpecId),
		SpecAlias:         types.StringPointerValue(instance.SpecAlias),
		SpecFeatures:      fwHelper.ListFromPointers(ctx, types.StringType, instance.SpecFeatures, &diags),
		CvmInstanceId:     types.StringPointerValue(instance.CvmInstanceId),
		ErrCode:           types.StringPointerValue(instance.ErrCode),
		ErrMsg:            types.StringPointerValue(instance.ErrMsg),
		AvailableResource: flattenTioneBillingResourceGroupResourceInfo(ctx, instance.AvailableResource, &diags),
		InstanceIP:        types.StringPointerValue(instance.InstanceIP),
		InstanceName:      types.StringPointerValue(instance.InstanceName),
		CvmInstanceType:   types.StringPointerValue(instance.CvmInstanceType),
		AutoRenew:         types.BoolPointerValue(instance.AutoRenew),
		Isolated:          types.BoolPointerValue(instance.Isolated),
		RepairTaskInfo:    flattenTioneBillingResourceGroupRepairTaskInfo(ctx, instance.RepairTaskInfo, &diags),
		ZoneName:          types.StringPointerValue(instance.ZoneName),
	}

	return model, diags
}

// flattenTioneBillingResourceGroupResourceInfo converts the SDK resource info
// into a types.Object (nil -> null object).
func flattenTioneBillingResourceGroupResourceInfo(ctx context.Context, cloud *tionev20211111.ResourceInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneBillingResourceGroupResourceInfoAttrTypes)
	}

	model := TioneBillingResourceGroupResourceInfoModel{
		Cpu:              fwHelper.Int64ValueFromUint(cloud.Cpu),
		Memory:           fwHelper.Int64ValueFromUint(cloud.Memory),
		Gpu:              fwHelper.Int64ValueFromUint(cloud.Gpu),
		GpuType:          types.StringPointerValue(cloud.GpuType),
		RealGpu:          fwHelper.Int64ValueFromUint(cloud.RealGpu),
		RealGpuDetailSet: flattenTioneBillingResourceGroupGpuDetails(ctx, cloud.RealGpuDetailSet, diags),
		EnableRDMA:       types.BoolPointerValue(cloud.EnableRDMA),
		RdmaNumber:       fwHelper.Int64ValueFromUint(cloud.RdmaNumber),
		RootDisk:         fwHelper.Int64ValueFromUint(cloud.RootDisk),
		DataDisk:         fwHelper.Int64ValueFromUint(cloud.DataDisk),
		Rdma:             fwHelper.Int64ValueFromUint(cloud.Rdma),
	}

	object, d := types.ObjectValueFrom(ctx, TioneBillingResourceGroupResourceInfoAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneBillingResourceGroupGpuDetails converts the SDK GPU detail list
// into a types.List of TioneBillingResourceGroupGpuDetailModel (nil -> null
// list).
func flattenTioneBillingResourceGroupGpuDetails(ctx context.Context, details []*tionev20211111.GpuDetail, diags *diag.Diagnostics) types.List {
	if details == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupGpuDetailAttrTypes})
	}

	items := make([]TioneBillingResourceGroupGpuDetailModel, 0, len(details))
	for _, detail := range details {
		if detail == nil {
			continue
		}

		items = append(items, TioneBillingResourceGroupGpuDetailModel{
			Name:  types.StringPointerValue(detail.Name),
			Value: fwHelper.Int64ValueFromUint(detail.Value),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupGpuDetailAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneBillingResourceGroupRepairTaskInfo converts the SDK repair task
// information into a types.Object (nil -> null object).
func flattenTioneBillingResourceGroupRepairTaskInfo(ctx context.Context, cloud *tionev20211111.RepairTaskInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneBillingResourceGroupRepairTaskInfoAttrTypes)
	}

	model := TioneBillingResourceGroupRepairTaskInfoModel{
		TaskId:       types.StringPointerValue(cloud.TaskId),
		TaskTypeId:   fwHelper.Int64ValueFromUint(cloud.TaskTypeId),
		TaskTypeName: types.StringPointerValue(cloud.TaskTypeName),
		CreateTime:   types.StringPointerValue(cloud.CreateTime),
		TaskDetail:   types.StringPointerValue(cloud.TaskDetail),
		Product:      types.StringPointerValue(cloud.Product),
	}

	object, d := types.ObjectValueFrom(ctx, TioneBillingResourceGroupRepairTaskInfoAttrTypes, model)
	diags.Append(d...)

	return object
}
