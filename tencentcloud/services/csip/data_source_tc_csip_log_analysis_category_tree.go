package csip

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &CsipLogAnalysisCategoryTreeDataSource{}

// NewCsipLogAnalysisCategoryTreeDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewCsipLogAnalysisCategoryTreeDataSource() datasource.DataSource {
	return &CsipLogAnalysisCategoryTreeDataSource{}
}

// CsipLogAnalysisCategoryTreeDataSource implements datasource.DataSource for
// tencentcloud_csip_log_analysis_category_tree.
type CsipLogAnalysisCategoryTreeDataSource struct {
	fw.DataSourceWithConfigure
}

// CsipLogAnalysisCategoryTreeDataSourceModel maps the schema attributes.
type CsipLogAnalysisCategoryTreeDataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	MemberId     types.List   `tfsdk:"member_id"`
	CategoryList types.List   `tfsdk:"category_list"`
}

// CsipLogAnalysisCategoryTreeCategoryItemModel is the element type of
// category_list.
type CsipLogAnalysisCategoryTreeCategoryItemModel struct {
	Product         types.String `tfsdk:"product"`
	ProductName     types.String `tfsdk:"product_name"`
	LogCategory     types.String `tfsdk:"log_category"`
	LogCategoryName types.String `tfsdk:"log_category_name"`
	LogSubCategory  types.List   `tfsdk:"log_sub_category"`
}

// CsipLogAnalysisCategoryTreeCategoryItemAttrTypes is the object type of the
// category_list elements.
var CsipLogAnalysisCategoryTreeCategoryItemAttrTypes = map[string]attr.Type{
	"product":           types.StringType,
	"product_name":      types.StringType,
	"log_category":      types.StringType,
	"log_category_name": types.StringType,
	"log_sub_category":  types.ListType{ElemType: types.ObjectType{AttrTypes: CsipLogAnalysisCategoryTreeSubCategoryItemAttrTypes}},
}

// CsipLogAnalysisCategoryTreeSubCategoryItemModel is the element type of
// log_sub_category.
type CsipLogAnalysisCategoryTreeSubCategoryItemModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// CsipLogAnalysisCategoryTreeSubCategoryItemAttrTypes is the object type of
// the log_sub_category elements.
var CsipLogAnalysisCategoryTreeSubCategoryItemAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

func (d *CsipLogAnalysisCategoryTreeDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_log_analysis_category_tree"
}

func (d *CsipLogAnalysisCategoryTreeDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the log analysis category tree.",
		Attributes: map[string]schema.Attribute{
			// The id carries no cloud meaning — it is a random token
			// generated at read time (see the end of Read).
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			// ---- Query inputs ----
			"member_id": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member ID of the organization account.",
			},
			// ---- Query outputs: Computed ----
			"category_list": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Log category.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"product": schema.StringAttribute{
							Computed:    true,
							Description: "Product name.",
						},
						"product_name": schema.StringAttribute{
							Computed:    true,
							Description: "Product name.",
						},
						"log_category": schema.StringAttribute{
							Computed:    true,
							Description: "Product category.",
						},
						"log_category_name": schema.StringAttribute{
							Computed:    true,
							Description: "Product category name.",
						},
						"log_sub_category": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Product sub-category.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Computed:    true,
										Description: "Field.",
									},
									"value": schema.StringAttribute{
										Computed:    true,
										Description: "Value.",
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
func (d *CsipLogAnalysisCategoryTreeDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CsipLogAnalysisCategoryTreeDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLogAnalysisCategoryTreeRequest := csipv20221121.NewDescribeLogAnalysisCategoryTreeRequest()
	describeLogAnalysisCategoryTreeRequest.MemberId = fwHelper.PointersFromList[string](ctx, config.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCsipService(d.Client())

	categoryList, err := service.DescribeLogAnalysisCategoryTree(ctx, describeLogAnalysisCategoryTreeRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying CSIP log analysis category tree",
			fmt.Sprintf("DescribeLogAnalysisCategoryTree failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	categoryItems := make([]CsipLogAnalysisCategoryTreeCategoryItemModel, 0, len(categoryList))
	for _, item := range categoryList {
		if item == nil {
			continue
		}

		subCategories := make([]CsipLogAnalysisCategoryTreeSubCategoryItemModel, 0, len(item.LogSubCategory))
		for _, sub := range item.LogSubCategory {
			if sub == nil {
				continue
			}

			subCategories = append(subCategories, CsipLogAnalysisCategoryTreeSubCategoryItemModel{
				Key:   types.StringPointerValue(sub.Key),
				Value: types.StringPointerValue(sub.Value),
			})
		}

		subCategoryList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisCategoryTreeSubCategoryItemAttrTypes}, subCategories)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		categoryItems = append(categoryItems, CsipLogAnalysisCategoryTreeCategoryItemModel{
			Product:         types.StringPointerValue(item.Product),
			ProductName:     types.StringPointerValue(item.ProductName),
			LogCategory:     types.StringPointerValue(item.LogCategory),
			LogCategoryName: types.StringPointerValue(item.LogCategoryName),
			LogSubCategory:  subCategoryList,
		})
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: CsipLogAnalysisCategoryTreeCategoryItemAttrTypes}, categoryItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.CategoryList = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
