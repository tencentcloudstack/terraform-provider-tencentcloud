package cbs

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CbsRemoteDisksDataSource{}

// NewCbsRemoteDisksDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCbsRemoteDisksDataSource() datasource.DataSource {
	return &CbsRemoteDisksDataSource{}
}

// CbsRemoteDisksDataSource implements datasource.DataSource for
// tencentcloud_cbs_remote_disks.
type CbsRemoteDisksDataSource struct {
	fw.DataSourceWithConfigure
}

// CbsRemoteDisksDataSourceModel maps the schema attributes.
type CbsRemoteDisksDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	Filters       types.List   `tfsdk:"filters"`
	RemoteDiskSet types.List   `tfsdk:"remote_disk_set"`
}

// CbsRemoteDisksFilterModel is the element type of filters.
type CbsRemoteDisksFilterModel struct {
	Name   types.String `tfsdk:"name"`
	Values types.List   `tfsdk:"values"`
}

// CbsRemoteDisksPlacementModel is the element type of placement.
type CbsRemoteDisksPlacementModel struct {
	Zone               types.String `tfsdk:"zone"`
	CageId             types.String `tfsdk:"cage_id"`
	CdcId              types.String `tfsdk:"cdc_id"`
	CdcName            types.String `tfsdk:"cdc_name"`
	DedicatedClusterId types.String `tfsdk:"dedicated_cluster_id"`
	ProjectId          types.Int64  `tfsdk:"project_id"`
	ProjectName        types.String `tfsdk:"project_name"`
}

// CbsRemoteDisksItemModel is the element type of remote_disk_set.
type CbsRemoteDisksItemModel struct {
	CreateTime      types.String `tfsdk:"create_time"`
	DeadlineTime    types.String `tfsdk:"deadline_time"`
	DiskChargeType  types.String `tfsdk:"disk_charge_type"`
	DiskSize        types.Int64  `tfsdk:"disk_size"`
	InstanceId      types.String `tfsdk:"instance_id"`
	Placement       types.Object `tfsdk:"placement"`
	RemoteDiskId    types.String `tfsdk:"remote_disk_id"`
	RemoteDiskName  types.String `tfsdk:"remote_disk_name"`
	RemoteDiskState types.String `tfsdk:"remote_disk_state"`
	RemoteDiskType  types.String `tfsdk:"remote_disk_type"`
	RenewFlag       types.String `tfsdk:"renew_flag"`
}

// CbsRemoteDisksPlacementAttrTypes is the object type of placement.
var CbsRemoteDisksPlacementAttrTypes = map[string]attr.Type{
	"zone":                 types.StringType,
	"cage_id":              types.StringType,
	"cdc_id":               types.StringType,
	"cdc_name":             types.StringType,
	"dedicated_cluster_id": types.StringType,
	"project_id":           types.Int64Type,
	"project_name":         types.StringType,
}

// CbsRemoteDisksItemAttrTypes is the object type of the remote_disk_set
// elements.
var CbsRemoteDisksItemAttrTypes = map[string]attr.Type{
	"create_time":       types.StringType,
	"deadline_time":     types.StringType,
	"disk_charge_type":  types.StringType,
	"disk_size":         types.Int64Type,
	"instance_id":       types.StringType,
	"placement":         types.ObjectType{AttrTypes: CbsRemoteDisksPlacementAttrTypes},
	"remote_disk_id":    types.StringType,
	"remote_disk_name":  types.StringType,
	"remote_disk_state": types.StringType,
	"remote_disk_type":  types.StringType,
	"renew_flag":        types.StringType,
}

