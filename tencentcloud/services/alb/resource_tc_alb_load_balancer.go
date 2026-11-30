package alb

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbLoadBalancerResource{}
	_ resource.ResourceWithImportState = &AlbLoadBalancerResource{}
)

// NewAlbLoadBalancerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbLoadBalancerResource() resource.Resource {
	return &AlbLoadBalancerResource{}
}

// AlbLoadBalancerResource implements resource.Resource for
// tencentcloud_alb_load_balancer.
type AlbLoadBalancerResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbLoadBalancerBillingConfigModel maps the load_balancer_billing_config object.
type AlbLoadBalancerBillingConfigModel struct {
	ChargeType         types.String `tfsdk:"charge_type"`
	BandwidthPackageId types.String `tfsdk:"bandwidth_package_id"`
}

// AlbLoadBalancerDeleteProtectionModel maps the delete_protection object.
type AlbLoadBalancerDeleteProtectionModel struct {
	DeletionProtectionEnabled types.Bool   `tfsdk:"deletion_protection_enabled"`
	Reason                    types.String `tfsdk:"reason"`
}

// AlbLoadBalancerIpAddressModel maps one element of an IPv4/IPv6 address list.
type AlbLoadBalancerIpAddressModel struct {
	Address   types.String `tfsdk:"address"`
	AddressId types.String `tfsdk:"address_id"`
}

// AlbLoadBalancerAddressModel maps the load_balancer_address object.
type AlbLoadBalancerAddressModel struct {
	IPv4Address types.List `tfsdk:"ipv4_address"`
	IPv6Address types.List `tfsdk:"ipv6_address"`
}

// AlbLoadBalancerZoneMappingModel maps one element of the zone_mappings list.
type AlbLoadBalancerZoneMappingModel struct {
	SubnetId            types.String `tfsdk:"subnet_id"`
	ZoneId              types.String `tfsdk:"zone_id"`
	LoadBalancerAddress types.Object `tfsdk:"load_balancer_address"`
}

// AlbLoadBalancerTagModel maps one element of the tags list.
type AlbLoadBalancerTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbLoadBalancerResourceModel maps every top-level schema attribute.
type AlbLoadBalancerResourceModel struct {
	Id                        types.String `tfsdk:"id"`
	AddressType               types.String `tfsdk:"address_type"`
	LoadBalancerBillingConfig types.Object `tfsdk:"load_balancer_billing_config"`
	VpcId                     types.String `tfsdk:"vpc_id"`
	ZoneMappings              types.List   `tfsdk:"zone_mappings"`
	AddressIpVersion          types.String `tfsdk:"address_ip_version"`
	ClientToken               types.String `tfsdk:"client_token"`
	DeleteProtection          types.Object `tfsdk:"delete_protection"`
	DryRun                    types.Bool   `tfsdk:"dry_run"`
	InternetAddressType       types.String `tfsdk:"internet_address_type"`
	LoadBalancerName          types.String `tfsdk:"load_balancer_name"`
	Tags                      types.List   `tfsdk:"tags"`
}

func albLoadBalancerBillingConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"charge_type":          types.StringType,
		"bandwidth_package_id": types.StringType,
	}
}

func albLoadBalancerDeleteProtectionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"deletion_protection_enabled": types.BoolType,
		"reason":                      types.StringType,
	}
}

func albLoadBalancerIpAddressAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"address":    types.StringType,
		"address_id": types.StringType,
	}
}

func albLoadBalancerAddressAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"ipv4_address": types.ListType{ElemType: types.ObjectType{AttrTypes: albLoadBalancerIpAddressAttrTypes()}},
		"ipv6_address": types.ListType{ElemType: types.ObjectType{AttrTypes: albLoadBalancerIpAddressAttrTypes()}},
	}
}

func albLoadBalancerZoneMappingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"subnet_id":             types.StringType,
		"zone_id":               types.StringType,
		"load_balancer_address": types.ObjectType{AttrTypes: albLoadBalancerAddressAttrTypes()},
	}
}

func albLoadBalancerTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// Metadata reports the Terraform type name, which must match the registry key.
func (r *AlbLoadBalancerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_load_balancer"
}

