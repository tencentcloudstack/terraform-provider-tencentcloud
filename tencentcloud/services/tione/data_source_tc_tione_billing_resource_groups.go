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

var _ datasource.DataSourceWithConfigure = &TioneBillingResourceGroupsDataSource{}

// NewTioneBillingResourceGroupsDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneBillingResourceGroupsDataSource() datasource.DataSource {
	return &TioneBillingResourceGroupsDataSource{}
}

// TioneBillingResourceGroupsDataSource implements datasource.DataSource for
// tencentcloud_tione_billing_resource_groups.
type TioneBillingResourceGroupsDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneBillingResourceGroupsDataSourceModel maps the schema attributes.
type TioneBillingResourceGroupsDataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	TiProjectId         types.String `tfsdk:"ti_project_id"`
	Filters             types.List   `tfsdk:"filters"`
	TagFilters          types.List   `tfsdk:"tag_filters"`
	SearchWord          types.String `tfsdk:"search_word"`
	DontShowInstanceSet types.Bool   `tfsdk:"dont_show_instance_set"`
	ResourceGroupSet    types.List   `tfsdk:"resource_group_set"`
}

// TioneBillingResourceGroupsFilterModel is the element type of filters.
type TioneBillingResourceGroupsFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// TioneBillingResourceGroupsTagFilterModel is the element type of tag_filters.
type TioneBillingResourceGroupsTagFilterModel struct {
	TagKey    types.String `tfsdk:"tag_key"`
	TagValues types.List   `tfsdk:"tag_values"`
}

// TioneBillingResourceGroupsItemModel is the element type of resource_group_set.
type TioneBillingResourceGroupsItemModel struct {
	ResourceGroupId   types.String `tfsdk:"resource_group_id"`
	ResourceGroupName types.String `tfsdk:"resource_group_name"`
	FreeInstance      types.Int64  `tfsdk:"free_instance"`
	TotalInstance     types.Int64  `tfsdk:"total_instance"`
	UsedResource      types.Object `tfsdk:"used_resource"`
	TotalResource     types.Object `tfsdk:"total_resource"`
	InstanceSet       types.List   `tfsdk:"instance_set"`
	TagSet            types.List   `tfsdk:"tag_set"`
}

// TioneBillingResourceGroupsGroupResourceModel maps the used_resource and
// total_resource objects of a resource group.
type TioneBillingResourceGroupsGroupResourceModel struct {
	Cpu          types.Int64 `tfsdk:"cpu"`
	Memory       types.Int64 `tfsdk:"memory"`
	Gpu          types.Int64 `tfsdk:"gpu"`
	GpuDetailSet types.List  `tfsdk:"gpu_detail_set"`
}

// TioneBillingResourceGroupsGpuDetailModel is the element type of
// gpu_detail_set and real_gpu_detail_set.
type TioneBillingResourceGroupsGpuDetailModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.Int64  `tfsdk:"value"`
}

// TioneBillingResourceGroupsInstanceItemModel is the element type of
// instance_set.
type TioneBillingResourceGroupsInstanceItemModel struct {
	InstanceId        types.String `tfsdk:"instance_id"`
	UsedResource      types.Object `tfsdk:"used_resource"`
	TotalResource     types.Object `tfsdk:"total_resource"`
	AvailableResource types.Object `tfsdk:"available_resource"`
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
	InstanceIP        types.String `tfsdk:"instance_ip"`
	InstanceName      types.String `tfsdk:"instance_name"`
	CvmInstanceType   types.String `tfsdk:"cvm_instance_type"`
	AutoRenew         types.Bool   `tfsdk:"auto_renew"`
	Isolated          types.Bool   `tfsdk:"isolated"`
	RepairTaskInfo    types.Object `tfsdk:"repair_task_info"`
	ZoneName          types.String `tfsdk:"zone_name"`
}

