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

var _ datasource.DataSourceWithConfigure = &TioneImagesDataSource{}

// NewTioneImagesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewTioneImagesDataSource() datasource.DataSource {
	return &TioneImagesDataSource{}
}

// TioneImagesDataSource implements datasource.DataSource for
// the tencentcloud_tione_images data source.
type TioneImagesDataSource struct {
	fw.DataSourceWithConfigure
}

// TioneImagesDataSourceModel maps the schema attributes.
type TioneImagesDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	TiProjectId     types.String `tfsdk:"ti_project_id"`
	Filters         types.List   `tfsdk:"filters"`
	OrderField      types.List   `tfsdk:"order_field"`
	Order           types.List   `tfsdk:"order"`
	PresetImageList types.List   `tfsdk:"preset_image_list"`
}

// TioneImagesFilterModel is the element type of filters.
type TioneImagesFilterModel struct {
	Name     types.String `tfsdk:"name"`
	Values   types.List   `tfsdk:"values"`
	Negative types.Bool   `tfsdk:"negative"`
	Fuzzy    types.Bool   `tfsdk:"fuzzy"`
}

// PresetImageItemModel is the element type of preset_image_list.
type PresetImageItemModel struct {
	ImageId                  types.String `tfsdk:"image_id"`
	ImageRepo                types.String `tfsdk:"image_repo"`
	ImageTag                 types.String `tfsdk:"image_tag"`
	ImageUrl                 types.String `tfsdk:"image_url"`
	ImageSize                types.String `tfsdk:"image_size"`
	Description              types.String `tfsdk:"description"`
	ApplicableModuleList     types.List   `tfsdk:"applicable_module_list"`
	Scenario                 types.String `tfsdk:"scenario"`
	Framework                types.String `tfsdk:"framework"`
	FrameworkVersion         types.String `tfsdk:"framework_version"`
	ChipTypeList             types.List   `tfsdk:"chip_type_list"`
	ComputeLibVersion        types.String `tfsdk:"compute_lib_version"`
	PythonVersion            types.String `tfsdk:"python_version"`
	Os                       types.String `tfsdk:"os"`
	RuntimeLibList           types.List   `tfsdk:"runtime_lib_list"`
	SupportGpuList           types.List   `tfsdk:"support_gpu_list"`
	ExtraAttributeList       types.List   `tfsdk:"extra_attribute_list"`
	SupportDistributedDeploy types.Bool   `tfsdk:"support_distributed_deploy"`
	IsLatestStable           types.Bool   `tfsdk:"is_latest_stable"`
	ImageName                types.String `tfsdk:"image_name"`
	Version                  types.Int64  `tfsdk:"version"`
	CreateTime               types.String `tfsdk:"create_time"`
	UpdateTime               types.String `tfsdk:"update_time"`
	ImageType                types.String `tfsdk:"image_type"`
}

// PresetImageItemAttrTypes is the object type of the preset_image_list elements.
var PresetImageItemAttrTypes = map[string]attr.Type{
	"image_id":                   types.StringType,
	"image_repo":                 types.StringType,
	"image_tag":                  types.StringType,
	"image_url":                  types.StringType,
	"image_size":                 types.StringType,
	"description":                types.StringType,
	"applicable_module_list":     types.ListType{ElemType: types.StringType},
	"scenario":                   types.StringType,
	"framework":                  types.StringType,
	"framework_version":          types.StringType,
	"chip_type_list":             types.ListType{ElemType: types.StringType},
	"compute_lib_version":        types.StringType,
	"python_version":             types.StringType,
	"os":                         types.StringType,
	"runtime_lib_list":           types.ListType{ElemType: types.ObjectType{AttrTypes: RuntimeLibItemAttrTypes}},
	"support_gpu_list":           types.ListType{ElemType: types.StringType},
	"extra_attribute_list":       types.ListType{ElemType: types.ObjectType{AttrTypes: ExtraAttributeItemAttrTypes}},
	"support_distributed_deploy": types.BoolType,
	"is_latest_stable":           types.BoolType,
	"image_name":                 types.StringType,
	"version":                    types.Int64Type,
	"create_time":                types.StringType,
	"update_time":                types.StringType,
	"image_type":                 types.StringType,
}

// RuntimeLibItemModel is the element type of runtime_lib_list.
type RuntimeLibItemModel struct {
	Name    types.String `tfsdk:"name"`
	Version types.String `tfsdk:"version"`
}

// RuntimeLibItemAttrTypes is the object type of the runtime_lib_list elements.
var RuntimeLibItemAttrTypes = map[string]attr.Type{
	"name":    types.StringType,
	"version": types.StringType,
}

