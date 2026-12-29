package cetcd

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ ephemeral.EphemeralResourceWithConfigure = &CetcdCredentialEphemeralResource{}

// NewCetcdCredentialEphemeralResource is the factory referenced by
// tencentcloud/framework/registry.go to register this ephemeral resource.
func NewCetcdCredentialEphemeralResource() ephemeral.EphemeralResource {
	return &CetcdCredentialEphemeralResource{}
}

// CetcdCredentialEphemeralResource implements ephemeral.EphemeralResource for
// tencentcloud_cetcd_credential.
type CetcdCredentialEphemeralResource struct {
	fw.EphemeralResourceWithConfigure
}

// CetcdCredentialEphemeralResourceModel maps the schema attributes.
type CetcdCredentialEphemeralResourceModel struct {
	InstanceId  types.String `tfsdk:"instance_id"`
	Credentials types.List   `tfsdk:"credentials"`
}

// CetcdCredentialEntityModel is the element type of credentials.
type CetcdCredentialEntityModel struct {
	CACert types.String `tfsdk:"ca_cert"`
	Cert   types.String `tfsdk:"cert"`
	Key    types.String `tfsdk:"key"`
}

// CetcdCredentialAttrTypes is the object type of the credentials elements.
var CetcdCredentialAttrTypes = map[string]attr.Type{
	"ca_cert": types.StringType,
	"cert":    types.StringType,
	"key":     types.StringType,
}

func (e *CetcdCredentialEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_credential"
}

func (e *CetcdCredentialEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Use this ephemeral resource to query the access credentials of an etcd instance. " +
			"The value is not persisted in state and expires after use.",
		Attributes: map[string]schema.Attribute{
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the etcd instance.",
			},
			"credentials": schema.ListNestedAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Access credentials. Note: This field may return null, indicating that no valid values can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ca_cert": schema.StringAttribute{
							Computed:    true,
							Sensitive:   true,
							Description: "CA certificate. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"cert": schema.StringAttribute{
							Computed:    true,
							Sensitive:   true,
							Description: "Certificate. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"key": schema.StringAttribute{
							Computed:    true,
							Sensitive:   true,
							Description: "Private key. Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
		},
	}
}

// Open is invoked once per plan/apply. It reads the etcd access credentials
// from the cloud API and writes them back to resp.Result.
func (e *CetcdCredentialEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data CetcdCredentialEphemeralResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := data.InstanceId.ValueString()
	if instanceId == "" {
		resp.Diagnostics.AddError("Missing instance_id", "instance_id is required and cannot be empty.")
		return
	}

	describeEtcdCredentialsRequest := cetcdv20220325.NewDescribeEtcdCredentialsRequest()
	describeEtcdCredentialsRequest.InstanceId = fwHelper.String(instanceId)

	service := NewCetcdService(e.Client())

	credentials, err := service.DescribeEtcdCredentials(ctx, describeEtcdCredentialsRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading cetcd credentials",
			fmt.Sprintf("Could not read credentials for etcd instance %q: %v", instanceId, err),
		)

		return
	}

	items := make([]CetcdCredentialEntityModel, 0, len(credentials))
	for _, credential := range credentials {
		if credential == nil {
			continue
		}

		items = append(items, CetcdCredentialEntityModel{
			CACert: fwHelper.StringPointerValueOrNull(credential.CACert),
			Cert:   fwHelper.StringPointerValueOrNull(credential.Cert),
			Key:    fwHelper.StringPointerValueOrNull(credential.Key),
		})
	}

	credentialList, diags := types.ListValueFrom(ctx, types.ObjectType{
		AttrTypes: CetcdCredentialAttrTypes,
	}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Credentials = credentialList

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
