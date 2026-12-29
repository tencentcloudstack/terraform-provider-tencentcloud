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

var _ datasource.DataSourceWithConfigure = &OrganizationPoliciesDataSource{}

// NewOrganizationPoliciesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewOrganizationPoliciesDataSource() datasource.DataSource {
	return &OrganizationPoliciesDataSource{}
}

// OrganizationPoliciesDataSource implements datasource.DataSource for
// tencentcloud_organization_policies.
type OrganizationPoliciesDataSource struct {
	fw.DataSourceWithConfigure
}

// OrganizationPoliciesDataSourceModel maps the schema attributes.
type OrganizationPoliciesDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	Keyword    types.String `tfsdk:"keyword"`
	PolicyType types.String `tfsdk:"policy_type"`
	Scope      types.String `tfsdk:"scope"`
	List       types.List   `tfsdk:"list"`
}

// OrganizationPoliciesItemModel is the element type of list.
type OrganizationPoliciesItemModel struct {
	AddTime       types.String `tfsdk:"add_time"`
	AttachedTimes types.Int64  `tfsdk:"attached_times"`
	Description   types.String `tfsdk:"description"`
	PolicyName    types.String `tfsdk:"policy_name"`
	PolicyId      types.Int64  `tfsdk:"policy_id"`
	UpdateTime    types.String `tfsdk:"update_time"`
	Type          types.Int64  `tfsdk:"type"`
}

// OrganizationPoliciesItemAttrTypes is the object type of the list elements.
var OrganizationPoliciesItemAttrTypes = map[string]attr.Type{
	"add_time":       types.StringType,
	"attached_times": types.Int64Type,
	"description":    types.StringType,
	"policy_name":    types.StringType,
	"policy_id":      types.Int64Type,
	"update_time":    types.StringType,
	"type":           types.Int64Type,
}

func (d *OrganizationPoliciesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_organization_policies"
}

func (d *OrganizationPoliciesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of Organization policies.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "Search keyword. Searches can be performed by policy name.",
			},
			"policy_type": schema.StringAttribute{
				Optional:    true,
				Description: "Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.",
			},
			"scope": schema.StringAttribute{
				Optional:    true,
				Description: "Query range. Valid values: All: all policies; QCS; only preset policies; Local: only custom policies. The default value is All.",
			},
			"list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Policy list data.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"add_time": schema.StringAttribute{
							Computed:    true,
							Description: "Policy creation time.",
						},
						"attached_times": schema.Int64Attribute{
							Computed:    true,
							Description: "Policy binding count.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Policy description information.",
						},
						"policy_name": schema.StringAttribute{
							Computed:    true,
							Description: "Policy name.",
						},
						"policy_id": schema.Int64Attribute{
							Computed:    true,
							Description: "Policy ID.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Policy update time.",
						},
						"type": schema.Int64Attribute{
							Computed:    true,
							Description: "Policy type. 1: custom; 2: preset.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *OrganizationPoliciesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config OrganizationPoliciesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	listPoliciesRequest := organizationv20210331.NewListPoliciesRequest()
	listPoliciesRequest.Keyword = fwHelper.StringPointerFromValue(config.Keyword)
	listPoliciesRequest.PolicyType = fwHelper.StringPointerFromValue(config.PolicyType)
	listPoliciesRequest.Scope = fwHelper.StringPointerFromValue(config.Scope)

	service := NewOrganizationService(d.Client())

	policies, err := service.DescribeListPolicies(ctx, listPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying Organization policies",
			fmt.Sprintf("ListPolicies failed: %v", err),
		)

		return
	}

	items := make([]OrganizationPoliciesItemModel, 0, len(policies))
	for _, item := range policies {
		if item == nil {
			continue
		}

		items = append(items, OrganizationPoliciesItemModel{
			AddTime:       fwHelper.StringPointerValueOrNull(item.AddTime),
			AttachedTimes: fwHelper.Int64ValueFromUint(item.AttachedTimes),
			Description:   fwHelper.StringPointerValueOrNull(item.Description),
			PolicyName:    fwHelper.StringPointerValueOrNull(item.PolicyName),
			PolicyId:      fwHelper.Int64ValueFromUint(item.PolicyId),
			UpdateTime:    fwHelper.StringPointerValueOrNull(item.UpdateTime),
			Type:          fwHelper.Int64ValueFromUint(item.Type),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: OrganizationPoliciesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.List = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