// TioneBillingResourceGroupsResourceInfoModel maps the used_resource,
// total_resource and available_resource objects of a node.
type TioneBillingResourceGroupsResourceInfoModel struct {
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

// TioneBillingResourceGroupsRepairTaskInfoModel maps the repair_task_info
// object of a node.
type TioneBillingResourceGroupsRepairTaskInfoModel struct {
	TaskId       types.String `tfsdk:"task_id"`
	TaskTypeId   types.Int64  `tfsdk:"task_type_id"`
	TaskTypeName types.String `tfsdk:"task_type_name"`
	CreateTime   types.String `tfsdk:"create_time"`
	TaskDetail   types.String `tfsdk:"task_detail"`
	Product      types.String `tfsdk:"product"`
}

// TioneBillingResourceGroupsTagModel is the element type of tag_set.
type TioneBillingResourceGroupsTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// TioneBillingResourceGroupsGpuDetailAttrTypes is the object type of the
// gpu_detail_set and real_gpu_detail_set elements.
var TioneBillingResourceGroupsGpuDetailAttrTypes = map[string]attr.Type{
	"name":  types.StringType,
	"value": types.Int64Type,
}

// TioneBillingResourceGroupsGroupResourceAttrTypes is the object type of the
// resource group used_resource and total_resource.
var TioneBillingResourceGroupsGroupResourceAttrTypes = map[string]attr.Type{
	"cpu":    types.Int64Type,
	"memory": types.Int64Type,
	"gpu":    types.Int64Type,
	"gpu_detail_set": types.ListType{ElemType: types.ObjectType{
		AttrTypes: TioneBillingResourceGroupsGpuDetailAttrTypes,
	}},
}

// TioneBillingResourceGroupsResourceInfoAttrTypes is the object type of the
// node used_resource, total_resource and available_resource.
var TioneBillingResourceGroupsResourceInfoAttrTypes = map[string]attr.Type{
	"cpu":      types.Int64Type,
	"memory":   types.Int64Type,
	"gpu":      types.Int64Type,
	"gpu_type": types.StringType,
	"real_gpu": types.Int64Type,
	"real_gpu_detail_set": types.ListType{ElemType: types.ObjectType{
		AttrTypes: TioneBillingResourceGroupsGpuDetailAttrTypes,
	}},
	"enable_rdma": types.BoolType,
	"rdma_number": types.Int64Type,
	"root_disk":   types.Int64Type,
	"data_disk":   types.Int64Type,
	"rdma":        types.Int64Type,
}

// TioneBillingResourceGroupsRepairTaskInfoAttrTypes is the object type of the
// node repair_task_info.
var TioneBillingResourceGroupsRepairTaskInfoAttrTypes = map[string]attr.Type{
	"task_id":        types.StringType,
	"task_type_id":   types.Int64Type,
	"task_type_name": types.StringType,
	"create_time":    types.StringType,
	"task_detail":    types.StringType,
	"product":        types.StringType,
}

// TioneBillingResourceGroupsInstanceItemAttrTypes is the object type of the
// instance_set elements.
var TioneBillingResourceGroupsInstanceItemAttrTypes = map[string]attr.Type{
	"instance_id":        types.StringType,
	"used_resource":      types.ObjectType{AttrTypes: TioneBillingResourceGroupsResourceInfoAttrTypes},
	"total_resource":     types.ObjectType{AttrTypes: TioneBillingResourceGroupsResourceInfoAttrTypes},
	"available_resource": types.ObjectType{AttrTypes: TioneBillingResourceGroupsResourceInfoAttrTypes},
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
	"instance_ip":        types.StringType,
	"instance_name":      types.StringType,
	"cvm_instance_type":  types.StringType,
	"auto_renew":         types.BoolType,
	"isolated":           types.BoolType,
	"repair_task_info":   types.ObjectType{AttrTypes: TioneBillingResourceGroupsRepairTaskInfoAttrTypes},
	"zone_name":          types.StringType,
}

// TioneBillingResourceGroupsTagAttrTypes is the object type of the tag_set
// elements.
var TioneBillingResourceGroupsTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// TioneBillingResourceGroupsItemAttrTypes is the object type of the
// resource_group_set elements.
var TioneBillingResourceGroupsItemAttrTypes = map[string]attr.Type{
	"resource_group_id":   types.StringType,
	"resource_group_name": types.StringType,
	"free_instance":       types.Int64Type,
	"total_instance":      types.Int64Type,
	"used_resource":       types.ObjectType{AttrTypes: TioneBillingResourceGroupsGroupResourceAttrTypes},
	"total_resource":      types.ObjectType{AttrTypes: TioneBillingResourceGroupsGroupResourceAttrTypes},
	"instance_set":        types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupsInstanceItemAttrTypes}},
	"tag_set":             types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupsTagAttrTypes}},
}

func (d *TioneBillingResourceGroupsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_billing_resource_groups"
}

func (d *TioneBillingResourceGroupsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of TI-ONE billing resource groups.",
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
				Description: "TI workspace ID. Used only for the workspace whitelist feature. To use it, contact the TI administrator to enable the whitelist.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter.Name: valid values: ResourceGroupId (resource group id list), ResourceGroupName (resource group name list), AvailableNodeCount (number of available nodes in the resource group). Filter.Values: when the length is 1 and Filter.Fuzzy=true, fuzzy query is supported; otherwise, exact query is used. The upper limit of Filters per request is 5, and the upper limit of Filter.Values is 100.",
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
				Description: "Tag filter.",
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
			"search_word": schema.StringAttribute{
				Optional:    true,
				Description: "Fuzzy search on resource group id and resource group name is supported.",
			},
			"dont_show_instance_set": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to hide the node list. true: hidden, false: shown. Default: false.",
			},
			// ---- Query outputs: Computed ----
			"resource_group_set": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Resource group details. Note: this field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"resource_group_id": schema.StringAttribute{
							Computed:    true,
							Description: "Resource group id.",
						},
						"resource_group_name": schema.StringAttribute{
							Computed:    true,
							Description: "Resource group name.",
						},
						"free_instance": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of available nodes (nodes in running status).",
						},
						"total_instance": schema.Int64Attribute{
							Computed:    true,
							Description: "Total number of nodes (all nodes).",
						},
						"used_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Used resources of the resource group. Note: this field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"cpu": schema.Int64Attribute{
									Computed:    true,
									Description: "Number of CPU cores, in 1/1000 core. For example, 100 indicates 0.1 core.",
								},
								"memory": schema.Int64Attribute{
									Computed:    true,
									Description: "Memory, in MB.",
								},
								"gpu": schema.Int64Attribute{
									Computed:    true,
									Description: "Total number of cards, which is the sum of the card counts in GpuDetail, in 1/100 card. For example, 100 represents 1 card. Note: this field may return null, indicating that no valid values can be obtained.",
								},
								"gpu_detail_set": schema.ListNestedAttribute{
									Computed:    true,
									Description: "GPU details. Note: this field may return null, indicating that no valid values can be obtained.",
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
							},
						},
						"total_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Total resources of the resource group. Note: this field may return null, indicating that no valid values can be obtained.",
							Attributes: map[string]schema.Attribute{
								"cpu": schema.Int64Attribute{
									Computed:    true,
									Description: "Number of CPU cores, in 1/1000 core. For example, 100 indicates 0.1 core.",
								},
								"memory": schema.Int64Attribute{
									Computed:    true,
									Description: "Memory, in MB.",
								},
								"gpu": schema.Int64Attribute{
									Computed:    true,
									Description: "Total number of cards, which is the sum of the card counts in GpuDetail, in 1/100 card. For example, 100 represents 1 card. Note: this field may return null, indicating that no valid values can be obtained.",
								},
								"gpu_detail_set": schema.ListNestedAttribute{
									Computed:    true,
									Description: "GPU details. Note: this field may return null, indicating that no valid values can be obtained.",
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
							},
						},
						"instance_set": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Node information. Note: this field may return null, indicating that no valid values can be obtained.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "Resource group node id.",
									},
									"used_resource": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Used resources of the node. Note: this field may return null, indicating that no valid values can be obtained.",
										Attributes: map[string]schema.Attribute{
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
												Description: "rdma number.",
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
												Description: "rdma. Value range: [0, 99].",
											},
										},
									},
									"total_resource": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Total resources of the node. Note: this field may return null, indicating that no valid values can be obtained.",
										Attributes: map[string]schema.Attribute{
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
												Description: "rdma number.",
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
												Description: "rdma. Value range: [0, 99].",
											},
										},
									},
									"available_resource": schema.SingleNestedAttribute{
										Computed:    true,
										Description: "Available resources of the node. Note: this field may return null, indicating that no valid values can be obtained.",
										Attributes: map[string]schema.Attribute{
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
												Description: "rdma number.",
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
												Description: "rdma. Value range: [0, 99].",
											},
										},
									},
									"instance_status": schema.StringAttribute{
										Computed:    true,
										Description: "Node status. Valid values: DEPLOYING: deploying, RUNNING: running, DEPLOY_FAILED: deployment failed, RELEASING: releasing, RELEASED: released, EXCEPTION: exception, DEBT_OR_EXPIRED: overdue or expired. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"sub_uin": schema.StringAttribute{
										Computed:    true,
										Description: "Creator.",
									},
									"create_time": schema.StringAttribute{
										Computed:    true,
										Description: "Creation time. Note: Beijing time, for example: 2021-12-01 12:00:00. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"expire_time": schema.StringAttribute{
										Computed:    true,
										Description: "Expiration time. Note: Beijing time, for example: 2021-12-11 12:00:00. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"auto_renew_flag": schema.StringAttribute{
										Computed:    true,
										Description: "Auto renewal flag. Valid values: NOTIFY_AND_MANUAL_RENEW: manual renewal (auto renewal disabled) with expiration notification, NOTIFY_AND_AUTO_RENEW: auto renewal with expiration notification, DISABLE_NOTIFY_AND_MANUAL_RENEW: manual renewal (auto renewal disabled) without expiration notification. Note: this field may return null, indicating that no valid values can be obtained.",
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
										Description: "Billing item feature list. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"cvm_instance_id": schema.StringAttribute{
										Computed:    true,
										Description: "Managed CVM id.",
									},
									"err_code": schema.StringAttribute{
										Computed:    true,
										Description: "Deployment failure error code. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"err_msg": schema.StringAttribute{
										Computed:    true,
										Description: "Deployment failure error message. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"instance_ip": schema.StringAttribute{
										Computed:    true,
										Description: "IP of the resource group node. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"instance_name": schema.StringAttribute{
										Computed:    true,
										Description: "Name of the resource group node. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"cvm_instance_type": schema.StringAttribute{
										Computed:    true,
										Description: "CVM instance type. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"auto_renew": schema.BoolAttribute{
										Computed:    true,
										Description: "Whether to auto renew. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"isolated": schema.BoolAttribute{
										Computed:    true,
										Description: "Whether it is isolated.",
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
												Description: "Task type ID. Valid values: 101: instance running risk, 102: instance running exception, 103: instance disk exception, 104: instance network connection exception, 105: instance running alert, 106: instance disk alert, 107: instance maintenance and upgrade.",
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
												Description: "Product type. Valid values: CVM: cloud server, CDH: dedicated host, CPM2.0: bare metal cloud server.",
											},
										},
									},
									"zone_name": schema.StringAttribute{
										Computed:    true,
										Description: "Node availability zone name.",
									},
								},
							},
						},
						"tag_set": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Tag list. Note: this field may return null, indicating that no valid values can be obtained.",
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
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneBillingResourceGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneBillingResourceGroupsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeBillingResourceGroupsRequest := tionev20211111.NewDescribeBillingResourceGroupsRequest()
	describeBillingResourceGroupsRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)
	describeBillingResourceGroupsRequest.SearchWord = fwHelper.StringPointerFromValue(config.SearchWord)
	describeBillingResourceGroupsRequest.DontShowInstanceSet = fwHelper.BoolPointerFromValue(config.DontShowInstanceSet)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneBillingResourceGroupsFilterModel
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
		describeBillingResourceGroupsRequest.Filters = filters
	}

	if !config.TagFilters.IsNull() && !config.TagFilters.IsUnknown() {
		var tagFilterModels []TioneBillingResourceGroupsTagFilterModel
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
		describeBillingResourceGroupsRequest.TagFilters = tagFilters
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	resourceGroups, err := service.DescribeBillingResourceGroups(ctx, describeBillingResourceGroupsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE billing resource groups",
			fmt.Sprintf("DescribeBillingResourceGroups failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneBillingResourceGroupsItemModel, 0, len(resourceGroups))
	var itemDiags diag.Diagnostics
	for _, resourceGroup := range resourceGroups {
		if resourceGroup == nil {
			continue
		}

		item, d := flattenTioneBillingResourceGroupsItem(ctx, resourceGroup)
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

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.ResourceGroupSet = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneBillingResourceGroupsItem converts one SDK resource group item
// into its model.
func flattenTioneBillingResourceGroupsItem(ctx context.Context, resourceGroup *tionev20211111.ResourceGroup) (TioneBillingResourceGroupsItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneBillingResourceGroupsItemModel{
		ResourceGroupId:   types.StringPointerValue(resourceGroup.ResourceGroupId),
		ResourceGroupName: types.StringPointerValue(resourceGroup.ResourceGroupName),
		FreeInstance:      fwHelper.Int64ValueFromUint(resourceGroup.FreeInstance),
		TotalInstance:     fwHelper.Int64ValueFromUint(resourceGroup.TotalInstance),
		UsedResource:      flattenTioneBillingResourceGroupsGroupResource(ctx, resourceGroup.UsedResource, &diags),
		TotalResource:     flattenTioneBillingResourceGroupsGroupResource(ctx, resourceGroup.TotalResource, &diags),
		InstanceSet:       flattenTioneBillingResourceGroupsInstances(ctx, resourceGroup.InstanceSet, &diags),
		TagSet:            flattenTioneBillingResourceGroupsTags(ctx, resourceGroup.TagSet, &diags),
	}

	return model, diags
}

// flattenTioneBillingResourceGroupsGroupResource converts the SDK group
// resource object into a types.Object (nil -> null object).
func flattenTioneBillingResourceGroupsGroupResource(ctx context.Context, cloud *tionev20211111.GroupResource, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneBillingResourceGroupsGroupResourceAttrTypes)
	}

	model := TioneBillingResourceGroupsGroupResourceModel{
		Cpu:          fwHelper.Int64ValueFromUint(cloud.Cpu),
		Memory:       fwHelper.Int64ValueFromUint(cloud.Memory),
		Gpu:          fwHelper.Int64ValueFromUint(cloud.Gpu),
		GpuDetailSet: flattenTioneBillingResourceGroupsGpuDetails(ctx, cloud.GpuDetailSet, diags),
	}

	object, d := types.ObjectValueFrom(ctx, TioneBillingResourceGroupsGroupResourceAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneBillingResourceGroupsGpuDetails converts the SDK GPU detail list
// into a types.List (nil -> null list).
func flattenTioneBillingResourceGroupsGpuDetails(ctx context.Context, gpuDetails []*tionev20211111.GpuDetail, diags *diag.Diagnostics) types.List {
	if gpuDetails == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupsGpuDetailAttrTypes})
	}

	items := make([]TioneBillingResourceGroupsGpuDetailModel, 0, len(gpuDetails))
	for _, gpuDetail := range gpuDetails {
		if gpuDetail == nil {
			continue
		}

		items = append(items, TioneBillingResourceGroupsGpuDetailModel{
			Name:  types.StringPointerValue(gpuDetail.Name),
			Value: fwHelper.Int64ValueFromUint(gpuDetail.Value),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupsGpuDetailAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneBillingResourceGroupsInstances converts the SDK node list into
// a types.List (nil -> null list).
func flattenTioneBillingResourceGroupsInstances(ctx context.Context, instances []*tionev20211111.Instance, diags *diag.Diagnostics) types.List {
	if instances == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupsInstanceItemAttrTypes})
	}

	items := make([]TioneBillingResourceGroupsInstanceItemModel, 0, len(instances))
	for _, instance := range instances {
		if instance == nil {
			continue
		}

		item, d := flattenTioneBillingResourceGroupsInstanceItem(ctx, instance)
		diags.Append(d...)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupsInstanceItemAttrTypes})
		}
		items = append(items, item)
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupsInstanceItemAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneBillingResourceGroupsInstanceItem converts one SDK node item
// into its model.
func flattenTioneBillingResourceGroupsInstanceItem(ctx context.Context, instance *tionev20211111.Instance) (TioneBillingResourceGroupsInstanceItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneBillingResourceGroupsInstanceItemModel{
		InstanceId:        types.StringPointerValue(instance.InstanceId),
		UsedResource:      flattenTioneBillingResourceGroupsResourceInfo(ctx, instance.UsedResource, &diags),
		TotalResource:     flattenTioneBillingResourceGroupsResourceInfo(ctx, instance.TotalResource, &diags),
		AvailableResource: flattenTioneBillingResourceGroupsResourceInfo(ctx, instance.AvailableResource, &diags),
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
		InstanceIP:        types.StringPointerValue(instance.InstanceIP),
		InstanceName:      types.StringPointerValue(instance.InstanceName),
		CvmInstanceType:   types.StringPointerValue(instance.CvmInstanceType),
		AutoRenew:         types.BoolPointerValue(instance.AutoRenew),
		Isolated:          types.BoolPointerValue(instance.Isolated),
		RepairTaskInfo:    flattenTioneBillingResourceGroupsRepairTaskInfo(ctx, instance.RepairTaskInfo, &diags),
		ZoneName:          types.StringPointerValue(instance.ZoneName),
	}

	return model, diags
}

// flattenTioneBillingResourceGroupsResourceInfo converts the SDK node
// resource object into a types.Object (nil -> null object).
func flattenTioneBillingResourceGroupsResourceInfo(ctx context.Context, cloud *tionev20211111.ResourceInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneBillingResourceGroupsResourceInfoAttrTypes)
	}

	model := TioneBillingResourceGroupsResourceInfoModel{
		Cpu:              fwHelper.Int64ValueFromUint(cloud.Cpu),
		Memory:           fwHelper.Int64ValueFromUint(cloud.Memory),
		Gpu:              fwHelper.Int64ValueFromUint(cloud.Gpu),
		GpuType:          types.StringPointerValue(cloud.GpuType),
		RealGpu:          fwHelper.Int64ValueFromUint(cloud.RealGpu),
		RealGpuDetailSet: flattenTioneBillingResourceGroupsGpuDetails(ctx, cloud.RealGpuDetailSet, diags),
		EnableRDMA:       types.BoolPointerValue(cloud.EnableRDMA),
		RdmaNumber:       fwHelper.Int64ValueFromUint(cloud.RdmaNumber),
		RootDisk:         fwHelper.Int64ValueFromUint(cloud.RootDisk),
		DataDisk:         fwHelper.Int64ValueFromUint(cloud.DataDisk),
		Rdma:             fwHelper.Int64ValueFromUint(cloud.Rdma),
	}

	object, d := types.ObjectValueFrom(ctx, TioneBillingResourceGroupsResourceInfoAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneBillingResourceGroupsRepairTaskInfo converts the SDK repair
// task object into a types.Object (nil -> null object).
func flattenTioneBillingResourceGroupsRepairTaskInfo(ctx context.Context, cloud *tionev20211111.RepairTaskInfo, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return types.ObjectNull(TioneBillingResourceGroupsRepairTaskInfoAttrTypes)
	}

	model := TioneBillingResourceGroupsRepairTaskInfoModel{
		TaskId:       types.StringPointerValue(cloud.TaskId),
		TaskTypeId:   fwHelper.Int64ValueFromUint(cloud.TaskTypeId),
		TaskTypeName: types.StringPointerValue(cloud.TaskTypeName),
		CreateTime:   types.StringPointerValue(cloud.CreateTime),
		TaskDetail:   types.StringPointerValue(cloud.TaskDetail),
		Product:      types.StringPointerValue(cloud.Product),
	}

	object, d := types.ObjectValueFrom(ctx, TioneBillingResourceGroupsRepairTaskInfoAttrTypes, model)
	diags.Append(d...)

	return object
}

// flattenTioneBillingResourceGroupsTags converts the SDK tag list into a
// types.List (nil -> null list).
func flattenTioneBillingResourceGroupsTags(ctx context.Context, tags []*tionev20211111.Tag, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupsTagAttrTypes})
	}

	items := make([]TioneBillingResourceGroupsTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		items = append(items, TioneBillingResourceGroupsTagModel{
			TagKey:   types.StringPointerValue(tag.TagKey),
			TagValue: types.StringPointerValue(tag.TagValue),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupsTagAttrTypes}, items)
	diags.Append(d...)

	return list
}
