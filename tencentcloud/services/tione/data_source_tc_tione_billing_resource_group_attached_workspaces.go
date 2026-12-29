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

var _ datasource.DataSourceWithConfigure = &TioneBillingResourceGroupAttachedWorkspacesDataSource{}

// NewTioneBillingResourceGroupAttachedWorkspacesDataSource is the factory
// referenced by tencentcloud/framework/registry.go to register this data
// source.
func NewTioneBillingResourceGroupAttachedWorkspacesDataSource() datasource.DataSource {
	return &TioneBillingResourceGroupAttachedWorkspacesDataSource{}
}

// TioneBillingResourceGroupAttachedWorkspacesDataSource implements
// datasource.DataSource for
// tencentcloud_tione_billing_resource_group_attached_workspaces.
type TioneBillingResourceGroupAttachedWorkspacesDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneBillingResourceGroupAttachedWorkspacesDataSourceModel maps the schema
// attributes.
type TioneBillingResourceGroupAttachedWorkspacesDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	ResourceGroupId types.String `tfsdk:"resource_group_id"`
	TiProjectId     types.String `tfsdk:"ti_project_id"`
	Workspaces      types.List   `tfsdk:"workspaces"`
}

// TioneBillingResourceGroupAttachedWorkspacesItemModel is the element type of
// workspaces.
type TioneBillingResourceGroupAttachedWorkspacesItemModel struct {
	TiProjectId   types.String `tfsdk:"ti_project_id"`
	TiProjectName types.String `tfsdk:"ti_project_name"`
	RunningJobs   types.List   `tfsdk:"running_jobs"`
}

// TioneBillingResourceGroupAttachedWorkspacesRunningJobModel is the element
// type of running_jobs.
type TioneBillingResourceGroupAttachedWorkspacesRunningJobModel struct {
	TaskId            types.String `tfsdk:"task_id"`
	TaskName          types.String `tfsdk:"task_name"`
	TaskType          types.String `tfsdk:"task_type"`
	TaskStatus        types.String `tfsdk:"task_status"`
	SubUin            types.String `tfsdk:"sub_uin"`
	SubUinName        types.String `tfsdk:"sub_uin_name"`
	StartTime         types.String `tfsdk:"start_time"`
	TaskResourceInfos types.List   `tfsdk:"task_resource_infos"`
	InstanceSet       types.List   `tfsdk:"instance_set"`
	PodNames          types.List   `tfsdk:"pod_names"`
}

// TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoModel is the
// element type of task_resource_infos.
type TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoModel struct {
	CpuNum        types.Int64  `tfsdk:"cpu_num"`
	Memory        types.Int64  `tfsdk:"memory"`
	GpuNum        types.Int64  `tfsdk:"gpu_num"`
	GpuType       types.String `tfsdk:"gpu_type"`
	InstanceCount types.Int64  `tfsdk:"instance_count"`
	EnableRDMA    types.Bool   `tfsdk:"enable_rdma"`
}

// TioneBillingResourceGroupAttachedWorkspacesInstanceModel is the element type
// of instance_set.
type TioneBillingResourceGroupAttachedWorkspacesInstanceModel struct {
	InstanceId   types.String `tfsdk:"instance_id"`
	InstanceName types.String `tfsdk:"instance_name"`
}

// TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoAttrTypes is the
// object type of the task_resource_infos elements.
var TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoAttrTypes = map[string]attr.Type{
	"cpu_num":        types.Int64Type,
	"memory":         types.Int64Type,
	"gpu_num":        types.Int64Type,
	"gpu_type":       types.StringType,
	"instance_count": types.Int64Type,
	"enable_rdma":    types.BoolType,
}

// TioneBillingResourceGroupAttachedWorkspacesInstanceAttrTypes is the object
// type of the instance_set elements.
var TioneBillingResourceGroupAttachedWorkspacesInstanceAttrTypes = map[string]attr.Type{
	"instance_id":   types.StringType,
	"instance_name": types.StringType,
}

// TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes is the object
// type of the running_jobs elements.
var TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes = map[string]attr.Type{
	"task_id":             types.StringType,
	"task_name":           types.StringType,
	"task_type":           types.StringType,
	"task_status":         types.StringType,
	"sub_uin":             types.StringType,
	"sub_uin_name":        types.StringType,
	"start_time":          types.StringType,
	"task_resource_infos": types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoAttrTypes}},
	"instance_set":        types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesInstanceAttrTypes}},
	"pod_names":           types.ListType{ElemType: types.StringType},
}

