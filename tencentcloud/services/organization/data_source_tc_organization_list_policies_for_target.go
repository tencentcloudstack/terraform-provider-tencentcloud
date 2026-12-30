package organization

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	organizationv20210331 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/organization/v20210331"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &OrganizationListPoliciesForTargetDataSource{}

// NewOrganizationListPoliciesForTargetDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewOrganizationListPoliciesForTargetDataSource() datasource.DataSource {
	return &OrganizationListPoliciesForTargetDataSource{}
}

// OrganizationListPoliciesForTargetDataSource implements datasource.DataSource
// for tencentcloud_organization_list_policies_for_target.
type OrganizationListPoliciesForTargetDataSource struct {
	fw.DataSourceWithConfigure
}

// OrganizationListPoliciesForTargetDataSourceModel maps the schema attributes.
type OrganizationListPoliciesForTargetDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	TargetId   types.Int64  `tfsdk:"target_id"`
	PolicyType types.String `tfsdk:"policy_type"`
	Keyword    types.String `tfsdk:"keyword"`
	List       types.List   `tfsdk:"list"`
}

// OrganizationListPoliciesForTargetItemModel is the element type of list.
type OrganizationListPoliciesForTargetItemModel struct {
	StrategyId   types.Int64  `tfsdk:"strategy_id"`
	StrategyName types.String `tfsdk:"strategy_name"`
	Remark       types.String `tfsdk:"remark"`
	Uin          types.Int64  `tfsdk:"uin"`
	Type         types.Int64  `tfsdk:"type"`
	AddTime      types.String `tfsdk:"add_time"`
	UpdateTime   types.String `tfsdk:"update_time"`
	Name         types.String `tfsdk:"name"`
	AttachTime   types.String `tfsdk:"attach_time"`
}

// OrganizationListPoliciesForTargetItemAttrTypes is the object type of the
// list elements.
var OrganizationListPoliciesForTargetItemAttrTypes = map[string]attr.Type{
	"strategy_id":   types.Int64Type,
	"strategy_name": types.StringType,
	"remark":        types.StringType,
	"uin":           types.Int64Type,
	"type":          types.Int64Type,
	"add_time":      types.StringType,
	"update_time":   types.StringType,
	"name":          types.StringType,
	"attach_time":   types.StringType,
}

func (d *OrganizationListPoliciesForTargetDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_list_policies_for_target"
}

func (d *OrganizationListPoliciesForTargetDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of policies associated with an organization target.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"target_id": schema.Int64Attribute{
				Required:    true,
				Description: "Account UIN or node ID.",
			},
			"policy_type": schema.StringAttribute{
				Optional:    true,
				Description: "Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.",
			},
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "Search keywords. Searches can be performed by policy name.",
			},
			// ---- Query outputs: Computed ----
			"list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of policies associated with a target.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"strategy_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Policy ID.",
						},
						"strategy_name": schema.StringAttribute{
							Computed:    true,
							Description: "Policy name.",
						},
						"remark": schema.StringAttribute{
							Computed:    true,
							Description: "Remarks.",
						},
						"uin": schema.Int64Attribute{
							Computed:    true,
							Description: "Associated account or node.",
						},
						"type": schema.Int64Attribute{
							Computed:    true,
							Description: "Association type. 1: node association; 2: user association.",
						},
						"add_time": schema.StringAttribute{
							Computed:    true,
							Description: "Policy creation time.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Policy update time.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Department name.",
						},
						"attach_time": schema.StringAttribute{
							Computed:    true,
							Description: "Policy binding time.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *OrganizationListPoliciesForTargetDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config OrganizationListPoliciesForTargetDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listPoliciesForTargetRequest := organizationv20210331.NewListPoliciesForTargetRequest()
	listPoliciesForTargetRequest.TargetId = fwHelper.Uint64PointerFromValue(config.TargetId)
	listPoliciesForTargetRequest.PolicyType = fwHelper.StringPointerFromValue(config.PolicyType)
	listPoliciesForTargetRequest.Keyword = fwHelper.StringPointerFromValue(config.Keyword)

	service := NewOrganizationService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	policies, err := service.DescribeListPoliciesForTarget(ctx, listPoliciesForTargetRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Organization policies for target",
			fmt.Sprintf("ListPoliciesForTarget failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]OrganizationListPoliciesForTargetItemModel, 0, len(policies))
	for _, item := range policies {
		if item == nil {
			continue
		}

		items = append(items, OrganizationListPoliciesForTargetItemModel{
			StrategyId:   fwHelper.Int64ValueFromUint(item.StrategyId),
			StrategyName: fwHelper.StringPointerValueOrNull(item.StrategyName),
			Remark:       fwHelper.StringPointerValueOrNull(item.Remark),
			Uin:          fwHelper.Int64ValueFromUint(item.Uin),
			Type:         fwHelper.Int64ValueFromUint(item.Type),
			AddTime:      fwHelper.StringPointerValueOrNull(item.AddTime),
			UpdateTime:   fwHelper.StringPointerValueOrNull(item.UpdateTime),
			Name:         fwHelper.StringPointerValueOrNull(item.Name),
			AttachTime:   fwHelper.StringPointerValueOrNull(item.AttachTime),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: OrganizationListPoliciesForTargetItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.List = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