// Schema declares the load balancer attributes. Only fields covered by the
// update API (ModifyLoadBalancerAttributes) are updatable in place; all others
// carry RequiresReplace.
func (r *AlbLoadBalancerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an Application Load Balancer instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, which is the load balancer ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"address_type": schema.StringAttribute{
				Required:    true,
				Description: "Network address type of the application load balancer. Valid values: `Internet` (the load balancer has a public IP address and its DNS domain resolves to the public IP, so it can be accessed from the public network) and `Intranet` (the load balancer has only a private IP address and its DNS domain resolves to the private IP, so it can be accessed only from the VPC where the load balancer resides).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"load_balancer_billing_config": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Billing configuration of the application load balancer instance.",
				Attributes: map[string]schema.Attribute{
					"charge_type": schema.StringAttribute{
						Required:    true,
						Description: "Billing type of the instance. Value `POSTPAID_BY_HOUR` means pay-as-you-go. This field may return null, indicating that no valid value can be obtained.",
					},
					"bandwidth_package_id": schema.StringAttribute{
						Optional:    true,
						Description: "ID of the shared bandwidth package.",
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the virtual private cloud (VPC).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"zone_mappings": schema.ListNestedAttribute{
				Required:    true,
				Description: "List of availability zone and VPC subnet mappings. At most 10 availability zones can be added. If the current region supports two or more availability zones, at least two must be added.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"subnet_id": schema.StringAttribute{
							Required:    true,
							Description: "ID of the subnet. This field may return null, indicating that no valid value can be obtained.",
						},
						"zone_id": schema.StringAttribute{
							Required:    true,
							Description: "ID of the availability zone. At most 10 availability zones can be added. If the current region supports two or more availability zones, at least two must be added. You can call the DescribeZones API to obtain the information corresponding to the availability zone ID. This field may return null, indicating that no valid value can be obtained.",
						},
						"load_balancer_address": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "ID of the EIP instance bound to the public network instance. This field may return null, indicating that no valid value can be obtained.",
							Attributes: map[string]schema.Attribute{
								"ipv4_address": schema.ListNestedAttribute{
									Optional:    true,
									Description: "IPv4 address list.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"address": schema.StringAttribute{
												Optional:    true,
												Description: "IP address.",
											},
											"address_id": schema.StringAttribute{
												Optional:    true,
												Description: "EIP AddressId.",
											},
										},
									},
								},
								"ipv6_address": schema.ListNestedAttribute{
									Optional:    true,
									Description: "IPv6 address list.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"address": schema.StringAttribute{
												Optional:    true,
												Description: "IP address.",
											},
											"address_id": schema.StringAttribute{
												Optional:    true,
												Description: "EIP AddressId.",
											},
										},
									},
								},
							},
						},
					},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"address_ip_version": schema.StringAttribute{
				Optional:    true,
				Description: "IP address version. Valid values are IPv4 and IPv6.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"client_token": schema.StringAttribute{
				Optional:    true,
				Description: "Client token used to guarantee the idempotency of the request. Generate a unique value from your client so that different requests use different values. ClientToken supports ASCII characters only.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"delete_protection": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Deletion protection configuration.",
				Attributes: map[string]schema.Attribute{
					"deletion_protection_enabled": schema.BoolAttribute{
						Optional:    true,
						Description: "Whether to enable deletion protection. When enabled, the instance can be prevented from being accidentally deleted. `true`: enable deletion protection; `false`: disable deletion protection.",
					},
					"reason": schema.StringAttribute{
						Optional:    true,
						Description: "Reason for enabling modification protection. It contains 1 to 255 characters, must be Chinese and harmless strings, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).",
					},
				},
			},
			"dry_run": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to only pre-check the request. `true`: send a check request without creating an application load balancer instance; if the check fails, the corresponding error is returned, and if the check passes, the error code `DryRunOperation` is returned. `false` (default): send a normal request and perform the operation directly after passing the check.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"internet_address_type": schema.StringAttribute{
				Optional:    true,
				Description: "EIP address type. Valid values: `EIP` (ordinary elastic public IP), `AntiDDoSEIP` (Anti-DDoS EIP), `AnycastEIP` (accelerated EIP), `HighQualityEIP` (premium IP, supported only in Singapore and Hong Kong, China) and `ResidentialEIP` (native IP). The default is EIP.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"load_balancer_name": schema.StringAttribute{
				Optional:    true,
				Description: "Name of the application load balancer instance. It contains 1 to 80 characters and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).",
			},
			"tags": schema.ListNestedAttribute{
				Optional:    true,
				Description: "Tags.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tag_key": schema.StringAttribute{
							Required:    true,
							Description: "Key of the tag.",
						},
						"tag_value": schema.StringAttribute{
							Required:    true,
							Description: "Value of the tag.",
						},
					},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