// TioneBillingResourceGroupAttachedWorkspacesItemAttrTypes is the object type
// of the workspaces elements.
var TioneBillingResourceGroupAttachedWorkspacesItemAttrTypes = map[string]attr.Type{
	"ti_project_id":   types.StringType,
	"ti_project_name": types.StringType,
	"running_jobs":    types.ListType{ElemType: types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes}},
}

func (d *TioneBillingResourceGroupAttachedWorkspacesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_billing_resource_group_attached_workspaces"
}

func (d *TioneBillingResourceGroupAttachedWorkspacesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the workspaces attached to a TI-ONE billing resource group.",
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
				Description: "Resource group ID.",
			},
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. For a non-default workspace, the workspace ID must be specified; for the default workspace, the workspace ID is not required.",
			},
			// ---- Query outputs: Computed ----
			"workspaces": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Workspace list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ti_project_id": schema.StringAttribute{
							Computed:    true,
							Description: "Workspace ID.",
						},
						"ti_project_name": schema.StringAttribute{
							Computed:    true,
							Description: "Workspace name.",
						},
						"running_jobs": schema.ListNestedAttribute{
							Computed:    true,
							Description: "List of tasks occupying resources in the resource group under the current workspace.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"task_id": schema.StringAttribute{
										Computed:    true,
										Description: "Task ID.",
									},
									"task_name": schema.StringAttribute{
										Computed:    true,
										Description: "Task name.",
									},
									"task_type": schema.StringAttribute{
										Computed:    true,
										Description: "Task type.",
									},
									"task_status": schema.StringAttribute{
										Computed:    true,
										Description: "Task status.",
									},
									"sub_uin": schema.StringAttribute{
										Computed:    true,
										Description: "Sub-account UIN of the task creator.",
									},
									"sub_uin_name": schema.StringAttribute{
										Computed:    true,
										Description: "Sub-account name of the task creator.",
									},
									"start_time": schema.StringAttribute{
										Computed:    true,
										Description: "Start time.",
									},
									"task_resource_infos": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Resource information occupied by the task.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"cpu_num": schema.Int64Attribute{
													Computed:    true,
													Description: "CPU resource per node, in 1/1000 core.",
												},
												"memory": schema.Int64Attribute{
													Computed:    true,
													Description: "Memory resource per node, in units of 1 MB.",
												},
												"gpu_num": schema.Int64Attribute{
													Computed:    true,
													Description: "Number of GPUs per node, in 1/100 card.",
												},
												"gpu_type": schema.StringAttribute{
													Computed:    true,
													Description: "GPU type of the node.",
												},
												"instance_count": schema.Int64Attribute{
													Computed:    true,
													Description: "Number of nodes.",
												},
												"enable_rdma": schema.BoolAttribute{
													Computed:    true,
													Description: "Whether RDMA is enabled.",
												},
											},
										},
									},
									"instance_set": schema.ListNestedAttribute{
										Computed:    true,
										Description: "Node information to which the task is scheduled.",
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"instance_id": schema.StringAttribute{
													Computed:    true,
													Description: "Resource group node ID.",
												},
												"instance_name": schema.StringAttribute{
													Computed:    true,
													Description: "Resource group node name.",
												},
											},
										},
									},
									"pod_names": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Names of the Pods started by the task.",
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
func (d *TioneBillingResourceGroupAttachedWorkspacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneBillingResourceGroupAttachedWorkspacesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeBillingResourceGroupAttachedWorkspacesRequest := tionev20211111.NewDescribeBillingResourceGroupAttachedWorkspacesRequest()
	describeBillingResourceGroupAttachedWorkspacesRequest.ResourceGroupId = fwHelper.StringPointerFromValue(config.ResourceGroupId)
	describeBillingResourceGroupAttachedWorkspacesRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)

	service := NewTioneService(d.Client())

	workspaces, err := service.DescribeBillingResourceGroupAttachedWorkspaces(ctx, describeBillingResourceGroupAttachedWorkspacesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE billing resource group attached workspaces",
			fmt.Sprintf("DescribeBillingResourceGroupAttachedWorkspaces failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]TioneBillingResourceGroupAttachedWorkspacesItemModel, 0, len(workspaces))
	var itemDiags diag.Diagnostics
	for _, workspace := range workspaces {
		if workspace == nil {
			continue
		}

		item, d := flattenTioneBillingResourceGroupAttachedWorkspacesItem(ctx, workspace)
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

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Workspaces = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneBillingResourceGroupAttachedWorkspacesItem converts one SDK
// attached workspace item into its model.
func flattenTioneBillingResourceGroupAttachedWorkspacesItem(ctx context.Context, workspace *tionev20211111.ResourceGroupAttachedWorkspace) (TioneBillingResourceGroupAttachedWorkspacesItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneBillingResourceGroupAttachedWorkspacesItemModel{
		TiProjectId:   types.StringPointerValue(workspace.TiProjectId),
		TiProjectName: types.StringPointerValue(workspace.TiProjectName),
		RunningJobs:   flattenTioneBillingResourceGroupAttachedWorkspacesRunningJobs(ctx, workspace.RunningJobs, &diags),
	}

	return model, diags
}

// flattenTioneBillingResourceGroupAttachedWorkspacesRunningJobs converts the
// SDK running job list into a types.List (nil -> null list).
func flattenTioneBillingResourceGroupAttachedWorkspacesRunningJobs(ctx context.Context, jobs []*tionev20211111.JobBrief, diags *diag.Diagnostics) types.List {
	if jobs == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes})
	}

	items := make([]TioneBillingResourceGroupAttachedWorkspacesRunningJobModel, 0, len(jobs))
	for _, job := range jobs {
		if job == nil {
			continue
		}

		item, d := flattenTioneBillingResourceGroupAttachedWorkspacesRunningJob(ctx, job)
		diags.Append(d...)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes})
		}
		items = append(items, item)
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesRunningJobAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneBillingResourceGroupAttachedWorkspacesRunningJob converts one
// SDK running job item into its model.
func flattenTioneBillingResourceGroupAttachedWorkspacesRunningJob(ctx context.Context, job *tionev20211111.JobBrief) (TioneBillingResourceGroupAttachedWorkspacesRunningJobModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := TioneBillingResourceGroupAttachedWorkspacesRunningJobModel{
		TaskId:            types.StringPointerValue(job.TaskId),
		TaskName:          types.StringPointerValue(job.TaskName),
		TaskType:          types.StringPointerValue(job.TaskType),
		TaskStatus:        types.StringPointerValue(job.TaskStatus),
		SubUin:            types.StringPointerValue(job.SubUin),
		SubUinName:        types.StringPointerValue(job.SubUinName),
		StartTime:         types.StringPointerValue(job.StartTime),
		TaskResourceInfos: flattenTioneBillingResourceGroupAttachedWorkspacesTaskResourceInfos(ctx, job.TaskResourceInfos, &diags),
		InstanceSet:       flattenTioneBillingResourceGroupAttachedWorkspacesInstances(ctx, job.InstanceSet, &diags),
		PodNames:          fwHelper.ListFromPointers(ctx, types.StringType, job.PodNames, &diags),
	}

	return model, diags
}

