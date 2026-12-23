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

var _ datasource.DataSourceWithConfigure = &CetcdInstancesDataSource{}

// NewCetcdInstancesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCetcdInstancesDataSource() datasource.DataSource {
	return &CetcdInstancesDataSource{}
}

// CetcdInstancesDataSource implements datasource.DataSource for
// tencentcloud_cetcd_instances.
type CetcdInstancesDataSource struct {
	fw.DataSourceWithConfigure
}

// CetcdInstancesDataSourceModel maps the schema attributes.
type CetcdInstancesDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	InstanceIds types.List   `tfsdk:"instance_ids"`
	Filters     types.List   `tfsdk:"filters"`
	Etcds       types.List   `tfsdk:"etcds"`
}

// CetcdInstancesFilterModel is the element type of filters.
type CetcdInstancesFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// CetcdInstancesMemberItemModel is the element type of etcds.members.
type CetcdInstancesMemberItemModel struct {
	Name    types.String `tfsdk:"name"`
	Version types.String `tfsdk:"version"`
	Zone    types.String `tfsdk:"zone"`
	Status  types.String `tfsdk:"status"`
}

// CetcdInstancesMemberItemAttrTypes is the object type of the etcds.members elements.
var CetcdInstancesMemberItemAttrTypes = map[string]attr.Type{
	"name":    types.StringType,
	"version": types.StringType,
	"zone":    types.StringType,
	"status":  types.StringType,
}

// CetcdInstancesItemModel is the element type of etcds.
type CetcdInstancesItemModel struct {
	InstanceId         types.String `tfsdk:"instance_id"`
	Name               types.String `tfsdk:"name"`
	Description        types.String `tfsdk:"description"`
	VpcId              types.String `tfsdk:"vpc_id"`
	Version            types.String `tfsdk:"version"`
	Status             types.String `tfsdk:"status"`
	Members            types.List   `tfsdk:"members"`
	Endpoint           types.String `tfsdk:"endpoint"`
	DeletionProtection types.Bool   `tfsdk:"deletion_protection"`
}

// CetcdInstancesItemAttrTypes is the object type of the etcds elements.
var CetcdInstancesItemAttrTypes = map[string]attr.Type{
	"instance_id":         types.StringType,
	"name":                types.StringType,
	"description":         types.StringType,
	"vpc_id":              types.StringType,
	"version":             types.StringType,
	"status":              types.StringType,
	"members":             types.ListType{ElemType: types.ObjectType{AttrTypes: CetcdInstancesMemberItemAttrTypes}},
	"endpoint":            types.StringType,
	"deletion_protection": types.BoolType,
}

func (d *CetcdInstancesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_instances"
}

func (d *CetcdInstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of etcd instances.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time.
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"instance_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Query by one or more instance IDs. The instance ID is in the format of etcd-xxxxxxxx. InstanceIds and Filters cannot be specified at the same time.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Supports filtering by vpc-id and instance-id. InstanceIds and Filters cannot be specified at the same time.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Property name. When multiple filters are specified, the relationship between filters is logical AND.",
						},
						"values": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "Property values. When the same filter has multiple values, the relationship between the values under the same filter is logical OR.",
						},
					},
				},
			},
			// ---- Query outputs: Computed ----
			"etcds": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of etcd instance details. Note: This field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"instance_id": schema.StringAttribute{
							Computed:    true,
							Description: "Instance ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Instance name.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Instance description. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"vpc_id": schema.StringAttribute{
							Computed:    true,
							Description: "VPC ID of the instance.",
						},
						"version": schema.StringAttribute{
							Computed:    true,
							Description: "etcd version.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Instance status.",
						},
						"members": schema.ListNestedAttribute{
							Computed:    true,
							Description: "etcd member information. Note: This field may return null, indicating that no valid values can be obtained.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:    true,
										Description: "Node name.",
									},
									"version": schema.StringAttribute{
										Computed:    true,
										Description: "Current version of the node.",
									},
									"zone": schema.StringAttribute{
										Computed:    true,
										Description: "Availability zone.",
									},
									"status": schema.StringAttribute{
										Computed:    true,
										Description: "Node status.",
									},
								},
							},
						},
						"endpoint": schema.StringAttribute{
							Computed:    true,
							Description: "Public access endpoint. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"deletion_protection": schema.BoolAttribute{
							Computed:    true,
							Description: "Deletion protection. true enables deletion protection; false disables it. Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CetcdInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CetcdInstancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeEtcdInstancesRequest := cetcdv20220325.NewDescribeEtcdInstancesRequest()
	describeEtcdInstancesRequest.InstanceIds = fwHelper.PointersFromList[string](ctx, config.InstanceIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []CetcdInstancesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*cetcdv20220325.Filter, 0, len(filterModels))
		for _, filterModel := range filterModels {
			filter := &cetcdv20220325.Filter{
				Name:   fwHelper.StringPointerFromValue(filterModel.Name),
				Values: fwHelper.PointersFromList[string](ctx, filterModel.Values, &resp.Diagnostics),
			}
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, filter)
		}

		describeEtcdInstancesRequest.Filters = filters
	}

	service := NewCetcdService(d.Client())

	etcds, err := service.DescribeEtcdInstances(ctx, describeEtcdInstancesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying etcd instances",
			fmt.Sprintf("DescribeEtcdInstances failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CetcdInstancesItemModel, 0, len(etcds))
	for _, item := range etcds {
		if item == nil {
			continue
		}

		members := make([]CetcdInstancesMemberItemModel, 0, len(item.Members))
		for _, member := range item.Members {
			if member == nil {
				continue
			}

			members = append(members, CetcdInstancesMemberItemModel{
				Name:    fwHelper.StringPointerValueOrNull(member.Name),
				Version: fwHelper.StringPointerValueOrNull(member.Version),
				Zone:    fwHelper.StringPointerValueOrNull(member.Zone),
				Status:  fwHelper.StringPointerValueOrNull(member.Status),
			})
		}

		membersList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CetcdInstancesMemberItemAttrTypes}, members)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, CetcdInstancesItemModel{
			InstanceId:         fwHelper.StringPointerValueOrNull(item.InstanceId),
			Name:               fwHelper.StringPointerValueOrNull(item.Name),
			Description:        fwHelper.StringPointerValueOrNull(item.Description),
			VpcId:              fwHelper.StringPointerValueOrNull(item.VpcId),
			Version:            fwHelper.StringPointerValueOrNull(item.Version),
			Status:             fwHelper.StringPointerValueOrNull(item.Status),
			Members:            membersList,
			Endpoint:           fwHelper.StringPointerValueOrNull(item.Endpoint),
			DeletionProtection: fwHelper.BoolValueOrNull(item.DeletionProtection),
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CetcdInstancesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Etcds = list

	// The state id is a random token.
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