// Create handles `terraform apply` for new load balancers.
func (r *AlbLoadBalancerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createLoadBalancerRequest := albv20251030.NewCreateLoadBalancerRequest()
	createLoadBalancerRequest.AddressType = plan.AddressType.ValueStringPointer()
	createLoadBalancerRequest.VpcId = plan.VpcId.ValueStringPointer()
	if !plan.AddressIpVersion.IsNull() && !plan.AddressIpVersion.IsUnknown() {
		createLoadBalancerRequest.AddressIpVersion = plan.AddressIpVersion.ValueStringPointer()
	}
	if !plan.ClientToken.IsNull() && !plan.ClientToken.IsUnknown() {
		createLoadBalancerRequest.ClientToken = plan.ClientToken.ValueStringPointer()
	}
	if !plan.DryRun.IsNull() && !plan.DryRun.IsUnknown() {
		createLoadBalancerRequest.DryRun = plan.DryRun.ValueBoolPointer()
	}
	if !plan.InternetAddressType.IsNull() && !plan.InternetAddressType.IsUnknown() {
		createLoadBalancerRequest.InternetAddressType = plan.InternetAddressType.ValueStringPointer()
	}
	if !plan.LoadBalancerName.IsNull() && !plan.LoadBalancerName.IsUnknown() {
		createLoadBalancerRequest.LoadBalancerName = plan.LoadBalancerName.ValueStringPointer()
	}

	createLoadBalancerRequest.LoadBalancerBillingConfig = expandAlbLoadBalancerBillingConfig(ctx, plan.LoadBalancerBillingConfig, &resp.Diagnostics)
	createLoadBalancerRequest.ZoneMappings = expandAlbLoadBalancerZoneMappings(ctx, plan.ZoneMappings, &resp.Diagnostics)
	createLoadBalancerRequest.DeleteProtection = expandAlbLoadBalancerDeleteProtection(ctx, plan.DeleteProtection, &resp.Diagnostics)
	createLoadBalancerRequest.Tags = expandAlbLoadBalancerTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	loadBalancerId, err := service.CreateLoadBalancer(ctx, createLoadBalancerRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB load balancer",
			fmt.Sprintf("CreateLoadBalancer failed: %v", err),
		)

		return
	}

	if loadBalancerId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB load balancer",
			"CreateLoadBalancer returned an empty load balancer id.",
		)

		return
	}

	plan.Id = types.StringValue(loadBalancerId)

	// Persist the identity before the read-back so a partial failure still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB load balancer after create", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshAlbLoadBalancerModel(ctx, &plan, detail)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbLoadBalancerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := state.Id.ValueString()

	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)

	service := NewAlbService(r.Client())

	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB load balancer %s not found, removing from state.", state.Id.ValueString()),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB load balancer", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshAlbLoadBalancerModel(ctx, &state, detail)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Only load_balancer_name and