// flattenTioneBillingResourceGroupAttachedWorkspacesTaskResourceInfos converts
// the SDK task resource info list into a types.List (nil -> null list).
func flattenTioneBillingResourceGroupAttachedWorkspacesTaskResourceInfos(ctx context.Context, infos []*tionev20211111.TaskResourceInfo, diags *diag.Diagnostics) types.List {
	if infos == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoAttrTypes})
	}

	items := make([]TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoModel, 0, len(infos))
	for _, info := range infos {
		if info == nil {
			continue
		}

		items = append(items, TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoModel{
			CpuNum:        fwHelper.Int64ValueOrNull(info.CpuNum),
			Memory:        fwHelper.Int64ValueOrNull(info.Memory),
			GpuNum:        fwHelper.Int64ValueOrNull(info.GpuNum),
			GpuType:       types.StringPointerValue(info.GpuType),
			InstanceCount: fwHelper.Int64ValueOrNull(info.InstanceCount),
			EnableRDMA:    fwHelper.BoolValueOrNull(info.EnableRDMA),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneBillingResourceGroupAttachedWorkspacesInstances converts the SDK
// node list into a types.List (nil -> null list).
func flattenTioneBillingResourceGroupAttachedWorkspacesInstances(ctx context.Context, instances []*tionev20211111.ResourceInstanceInfo, diags *diag.Diagnostics) types.List {
	if instances == nil {
		return types.ListNull(types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesInstanceAttrTypes})
	}

	items := make([]TioneBillingResourceGroupAttachedWorkspacesInstanceModel, 0, len(instances))
	for _, instance := range instances {
		if instance == nil {
			continue
		}

		items = append(items, TioneBillingResourceGroupAttachedWorkspacesInstanceModel{
			InstanceId:   types.StringPointerValue(instance.InstanceId),
			InstanceName: types.StringPointerValue(instance.InstanceName),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneBillingResourceGroupAttachedWorkspacesInstanceAttrTypes}, items)
	diags.Append(d...)

	return list
}
