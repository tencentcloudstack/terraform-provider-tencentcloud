package tione

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &TioneBillingResourceGroupAttachedWorkspacesDataSource{}

// NewTioneBillingResourceGroupAttachedWorkspacesDataSource is the factory
// referenced by tencentcloud/framework/registry.go to register this data source.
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
// TODO(human): the DescribeBillingResourceGroupAttachedWorkspaces response
// currently exposes no business field (only RequestId, consistent across IACP
// metadata, the vendored SDK and the official docs), so the data source has
// query inputs only and the state id; add output attributes once the API
// returns the attached workspace list.
type TioneBillingResourceGroupAttachedWorkspacesDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	ResourceGroupId types.String `tfsdk:"resource_group_id"`
	TiProjectId     types.String `tfsdk:"ti_project_id"`
}

func (d *TioneBillingResourceGroupAttachedWorkspacesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_billing_resource_group_attached_workspaces"
}

func (d *TioneBillingResourceGroupAttachedWorkspacesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of workspaces attached to a TI-ONE billing resource group.",
		Attributes: map[string]schema.Attribute{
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
				Description: "TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.",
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

	err := service.DescribeBillingResourceGroupAttachedWorkspaces(ctx, describeBillingResourceGroupAttachedWorkspacesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TI-ONE billing resource group attached workspaces",
			fmt.Sprintf("DescribeBillingResourceGroupAttachedWorkspaces failed: %v", err),
		)

		return
	}

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