// delete_protection are covered by ModifyLoadBalancerAttributes.
func (r *AlbLoadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := state.Id.ValueString()

	service := NewAlbService(r.Client())

	if !plan.LoadBalancerName.Equal(state.LoadBalancerName) || !plan.DeleteProtection.Equal(state.DeleteProtection) {
		modifyLoadBalancerAttributesRequest := albv20251030.NewModifyLoadBalancerAttributesRequest()
		modifyLoadBalancerAttributesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		if !plan.LoadBalancerName.IsNull() && !plan.LoadBalancerName.IsUnknown() {
			modifyLoadBalancerAttributesRequest.LoadBalancerName = plan.LoadBalancerName.ValueStringPointer()
		}
		modifyLoadBalancerAttributesRequest.DeletionProtection = expandAlbLoadBalancerDeleteProtection(ctx, plan.DeleteProtection, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyLoadBalancerAttributes(ctx, modifyLoadBalancerAttributesRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB load balancer",
				fmt.Sprintf("ModifyLoadBalancerAttributes failed: %v", err),
			)

			return
		}
	}

	describeLoadBalancerDetailRequest := albv20251030.NewDescribeLoadBalancerDetailRequest()
	describeLoadBalancerDetailRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	detail, err := service.DescribeLoadBalancerDetail(ctx, describeLoadBalancerDetailRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB load balancer after update", err.Error())
		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(refreshAlbLoadBalancerModel(ctx, &plan, detail)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbLoadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := state.Id.ValueString()

	deleteLoadBalancersRequest := albv20251030.NewDeleteLoadBalancersRequest()
	deleteLoadBalancersRequest.LoadBalancerIds = []*string{fwHelper.String(loadBalancerId)}

	service := NewAlbService(r.Client())

	if err := service.DeleteLoadBalancers(ctx, deleteLoadBalancersRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB load balancer",
			fmt.Sprintf("DeleteLoadBalancers failed: %v", err),
		)

		return
	}
}

// refreshAlbLoadBalancerModel copies cloud-owned fields into the model. User-
// configurable fields use the *OrPrev family so a cloud-omitted field keeps
// its previous value and does not trigger a spurious post-apply diff.
func refreshAlbLoadBalancerModel(ctx context.Context, m *AlbLoadBalancerResourceModel, detail *albv20251030.LoadBalancerDetail) diag.Diagnostics {
	if detail == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.AddressType = fwHelper.StringValueOrPrev(detail.AddressType, m.AddressType)
	m.VpcId = fwHelper.StringValueOrPrev(detail.VpcId, m.VpcId)
	m.AddressIpVersion = fwHelper.StringValueOrPrev(detail.AddressIpVersion, m.AddressIpVersion)
	m.LoadBalancerName = fwHelper.StringValueOrPrev(detail.LoadBalancerName, m.LoadBalancerName)

	if detail.LoadBalancerBillingConfig != nil {
		m.LoadBalancerBillingConfig = flattenAlbLoadBalancerBillingConfig(ctx, detail.LoadBalancerBillingConfig, m.LoadBalancerBillingConfig, &diags)
	}
	m.ZoneMappings = flattenAlbLoadBalancerZoneMappings(ctx, detail.ZoneMappings, m.ZoneMappings, &diags)
	m.DeleteProtection = flattenAlbLoadBalancerDeleteProtection(ctx, detail.DeletionProtection, m.DeleteProtection, &diags)
	m.Tags = flattenAlbLoadBalancerTags(ctx, detail.Tags, m.Tags, &diags)

	return diags
}

func expandAlbLoadBalancerBillingConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.LoadBalancerBillingConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerBillingConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	result := &albv20251030.LoadBalancerBillingConfig{
		ChargeType: model.ChargeType.ValueStringPointer(),
	}
	if !model.BandwidthPackageId.IsNull() && !model.BandwidthPackageId.IsUnknown() {
		result.BandwidthPackageId = model.BandwidthPackageId.ValueStringPointer()
	}

	return result
}

func flattenAlbLoadBalancerBillingConfig(ctx context.Context, config *albv20251030.LoadBalancerBillingConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	var previous AlbLoadBalancerBillingConfigModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &previous, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albLoadBalancerBillingConfigAttrTypes())
		}
	}

	// The cloud may omit the object. Keep the previously configured value, or
	// null when none was configured, instead of synthesizing an empty object
	// ("was null, but now {}" is an inconsistent-result-after-apply error).
	if config == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(albLoadBalancerBillingConfigAttrTypes())
		}

		return prev
	}

	merged := AlbLoadBalancerBillingConfigModel{
		ChargeType:         fwHelper.StringValueOrPrev(config.ChargeType, previous.ChargeType),
		BandwidthPackageId: fwHelper.StringValueOrPrev(config.BandwidthPackageId, previous.BandwidthPackageId),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, albLoadBalancerBillingConfigAttrTypes(), merged)
	diags.Append(objectDiags...)
	return result
}

func expandAlbLoadBalancerDeleteProtection(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.DeletionProtectionConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerDeleteProtectionModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	result := &albv20251030.DeletionProtectionConfig{}
	if !model.DeletionProtectionEnabled.IsNull() && !model.DeletionProtectionEnabled.IsUnknown() {
		result.DeletionProtectionEnabled = model.DeletionProtectionEnabled.ValueBoolPointer()
	}
	if !model.Reason.IsNull() && !model.Reason.IsUnknown() {
		result.Reason = model.Reason.ValueStringPointer()
	}

	return result
}

