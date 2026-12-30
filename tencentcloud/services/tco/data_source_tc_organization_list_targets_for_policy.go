package tco

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organization "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &OrganizationListTargetsForPolicyDataSource{}

// NewOrganizationListTargetsForPolicyDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewOrganizationListTargetsForPolicyDataSource() datasource.DataSource {
	return &OrganizationListTargetsForPolicyDataSource{}
}

// OrganizationListTargetsForPolicyDataSource implements datasource.DataSource for
// tencentcloud_organization_list_targets_for_policy.
type OrganizationListTargetsForPolicyDataSource struct {
	fw.DataSourceWithConfigure
}

// OrganizationListTargetsForPolicyDataSourceModel maps the schema attributes.
type OrganizationListTargetsForPolicyDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	PolicyId   types.Int64  `tfsdk:"policy_id"`
	TargetType types.String `tfsdk:"target_type"`
	PolicyType types.String `tfsdk:"policy_type"`
	Keyword    types.String `tfsdk:"keyword"`
	List       types.List   `tfsdk:"list"`
}

// OrganizationListTargetsForPolicyItemModel is the element type of list.
type OrganizationListTargetsForPolicyItemModel struct {
	Uin         types.Int64  `tfsdk:"uin"`
	RelatedType types.Int64  `tfsdk:"related_type"`
	Name        types.String `tfsdk:"name"`
	AddTime     types.String `tfsdk:"add_time"`
	NodePath    types.Set    `tfsdk:"node_path"`
	NodePathIds types.Set    `tfsdk:"node_path_ids"`
}

// OrganizationListTargetsForPolicyItemAttrTypes is the object type of the list elements.
var OrganizationListTargetsForPolicyItemAttrTypes = map[string]attr.Type{
	"uin":           types.Int64Type,
	"related_type":  types.Int64Type,
	"name":          types.StringType,
	"add_time":      types.StringType,
	"node_path":     types.SetType{ElemType: types.StringType},
	"node_path_ids": types.SetType{ElemType: types.Int64Type},
}

func (d *OrganizationListTargetsForPolicyDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_list_targets_for_policy"
}

func (d *OrganizationListTargetsForPolicyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of targets associated with a specified policy.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"policy_id": schema.Int64Attribute{
				Required:    true,
				Description: "Policy ID.",
			},
			"target_type": schema.StringAttribute{
				Optional:    true,
				Description: "Policy type. Valid values: All, User, and Node.",
			},
			"policy_type": schema.StringAttribute{
				Optional:    true,
				Description: "Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.",
			},
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "Search by multiple policy IDs, separated by spaces.",
			},
			// ---- Query outputs: Computed ----
			"list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Specifies the list of targets associated with the SCP policy.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uin": schema.Int64Attribute{
							Computed:    true,
							Description: "SCP account UIN or node ID.",
						},
						"related_type": schema.Int64Attribute{
							Computed:    true,
							Description: "Association type. 1: node association; 2: user association.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Account or node name.",
						},
						"add_time": schema.StringAttribute{
							Computed:    true,
							Description: "Binding time.",
						},
						"node_path": schema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Name path of the organization levels the target belongs to.",
						},
						"node_path_ids": schema.SetAttribute{
							Computed:    true,
							ElementType: types.Int64Type,
							Description: "ID path of the organization levels the target belongs to.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *OrganizationListTargetsForPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config OrganizationListTargetsForPolicyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listTargetsForPolicyRequest := organization.NewListTargetsForPolicyRequest()
	listTargetsForPolicyRequest.PolicyId = fwHelper.Uint64PointerFromValue(config.PolicyId)
	// Optional scalar filters — null/unknown means no filter.
	listTargetsForPolicyRequest.TargetType = fwHelper.StringPointerFromValue(config.TargetType)
	listTargetsForPolicyRequest.PolicyType = fwHelper.StringPointerFromValue(config.PolicyType)
	listTargetsForPolicyRequest.Keyword = fwHelper.StringPointerFromValue(config.Keyword)

	service := NewOrganizationService(d.Client())

	// The service method internally loops over Page/Rp and returns the full
	// list; the TotalNum stays an internal paging detail.
	targets, err := service.ListTargetsForPolicy(ctx, listTargetsForPolicyRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying organization policy targets",
			fmt.Sprintf("ListTargetsForPolicy failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]OrganizationListTargetsForPolicyItemModel, 0, len(targets))
	for _, item := range targets {
		if item == nil {
			continue
		}

		nodePath := make([]string, 0, len(item.NodePath))
		for _, p := range item.NodePath {
			if p != nil {
				nodePath = append(nodePath, *p)
			}
		}
		nodePathIds := make([]int64, 0, len(item.NodePathIds))
		for _, id := range item.NodePathIds {
			if id != nil {
				nodePathIds = append(nodePathIds, *id)
			}
		}

		// An empty path is a legitimate empty set, not a failure.
		nodePathValue, nodePathDiags := types.SetValueFrom(ctx, types.StringType, nodePath)
		resp.Diagnostics.Append(nodePathDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		nodePathIdsValue, nodePathIdsDiags := types.SetValueFrom(ctx, types.Int64Type, nodePathIds)
		resp.Diagnostics.Append(nodePathIdsDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, OrganizationListTargetsForPolicyItemModel{
			Uin:         fwHelper.Int64ValueFromUint(item.Uin),
			RelatedType: fwHelper.Int64ValueFromUint(item.RelatedType),
			Name:        types.StringPointerValue(item.Name),
			AddTime:     types.StringPointerValue(item.AddTime),
			NodePath:    nodePathValue,
			NodePathIds: nodePathIdsValue,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: OrganizationListTargetsForPolicyItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.List = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