// ExtraAttributeItemModel is the element type of extra_attribute_list.
type ExtraAttributeItemModel struct {
	Type   types.String `tfsdk:"type"`
	Key    types.String `tfsdk:"key"`
	Value  types.String `tfsdk:"value"`
	Values types.List   `tfsdk:"values"`
}

// ExtraAttributeItemAttrTypes is the object type of the extra_attribute_list
// elements.
var ExtraAttributeItemAttrTypes = map[string]attr.Type{
	"type":   types.StringType,
	"key":    types.StringType,
	"value":  types.StringType,
	"values": types.ListType{ElemType: types.StringType},
}

func (d *TioneImagesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_tione_images"
}

func (d *TioneImagesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of preset images of TencentCloud TI-ONE.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"ti_project_id": schema.StringAttribute{
				Optional:    true,
				Description: "TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Business filter expressions.",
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
			"order_field": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Sort fields.",
			},
			"order": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Sort order for the corresponding fields.",
			},
			// ---- Query outputs: Computed ----
			"preset_image_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Image list.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"image_id": schema.StringAttribute{
							Computed:    true,
							Description: "Image ID.",
						},
						"image_repo": schema.StringAttribute{
							Computed:    true,
							Description: "Image repository name.",
						},
						"image_tag": schema.StringAttribute{
							Computed:    true,
							Description: "Image tag.",
						},
						"image_url": schema.StringAttribute{
							Computed:    true,
							Description: "Image URL address.",
						},
						"image_size": schema.StringAttribute{
							Computed:    true,
							Description: "Size of the image.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Image description.",
						},
						"applicable_module_list": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Applicable modules.",
						},
						"scenario": schema.StringAttribute{
							Computed:    true,
							Description: "Usage scenario.",
						},
						"framework": schema.StringAttribute{
							Computed:    true,
							Description: "Framework name.",
						},
						"framework_version": schema.StringAttribute{
							Computed:    true,
							Description: "Framework version.",
						},
						"chip_type_list": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Chip types.",
						},
						"compute_lib_version": schema.StringAttribute{
							Computed:    true,
							Description: "Runtime library version.",
						},
						"python_version": schema.StringAttribute{
							Computed:    true,
							Description: "Python version.",
						},
						"os": schema.StringAttribute{
							Computed:    true,
							Description: "Operating system.",
						},
						"runtime_lib_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Runtime library list.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Computed:    true,
										Description: "Runtime library name.",
									},
									"version": schema.StringAttribute{
										Computed:    true,
										Description: "Runtime library version number.",
									},
								},
							},
						},
						"support_gpu_list": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "List of supported GPUs.",
						},
						"extra_attribute_list": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Extended attributes.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Computed:    true,
										Description: "When it is 'List', the attribute value takes Values; otherwise, it takes Value. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"key": schema.StringAttribute{
										Computed:    true,
										Description: "Attribute key. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"value": schema.StringAttribute{
										Computed:    true,
										Description: "Attribute value. Note: this field may return null, indicating that no valid values can be obtained.",
									},
									"values": schema.ListAttribute{
										Computed:    true,
										ElementType: types.StringType,
										Description: "Attribute value list. Note: this field may return null, indicating that no valid values can be obtained.",
									},
								},
							},
						},
						"support_distributed_deploy": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether distributed deployment is supported.",
						},
						"is_latest_stable": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether it is the latest stable version.",
						},
						"image_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the image.",
						},
						"version": schema.Int64Attribute{
							Computed:    true,
							Description: "Image version number (internal).",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Entry time. Format: YYYY-MM-DDThh:mm:ssZ.",
						},
						"update_time": schema.StringAttribute{
							Computed:    true,
							Description: "Update time. Format: YYYY-MM-DDThh:mm:ssZ.",
						},
						"image_type": schema.StringAttribute{
							Computed:    true,
							Description: "Image type. Valid values: TCR: TCR-type image.",
						},
					},
				},
			},
		},
	}
}