func flattenAlbLoadBalancerDeleteProtection(ctx context.Context, config *albv20251030.DeletionProtectionConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	var previous AlbLoadBalancerDeleteProtectionModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &previous, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albLoadBalancerDeleteProtectionAttrTypes())
		}
	}

	// The cloud may omit the object. Keep the previously configured value, or
	// null when none was configured, instead of synthesizing an empty object.
	if config == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(albLoadBalancerDeleteProtectionAttrTypes())
		}

		return prev
	}

	merged := AlbLoadBalancerDeleteProtectionModel{
		DeletionProtectionEnabled: fwHelper.BoolValueOrPrev(config.DeletionProtectionEnabled, previous.DeletionProtectionEnabled),
		Reason:                    fwHelper.StringValueOrPrev(config.Reason, previous.Reason),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, albLoadBalancerDeleteProtectionAttrTypes(), merged)
	diags.Append(objectDiags...)
	return result
}

func expandAlbLoadBalancerZoneMappings(ctx context.Context, v types.List, diags *diag.Diagnostics) []*albv20251030.ZoneMappingsItem {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbLoadBalancerZoneMappingModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.ZoneMappingsItem, 0, len(models))
	for _, model := range models {
		item := &albv20251030.ZoneMappingsItem{
			SubnetId: model.SubnetId.ValueStringPointer(),
			ZoneId:   model.ZoneId.ValueStringPointer(),
		}
		item.LoadBalancerAddress = expandAlbLoadBalancerAddress(ctx, model.LoadBalancerAddress, diags)
		result = append(result, item)
	}

	return result
}

func flattenAlbLoadBalancerZoneMappings(ctx context.Context, clouds []*albv20251030.ZoneMappingInfo, prev types.List, diags *diag.Diagnostics) types.List {
	var previous []AlbLoadBalancerZoneMappingModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.ElementsAs(ctx, &previous, false)...)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: albLoadBalancerZoneMappingAttrTypes()})
		}
	}

	// The cloud may omit the list. Do not turn a never-configured (null)
	// attribute into an empty list: that breaks the post-apply consistency
	// check. Keep prev when set, return null otherwise.
	zoneMappingType := types.ObjectType{AttrTypes: albLoadBalancerZoneMappingAttrTypes()}
	if clouds == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ListNull(zoneMappingType)
		}

		return prev
	}
	if len(clouds) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.ListNull(zoneMappingType)
	}

	count := len(clouds)
	if len(previous) > count {
		count = len(previous)
	}

	merged := make([]AlbLoadBalancerZoneMappingModel, 0, count)
	for i := 0; i < count; i++ {
		item := AlbLoadBalancerZoneMappingModel{
			SubnetId:            types.StringNull(),
			ZoneId:              types.StringNull(),
			LoadBalancerAddress: types.ObjectNull(albLoadBalancerAddressAttrTypes()),
		}
		if i < len(previous) {
			item = previous[i]
		}
		if i < len(clouds) && clouds[i] != nil {
			item.SubnetId = fwHelper.StringValueOrPrev(clouds[i].SubnetId, item.SubnetId)
			item.ZoneId = fwHelper.StringValueOrPrev(clouds[i].ZoneId, item.ZoneId)
			item.LoadBalancerAddress = flattenAlbLoadBalancerAddress(ctx, clouds[i].LoadBalancerAddress, item.LoadBalancerAddress, diags)
		}
		merged = append(merged, item)
	}

	result, listDiags := types.ListValueFrom(ctx, zoneMappingType, merged)
	diags.Append(listDiags...)
	return result
}

func expandAlbLoadBalancerAddress(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.LoadBalancerAddress {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerAddressModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &albv20251030.LoadBalancerAddress{
		IPv4Address: expandAlbLoadBalancerIpAddresses(ctx, model.IPv4Address, diags),
		IPv6Address: expandAlbLoadBalancerIpAddresses(ctx, model.IPv6Address, diags),
	}
}

func flattenAlbLoadBalancerAddress(ctx context.Context, address *albv20251030.LoadBalancerAddress, prev types.Object, diags *diag.Diagnostics) types.Object {
	var previous AlbLoadBalancerAddressModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &previous, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(albLoadBalancerAddressAttrTypes())
		}
	}

	// The cloud may omit the object. Keep the previously configured value, or
	// null when none was configured, instead of synthesizing an empty object.
	if address == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(albLoadBalancerAddressAttrTypes())
		}

		return prev
	}

	merged := AlbLoadBalancerAddressModel{
		IPv4Address: flattenAlbLoadBalancerIpAddresses(ctx, address.IPv4Address, previous.IPv4Address, diags),
		IPv6Address: flattenAlbLoadBalancerIpAddresses(ctx, address.IPv6Address, previous.IPv6Address, diags),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, albLoadBalancerAddressAttrTypes(), merged)
	diags.Append(objectDiags...)
	return result
}

