package cetcd

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CetcdRpcMethodListDataSource{}

// NewCetcdRpcMethodListDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCetcdRpcMethodListDataSource() datasource.DataSource {
	return &CetcdRpcMethodListDataSource{}
}

// CetcdRpcMethodListDataSource implements datasource.DataSource for
// tencentcloud_cetcd_rpc_method_list.
type CetcdRpcMethodListDataSource struct {
	fw.DataSourceWithConfigure
}

// CetcdRpcMethodListDataSourceModel maps the schema attributes.
type CetcdRpcMethodListDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	InstanceId types.String `tfsdk:"instance_id"`
	PodName    types.String `tfsdk:"pod_name"`
	MethodList types.List   `tfsdk:"method_list"`
}

// CetcdRpcMethodListItemModel is the element type of method_list.
type CetcdRpcMethodListItemModel struct {
	Name types.String `tfsdk:"name"`
}

// CetcdRpcMethodListItemAttrTypes is the object type of the method_list
// elements.
var CetcdRpcMethodListItemAttrTypes = map[string]attr.Type{
	"name": types.StringType,
}

func (d *CetcdRpcMethodListDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_rpc_method_list"
}

func (d *CetcdRpcMethodListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the gRPC method list.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "etcd instance ID.",
			},
			"pod_name": schema.StringAttribute{
				Required:    true,
				Description: "etcd cluster pod name.",
			},
			// ---- Query outputs: Computed ----
			"method_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "gRPC method list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Method name.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CetcdRpcMethodListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CetcdRpcMethodListDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRPCMethodListRequest := cetcdv20220325.NewDescribeRPCMethodListRequest()
	describeRPCMethodListRequest.InstanceId = fwHelper.StringPointerFromValue(config.InstanceId)
	describeRPCMethodListRequest.PodName = fwHelper.StringPointerFromValue(config.PodName)

	service := NewCetcdService(d.Client())

	methods, err := service.DescribeRPCMethodList(ctx, describeRPCMethodListRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CETCD gRPC method list",
			fmt.Sprintf("DescribeRPCMethodList failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CetcdRpcMethodListItemModel, 0, len(methods))
	for _, item := range methods {
		if item == nil {
			continue
		}

		items = append(items, CetcdRpcMethodListItemModel{
			Name: fwHelper.StringPointerValueOrNull(item.Name),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CetcdRpcMethodListItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.MethodList = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