var cbsRemoteDisksPlacementAttributes = map[string]schema.Attribute{
	"zone": schema.StringAttribute{
		Computed:    true,
		Description: "The ID of the Availability Zone to which the cloud disk belongs. This parameter can be obtained from the Zone field in the returned values of DescribeZones.",
	},
	"cage_id": schema.StringAttribute{
		Computed:    true,
		Description: "CageId, which can be obtained via DescribeDiskStoragePool. as an input parameter, it operates on resources of the specified cage Id and can be empty. as an output parameter, it indicates the cage Id to which the resource belongs and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cdc_id": schema.StringAttribute{
		Computed:    true,
		Description: "The exclusive cluster ID of the instance. can be obtained via DescribeDiskStoragePool. as an input parameter, it indicates operations on resources belonging to the designated CdcId exclusive cluster and can be empty. as an output parameter, it indicates the exclusive cluster ID of the resource and can be empty. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"cdc_name": schema.StringAttribute{
		Computed:    true,
		Description: "Dedicated cluster name. When it is an input parameter, it is ignored. When it is an output parameter, it is the name of the dedicated cluster the cloud disk belongs to, and it can be left blank. Note: This field may return null, indicating that no valid value was found.",
	},
	"dedicated_cluster_id": schema.StringAttribute{
		Computed:    true,
		Description: "Dedicated cluster ID.",
	},
	"project_id": schema.Int64Attribute{
		Computed:    true,
		Description: "Instance'S project ID, which can be obtained by DescribeProject. by default if left blank, it is 0, indicating the default project.",
	},
	"project_name": schema.StringAttribute{
		Computed:    true,
		Description: "Project to which instance belongs. search via DescribeProject. Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

var cbsRemoteDisksFilterAttributes = map[string]schema.Attribute{
	"name": schema.StringAttribute{
		Required:    true,
		Description: "Name of filter key.",
	},
	"values": schema.ListAttribute{
		Required:    true,
		ElementType: types.StringType,
		Description: "One or more filter values.",
	},
}

var cbsRemoteDisksItemAttributes = map[string]schema.Attribute{
	"create_time": schema.StringAttribute{
		Computed:    true,
		Description: "Creation time of the single-replica SSD disk.",
	},
	"deadline_time": schema.StringAttribute{
		Computed:    true,
		Description: "Expiration time of the single-replica SSD disk. This field may be empty for pay-as-you-go single-replica SSD disks billed by the hour. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"disk_charge_type": schema.StringAttribute{
		Computed:    true,
		Description: "Billing type of the single-replica SSD disk. Valid values: PREPAID (prepaid), POSTPAID_BY_HOUR (pay-as-you-go by hour).",
	},
	"disk_size": schema.Int64Attribute{
		Computed:    true,
		Description: "Size of the single-replica SSD disk, in GiB.",
	},
	"instance_id": schema.StringAttribute{
		Computed:    true,
		Description: "ID of the CVM instance to which the single-replica SSD disk is attached. It is an empty string when unattached. Note: This field may return null, indicating that no valid values can be obtained.",
	},
	"placement": schema.SingleNestedAttribute{
		Computed:    true,
		Attributes:  cbsRemoteDisksPlacementAttributes,
		Description: "Location of the single-replica SSD disk.",
	},
	"remote_disk_id": schema.StringAttribute{
		Computed:    true,
		Description: "ID of the single-replica SSD disk.",
	},
	"remote_disk_name": schema.StringAttribute{
		Computed:    true,
		Description: "Name of the single-replica SSD disk.",
	},
	"remote_disk_state": schema.StringAttribute{
		Computed:    true,
		Description: "Status of the single-replica SSD disk. Valid values: UNATTACHED (unattached), ATTACHED (attached), TORECYCLE (pending recycle).",
	},
	"remote_disk_type": schema.StringAttribute{
		Computed:    true,
		Description: "Type of the single-replica SSD disk. Valid values: REMOTE_SSD (single-replica SSD disk), ELASTIC_REMOTE_SSD (elastic single-replica SSD disk).",
	},
	"renew_flag": schema.StringAttribute{
		Computed:    true,
		Description: "Auto-renewal flag. Valid values: NOTIFY_AND_AUTO_RENEW (notify before expiration and renew automatically), NOTIFY_AND_MANUAL_RENEW (notify before expiration and renew manually), DISABLE_NOTIFY_AND_MANUAL_RENEW (do not notify before expiration and renew manually). Note: This field may return null, indicating that no valid values can be obtained.",
	},
}

func (d *CbsRemoteDisksDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cbs_remote_disks"
}

func (d *CbsRemoteDisksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of CBS remote disks (single-replica SSD disks).",
		Attributes: map[string]schema.Attribute{
			// TEMPLATE: the id carries no cloud meaning — it is a random
			// token generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Filter conditions. This parameter cannot be specified together with RemoteDiskIds.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: cbsRemoteDisksFilterAttributes,
				},
			},
			// ---- Query outputs: Computed ----
			"remote_disk_set": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of detailed information about single-replica SSD disks.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: cbsRemoteDisksItemAttributes,
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *CbsRemoteDisksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CbsRemoteDisksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeRemoteDisksRequest := cbsv20170312.NewDescribeRemoteDisksRequest()

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []CbsRemoteDisksFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		filters := make([]*cbsv20170312.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			values := fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}

			filters = append(filters, &cbsv20170312.Filter{
				Name:   fwHelper.StringPointerFromValue(fm.Name),
				Values: values,
			})
		}

		describeRemoteDisksRequest.Filters = filters
	}

	service := NewCbsService(d.Client())

	remoteDisks, err := service.DescribeRemoteDisks(ctx, describeRemoteDisksRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CBS remote disks",
			fmt.Sprintf("DescribeRemoteDisks failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]CbsRemoteDisksItemModel, 0, len(remoteDisks))
	for _, item := range remoteDisks {
		if item == nil {
			continue
		}

		placement, placementDiags := flattenCbsRemoteDisksPlacement(ctx, item.Placement)
		resp.Diagnostics.Append(placementDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, CbsRemoteDisksItemModel{
			CreateTime:      fwHelper.StringPointerValueOrNull(item.CreateTime),
			DeadlineTime:    fwHelper.StringPointerValueOrNull(item.DeadlineTime),
			DiskChargeType:  fwHelper.StringPointerValueOrNull(item.DiskChargeType),
			DiskSize:        fwHelper.Int64ValueFromUint(item.DiskSize),
			InstanceId:      fwHelper.StringPointerValueOrNull(item.InstanceId),
			Placement:       placement,
			RemoteDiskId:    fwHelper.StringPointerValueOrNull(item.RemoteDiskId),
			RemoteDiskName:  fwHelper.StringPointerValueOrNull(item.RemoteDiskName),
			RemoteDiskState: fwHelper.StringPointerValueOrNull(item.RemoteDiskState),
			RemoteDiskType:  fwHelper.StringPointerValueOrNull(item.RemoteDiskType),
			RenewFlag:       fwHelper.StringPointerValueOrNull(item.RenewFlag),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CbsRemoteDisksItemAttrTypes}, items)
	resp.Diagnostics.Append(listDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.RemoteDiskSet = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenCbsRemoteDisksPlacement converts the SDK placement into a types.Object
// (nil -> null object).
func flattenCbsRemoteDisksPlacement(ctx context.Context, placement *cbsv20170312.Placement) (types.Object, diag.Diagnostics) {
	if placement == nil {
		return types.ObjectNull(CbsRemoteDisksPlacementAttrTypes), nil
	}

	model := CbsRemoteDisksPlacementModel{
		Zone:               fwHelper.StringPointerValueOrNull(placement.Zone),
		CageId:             fwHelper.StringPointerValueOrNull(placement.CageId),
		CdcId:              fwHelper.StringPointerValueOrNull(placement.CdcId),
		CdcName:            fwHelper.StringPointerValueOrNull(placement.CdcName),
		DedicatedClusterId: fwHelper.StringPointerValueOrNull(placement.DedicatedClusterId),
		ProjectId:          fwHelper.Int64ValueFromUint(placement.ProjectId),
		ProjectName:        fwHelper.StringPointerValueOrNull(placement.ProjectName),
	}

	var diags diag.Diagnostics
	object, objectDiags := types.ObjectValueFrom(ctx, CbsRemoteDisksPlacementAttrTypes, model)
	diags.Append(objectDiags...)

	return object, diags
}