func expandAlbLoadBalancerIpAddresses(ctx context.Context, v types.List, diags *diag.Diagnostics) []*albv20251030.IPAddressInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbLoadBalancerIpAddressModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.IPAddressInfo, 0, len(models))
	for _, model := range models {
		item := &albv20251030.IPAddressInfo{
			Address:   model.Address.ValueStringPointer(),
			AddressId: model.AddressId.ValueStringPointer(),
		}
		result = append(result, item)
	}

	return result
}

func flattenAlbLoadBalancerIpAddresses(ctx context.Context, clouds []*albv20251030.IPAddressInfo, prev types.List, diags *diag.Diagnostics) types.List {
	var previous []AlbLoadBalancerIpAddressModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.ElementsAs(ctx, &previous, false)...)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: albLoadBalancerIpAddressAttrTypes()})
		}
	}

	// The cloud may omit the list. Do not turn a never-configured (null)
	// attribute into an empty list.
	ipAddressType := types.ObjectType{AttrTypes: albLoadBalancerIpAddressAttrTypes()}
	if clouds == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ListNull(ipAddressType)
		}

		return prev
	}
	if len(clouds) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.ListNull(ipAddressType)
	}

	count := len(clouds)
	if len(previous) > count {
		count = len(previous)
	}

	merged := make([]AlbLoadBalancerIpAddressModel, 0, count)
	for i := 0; i < count; i++ {
		item := AlbLoadBalancerIpAddressModel{
			Address:   types.StringNull(),
			AddressId: types.StringNull(),
		}
		if i < len(previous) {
			item = previous[i]
		}
		if i < len(clouds) && clouds[i] != nil {
			item.Address = fwHelper.StringValueOrPrev(clouds[i].Address, item.Address)
			item.AddressId = fwHelper.StringValueOrPrev(clouds[i].AddressId, item.AddressId)
		}
		merged = append(merged, item)
	}

	result, listDiags := types.ListValueFrom(ctx, ipAddressType, merged)
	diags.Append(listDiags...)
	return result
}

func expandAlbLoadBalancerTags(ctx context.Context, v types.List, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbLoadBalancerTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	result := make([]*albv20251030.TagInfo, 0, len(models))
	for _, model := range models {
		result = append(result, &albv20251030.TagInfo{
			TagKey:   model.TagKey.ValueStringPointer(),
			TagValue: model.TagValue.ValueStringPointer(),
		})
	}

	return result
}

func flattenAlbLoadBalancerTags(ctx context.Context, clouds []*albv20251030.TagInfo, prev types.List, diags *diag.Diagnostics) types.List {
	var previous []AlbLoadBalancerTagModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.ElementsAs(ctx, &previous, false)...)
		if diags.HasError() {
			return types.ListNull(types.ObjectType{AttrTypes: albLoadBalancerTagAttrTypes()})
		}
	}

	// The cloud may omit the list. Do not turn a never-configured (null)
	// attribute into an empty list.
	tagType := types.ObjectType{AttrTypes: albLoadBalancerTagAttrTypes()}
	if clouds == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ListNull(tagType)
		}

		return prev
	}
	if len(clouds) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.ListNull(tagType)
	}

	count := len(clouds)
	if len(previous) > count {
		count = len(previous)
	}

	merged := make([]AlbLoadBalancerTagModel, 0, count)
	for i := 0; i < count; i++ {
		item := AlbLoadBalancerTagModel{
			TagKey:   types.StringNull(),
			TagValue: types.StringNull(),
		}
		if i < len(previous) {
			item = previous[i]
		}
		if i < len(clouds) && clouds[i] != nil {
			item.TagKey = fwHelper.StringValueOrPrev(clouds[i].TagKey, item.TagKey)
			item.TagValue = fwHelper.StringValueOrPrev(clouds[i].TagValue, item.TagValue)
		}
		merged = append(merged, item)
	}

	result, listDiags := types.ListValueFrom(ctx, tagType, merged)
	diags.Append(listDiags...)
	return result
}