// Read queries the cloud API and writes the result into resp.State.
func (d *TioneImagesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TioneImagesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describePresetImageListRequest := tionev20211111.NewDescribePresetImageListRequest()
	describePresetImageListRequest.TiProjectId = fwHelper.StringPointerFromValue(config.TiProjectId)

	if !config.Filters.IsNull() && !config.Filters.IsUnknown() {
		var filterModels []TioneImagesFilterModel
		resp.Diagnostics.Append(config.Filters.ElementsAs(ctx, &filterModels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		filters := make([]*tionev20211111.Filter, 0, len(filterModels))
		for _, fm := range filterModels {
			filter := &tionev20211111.Filter{
				Name:     fm.Name.ValueStringPointer(),
				Negative: fm.Negative.ValueBoolPointer(),
				Fuzzy:    fm.Fuzzy.ValueBoolPointer(),
			}
			filter.Values = fwHelper.PointersFromList[string](ctx, fm.Values, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
			filters = append(filters, filter)
		}
		describePresetImageListRequest.Filters = filters
	}

	describePresetImageListRequest.OrderField = fwHelper.PointersFromList[string](ctx, config.OrderField, &resp.Diagnostics)
	describePresetImageListRequest.Order = fwHelper.PointersFromList[string](ctx, config.Order, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTioneService(d.Client())

	// The service method pages internally and returns the full list; the
	// total count stays an implementation detail of the paging loop.
	presetImages, err := service.DescribePresetImageList(ctx, describePresetImageListRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying TIONE preset images",
			fmt.Sprintf("DescribePresetImageList failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]PresetImageItemModel, 0, len(presetImages))
	for _, image := range presetImages {
		if image == nil {
			continue
		}

		items = append(items, PresetImageItemModel{
			ImageId:                  types.StringPointerValue(image.ImageId),
			ImageRepo:                types.StringPointerValue(image.ImageRepo),
			ImageTag:                 types.StringPointerValue(image.ImageTag),
			ImageUrl:                 types.StringPointerValue(image.ImageUrl),
			ImageSize:                types.StringPointerValue(image.ImageSize),
			Description:              types.StringPointerValue(image.Description),
			ApplicableModuleList:     fwHelper.ListFromPointers(ctx, types.StringType, image.ApplicableModuleList, &resp.Diagnostics),
			Scenario:                 types.StringPointerValue(image.Scenario),
			Framework:                types.StringPointerValue(image.Framework),
			FrameworkVersion:         types.StringPointerValue(image.FrameworkVersion),
			ChipTypeList:             fwHelper.ListFromPointers(ctx, types.StringType, image.ChipTypeList, &resp.Diagnostics),
			ComputeLibVersion:        types.StringPointerValue(image.ComputeLibVersion),
			PythonVersion:            types.StringPointerValue(image.PythonVersion),
			Os:                       types.StringPointerValue(image.OS),
			RuntimeLibList:           flattenTioneRuntimeLibs(ctx, image.RuntimeLibList, &resp.Diagnostics),
			SupportGpuList:           fwHelper.ListFromPointers(ctx, types.StringType, image.SupportGpuList, &resp.Diagnostics),
			ExtraAttributeList:       flattenTioneExtraAttributes(ctx, image.ExtraAttributeList, &resp.Diagnostics),
			SupportDistributedDeploy: types.BoolPointerValue(image.SupportDistributedDeploy),
			IsLatestStable:           types.BoolPointerValue(image.IsLatestStable),
			ImageName:                types.StringPointerValue(image.ImageName),
			Version:                  fwHelper.Int64ValueFromUint(image.Version),
			CreateTime:               types.StringPointerValue(image.CreateTime),
			UpdateTime:               types.StringPointerValue(image.UpdateTime),
			ImageType:                types.StringPointerValue(image.ImageType),
		})
	}
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: PresetImageItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.PresetImageList = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// flattenTioneRuntimeLibs converts the SDK runtime library list into a
// types.List of RuntimeLibItemModel (nil -> null list).
func flattenTioneRuntimeLibs(ctx context.Context, libs []*tionev20211111.RuntimeLib, diags *diag.Diagnostics) types.List {
	if libs == nil {
		return types.ListNull(types.ObjectType{AttrTypes: RuntimeLibItemAttrTypes})
	}

	items := make([]RuntimeLibItemModel, 0, len(libs))
	for _, lib := range libs {
		if lib == nil {
			continue
		}

		items = append(items, RuntimeLibItemModel{
			Name:    types.StringPointerValue(lib.Name),
			Version: types.StringPointerValue(lib.Version),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: RuntimeLibItemAttrTypes}, items)
	diags.Append(d...)

	return list
}

// flattenTioneExtraAttributes converts the SDK extended attribute list into a
// types.List of ExtraAttributeItemModel (nil -> null list).
func flattenTioneExtraAttributes(ctx context.Context, attrs []*tionev20211111.Attribute, diags *diag.Diagnostics) types.List {
	if attrs == nil {
		return types.ListNull(types.ObjectType{AttrTypes: ExtraAttributeItemAttrTypes})
	}

	items := make([]ExtraAttributeItemModel, 0, len(attrs))
	for _, attr := range attrs {
		if attr == nil {
			continue
		}

		items = append(items, ExtraAttributeItemModel{
			Type:   types.StringPointerValue(attr.Type),
			Key:    types.StringPointerValue(attr.Key),
			Value:  types.StringPointerValue(attr.Value),
			Values: fwHelper.ListFromPointers(ctx, types.StringType, attr.Values, diags),
		})
	}

	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: ExtraAttributeItemAttrTypes}, items)
	diags.Append(d...)

	return list
}
