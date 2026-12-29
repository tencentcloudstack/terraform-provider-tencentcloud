package alb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ datasource.DataSourceWithConfigure = &AlbSystemSecurityPoliciesDataSource{}

// NewAlbSystemSecurityPoliciesDataSource is the factory referenced by
// tencentcloud/framework/registry.go to register this data source.
func NewAlbSystemSecurityPoliciesDataSource() datasource.DataSource {
	return &AlbSystemSecurityPoliciesDataSource{}
}

// AlbSystemSecurityPoliciesDataSource implements datasource.DataSource for
// tencentcloud_alb_system_security_policies.
type AlbSystemSecurityPoliciesDataSource struct {
	fw.DataSourceWithConfigure
}

// AlbSystemSecurityPoliciesDataSourceModel maps the schema attributes.
type AlbSystemSecurityPoliciesDataSourceModel struct {
	Id               types.String `tfsdk:"id"`
	SecurityPolicies types.List   `tfsdk:"security_policies"`
}

// AlbSystemSecurityPoliciesItemModel is the element type of security_policies.
type AlbSystemSecurityPoliciesItemModel struct {
	Ciphers            types.Set    `tfsdk:"ciphers"`
	CreateTime         types.String `tfsdk:"create_time"`
	SecurityPolicyId   types.String `tfsdk:"security_policy_id"`
	SecurityPolicyName types.String `tfsdk:"security_policy_name"`
	Status             types.String `tfsdk:"status"`
	TlsVersions        types.Set    `tfsdk:"tls_versions"`
	Tags               types.List   `tfsdk:"tags"`
}

// AlbSystemSecurityPolicyTagModel is the element type of tags.
type AlbSystemSecurityPolicyTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbSystemSecurityPolicyTagAttrTypes is the object type of the tags elements.
var AlbSystemSecurityPolicyTagAttrTypes = map[string]attr.Type{
	"tag_key":   types.StringType,
	"tag_value": types.StringType,
}

// AlbSystemSecurityPoliciesItemAttrTypes is the object type of the
// security_policies elements.
var AlbSystemSecurityPoliciesItemAttrTypes = map[string]attr.Type{
	"ciphers":              types.SetType{ElemType: types.StringType},
	"create_time":          types.StringType,
	"security_policy_id":   types.StringType,
	"security_policy_name": types.StringType,
	"status":               types.StringType,
	"tls_versions":         types.SetType{ElemType: types.StringType},
	"tags":                 types.ListType{ElemType: types.ObjectType{AttrTypes: AlbSystemSecurityPolicyTagAttrTypes}},
}

func (d *AlbSystemSecurityPoliciesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_system_security_policies"
}

func (d *AlbSystemSecurityPoliciesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this data source to query the list of ALB system security policies.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the data source, a random token.",
			},
			"security_policies": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of system security policies.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ciphers": schema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Set of supported cipher suites. Supported encryption suite, which depends on the TLSVersions value. Cipher only needs to be supported by any passed-in TLSVersions. Description: If TLSv1.3 is selected, the Cipher list must contain ciphers supported by TLSv1.3. Call the DescribeSecurityPolicyCapabilities API to get the supported encryption suite list. The order of the returned cipher suites is not significant.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "Creation time.",
						},
						"security_policy_id": schema.StringAttribute{
							Computed:    true,
							Description: "Security policy ID. System security policies use fixed names such as tls-cipher-policy(default); the tls- followed by 8 alphanumeric characters format only applies to custom security policies.",
						},
						"security_policy_name": schema.StringAttribute{
							Computed:    true,
							Description: "Security policy name. It must be 2-128 English or Chinese characters, starting with letters or Chinese characters. It can consist of digits, half-width periods (.), underscores (_), and dashes (-).",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Security policy status. The current API most often returns Active, which means the security policy is in available status.",
						},
						"tls_versions": schema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Set of supported TLS protocol versions. Optional values include: TLSv1.0, TLSv1.1, TLSv1.2, TLSv1.3. The order of the returned versions is not significant.",
						},
						"tags": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Tag information.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"tag_key": schema.StringAttribute{
										Computed:    true,
										Description: "Tag key.",
									},
									"tag_value": schema.StringAttribute{
										Computed:    true,
										Description: "Tag value.",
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
func (d *AlbSystemSecurityPoliciesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AlbSystemSecurityPoliciesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeSystemSecurityPoliciesRequest := albv20251030.NewDescribeSystemSecurityPoliciesRequest()

	service := NewAlbService(d.Client())

	policies, err := service.DescribeSystemSecurityPolicies(ctx, describeSystemSecurityPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error querying ALB system security policies",
			fmt.Sprintf("DescribeSystemSecurityPolicies failed: %v", err),
		)

		return
	}

	// An empty result is a genuinely empty list, not a failure.
	items := make([]AlbSystemSecurityPoliciesItemModel, 0, len(policies))
	for _, item := range policies {
		if item == nil {
			continue
		}

		tags := make([]AlbSystemSecurityPolicyTagModel, 0, len(item.Tags))
		for _, tag := range item.Tags {
			if tag == nil {
				continue
			}

			tags = append(tags, AlbSystemSecurityPolicyTagModel{
				TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
				TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
			})
		}

		tagList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbSystemSecurityPolicyTagAttrTypes}, tags)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, AlbSystemSecurityPoliciesItemModel{
			Ciphers:            fwHelper.SetFromPointers[string](ctx, types.StringType, item.Ciphers, &resp.Diagnostics),
			CreateTime:         fwHelper.StringPointerValueOrNull(item.CreateTime),
			SecurityPolicyId:   fwHelper.StringPointerValueOrNull(item.SecurityPolicyId),
			SecurityPolicyName: fwHelper.StringPointerValueOrNull(item.SecurityPolicyName),
			Status:             fwHelper.StringPointerValueOrNull(item.Status),
			TlsVersions:        fwHelper.SetFromPointers[string](ctx, types.StringType, item.TLSVersions, &resp.Diagnostics),
			Tags:               tagList,
		})
		if resp.Diagnostics.HasError() {
			return
		}
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: AlbSystemSecurityPoliciesItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.SecurityPolicies = list

	// The state id is a random token (JSON resource_id = fwHelper.BuildToken()).
	config.Id = types.StringValue(fwHelper.BuildToken())

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
